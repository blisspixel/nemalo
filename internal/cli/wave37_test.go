package cli

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/library"
)

func seedCLIOperationsNearCap(t *testing.T, root string, imp library.ImportResult, targetBytes int) {
	t.Helper()
	type opLine struct {
		SchemaVersion       int    `json:"schema_version"`
		Sequence            int    `json:"sequence"`
		LibraryID           string `json:"library_id"`
		OperationID         string `json:"operation_id"`
		Event               string `json:"event"`
		Source              string `json:"source"`
		AssetID             string `json:"asset_id"`
		Format              string `json:"format"`
		Bytes               int64  `json:"bytes"`
		Status              string `json:"status"`
		Reason              string `json:"reason"`
		At                  string `json:"at"`
		ImportSourceSHA256  string `json:"import_source_sha256,omitempty"`
		ImportHoldingSHA256 string `json:"import_holding_sha256,omitempty"`
	}
	opsPath := filepath.Join(root, ".nemalo", "operations.jsonl")
	data, err := os.ReadFile(opsPath)
	if err != nil {
		t.Fatal(err)
	}
	st, err := library.LibraryStatus(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	seq := len(bytes.Split(bytes.TrimSuffix(data, []byte{'\n'}), []byte{'\n'}))
	padSrc := strings.Repeat("p", 4000)
	var buf bytes.Buffer
	buf.Write(data)
	for i := 1; buf.Len() < targetBytes; i++ {
		srcStr := padSrc
		if targetBytes-buf.Len() < 9000 {
			srcStr = "p"
		}
		opID := fmt.Sprintf("operation:%032x", 2000+i)
		var pair bytes.Buffer
		pairSeq := seq
		for _, ev := range []string{"rescan_intent", "rescan_completed"} {
			pairSeq++
			b, err := json.Marshal(opLine{
				SchemaVersion: 1, Sequence: pairSeq, LibraryID: st.LibraryID, OperationID: opID,
				Event: ev, Source: srcStr, AssetID: imp.AssetID, Format: imp.Format,
				Bytes: imp.Bytes, Status: imp.Status, Reason: imp.Reason,
				At: time.Unix(1700002000+int64(pairSeq), 0).UTC().Format(time.RFC3339Nano),
			})
			if err != nil {
				t.Fatal(err)
			}
			pair.Write(b)
			pair.WriteByte('\n')
		}
		if buf.Len()+pair.Len() > 4<<20 {
			break
		}
		buf.Write(pair.Bytes())
		seq = pairSeq
	}
	if err := os.WriteFile(opsPath, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestWave37CLIStatusHeadroomAndJournalFullErrorCode(t *testing.T) {
	ctx := context.Background()
	root, state := t.TempDir(), t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	svc := app.Service{Scanner: citationScanner{t}}
	imp, err := svc.Import(ctx, library.ImportRequest{Library: root, Source: writeCLIEPUB(t, t.TempDir()), Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	seedCLIOperationsNearCap(t, root, imp, (4<<20)-750)

	run := func(args ...string) (int, string) {
		var out, stderr bytes.Buffer
		code := Execute(ctx, args, &out, &stderr, svc, func(string) string { return "" }, func() (config.Paths, error) {
			return config.Paths{Config: filepath.Join(state, "missing"), State: state}, nil
		}, nil)
		return code, out.String() + stderr.String()
	}

	code, statusOut := run("library", "status", root, "--json")
	if code != 0 {
		t.Fatalf("library status failed (%d): %s", code, statusOut)
	}
	var stEnv struct {
		Data library.State `json:"data"`
	}
	if err := json.Unmarshal([]byte(statusOut), &stEnv); err != nil {
		t.Fatal(err, statusOut)
	}
	foundWarn := false
	for _, j := range stEnv.Data.Journals {
		if j.Name == "operations.jsonl" && j.Warning && j.Percent >= 90 {
			foundWarn = true
		}
	}
	if !foundWarn {
		t.Fatalf("expected >=90%% warning in CLI library status: %+v", stEnv.Data.Journals)
	}

	// Build a distinct EPUB so import needs a new operations entry and returns error_code="journal_full".
	var epubBuf bytes.Buffer
	z := zip.NewWriter(&epubBuf)
	for _, entry := range []struct {
		name, body string
		store      bool
	}{
		{"mimetype", "application/epub+zip", true},
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`, false},
		{"book.opf", `<package xmlns="http://www.idpf.org/2007/opf"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Second</dc:title><dc:language>en</dc:language></metadata><manifest><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`, false},
		{"c.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Overflow</p></body></html>`, false},
	} {
		m := zip.Deflate
		if entry.store {
			m = zip.Store
		}
		h, err := z.CreateHeader(&zip.FileHeader{Name: entry.name, Method: m})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := h.Write([]byte(entry.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	second := filepath.Join(t.TempDir(), "second.epub")
	if err := os.WriteFile(second, epubBuf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}

	code, errOut := run("library", "import", root, second, "--apply", "--json")
	if code == 0 {
		t.Fatalf("expected non-zero exit on journal_full: %s", errOut)
	}
	var errEnv struct {
		ErrorCode string `json:"error_code"`
		Error     string `json:"error"`
	}
	if err := json.Unmarshal([]byte(errOut), &errEnv); err != nil {
		t.Fatal(err, errOut)
	}
	if errEnv.ErrorCode != "journal_full" {
		t.Fatalf("expected error_code=journal_full, got %+v", errEnv)
	}
}
