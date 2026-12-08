package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestEveryCommandFlagMatchesItsHelp(t *testing.T) {
	for _, spec := range allSpecs() {
		name := spec.command
		if spec.action != "" {
			name += " " + spec.action
		}
		t.Run(name, func(t *testing.T) {
			v := newFlagValues(func(string) string { return "" })
			fs := spec.newFlagSet(v)
			accepted := map[string]bool{}
			fs.VisitAll(func(f *flag.Flag) {
				accepted[f.Name] = true
			})
			helpText := wrapHelp(spec.renderHelp(), 80)
			for _, line := range strings.Split(helpText, "\n") {
				if len([]rune(line)) > 80 {
					t.Fatalf("help line exceeds 80 columns: %q", line)
				}
			}
			listed := map[string]bool{}
			inOptions := false
			for _, line := range strings.Split(spec.renderHelp(), "\n") {
				if line == "Options:" {
					inOptions = true
					continue
				}
				if inOptions && line == "" {
					inOptions = false
					continue
				}
				if inOptions && strings.HasPrefix(line, "  --") {
					fields := strings.Fields(line)
					flagName := strings.TrimPrefix(fields[0], "--")
					listed[flagName] = true
				}
			}
			for f := range accepted {
				if !listed[f] {
					t.Errorf("command %q accepts --%s but help omits it", name, f)
				}
			}
			for f := range listed {
				if !accepted[f] {
					t.Errorf("command %q help lists --%s but FlagSet refuses it", name, f)
				}
			}
		})
	}
}

func TestInspectRefusesUnrelatedMaxFlags(t *testing.T) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{"inspect", dir, "--max-bytes", "1"},
		{"inspect", dir, "--max-recording-bytes", "1"},
		{"library", "audit", dir, "--max-bytes", "1"},
		{"library", "snapshot", dir, "--output", filepath.Join(t.TempDir(), "s.json"), "--max-recording-bytes", "1"},
	} {
		code, _, stderr := execute(t, args, nil)
		if code != 2 || !strings.Contains(stderr, "not defined") {
			t.Fatalf("%v: got code=%d stderr=%q, want exit 2 flag refusal", args, code, stderr)
		}
	}
}

func TestNoCLIFunctionExceeds150Lines(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	fset := token.NewFileSet()
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".go") || strings.HasSuffix(e.Name(), "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, e.Name(), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Body == nil {
				continue
			}
			start := fset.Position(fn.Pos()).Line
			end := fset.Position(fn.End()).Line
			lines := end - start + 1
			if lines > 150 {
				t.Errorf("%s:%s is %d lines (limit 150)", e.Name(), fn.Name.Name, lines)
			}
		}
	}
}

func TestPerActionHelpAndTextCapabilities(t *testing.T) {
	code, out, stderr := execute(t, []string{"help", "content", "read"}, nil)
	if code != 0 || stderr != "" {
		t.Fatalf("help content read failed: %d %s", code, stderr)
	}
	if !strings.Contains(out, "nemalo content read") || !strings.Contains(out, "4-65536") || strings.Contains(out, "nemalo content search") {
		t.Fatalf("help content read did not isolate action with ranges:\n%s", out)
	}
	code, out, stderr = execute(t, []string{"help", "library", "list"}, nil)
	if code != 0 || stderr != "" || !strings.Contains(out, "1-100") || strings.Contains(out, "library init") {
		t.Fatalf("help library list unexpected:\n%s", out)
	}
	code, out, stderr = execute(t, []string{"content", "capabilities"}, nil)
	if code != 0 || stderr != "" {
		t.Fatalf("content capabilities failed: %d %s", code, stderr)
	}
	if strings.HasPrefix(strings.TrimSpace(out), "{") || !strings.Contains(out, "Content capabilities") || !strings.Contains(out, "Budgets:") {
		t.Fatalf("content capabilities without --json should be human text:\n%s", out)
	}
}

func TestConfiguredLibraryFallbackAndRelativeLibraryFlag(t *testing.T) {
	ctx := context.Background()
	lib := t.TempDir()
	if _, err := library.Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}
	epub := writeEPUBWithChapters(t, t.TempDir(), "heron.epub", []string{"The blue heron stood quietly by the reeds."})
	imp, err := library.Import(ctx, library.ImportRequest{Library: lib, Source: epub, Apply: true})
	if err != nil {
		t.Fatal(err)
	}

	cfgDir := t.TempDir()
	cfgFile := filepath.Join(cfgDir, "config.json")
	cfgBytes, _ := json.Marshal(map[string]any{"library": lib})
	if err := os.WriteFile(cfgFile, cfgBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	runWithCfg := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		code := Execute(ctx, append(args, "--config", cfgFile), &out, &errOut, app.New(), func(string) string { return "" }, func() (config.Paths, error) {
			return config.Paths{Config: cfgFile, State: cfgDir, Cache: cfgDir}, nil
		}, nil)
		return code, out.String(), errOut.String()
	}

	// content search works without --library when configured in config.json.
	code, out, errOut := runWithCfg("content", "search", "--query", "heron")
	if code != 0 || !strings.Contains(out, "heron") || !strings.Contains(out, lib) {
		t.Fatalf("content search with configured library failed: code=%d err=%s out=%s", code, errOut, out)
	}

	// content read works without positional path or --root when configured.
	code, out, errOut = runWithCfg("content", "read", "--asset", imp.AssetID)
	if code != 0 || !strings.Contains(out, "blue heron") || !strings.Contains(out, "Library: ") {
		t.Fatalf("content read with configured library failed: code=%d err=%s out=%s", code, errOut, out)
	}
	code, out, errOut = runWithCfg("content", "read", "--asset", imp.AssetID, "--json")
	if code != 0 || !strings.Contains(out, `"action":"read"`) || !strings.Contains(out, `"status":"ok"`) || !strings.Contains(out, `"library":`) {
		t.Fatalf("content read JSON with configured library failed: code=%d err=%s out=%s", code, errOut, out)
	}

	// library check works without positional path when configured.
	code, out, errOut = runWithCfg("library", "check")
	if code != 0 || !strings.Contains(out, lib) {
		t.Fatalf("library check with configured library failed: code=%d err=%s out=%s", code, errOut, out)
	}

	// Relative --library flag works just like a positional path.
	cwd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	rel, err := filepath.Rel(cwd, lib)
	if err == nil && !filepath.IsAbs(rel) {
		code, out, errOut = execute(t, []string{"content", "units", "--library", rel, "--asset", imp.AssetID}, nil)
		if code != 0 || !strings.Contains(out, "Reading-order units: 1") {
			t.Fatalf("relative --library failed: code=%d err=%s out=%s", code, errOut, out)
		}
	}
}

