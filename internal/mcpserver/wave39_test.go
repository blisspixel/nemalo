package mcpserver

import (
	"encoding/json"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave39MCPCompactPreviewAndApply(t *testing.T) {
	lib, _ := managedLibrary(t)
	outside := t.TempDir()
	s := connect(t, app.Service{Scanner: noScanner{t}}, Options{Scopes: []string{lib}, Write: true, Version: "test"})

	res, env := call(t, s, "library_compact_preview", map[string]any{"library": lib})
	if res.IsError {
		t.Fatalf("library_compact_preview failed: %+v", env)
	}
	b, _ := json.Marshal(env["data"])
	var prev library.CompactResult
	_ = json.Unmarshal(b, &prev)
	if prev.Applied || prev.Plan == "" || prev.JournalSchemaAfter != 2 {
		t.Fatalf("unexpected MCP compact preview: %+v", prev)
	}

	res, env = call(t, s, "library_compact_apply", map[string]any{"library": lib, "plan": prev.Plan})
	if res.IsError {
		t.Fatalf("library_compact_apply failed: %+v", env)
	}
	b, _ = json.Marshal(env["data"])
	var appRes library.CompactResult
	_ = json.Unmarshal(b, &appRes)
	if !appRes.Applied || appRes.HoldingsCount != 1 {
		t.Fatalf("unexpected MCP compact apply: %+v", appRes)
	}

	if res, _ = call(t, s, "library_compact_preview", map[string]any{"library": outside}); !res.IsError {
		t.Fatal("accepted out-of-scope library")
	}
}
