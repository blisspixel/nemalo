package tui

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/library"
)

func shelf(n int) library.Page {
	p := library.Page{Total: n}
	for i := range n {
		p.Assets = append(p.Assets, library.Asset{ID: fmt.Sprintf("sha256:%064d", i), Bytes: int64(1000 * (i + 1)), Locations: []library.Location{{Path: fmt.Sprintf("book %d of the long shelf with several words.epub", i), CandidateKind: "ebook_candidate"}}})
	}
	return p
}

// Typing after / narrows the page on each keystroke without a request; Esc
// restores the full list and the selection it had.
func TestFilterNarrowsLocallyAndEscRestores(t *testing.T) {
	calls := 0
	m := newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{"openlibrary": countingSearcher{&calls}}})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.switchMode("holdings")
	m.id++
	m.Update(result{id: m.id, data: shelf(12)})
	m.Update(key(tea.KeyF6))
	m.selectEntry(4)
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	if m.filter == nil || !m.filter.editing {
		t.Fatal("/ did not open the filter")
	}
	for i, r := range "book 1" {
		if _, cmd := m.Update(tea.KeyPressMsg{Code: r, Text: string(r)}); cmd != nil && m.busy {
			t.Fatal("typing started work at", i)
		}
	}
	if view := m.View().Content; len(m.entries) != 3 || !strings.Contains(view, "3 of 12") {
		t.Fatalf("book 1 kept %d:\n%s", len(m.entries), view)
	}
	v := m.View()
	if v.Cursor == nil || !strings.Contains(strings.Split(v.Content, "\n")[v.Cursor.Y], "> Filter book 1") {
		t.Fatal("real cursor not in the filter field", v.Cursor)
	}
	// Enter keeps the filter; actions then apply to the filtered selection.
	m.Update(key(tea.KeyEnter))
	if m.filter == nil || m.filter.editing || m.entries[m.selected].title != shelf(12).Assets[1].Locations[0].Path {
		t.Fatal("Enter did not keep the filter", m.entries[m.selected].title)
	}
	m.Update(key(tea.KeyEscape))
	if m.filter != nil || len(m.entries) != 12 || m.selected != 4 {
		t.Fatal("Esc did not restore the list and selection", len(m.entries), m.selected)
	}
	if calls != 0 || m.busy {
		t.Fatal("filtering made a request")
	}
	// A filter does not survive a step change or new results.
	m.Update(tea.KeyPressMsg{Code: '/', Text: "/"})
	typeText(m, "zzz")
	m.switchMode("search")
	m.switchMode("holdings")
	if m.filter != nil || len(m.entries) != 12 {
		t.Fatal("filter leaked across steps")
	}
}

// Past the end a local page loads; a network page waits for its own row
// and Enter, and moving away withdraws it.
func TestPagingContinuesLocallyAndAsksBeforeTheNetwork(t *testing.T) {
	m := newModel(context.Background(), app.Service{})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.switchMode("holdings")
	m.input.SetValue("catalog.json")
	m.submittedInput = "catalog.json"
	m.id++
	page := shelf(50)
	page.Total = 120
	m.Update(result{id: m.id, data: page})
	m.Update(key(tea.KeyF6))
	m.selectEntry(49)
	if _, cmd := m.Update(key(tea.KeyDown)); cmd == nil || !m.busy || m.offset != 50 {
		t.Fatal("local holdings did not load the next page", m.offset, m.status)
	}
	m.Update(key(tea.KeyEscape))
	calls := 0
	m = newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{"openlibrary": pagedSearcher{&calls}}})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.input.SetValue("verne")
	m.submittedInput = "verne"
	m.id++
	m.Update(result{id: m.id, data: discovery.Page{Total: 25, Results: make([]discovery.Result, 10)}})
	m.Update(key(tea.KeyF6))
	m.selectEntry(9)
	if _, cmd := m.Update(key(tea.KeyDown)); cmd != nil || m.busy || m.loadMore != 1 || !strings.Contains(m.View().Content, "Load the next page (network)") {
		t.Fatal("network page was not offered on its own row", m.status)
	}
	m.Update(key(tea.KeyUp))
	if m.loadMore != 0 {
		t.Fatal("moving away kept the network row")
	}
	m.Update(key(tea.KeyDown))
	m.Update(key(tea.KeyDown))
	_, cmd := m.Update(key(tea.KeyEnter))
	if cmd == nil || !m.busy || m.offset != 10 {
		t.Fatal("Enter did not load the network page", m.status)
	}
	m.Update(cmd())
	if calls != 1 {
		t.Fatal("requests", calls)
	}
	if !strings.Contains(m.View().Content, "11 of 25") {
		t.Fatal("position is not absolute")
	}
}

