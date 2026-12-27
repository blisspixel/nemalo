// Package tui presents shared operations in a keyboard-driven terminal interface.
package tui

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"runtime"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/charmbracelet/x/term"

	"charm.land/bubbles/v2/textinput"
	"charm.land/bubbles/v2/viewport"
	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/acquisition"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/inventory"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/present"
	"github.com/blisspixel/nemalo/internal/reader"
	"github.com/blisspixel/nemalo/internal/textsafe"
	"github.com/blisspixel/nemalo/internal/theme"
	"github.com/charmbracelet/x/ansi"
)

type result struct {
	id   int
	data any
	err  error
}

type model struct {
	ctx               context.Context
	service           app.Service
	input             textinput.Model
	secondary         textinput.Model
	secondaryFocused  bool
	intake            textinput.Model
	intakeFocused     bool
	collectionPending *app.CollectionAcquireRequest
	collectionReview  *collectionReview
	overlay           *overlay
	// plain keeps the linear layout for screen readers and magnifiers
	// (decision 0101); inputHint is the main field's unclipped hint.
	plain     bool
	inputHint string
	// library and doctor are the configured library and the scanner
	// availability report (decision 0102); neither is written.
	library string
	doctor  *app.Doctor
	// passageNext continues a passage search. It is empty when the page
	// finished the selection or the query changed.
	passageNext string
	// List interaction (decision 0103): a local filter, a pending network
	// page, the page end to select after a local page loads, and the last
	// frame's click regions.
	filter     *listFilter
	loadMore   more
	selectLast bool
	hits       []hit
	rowEntries []int
	// filterLine is the filter field's row in the content area (-1 when
	// none) and filterTop the content area's first row inside the panel.
	filterLine, filterTop int
	lastClick             rowClick
	clock                 func() time.Time
	// Feedback (decision 0104): when work started, what its service last
	// reported, the spinner frame, the session log, the current toast and
	// whether motion is reduced.
	started      time.Time
	progress     *progressState
	spin         int
	messages     []logEntry
	lastLogged   string
	logOpen      bool
	logTop       int
	toast        *toast
	reduceMotion bool
	// fieldRow is the screen row of the first form field; fieldAt holds each
	// input's row offset (-1 when hidden) and fieldX its value column.
	fieldRow, fieldCol int
	fieldAt, fieldX    [3]int
	assess             bool
	height             int
	width              int
	color              bool
	colorProfile       string
	theme              theme.Mode
	// outcome colours the status line. A key press clears it; a result,
	// or a refusal before any request, sets it from the operation itself.
	outcome               outcome
	largeBudget           bool
	collectionLargeBudget bool
	drafts                map[string]draft
	offset                int
	total                 int
	submittedInput        string
	submittedSecond       string
	viewport              viewport.Model
	report                string
	preview               viewport.Model
	entries               []entry
	selected              int
	resultsFocused        bool
	details               bool
	evidence              bool
	// panes cycles the wide layout: 0 follows the width, 1 hides the sidebar,
	// 2 hides the side details, 3 hides both (decision 0110).
	panes            int
	confirmKind      string
	confirmRoot      string
	confirmSource    string
	confirmReport    string
	confirmStatus    string
	initializeAction bool
	importAction     bool
	rescanAction     bool
	// cleanupPlan runs a cleanup preview; cleanupDigest, once reviewed, applies it.
	cleanupPlan   bool
	cleanupDigest string
	// restorePlan previews a restore of the cleanup ID in the source field;
	// restoreAction applies it after review.
	restorePlan, restoreAction bool
	// purgePlan previews a purge of the cleanup ID in the source field;
	// purgeDigest, once reviewed, applies exactly that plan.
	purgePlan   bool
	purgeDigest string
	// compactPlan previews lossless compaction; compactDigest applies it after review.
	compactPlan   bool
	compactDigest string
	mode          string
	source        string
	order         string
	catalog       string
	format        string
	status        string
	busy          bool
	id            int
	cancel        context.CancelFunc
	reader        readerState
	readAux       *readAux
	// pager, when open, fills the screen; closed is where it was closed.
	pager    *pager
	closed   *Closed
	pagerSeq int
	// initial is a command run at start, such as the reader's first fetch.
	initial         tea.Cmd
	downloadReview  *acquisition.Request
	recordingReview *acquisition.RecordingRequest
	// lastEvaluation lets a detected download offer the item's other files.
	lastEvaluation *discovery.Evaluation
	// covers holds decoded covers and the one image in the terminal.
	covers coverState
}

func newModel(ctx context.Context, service app.Service) *model {
	input := textinput.New()
	input.Prompt = ""
	input.CharLimit = 1000
	input.Placeholder = "Search books (sent to Open Library on Enter)"
	input.SetWidth(70)
	input.SetVirtualCursor(false)
	input.SetStyles(textinput.Styles{Cursor: textinput.CursorStyle{Blink: true}})
	secondary := textinput.New()
	secondary.Prompt = ""
	secondary.CharLimit = 1000
	secondary.SetWidth(70)
	secondary.SetVirtualCursor(false)
	secondary.SetStyles(textinput.Styles{Cursor: textinput.CursorStyle{Blink: true}})
	intake := textinput.New()
	intake.Prompt = ""
	intake.CharLimit = 1000
	intake.SetVirtualCursor(false)
	intake.SetStyles(textinput.Styles{Cursor: textinput.CursorStyle{Blink: true}})
	view := viewport.New(viewport.WithWidth(80), viewport.WithHeight(16))
	view.SoftWrap = true
	m := &model{ctx: ctx, service: service, input: input, secondary: secondary, intake: intake, width: 80, height: 25, theme: theme.ModeSystem, viewport: view, mode: "search", source: "openlibrary", format: "epub", drafts: map[string]draft{}, status: "Ready. Network activity only on explicit search/evaluation."}
	if g, ok := service.Providers["gutenberg"].(*discovery.Gutenberg); ok {
		m.catalog = g.Catalog
	}
	m.preview = viewport.New()
	m.preview.SoftWrap = true
	m.resize()
	return m
}

