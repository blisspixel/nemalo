package reader

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/content"
)

func TestUtteranceSegmentationAndGapAnnouncements(t *testing.T) {
	diagramAlt := "Diagram of gears"
	text := "Dr. Alice reads calmly. Next sentence follows!\nNew paragraph here."
	gaps := [][]content.Gap{{
		{Element: "img", Reason: "image_pixels_not_text", Offset: 24, Image: &content.GapImage{Source: "gears.png", Alt: &diagramAlt}},
	}}
	doc := deliver(t, "epub-text/2", []content.Unit{{Index: 0}}, ranges([]string{text}, gaps, 1<<20))

	list := doc.Utterances(0, 10)
	if len(list) != 5 {
		t.Fatalf("got %d utterances, want 5: %+v", len(list), list)
	}
	if list[0].Kind != Heading || !strings.Contains(list[0].Text, "Document 1 of 1") {
		t.Fatalf("utterance 0 = %+v, want heading", list[0])
	}
	if list[1].Kind != Word || list[1].Text != "Dr. Alice reads calmly." {
		t.Fatalf("utterance 1 = %+v, want first sentence keeping Dr.", list[1])
	}
	if list[2].Kind != Gap || !strings.Contains(list[2].Text, "Omitted content:") || !strings.Contains(list[2].Text, "Diagram of gears") {
		t.Fatalf("utterance 2 = %+v, want explicit gap announcement", list[2])
	}
	if list[3].Kind != Word || list[3].Text != "Next sentence follows!" {
		t.Fatalf("utterance 3 = %+v", list[3])
	}
	if list[4].Kind != Word || list[4].Text != "New paragraph here." {
		t.Fatalf("utterance 4 = %+v", list[4])
	}

	// Mid-sentence index resolves back to the containing utterance start.
	mid := list[1].StartItem + 2
	u, ok := doc.UtteranceAt(mid)
	if !ok || u.StartItem != list[1].StartItem || u.Text != list[1].Text {
		t.Fatalf("UtteranceAt(%d) = %+v, %t; want %+v", mid, u, ok, list[1])
	}

	// Empty and out-of-range guards.
	var nilDoc *Doc
	if _, ok := nilDoc.UtteranceAt(0); ok {
		t.Fatal("nil Doc returned an utterance")
	}
	if got := nilDoc.Utterances(0, 5); len(got) != 0 {
		t.Fatalf("nil Doc utterances = %+v", got)
	}
	if _, ok := doc.UtteranceAt(len(doc.Items)); ok {
		t.Fatal("out-of-range index returned an utterance")
	}
	if u0, ok := doc.UtteranceAt(-5); !ok || u0.StartItem != list[0].StartItem {
		t.Fatalf("negative index = %+v, %t", u0, ok)
	}
	if got := doc.Utterances(0, 0); len(got) != 0 {
		t.Fatalf("zero limit returned %+v", got)
	}
}

func TestCJKClauseSplittingAndLongUtteranceBounding(t *testing.T) {
	cjk := "第一句开始了。第二句继续！第三句，最后一句。"
	doc := deliver(t, "epub-text/2", []content.Unit{{Index: 0}}, ranges([]string{cjk}, nil, 1<<20))
	utts := doc.Utterances(0, 10)
	// Heading + 3 CJK sentences.
	if len(utts) != 4 {
		t.Fatalf("CJK got %d utterances, want 4: %+v", len(utts), utts)
	}
	if utts[1].Text != "第一句开始了。" || utts[2].Text != "第二句继续！" || utts[3].Text != "第三句，最后一句。" {
		t.Fatalf("unexpected CJK utterance texts: %+v", utts[1:])
	}

	// Long unpunctuated sentence (> MaxUtteranceBytes) splits cleanly without dropping words.
	words := make([]string, 600)
	for i := range words {
		words[i] = "abcdefghij"
	}
	longText := strings.Join(words, " ") + "."
	longDoc := deliver(t, "epub-text/2", []content.Unit{{Index: 0}}, ranges([]string{longText}, nil, 1<<20))
	longUtts := longDoc.Utterances(0, 20)
	if len(longUtts) < 3 {
		t.Fatalf("expected long sentence to split into >= 2 word utterances + heading, got %d", len(longUtts))
	}
	var joined []string
	for _, u := range longUtts[1:] {
		if len(u.Text) > MaxUtteranceBytes {
			t.Fatalf("utterance length %d exceeds MaxUtteranceBytes %d", len(u.Text), MaxUtteranceBytes)
		}
		joined = append(joined, u.Text)
		// Mid-slice cursor must resolve back to the exact slice containing it.
		mid := u.StartItem
		if u.EndItem-u.StartItem > 1 {
			mid = u.StartItem + 1
		}
		got, ok := longDoc.UtteranceAt(mid)
		if !ok || got.StartItem != u.StartItem || got.EndItem != u.EndItem {
			t.Fatalf("UtteranceAt(%d) = %+v, want [%d, %d)", mid, got, u.StartItem, u.EndItem)
		}
	}
	if strings.Join(joined, " ") != longText {
		t.Fatal("split utterances dropped or altered words from long sentence")
	}

	// Negative index guards on exported Doc methods never panic.
	pdfDoc := New("pdf-text/1", []content.Unit{{Index: 0, PageLabel: "i"}})
	if lbl := pdfDoc.Label(-1); lbl == "" {
		t.Fatal("Label(-1) returned empty")
	}
	_ = doc.NextWord(-3)
	_ = doc.SentenceStart(-3)
	_ = doc.PreviousSentence(-3)
	_ = doc.NextSentence(-3)

	// Image alt text collapses whitespace before empty check and truncation.
	spacesOnly := "   \t\n  "
	if got := describe(content.Gap{Element: "img", Image: &content.GapImage{Alt: &spacesOnly}}); got != "[image marked decorative]" {
		t.Fatalf("whitespace-only alt = %q", got)
	}
	padded := strings.Repeat(" ", maxGapText+50) + "actual description"
	if got := describe(content.Gap{Element: "img", Image: &content.GapImage{Alt: &padded}}); got != `[image: "actual description"]` {
		t.Fatalf("padded alt = %q", got)
	}
}
