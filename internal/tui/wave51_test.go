package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave51TUIPolishAndGuards(t *testing.T) {
	// NEMALO_COVERS=on overrides config off; NEMALO_COVERS=off overrides on.
	proto, _ := coverProtocol(func(k string) string {
		if k == "TERM" {
			return "xterm-kitty"
		}
		if k == "NEMALO_COVERS" {
			return "on"
		}
		return ""
	}, false, true, false)
	if proto != "kitty" {
		t.Fatalf("expected NEMALO_COVERS=on to override off=true, got %q", proto)
	}
	proto, reason := coverProtocol(func(k string) string {
		if k == "TERM" {
			return "xterm-kitty"
		}
		if k == "NEMALO_COVERS" {
			return "off"
		}
		return ""
	}, false, false, false)
	if proto != "" || reason != "covers are off" {
		t.Fatalf("expected NEMALO_COVERS=off to disable covers, got proto=%q reason=%q", proto, reason)
	}

	// BookmarkResume error with empty Status is not swallowed.
	m := newModel(context.Background(), app.Service{})
	m.busy = true
	m.id = 1
	m.update(result{id: 1, data: app.BookmarkResume{}, err: errors.New("boom resume")})
	if !strings.Contains(m.report, "boom resume") && !strings.Contains(m.status, "boom resume") {
		t.Fatalf("expected BookmarkResume error to surface, status=%q report=%q", m.status, m.report)
	}

	// Idle Escape restores arrival text rather than "Cancelled...".
	m.busy = false
	m.cancel = nil
	m.update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if strings.Contains(m.status, "Cancelled") {
		t.Fatalf("idle Esc should not show Cancelled, got %q", m.status)
	}

	// notesBody scrolls selected link into view; notesHelp distinguishes listing/reading.
	m.height = 7 // pagerBody() == 3
	m.pager = &pager{
		notes: &notesState{
			listing:  true,
			selected: 5,
			links: []noteLink{
				{label: "L0"}, {label: "L1"}, {label: "L2"}, {label: "L3"}, {label: "L4"}, {label: "L5"},
			},
		},
	}
	_, rows, _ := m.notesBody(40, "")
	joined := strings.Join(rows, "\n")
	if !strings.Contains(joined, "> ") || !strings.Contains(joined, "L5") {
		t.Fatalf("expected notesBody to scroll selected link L5 into view, got:\n%s", joined)
	}
	if strings.Join(notesHelp(true), "\n") == strings.Join(notesHelp(false), "\n") {
		t.Fatal("expected distinct help for notes listing vs reading")
	}

	// readingListEntries marks local read_offline entries with managed + format flags.
	rl := m.readingListEntries(library.ReadingListStatusResult{
		Entries: []library.ReadingListEntryStatus{{
			Entry:         library.ReadingListEntry{ID: "e1", Title: "Book", AssetID: "sha256:" + strings.Repeat("1", 64)},
			ActionState:   library.ReadingListActionReadOffline,
			HoldingFormat: "pdf",
		}},
	})
	if len(rl) != 1 || !rl[0].managed || !rl[0].pdf {
		t.Fatalf("expected managed pdf entry, got %+v", rl)
	}

	// nextCue suggests e for DOI and PMCID in search results.
	m.switchMode("search")
	m.resultsFocused = true
	m.entries = []entry{{sourceID: "doi:10.1000/xyz"}}
	if cue := m.nextCue(); !strings.Contains(cue, "e prepares Evaluate") {
		t.Fatalf("expected DOI cue, got %q", cue)
	}
	m.entries = []entry{{sourceID: "pmc:PMC12345"}}
	if cue := m.nextCue(); !strings.Contains(cue, "e prepares Evaluate") {
		t.Fatalf("expected PMCID cue, got %q", cue)
	}

	// homeLines keeps Journals warning line when truncated.
	m.switchMode("home")
	m.entries = []entry{{title: "Find"}}
	var summary []string
	for i := 0; i < 8; i++ {
		summary = append(summary, "row")
	}
	summary = append(summary, "Journals   schema v1, max 95% used; warning on operations.jsonl (>= 90%, Manage Ctrl+K compacts)")
	m.report = strings.Join(summary, "\n")
	got := m.homeLines(100, 10)
	joinedHome := strings.Join(got, "\n")
	if !strings.Contains(joinedHome, "Journals") || !strings.Contains(joinedHome, "F5 for full overview") {
		t.Fatalf("expected homeLines to retain Journals warning and F5 hint:\n%s", joinedHome)
	}
}