func (m *model) Init() tea.Cmd {
	return tea.Batch(m.input.Focus(), m.initial, tickAfter(idleInterval))
}

// Update handles one message, then records feedback: when work started or
// ended, a toast, and the session log (decision 0104).
func (m *model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	if _, ok := message.(tick); ok {
		return m, m.onTick()
	}
	// A text commit can spell a named key such as "enter". Route it to
	// the editor as literal text, never through shortcut dispatch.
	if key, ok := message.(tea.KeyPressMsg); ok && utf8.RuneCountInString(key.Text) > 1 {
		message = tea.PasteMsg{Content: key.Text}
	}
	if m.tooSmall() {
		// The size warning hides the form, results and any write review.
		// Keep cancellation and quitting available.
		switch msg := message.(type) {
		case tea.KeyPressMsg:
			if msg.Keystroke() != "esc" && msg.Keystroke() != "ctrl+c" {
				return m, nil
			}
		case tea.MouseMsg:
			return m, nil
		}
	}
	if _, ok := message.(tea.PasteMsg); ok {
		m.lastClick = rowClick{}
		m.loadMore = 0
		if m.tooSmall() || m.reviewing() || m.logOpen {
			return m, nil
		}
	}
	if key, ok := message.(tea.KeyPressMsg); ok {
		if m.toast != nil && m.toast.outcome == outcomeFailed {
			m.toast = nil
		}
		if m.logOpen {
			return m, m.logKey(key)
		}
	}
	wasBusy := m.busy
	model, cmd := m.update(message)
	m.afterUpdate(wasBusy, message)
	if sync := m.syncCover(); sync != nil {
		cmd = tea.Batch(cmd, sync)
	}
	return model, cmd
}

// noteNext adds the following action when the result's own summary still fits
// on the status line. A summary that is already long keeps its words.
func (m *model) noteNext(data any) {
	hint := ""
	switch v := data.(type) {
	case library.ImportResult:
		if v.Applied {
			hint = " Open Holdings, then r."
		}
	case discovery.Page:
		if len(v.Results) > 0 {
			hint = " F6, then e evaluates."
		}
	case discovery.Evaluation:
		if v.OpenAccess == nil && v.Access != discovery.OpenLibraryEditionList && len(v.Files) > 0 {
			word := "files"
			if len(v.Files) == 1 {
				word = "file"
			}
			short := fmt.Sprintf("%d %s. F6, then d reviews a download.", len(v.Files), word)
			if fitsStatus(m.status + " F6, then d reviews a download.") {
				hint = " F6, then d reviews a download."
			} else if fitsStatus(short) {
				m.status = short
			}
		}
	case library.ManagedPage:
		if v.Total > 0 {
			hint = " F6, then r reads or o opens."
		}
	}
	if hint != "" && fitsStatus(m.status+hint) {
		m.status += hint
	}
}

