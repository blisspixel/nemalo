package rpc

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

func seedRPCOperationsNearCap(t *testing.T, root string, imp library.ImportResult, targetBytes int) {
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
	padSrc := strings.Repeat("r", 4000)
	var buf bytes.Buffer
	buf.Write(data)
	for i := 1; buf.Len() < targetBytes; i++ {
		srcStr := padSrc
		if targetBytes-buf.Len() < 9000 {
			srcStr = "r"
		}
		opID := fmt.Sprintf("operation:%032x", 4000+i)
		var pair bytes.Buffer
		pairSeq := seq
		for _, ev := range []string{"rescan_intent", "rescan_completed"} {
			pairSeq++
			b, err := json.Marshal(opLine{
				SchemaVersion: 1, Sequence: pairSeq, LibraryID: st.LibraryID, OperationID: opID,
				Event: ev, Source: srcStr, AssetID: imp.AssetID, Format: imp.Format,
				Bytes: imp.Bytes, Status: imp.Status, Reason: imp.Reason,
				At: time.Unix(1700004000+int64(pairSeq), 0).UTC().Format(time.RFC3339Nano),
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

func TestWave37RPCJournalHeadroomAndCodeJournalFull(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib")
	if err := os.MkdirAll(libDir, 0o700); err != nil {
		t.Fatal(err)
	}
	svc := app.New()
	svc.Scanner = fakeRPCScanner{}
	srv := New(Options{
		Service:        svc,
		Paths:          config.Paths{Config: filepath.Join(root, "config.json"), State: filepath.Join(root, "state"), Cache: filepath.Join(root, "cache")},
		Config:         config.Config{Library: libDir},
		NetworkEnabled: false,
	})
	if _, rpcErr := callRPC(t, srv, "library.init", map[string]any{"library": libDir}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	src := filepath.Join(t.TempDir(), "one.epub")
	if err := os.WriteFile(src, rpcFixtureEPUB(t), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, rpcErr := callRPC(t, srv, "library.import", map[string]any{"library": libDir, "source": src})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var preview library.ImportResult
	_ = json.Unmarshal(raw, &preview)
	raw, rpcErr = callRPC(t, srv, "library.import", map[string]any{"library": libDir, "source": src, "apply": true, "plan": preview.Plan})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var applied library.ImportResult
	_ = json.Unmarshal(raw, &applied)

	seedRPCOperationsNearCap(t, libDir, applied, (4<<20)-750)
	raw, rpcErr = callRPC(t, srv, "library.status", map[string]any{"library": libDir})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var st library.State
	_ = json.Unmarshal(raw, &st)
	warned := false
	for _, j := range st.Journals {
		if j.Name == "operations.jsonl" && j.Warning && j.Percent >= 90 {
			warned = true
		}
	}
	if !warned {
		t.Fatalf("RPC library.status missing warning: %+v", st.Journals)
	}

	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, e := range []struct {
		name, body string
		store      bool
	}{
		{"mimetype", "application/epub+zip", true},
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`, false},
		{"book.opf", `<package xmlns="http://www.idpf.org/2007/opf"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Overflow</dc:title><dc:language>en</dc:language></metadata><manifest><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`, false},
		{"c.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Overflow RPC</p></body></html>`, false},
	} {
		m := zip.Deflate
		if e.store {
			m = zip.Store
		}
		h, _ := z.CreateHeader(&zip.FileHeader{Name: e.name, Method: m})
		_, _ = h.Write([]byte(e.body))
	}
	_ = z.Close()
	second := filepath.Join(t.TempDir(), "two.epub")
	if err := os.WriteFile(second, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, rpcErr = callRPC(t, srv, "library.import", map[string]any{"library": libDir, "source": second})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var prev2 library.ImportResult
	_ = json.Unmarshal(raw, &prev2)

	_, rpcErr = callRPC(t, srv, "library.import", map[string]any{"library": libDir, "source": second, "apply": true, "plan": prev2.Plan})
	if rpcErr == nil || rpcErr.Code != CodeJournalFull {
		t.Fatalf("expected RPC CodeJournalFull (%d), got %+v", CodeJournalFull, rpcErr)
	}
}