// Clicks select rows and sections, the wheel moves the selection, a double
// click is Enter, and plain mode leaves the mouse alone.
func TestMouseSelectsAndStaysInSyncWithTheKeyboard(t *testing.T) {
	m := newModel(context.Background(), app.Service{})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.switchMode("holdings")
	m.id++
	m.Update(result{id: m.id, data: shelf(5)})
	if m.View().MouseMode != tea.MouseModeCellMotion {
		t.Fatal("panel layout has no mouse")
	}
	at := func(entry int) hit {
		for _, h := range m.hits {
			if h.entry == entry {
				return h
			}
		}
		t.Fatalf("no click region for %d", entry)
		return hit{}
	}
	h := at(2)
	m.Update(tea.MouseClickMsg{X: h.x0 + 3, Y: h.y0, Button: tea.MouseLeft})
	if !m.resultsFocused || m.selected != 2 {
		t.Fatal("click did not select", m.selected)
	}
	m.Update(key(tea.KeyDown))
	if m.selected != 3 {
		t.Fatal("keyboard lost the clicked selection")
	}
	m.View()
	h = at(3)
	m.Update(tea.MouseWheelMsg{X: h.x0 + 3, Y: h.y0, Button: tea.MouseWheelUp})
	if m.selected != 2 {
		t.Fatal("wheel did not move the selection", m.selected)
	}
	// Horizontal wheel tilts do not move vertical selection or scroll viewports.
	m.Update(tea.MouseWheelMsg{X: h.x0 + 3, Y: h.y0, Button: tea.MouseWheelLeft})
	m.Update(tea.MouseWheelMsg{X: h.x0 + 3, Y: h.y0, Button: tea.MouseWheelRight})
	if m.selected != 2 {
		t.Fatal("horizontal wheel changed selection", m.selected)
	}
	now := time.Unix(100, 0)
	m.clock = func() time.Time { return now }
	m.View()
	h = at(2)
	m.Update(tea.MouseClickMsg{X: h.x0 + 3, Y: h.y0, Button: tea.MouseLeft})
	now = now.Add(200 * time.Millisecond)
	m.Update(tea.MouseClickMsg{X: h.x0 + 3, Y: h.y0, Button: tea.MouseLeft})
	if !m.details {
		t.Fatal("double click was not Enter")
	}
	m.Update(key(tea.KeyEscape))
	for _, s := range m.hits {
		if s.step == "search" {
			m.Update(tea.MouseClickMsg{X: s.x0, Y: s.y0, Button: tea.MouseLeft})
			break
		}
	}
	if m.mode != "search" {
		t.Fatal("clicking a section did not open it", m.mode)
	}
	m.plain = true
	m.resize()
	if m.View().MouseMode != tea.MouseModeNone {
		t.Fatal("plain mode captured the mouse")
	}
	m.Update(tea.MouseClickMsg{X: 1, Y: 1, Button: tea.MouseLeft})
	if m.mode != "search" || m.resultsFocused {
		t.Fatal("plain mode acted on a click")
	}
}