func (m *model) update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := message.(type) {
	case coverLoaded:
		m.coverLoaded(msg)
		return m, nil
	case coverSettled:
		m.coverSettled(msg)
		return m, nil
	case readAuxReply:
		m.acceptReadAux(msg)
		return m, nil
	case pagerChunk:
		return m, m.pagerChunk(msg)
	case contentsResult:
		m.contentsResult(msg)
		return m, nil
	case findResult:
		m.findResult(msg)
		return m, nil
	case findInputResult:
		p := m.pager
		if p != nil && p.session == msg.session && p.finder != nil && p.finder.editing && p.finder.request == msg.request {
			return m, m.findInput(msg.message)
		}
		return m, nil
	case tea.PasteMsg:
		if m.pager != nil && m.pager.finder != nil && m.pager.finder.editing {
			return m, m.findInput(msg)
		}
	case pagerTick:
		return m, m.pagerTick(msg)
	case pagerSpoken:
		return m, m.pagerSpoken(msg)
	case noteChunk:
		return m, m.noteChunk(msg)
	case pagerAux:
		m.pagerAuxResult(msg)
		return m, nil
	case tea.KeyPressMsg:
		m.lastClick = rowClick{}
		// Withdraw the network prompt before any shortcut can hide it,
		// including actions handled before browserKey.
		if m.loadMore != 0 && msg.String() != "enter" {
			m.loadMore = 0
			m.resize()
		}
		if m.readAux != nil {
			return m, m.readAuxKey(msg)
		}
		if m.pager != nil {
			if m.pager.finder != nil && m.pager.finder.editing {
				if msg.Code == 'c' && msg.Mod == tea.ModCtrl {
					m.closePager()
					return m, tea.Quit
				}
				return m, m.findInput(msg)
			}
			if msg.String() == "ctrl+c" {
				m.closePager()
				return m, tea.Quit
			}
			return m, m.pagerKey(msg.String())
		}
	}
	switch msg := message.(type) {
	case tea.MouseClickMsg:
		return m, m.mouse(msg)
	case tea.MouseWheelMsg:
		return m, m.mouse(msg)
	case tea.ColorProfileMsg:
		profile := msg.Profile.String()
		m.colorProfile = profile
		m.color = (profile == "ANSI" || profile == "ANSI256" || profile == "TrueColor") && os.Getenv("NO_COLOR") == "" && os.Getenv("TERM") != "dumb"
		if m.covers.protocol != "" && profile != "ANSI256" && profile != "TrueColor" {
			// Placeholder cells carry the image number as a 256-colour foreground.
			m.covers.protocol, m.covers.off = "", "not drawn with fewer than 256 colours"
		}
	case tea.WindowSizeMsg:
		m.lastClick = rowClick{}
		m.loadMore = 0
		m.hits = m.hits[:0]
		m.width = max(1, msg.Width)
		m.covers.resized = true
		m.height = msg.Height
		m.input.SetWidth(max(1, msg.Width-4))
		m.secondary.SetWidth(max(1, msg.Width-4))
		m.viewport.SetWidth(max(1, msg.Width-2))
		m.resize()
		m.layoutReadAux()
		if m.pager != nil {
			if m.pager.finder != nil {
				m.pager.finder.input.SetWidth(max(1, m.pagerWidth()-4))
			}
			m.pagerLayout()
			return m, tea.Batch(m.pagerMore(), resetResizedScreen())
		}
		return m, resetResizedScreen()
	case result:
		if msg.id != m.id {
			return m, nil
		}
		m.lastClick = rowClick{}
		m.busy = false
		if m.cancel != nil {
			m.cancel()
			m.cancel = nil
		}
		m.status = summary(msg.data)
		if msg.err == nil {
			m.noteNext(msg.data)
		}
		m.outcome = resultOutcome(msg.data, msg.err)
		if o, ok := msg.data.(homeOverview); ok {
			m.showOverview(o)
			m.resize()
			return m, nil
		}
		if value, ok := msg.data.(app.CollectionAcquireResult); ok {
			pending := m.collectionPending
			m.collectionPending = nil
			if msg.err == nil && pending != nil {
				m.showCollectionPreview(value, *pending)
				return m, nil
			}
		}
		// A cleanup preview with something to move becomes a review; Enter
		// applies exactly that plan digest.
		if value, ok := msg.data.(library.CleanupResult); ok && msg.err == nil && !value.Applied && value.Move > 0 {
			m.confirmKind, m.confirmRoot, m.confirmSource, m.confirmReport, m.confirmStatus = "cleanup", value.Library, value.Folder, m.report, m.status
			m.cleanupDigest = value.Digest
			m.status = "Review cleanup. Enter moves the listed files to the holding area; Escape returns without moving."
			m.setReport(present.Cleanup(value) + "\nEnter moves exactly these entries. A changed folder refuses the plan. Restore with library restore.\n")
			m.viewport.GotoTop()
			m.resize()
			return m, nil
		}
		// A purge preview with held copies to remove becomes a review; Enter
		// applies exactly that plan digest.
		if value, ok := msg.data.(library.PurgeResult); ok && msg.err == nil && !value.Applied && value.Purge > 0 {
			m.confirmKind, m.confirmRoot, m.confirmSource, m.confirmReport, m.confirmStatus = "purge", value.Library, value.CleanupID, m.report, m.status
			m.purgeDigest = value.Digest
			m.status = "Review purge. Enter removes the listed held copies; Escape returns without removing anything."
			m.setReport(present.Purge(value) + "\nEnter removes exactly these held copies. The library keeps its own copy of each; a purged copy cannot be restored from the holding area.\n")
			m.viewport.GotoTop()
			m.resize()
			return m, nil
		}
		// A compaction preview becomes a review when changes or v2 upgrade remain;
		// Enter applies exactly that plan digest.
		if value, ok := msg.data.(library.CompactResult); ok && msg.err == nil && !value.Applied && !value.AlreadyCompacted && value.Plan != "" {
			m.confirmKind, m.confirmRoot, m.confirmSource, m.confirmReport, m.confirmStatus = "compact", value.Library, "", m.report, m.status
			m.compactDigest = value.Plan
			m.status = "Review compaction. Enter compacts holdings and upgrades to schema v2; Escape returns without writing."
			m.setReport(present.CompactResult(value) + "\nEnter applies this exact compaction plan.\n")
			m.viewport.GotoTop()
			m.resize()
			return m, nil
		}
		// A restore preview with files to return becomes a review.
		if value, ok := msg.data.(library.RestoreResult); ok && msg.err == nil && !value.Applied && value.Restore > 0 {
			m.confirmKind, m.confirmRoot, m.confirmSource, m.confirmReport, m.confirmStatus = "restore", value.Library, value.CleanupID, m.report, m.status
			m.status = "Review restore. Enter returns the listed files; Escape returns without writing."
			m.setReport(present.Restore(value) + "\nEnter restores exactly these files. Nothing in the folder is replaced.\n")
			m.viewport.GotoTop()
			m.resize()
			return m, nil
		}
		// After moving files, the source field holds the cleanup ID, so F9
		// previews undoing it.
		if value, ok := msg.data.(library.CleanupResult); ok && msg.err == nil && value.Applied && value.Moved > 0 {
			m.secondary.SetValue(value.CleanupID)
			m.submittedSecond = value.CleanupID
		}
		// A recording manifest is shown beside the holdings list, which stays.
		if value, ok := msg.data.(library.RecordingsResult); ok {
			m.status = "Recording manifest. Track order is declared by the source; no listening is recorded."
			if msg.err != nil {
				m.status = fmt.Sprintf("Recording manifest failed: %s", present.Error(msg.err))
			} else {
				m.setReport(present.Recordings(value))
				m.evidence = true
			}
			m.resize()
			return m, nil
		}
		if saved, ok := msg.data.(bookmarkSaveResult); ok {
			if msg.err != nil {
				m.bookmarkStatus(present.Error(msg.err))
			} else {
				m.bookmarkStatus(fmt.Sprintf("Saved unit %d, offset %d. Closing does not save a bookmark.", saved.mark.Unit, saved.mark.Offset))
			}
			if m.pager != nil {
				m.resize()
				return m, nil
			}
			m.resize()
			return m, nil
		}
		if raw, ok := msg.data.(bookmarkResumeResult); ok {
			msg.data = raw.resume
			dir := raw.dir
			value := raw.resume
			if value.Status == "restored" && value.Content != nil && value.Content.Locator != nil {
				wasOnly := m.reader.only
				if m.pager != nil {
					wasOnly = m.pager.only
					_ = m.closePager()
				}
				m.populate(nil)
				m.setReport(present.BookmarkResume(value.Status, value.Detail, value.Bookmark, value.Content))
				m.status = value.Detail
				m.viewport.GotoTop()
				m.remember(*value.Content)
				loc := value.Content.Locator
				switch value.Content.Representation {
				case "epub-text/2", "pdf-text/1", "pdf-layout/1":
					cmd := m.openPager(dir, dir, value.Bookmark.AssetID, value.Content.Representation, reader.Position{Unit: loc.Unit, Offset: loc.Start}, false, reader.DefaultRate)
					if m.pager != nil {
						m.pager.only = wasOnly
					}
					m.resize()
					return m, cmd
				case "epub-nav/1":
					if len(value.Content.Navigation) == 1 && len(value.Content.Navigation[0].Entries) == 1 && value.Bookmark.Cursor != "" {
						entry := value.Content.Navigation[0].Entries[0]
						cmd := m.openChapter(dir, dir, value.Bookmark.AssetID, value.Content.Navigation[0].Evidence, entry.Order, reader.Position{Unit: loc.Unit, Offset: loc.Start}, false)
						if m.pager != nil {
							m.pager.only = wasOnly
							m.pager.chapterCursor = value.Bookmark.Cursor
							m.pager.representationID = loc.RepresentationID
						}
						m.resize()
						return m, cmd
					}
				}
				m.resize()
				return m, nil
			}
			if m.pager != nil {
				status := value.Detail
				if msg.err != nil {
					status = present.Error(msg.err)
				}
				m.bookmarkStatus(status)
				m.resize()
				return m, nil
			}
		}
		if value, ok := msg.data.(app.BookmarkResume); ok {
			if msg.err != nil && value.Status == "" {
				// Fall through to the standard error path below so msg.err is never hidden.
			} else {
				m.populate(nil)
				m.setReport(present.BookmarkResume(value.Status, value.Detail, value.Bookmark, value.Content))
				m.status = value.Detail
				m.viewport.GotoTop()
				if value.Status == "restored" && value.Content != nil && value.Content.Locator != nil {
					m.remember(*value.Content)
					loc := value.Content.Locator
					switch value.Content.Representation {
					case "epub-text/2", "pdf-text/1", "pdf-layout/1":
						cmd := m.openPager(m.input.Value(), m.secondary.Value(), value.Bookmark.AssetID, value.Content.Representation, reader.Position{Unit: loc.Unit, Offset: loc.Start}, false, reader.DefaultRate)
						if m.pager != nil {
							m.pager.only = m.reader.only
						}
						m.resize()
						return m, cmd
					case "epub-nav/1":
						if len(value.Content.Navigation) == 1 && len(value.Content.Navigation[0].Entries) == 1 && value.Bookmark.Cursor != "" {
							entry := value.Content.Navigation[0].Entries[0]
							cmd := m.openChapter(m.input.Value(), m.secondary.Value(), value.Bookmark.AssetID, value.Content.Navigation[0].Evidence, entry.Order, reader.Position{Unit: loc.Unit, Offset: loc.Start}, false)
							if m.pager != nil {
								m.pager.only = m.reader.only
								m.pager.chapterCursor = value.Bookmark.Cursor
								m.pager.representationID = loc.RepresentationID
							}
							m.resize()
							return m, cmd
						}
					}
				}
				m.resize()
				return m, nil
			}
		}
		// Opening a copy leaves the holdings list and report in place.
		if value, ok := msg.data.(library.ExportResult); ok {
			m.status = fmt.Sprintf("Opened a verified read-only copy: %s", present.Exact(value.Path))
			if msg.err != nil {
				m.status = fmt.Sprintf("Open failed: %s", present.Error(msg.err))
			}
			m.resize()
			return m, nil
		}
		switch value := msg.data.(type) {
		case acquisition.Result:
			if msg.err == nil {
				m.status = acquisitionStatus(value.Antivirus, m.service.ScanGuidance(value.Antivirus, true))
				for _, mode := range []string{"check", "scan"} {
					d := m.drafts[mode]
					d.input = value.ContentPath
					m.drafts[mode] = d
				}
				if value.Output != "" {
					d := m.drafts["state"]
					d.second = value.Output
					m.drafts["state"] = d
				}
			}
		case acquisition.RecordingResult:
			if msg.err == nil {
				m.status = fmt.Sprintf("Downloaded %d track(s) to untrusted intake. Ingest the recording directory into a library to keep their order.", len(value.Tracks))
				if value.Output != "" {
					d := m.drafts["state"]
					d.second = value.Output
					m.drafts["state"] = d
				}
			}
		case discovery.Evaluation:
			if msg.err == nil {
				m.lastEvaluation = &value
				if value.Access == discovery.OpenLibraryEditionList {
					m.offset, m.total = value.EditionOffset, value.EditionCount
				} else {
					m.total = 0
				}
			}
		case discovery.Page:
			if msg.err == nil {
				m.offset, m.total = value.Offset, value.Total
			}
		case library.Page:
			if msg.err == nil {
				m.offset, m.total = value.Offset, value.Total
			}
		case library.ManagedPage:
			if msg.err == nil {
				m.offset, m.total = value.Offset, value.Total
			}
		case library.Snapshot:
			if msg.err == nil {
				m.seedLibraryForms(value.Output, value.Catalog.RootHint)
			}
		case content.Result:
			if msg.err == nil {
				if !m.reader.last.UnitsOnly && (value.Status == "partial_range" || value.Status == "complete_range") {
					req := m.reader.last
					m.reader.delivered = &req
				}
				m.remember(value)
				m.reader.next = value.Continuation
				m.reader.boundCatalog, m.reader.boundRoot = m.reader.last.Catalog, m.reader.last.Root
				switch value.Status {
				case "units_available":
					m.status = "Parts listed. F6, then p for pages or s for one word at a time."
					if value.Representation == "mpeg-audio/1" || value.Representation == "mp4-audio/1" {
						m.status = "Track listed. Enter reads a range. Audio is not played here."
					}
					if value.Representation == "epub-nav/1" {
						m.status = "Declared navigation. Enter reads one entry and stops at its declared end. Nothing is recorded."
					}
					if value.Representation == "epub-page-list/1" {
						m.status = "Declared page labels. Enter reads from one; p pages from it. Nothing is recorded."
					}
				case "no_page_list":
					m.status = "This EPUB declares no page labels. None are made up."
				case "ambiguous_label":
					m.status = "Several page markers carry that label. Choose one from the list."
				case "partial_range":
					m.status = "Bounded range delivered; continuation available."
				default:
					m.status = "Selected range delivered; no reading progress is recorded."
				}
			}
		}
		if msg.err != nil {
			m.bookmarkStatus(fmt.Sprintf("Incomplete: %s", present.Error(msg.err)))
		}
		if page, ok := msg.data.(app.PassageResult); ok {
			next := ""
			if msg.err == nil {
				next = page.Continuation
			}
			if m.mode == "passages" {
				m.passageNext = next
			} else {
				d := m.drafts["passages"]
				d.passage = next
				m.drafts["passages"] = d
			}
		}
		m.populate(msg.data)
		if m.selectLast && len(m.entries) > 0 {
			m.selectEntry(len(m.entries) - 1)
		}
		m.selectLast = false
		if msg.err != nil {
			m.populate(nil)
			m.evidence = true
		}
		if value, ok := msg.data.(acquisition.Result); ok && strings.HasPrefix(value.Status, "detected_") {
			m.offerOtherFiles(value)
		} else if ok && msg.err != nil && value.Output != "" && !value.Complete && m.lastEvaluation != nil && m.lastEvaluation.ID == m.submittedInput {
			// The packet is kept. Resume is offered only when a transfer record
			// and partial bytes exist; an early failure needs a new folder.
			m.populate(*m.lastEvaluation)
			m.evidence = true
			switch {
			case value.TransferRecorded && value.Transfer.Bytes > 0 && value.StrongValidator:
				m.status = fmt.Sprintf("Transfer stopped: %s. The packet was kept; select the same file and press d to review resuming it.", present.Error(msg.err))
			case value.TransferRecorded && value.Transfer.Bytes > 0:
				m.status = fmt.Sprintf("Transfer stopped: %s. The packet was kept. The source sent no strong validator, so it cannot be resumed. Start a new output.", present.Error(msg.err))
			default:
				m.status = fmt.Sprintf("Transfer stopped: %s. The packet was kept and has no transfer record. Start a new output.", present.Error(msg.err))
			}
		}
		data, err := textsafe.MarshalJSON(msg.data, true)
		switch value := msg.data.(type) {
		case acquisition.Result:
			data = []byte(present.Acquisition(value))
			if msg.err == nil && value.Complete && !strings.HasPrefix(value.Status, "detected_") {
				data = append(data, []byte("\n\n"+guideAfterDownload+"\n")...)
			}
		case acquisition.RecordingResult:
			data = []byte(present.Recording(value))
			if msg.err == nil && value.Complete {
				data = append(data, []byte("\n\n"+guideAfterDownload+"\n")...)
			}
		case library.State:
			data = []byte(present.LibraryState(value))
		case app.JobSnapshotResult:
			data = []byte(present.JobSnapshot(value))
			if msg.err == nil {
				m.status = "Recorded job observation at " + present.Line(value.Finished) + ". F10 refreshes."
				if value.Status != "observed" {
					m.status = "Incomplete recorded job observation at " + present.Line(value.Finished) + ". F10 refreshes."
				}
			}
		case library.CollectionStatusResult:
			data = []byte(present.CollectionStatus(value))
		case library.CollectionDiffResult:
			data = []byte(present.CollectionDiff(value))
		case library.ReadingListStatusResult:
			data = []byte(present.ReadingListStatus(value))
		case library.NotesListResult:
			data = []byte(present.NotesList(value))
		case app.CollectionAcquireResult:
			data = []byte(present.CollectionAcquire(value))
			if msg.err == nil && value.Applied {
				m.status = "Collection acquisition finished in untrusted intake. Ingest remains separate."
				if !value.Complete {
					m.status = "Collection acquisition incomplete. Started packets are retained; review the full report."
				}
			}
		case discovery.Evaluation:
			data = []byte(present.Evaluation(value))
		case library.Snapshot:
			data = []byte(present.Snapshot(value))
		case library.Page:
			// Cards keep each fact once; the full report keeps every
			// recorded assessment field and limitation (decision 0102).
			text := present.Holdings(value)
			for _, a := range value.Assets {
				if a.Health != nil {
					text += "\nRecorded assessment (historical) of " + present.Line(a.ID) + ":\n" + present.Health(*a.Health)
				}
			}
			data = []byte(text)
		case library.ManagedPage:
			data = []byte(present.ManagedHoldings(value))
		case library.ExportResult:
			data = []byte(present.Export(value))
		case library.IngestResult:
			data = []byte(present.Ingest(value))
		case library.CleanupResult:
			data = []byte(present.Cleanup(value))
		case library.LibraryCheck:
			data = []byte(present.LibraryCheck(value))
		case library.RestoreResult:
			data = []byte(present.Restore(value))
		case library.PurgeResult:
			data = []byte(present.Purge(value))
		case library.CompactResult:
			data = []byte(present.CompactResult(value))
		case library.Audit:
			data = []byte(present.Audit(value))
		case library.ImportResult:
			data = []byte(present.Import(value))
			if msg.err == nil && value.Applied {
				data = append(data, []byte("\n\n"+guideAfterImport+"\n")...)
			}
		case library.ManagedAudit:
			data = []byte(present.ManagedAudit(value))
		case library.RescanResult:
			data = []byte(present.Rescan(value))
		case assessment.Report:
			data = []byte(present.Health(value))
		case discovery.Page:
			if msg.err != nil {
				data = nil
			} else {
				data = []byte(present.Search(value))
			}
		case inventory.Report:
			data = []byte(present.Inventory(value))
		case app.PassageResult:
			data = []byte(present.Passages(value))
		case content.Result:
			data = []byte(present.Content(value))
		}
		if err != nil {
			m.status = fmt.Sprintf("Output error: %s", present.Error(err))
			m.outcome = outcomeFailed
			m.setReport("")
		} else {
			if msg.err != nil {
				data = append([]byte(fmt.Sprintf("Operation error: %s\n\n", present.Error(msg.err))), data...)
			}
			m.setReport(string(data))
			m.viewport.GotoTop()
		}
		m.resize()
		if !m.resultsFocused && !m.input.Focused() && !m.secondary.Focused() && !m.intake.Focused() {
			return m, m.focusForm()
		}
	case tea.KeyPressMsg:
		m.outcome = outcomeNone
		if m.collectionReview != nil {
			return m, m.confirmCollection(msg)
		}
		if m.reviewingDownload() {
			return m, m.confirmDownload(msg)
		}
		if m.confirmRoot != "" {
			return m, m.confirmInitialization(msg)
		}
		if m.overlay != nil {
			return m, m.overlayKey(msg)
		}
		if msg.Keystroke() == "ctrl+\\" {
			m.cyclePanes()
			return m, nil
		}
		if msg.Keystroke() == "ctrl+t" {
			m.cycleTheme()
			return m, nil
		}
		if m.filter != nil && m.filter.editing && !m.busy {
			return m, m.filterKey(msg)
		}
		if msg.Keystroke() == "ctrl+o" && !m.busy {
			m.openOverlay(palette)
			return m, nil
		}
		// List-only keys never take a key typed into a field (decision 0101).
		if m.resultsFocused && !m.busy {
			switch msg.String() {
			case "space":
				if len(m.entries) > 0 {
					m.openOverlay(itemMenu)
				}
				return m, nil
			case "?":
				m.openOverlay(helpView)
				return m, nil
			case ":":
				m.openOverlay(palette)
				return m, nil
			case "L":
				m.openLog()
				return m, nil
			}
		}
		if m.mode == "read" && !m.busy {
			switch msg.Keystroke() {
			case "f2":
				return m, m.openReadAux(true)
			case "f4":
				return m, m.openReadAux(false)
			}
		}
		if msg.String() == "f7" && m.mode == "state" && !m.busy {
			m.requestInitialization()
			return m, nil
		}
		if msg.String() == "f8" && m.mode == "state" && !m.busy {
			m.requestImport()
			return m, nil
		}
		if msg.String() == "f8" && m.mode == "collections" {
			return m, m.requestCollectionPreview()
		}
		if msg.String() == "ctrl+r" && m.mode == "state" && !m.busy {
			m.requestRescan()
			return m, nil
		}
		if msg.String() == "f9" && m.mode == "state" && !m.busy {
			return m, m.requestCleanup()
		}
		if msg.String() == "ctrl+p" && m.mode == "state" && !m.busy {
			return m, m.requestPurge()
		}
		if msg.String() == "ctrl+k" && m.mode == "state" && !m.busy {
			return m, m.requestCompact()
		}
		if msg.String() == "f10" && (m.mode == "state" || m.mode == "jobs") {
			return m, m.observeJobs()
		}
		if handled, cmd := m.browserKey(msg.String()); handled {
			return m, cmd
		}
		if strings.HasPrefix(msg.String(), "alt+") {
			for i, name := range modes {
				if msg.String() == "alt+"+modeShortcut(i) && !m.busy {
					return m, m.switchMode(name)
				}
			}
		}
		switch msg.String() {
		case "f4":
			if (m.mode == "holdings" || m.mode == "passages") && !m.busy {
				formats := []string{"epub", "pdf", "mp3", "m4b", "m4a", "all"}
				for i, format := range formats {
					if format == m.format {
						m.format = formats[(i+1)%len(formats)]
						break
					}
				}
				m.offset, m.total = 0, 0
				m.setReport("")
				m.populate(nil)
				if m.mode == "passages" {
					m.passageNext = ""
					m.status = "Format filter changed. Press Enter to search again."
				} else {
					m.status = "Format filter changed. Press Enter to load holdings."
				}
				m.resize()
			}
			return m, nil
		case "f3":
			if !m.busy && m.mode == "collections" {
				m.collectionLargeBudget = !m.collectionLargeBudget
			}
			if !m.busy && (m.mode == "inspect" || m.mode == "snapshot" || m.mode == "audit") {
				m.largeBudget = !m.largeBudget
			}
			if !m.busy && m.mode == "search" && m.source == "archive" {
				orders := []string{discovery.OrderRelevance, discovery.OrderDownloads, discovery.OrderIdentifier}
				for i, order := range orders {
					if order == m.searchOrder() {
						m.order = orders[(i+1)%len(orders)]
						break
					}
				}
				m.offset, m.total = 0, 0
				m.setReport("")
				m.populate(nil)
				m.status = "Archive result order: " + m.order + ". Press Enter to search."
				m.resize()
			}
			if !m.busy && m.mode == "search" && m.source == "gutenberg" {
				orders := []string{discovery.OrderRelevance, discovery.OrderIdentifier}
				for i, order := range orders {
					if order == m.searchOrder() {
						m.order = orders[(i+1)%len(orders)]
						break
					}
				}
				m.offset, m.total = 0, 0
				m.setReport("")
				m.populate(nil)
				m.status = "Gutenberg result order: " + m.order + ". Press Enter to read the local catalog."
				m.resize()
			}
			return m, nil
		case "ctrl+right", "ctrl+left":
			return m, m.turnPage(msg.String() == "ctrl+right")
		case "f2":
			if m.mode == "search" && !m.busy {
				sources := []string{"openlibrary", "archive", "gutenberg", "openalex", "librivox", "europepmc"}
				next := sources[0]
				for i, source := range sources {
					if source == m.source {
						next = sources[(i+1)%len(sources)]
						break
					}
				}
				m.source = next
				m.order = discovery.OrderRelevance
				m.offset, m.total = 0, 0
				m.setReport("")
				m.populate(nil)
				if m.source == "gutenberg" {
					m.status = "Ready. Search provider: Gutenberg catalog. Enter reads the local catalog. The website is not queried."
					m.resize()
					return m, nil
				}
				m.status = "Ready. Search provider: " + searchProviderLabel(m.source) + ". Enter searches that provider on the network."
				if m.secondaryFocused {
					m.secondaryFocused = false
					m.secondary.Blur()
					if !m.resultsFocused {
						cmd := m.input.Focus()
						m.resize()
						return m, cmd
					}
				}
				m.resize()
			}
			return m, nil
		case "ctrl+n":
			if !m.form() || m.busy {
				return m, nil
			}
			if m.mode == "collections" {
				return m, m.nextCollectionField()
			}
			m.secondaryFocused = !m.secondaryFocused
			m.resultsFocused = false
			m.resize()
			if m.secondaryFocused {
				m.input.Blur()
				return m, m.secondary.Focus()
			}
			m.secondary.Blur()
			return m, m.input.Focus()
		case "ctrl+a":
			if m.mode == "snapshot" && !m.busy {
				m.assess = !m.assess
				return m, nil
			}
		case "ctrl+c":
			if m.cancel != nil {
				m.cancel()
			}
			return m, tea.Quit
		case "esc":
			wasActive := m.busy || m.cancel != nil
			if m.cancel != nil {
				m.cancel()
				m.cancel = nil
			}
			m.id++
			m.collectionPending = nil
			m.busy = false
			if wasActive {
				m.status = "Cancelled. Any started download remains in its intake folder."
			} else {
				m.status = m.arrival()
			}
			m.resize()
			if !m.resultsFocused {
				return m, m.focusForm()
			}
			return m, nil
		case "tab", "shift+tab":
			if m.busy {
				return m, nil
			}
			step := 1
			if msg.String() == "shift+tab" {
				step = -1
			}
			order := steps()
			at := slices.Index(order, m.mode)
			return m, m.switchMode(order[(at+step+len(order))%len(order)])
		case "enter":
			return m, m.start(true)
		case "pgup", "pgdown":
			var cmd tea.Cmd
			if !m.evidence && len(m.entries) > 0 && (m.details || m.split(m.width)) {
				m.preview, cmd = m.preview.Update(msg)
			} else if !m.evidence && len(m.entries) > 0 && m.resultsFocused {
				step := max(1, m.viewport.Height()/3)
				if msg.String() == "pgup" {
					m.selectEntry(m.selected - step)
				} else {
					m.selectEntry(m.selected + step)
				}
			} else {
				m.viewport, cmd = m.viewport.Update(msg)
			}
			return m, cmd
		}
	}
	// The reader owns the screen. An unhandled message, including the
	// clear-screen command, must not reach the query field.
	if m.pager != nil {
		return m, nil
	}
	if m.readAux != nil {
		return m, nil
	}
	if m.busy {
		return m, nil
	}
	var cmd tea.Cmd
	if m.overlay != nil {
		m.overlay.query, cmd = m.overlay.query.Update(message)
		m.overlay.filter()
		return m, cmd
	}
	if m.filter != nil && m.filter.editing {
		return m, m.updateFilterInput(message)
	}
	if m.resultsFocused {
		return m, nil
	}
	if m.collectionReview != nil {
		return m, nil
	}
	if m.intakeFocused {
		m.intake, cmd = m.intake.Update(message)
	} else if m.secondaryFocused {
		m.secondary, cmd = m.secondary.Update(message)
	} else {
		m.input, cmd = m.input.Update(message)
	}
	return m, cmd
}

