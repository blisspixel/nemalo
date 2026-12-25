package pdftext

import (
	"context"
	"fmt"
	"math"
	"strings"
	"testing"
)

func TestPDFLayoutGroupsFragmentedWordsSplitsAndParagraphs(t *testing.T) {
	// Font with explicit /Widths covering ASCII 32..122 (space=278, letters ~500).
	widths := make([]string, 0, 91)
	for c := 32; c <= 122; c++ {
		if c == ' ' {
			widths = append(widths, "278")
		} else if c == 'i' || c == 'l' || c == 't' {
			widths = append(widths, "278")
		} else if c == 'm' || c == 'w' {
			widths = append(widths, "722")
		} else {
			widths = append(widths, "556")
		}
	}
	fontObj := fmt.Sprintf("<< /Type /Font /Subtype /Type1 /BaseFont /Helvetica /Encoding /WinAnsiEncoding /FirstChar 32 /LastChar 122 /Widths [%s] >>", strings.Join(widths, " "))

	// Page 1: reproduces three issue #167 defects in pdf-text/1 while pdf-layout/1
	// restores clean lines and paragraphs:
	//  - Line 1 (y=720): separate BT..ET per word ("ed" "dependency" "as" "the" "source" "of" "influence")
	//  - Line 2 (y=706, with 0.8pt jitter): split word fragments ("ethic" + "al", "theor" + "y")
	//  - Line 3 (y=692): letter-by-letter Tm words ("w" "o" "r" "d"   "s" "p" "l" "i" "t")
	//  - Line 4 (y=660, 32pt paragraph drop after 14pt line step): second paragraph via Form XObject /Matrix
	var page1 strings.Builder
	x := 72.0
	for _, w := range []string{"ed", "dependency", "as", "the", "source", "of", "influence"} {
		fmt.Fprintf(&page1, "BT /F1 12 Tf 1 0 0 1 %.1f 720 Tm (%s) Tj ET\n", x, w)
		x += float64(len(w))*6.7 + 4.0
	}
	// Baseline jitter (706.0 vs 706.8) and tiny gap (0.3pt) inside words "ethical" and "theory".
	page1.WriteString("BT /F1 12 Tf 1 0 0 1 72 706.0 Tm (ethic) Tj 1 0 0 1 99.6 706.7 Tm (al) Tj ")
	page1.WriteString("1 0 0 1 114.0 706.0 Tm (theor) Tj 1 0 0 1 141.1 705.5 Tm (y) Tj ET\n")
	// Letter-by-letter Tm tokens for "word" and "split" (with real space gap between them).
	lx := 72.0
	for _, ch := range "word" {
		fmt.Fprintf(&page1, "BT /F1 12 Tf 1 0 0 1 %.2f 692 Tm (%c) Tj ET\n", lx, ch)
		adv := 6.672
		if ch == 'w' {
			adv = 8.664
		}
		lx += adv + 0.1
	}
	lx += 4.5
	for _, ch := range "split" {
		fmt.Fprintf(&page1, "BT /F1 12 Tf 1 0 0 1 %.2f 692 Tm (%c) Tj ET\n", lx, ch)
		adv := 6.672
		if ch == 'i' || ch == 'l' || ch == 't' {
			adv = 3.336
		}
		lx += adv + 0.1
	}
	// Invoke Form XObject shifted to y=660 (a paragraph gap > 1.55 * 14pt).
	page1.WriteString("/Fm1 Do\n")

	formObj := stream("/Type /XObject /Subtype /Form /BBox [0 0 400 100] /Matrix [1 0 0 1 72 660] /Resources << /Font << /F1 4 0 R >> >>",
		"BT /F1 12 Tf 0 0 Td [(Second)-300(para)-30(graph.)] TJ ET")

	data := build(
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 /Resources << /Font << /F1 4 0 R >> /XObject << /Fm1 5 0 R >> >> >>",
		"<< /Type /Page /Parent 2 0 R /Contents 6 0 R >>",
		fontObj,
		formObj,
		stream("", page1.String()),
	)

	// 1. pdf-text/1 stays in stream order and emits quality gaps.
	rawDoc, err := Extract(context.Background(), data, Defaults())
	if err != nil {
		t.Fatal(err)
	}
	raw := rawDoc.Pages[0]
	if !strings.Contains(raw.Text, "ed\ndependency\nas\nthe") || !strings.Contains(raw.Text, "ethic\nal\ntheor\ny") || !strings.Contains(raw.Text, "w\no\nr\nd") {
		t.Fatalf("unexpected pdf-text/1 baseline: %q", raw.Text)
	}
	if !strings.Contains(gapKinds(raw), "fragmented_lines") || !strings.Contains(gapKinds(raw), "split_tokens") {
		t.Fatalf("expected fragmented_lines and split_tokens gaps in pdf-text/1, got %+v", raw.Gaps)
	}

	// 2. pdf-layout/1 reconstructs clean lines, words, and paragraphs with zero false quality gaps.
	layoutDoc, err := ExtractLayout(context.Background(), data, Defaults())
	if err != nil {
		t.Fatal(err)
	}
	got := layoutDoc.Pages[0]
	want := "ed dependency as the source of influence\nethical theory\nword split\n\nSecond paragraph."
	if got.Text != want {
		t.Fatalf("pdf-layout/1 mismatch:\n got: %q\nwant: %q", got.Text, want)
	}
	if len(got.Gaps) != 0 {
		t.Fatalf("expected no quality gaps after layout reconstruction, got %+v", got.Gaps)
	}
}