// Columns align, titles clip at a word, and rows carry no pipes.
func TestColumnsAlignAndClipAtWords(t *testing.T) {
	for _, width := range []int{80, 120} {
		m := newModel(context.Background(), app.Service{})
		m.Update(tea.WindowSizeMsg{Width: width, Height: 30})
		m.switchMode("holdings")
		m.id++
		m.Update(result{id: m.id, data: shelf(4)})
		rows := m.listRows(60, 30)
		ends := map[int]bool{}
		for i := 0; i < len(rows); i += 3 {
			ends[lipgloss.Width(rows[i])] = true
			if !strings.HasSuffix(strings.TrimSpace(rows[i]), "B") {
				t.Fatalf("right column missing: %q", rows[i])
			}
			title := strings.TrimSpace(rows[i][:strings.LastIndex(rows[i], "  ")])
			if strings.HasSuffix(title, "...") && strings.HasSuffix(strings.TrimSuffix(title, "..."), " ") {
				t.Fatalf("title clipped mid-space: %q", title)
			}
			if strings.Contains(rows[i]+rows[i+1], " | ") || strings.Contains(rows[i+1], "location(s)") {
				t.Fatalf("old row text: %q %q", rows[i], rows[i+1])
			}
		}
		if len(ends) != 1 {
			t.Fatalf("width %d: right column ends differ: %v", width, ends)
		}
	}
}

type pagedSearcher struct{ calls *int }

func (p pagedSearcher) Search(_ context.Context, q string, limit, offset int) (discovery.Page, error) {
	*p.calls++
	return discovery.Page{Query: q, Total: 25, Offset: offset, Results: make([]discovery.Result, min(limit, 25-offset))}, nil
}

// Wheeling past the end of a local page loads the next page (unless busy);
// wheeling past a network page offers the network row without fetching, and
// wheeling back up clears that row.
func TestMouseWheelContinuesLocallyAndAsksBeforeNetwork(t *testing.T) {
	m := newModel(context.Background(), app.Service{})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.switchMode("holdings")
	m.input.SetValue("catalog.json")
	m.submittedInput = "catalog.json"
	m.id++
	page := shelf(50)
	page.Total = 120
	m.Update(result{id: m.id, data: page})
	m.selectEntry(49)
	m.View()
	var lastHit hit
	for _, h := range m.hits {
		if h.entry == 49 {
			lastHit = h
			break
		}
	}
	if lastHit.entry != 49 {
		t.Fatal("missing hit region for last entry")
	}
	if _, cmd := m.Update(tea.MouseWheelMsg{X: lastHit.x0 + 2, Y: lastHit.y0, Button: tea.MouseWheelDown}); cmd == nil || !m.busy || m.offset != 50 {
		t.Fatalf("local wheel past end did not load next page: busy=%v offset=%d", m.busy, m.offset)
	}
	// A second wheel while already busy must not start a duplicate request.
	if _, cmd := m.Update(tea.MouseWheelMsg{X: lastHit.x0 + 2, Y: lastHit.y0, Button: tea.MouseWheelDown}); cmd != nil {
		t.Fatal("wheel while busy started duplicate page load")
	}

	calls := 0
	m = newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{"openlibrary": pagedSearcher{&calls}}})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	m.input.SetValue("verne")
	m.submittedInput = "verne"
	m.id++
	m.Update(result{id: m.id, data: discovery.Page{Total: 25, Results: make([]discovery.Result, 10)}})
	m.selectEntry(9)
	m.View()
	lastHit = hit{entry: -1}
	for _, h := range m.hits {
		if h.entry == 9 {
			lastHit = h
			break
		}
	}
	if lastHit.entry != 9 {
		t.Fatal("missing hit region for last network entry")
	}
	if _, cmd := m.Update(tea.MouseWheelMsg{X: lastHit.x0 + 2, Y: lastHit.y0, Button: tea.MouseWheelDown}); cmd != nil || m.busy || m.loadMore != 1 || calls != 0 {
		t.Fatalf("network wheel past end fetched or missed row: busy=%v loadMore=%d calls=%d", m.busy, m.loadMore, calls)
	}
	// The prompt can move the last entry to a different screen row.
	m.View()
	m.Update(tea.MouseWheelMsg{X: lastHit.x0 + 2, Y: lastHit.y0, Button: tea.MouseWheelUp})
	if m.loadMore != 0 || m.selected != 8 || calls != 0 {
		t.Fatalf("wheeling back up did not clear network row: loadMore=%d selected=%d calls=%d", m.loadMore, m.selected, calls)
	}
}

