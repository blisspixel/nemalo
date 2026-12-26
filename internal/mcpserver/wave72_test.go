package mcpserver

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
)

func TestWave72MCPCompactApplyUninitializedLeavesNoControlDir(t *testing.T) {
	uninit := t.TempDir()
	s := connect(t, app.Service{Scanner: noScanner{t}}, Options{Scopes: []string{uninit}, Write: true, Version: "test"})

	res, _ := call(t, s, "library_compact_apply", map[string]any{
		"library": uninit,
		"plan":    strings.Repeat("a", 64),
	})
	if !res.IsError {
		t.Fatal("expected library_compact_apply to reject uninitialized library")
	}
	if _, err := os.Stat(filepath.Join(uninit, ".nemalo")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no .nemalo directory after rejected compact_apply, got err=%v", err)
	}
}
