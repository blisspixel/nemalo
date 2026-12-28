package tui

import (
	"context"
	"errors"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/present"
	"github.com/blisspixel/nemalo/internal/reader"
)

// saveBookmark records the on-screen source location, or the last delivered
// range when the pager is closed. It does not enable bookmarks and does not
// run on quit.
type bookmarkSaveResult struct {
	mark library.Bookmark
}

func (m *model) saveBookmark() tea.Cmd {
	if m.busy {
		return nil
	}
	dir, asset, representation, representationID, cursor := m.input.Value(), m.reader.asset, m.reader.markRepresentation, m.reader.markRepresentationID, m.reader.markCursor
	unit, offset, ok := m.reader.markUnit, m.reader.markOffset, m.reader.markOK && m.reader.markAsset == asset
	if m.pager != nil {
		dir, asset = m.pager.catalog, m.pager.asset
		representation, representationID = m.pager.representation, m.pager.representationID
		cursor = ""
		if at, posOK := m.pagerPosition(); posOK && representationID != "" {
			unit, offset, ok = at.Unit, at.Offset, true
		} else {
			ok = false
		}
		if m.pager.chapter && ok {
			token, err := content.NavigationCursor(asset, representationID, m.pager.navEvidence, m.pager.navOrder, unit, offset)
			if err != nil {
				m.bookmarkStatus("This declared entry has no exact location to save.")
				return nil
			}
			cursor = token
		}
		if m.pager.catalog != m.pager.root {
			m.bookmarkStatus("Bookmarks belong to an initialized library. Nothing was saved.")
			return nil
		}
	} else if m.input.Value() == "" || m.input.Value() != m.secondary.Value() {
		m.bookmarkStatus("Bookmarks belong to an initialized library. Use that directory as both catalog and root.")
		return nil
	} else if ok && (m.reader.markCatalog != dir || m.reader.markRoot != dir) {
		// Identical bytes can belong to independent libraries. Editing
		// both fields must not transfer the last delivered location.
		m.bookmarkStatus("Inputs changed. Retrieve a location in this library first. Nothing was saved.")
		return nil
	}
	if !ok || asset == "" || representation == "" || representationID == "" {
		m.bookmarkStatus("Retrieve a source location, then press m to save it. Nothing was saved.")
		return nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	m.id++
	id, service := m.id, m.service
	request := app.BookmarkSave{
		Library: dir, AssetID: asset, Representation: representation, RepresentationID: representationID,
		Unit: unit, Offset: offset, Cursor: cursor,
	}
	m.busy = true
	m.bookmarkStatus("Saving this location. Closing does not save a bookmark.")
	return func() tea.Msg {
		st, err := service.LibraryStatus(ctx, dir)
		if err != nil || st.Status != "initialized" {
			return result{id: id, data: bookmarkSaveResult{}, err: errors.New("bookmarks belong to an initialized library; nothing was saved")}
		}
		mark, err := service.SaveBookmark(ctx, request)
		if err != nil {
			return result{id: id, data: bookmarkSaveResult{}, err: err}
		}
		return result{id: id, data: bookmarkSaveResult{mark: mark}}
	}
}

type bookmarkResumeResult struct {
	dir    string
	resume app.BookmarkResume
}

// restoreBookmark opens the saved location for the current asset. It does not
// run when a book is merely selected or when the reader closes.
func (m *model) restoreBookmark() tea.Cmd {
	if m.busy {
		return nil
	}
	dir, asset := m.input.Value(), m.reader.asset
	if m.pager != nil {
		dir, asset = m.pager.catalog, m.pager.asset
		if m.pager.catalog != m.pager.root {
			m.bookmarkStatus("Bookmarks belong to an initialized library. Nothing was opened.")
			return nil
		}
	} else if m.input.Value() == "" || m.input.Value() != m.secondary.Value() {
		m.bookmarkStatus("Bookmarks belong to an initialized library. Use that directory as both catalog and root.")
		return nil
	}
	if asset == "" {
		m.bookmarkStatus("Select an asset before restoring a bookmark.")
		return nil
	}
	ctx, cancel := context.WithCancel(m.ctx)
	m.cancel = cancel
	m.id++
	id, service := m.id, m.service
	m.busy = true
	m.reader.delivered = nil
	m.bookmarkStatus("Restoring the saved location. Nothing else is recorded.")
	return func() tea.Msg {
		data, err := service.ResumeBookmark(ctx, dir, asset)
		return result{id: id, data: bookmarkResumeResult{dir: dir, resume: data}, err: err}
	}
}

// bookmarkStatus is visible in the pager, which replaces the browser status line.
func (m *model) bookmarkStatus(status string) {
	m.status = status
	if m.pager != nil {
		m.pager.notice = status
	}
	m.resize()
}

func (m *model) applyBookmarkResume(catalog, root string, value app.BookmarkResume) (tea.Cmd, bool) {
	loc := value.Content.Locator
	var targetRep string
	navEntry := false
	switch value.Content.Representation {
	case "epub-text/2", "epub-structure/1", "epub-page-list/1", "pdf-text/1", "pdf-layout/1":
		targetRep = value.Content.Representation
		if targetRep == "epub-structure/1" || targetRep == "epub-page-list/1" {
			targetRep = "epub-text/2"
		}
	case "epub-nav/1":
		if len(value.Content.Navigation) != 1 || len(value.Content.Navigation[0].Entries) != 1 || value.Bookmark.Cursor == "" {
			return nil, false
		}
		navEntry = true
	default:
		return nil, false
	}

	wasOnly := m.reader.only
	if m.pager != nil {
		wasOnly = m.pager.only
		_ = m.closePager()
	}
	m.populate(nil)
	m.setReport(present.BookmarkResume(value.Status, value.Detail, value.Bookmark, value.Content))
	m.status = value.Detail
	m.viewport.GotoTop()
	m.rememberAt(*value.Content, catalog, root, value.Bookmark.Cursor, "", 0)

	if navEntry {
		entry := value.Content.Navigation[0].Entries[0]
		cmd := m.openChapter(catalog, root, value.Bookmark.AssetID, value.Content.Navigation[0].Evidence, entry.Order, reader.Position{Unit: loc.Unit, Offset: loc.Start}, false)
		if m.pager != nil {
			m.pager.only = wasOnly
			m.pager.chapterCursor = value.Bookmark.Cursor
			m.pager.representationID = loc.RepresentationID
		}
		return cmd, true
	}
	cmd := m.openPager(catalog, root, value.Bookmark.AssetID, targetRep, reader.Position{Unit: loc.Unit, Offset: loc.Start}, false, reader.DefaultRate)
	if m.pager != nil {
		m.pager.only = wasOnly
	}
	return cmd, true
}
