package mcpserver

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/content"
)

func TestMCPEvidenceCheckAndLibraryStatusSequences(t *testing.T) {
	lib, asset := managedLibrary(t)
	outside := t.TempDir()
	s := connect(t, app.Service{Scanner: noScanner{t}}, Options{Scopes: []string{lib}, Version: "test"})

	// Check library_status includes operations_sequence.
	res, env := call(t, s, "library_status", map[string]any{"library": lib})
	if res.IsError || env["data"].(map[string]any)["operations_sequence"] != float64(2) {
		t.Fatalf("library_status missing operations_sequence: %+v", env)
	}

	// Mint evidence reference via content_read.
	res, env = call(t, s, "content_read", map[string]any{
		"catalog":   lib,
		"root":      lib,
		"asset":     asset,
		"unit":      0,
		"max_bytes": 64,
		"units":     "none",
		"evidence":  true,
	})
	if res.IsError {
		t.Fatalf("content_read --evidence failed: %+v", env)
	}
	dataBytes, _ := json.Marshal(env["data"])
	var readRes content.Result
	_ = json.Unmarshal(dataBytes, &readRes)
	if readRes.Evidence == nil || !strings.HasPrefix(readRes.Evidence.Reference, "nemaloevidence3:") || readRes.Evidence.Selection.UnitsMode != "none" {
		t.Fatalf("expected compact v3 selection, got %+v", readRes.Evidence)
	}
	original := env["data"].(map[string]any)
	replay := original["evidence"].(map[string]any)["selection"].(map[string]any)
	params := map[string]any{"catalog": lib, "root": lib, "asset": asset, "evidence_reference": readRes.Evidence.Reference}
	for k, v := range replay {
		params[k] = v
	}
	if r, e := call(t, s, "content_read", params); r.IsError || !reflect.DeepEqual(e["data"], original) {
		t.Fatal("repeating the advertised selection must replay the compact read")
	}
	if r, e := call(t, s, "content_read", map[string]any{"catalog": lib, "root": lib, "asset": asset, "max_bytes": 64, "evidence": true}); r.IsError ||
		!strings.HasPrefix(e["data"].(map[string]any)["evidence"].(map[string]any)["reference"].(string), "nemaloevidence2:") {
		t.Fatal("default manifest reads must still issue portable v2 references")
	}

	// Batch check over MCP.
	res, env = call(t, s, "evidence_check", map[string]any{
		"library":    lib,
		"references": []string{readRes.Evidence.Reference, "nemaloevidence2:bad"},
	})
	if res.IsError {
		t.Fatalf("evidence_check failed: %+v", env)
	}
	chkBytes, _ := json.Marshal(env["data"])
	var chk app.EvidenceCheckResult
	_ = json.Unmarshal(chkBytes, &chk)
	if len(chk.Items) != 2 || chk.Items[0].Status != "current" || chk.Items[1].Status != "invalid_reference" || chk.OperationsSequence != 2 {
		t.Fatalf("unexpected evidence_check result: %+v", chk)
	}

	// Stale reference with wrong asset reports stale_binding="asset" without quote.
	res, env = call(t, s, "content_read", map[string]any{
		"catalog":            lib,
		"root":               lib,
		"asset":              "sha256:" + strings.Repeat("a", 64),
		"unit":               0,
		"max_bytes":          64,
		"evidence_reference": readRes.Evidence.Reference,
	})
	if !res.IsError {
		t.Fatal("expected error for wrong asset evidence_reference")
	}
	errData, _ := json.Marshal(env["data"])
	var staleRes content.Result
	_ = json.Unmarshal(errData, &staleRes)
	if staleRes.Status != "stale_reference" || staleRes.StaleBinding != "asset" || staleRes.Text != "" {
		t.Fatalf("unexpected stale result: %+v", staleRes)
	}

	// Out-of-scope library refused.
	if res, _ = call(t, s, "evidence_check", map[string]any{"library": outside, "references": []string{readRes.Evidence.Reference}}); !res.IsError {
		t.Fatal("evidence_check accepted out-of-scope library")
	}
}

func TestMCPInstructionsAndSkillSyncedWithStaleBindings(t *testing.T) {
	skillPath := filepath.Join("..", "..", "plugins", "nemalo", "skills", "nemalo", "SKILL.md")
	skillBytes, err := os.ReadFile(skillPath)
	if err != nil {
		t.Fatal(err)
	}
	skill := string(skillBytes)

	required := []string{
		"asset", "library", "holding", "metadata", "extractor", "representation", "retrieval",
		"stale_binding", "nemaloevidence2:", "nemaloevidence3:", "evidence_check", "operations_sequence", "narration_sequence",
	}
	for _, needle := range required {
		if !strings.Contains(skill, needle) {
			t.Errorf("SKILL.md missing %q", needle)
		}
		if !strings.Contains(instructions, needle) {
			t.Errorf("MCP instructions missing %q", needle)
		}
		if !strings.Contains(writeInstructions, needle) {
			t.Errorf("MCP writeInstructions missing %q", needle)
		}
	}
}
