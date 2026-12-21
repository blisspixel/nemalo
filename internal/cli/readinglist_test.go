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

func TestCLIReadingListLibbyPalaceAndOfflineLocalProof(t *testing.T) {
	stateDir := t.TempDir()
	handoffDir := filepath.Join(stateDir, "handoff")
	var launchedURLs []string
	var launchedFiles []string
	svc := app.Service{
		Handoff: handoffDir,
		OpenURL: func(_ context.Context, appName, rawURL string) error {
			launchedURLs = append(launchedURLs, rawURL)
			return nil
		},
		Launch: func(_ context.Context, appName, file string) error {
			launchedFiles = append(launchedFiles, file)
			return nil
		},
	}
	run := func(args []string) (int, string, string) {
		t.Helper()
		var out, errOut bytes.Buffer
		code := Execute(context.Background(), args, &out, &errOut, svc, func(string) string { return "" }, func() (config.Paths, error) {
			return config.Paths{Config: filepath.Join(stateDir, "missing.json"), State: stateDir}, nil
		}, nil)
		return code, out.String(), errOut.String()
	}

	lib := t.TempDir()
	if code, out, errOut := run([]string{"library", "init", lib}); code != 0 {
		t.Fatal(code, out, errOut)
	}
	epub := writeCLIEPUB(t, t.TempDir())
	code, out, errOut := run([]string{"library", "import", lib, epub, "--apply", "--json"})
	if code != 0 {
		t.Fatal(code, out, errOut)
	}
	var imp struct {
		Data library.ImportResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &imp); err != nil {
		t.Fatal(err)
	}

	// Enable and save bookmark on the local EPUB to verify offline reading continuity stays intact.
	if code, out, _ := run([]string{"bookmark", "enable", lib}); code != 0 {
		t.Fatal(code, out)
	}
	code, out, _ = run([]string{"content", "read", lib, "--root", lib, "--asset", imp.Data.AssetID, "--max-bytes", "4", "--json"})
	if code != 0 {
		t.Fatal(code, out)
	}
	var readEnv struct {
		Data struct {
			Continuation string `json:"continuation"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &readEnv); err != nil {
		t.Fatal(err)
	}
	if code, out, _ := run([]string{"bookmark", "save", lib, "--asset", imp.Data.AssetID, "--cursor", readEnv.Data.Continuation}); code != 0 {
		t.Fatal(code, out)
	}

	listFile := filepath.Join(t.TempDir(), "reading-list.json")
	// Add external Libby and Palace handoffs plus the local EPUB with the exact same visible title "Test".
	code, out, errOut = run([]string{
		"reading-list", "add", listFile,
		"--id", "libby-title",
		"--title", "Test",
		"--provider", "libby",
		"--url", "https://share.libbyapp.com/title/123456",
		"--catalog-url", "https://www.krl.org/resources/download/",
		"--provenance", "Kitsap Libby link",
	})
	if code != 0 || errOut != "" || !strings.Contains(out, "Reading list added") {
		t.Fatal(code, out, errOut)
	}
	code, out, errOut = run([]string{
		"reading-list", "add", listFile,
		"--id", "palace-title",
		"--title", "Test",
		"--provider", "palace",
		"--url", "https://catalog.thepalaceproject.org/WA0060",
	})
	if code != 0 || errOut != "" {
		t.Fatal(code, out, errOut)
	}
	code, out, errOut = run([]string{
		"reading-list", "add", listFile,
		"--id", "local-test",
		"--title", "Test",
		"--asset", imp.Data.AssetID,
	})
	if code != 0 || errOut != "" {
		t.Fatal(code, out, errOut)
	}

	// Check offline status JSON.
	code, out, _ = run([]string{"reading-list", "status", listFile, lib, "--json"})
	if code != 0 {
		t.Fatal(code, out)
	}
	var stEnv struct {
		Data library.ReadingListStatusResult `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &stEnv); err != nil {
		t.Fatal(err)
	}
	if stEnv.Data.Total != 3 ||
		stEnv.Data.Entries[0].ActionState != "open_in_provider" || stEnv.Data.Entries[0].Availability != "availability_unknown" ||
		stEnv.Data.Entries[1].ActionState != "open_in_provider" || stEnv.Data.Entries[1].Availability != "availability_unknown" ||
		stEnv.Data.Entries[2].ActionState != "read_offline" || stEnv.Data.Entries[2].Availability != "local_held" {
		t.Fatal(stEnv.Data)
	}

	// Preview and apply external open.
	code, out, _ = run([]string{"reading-list", "open", listFile, lib, "--id", "libby-title"})
	if code != 0 || !strings.Contains(out, "Preview only.") || len(launchedURLs) != 0 {
		t.Fatal(code, out)
	}
	code, out, _ = run([]string{"reading-list", "open", listFile, lib, "--id", "libby-title", "--apply"})
	if code != 0 || len(launchedURLs) != 1 || launchedURLs[0] != "https://share.libbyapp.com/title/123456" {
		t.Fatal(code, out, launchedURLs)
	}

	// Apply local open opens verified copy.
	code, out, _ = run([]string{"reading-list", "open", listFile, lib, "--id", "local-test", "--apply"})
	if code != 0 || len(launchedFiles) != 1 || !strings.HasPrefix(launchedFiles[0], handoffDir) {
		t.Fatal(code, out, launchedFiles)
	}

	// Local bookmark still resumes at saved place cleanly.
	code, out, _ = run([]string{"bookmark", "resume", lib, "--asset", imp.Data.AssetID, "--json"})
	if code != 0 || !strings.Contains(out, `"status":"restored"`) {
		t.Fatal(code, out)
	}

	// Invalid URLs fail with exit 2 and write nothing; .nemalo destination fails with permission_denied.
	if code, _, _ := run([]string{"reading-list", "add", listFile, "--title", "Bad", "--provider", "libby", "--url", "http://share.libbyapp.com/title/1"}); code != 2 {
		t.Fatal("expected exit 2 for http URL, got", code)
	}
	code, out, _ = run([]string{"reading-list", "add", filepath.Join(lib, ".nemalo", "bad.json"), "--title", "Bad", "--provider", "palace", "--url", "https://catalog.thepalaceproject.org/WA0060", "--json"})
	if code != 1 || !strings.Contains(out, `"error_code":"permission_denied"`) {
		t.Fatal(code, out)
	}

	// Remove entry and verify help works.
	code, out, _ = run([]string{"reading-list", "remove", listFile, "--id", "palace-title", "--json"})
	if code != 0 || !strings.Contains(out, `"total":2`) {
		t.Fatal(code, out)
	}
	code, out, _ = run([]string{"help", "reading-list"})
	if code != 0 || !strings.Contains(out, "reading-list add") {
		t.Fatal(code, out)
	}
}
