package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
)

type quietEvalProvider struct {
	eval discovery.Evaluation
}

func (p quietEvalProvider) Search(context.Context, string, int, int) (discovery.Page, error) {
	return discovery.Page{}, nil
}

func (p quietEvalProvider) Evaluate(context.Context, string) (discovery.Evaluation, error) {
	return p.eval, nil
}

func (p quietEvalProvider) Download(context.Context, discovery.OfferedFile) (*http.Response, error) {
	return nil, nil
}

func TestQuietModeTextAndJSONCompaction(t *testing.T) {
	dir := t.TempDir()
	pdfPath := filepath.Join(dir, "paper.pdf")
	if err := os.WriteFile(pdfPath, pdftest.Pages("", "Alpha Bravo Charlie."), 0o600); err != nil {
		t.Fatal(err)
	}

	// Default output retains full standing limitations and omits notice_ids.
	code, fullOut, stderr := execute(t, []string{"check", pdfPath}, nil)
	if code != 0 || stderr != "" || !strings.Contains(fullOut, "Limit: Limited checks do not establish safety, semantic completeness, or edition quality.") {
		t.Fatalf("unexpected default check output: code=%d stderr=%q out=%s", code, stderr, fullOut)
	}
	code, fullJSON, stderr := execute(t, []string{"check", pdfPath, "--json"}, nil)
	if code != 0 || stderr != "" || strings.Contains(fullJSON, `"notice_ids"`) {
		t.Fatalf("unexpected default check JSON: code=%d stderr=%q out=%s", code, stderr, fullJSON)
	}

	// --quiet and -q replace registered standing notices with a one-line pointer in text mode.
	for _, flagName := range []string{"--quiet", "-q"} {
		code, quietOut, errOut := execute(t, []string{"check", pdfPath, flagName}, nil)
		if code != 0 || errOut != "" {
			t.Fatalf("check %s failed: code=%d err=%q", flagName, code, errOut)
		}
		if strings.Contains(quietOut, "Limit: Limited checks do not establish safety") {
			t.Fatalf("standing notice should have been compacted with %s:\n%s", flagName, quietOut)
		}
		if !strings.Contains(quietOut, "Notices: 3 standard notice(s) omitted (") || !strings.Contains(quietOut, "omit --quiet for full text.") {
			t.Fatalf("missing pointer line for %s:\n%s", flagName, quietOut)
		}
	}

	// --json --quiet moves registered limitations to notice_ids while leaving findings untouched.
	code, quietJSON, errOut := execute(t, []string{"check", pdfPath, "--json", "--quiet"}, nil)
	if code != 0 || errOut != "" {
		t.Fatalf("check --json --quiet failed: code=%d err=%q", code, errOut)
	}
	var env struct {
		Status    string   `json:"status"`
		NoticeIDs []string `json:"notice_ids"`
		Data      struct {
			Limitations []string `json:"limitations"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(quietJSON), &env); err != nil {
		t.Fatalf("decode JSON: %v\n%s", err, quietJSON)
	}
	if env.Status != "ok" || len(env.NoticeIDs) != 3 || len(env.Data.Limitations) != 0 {
		t.Fatalf("unexpected JSON compaction envelope: %+v", env)
	}
}

func TestQuietModePreservesNonStandingNoticesAcrossEvaluateAndContent(t *testing.T) {
	customNotice := "OpenAlex marks this work as retracted; verify before relying on it."
	provider := quietEvalProvider{
		eval: discovery.Evaluation{
			ID:       "openalex:W123",
			Source:   "openalex",
			Complete: true,
			Title:    []string{"Study"},
			Access:   "discovery_only",
			Limitations: []string{
				customNotice,
				"OpenAlex metadata is untrusted evidence, not verification of rights, edition identity, or completeness.",
			},
		},
	}

	run := func(args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		s := app.Service{Providers: map[string]app.Searcher{"openalex": provider}}
		code := Execute(context.Background(), args, &out, &errOut, s, func(string) string { return "" }, func() (config.Paths, error) {
			return config.Paths{Config: filepath.Join(t.TempDir(), "none"), State: t.TempDir()}, nil
		}, nil)
		return code, out.String(), errOut.String()
	}

	code, textOut, errOut := run("evaluate", "openalex:W123", "-q")
	if code != 0 || errOut != "" {
		t.Fatalf("evaluate -q failed: code=%d err=%q", code, errOut)
	}
	if !strings.Contains(textOut, "Limit: "+customNotice) {
		t.Fatalf("custom/retracted notice must stay in full:\n%s", textOut)
	}
	if strings.Contains(textOut, "OpenAlex metadata is untrusted evidence") {
		t.Fatalf("standing notice should be omitted:\n%s", textOut)
	}
	if !strings.Contains(textOut, "Notices: 1 standard notice(s) omitted (notice.discovery.openalex_untrusted); omit --quiet for full text.") {
		t.Fatalf("expected 1 omitted notice pointer:\n%s", textOut)
	}

	code, jsonOut, errOut := run("evaluate", "openalex:W123", "--json", "--quiet")
	if code != 0 || errOut != "" {
		t.Fatalf("evaluate --json --quiet failed: code=%d err=%q", code, errOut)
	}
	var env struct {
		NoticeIDs []string `json:"notice_ids"`
		Data      struct {
			Limitations []string `json:"limitations"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &env); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if len(env.NoticeIDs) != 1 || env.NoticeIDs[0] != "notice.discovery.openalex_untrusted" {
		t.Fatalf("unexpected notice_ids: %v", env.NoticeIDs)
	}
	if len(env.Data.Limitations) != 1 || env.Data.Limitations[0] != customNotice {
		t.Fatalf("custom notice missing from limitations: %v", env.Data.Limitations)
	}

	// Content read + locate + library import under --quiet
	root := t.TempDir()
	lib := filepath.Join(root, "lib")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatal(err)
	}
	pdfPath := filepath.Join(root, "book.pdf")
	if err := os.WriteFile(pdfPath, pdftest.Pages("", "Normalized Target\nSecond line."), 0o600); err != nil {
		t.Fatal(err)
	}
	code, initOut, errOut := execute(t, []string{"library", "init", lib, "--quiet"}, nil)
	if code != 0 || errOut != "" || !strings.Contains(initOut, "Control state: initialized") || !strings.Contains(initOut, "notice.library.state_control_metadata_only") {
		t.Fatalf("library init --quiet failed: %d %q %q", code, initOut, errOut)
	}
	code, impOut, errOut := execute(t, []string{"library", "import", lib, pdfPath, "--apply", "--quiet"}, nil)
	if code != 0 || errOut != "" {
		t.Fatalf("library import --quiet failed: %d %q %q", code, impOut, errOut)
	}
	if strings.Contains(impOut, "Limitation: Import copies the assessed bytes") || !strings.Contains(impOut, "Notices:") {
		t.Fatalf("expected compacted import output:\n%s", impOut)
	}

	// Extract asset ID from library list json
	code, listOut, _ := execute(t, []string{"library", "list", lib, "--json", "--quiet"}, nil)
	var listEnv struct {
		Data struct {
			Holdings []struct {
				ID string `json:"id"`
			} `json:"holdings"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(listOut), &listEnv); err != nil || code != 0 || len(listEnv.Data.Holdings) != 1 {
		t.Fatalf("library list --json --quiet failed: code=%d err=%v %s", code, err, listOut)
	}
	assetID := listEnv.Data.Holdings[0].ID

	code, readOut, errOut := execute(t, []string{"content", "read", lib, "--asset", assetID, "--representation", "pdf-text/1", "--quiet"}, nil)
	if code != 0 || errOut != "" {
		t.Fatalf("content read --quiet failed: %d %q %q", code, readOut, errOut)
	}
	if !strings.Contains(readOut, "Normalized Target") || strings.Contains(readOut, "Delivery is not evidence of reading") || !strings.Contains(readOut, "Notices:") {
		t.Fatalf("unexpected content read --quiet output:\n%s", readOut)
	}

	code, locOut, errOut := execute(t, []string{"content", "locate", lib, "--asset", assetID, "--representation", "pdf-text/1", "--text", "normalized target", "--match", "normalized", "-q"}, nil)
	if code != 0 || errOut != "" {
		t.Fatalf("content locate -q failed: %d %q %q", code, locOut, errOut)
	}
	if !strings.Contains(locOut, "Normalized matches: 1") || strings.Contains(locOut, "Delivery is not evidence of reading") || !strings.Contains(locOut, "notice.content.delivery_not_evidence") {
		t.Fatalf("unexpected content locate -q output:\n%s", locOut)
	}

	code, locJSON, errOut := execute(t, []string{"content", "locate", lib, "--asset", assetID, "--representation", "pdf-text/1", "--text", "normalized target", "--match", "normalized", "--json", "-q"}, nil)
	if code != 0 || errOut != "" {
		t.Fatalf("content locate --json -q failed: %d %q %q", code, locJSON, errOut)
	}
	var locEnv struct {
		NoticeIDs []string `json:"notice_ids"`
		Data      struct {
			Limitations []string `json:"limitations"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(locJSON), &locEnv); err != nil {
		t.Fatalf("decode locate json: %v", err)
	}
	if len(locEnv.Data.Limitations) != 0 || !strings.Contains(strings.Join(locEnv.NoticeIDs, ","), "notice.content.locate_normalized") {
		t.Fatalf("expected compacted locate notice_ids without limitations: %+v", locEnv)
	}
}

func TestQuietConfigEnvAndExplicitFalseOverride(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"quiet":true}`), 0o600); err != nil {
		t.Fatal(err)
	}
	pdfPath := filepath.Join(dir, "sample.pdf")
	if err := os.WriteFile(pdfPath, pdftest.Pages("", "Text"), 0o600); err != nil {
		t.Fatal(err)
	}

	runEnv := func(env map[string]string, args ...string) (int, string, string) {
		var out, errOut bytes.Buffer
		paths := func() (config.Paths, error) { return config.Paths{Config: cfgPath, State: dir}, nil }
		code := Execute(context.Background(), args, &out, &errOut, app.New(), func(k string) string { return env[k] }, paths, nil)
		return code, out.String(), errOut.String()
	}

	// Config enables quiet by default.
	code, out, stderr := runEnv(nil, "check", pdfPath, "--config", cfgPath)
	if code != 0 || stderr != "" || !strings.Contains(out, "Notices: 3 standard notice(s) omitted") {
		t.Fatalf("expected config quiet=true to compact check output: %d %q %q", code, stderr, out)
	}

	// --quiet=false overrides config quiet=true and NEMALO_QUIET=1.
	code, out, stderr = runEnv(map[string]string{"NEMALO_QUIET": "1"}, "check", pdfPath, "--config", cfgPath, "--quiet=false")
	if code != 0 || stderr != "" || strings.Contains(out, "Notices:") || !strings.Contains(out, "Limit: Limited checks do not establish safety") {
		t.Fatalf("expected --quiet=false to restore full notices: %d %q %q", code, stderr, out)
	}

	// Interactive commands reject --quiet and -q.
	if code, _, _ := execute(t, []string{"tui", "--quiet"}, nil); code != 2 {
		t.Fatalf("expected tui --quiet to exit 2, got %d", code)
	}
	if code, _, _ := execute(t, []string{"tui", "-q"}, nil); code != 2 {
		t.Fatalf("expected tui -q to exit 2, got %d", code)
	}
}
