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
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestContentSearchFindsAPassageAndRejectsBadUse(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	book := holdCLIBook(t, ctx, root, "one.epub", cliEPUB("The word kelpwort stays in the file."))
	paths := func() (config.Paths, error) {
		return config.Paths{Config: filepath.Join(t.TempDir(), "missing.json")}, nil
	}
	run := func(args ...string) (int, string, string) {
		t.Helper()
		return execute(t, args, nil)
	}
	for _, args := range [][]string{
		{"content", "search"},
		{"content", "search", "--query", "kelpwort"},
		{"content", "search", "--library", root},
		{"content", "search", "--library", root, "--query", "kelpwort", "extra"},
		{"content", "search", "--library", root, "--query", "well-known"},
		{"content", "search", "--library", root, "--query", "kelpwort", "--asset", book.AssetID},
		{"content", "search", "--library", root, "--query", "kelpwort", "--root", root},
		{"content", "search", "--library", root, "--query", "kelpwort", "--holding", book.AssetID, "--collection", filepath.Join(root, "missing.json")},
	} {
		if code, out, stderr := run(args...); code != 2 || out != "" {
			t.Fatal(args, code, out, stderr)
		}
	}
	code, out, stderr := run("content", "search", "--library", root, "--query", "Kelpwort")
	if code != 0 || stderr != "" || !strings.Contains(out, "Passage search: matches found") || !strings.Contains(out, "Complete: yes") || !strings.Contains(out, "kelpwort") || strings.Contains(out, "Kelpwort stays") || strings.Contains(out, "Continue with:") {
		t.Fatal(code, out, stderr)
	}
	if !strings.Contains(out, "Next: nemalo content read ") || !strings.Contains(out, "--root ") || !strings.Contains(out, "--asset "+book.AssetID) || !strings.Contains(out, "--cursor ") || strings.Contains(out, "Read with --cursor") {
		t.Fatal(out)
	}
	if _, err := os.Stat(filepath.Join(root, ".nemalo", "bookmarks.jsonl")); !os.IsNotExist(err) {
		t.Fatal("search wrote a bookmark", err)
	}
	code, out, stderr = run("content", "search", "--library", root, "--query", "Kelpwort", "--json")
	if code != 0 || stderr != "" {
		t.Fatal(code, out, stderr)
	}
	var env struct {
		Data  app.PassageResult `json:"data"`
		Error string            `json:"error"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatal(err)
	}
	if env.Error != "" || env.Data.SchemaVersion != 1 || env.Data.Status != "matches_found" || !env.Data.Complete || len(env.Data.Hits) != 1 || !strings.Contains(env.Data.Hits[0].Excerpt, "kelpwort") || env.Data.Hits[0].AssetID != book.AssetID || strings.Contains(out, "Next:") {
		t.Fatal(env.Data.Status, env.Data.Hits, env.Error, out)
	}
	cancelled, cancel := context.WithCancel(ctx)
	cancel()
	var plain, errOut strings.Builder
	code = Execute(cancelled, []string{"content", "search", "--library", root, "--query", "kelpwort"}, &plain, &errOut, app.Service{}, func(string) string { return "" }, paths, nil)
	if code != 1 || !strings.Contains(plain.String(), "cancelled") || errOut.Len() == 0 {
		t.Fatal(code, plain.String(), errOut.String())
	}
	if code, out, _ := run("help", "content"); code != 0 || !strings.Contains(out, "content search --library DIRECTORY --query TEXT") {
		t.Fatal(code, out)
	}
}

func TestContentSearchCanonicalGraphemeWindowAndNoHitControls(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	// Issue 121 witness in an EPUB: NFD first, NFC second. Both occurrences
	// span 3 grapheme clusters, so earliest-on-tie selects [0,5) ("e\u0301 x")
	// for "é x" and [0,3) ("e\u0301") for "é", preserving exact original bytes.
	body := "e\u0301 x ...... \u00e9 x"
	book := holdCLIBook(t, ctx, root, "canon.epub", cliEPUB(body))
	run := func(args ...string) (int, string, string) {
		t.Helper()
		return execute(t, args, nil)
	}
	for _, tc := range []struct {
		query          string
		wantStart, end int
		wantSpan       string
	}{
		{"\u00e9", 0, 3, "e\u0301"},
		{"\u00e9 x", 0, 5, "e\u0301 x"},
	} {
		code, out, stderr := run("content", "search", "--library", root, "--query", tc.query, "--json")
		if code != 0 || stderr != "" {
			t.Fatalf("query %q: code=%d stderr=%q out=%q", tc.query, code, stderr, out)
		}
		var env struct {
			Data  app.PassageResult `json:"data"`
			Error string            `json:"error"`
		}
		if err := json.Unmarshal([]byte(out), &env); err != nil {
			t.Fatal(err)
		}
		if env.Error != "" || env.Data.Status != "matches_found" || !env.Data.Complete || len(env.Data.Hits) != 1 {
			t.Fatalf("query %q: %+v err=%q", tc.query, env.Data, env.Error)
		}
		hit := env.Data.Hits[0]
		if hit.AssetID != book.AssetID || hit.Start != tc.wantStart || hit.End != tc.end || hit.Excerpt != body+"\n" || hit.Excerpt[hit.Start-hit.ExcerptStart:hit.End-hit.ExcerptStart] != tc.wantSpan {
			t.Fatalf("query %q: hit=%+v want [%d,%d) (%q)", tc.query, hit, tc.wantStart, tc.end, tc.wantSpan)
		}
		code, readOut, readErr := run("content", "read", root, "--root", root, "--asset", book.AssetID, "--cursor", hit.Cursor, "--json")
		if code != 0 || readErr != "" {
			t.Fatalf("cursor read for %q failed: code=%d err=%q out=%q", tc.query, code, readErr, readOut)
		}
		var readEnv struct {
			Data  content.Result `json:"data"`
			Error string         `json:"error"`
		}
		if err := json.Unmarshal([]byte(readOut), &readEnv); err != nil {
			t.Fatal(err)
		}
		if readEnv.Error != "" || readEnv.Data.Locator == nil || readEnv.Data.Locator.Start != tc.wantStart || !strings.HasPrefix(readEnv.Data.Text, tc.wantSpan) {
			t.Fatalf("cursor read for %q: data=%+v err=%q", tc.query, readEnv.Data, readEnv.Error)
		}
	}
	// Explicit no-hit controls: accentless "e x" and absent term must report no_matches.
	for _, query := range []string{"e x", "absentterm"} {
		code, out, stderr := run("content", "search", "--library", root, "--query", query, "--json")
		if code != 0 || stderr != "" {
			t.Fatalf("no-hit query %q: code=%d stderr=%q", query, code, stderr)
		}
		var env struct {
			Data  app.PassageResult `json:"data"`
			Error string            `json:"error"`
		}
		if err := json.Unmarshal([]byte(out), &env); err != nil {
			t.Fatal(err)
		}
		if env.Error != "" || env.Data.Status != "no_matches" || !env.Data.Complete || len(env.Data.Hits) != 0 {
			t.Fatalf("no-hit query %q: %+v err=%q", query, env.Data, env.Error)
		}
	}
}
