package rpc

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave43RPCCitationExportAndReadingListOpen(t *testing.T) {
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

	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, entry := range []struct {
		name  string
		body  string
		store bool
	}{
		{"mimetype", "application/epub+zip", true},
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`, false},
		{"book.opf", `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Persuasion</dc:title><dc:language>en</dc:language><dc:creator id="c1">Jane Austen</dc:creator><meta refines="#c1" property="role" scheme="marc:relators">aut</meta><dc:date>1818-01-01</dc:date><dc:publisher>John Murray</dc:publisher><meta property="schema:accessMode">textual</meta></metadata><manifest><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`, false},
		{"c.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Body</p></body></html>`, false},
	} {
		method := zip.Deflate
		if entry.store {
			method = zip.Store
		}
		h, err := z.CreateHeader(&zip.FileHeader{Name: entry.name, Method: method})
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
	src := filepath.Join(t.TempDir(), "persuasion.epub")
	if err := os.WriteFile(src, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, rpcErr := callRPC(t, srv, "library.import", map[string]any{"library": libDir, "source": src})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var prev library.ImportResult
	_ = json.Unmarshal(raw, &prev)
	if _, rpcErr := callRPC(t, srv, "library.import", map[string]any{"library": libDir, "source": src, "apply": true, "plan": prev.Plan}); rpcErr != nil {
		t.Fatal(rpcErr)
	}

	raw, rpcErr = callRPC(t, srv, "library.citation_export", map[string]any{"library": libDir, "asset_id": prev.AssetID, "include_package": true, "format": "bibtex"})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var bib CitationExportResult
	if err := json.Unmarshal(raw, &bib); err != nil {
		t.Fatal(err)
	}
	if bib.Format != "bibtex" || !strings.Contains(bib.Text, "author = {Jane Austen}") || !bib.Result.PackageVerified {
		t.Fatalf("unexpected bibtex export: %+v", bib)
	}

	raw, rpcErr = callRPC(t, srv, "library.citation_export", map[string]any{"library": libDir, "asset_id": prev.AssetID, "include_package": true, "format": "ris"})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var ris CitationExportResult
	_ = json.Unmarshal(raw, &ris)
	if ris.Format != "ris" || !strings.Contains(ris.Text, "AU  - Jane Austen") || !strings.Contains(ris.Text, "ER  -") {
		t.Fatalf("unexpected ris export: %+v", ris)
	}

	raw, rpcErr = callRPC(t, srv, "library.citation_export", map[string]any{"library": libDir, "asset_id": prev.AssetID, "include_package": false, "format": "csl"})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var csl CitationExportResult
	_ = json.Unmarshal(raw, &csl)
	if csl.Format != "csl" || !strings.Contains(csl.Text, `"Persuasion"`) || csl.Result.PackageVerified {
		t.Fatalf("unexpected default csl export: %+v", csl)
	}

	raw, rpcErr = callRPC(t, srv, "library.citation_export", map[string]any{"library": libDir, "asset_id": prev.AssetID, "format": "summary"})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var sum CitationExportResult
	_ = json.Unmarshal(raw, &sum)
	if sum.Format != "summary" || !strings.Contains(sum.Text, "Citation") {
		t.Fatalf("unexpected summary export: %+v", sum)
	}

	if _, rpcErr = callRPC(t, srv, "library.citation_export", map[string]any{"library": libDir, "asset_id": prev.AssetID, "format": "xml"}); rpcErr == nil || rpcErr.Code != CodeInvalidParams {
		t.Fatalf("expected invalid params for unknown citation format, got %+v", rpcErr)
	}

	listPath := filepath.Join(root, "reading-list.json")
	raw, rpcErr = callRPC(t, srv, "reading_list.add", map[string]any{
		"path":     listPath,
		"library":  libDir,
		"title":    "External Libby Title",
		"provider": "libby",
		"url":      "https://share.libbyapp.com/title/99999",
	})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var added library.ReadingListChangeResult
	_ = json.Unmarshal(raw, &added)

	raw, rpcErr = callRPC(t, srv, "reading_list.open", map[string]any{"path": listPath, "id": added.Entry.ID, "apply": false})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var opened app.ReadingListOpenResult
	if err := json.Unmarshal(raw, &opened); err != nil {
		t.Fatal(err)
	}
	if opened.Applied || opened.Target != "https://share.libbyapp.com/title/99999" || opened.Entry.ActionState != library.ReadingListActionOpenProvider {
		t.Fatalf("unexpected reading_list.open preview: %+v", opened)
	}
	if _, rpcErr = callRPC(t, srv, "reading_list.open", map[string]any{"path": listPath, "id": "missing"}); rpcErr == nil || rpcErr.Code != CodeOperationFailed {
		t.Fatalf("expected operation failed for missing reading-list id, got %+v", rpcErr)
	}
}
