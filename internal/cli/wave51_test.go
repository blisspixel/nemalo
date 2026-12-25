package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/jobs"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave51ErrorClassificationAndJSONFlag(t *testing.T) {
	for _, msg := range []string{"the explanation was wrong", "unchanged layout", "plan of action missing"} {
		if got := classifyError(errors.New(msg), nil, 1); got != "operation_failed" {
			t.Fatalf("%q misclassified as %q", msg, got)
		}
	}
	for _, err := range []error{
		library.ErrPlanChanged,
		library.ErrNarrationPlanChanged,
		library.ErrNotesPlanChanged,
		errors.New("plan digest mismatch"),
		errors.New("file changed since preview"),
	} {
		if got := classifyError(err, nil, 1); got != "changed_source" {
			t.Fatalf("%q classified as %q, want changed_source", err, got)
		}
	}

	for _, tc := range []struct {
		args []string
		want bool
	}{
		{[]string{"--json"}, true},
		{[]string{"-json"}, true},
		{[]string{"--json=1"}, true},
		{[]string{"--json=TRUE"}, true},
		{[]string{"-json=true"}, true},
		{[]string{"--json=false"}, false},
		{[]string{"--json=0"}, false},
		{[]string{"--json", "--json=false"}, false},
		{[]string{"--", "--json"}, false},
	} {
		if got := hasJSONFlag(tc.args); got != tc.want {
			t.Fatalf("hasJSONFlag(%v)=%t, want %t", tc.args, got, tc.want)
		}
	}
}

func TestWave51CLIValidationAndJobsDir(t *testing.T) {
	ctx := context.Background()
	state := t.TempDir()
	customJobs := filepath.Join(t.TempDir(), "custom-jobs")
	store, err := jobs.Open(customJobs, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	store.Close()

	svc := app.Service{JobsDirectory: customJobs}
	paths := func() (config.Paths, error) {
		return config.Paths{Config: filepath.Join(state, "missing"), State: state}, nil
	}
	run := func(args ...string) (int, string, string) {
		var out, stderr bytes.Buffer
		code := Execute(ctx, args, &out, &stderr, svc, func(string) string { return "" }, paths, nil)
		return code, out.String(), stderr.String()
	}

	// Unknown flag on tui reports flag error, not --json.
	if code, _, stderr := run("tui", "--bogus", "--json"); code != 2 || !strings.Contains(stderr, "bogus") {
		// --json causes JSON envelope on stdout.
		var out bytes.Buffer
		var errBuf bytes.Buffer
		code = Execute(ctx, []string{"tui", "--bogus", "--json"}, &out, &errBuf, svc, func(string) string { return "" }, paths, nil)
		if code != 2 || !strings.Contains(out.String(), "bogus") || strings.Contains(out.String(), "does not support --json") {
			t.Fatalf("expected bogus flag error, got code=%d out=%q err=%q", code, out.String(), errBuf.String())
		}
	}

	// tui --json still reports the unsupported --json message.
	if code, out, _ := run("tui", "--json"); code != 2 || !strings.Contains(out, "does not support --json") {
		t.Fatalf("expected --json error on tui, got code=%d out=%q", code, out)
	}

	// acquire --resume without --file or --recording returns usage error 2.
	if code, _, stderr := run("acquire", "archive:item", "--resume", "--output", filepath.Join(t.TempDir(), "out")); code != 2 || !strings.Contains(stderr, "--resume requires --file NAME or --recording FORMAT") {
		t.Fatalf("expected actionable --resume error, got code=%d err=%q", code, stderr)
	}

	// library audit on missing non-.json path returns missing_library (exit 1).
	missingDir := filepath.Join(t.TempDir(), "no-such-library")
	code, out, _ := run("library", "audit", missingDir, "--json")
	var env Envelope
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("bad json: %v (%s)", err, out)
	}
	if code != 1 || env.ErrorCode != "missing_library" {
		t.Fatalf("expected missing_library exit 1, got code=%d error_code=%q", code, env.ErrorCode)
	}

	// Combining --library and positional library is rejected with exit 2.
	if code, _, _ := run("library", "list", "--library", missingDir, missingDir); code != 2 {
		t.Fatalf("expected exit 2 when --library and positional both given, got %d", code)
	}

	// jobs list respects service.JobsDirectory when nonempty.
	if code, _, stderr := run("jobs", "list", "--json"); code != 0 {
		t.Fatalf("expected jobs list to succeed using custom JobsDirectory, got code=%d err=%q", code, stderr)
	}

	// help overview includes newly surfaced commands.
	if code, out, _ := run("help"); code != 0 || !strings.Contains(out, "evidence-check") || !strings.Contains(out, "compact") || !strings.Contains(out, "source") || !strings.Contains(out, "resource") {
		t.Fatalf("help overview missing commands:\n%s", out)
	}
}
