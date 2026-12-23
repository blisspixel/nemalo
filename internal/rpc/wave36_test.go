package rpc

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestRPCLibraryCitationIncludePackage(t *testing.T) {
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
		{"book.opf", `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Emma</dc:title><dc:language>en</dc:language><dc:creator id="c1">Jane Austen</dc:creator><meta refines="#c1" property="role" scheme="marc:relators">aut</meta><dc:date>1815-12-23</dc:date><dc:publisher>John Murray</dc:publisher><meta property="schema:accessMode">textual</meta></metadata><manifest><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`, false},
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
	src := filepath.Join(t.TempDir(), "emma.epub")
	if err := os.WriteFile(src, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	raw, rpcErr := callRPC(t, srv, "library.import", map[string]any{"library": libDir, "source": src})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var preview library.ImportResult
	_ = json.Unmarshal(raw, &preview)
	if _, rpcErr := callRPC(t, srv, "library.import", map[string]any{"library": libDir, "source": src, "apply": true, "plan": preview.Plan}); rpcErr != nil {
		t.Fatal(rpcErr)
	}

	raw, rpcErr = callRPC(t, srv, "library.citation", map[string]any{"library": libDir, "asset_id": preview.AssetID})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var defRes app.CitationResult
	_ = json.Unmarshal(raw, &defRes)
	if defRes.PackageVerified || len(defRes.CSLJSON[0].Author) != 0 {
		t.Fatalf("default RPC citation projected package fields: %+v", defRes)
	}

	raw, rpcErr = callRPC(t, srv, "library.citation", map[string]any{"library": libDir, "asset_id": preview.AssetID, "include_package": true})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var pkgRes app.CitationResult
	_ = json.Unmarshal(raw, &pkgRes)
	if !pkgRes.PackageVerified || pkgRes.PackageStatus != "verified_epub_package" || pkgRes.Metadata == nil || pkgRes.Metadata.ByteStatus != "not_revalidated" {
		t.Fatalf("unexpected RPC include_package status: %+v", pkgRes)
	}
	if pkgRes.MetadataSHA256 != defRes.MetadataSHA256 || len(pkgRes.CSLJSON[0].Author) != 1 || pkgRes.CSLJSON[0].Author[0].Literal != "Jane Austen" || pkgRes.CSLJSON[0].Publisher != "John Murray" {
		t.Fatalf("unexpected RPC projected CSL item: %+v", pkgRes)
	}
	if pkgRes.Accessibility == nil || len(pkgRes.Accessibility.AccessModes) != 1 || pkgRes.Accessibility.AccessModes[0] != "textual" {
		t.Fatalf("unexpected RPC accessibility metadata: %+v", pkgRes.Accessibility)
	}
}
