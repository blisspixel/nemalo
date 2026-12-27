package pdftext

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"testing"
)

func TestWave73ArrayOperandsDepthLimitAndExtraction(t *testing.T) {
	manyArrays := strings.Repeat("[] ", 100)
	nestedArrays := strings.Repeat("[ ", 200) + "(deep) " + strings.Repeat("] ", 200)
	stream := manyArrays + nestedArrays + "BT /F1 12 Tf (visible) Tj ET"
	data := buildPDFWithObjects([]string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>`,
		fmt.Sprintf("<< /Length %d >>\nstream\n%s\nendstream", len(stream), stream),
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding >>`,
	})
	doc, err := Extract(context.Background(), data, Defaults())
	if err != nil {
		t.Fatalf("Extract failed: %v", err)
	}
	if len(doc.Pages) != 1 || !strings.Contains(doc.Pages[0].Text, "visible") {
		t.Fatalf("expected extracted page text to contain \"visible\", got %+v", doc.Pages)
	}
}

func TestWave73ActiveBranchLimitPreservesSiblingFindings(t *testing.T) {
	// Object 1: Catalog (/AcroForm visits first alphabetically, /OpenAction second).
	// Object 2: Pages, Object 3: Page, Object 4: /OpenAction JS action.
	// Objects 5..84: deep nested /Kids /Next dict chain exceeding depth limit on /AcroForm only.
	objs := []string{
		`<< /Type /Catalog /AcroForm 5 0 R /OpenAction 4 0 R /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] >>`,
		`<< /S /JavaScript /JS (app.alert(1)) >>`,
	}
	const chainLen = 80
	for i := 0; i < chainLen; i++ {
		if i < chainLen-1 {
			objs = append(objs, fmt.Sprintf(`<< /Next %d 0 R >>`, 5+i+1))
		} else {
			objs = append(objs, `<< /Type /Annot >>`)
		}
	}

	data := buildPDFWithObjects(objs)
	facts, err := Inspect(context.Background(), data, Defaults())
	if err != nil {
		t.Fatalf("Inspect failed: %v", err)
	}
	if !slices.Contains(facts.ActiveContent, activeJavaScript) {
		t.Fatalf("expected sibling /OpenAction JavaScript to be detected despite /AcroForm depth limit, got %v", facts.ActiveContent)
	}
	if !slices.Contains(facts.ActiveContent, "pdf_active_content_not_fully_examined") {
		t.Fatalf("expected incomplete active-content finding when branch hit depth limit, got %v", facts.ActiveContent)
	}
}

func TestWave73CMapOverlongEntryAndFontWidthsClamp(t *testing.T) {
	cmapData := "1 beginbfrange\n<01> <03> [ <" + strings.Repeat("0041", 65) + "> <0042> <0043> ]\nendbfrange\n"
	m := parseCMap([]byte(cmapData))
	if m == nil {
		t.Fatal("expected parsed CMap")
	}
	if got, ok, _ := m.lookup(1, 1); ok || got != "" {
		t.Fatalf("expected overlong entry at <01> to stay unmapped, got %q ok=%t", got, ok)
	}
	if got, ok, _ := m.lookup(2, 1); !ok || got != "B" {
		t.Fatalf("expected <02> to map to B without shifting, got %q ok=%t", got, ok)
	}
	if got, ok, _ := m.lookup(3, 1); !ok || got != "C" {
		t.Fatalf("expected <03> to map to C without shifting, got %q ok=%t", got, ok)
	}

	widths := strings.Repeat("500 ", 51)
	stream := "BT /F1 12 Tf (A) Tj ET"
	data := buildPDFWithObjects([]string{
		`<< /Type /Catalog /Pages 2 0 R >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R /MediaBox [0 0 612 792] /Resources << /Font << /F1 5 0 R >> >> /Contents 4 0 R >>`,
		`<< /Length 22 >>` + "\nstream\n" + stream + "\nendstream",
		`<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /FirstChar 250 /LastChar 300 /Widths [ ` + widths + `] >>`,
	})
	doc, err := ExtractLayout(context.Background(), data, Defaults())
	if err != nil {
		t.Fatalf("ExtractLayout with FirstChar/LastChar > 255 failed: %v", err)
	}
	if len(doc.Pages) != 1 || !strings.Contains(doc.Pages[0].Text, "A") {
		t.Fatalf("expected layout page text to contain \"A\", got %+v", doc.Pages)
	}
}
