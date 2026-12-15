package tui

import (
	"context"
	"errors"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/reader"
	"github.com/blisspixel/nemalo/internal/speech"
)

type fakeSpeaker struct {
	mu       sync.Mutex
	status   speech.Status
	spoken   []speech.Request
	err      error
	blockCh  chan struct{}
	canceled bool
}

func (f *fakeSpeaker) Status() speech.Status {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.status
}

func (f *fakeSpeaker) Speak(ctx context.Context, req speech.Request) error {
	f.mu.Lock()
	f.spoken = append(f.spoken, req)
	err := f.err
	block := f.blockCh
	f.mu.Unlock()
	if block != nil {
		select {
		case <-ctx.Done():
			f.mu.Lock()
			f.canceled = true
			f.mu.Unlock()
			return ctx.Err()
		case <-block:
		}
	}
	return err
}

func TestReadAloudModeSpeaksUtterancesPausesAndCancelsCleanly(t *testing.T) {
	catalog, root, asset, _ := readerBook(t, false)
	before := files(t, root, filepath.Dir(catalog))

	sp := &fakeSpeaker{
		status: speech.Status{Available: true, Engine: "fake", Detail: "offline fake synthesized speech"},
	}
	svc := app.New()
	svc.Speaker = sp

	m := newModel(context.Background(), svc)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	run(m, m.openPager(catalog, root, asset, "epub-text/2", reader.Position{}, false, reader.DefaultRate))
	p := m.pager

	// Enter Read Aloud via 'a': must open paused, never speaking automatically.
	press(m, "a")
	if !p.aloud || p.speed || p.guided || p.playing {
		t.Fatalf("read aloud must open paused: aloud=%t speed=%t guided=%t playing=%t", p.aloud, p.speed, p.guided, p.playing)
	}
	if len(sp.spoken) != 0 {
		t.Fatalf("read aloud spoke before Space: %+v", sp.spoken)
	}
	view := m.pagerView()
	if !strings.Contains(view, "read aloud (synthesized), 250 wpm nominal, paused") {
		t.Fatalf("read aloud view missing honest synthesized label:\n%s", view)
	}

	// Narrow terminal keeps read aloud status and q close visible.
	m.Update(tea.WindowSizeMsg{Width: 60, Height: 18})
	nv := m.pagerView()
	if !strings.Contains(nv, "read aloud (synthesized), 250 wpm nominal, paused") || !strings.Contains(nv, "q close") || lipgloss.Height(nv) != 18 {
		t.Fatalf("narrow read aloud view invalid:\n%s", nv)
	}
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})

	// Test blocking utterance cancellation on Space pause and stale completion rejection.
	sp.blockCh = make(chan struct{})
	_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeySpace, Text: " "})
	if !p.playing || cmd == nil {
		t.Fatalf("Space did not start read aloud: playing=%t cmd=%v", p.playing, cmd)
	}
	if sv := m.pagerView(); !strings.Contains(sv, "read aloud (synthesized), 250 wpm nominal, speaking") {
		t.Fatalf("speaking view missing status:\n%s", sv)
	}

	done := make(chan tea.Msg, 1)
	go func() {
		var collect func(tea.Cmd)
		collect = func(c tea.Cmd) {
			if c == nil {
				return
			}
			msg := c()
			switch v := msg.(type) {
			case tea.BatchMsg:
				for _, sub := range v {
					collect(sub)
				}
			case pagerSpoken:
				done <- v
			}
		}
		collect(cmd)
	}()

	// Pause cancels the in-flight utterance immediately.
	oldGen := p.speechGen
	press(m, "space")
	if p.playing {
		t.Fatal("second Space did not pause read aloud")
	}
	msg := <-done
	sp.mu.Lock()
	wasCanceled := sp.canceled
	sp.mu.Unlock()
	if !wasCanceled {
		t.Fatal("pausing read aloud did not cancel speech context")
	}
	// Delivering the stale speech completion must not advance or resume.
	wordBefore := p.word
	m.Update(msg)
	m.Update(pagerSpoken{gen: oldGen, nextItem: wordBefore + 5})
	if p.word != wordBefore || p.playing {
		t.Fatalf("stale pagerSpoken mutated state: word %d->%d playing=%t", wordBefore, p.word, p.playing)
	}

	// Sequential utterance progression when non-blocking.
	sp.mu.Lock()
	sp.blockCh = nil
	sp.spoken = nil
	sp.mu.Unlock()
	p.word = 0
	p.playing = true
	cmd = m.pagerSpeak()
	if cmd == nil {
		t.Fatal("pagerSpeak returned nil cmd")
	}
	reply := cmd()
	spokenMsg, ok := reply.(pagerSpoken)
	if !ok || spokenMsg.err != nil {
		t.Fatalf("unexpected reply: %#v", reply)
	}
	m.Update(spokenMsg)
	if p.word <= 0 {
		t.Fatalf("pagerSpoken did not advance past heading: word=%d", p.word)
	}
	// Speak one sentence of body words as well.
	cmd = m.pagerSpeak()
	if cmd == nil {
		t.Fatal("second pagerSpeak returned nil")
	}
	m.Update(cmd())
	if len(sp.spoken) < 2 {
		t.Fatalf("expected at least 2 utterances spoken, got %d", len(sp.spoken))
	}

	// Seamless mode switching from Read Aloud -> Guided -> RSVP -> Read Aloud -> Pages.
	press(m, "space") // pause
	at, _ := m.pagerPosition()
	press(m, "w")
	if !p.guided || p.aloud || p.playing {
		t.Fatal("aloud -> w failed")
	}
	press(m, "s")
	if !p.speed || p.guided || p.aloud {
		t.Fatal("guided -> s failed")
	}
	press(m, "a")
	if !p.aloud || p.speed || p.guided || p.playing {
		t.Fatal("s -> a failed")
	}
	if got, _ := m.pagerPosition(); got != at {
		t.Fatalf("mode roundtrip lost position: %v -> %v", at, got)
	}
	press(m, "?")
	if hv := m.pagerView(); !strings.Contains(hv, "Space") || !strings.Contains(hv, "guided highlight") {
		t.Fatalf("aloud help missing expected entries:\n%s", hv)
	}
	press(m, "?", "q")
	if m.pager != nil {
		t.Fatal("q did not close reader")
	}
	if after := files(t, root, filepath.Dir(catalog)); !slices.Equal(before, after) {
		t.Fatal("read aloud modified library/catalog files")
	}
}

func TestReadAloudUnavailableAndErrorsStayExplicit(t *testing.T) {
	catalog, root, asset, _ := readerBook(t, false)
	sp := &fakeSpeaker{
		status: speech.Status{Available: false, Detail: "No offline speech engine found."},
	}
	svc := app.New()
	svc.Speaker = sp

	m := newModel(context.Background(), svc)
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 24})
	run(m, m.openPager(catalog, root, asset, "epub-text/2", reader.Position{}, false, reader.DefaultRate))
	press(m, "a", "space")
	if m.pager.playing || !strings.Contains(m.pager.notice, "Offline read aloud unavailable") {
		t.Fatalf("unavailable speech did not pause explicitly: playing=%t notice=%q", m.pager.playing, m.pager.notice)
	}

	// Runtime error from speech backend stops cleanly and reports notice.
	sp.mu.Lock()
	sp.status = speech.Status{Available: true, Engine: "fake", Detail: "ready"}
	sp.err = errors.New("audio device busy")
	sp.mu.Unlock()
	press(m, "space")
	if m.pager.playing || !strings.Contains(m.pager.notice, "audio device busy") {
		t.Fatalf("speech failure did not pause and report: playing=%t notice=%q", m.pager.playing, m.pager.notice)
	}
}