func TestConsistentExitCodesAndMachineReadableErrorCodes(t *testing.T) {
	uninit := t.TempDir()
	missing := filepath.Join(t.TempDir(), "does-not-exist")
	asset := "sha256:" + strings.Repeat("a", 64)

	checkSame := func(wantCode int, wantErrCode string, cmds [][]string) {
		t.Helper()
		for _, args := range cmds {
			code, out, _ := execute(t, append(args, "--json"), nil)
			var env Envelope
			if err := json.Unmarshal([]byte(out), &env); err != nil {
				t.Fatalf("%v invalid JSON %q: %v", args, out, err)
			}
			if code != wantCode || env.Status != "error" || env.ErrorCode != wantErrCode || env.ErrorMessage == "" || env.Action == "" {
				t.Fatalf("%v: got code=%d env=%+v, want code=%d error_code=%q", args, code, env, wantCode, wantErrCode)
			}
		}
	}

	checkSame(1, "not_initialized", [][]string{
		{"content", "search", "--library", uninit, "--query", "x"},
		{"content", "units", uninit, "--root", uninit, "--asset", asset},
		{"content", "read", uninit, "--root", uninit, "--asset", asset},
		{"library", "check", uninit},
		{"library", "list", uninit},
	})

	checkSame(1, "missing_library", [][]string{
		{"content", "search", "--library", missing, "--query", "x"},
		{"library", "check", missing},
		{"library", "list", missing},
	})

	// Garbage cursor returns invalid_cursor without raw Go JSON syntax error text.
	code, out, _ := execute(t, []string{"content", "read", uninit, "--root", uninit, "--asset", asset, "--cursor", "gQ", "--json"}, nil)
	var env Envelope
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("garbage cursor JSON parse failed: %q %v", out, err)
	}
	if code != 1 || env.ErrorCode != "invalid_cursor" || strings.Contains(env.Error, "invalid character") {
		t.Fatalf("garbage cursor: code=%d env=%+v", code, env)
	}
}

func TestRefusedExportPrintsNoCopyEvidence(t *testing.T) {
	lib := t.TempDir()
	if code, _, errOut := execute(t, []string{"library", "init", lib}, nil); code != 0 {
		t.Fatalf("init failed: %s", errOut)
	}
	book := writeEPUBWithChapters(t, t.TempDir(), "export.epub", []string{"One chapter."})
	code, out, errOut := execute(t, []string{"library", "import", lib, book, "--json"}, nil)
	if code != 0 {
		t.Fatalf("import preview failed: %s", errOut)
	}
	var env struct {
		Data struct {
			AssetID string `json:"asset_id"`
			Plan    string `json:"plan"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := execute(t, []string{"library", "import", lib, book, "--apply", "--plan", env.Data.Plan}, nil); code != 0 {
		t.Fatalf("import apply failed: %s", errOut)
	}
	controlOut := filepath.Join(lib, ".nemalo", "out")
	code, out, errOut = execute(t, []string{"library", "export", lib, "--asset", env.Data.AssetID, "--output", controlOut}, nil)
	if code != 1 {
		t.Fatalf("refused export code=%d want 1 (out=%q err=%q)", code, out, errOut)
	}
	if out != "" {
		t.Fatalf("refused export printed stdout copy evidence: %q", out)
	}
	if !strings.Contains(errOut, "outside .nemalo") {
		t.Fatalf("refused export stderr=%q, want outside .nemalo", errOut)
	}
}

func TestLibraryCheckAfterFlagValidation(t *testing.T) {
	lib := t.TempDir()
	if code, _, errOut := execute(t, []string{"library", "init", lib}, nil); code != 0 {
		t.Fatalf("init failed: %s", errOut)
	}
	book := writeEPUBWithChapters(t, t.TempDir(), "check.epub", []string{"Check content."})
	imp, err := library.Import(context.Background(), library.ImportRequest{Library: lib, Source: book, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	code, out, errOut := execute(t, []string{"library", "check", lib, "--after", imp.AssetID, "--json"}, nil)
	if code != 0 || !strings.Contains(out, `"start_after":"`+imp.AssetID+`"`) {
		t.Fatalf("check --after failed: code=%d out=%q err=%q", code, out, errOut)
	}
	code, _, errOut = execute(t, []string{"library", "check", lib, "--after", "not-an-id"}, nil)
	if code != 1 || !strings.Contains(errOut, "sha256:") {
		t.Fatalf("bad --after: code=%d err=%q", code, errOut)
	}
}
