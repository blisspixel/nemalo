package tui

import (
	"context"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/acquisition"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestHomeEmptyEnterOpensSelectedStart(t *testing.T) {
	m := newModel(context.Background(), app.Service{})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.switchMode("home")
	if m.mode != "home" || len(m.entries) == 0 || m.input.Value() != "" {
		t.Fatalf("unexpected initial home state: mode=%q entries=%d input=%q", m.mode, len(m.entries), m.input.Value())
	}
	wantStep := m.entries[0].step
	m.Update(key(tea.KeyEnter))
	if m.mode != wantStep {
		t.Fatalf("Enter on empty Home stayed on %q, want %q", m.mode, wantStep)
	}
}

func TestAcquisitionPrefillsManageSourceAndJKNavigatesList(t *testing.T) {
	m := newModel(context.Background(), app.Service{})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.switchMode("evaluate")
	m.id++
	m.Update(result{id: m.id, data: acquisition.Result{Output: "/tmp/intake-packet", ContentPath: "/tmp/intake-packet/content.epub", Antivirus: "not_scanned"}})
	if got := m.drafts["state"].second; got != "/tmp/intake-packet" {
		t.Fatalf("Manage source not prefilled after acquire: got %q", got)
	}

	// j/k navigate focused result lists alongside up/down.
	m.switchMode("search")
	m.entries = []entry{{title: "First", detail: "a"}, {title: "Second", detail: "b"}}
	m.resultsFocused = true
	m.selected = 0
	m.Update(keyPress("j"))
	if m.selected != 1 {
		t.Fatalf("j did not move selection down: %d", m.selected)
	}
	m.Update(keyPress("k"))
	if m.selected != 0 {
		t.Fatalf("k did not move selection up: %d", m.selected)
	}
}

func TestFitKeysDropsWholeHintsAndFindingsKeepCommas(t *testing.T) {
	narrow := fitKeys("Space/b page  j/k line  [ ] unit  c contents  / find", 34)
	if !strings.HasSuffix(narrow, "? keys  q close") {
		t.Fatalf("narrow fitKeys lost tail: %q", narrow)
	}
	// Must never chop a hint token mid-word (like "Space/b p  ? keys").
	body := strings.TrimSuffix(narrow, "  ? keys  q close")
	if body != "" && body != "Space/b page" && body != "Space/b page  j/k line" {
		t.Fatalf("fitKeys chopped mid-hint: %q", narrow)
	}

	// Findings containing commas must stay intact as one bullet per finding.
	m := newModel(context.Background(), app.Service{})
	m.switchMode("evaluate")
	size := int64(1024)
	m.populate(discovery.Evaluation{
		ID: "archive:test",
		Files: []discovery.OfferedFile{
			{Name: "book.epub", Format: "epub", Bytes: &size, Access: "downloadable", Findings: []string{"first, with comma", "second finding"}},
		},
	})
	if len(m.entries) != 1 || !strings.Contains(m.entries[0].detail, "first, with comma") {
		t.Fatalf("comma finding was split: %q", m.entries[0].detail)
	}
}

func TestWave8TUIFilterZeroMatchSummariesAndByteSize(t *testing.T) {
	// Zero-match local / filter must keep the filter bar visible rather than dumping viewport.
	m := newModel(context.Background(), app.Service{})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.switchMode("search")
	m.entries = []entry{{title: "Alpha", detail: "a"}, {title: "Beta", detail: "b"}}
	m.setReport("RAW REPORT SHOULD NOT REPLACE FILTER")
	m.resultsFocused = true
	m.Update(keyPress("/"))
	for _, r := range "zzzz" {
		m.Update(tea.KeyPressMsg{Code: r, Text: string(r)})
	}
	view := m.View().Content
	if !strings.Contains(view, "Filter") || !strings.Contains(view, "0 of 2") || !strings.Contains(view, "No matching items") {
		t.Fatalf("zero-match filter lost input bar:\n%s", view)
	}

	// byteSize formats GiB cleanly.
	if got := byteSize(3 << 29); got != "1.5 GiB" {
		t.Fatalf("byteSize(1.5 GiB) = %q", got)
	}

	// highlight safely skips byte-length-changing case folds like İ (U+0130).
	m.filter.input.SetValue("i")
	if got := m.highlight("İstanbul"); got != "İstanbul" {
		t.Fatalf("highlight corrupted multi-byte fold: %q", got)
	}

	// Typed summaries replace generic "Complete." fallback.
	edSum := summary(discovery.Evaluation{ID: "openlibrary:OL1W", Access: discovery.OpenLibraryEditionList, Editions: make([]discovery.Edition, 3), EditionCount: 10})
	if !strings.Contains(edSum, "3 editions of 10") {
		t.Fatalf("edition summary = %q", edSum)
	}
	diffSum := summary(library.CollectionDiffResult{Changed: true, Added: make([]library.CollectionPosition, 2)})
	if !strings.Contains(diffSum, "2 added") {
		t.Fatalf("diff summary = %q", diffSum)
	}
	auditSum := summary(library.ManagedAudit{Assets: 5, Matching: 4})
	if !strings.Contains(auditSum, "4 of 5") {
		t.Fatalf("audit summary = %q", auditSum)
	}
}