func TestAssessPageQualityThresholds(t *testing.T) {
	// Normal prose with occasional "a" and "I" does not trigger false warnings.
	prose := strings.Join([]string{
		"A reader opened a book on a rainy morning.",
		"I read a chapter while I waited for a train.",
		"Every sentence had several ordinary words on each line.",
		"Nothing about this layout looked broken or split apart.",
		"The printer aligned all the words neatly along baselines.",
		"Another line followed right underneath with steady spacing.",
		"A seventh line keeps a normal rhythm without fragments.",
		"An eighth line finishes the paragraph cleanly as expected.",
	}, "\n")
	if gaps := assessPageQuality(prose, false); len(gaps) != 0 {
		t.Fatalf("false quality gap on normal prose: %+v", gaps)
	}

	// Degenerate single-word lines and single-letter runs are flagged.
	frag := "one\ntwo\nthree\nfour\nfive\nsix\nseven\neight"
	if gaps := assessPageQuality(frag, false); len(gaps) != 1 || gaps[0].Kind != "fragmented_lines" || !strings.Contains(gaps[0].Detail, "pdf-layout/1") {
		t.Fatalf("expected fragmented_lines gap, got %+v", gaps)
	}
	split := "t h e s e w o r d s a r e s p l i t u p i n t o l e t t e r s"
	if gaps := assessPageQuality(split, false); len(gaps) != 1 || gaps[0].Kind != "split_tokens" || !strings.Contains(gaps[0].Detail, "pdf-layout/1") {
		t.Fatalf("expected split_tokens gap, got %+v", gaps)
	}
}

func TestFontMetricsGuardNonFiniteAndNegativeFontSize(t *testing.T) {
	f := &font{kind: "simple", codeBytes: 1}
	nan := math.NaN()
	inf := math.Inf(1)
	if w := f.effectiveSpaceWidth(nan, 0, 0, 100); !finite(w) || w <= 0 {
		t.Fatalf("non-finite space width for NaN fontSize: %v", w)
	}
	if w := f.effectiveSpaceWidth(-12, 0, 0, 100); !finite(w) || w < 3.0 {
		t.Fatalf("expected positive fallback space width for negative fontSize, got %v", w)
	}
	if adv := f.widthInTextSpace("hello", inf, 0, 0, 100); !finite(adv) || adv != 0 {
		t.Fatalf("expected 0 advance on Inf input, got %v", adv)
	}
	if adv := f.widthInTextSpace("hello", 12, nan, 0, 100); !finite(adv) || adv != 0 {
		t.Fatalf("expected 0 advance on NaN charSpace, got %v", adv)
	}
}
