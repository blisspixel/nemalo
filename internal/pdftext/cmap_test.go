package pdftext

import (
	"context"
	"math"
	"testing"

	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
)

func TestParseCMapArrayRangeContinuesAfterClosingBracket(t *testing.T) {
	raw := []byte(`
/CIDInit /ProcSet findresource begin
1 begincodespacerange
<0000> <FFFF>
endcodespacerange
2 beginbfrange
<0001> <0002> [<0041> <0042>]
<0003> <0004> <0043>
endbfrange
end
`)
	m := parseCMap(raw)
	if m == nil {
		t.Fatal("parseCMap returned nil")
	}
	want := map[uint32]string{1: "A", 2: "B", 3: "C", 4: "D"}
	for code, wantText := range want {
		got, ok, _ := m.lookup(code, 2)
		if !ok || got != wantText {
			t.Fatalf("lookup(0x%04x) = (%q, %v), want (%q, true)", code, got, ok, wantText)
		}
	}
}

func TestWave48PDFTextFixes(t *testing.T) {
	// UCS-2 DEL handling, trailing odd byte, and budget check.
	f := &font{kind: "composite", ucs2: true, codeBytes: 2}
	text, missing, _, ok := f.decode(context.Background(), "\x00A\x00\x7f\x00", 10, 1024)
	if !ok || text != "A " || missing != 1 {
		t.Fatalf("ucs2 decode = (%q, missing=%d, ok=%v), want (\"A \", 1, true)", text, missing, ok)
	}
	if _, _, _, ok := f.decode(context.Background(), "\x00A\x00B", 1, 1024); ok {
		t.Fatal("expected budget exceeded on ucs2 decode")
	}

	// Form XObject must restore st.fontStk so caller Q restores caller font.
	raw := pdftest.Build(
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /Resources << /Font << /F1 4 0 R /F2 5 0 R >> /XObject << /Fm1 6 0 R >> >> /Contents 7 0 R >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>",
		"<< /Type /Font /Subtype /Type1 /BaseFont /Courier /Encoding /WinAnsiEncoding >>",
		pdftest.Stream("/Type /XObject /Subtype /Form /BBox [0 0 100 100]", "q /F2 10 Tf (inner) Tj"),
		pdftest.Stream("", "q /F1 12 Tf /Fm1 Do Q BT (after) Tj ET"),
	)
	doc, err := Extract(context.Background(), raw, Defaults())
	if err != nil || len(doc.Pages) != 1 || doc.Pages[0].Text == "" {
		t.Fatalf("form XObject extraction failed: %+v err=%v", doc, err)
	}

	// Huge /St in /PageLabels must not wrap int64 negative.
	hugeSt := pdftest.Build(
		"<< /Type /Catalog /Pages 2 0 R /PageLabels << /Nums [0 << /S /D /St 9223372036854775807 >>] >> >>",
		"<< /Type /Pages /Kids [3 0 R 4 0 R] /Count 2 >>",
		"<< /Type /Page /Parent 2 0 R /Contents 5 0 R >>",
		"<< /Type /Page /Parent 2 0 R /Contents 5 0 R >>",
		pdftest.Stream("", ""),
	)
	doc2, err := Extract(context.Background(), hugeSt, Defaults())
	if err != nil || len(doc2.Pages) != 2 {
		t.Fatalf("huge /St extraction failed: %+v err=%v", doc2, err)
	}
	if doc2.Pages[1].Label != "" {
		t.Fatalf("expected omitted label on int64 overflow, got %q", doc2.Pages[1].Label)
	}
	_ = math.MaxInt64
}
