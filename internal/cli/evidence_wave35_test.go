package cli

import (
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestCLIPrivacySafeEvidenceCheckAndLibraryStatusSequences(t *testing.T) {
	ctx := context.Background()
	root, state := t.TempDir(), t.TempDir()
	svc := app.Service{Scanner: citationScanner{t}}
	run := func(args ...string) (int, string, string) {
		var out, errOut strings.Builder
		code := Execute(ctx, args, &out, &errOut, svc, func(string) string { return "" }, func() (config.Paths, error) {
			return config.Paths{Config: filepath.Join(state, "none"), State: state}, nil
		}, nil)
		return code, out.String(), errOut.String()
	}

	if code, _, errMsg := run("library", "init", root, "--json"); code != 0 {
		t.Fatalf("init failed: %d %s", code, errMsg)
	}
	src := writeCLIEPUB(t, t.TempDir())
	code, impOut, errMsg := run("library", "import", root, src, "--apply", "--json")
	if code != 0 {
		t.Fatalf("import failed: %d %s", code, errMsg)
	}
	var impEnv struct {
		Data library.ImportResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(impOut), &impEnv); err != nil {
		t.Fatal(err)
	}

	code, stOut, errMsg := run("library", "status", root, "--json")
	if code != 0 {
		t.Fatalf("status failed: %d %s", code, errMsg)
	}
	var stEnv struct {
		Data library.State `json:"data"`
	}
	if err := json.Unmarshal([]byte(stOut), &stEnv); err != nil || stEnv.Data.OperationsSequence != 2 {
		t.Fatalf("expected operations_sequence=2: %s err=%v", stOut, err)
	}

	// Missing --ref is exit 2.
	if code, _, _ := run("library", "evidence-check", root); code != 2 {
		t.Fatalf("expected exit 2 without --ref, got %d", code)
	}

	code, evOut, errMsg := run("content", "read", root, "--root", root, "--asset", impEnv.Data.AssetID, "--max-bytes", "64", "--evidence", "--json")
	if code != 0 {
		t.Fatalf("content read --evidence failed: %d %s", code, errMsg)
	}
	var evEnv struct {
		Data struct {
			Evidence struct {
				Reference string `json:"reference"`
			} `json:"evidence"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(evOut), &evEnv); err != nil || !strings.HasPrefix(evEnv.Data.Evidence.Reference, "nemaloevidence2:") {
		t.Fatalf("expected nemaloevidence2 token: %s err=%v", evOut, err)
	}

	code, chkOut, errMsg := run("library", "evidence-check", root, "--ref", evEnv.Data.Evidence.Reference, "--ref", "nemaloevidence2:bad", "--json")
	if code != 0 {
		t.Fatalf("evidence-check failed: %d %s", code, errMsg)
	}
	var chkEnv struct {
		Data app.EvidenceCheckResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(chkOut), &chkEnv); err != nil || len(chkEnv.Data.Items) != 2 {
		t.Fatalf("unexpected evidence-check JSON: %s err=%v", chkOut, err)
	}
	if chkEnv.Data.Items[0].Status != "current" || chkEnv.Data.Items[1].Status != "invalid_reference" || chkEnv.Data.OperationsSequence != 2 {
		t.Fatalf("unexpected items: %+v", chkEnv.Data)
	}

	// Human output check.
	code, humanOut, errMsg := run("library", "evidence-check", root, "--ref", evEnv.Data.Evidence.Reference)
	if code != 0 || !strings.Contains(humanOut, "current") || !strings.Contains(humanOut, "Journal sequences: operations 2") {
		t.Fatalf("unexpected human evidence-check: code=%d out=%q err=%q", code, humanOut, errMsg)
	}
	if _, err := os.Stat(filepath.Join(state, "none")); !os.IsNotExist(err) {
		t.Fatal("missing config file created")
	}
}