func (m *model) form() bool {
	if m.mode == "search" {
		return m.source == "gutenberg"
	}
	return m.mode == "snapshot" || m.mode == "holdings" || m.mode == "passages" || m.mode == "audit" || m.mode == "read" || m.mode == "evaluate" || m.mode == "state" || m.mode == "collections" || m.mode == "revisions" || m.mode == "readinglist" || m.mode == "notes"
}

// The pinned renderer's scrolling optimization can leave the previous screen
// height as a terminal scroll margin. Clearing alone preserves that margin:
// a taller frame then scrolls its own header away. Reset the physical region
// before asking the renderer to repaint the current frame.
func resetResizedScreen() tea.Cmd {
	return tea.Sequence(tea.Raw(ansi.SetTopBottomMargins(0, 0)), tea.ClearScreen)
}

func interactiveTerminal(in io.Reader, out io.Writer) bool {
	inFile, inOK := in.(*os.File)
	outFile, outOK := out.(*os.File)
	if !inOK || !outOK {
		return false
	}
	return term.IsTerminal(inFile.Fd()) && term.IsTerminal(outFile.Fd())
}

// Options are presentation choices. Plain keeps the linear layout; TERM=dumb
// selects it too.
type Options struct {
	Plain bool
	// Library is the configured library: it prefills fields and Home reads
	// its overview. Doctor reports scanner availability without running one.
	Library string
	Doctor  *app.Doctor
	// CoversOff is the configured switch that turns covers off.
	CoversOff bool
	// Theme selects the appearance: system (default), light, or dark.
	Theme string
}

