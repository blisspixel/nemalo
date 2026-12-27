package tui

import (
	"context"
	"errors"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave73PDFRepresentationAndBookmarkErrorWithOpenPager(t *testing.T) {
	lib := t.TempDir()
	asset := "sha256:" + strings.Repeat("a", 64)

	m := newModel(context.Background(), app.Service{})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.mode = "read"
	m.input.SetValue(lib)
	m.secondary.SetValue(lib)
	m.reader = readerState{
		asset:          asset,
		representation: "pdf-layout/1",
	}

	if cmd := m.startRead(false, 0, "", false); cmd == nil {
		t.Fatal("expected startRead with pdf-layout/1 to return fetch cmd")
	}
	if m.reader.representation != "pdf-layout/1" || m.reader.last.Representation != "pdf-layout/1" {
		t.Fatalf("expected pdf-layout/1 preserved, got state=%q last=%q", m.reader.representation, m.reader.last.Representation)
	}
	m.busy = false
	m.cancel = nil

	if cmd := m.listPages(); cmd != nil || !strings.Contains(m.status, "printed labels are in its units") {
		t.Fatalf("expected PDF page-list refusal for pdf-layout/1, got cmd=%v status=%q", cmd != nil, m.status)
	}
	if cmd := m.listNavigation(); cmd != nil || !strings.Contains(m.status, "Declared navigation is an EPUB contents list") {
		t.Fatalf("expected PDF contents-list refusal for pdf-layout/1, got cmd=%v status=%q", cmd != nil, m.status)
	}

	// Verify bookmarkSaveResult error with an open pager updates pager notice
	// and does not corrupt underlying browser state or close the pager.
	m.entries = []entry{{title: "Browser Entry"}}
	m.report = "browser report"
	m.pager = &pager{asset: asset, representation: "epub-text/2", catalog: lib, root: lib}
	m.busy = true
	m.id++
	m.Update(result{id: m.id, data: bookmarkSaveResult{}, err: errors.New("save failed")})
	if m.pager == nil {
		t.Fatal("expected pager to remain open after bookmark save error")
	}
	if !strings.Contains(m.pager.notice, "save failed") {
		t.Fatalf("expected pager notice to include bookmark save error, got %q", m.pager.notice)
	}
	if len(m.entries) != 1 || m.entries[0].title != "Browser Entry" || m.report != "browser report" {
		t.Fatalf("expected browser state preserved, got entries=%+v report=%q", m.entries, m.report)
	}
}

func TestWave73BookmarkResumeScopeCursorAndStandalonePager(t *testing.T) {
	lib := t.TempDir()
	otherLib := t.TempDir()
	asset := "sha256:" + strings.Repeat("b", 64)
	repID := "sha256:" + strings.Repeat("c", 64)

	m := newModel(context.Background(), app.Service{})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.mode = "read"
	m.input.SetValue(lib)
	m.secondary.SetValue(lib)
	m.reader = readerState{
		asset:          asset,
		representation: "epub-structure/1",
		last:           content.Request{Catalog: otherLib, Root: otherLib, Cursor: "stale-other-cursor"},
	}

	resumed := app.BookmarkResume{
		Status: "restored",
		Detail: "Restored location.",
		Bookmark: library.Bookmark{
			AssetID:        asset,
			Representation: "epub-structure/1",
			Cursor:         "bm-cursor",
		},
		Content: &content.Result{
			SchemaVersion:  1,
			Status:         "complete_range",
			AssetID:        asset,
			Representation: "epub-structure/1",
			Locator: &content.Locator{
				Unit:             1,
				Start:            12,
				RepresentationID: repID,
			},
		},
	}
	m.busy = true
	m.id++
	m.Update(result{id: m.id, data: bookmarkResumeResult{dir: lib, resume: resumed}})

	if m.pager == nil || m.pager.representation != "epub-text/2" {
		t.Fatalf("expected epub-structure/1 bookmark to open epub-text/2 pager, got %+v", m.pager)
	}
	if m.reader.markCatalog != lib || m.reader.markRoot != lib || m.reader.markCursor != "bm-cursor" {
		t.Fatalf("expected mark scope=%q cursor=%q, got catalog=%q root=%q cursor=%q", lib, "bm-cursor", m.reader.markCatalog, m.reader.markRoot, m.reader.markCursor)
	}

	// Standalone read (pager.only) resuming a non-paged representation keeps pager alive with status.
	m.pager.only = true
	prevPager := m.pager
	nonPaged := app.BookmarkResume{
		Status: "restored",
		Detail: "Audio position restored.",
		Bookmark: library.Bookmark{
			AssetID:        asset,
			Representation: "mpeg-audio/1",
		},
		Content: &content.Result{
			SchemaVersion:  1,
			Status:         "complete_range",
			AssetID:        asset,
			Representation: "mpeg-audio/1",
			Locator: &content.Locator{
				Unit:             0,
				Start:            0,
				RepresentationID: repID,
			},
		},
	}
	m.busy = true
	m.id++
	m.Update(result{id: m.id, data: bookmarkResumeResult{dir: lib, resume: nonPaged}})
	if m.pager != prevPager || !m.pager.only {
		t.Fatalf("expected standalone pager to stay open on non-paged resume, got %+v", m.pager)
	}
	if !strings.Contains(m.pager.notice, "cannot open in the text pager") {
		t.Fatalf("expected pager notice explaining non-paged resume, got %q", m.pager.notice)
	}
}
