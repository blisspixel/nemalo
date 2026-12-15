package tui

import (
	"context"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/reader"
	"github.com/blisspixel/nemalo/internal/theme"
	"github.com/charmbracelet/x/ansi"
)

func TestThemeCyclingAndSelectiveColorPainting(t *testing.T) {
	m := newModel(context.Background(), app.New())
	m.Update(tea.WindowSizeMsg{Width: 116, Height: 36})
	if m.theme != theme.ModeSystem {
		t.Fatalf("default theme = %q, want system", m.theme)
	}
	// Ctrl+T cycles system -> light -> dark -> system without mutating disk.
	for _, want := range []theme.Mode{theme.ModeLight, theme.ModeDark, theme.ModeSystem} {
		m.Update(keyPress("ctrl+t"))
		if m.theme != want || !strings.Contains(m.status, "Theme: "+string(want)) {
			t.Fatalf("after ctrl+t: theme=%q status=%q, want %q", m.theme, m.status, want)
		}
	}

	// Blocked while busy, in overlay, or viewing the message log.
	m.busy = true
	m.Update(keyPress("ctrl+t"))
	if m.theme != theme.ModeSystem {
		t.Fatalf("ctrl+t changed theme while busy: %q", m.theme)
	}
	m.busy = false

	// Color off keeps plain text and accessible [word] guided highlight.
	m.color = false
	m.theme = theme.ModeDark
	if got := m.paint("Nemalo", accent, true); got != "Nemalo" {
		t.Fatalf("no-color paint = %q, want plain text", got)
	}
	if got := m.highlightWord("book"); got != "[book]" {
		t.Fatalf("no-color highlightWord = %q, want [book]", got)
	}

	// Color on with explicit light/dark vs ANSI16 fallback.
	m.color = true
	m.colorProfile = "TrueColor"
	for _, mode := range []theme.Mode{theme.ModeSystem, theme.ModeLight, theme.ModeDark} {
		m.theme = mode
		for _, r := range []role{accent, success, warning, danger, muted, netRole, strong, readerAccent} {
			if out := m.paint("sample", r, true); ansi.Strip(out) != "sample" {
				t.Fatalf("mode %s role %d lost text: %q", mode, r, out)
			}
		}
		if hw := m.highlightWord("focus"); ansi.Strip(hw) != "focus" {
			t.Fatalf("mode %s highlightWord lost text: %q", mode, hw)
		}
	}
	m.colorProfile = "ANSI"
	m.theme = theme.ModeLight
	if out := m.paint("fallback", readerAccent, true); ansi.Strip(out) != "fallback" {
		t.Fatalf("ANSI16 fallback lost text: %q", out)
	}
}

