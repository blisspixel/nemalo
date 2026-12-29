package tui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestPendingPurgeKeepsConfirmationVisible(t *testing.T) {
	for _, plain := range []bool{false, true} {
		for _, width := range []int{40, 80} {
			m := newModel(t.Context(), app.Service{})
			m.plain, m.reduceMotion = plain, plain
			m.Update(tea.WindowSizeMsg{Width: width, Height: 20})
			m.switchMode("state")
			m.busy = true
			m.toast = &toast{outcome: outcomeOK, text: "Done: previous action"}
			m.Update(result{id: m.id, data: library.PurgeResult{Library: "example", Purge: 1, Digest: "plan"}})
			view := m.View().Content
			if !m.reviewing() || m.toast != nil || strings.Contains(view, "Messages") || !strings.Contains(view, "Enter purge  Esc back") {
				t.Fatalf("plain=%t width=%d: missing review controls:\n%s", plain, width, view)
			}
			if width == 40 && !strings.Contains(view, "Review purge.\nEnter confirms. Esc cancels.") {
				t.Fatalf("narrow review instructions:\n%s", view)
			}
			m.Update(keyPress("L"))
			if m.logOpen || !m.reviewing() || m.purgeDigest != "plan" {
				t.Fatal("shortcut escaped the pending review")
			}
			m.Update(key(tea.KeyEscape))
			if m.busy || m.reviewing() || m.purgeDigest != "" {
				t.Fatal("Escape did not abandon the plan")
			}
			m.Update(key(tea.KeyF6))
			m.Update(keyPress("L"))
			if !m.logOpen || !strings.Contains(m.View().Content, "Info  Review purge") {
				t.Fatalf("pending purge not logged as guidance:\n%s", m.View().Content)
			}
		}
	}
}

func TestNarrowCollectionReviewNamesDownload(t *testing.T) {
	m := newModel(t.Context(), app.Service{})
	m.Update(tea.WindowSizeMsg{Width: 40, Height: 20})
	m.switchMode("collections")
	m.busy = true
	m.collectionPending = &app.CollectionAcquireRequest{}
	m.Update(result{id: m.id, data: app.CollectionAcquireResult{PlanDigest: "plan", Steps: []app.CollectionStep{{Action: app.StepAcquire}}}})
	if !m.reviewing() || m.toast != nil || !strings.Contains(m.View().Content, "Enter allows download. Esc cancels.") {
		t.Fatalf("missing transfer decision:\n%s", m.View().Content)
	}
	m.Update(key(tea.KeyEscape))
	if m.busy || m.reviewing() || !strings.Contains(m.status, "No acquisition started") {
		t.Fatal("Escape did not return to offline preview")
	}
}
