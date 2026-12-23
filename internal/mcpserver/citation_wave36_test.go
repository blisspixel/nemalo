package mcpserver

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
)

func epubWithPackageCitation(t *testing.T, dir string) string {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range []struct{ name, body string }{
		{"mimetype", "application/epub+zip"},
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`},
		{"book.opf", `<package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf"><dc:title>Sense and Sensibility</dc:title><dc:language>en</dc:language><dc:creator opf:role="aut">Jane Austen</dc:creator><dc:date opf:event="publication">1811</dc:date><dc:publisher>Thomas Egerton</dc:publisher><meta property="schema:accessMode">textual</meta><meta property="schema:accessibilityHazard">none</meta></metadata><manifest><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`},
		{"c.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Synthetic body.</p></body></html>`},
	} {
		method := zip.Deflate
		if f.name == "mimetype" {
			method = zip.Store
		}
		w, err := z.CreateHeader(&zip.FileHeader{Name: f.name, Method: method})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(f.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "book.epub")
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestMCPLibraryCitationIncludePackageAndRefusals(t *testing.T) {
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
	svc := app.Service{Scanner: noScanner{t}}
	imported, err := svc.Import(ctx, library.ImportRequest{Library: root, Source: epubWithPackageCitation(t, t.TempDir()), Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	s := connect(t, svc, Options{Scopes: []string{scope}, Version: "test"})

	// Default library_citation stays journal-only.
	res, env := call(t, s, "library_citation", map[string]any{"library": root, "asset": imported.AssetID})
	if res.IsError {
		t.Fatalf("default library_citation failed: %+v", env)
	}
	raw, _ := json.Marshal(env["data"])
	var defRes app.CitationResult
	_ = json.Unmarshal(raw, &defRes)
	if defRes.PackageVerified || len(defRes.CSLJSON[0].Author) != 0 {
		t.Fatalf("default MCP library_citation projected package data: %+v", defRes)
	}

	// Opt-in include_package verifies EPUB and projects creators, date, publisher.
	res, env = call(t, s, "library_citation", map[string]any{"library": root, "asset": imported.AssetID, "include_package": true})
	if res.IsError {
		t.Fatalf("include_package library_citation failed: %+v", env)
	}
	raw, _ = json.Marshal(env["data"])
	var pkgRes app.CitationResult
	_ = json.Unmarshal(raw, &pkgRes)
	if !pkgRes.PackageVerified || pkgRes.PackageStatus != "verified_epub_package" || pkgRes.MetadataSHA256 != defRes.MetadataSHA256 {
		t.Fatalf("unexpected package citation result: %+v", pkgRes)
	}
	if len(pkgRes.CSLJSON[0].Author) != 1 || pkgRes.CSLJSON[0].Author[0].Literal != "Jane Austen" || pkgRes.CSLJSON[0].Publisher != "Thomas Egerton" {
		t.Fatalf("unexpected CSL item: %+v", pkgRes.CSLJSON[0])
	}
	if pkgRes.Accessibility == nil || len(pkgRes.Accessibility.AccessModes) != 1 || pkgRes.Accessibility.AccessModes[0] != "textual" {
		t.Fatalf("unexpected MCP accessibility projection: %+v", pkgRes.Accessibility)
	}

	// Out-of-scope library refused even with include_package.
	if res, _ = call(t, s, "library_citation", map[string]any{"library": t.TempDir(), "asset": imported.AssetID, "include_package": true}); !res.IsError {
		t.Fatal("accepted out-of-scope library")
	}

	// Tampered stored EPUB fails cleanly.
	stored := filepath.Join(root, filepath.FromSlash(imported.Path))
	b, err := os.ReadFile(stored)
	if err != nil {
		t.Fatal(err)
	}
	b[len(b)-1] ^= 0xff
	if err := os.WriteFile(stored, b, 0o600); err != nil {
		t.Fatal(err)
	}
	res, _ = call(t, s, "library_citation", map[string]any{"library": root, "asset": imported.AssetID, "include_package": true})
	if !res.IsError {
		t.Fatal("tampered EPUB accepted under include_package")
	}
}
