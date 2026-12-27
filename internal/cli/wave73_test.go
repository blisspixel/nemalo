package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/acquisition"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave73GroupJSONFlagAndValidationExit2(t *testing.T) {
	// `nemalo library --json` must emit JSON to stdout and exit 2.
	code, out, stderr := execute(t, []string{"library", "--json"}, nil)
	if code != 2 || stderr != "" || !strings.Contains(out, `"error_code":"invalid_usage"`) {
		t.Fatalf("library --json: code=%d out=%q err=%q", code, out, stderr)
	}

	dir := t.TempDir()
	catFile := filepath.Join(dir, "cat.json")
	if err := os.WriteFile(catFile, []byte("{}"), 0o600); err != nil {
		t.Fatal(err)
	}
	lib := filepath.Join(t.TempDir(), "lib")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := library.Initialize(context.Background(), lib); err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{
		{"inspect", dir, "--max-entries", "0", "--json"},
		{"inspect", dir, "--max-depth", "257", "--json"},
		{"library", "snapshot", dir, "--output", filepath.Join(t.TempDir(), "cat.json"), "--max-entries", "0", "--json"},
		{"library", "audit", catFile, "--root", dir, "--max-file-bytes", "0", "--json"},
		{"library", "list", lib, "--status", "bogus", "--json"},
		{"library", "list", lib, "--language", "123bad", "--json"},
		{"content", "search", lib, "--query", "alice", "--language", "123bad", "--json"},
		{"collection", "acquire", filepath.Join(dir, "c.json"), lib, "--output", filepath.Join(t.TempDir(), "dl"), "--on-detection", "keep", "--json"},
		{"collection", "acquire", filepath.Join(dir, "c.json"), lib, "--output", filepath.Join(t.TempDir(), "dl"), "--max-recording-bytes", "0", "--json"},
	} {
		code, out, _ := execute(t, args, nil)
		if code != 2 || !strings.Contains(out, `"error_code":"invalid_usage"`) {
			t.Fatalf("%v: expected exit 2 / invalid_usage, got code=%d out=%q", args, code, out)
		}
	}
}

func TestWave73MCPServeRejectsInvalidScopeBeforeOpeningJobsStore(t *testing.T) {
	stateDir := t.TempDir()
	var out, errOut bytes.Buffer
	code := Execute(
		context.Background(),
		[]string{"mcp", "serve", "--transport", "stdio", "--allow-write", "--scope", "relative-dir"},
		&out,
		&errOut,
		app.New(),
		func(string) string { return "" },
		func() (config.Paths, error) {
			return config.Paths{Config: filepath.Join(stateDir, "missing.json"), State: stateDir}, nil
		},
		nil,
	)
	if code != 2 {
		t.Fatalf("expected exit 2, got %d stderr=%q", code, errOut.String())
	}
	if _, statErr := os.Stat(filepath.Join(stateDir, "jobs")); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("expected jobs directory not to be created on exit-2 validation failure, got %v", statErr)
	}
}

func TestWave73ContainmentErrorCodeAndCleanPreFailureStdout(t *testing.T) {
	if got := classifyError(errors.New("output must be outside a library control directory"), acquisition.Result{}, 1); got != "permission_denied" {
		t.Fatalf("expected permission_denied for acquisition containment error, got %q", got)
	}
	if got := classifyError(errors.New("export destination must be outside .nemalo"), library.ExportResult{}, 1); got != "permission_denied" {
		t.Fatalf("expected permission_denied for export containment error, got %q", got)
	}

	missing := filepath.Join(t.TempDir(), "missing-lib")
	for _, args := range [][]string{
		{"library", "rescan", missing},
		{"library", "audit", missing},
		{"library", "recordings", missing},
		{"library", "restore", missing, "--cleanup", "cleanup:1"},
		{"library", "purge", missing, "--cleanup", "cleanup:1"},
	} {
		code, out, stderr := execute(t, args, nil)
		if code != 1 || out != "" || stderr == "" {
			t.Fatalf("%v: expected exit 1 with empty stdout and stderr message, got code=%d out=%q err=%q", args, code, out, stderr)
		}
	}
}
