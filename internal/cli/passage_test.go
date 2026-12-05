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