func (m *model) cycleTheme() {
	if m.busy || m.reviewing() || m.overlay != nil || m.logOpen {
		return
	}
	m.theme = theme.Next(m.theme)
	m.outcome = outcomeNone
	m.status = fmt.Sprintf("Theme: %s (session only; set theme in config.json to persist).", m.theme)
	m.resize()
}

func (m *model) cleanup() {
	if m.cancel != nil {
		m.cancel()
		m.cancel = nil
	}
	if m.pager != nil {
		m.stopSpeech()
		if m.pager.cancel != nil {
			m.pager.cancel()
			m.pager.cancel = nil
		}
		if m.pager.notes != nil && m.pager.notes.cancel != nil {
			m.pager.notes.cancel()
			m.pager.notes.cancel = nil
		}
		m.closeContents()
		m.closeFind()
	}
}

func Run(ctx context.Context, service app.Service, in io.Reader, out io.Writer, options Options) error {
	if !interactiveTerminal(in, out) {
		return errors.New("tui requires an interactive terminal")
	}
	m := newModel(ctx, service)
	if mode, err := theme.Normalize(options.Theme); err == nil {
		m.theme = mode
	}
	m.plain = options.Plain || os.Getenv("TERM") == "dumb"
	m.reduceMotion = m.plain || os.Getenv("NEMALO_REDUCE_MOTION") != ""
	m.covers.protocol, m.covers.off = coverProtocol(os.Getenv, m.plain, options.CoversOff, runtime.GOOS == "windows")
	m.initial = m.configure(options)
	defer m.cleanup()
	_, err := tea.NewProgram(m, tea.WithContext(ctx), tea.WithInput(in), tea.WithOutput(out)).Run()
	if release := m.releaseCover(); release != "" {
		_, _ = io.WriteString(out, release)
	}
	return err
}
