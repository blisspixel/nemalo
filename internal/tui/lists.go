package tui

import (
	"fmt"
	"strings"
	"time"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

// List interaction (decision 0103): aligned columns, a local filter that
// narrows on each keystroke, paging that continues past the ends, and mouse
// selection in the panel layout. Local work may follow a key or a click; a
// network page waits for its own Enter.

// listFilter narrows the loaded results without a request. all is the list
// as loaded and before its selection when the filter opened.
type listFilter struct {
	input   textinput.Model
	all     []entry
	before  int
	editing bool
}

// more is a pending network page: +1 next, -1 previous, 0 none.
type more int

func (m *model) openFilter() tea.Cmd {
	// The editor belongs to the list, never behind a detail or report view.
	m.details, m.evidence = false, false
	if m.filter == nil {
		in := textinput.New()
		in.Prompt = ""
		in.CharLimit = 200
		in.Placeholder = "type to narrow this page; Esc restores it"
		in.SetVirtualCursor(false)
		in.SetStyles(textinput.Styles{Cursor: textinput.CursorStyle{Blink: true}})
		m.filter = &listFilter{input: in, all: m.entries, before: m.selected}
	}
	m.filter.editing = true
	m.loadMore = 0
	m.status = "Filter this page offline. Enter keeps it. Esc restores the list."
	m.resize()
	return m.filter.input.Focus()
}

// clearFilter restores the full list and the selection it had.
func (m *model) clearFilter() {
	if m.filter == nil {
		return
	}
	before := m.filter.before
	m.entries, m.filter = m.filter.all, nil
	m.selectEntry(before)
	m.status = "Filter cleared. The full page is shown."
	m.resize()
}

func (m *model) filterKey(msg tea.KeyPressMsg) tea.Cmd {
	f := m.filter
	switch msg.String() {
	case "esc":
		m.clearFilter()
		return nil
	case "enter":
		f.editing = false
		f.input.Blur()
		m.status = fmt.Sprintf("Filter kept: %d of %d on this page. / edits. Esc restores.", len(m.entries), len(f.all))
		m.resize()
		return nil
	case "up":
		m.selectEntry(m.selected - 1)
		return nil
	case "down":
		m.selectEntry(m.selected + 1)
		return nil
	case "ctrl+c":
		if m.cancel != nil {
			m.cancel()
		}
		return tea.Quit
	}
	return m.updateFilterInput(msg)
}

func (m *model) updateFilterInput(msg tea.Msg) tea.Cmd {
	f := m.filter
	before := f.input.Value()
	var cmd tea.Cmd
	f.input, cmd = f.input.Update(msg)
	if f.input.Value() != before {
		m.applyFilter()
	}
	return cmd
}

// applyFilter keeps the entries whose title or summary contains the query,
// ignoring case, in their loaded order.
func (m *model) applyFilter() {
	f := m.filter
	q := strings.ToLower(f.input.Value())
	var kept []entry
	for _, e := range f.all {
		if q == "" || strings.Contains(strings.ToLower(e.title+" "+e.summary), q) {
			kept = append(kept, e)
		}
	}
	m.entries = kept
	m.selectEntry(0)
	m.resize()
}

// filterRow is the filter field and how much of the page it keeps.
func (m *model) filterRow(width int) string {
	f := m.filter
	label := "Filter "
	count := fmt.Sprintf("  %d of %d", len(m.entries), len(f.all))
	// The input draws one cell past its width for the cursor.
	f.input.SetWidth(max(1, width-lipgloss.Width(label)-lipgloss.Width(count)-3))
	marker := " "
	if f.editing {
		marker = ">"
	}
	return marker + " " + label + f.input.View() + m.paint(count, muted, false)
}

// highlight paints the first match of the filter in a row.
func (m *model) highlight(row string) string {
	if m.filter == nil || m.filter.input.Value() == "" {
		return row
	}
	q := m.filter.input.Value()
	lowerRow, lowerQ := strings.ToLower(row), strings.ToLower(q)
	if len(lowerRow) != len(row) || len(lowerQ) != len(q) {
		return row
	}
	i := strings.Index(lowerRow, lowerQ)
	if i < 0 || i+len(q) > len(row) {
		return row
	}
	return row[:i] + m.paint(row[i:i+len(q)], accent, true) + row[i+len(q):]
}

// localPages reads its next page from local files; other steps use the
// network and wait for Enter.
func (m *model) localPages() bool {
	return m.mode == "holdings" || m.mode == "passages" || (m.mode == "search" && m.source == "gutenberg")
}

// morePages reports whether another page exists in that direction.
func (m *model) morePages(forward bool) bool {
	if m.mode == "passages" {
		if m.filter != nil || m.input.Value() != m.submittedInput || m.secondary.Value() != m.submittedSecond {
			return false
		}
		return forward && m.passageNext != ""
	}
	if !pageable(m) || m.filter != nil || m.input.Value() != m.submittedInput || m.secondary.Value() != m.submittedSecond {
		return false
	}
	if forward {
		return m.offset+len(m.entries) < m.total
	}
	return m.offset > 0
}

// continuePast moves past either end of the page: a local page loads, a
// network page is offered on its own row for Enter.
func (m *model) continuePast(forward bool) tea.Cmd {
	if !m.morePages(forward) {
		return nil
	}
	if m.localPages() {
		return m.continuePage(forward)
	}
	m.loadMore = -1
	if forward {
		m.loadMore = 1
	}
	m.resize()
	return nil
}

// Crossing the first row selects the previous page's last row. A cancelled
// or refused turn must not change the selection of a later query.
func (m *model) continuePage(forward bool) tea.Cmd {
	cmd := m.turnPage(forward)
	if !forward && cmd != nil {
		m.selectLastID = m.id
	}
	return cmd
}

func (m *model) moreRow(width int) string {
	text := "Load the next page (network). Enter loads it."
	if m.loadMore < 0 {
		text = "Load the previous page (network). Enter loads it."
	}
	return m.paint(clip("> "+text, width), netRole, true)
}

type rowClick struct {
	entry int
	at    time.Time
}

const (
	networkRow    = -2
	previewRegion = -3
	reportRegion  = -4
)

// hit is an interactive region of the last panel frame.
type hit struct {
	y0, y1, x0, x1 int
	entry          int    // result index, negative region code, or -1
	step           string // a step to open
}

func (m *model) hitAt(x, y int) (hit, bool) {
	for _, h := range m.hits {
		if y >= h.y0 && y <= h.y1 && x >= h.x0 && x <= h.x1 {
			return h, true
		}
	}
	return hit{}, false
}

// mouse handles clicks and the wheel in the panel layout. Plain mode, the
// reader and reviews ignore it; every action stays on the keyboard.
func (m *model) mouse(msg tea.MouseMsg) tea.Cmd {
	previous := m.lastClick
	m.lastClick = rowClick{}
	if m.plain || m.pager != nil || m.readAux != nil || m.overlay != nil || m.logOpen || m.reviewing() || m.filter != nil && m.filter.editing {
		return nil
	}
	mouse := msg.Mouse()
	switch msg.(type) {
	case tea.MouseWheelMsg:
		var key string
		switch mouse.Button {
		case tea.MouseWheelUp:
			key = "up"
		case tea.MouseWheelDown:
			key = "down"
		default:
			return nil
		}
		h, ok := m.hitAt(mouse.X, mouse.Y)
		if !ok || h.step != "" || m.busy {
			return nil
		}
		switch h.entry {
		case previewRegion, reportRegion:
			view := &m.preview
			if h.entry == reportRegion {
				view = &m.viewport
			}
			if key == "up" {
				view.ScrollUp(3)
			} else {
				view.ScrollDown(3)
			}
		default:
			if m.details || m.evidence {
				return nil
			}
			if !m.resultsFocused || m.loadMore != 0 {
				m.focusResults()
				m.loadMore = 0
				m.resize()
			}
			_, cmd := m.browserKey(key)
			return cmd
		}
		return nil
	case tea.MouseClickMsg:
		if mouse.Button != tea.MouseLeft || m.busy {
			return nil
		}
		h, ok := m.hitAt(mouse.X, mouse.Y)
		if !ok {
			return nil
		}
		if h.step != "" {
			return m.switchMode(h.step)
		}
		if h.entry == networkRow {
			// Only a physical Enter may load the offered network page.
			return nil
		}
		if h.entry < 0 || h.entry >= len(m.entries) {
			return nil
		}
		now := m.now()
		elapsed := now.Sub(previous.at)
		double := m.resultsFocused && h.entry == m.selected && h.entry == previous.entry &&
			!previous.at.IsZero() && elapsed >= 0 && elapsed < 500*time.Millisecond
		m.focusResults()
		m.loadMore = 0
		m.selectEntry(h.entry)
		m.resize()
		if double {
			_, cmd := m.Update(keyPress("enter"))
			return cmd
		}
		m.lastClick = rowClick{entry: h.entry, at: now}
	}
	return nil
}

func (m *model) now() time.Time {
	if m.clock != nil {
		return m.clock()
	}
	return time.Now()
}
