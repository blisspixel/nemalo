package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
)

func runWave71CLI(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code := Execute(
		context.Background(),
		args,
		&out,
		&errOut,
		app.Service{},
		func(string) string { return "" },
		func() (config.Paths, error) {
			return config.Paths{Config: t.TempDir() + "/config.json"}, nil
		},
		nil,
	)
	return code, out.String(), errOut.String()
}

func TestWave71VersionFlagPreservesTrailingFlags(t *testing.T) {
	code, out, _ := runWave71CLI(t, "--version", "--json")
	if code != 0 {
		t.Fatalf("expected exit 0, got %d out=%q", code, out)
	}
	var env map[string]any
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("expected valid JSON for --version --json, got %q: %v", out, err)
	}
	if code, _, _ := runWave71CLI(t, "--version", "--bogus"); code != 2 {
		t.Fatalf("expected exit 2 for --version --bogus, got %d", code)
	}
}

func TestWave71InvalidUsageRejectedWithExit2(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"library", "restore", dir, "--cleanup", "cleanup:1234", "--apply", "--stop"},
		{"collection", "status", dir + "/c.json", dir, "--library", dir},
		{"collection", "acquire", dir + "/c.json", dir, "--library", dir, "--output", dir + "/out"},
		{"evaluate", "openlibrary:OL1W", "--editions", "--limit", "0"},
		{"evaluate", "openlibrary:OL1W", "--editions", "--limit", "51"},
		{"evaluate", "openlibrary:OL1W", "--editions", "--offset", "-1"},
		{"library", "related", dir, "--limit", "0"},
		{"library", "related", dir, "--limit", "201"},
		{"library", "related", dir, "--offset", "-1"},
		{"library", "related", dir, "--asset", "not-a-hash"},
	} {
		code, _, errOut := runWave71CLI(t, args...)
		if code != 2 {
			t.Fatalf("args %v: expected exit 2, got %d (err=%q)", args, code, errOut)
		}
	}
	code, out, _ := runWave71CLI(t, "help", "notes")
	if code != 0 || !strings.Contains(out, "notes_list") {
		t.Fatalf("expected help notes to mention read-only notes_list, got code=%d out=%q", code, out)
	}
	code, out, _ = runWave71CLI(t, "help", "library", "related")
	if code != 0 || !strings.Contains(out, "1-200") {
		t.Fatalf("expected help library related to mention 1-200, got code=%d out=%q", code, out)
	}
}