func listHit(t *testing.T, m *model, entry int) hit {
	t.Helper()
	view := m.View()
	for _, h := range m.hits {
		if h.entry == entry {
			return h
		}
	}
	t.Fatalf("no hit for %d:\n%s", entry, view.Content)
	return hit{}
}

func TestMouseNetworkPromptNeedsItsOwnEnter(t *testing.T) {
	for _, tc := range []struct {
		name         string
		item, offset int
		wheel        tea.MouseButton
	}{
		{"next", 9, 20, tea.MouseWheelDown},
		{"previous", 0, 0, tea.MouseWheelUp},
	} {
		t.Run(tc.name, func(t *testing.T) {
			calls := 0
			m := newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{"openlibrary": pagedSearcher{&calls}}})
			m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
			m.input.SetValue("verne")
			m.submittedInput = "verne"
			m.offset = 10
			m.Update(result{id: m.id, data: discovery.Page{Offset: 10, Total: 25, Results: make([]discovery.Result, 10)}})
			m.selectEntry(tc.item)
			h := listHit(t, m, tc.item)
			m.Update(tea.MouseWheelMsg{X: h.x0 + 2, Y: h.y0, Button: tc.wheel})
			prompt := listHit(t, m, networkRow)
			view := m.View()
			if !m.resultsFocused || m.input.Focused() || view.Cursor != nil ||
				!strings.Contains(strings.Split(view.Content, "\n")[prompt.y0], "Load the "+tc.name+" page (network)") ||
				!strings.Contains(view.Content, "Enter load page (network)") || strings.Contains(view.Content, "Enter details") {
				t.Fatalf("prompt disagrees with focus or hit region:\n%s", view.Content)
			}
			for range 2 {
				_, cmd := m.Update(tea.MouseClickMsg{X: prompt.x0 + 2, Y: prompt.y0, Button: tea.MouseLeft})
				if cmd != nil || m.busy || m.loadMore == 0 || calls != 0 {
					t.Fatal("click activated or dismissed the network prompt")
				}
			}
			_, cmd := m.Update(key(tea.KeyEnter))
			if cmd == nil || !m.busy || m.offset != tc.offset {
				t.Fatalf("Enter requested the wrong page: offset=%d busy=%v", m.offset, m.busy)
			}
			m.Update(cmd())
			if calls != 1 {
				t.Fatalf("requests: %d", calls)
			}
		})
	}
}

func TestNetworkPromptWithdrawnBeforeShortcuts(t *testing.T) {
	for _, shortcut := range []string{"f5", "f6", "ctrl+o", "space", "?", ":", "L", "ctrl+t", "ctrl+\\"} {
		t.Run(shortcut, func(t *testing.T) {
			calls := 0
			m := newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{"openlibrary": pagedSearcher{&calls}}})
			m.input.SetValue("verne")
			m.submittedInput = "verne"
			m.Update(result{id: m.id, data: discovery.Page{Total: 25, Results: make([]discovery.Result, 10)}})
			m.Update(key(tea.KeyF6))
			m.selectEntry(9)
			m.Update(key(tea.KeyDown))
			if m.loadMore != 1 {
				t.Fatal("missing network prompt")
			}
			m.Update(keyPress(shortcut))
			if m.loadMore != 0 || strings.Contains(m.View().Content, "Load the next page") {
				t.Fatalf("%s left the network page armed", shortcut)
			}
			if m.overlay != nil || m.logOpen {
				m.Update(key(tea.KeyEscape))
			}
			if !m.resultsFocused {
				m.Update(key(tea.KeyF6))
			}
			m.Update(key(tea.KeyEnter))
			if m.busy || m.offset != 0 || calls != 0 || !m.details {
				t.Fatal("Enter should open details without a network request")
			}
		})
	}
}

