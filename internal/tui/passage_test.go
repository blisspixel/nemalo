package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestPassageHitOpensTheReaderWithoutABookmark(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	held := holdTUIBook(t, ctx, root, "book.epub", plainEPUB(t, "The word kelpwort stays in the file."))
	m := newModel(ctx, app.Service{})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.switchMode("passages")
	m.input.SetValue(root)
	m.secondary.SetValue("kelpwort")
	m.format = "all"
	run(m, m.start(true))
	if m.busy || len(m.entries) != 1 || !m.entries[0].passage || m.entries[0].sourceID != held.AssetID || m.entries[0].passageOffset < 0 {
		t.Fatal(m.status, m.entries)
	}
	if !strings.Contains(m.status, "1 passage") {
		t.Fatal(m.status)
	}
	m.resultsFocused = true
	before := m.entries[0]
	run(m, m.openPassage())
	if m.pager == nil || m.pager.asset != held.AssetID || m.pager.representation != before.passageRepresentation || m.pager.start.Unit != before.passageUnit || m.pager.start.Offset != before.passageOffset {
		t.Fatal("pager", m.pager)
	}
	if _, err := os.Stat(filepath.Join(root, ".nemalo", "bookmarks.jsonl")); !os.IsNotExist(err) {
		t.Fatal("search or open wrote a bookmark", err)
	}
}

func TestPassageTUIUsesGraphemeSpanContractAndExplicitNoHitControl(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	body := "e\u0301 x ...... \u00e9 x"
	held := holdTUIBook(t, ctx, root, "canon.epub", plainEPUB(t, body))
	m := newModel(ctx, app.Service{})
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	m.switchMode("passages")
	m.input.SetValue(root)
	m.format = "all"

	for _, tc := range []struct {
		query, wantBytes string
	}{
		{"\u00e9", "Bytes 0..3"},
		{"\u00e9 x", "Bytes 0..5"},
	} {
		m.secondary.SetValue(tc.query)
		run(m, m.start(true))
		if m.busy || len(m.entries) != 1 || !m.entries[0].passage || m.entries[0].sourceID != held.AssetID || m.entries[0].passageOffset != 0 {
			t.Fatalf("query %q: status=%q entries=%+v", tc.query, m.status, m.entries)
		}
		if !strings.Contains(m.entries[0].summary, "e\u0301 x") || !strings.Contains(m.entries[0].detail, tc.wantBytes) {
			t.Fatalf("query %q: summary=%q detail=%q want %q", tc.query, m.entries[0].summary, m.entries[0].detail, tc.wantBytes)
		}
		m.resultsFocused = true
		run(m, m.openPassage())
		if m.pager == nil || m.pager.asset != held.AssetID || m.pager.start.Unit != 0 || m.pager.start.Offset != 0 {
			t.Fatalf("query %q: pager=%+v", tc.query, m.pager)
		}
		m.pager = nil
		m.resultsFocused = false
	}

	// Explicit no-hit control: accentless "e x" must not match NFD/NFC accented text.
	m.secondary.SetValue("e x")
	run(m, m.start(true))
	if m.busy || len(m.entries) != 0 || m.status != "No passages. The selection was fully searched." {
		t.Fatalf("no-hit control: status=%q entries=%+v", m.status, m.entries)
	}
	if _, err := os.Stat(filepath.Join(root, ".nemalo", "bookmarks.jsonl")); !os.IsNotExist(err) {
		t.Fatal("search or open wrote a bookmark", err)
	}
}