func TestGuidedHighlightModePacingAndSeamlessModeSwitches(t *testing.T) {
	waits := scheduled(t)
	catalog, root, asset, _ := readerBook(t, false)
	before := files(t, root, filepath.Dir(catalog))

	m := newModel(context.Background(), app.New())
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	run(m, m.openPager(catalog, root, asset, "epub-text/2", reader.Position{}, false, reader.DefaultRate))
	p := m.pager

	// Move into the book and enter guided highlight via w.
	press(m, "space")
	atPage, ok := m.pagerPosition()
	if !ok {
		t.Fatal("missing page position")
	}
	press(m, "w")
	if !p.guided || p.speed || p.playing || len(*waits) != 0 {
		t.Fatalf("guided mode must open paused: guided=%t speed=%t playing=%t waits=%d", p.guided, p.speed, p.playing, len(*waits))
	}
	atGuided, ok := m.pagerPosition()
	if !ok || atGuided != atPage {
		t.Fatalf("guided did not keep exact position: %v -> %v", atPage, atGuided)
	}
	view := m.pagerView()
	if !strings.Contains(view, "guided, 250 wpm nominal, paused") || !strings.Contains(view, "[") {
		t.Fatalf("guided view missing status or bracket highlight:\n%s", view)
	}

	// Fine rate control: . (+10) and , (-10), plus coarse up/down (+/-25).
	press(m, ".")
	if p.rate != 260 {
		t.Fatalf("after '.' rate = %d, want 260", p.rate)
	}
	press(m, ",", ",")
	if p.rate != 240 {
		t.Fatalf("after two ',' rate = %d, want 240", p.rate)
	}
	press(m, "up")
	if p.rate != 265 {
		t.Fatalf("after up rate = %d, want 265", p.rate)
	}
	press(m, "down")
	if p.rate != 240 {
		t.Fatalf("after down rate = %d, want 240", p.rate)
	}

	// Unpause with Space: verify gentle ramp-up and automatic page follow.
	startWord := p.word
	startTop := p.top
	press(m, "space")
	if !p.playing || len(*waits) != 1 {
		t.Fatalf("space did not start guided playback: playing=%t waits=%d", p.playing, len(*waits))
	}
	firstWait := (*waits)[0]
	if want := reader.RampDwell(p.doc.Items[startWord], p.rate, 0); firstWait != want {
		t.Fatalf("first guided dwell = %v, want ramp %v", firstWait, want)
	}
	// Step enough words to cross the visible viewport and verify page follow.
	for range 120 {
		if !p.playing {
			break
		}
		m.Update(pagerTick{gen: p.gen})
	}
	if p.word <= startWord || p.top <= startTop {
		t.Fatalf("guided playback did not advance and follow page: word %d->%d top %d->%d", startWord, p.word, startTop, p.top)
	}
	row := p.layout.RowOf(p.doc.Items[p.word].Pos)
	if row < p.top || row >= p.top+m.pagerBody() {
		t.Fatalf("active guided row %d escaped viewport [%d,%d)", row, p.top, p.top+m.pagerBody())
	}

	// Switch Guided -> RSVP -> Guided -> Pages preserving exact position.
	exact, _ := m.pagerPosition()
	press(m, "s")
	if !p.speed || p.guided || p.playing {
		t.Fatalf("guided -> s did not switch to paused RSVP: speed=%t guided=%t playing=%t", p.speed, p.guided, p.playing)
	}
	if got, _ := m.pagerPosition(); got != exact {
		t.Fatalf("guided -> s lost position: %v -> %v", exact, got)
	}
	press(m, "w")
	if !p.guided || p.speed || p.playing {
		t.Fatalf("s -> w did not return to paused guided: guided=%t speed=%t playing=%t", p.guided, p.speed, p.playing)
	}
	if got, _ := m.pagerPosition(); got != exact {
		t.Fatalf("s -> w lost position: %v -> %v", exact, got)
	}
	press(m, "p")
	if p.guided || p.speed || p.playing {
		t.Fatalf("w -> p did not return to pages")
	}
	press(m, "w")
	if got, _ := m.pagerPosition(); got != exact {
		t.Fatalf("p -> w lost anchored pageWord: %v -> %v", exact, got)
	}

	// Reader theme cycling via t stays session-only.
	press(m, "t")
	if m.theme != theme.ModeLight || !strings.Contains(p.notice, "Theme: light") {
		t.Fatalf("reader 't' theme=%q notice=%q", m.theme, p.notice)
	}

	// Narrow terminal widths keep guided rate status, coordinates, and q close visible.
	for _, size := range [][2]int{{40, 15}, {79, 24}, {100, 24}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		v := m.pagerView()
		if !strings.Contains(v, fmt.Sprintf("guided, %d wpm nominal, paused", p.rate)) || !strings.Contains(v, "q close") {
			t.Fatalf("%dx%d guided view missing required footer info:\n%s", size[0], size[1], v)
		}
		if lipgloss.Height(v) != size[1] {
			t.Fatalf("%dx%d height = %d", size[0], size[1], lipgloss.Height(v))
		}
	}

	// Help lists fine speed and guided keys and pauses playback.
	press(m, "space", "?")
	if p.playing || !p.help {
		t.Fatal("help did not pause guided playback")
	}
	if hv := m.pagerView(); !strings.Contains(hv, ", / .") || !strings.Contains(hv, "cycle theme") {
		t.Fatalf("guided help missing expected entries:\n%s", hv)
	}
	press(m, "?", "q")
	if m.pager != nil {
		t.Fatal("q did not close reader")
	}
	if after := files(t, root, filepath.Dir(catalog)); !slices.Equal(before, after) {
		t.Fatal("guided reading or theme cycling modified files")
	}
}

func TestReadStepOpensGuidedMode(t *testing.T) {
	scheduled(t)
	catalog, root, asset, _ := readerBook(t, false)
	m := newModel(context.Background(), app.New())
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})
	m.switchMode("read")
	m.reader = readerState{asset: asset, representation: "epub-structure/1"}
	m.input.SetValue(catalog)
	m.secondary.SetValue(root)
	run(m, m.readSelectedMode(false, true))
	if m.pager == nil || !m.pager.guided || m.pager.speed || m.pager.playing {
		t.Fatalf("readSelectedMode(false, true) state = %+v", m.pager)
	}
	// Verify help in plain Pages mode mentions w guided and t theme.
	press(m, "p", "?")
	if hv := m.pagerView(); !strings.Contains(hv, "guided highlight on pages") || !strings.Contains(hv, "cycle theme") {
		t.Fatalf("pages help missing guided/theme:\n%s", hv)
	}
	// Verify rapid pause on note detour (f) during guided playback.
	press(m, "?", "w", "space")
	if !m.pager.playing {
		t.Fatal("guided did not start")
	}
	// Ensure pausing on links (f) stops playback cleanly.
	press(m, "f")
	if m.pager.playing {
		t.Fatal("opening links did not pause guided playback")
	}
}