func TestNetworkPromptVisibleAtMinimumSize(t *testing.T) {
	for _, plain := range []bool{false, true} {
		calls := 0
		m := newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{"openlibrary": pagedSearcher{&calls}}})
		m.input.SetValue("verne")
		m.submittedInput = "verne"
		m.plain = plain
		m.Update(tea.WindowSizeMsg{Width: 40, Height: 20})
		m.Update(result{id: m.id, data: discovery.Page{Total: 25, Results: make([]discovery.Result, 10)}})
		m.Update(key(tea.KeyF6))
		m.selectEntry(9)
		m.Update(key(tea.KeyDown))
		view := m.View().Content
		if !strings.Contains(view, "Load the next page (network)") || lipgloss.Height(view) > 20 || lipgloss.Width(view) > 40 {
			t.Fatalf("plain=%t:\n%s", plain, view)
		}
		m.Update(tea.WindowSizeMsg{Width: 32, Height: 14})
		if m.loadMore != 0 {
			t.Fatal("hidden network prompt survived a resize")
		}
		for _, k := range []string{"down", "enter", "ctrl+right", "f6", "enter"} {
			if _, cmd := m.Update(keyPress(k)); cmd != nil || m.loadMore != 0 || m.busy || m.offset != 0 || calls != 0 {
				t.Fatalf("%s acted behind the size warning", k)
			}
		}
		m.Update(tea.WindowSizeMsg{Width: 40, Height: 20})
		m.Update(key(tea.KeyDown))
		if m.loadMore != 1 {
			t.Fatal("paging unavailable after restoring size")
		}
		m.Update(tea.KeyPressMsg{Code: 'e', Text: "enter"})
		if m.busy || m.offset != 0 || calls != 0 || m.loadMore != 0 {
			t.Fatal("committed text activated the network page")
		}
	}
}

func TestDoubleClickRequiresConsecutiveClicksOnTheSameItem(t *testing.T) {
	m := newModel(context.Background(), app.Service{})
	m.switchMode("holdings")
	m.Update(result{id: m.id, data: shelf(3)})
	now := time.Unix(100, 0)
	m.clock = func() time.Time { return now }
	click := func(i int) {
		t.Helper()
		h := listHit(t, m, i)
		m.Update(tea.MouseClickMsg{X: h.x0 + 2, Y: h.y0, Button: tea.MouseLeft})
		if m.details || m.selected != i {
			t.Fatalf("single click activated item %d", i)
		}
	}
	click(0)
	m.Update(key(tea.KeyDown))
	click(1)
	h := listHit(t, m, 1)
	m.Update(tea.MouseWheelMsg{X: h.x0 + 2, Y: h.y0, Button: tea.MouseWheelUp})
	click(0)
	m.Update(result{id: m.id, data: shelf(4)})
	click(0)
	now = now.Add(-time.Second)
	click(0)
	now = now.Add(500 * time.Millisecond)
	click(0)
}

