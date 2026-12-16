package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/reader"
)

func TestNotesEmptyLinksSelectionNeverPanics(t *testing.T) {
	m := newModel(context.Background(), app.New())
	m.pager = &pager{
		notes: &notesState{
			listing:  true,
			selected: 0,
			links:    nil,
		},
	}
	// Pressing j/down then Enter on an empty links list must never set selected=-1 or panic.
	m.noteKey("j")
	if m.pager.notes.selected < 0 {
		t.Fatalf("selected went negative: %d", m.pager.notes.selected)
	}
	m.noteKey("enter")

	// Malformed part span where End < Start or exceeds Text must not panic.
	r := content.Result{
		Text:    "abc",
		Locator: &content.Locator{Start: 10, End: 13},
		Parts: []content.Part{
			{Start: 12, End: 10, Link: &content.Link{Href: "#bad", Status: "resolved"}},
			{Start: 10, End: 99, Link: &content.Link{Href: "#overflow", Status: "resolved"}},
		},
	}
	links := linksIn(r)
	if len(links) != 2 {
		t.Fatalf("linksIn returned %d links, want 2", len(links))
	}
}

func TestGuidedHighlightUsesItemIndexNotCollidingPosition(t *testing.T) {
	m := newModel(context.Background(), app.New())
	m.color = false
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})

	doc := reader.New("epub-text/2", []content.Unit{{Index: 0}})
	alt := "Diagram"
	text := "Hello world."
	if err := doc.Append(content.Result{
		Text:    text,
		Locator: &content.Locator{Unit: 0, Start: 0, End: len(text), OffsetUnit: "utf8_bytes"},
		Gaps:    []content.Gap{{Element: "img", Offset: 0, Image: &content.GapImage{Source: "a.png", Alt: &alt}}},
	}); err != nil {
		t.Fatal(err)
	}
	doc.Finish()

	p := &pager{doc: doc, guided: true, rate: reader.DefaultRate}
	p.layout.Update(doc, 72)
	m.pager = p

	// Item 0 is Heading, Item 1 is Gap, Item 2 is Word("Hello"); all share Pos{0, 0}.
	// Selecting item 0 (Heading) must highlight ONLY the heading, not Gap or "Hello".
	p.word = 0
	var rows []string
	for _, line := range p.layout.Lines {
		rows = append(rows, m.pagerLineSpan(line, 0, 1, true))
	}
	joined := strings.Join(rows, "\n")
	if !strings.Contains(joined, "[Document 1 of 1]") {
		t.Fatalf("heading row was not highlighted when active:\n%s", joined)
	}
	if strings.Contains(joined, "[Hello]") {
		t.Fatalf("word sharing Pos{0,0} was falsely highlighted when heading was active:\n%s", joined)
	}

	// Selecting item 2 ("Hello") must highlight ONLY "Hello", not the heading or gap.
	p.word = 2
	rows = rows[:0]
	for _, line := range p.layout.Lines {
		rows = append(rows, m.pagerLineSpan(line, 2, 3, true))
	}
	joined = strings.Join(rows, "\n")
	if strings.Contains(joined, "[Document 1 of 1]") {
		t.Fatalf("heading was falsely highlighted when word was active:\n%s", joined)
	}
	if !strings.Contains(joined, "[Hello]") {
		t.Fatalf("active word was not highlighted:\n%s", joined)
	}
}

func TestPausedWaitingAdvancesCleanlyWhenChunkArrives(t *testing.T) {
	m := newModel(context.Background(), app.New())
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	doc := reader.New("epub-text/2", []content.Unit{{Index: 0}})
	first := "First sentence. "
	if err := doc.Append(content.Result{
		Text:         first,
		Locator:      &content.Locator{Unit: 0, Start: 0, End: len(first), OffsetUnit: "utf8_bytes"},
		Continuation: "tok1",
	}); err != nil {
		t.Fatal(err)
	}
	p := &pager{
		doc:            doc,
		guided:         true,
		playing:        false,
		waiting:        true,
		word:           len(doc.Items),
		request:        7,
		representation: "epub-text/2",
		rate:           reader.DefaultRate,
	}
	p.layout.Update(doc, 72)
	m.pager = p

	second := "Second sentence."
	m.pagerChunk(pagerChunk{
		request: 7,
		data: content.Result{
			Text:      second,
			Locator:   &content.Locator{Unit: 0, Start: len(first), End: len(first) + len(second), OffsetUnit: "utf8_bytes"},
			EndOfUnit: true,
		},
	})
	if p.waiting {
		t.Fatal("p.waiting stayed true after new chunk arrived while paused")
	}
	if p.playing {
		t.Fatal("paused navigation unexpectedly started playback")
	}
	if p.word >= len(p.doc.Items) || p.doc.Items[p.word].Text != "Second" {
		t.Fatalf("p.word = %d (%+v), want Second", p.word, p.doc.Items)
	}

	// cleanup() cancels active contexts without panicking.
	m.cleanup()
}
