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