func TestWheelOverListGapsAndShortPage(t *testing.T) {
	for _, width := range []int{80, 120} {
		t.Run(fmt.Sprint(width), func(t *testing.T) {
			m := newModel(context.Background(), app.Service{})
			m.Update(tea.WindowSizeMsg{Width: width, Height: 34})
			m.switchMode("holdings")
			m.input.SetValue("catalog.json")
			m.submittedInput = "catalog.json"
			m.id++
			page := shelf(50)
			page.Total = 55
			m.Update(result{id: m.id, data: page})
			m.selectEntry(49)
			last := listHit(t, m, 49)
			x, y := last.x0+3, last.y0-1
			for range 2 {
				m.Update(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
			}
			if m.selected != 49 || m.details || m.busy {
				t.Fatal("spacer click acted on a result")
			}
			down := tea.MouseWheelMsg{X: x, Y: y, Button: tea.MouseWheelDown}
			if _, cmd := m.Update(down); cmd == nil || !m.busy || m.offset != 50 {
				t.Fatalf("wheel on spacer missed page turn: busy=%v offset=%d", m.busy, m.offset)
			}
			page = shelf(5)
			page.Total = 55
			page.Offset = 50
			m.Update(result{id: m.id, data: page})
			end := listHit(t, m, 4)
			first := listHit(t, m, 0)
			m.Update(tea.MouseWheelMsg{X: x, Y: first.y0 - 1, Button: tea.MouseWheelDown})
			if m.selected != 0 {
				t.Fatal("wheel on the field above the list moved selection")
			}
			down.Y = end.y0 + 4
			m.Update(tea.MouseClickMsg{X: x, Y: down.Y, Button: tea.MouseLeft})
			if m.selected != 0 {
				t.Fatal("blank area selected a result")
			}
			m.Update(down)
			if m.selected != 1 {
				t.Fatal("wheel below last result did not advance selection")
			}
			m.Update(tea.MouseWheelMsg{X: x, Y: down.Y, Button: tea.MouseWheelUp})
			if m.selected != 0 {
				t.Fatal("wheel at the same point did not return to the first result")
			}
		})
	}
}

func TestWheelInNetworkListGapOnlyOffersPage(t *testing.T) {
	calls := 0
	m := newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{"openlibrary": pagedSearcher{&calls}}})
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 34})
	m.input.SetValue("verne")
	m.submittedInput = "verne"
	m.Update(result{id: m.id, data: discovery.Page{Total: 25, Results: make([]discovery.Result, 3)}})
	m.selectEntry(2)
	last := listHit(t, m, 2)
	for range 2 {
		_, cmd := m.Update(tea.MouseWheelMsg{X: last.x0 + 3, Y: last.y0 - 1, Button: tea.MouseWheelDown})
		if cmd != nil || m.busy || m.loadMore != 1 || calls != 0 {
			t.Fatal("wheel in a gap must only offer the next network page")
		}
		listHit(t, m, networkRow)
	}
}

func TestEmptyFilterHintsFollowFocus(t *testing.T) {
	for _, plain := range []bool{false, true} {
		for _, width := range []int{40, 80, 120} {
			t.Run(fmt.Sprintf("plain=%t/width=%d", plain, width), func(t *testing.T) {
				m := newModel(t.Context(), app.Service{})
				m.plain = plain
				m.Update(tea.WindowSizeMsg{Width: width, Height: 20})
				m.switchMode("holdings")
				m.Update(result{id: m.id, data: shelf(3)})
				m.Update(key(tea.KeyF6))
				m.Update(keyPress("/"))
				typeText(m, "book 1x")
				check := func(want string) {
					t.Helper()
					view := m.View().Content
					if !fitsStatus(m.status) || !strings.Contains(m.statusText(), "Esc restores") {
						t.Fatalf("filter controls hidden by a truncated status: %q", m.statusText())
					}
					if !strings.Contains(view, "No matching items") || !strings.Contains(view, want) || (strings.Contains(view, "Backspace") != m.filter.editing) {
						t.Fatalf("want empty filter hint %q:\n%s", want, view)
					}
				}
				check("Backspace edits. Esc restores.")
				m.Update(key(tea.KeyEnter))
				check("/ edits. Esc restores.")
				m.Update(key(tea.KeyF5))
				if view := m.View().Content; strings.Contains(view, "No matching items") {
					t.Fatalf("filter hint leaked into the full report:\n%s", view)
				}
				m.Update(key(tea.KeyF5))
				check("/ edits. Esc restores.")
				m.Update(key(tea.KeyF6))
				check("F6 returns to the list.")
				m.Update(key(tea.KeyF6))
				check("/ edits. Esc restores.")
				m.Update(keyPress("/"))
				check("Backspace edits. Esc restores.")
				m.Update(key(tea.KeyBackspace))
				if len(m.entries) != 1 || !strings.Contains(m.entries[0].title, "book 1 ") {
					t.Fatal("editing the filter did not restore the matching book")
				}
			})
		}
	}
}

