package tui

import (
	"context"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/acquisition"
	"github.com/blisspixel/nemalo/internal/app"
)

func TestSizeWarningPreventsHiddenEditsAndConfirmation(t *testing.T) {
	m := newModel(context.Background(), app.Service{})
	m.Init()
	m.Update(tea.KeyPressMsg{Code: 'e', Text: "enter"})
	if m.busy || m.input.Value() != "enter" {
		t.Fatal("committed text was not inserted literally")
	}
	m.Update(tea.WindowSizeMsg{Width: 39, Height: 20})
	m.Update(tea.PasteMsg{Content: "hidden"})
	if m.input.Value() != "enter" {
		t.Fatal("paste changed a hidden field")
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 25})
	m.switchMode("state")
	m.input.SetValue(t.TempDir())
	m.Update(key(tea.KeyF7))
	if !m.reviewing() {
		t.Fatal("expected initialization review")
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 19})
	if _, cmd := m.Update(key(tea.KeyEnter)); cmd != nil || !m.reviewing() || m.busy {
		t.Fatal("Enter confirmed a hidden review")
	}
	m.Update(key(tea.KeyEscape))
	if m.reviewing() {
		t.Fatal("Escape did not cancel the review")
	}
	if _, cmd := m.Update(keyPress("ctrl+c")); cmd == nil {
		t.Fatal("Ctrl+C did not quit")
	}
}

func TestWriteReviewsIgnoreCommittedTextThatSpellsControlKeys(t *testing.T) {
	for _, kind := range []string{"collection", "file", "recording", "init", "import", "rescan", "cleanup", "restore", "purge"} {
		for _, text := range []string{"enter", "esc", "ctrl+c", "pgdown", "f7", "ctrl+r"} {
			t.Run(kind+"/"+text, func(t *testing.T) {
				m := newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{}, Scanner: contentsNoScanner{t}})
				root := t.TempDir()
				switch kind {
				case "collection":
					m.mode = "collections"
					m.collectionReview = &collectionReview{request: app.CollectionAcquireRequest{Library: root, Collection: "selection.json", Intake: "intake", Apply: true, Plan: "reviewed"}}
				case "file":
					m.downloadReview = &acquisition.Request{SourceID: "archive:one", File: "one.epub", Output: root}
				case "recording":
					m.recordingReview = &acquisition.RecordingRequest{SourceID: "archive:one", Format: "MP3", Output: root}
				default:
					m.mode = "state"
					m.confirmKind, m.confirmRoot, m.confirmSource = kind, root, "selected-source"
					m.cleanupDigest, m.purgeDigest = "reviewed", "reviewed"
				}
				collection, file, recording := m.collectionReview, m.downloadReview, m.recordingReview
				_, cmd := m.Update(tea.KeyPressMsg{Code: []rune(text)[0], Text: text})
				if cmd != nil || m.busy || m.collectionReview != collection || m.downloadReview != file || m.recordingReview != recording || (kind != "collection" && kind != "file" && kind != "recording" && m.confirmRoot != root) {
					t.Fatal("committed text became a write-review control", kind, text, m.busy, m.confirmRoot)
				}
			})
		}
	}
}
