package rpc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave39RPCLibraryCompactAndPostCompactionImport(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib")
	if err := os.MkdirAll(libDir, 0o700); err != nil {
		t.Fatal(err)
	}
	svc := app.New()
	svc.Scanner = fakeRPCScanner{}
	srv := New(Options{
		Service:        svc,
		Paths:          config.Paths{Config: filepath.Join(root, "config.json"), State: filepath.Join(root, "state"), Cache: filepath.Join(root, "cache")},
		Config:         config.Config{Library: libDir},
		NetworkEnabled: false,
	})
	if _, rpcErr := callRPC(t, srv, "library.init", map[string]any{"library": libDir}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	src := filepath.Join(t.TempDir(), "book.epub")
	if err := os.WriteFile(src, rpcFixtureEPUB(t), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, rpcErr := callRPC(t, srv, "library.import", map[string]any{"library": libDir, "source": src})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var prevImp library.ImportResult
	_ = json.Unmarshal(raw, &prevImp)
	if _, rpcErr := callRPC(t, srv, "library.import", map[string]any{"library": libDir, "source": src, "apply": true, "plan": prevImp.Plan}); rpcErr != nil {
		t.Fatal(rpcErr)
	}

	raw, rpcErr = callRPC(t, srv, "library.compact", map[string]any{"library": libDir})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var prevCmp library.CompactResult
	_ = json.Unmarshal(raw, &prevCmp)
	if prevCmp.Applied || prevCmp.Plan == "" {
		t.Fatalf("unexpected RPC compact preview: %+v", prevCmp)
	}

	raw, rpcErr = callRPC(t, srv, "library.compact", map[string]any{"library": libDir, "apply": true, "plan": prevCmp.Plan})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var appCmp library.CompactResult
	_ = json.Unmarshal(raw, &appCmp)
	if !appCmp.Applied || appCmp.JournalSchemaAfter != 2 {
		t.Fatalf("unexpected RPC compact apply: %+v", appCmp)
	}
}