func TestSwitchAwayFromFilteredDetailsRestoresList(t *testing.T) {
	for _, plain := range []bool{false, true} {
		m := newModel(t.Context(), app.Service{})
		m.plain = plain
		m.Update(tea.WindowSizeMsg{Width: 120, Height: 30})
		m.switchMode("holdings")
		m.Update(result{id: m.id, data: shelf(5)})
		m.Update(key(tea.KeyF6))
		m.Update(key(tea.KeyEnd))
		press(m, "/")
		typeText(m, "book 1")
		press(m, "enter", "enter")
		if !m.details || len(m.entries) != 1 {
			t.Fatal("did not open filtered item details")
		}
		m.Update(key(tea.KeyTab))
		m.Update(tea.WindowSizeMsg{Width: 40, Height: 20})
		m.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
		if m.mode != "holdings" || m.filter != nil || m.details || m.selected != 4 || strings.Contains(m.status, "Filter kept") {
			t.Fatalf("plain=%t: returning to Holdings kept stale filter details:\n%s", plain, m.View().Content)
		}
	}
}

func TestBackwardPagingSelectionBelongsToOneRequest(t *testing.T) {
	for _, plain := range []bool{false, true} {
		for _, network := range []bool{false, true} {
			t.Run(fmt.Sprintf("plain=%t/network=%t", plain, network), func(t *testing.T) {
				m := newModel(t.Context(), app.Service{})
				m.plain = plain
				m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
				var first, second any
				size := 50
				if network {
					size = 10
					first = discovery.Page{Total: 15, Results: make([]discovery.Result, size)}
					second = discovery.Page{Offset: size, Total: 15, Results: make([]discovery.Result, 5)}
				} else {
					m.switchMode("holdings")
					a, b := shelf(size), shelf(5)
					a.Total, b.Total, b.Offset = 55, 55, size
					first, second = a, b
				}
				m.input.SetValue("synthetic")
				m.submittedInput = m.input.Value()
				m.Update(key(tea.KeyF6))
				previous := func() int {
					t.Helper()
					m.offset = size
					m.Update(result{id: m.id, data: second})
					_, cmd := m.Update(key(tea.KeyUp))
					if network {
						if m.busy || m.loadMore != -1 {
							t.Fatal("previous network page was not offered")
						}
						_, cmd = m.Update(key(tea.KeyEnter))
					}
					if cmd == nil || !m.busy || m.offset != 0 {
						t.Fatal("previous page did not start")
					}
					return m.id
				}
				cancelled := previous()
				m.Update(key(tea.KeyEscape))
				m.Update(key(tea.KeyF6))
				m.Update(key(tea.KeyEnter))
				if !m.busy || m.id == cancelled {
					t.Fatal("fresh query did not start")
				}
				m.Update(result{id: cancelled, data: first})
				if !m.busy || len(m.entries) != 0 {
					t.Fatal("late previous page replaced fresh query")
				}
				m.Update(result{id: m.id, data: first})
				if m.selected != 0 {
					t.Errorf("cancelled page changed fresh selection to row %d", m.selected+1)
				}
				m.Update(key(tea.KeyF6))
				current := previous()
				m.Update(result{id: current, data: first})
				if m.selected != size-1 {
					t.Fatalf("previous page landed on row %d", m.selected+1)
				}
			})
		}
	}
}
