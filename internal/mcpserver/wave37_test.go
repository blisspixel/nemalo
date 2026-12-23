package mcpserver

import (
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
	"github.com/blisspixel/nemalo/internal/library"
)

func seedMCPOperationsNearCap(t *testing.T, root string, imp library.ImportResult, targetBytes int) {
	t.Helper()
	type opLine struct {
		SchemaVersion int    `json:"schema_version"`
		Sequence      int    `json:"sequence"`
		LibraryID     string `json:"library_id"`
		OperationID   string `json:"operation_id"`
		Event         string `json:"event"`
		Source        string `json:"source"`
		AssetID       string `json:"asset_id"`
		Format        string `json:"format"`
		Bytes         int64  `json:"bytes"`
		Status        string `json:"status"`
		Reason        string `json:"reason"`
		At            string `json:"at"`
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
	padSrc := strings.Repeat("m", 4000)
	var buf bytes.Buffer
	buf.Write(data)
	for i := 1; buf.Len() < targetBytes; i++ {
		srcStr := padSrc
		if targetBytes-buf.Len() < 9000 {
			srcStr = "m"
		}
		opID := fmt.Sprintf("operation:%032x", 3000+i)
		var pair bytes.Buffer
		pairSeq := seq
		for _, ev := range []string{"rescan_intent", "rescan_completed"} {
			pairSeq++
			b, err := json.Marshal(opLine{
				SchemaVersion: 1, Sequence: pairSeq, LibraryID: st.LibraryID, OperationID: opID,
				Event: ev, Source: srcStr, AssetID: imp.AssetID, Format: imp.Format,
				Bytes: imp.Bytes, Status: imp.Status, Reason: imp.Reason,
				At: time.Unix(1700003000+int64(pairSeq), 0).UTC().Format(time.RFC3339Nano),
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

func TestWave37MCPJournalHeadroomAndJournalFullRefusal(t *testing.T) {
	ctx := context.Background()
	scope, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(scope, "library")
	if err := os.Mkdir(root, 0o700); err != nil {
		t.Fatal(err)
	}
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	src := epub(t, t.TempDir(), "<p>First holding.</p>")
	svc := app.Service{Scanner: noScanner{t}}
	imp, err := svc.Import(ctx, library.ImportRequest{Library: root, Source: src, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	seedMCPOperationsNearCap(t, root, imp, (4<<20)-750)

	s := connect(t, svc, Options{Scopes: []string{scope}, Write: true, Version: "test"})
	res, env := call(t, s, "library_status", map[string]any{"library": root})
	if res.IsError {
		t.Fatalf("library_status failed: %+v", env)
	}
	stBytes, _ := json.Marshal(env["data"])
	var st library.State
	_ = json.Unmarshal(stBytes, &st)
	warned := false
	for _, j := range st.Journals {
		if j.Name == "operations.jsonl" && j.Warning && j.Percent >= 90 {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("MCP library_status missing warning: %+v", st.Journals)
	}

	res, env = call(t, s, "library_check", map[string]any{"library": root})
	if res.IsError {
		t.Fatalf("library_check failed: %+v", env)
	}
	chkBytes, _ := json.Marshal(env["data"])
	var chk library.LibraryCheck
	_ = json.Unmarshal(chkBytes, &chk)
	if !chk.Healthy || len(chk.Next) == 0 || !strings.Contains(strings.Join(chk.Next, "\n"), "journal_full") {
		t.Fatalf("MCP library_check missing Next advisory: %+v", chk)
	}

	secondDir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	second := epub(t, secondDir, "<p>Overflow second book.</p>")
	s2 := connect(t, app.Service{Scanner: cleanScanner{}}, Options{Scopes: []string{scope, secondDir}, Write: true, Version: "test"})
	res, env = call(t, s2, "library_import_preview", map[string]any{"library": root, "source": second})
	if res.IsError {
		t.Fatalf("preview import should still succeed: %+v", env)
	}
	prevBytes, _ := json.Marshal(env["data"])
	var preview library.ImportResult
	_ = json.Unmarshal(prevBytes, &preview)

	res, env = call(t, s2, "library_import_apply", map[string]any{"library": root, "source": second, "plan": preview.Plan})
	errStr, _ := env["error"].(string)
	if !res.IsError || !strings.HasPrefix(errStr, "journal_full:") {
		t.Fatalf("expected journal_full prefix on MCP import refusal, got IsError=%v env=%+v", res.IsError, env)
	}
}
