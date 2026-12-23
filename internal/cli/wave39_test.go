package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave39CLICompactPreviewApplyAndStatusLimits(t *testing.T) {
	ctx := context.Background()
	root, state := t.TempDir(), t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	svc := app.Service{Scanner: citationScanner{t}}
	if _, err := svc.Import(ctx, library.ImportRequest{Library: root, Source: writeCLIEPUB(t, t.TempDir()), Apply: true}); err != nil {
		t.Fatal(err)
	}

	run := func(args ...string) (int, string) {
		var out, stderr bytes.Buffer
		code := Execute(ctx, args, &out, &stderr, svc, func(string) string { return "" }, func() (config.Paths, error) {
			return config.Paths{Config: filepath.Join(state, "missing"), State: state}, nil
		}, nil)
		return code, out.String() + stderr.String()
	}

	// Bad CLI usage rejected with code 2.
	if code, _ := run("library", "compact", root, "--apply"); code != 2 {
		t.Fatalf("expected usage error 2 for --apply without --plan, got %d", code)
	}

	// Human preview mentions v1 -> v2 and --plan.
	code, human := run("library", "compact", root)
	if code != 0 || !strings.Contains(human, "Journal schema: v1 -> v2") || !strings.Contains(human, "--apply --plan") {
		t.Fatalf("unexpected human compact preview (%d):\n%s", code, human)
	}

	code, prevJSON := run("library", "compact", root, "--json")
	if code != 0 {
		t.Fatalf("compact preview --json failed (%d): %s", code, prevJSON)
	}
	var env struct {
		Data library.CompactResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(prevJSON), &env); err != nil || env.Data.Plan == "" {
		t.Fatalf("invalid compact preview JSON (%v): %s", err, prevJSON)
	}

	code, applyJSON := run("library", "compact", root, "--apply", "--plan", env.Data.Plan, "--json")
	if code != 0 {
		t.Fatalf("compact apply --json failed (%d): %s", code, applyJSON)
	}
	if err := json.Unmarshal([]byte(applyJSON), &env); err != nil || !env.Data.Applied || env.Data.JournalSchemaAfter != 2 {
		t.Fatalf("unexpected compact apply result (%v): %+v", err, env.Data)
	}

	code, statusJSON := run("library", "status", root, "--json")
	if code != 0 {
		t.Fatalf("status failed (%d): %s", code, statusJSON)
	}
	var stEnv struct {
		Data library.State `json:"data"`
	}
	if err := json.Unmarshal([]byte(statusJSON), &stEnv); err != nil {
		t.Fatal(err)
	}
	found64 := false
	for _, j := range stEnv.Data.Journals {
		if j.Name == "operations.jsonl" && j.LimitBytes == 64<<20 && j.EstimatedRemaining > 40000 {
			found64 = true
		}
	}
	if !found64 {
		t.Fatalf("expected 64 MiB v2 operations limit in status: %+v", stEnv.Data.Journals)
	}
}
