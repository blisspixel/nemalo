package pdftext

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func buildPDFWithObjects(objects []string) []byte {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n")
	offsets := make([]int, len(objects)+1)
	for i, obj := range objects {
		offsets[i+1] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, obj)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for i := 1; i <= len(objects); i++ {
		fmt.Fprintf(&b, "%010d 00000 n \n", offsets[i])
	}
	fmt.Fprintf(&b, "trailer << /Size %d /Root 1 0 R >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return b.Bytes()
}

func TestWave71OpenActionGoToWithNextFlaggedAsAutomatic(t *testing.T) {
	data := buildPDFWithObjects([]string{
		`<< /Type /Catalog /Pages 2 0 R /OpenAction << /S /GoTo /D [3 0 R /Fit] /Next << /S /URI /URI (https://example.invalid/ping) >> >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] >>`,
	})
	facts, err := Inspect(context.Background(), data, Defaults())
	if err != nil {
		t.Fatalf("Inspect failed: %v", err)
	}
	found := false
	for _, item := range facts.ActiveContent {
		if item == activeAutomatic {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected OpenAction /GoTo with /Next to flag %q, got %v", activeAutomatic, facts.ActiveContent)
	}
}

func TestWave71XrefPrevChainBeyond256FailsClosed(t *testing.T) {
	var b bytes.Buffer
	b.WriteString("%PDF-1.4\n1 0 obj\n<< /Type /Catalog /Pages 2 0 R >>\nendobj\n")
	b.WriteString("2 0 obj\n<< /Type /Pages /Kids [] /Count 0 >>\nendobj\n")
	prev := b.Len()
	b.WriteString("xref\n8388606 1\n0000000000 00000 n \n")
	fmt.Fprintf(&b, "trailer << /Size 8388607 /Root 1 0 R >>\n")
	for i := 0; i < 260; i++ {
		off := b.Len()
		fmt.Fprintf(&b, "xref\n0 0\ntrailer << /Size 3 /Root 1 0 R /Prev %d >>\n", prev)
		prev = off
	}
	fmt.Fprintf(&b, "startxref\n%d\n%%%%EOF\n", prev)
	if xrefBounded(b.Bytes(), 200000) {
		t.Fatal("expected xrefBounded to fail closed when /Prev chain exceeds 256 sections")
	}
}

func TestWave71CIDWidthScanAndAliasedFontDeduplication(t *testing.T) {
	var wParts strings.Builder
	wParts.WriteString("[")
	for i := 0; i < 400; i++ {
		wParts.WriteString(" 0 4095 500 ")
	}
	wParts.WriteString("]")
	data := buildPDFWithObjects([]string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 5 0 R /F2 5 0 R /F3 5 0 R >> >> /Contents 4 0 R >>`,
		`<< /Length 28 >>` + "\nstream\nBT /F1 12 Tf /F2 12 Tf ET\nendstream",
		`<< /Type /Font /Subtype /Type0 /BaseFont /Test /Encoding /Identity-H /DescendantFonts [6 0 R] >>`,
		`<< /Type /Font /Subtype /CIDFontType2 /W ` + wParts.String() + ` >>`,
	})
	limits := Defaults()
	limits.Operators = 5000
	_, err := ExtractLayout(context.Background(), data, limits)
	if !errors.Is(err, ErrBudget) {
		t.Fatalf("expected ExtractLayout to hit ErrBudget on repeated /W ranges, got %v", err)
	}
	// Plain Extract skips loadFontWidths entirely and stays fast.
	if _, err := Extract(context.Background(), data, limits); err != nil {
		t.Fatalf("expected plain Extract to succeed skipping /W parsing, got %v", err)
	}

	// Verify aliased indirect font shares one cache entry.
	small := buildPDFWithObjects([]string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 5 0 R /F2 5 0 R >> >> /Contents 4 0 R >>`,
		`<< /Length 36 >>` + "\nstream\nBT /F1 12 Tf (a) Tj /F2 12 Tf (b) Tj ET\nendstream",
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>`,
	})
	r, src, err := open(context.Background(), small)
	if err != nil {
		t.Fatal(err)
	}
	x := newExtractor(context.Background(), Defaults(), src)
	page := r.Trailer().Key("Root").Key("Pages").Key("Kids").Index(0)
	res := page.Key("Resources")
	f1 := x.font(res, "F1")
	f2 := x.font(res, "F2")
	if f1 != f2 || len(x.fonts) != 1 {
		t.Fatalf("expected aliased indirect font to share one cache entry, got len=%d same=%t", len(x.fonts), f1 == f2)
	}
}

func TestWave71AssembleLayoutCancellationReturnsContextCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, _, over := assembleLayoutText(ctx, []layoutSpan{{text: "hello", x0: 0, x1: 10, y: 100, fontSize: 12, spaceWidth: 3}}, 1024)
	if !over {
		t.Fatal("expected assembleLayoutText to stop on canceled context")
	}
	// Verify pageLayout preserves ctx.Err() instead of converting to ErrBudget.
	data := buildPDFWithObjects([]string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Contents 4 0 R >>`,
		`<< /Length 22 >>` + "\nstream\nBT 12 Tf (hello) Tj ET\nendstream",
	})
	_, err := ExtractLayout(ctx, data, Defaults())
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
