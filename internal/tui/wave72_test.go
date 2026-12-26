package tui

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/discovery"
)

func TestWave72LeavingGutenbergRestoresQueryInputFocus(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pg_catalog.csv")
	body := "Text#,Type,Issued,Title,Language,Authors,Subjects,LoCC,Bookshelves\n11,Text,1865-11-26,Alice,en,Carroll,Fantasy,PZ,Children\n"
	if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
		t.Fatal(err)
	}
	g := discovery.NewGutenberg()
	g.Catalog = path
	m := newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{
		"openlibrary": catalog{},
		"archive":     archiveHit{},
		"gutenberg":   g,
	}})
	m.Update(tea.WindowSizeMsg{Width: 100, Height: 30})

	for i := 0; i < 10 && m.source != "gutenberg"; i++ {
		m.Update(key(tea.KeyF2))
	}
	if m.source != "gutenberg" {
		t.Fatalf("expected source to reach gutenberg, got %q", m.source)
	}

	m.Update(tea.KeyPressMsg{Code: 'n', Mod: tea.ModCtrl})
	if !m.secondaryFocused || m.input.Focused() {
		t.Fatalf("expected secondary catalog field focused after ctrl+n, secondaryFocused=%t inputFocused=%t", m.secondaryFocused, m.input.Focused())
	}

	m.Update(key(tea.KeyF2))
	if m.source == "gutenberg" {
		t.Fatal("expected F2 to switch away from gutenberg")
	}
	if m.secondaryFocused || !m.input.Focused() {
		t.Fatalf("expected input focused after leaving gutenberg, secondaryFocused=%t inputFocused=%t", m.secondaryFocused, m.input.Focused())
	}
	m.Update(tea.KeyPressMsg{Text: "a", Code: 'a'})
	if !strings.Contains(m.input.Value(), "a") {
		t.Fatalf("expected typed keystroke to go to query input, got %q", m.input.Value())
	}
}
