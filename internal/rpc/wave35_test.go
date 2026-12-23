package rpc

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestRPCEvidenceCheckAndLibraryStatusSequences(t *testing.T) {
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
	var preview library.ImportResult
	_ = json.Unmarshal(raw, &preview)
	if _, rpcErr := callRPC(t, srv, "library.import", map[string]any{"library": libDir, "source": src, "apply": true, "plan": preview.Plan}); rpcErr != nil {
		t.Fatal(rpcErr)
	}

	raw, rpcErr = callRPC(t, srv, "library.status", map[string]any{"library": libDir})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var st library.State
	_ = json.Unmarshal(raw, &st)
	if st.OperationsSequence != 2 {
		t.Fatalf("expected operations_sequence=2, got %+v", st)
	}

	raw, rpcErr = callRPC(t, srv, "content.read", map[string]any{
		"catalog":   libDir,
		"root":      libDir,
		"asset_id":  preview.AssetID,
		"unit":      0,
		"max_bytes": 64,
		"evidence":  true,
	})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var readRes content.Result
	_ = json.Unmarshal(raw, &readRes)
	if readRes.Evidence == nil || !strings.HasPrefix(readRes.Evidence.Reference, "nemaloevidence2:") {
		t.Fatalf("expected nemaloevidence2 token, got %+v", readRes.Evidence)
	}

	raw, rpcErr = callRPC(t, srv, "evidence.check", map[string]any{
		"library":    libDir,
		"references": []string{readRes.Evidence.Reference, "nemaloevidence2:bad"},
	})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var chk app.EvidenceCheckResult
	_ = json.Unmarshal(raw, &chk)
	if len(chk.Items) != 2 || chk.Items[0].Status != "current" || chk.Items[1].Status != "invalid_reference" {
		t.Fatalf("unexpected RPC evidence.check result: %+v", chk)
	}
}
