package tui

import (
	"math"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave71HelpersAndBounds(t *testing.T) {
	if !isPDFRepresentation("pdf-text/1") || !isPDFRepresentation("pdf-layout/1") || isPDFRepresentation("epub-text/2") {
		t.Fatal("isPDFRepresentation mismatch")
	}
	if !locationIdentifier("oapen:20.500.12657/12345") {
		t.Fatal("expected locationIdentifier to accept valid oapen handle")
	}
	got := summary(library.RestoreResult{
		Applied: true,
		Restore: 1,
		Files:   make([]library.RestoreFile, 5),
	})
	if !strings.Contains(got, "1 of 5") {
		t.Fatalf("expected RestoreResult summary to report restored count, got %q", got)
	}
	m := model{logOpen: true, logTop: math.MaxInt}
	m.logKey(tea.KeyPressMsg{Code: tea.KeyDown})
	if m.logTop != math.MaxInt {
		t.Fatalf("expected logTop to saturate at MaxInt on down, got %d", m.logTop)
	}
	m.logKey(tea.KeyPressMsg{Code: tea.KeyPgDown})
	if m.logTop != math.MaxInt {
		t.Fatalf("expected logTop to saturate at MaxInt on pgdown, got %d", m.logTop)
	}
}
