package cli

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
	"github.com/blisspixel/nemalo/internal/scanner"
)

type citationScanner struct{ t *testing.T }

func (s citationScanner) Scan(context.Context, string) scanner.Result {
	s.t.Fatal("citation invoked scanner")
	return scanner.Result{}
}

func citationFiles(t *testing.T, root string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(root, func(path string, entry os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if entry.IsDir() {
			files[path] = "directory"
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		files[path] = string(data)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return files
}

func TestCitationCLIUsesSharedServiceAndPreservesState(t *testing.T) {
	ctx := context.Background()
	root, state := t.TempDir(), t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	service := app.Service{Scanner: citationScanner{t}}
	source := writeCLIEPUB(t, t.TempDir())
	imported, err := service.Import(ctx, library.ImportRequest{Library: root, Source: source, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(imported.Path))); err != nil {
		t.Fatal(err)
	}
	before, stateBefore := citationFiles(t, root), citationFiles(t, state)
	run := func(args ...string) (int, string) {
		var out, stderr bytes.Buffer
		code := Execute(ctx, args, &out, &stderr, service, func(string) string { return "" }, func() (config.Paths, error) {
			return config.Paths{Config: filepath.Join(state, "missing"), State: state}, nil
		}, nil)
		return code, out.String() + stderr.String()
	}
	code, text := run("library", "citation", root, "--asset", imported.AssetID, "--json")
	var env struct {
		Data  app.CitationResult `json:"data"`
		Error string             `json:"error"`
	}
	if err := json.Unmarshal([]byte(text), &env); err != nil || code != 0 || env.Error != "" {
		t.Fatal(code, text, err)
	}
	direct, err := service.Citation(ctx, root, imported.AssetID)
	if err != nil || !reflect.DeepEqual(env.Data, direct) {
		t.Fatal("CLI differs from service", env.Data, direct, err)
	}
	if code, text := run("library", "citation", root, "--asset", imported.AssetID); code != 0 || !strings.Contains(text, "CSL-JSON item array") || !strings.Contains(text, "not revalidated") {
		t.Fatal(code, text)
	}
	if code, text := run("library", "citation", root, "--asset", imported.AssetID, "--format", "csl"); code != 0 || !strings.Contains(text, "CSL-JSON item array") {
		t.Fatal(code, text)
	}
	if code, text := run("library", "citation", root, "--asset", imported.AssetID, "--format", "bibtex"); code != 0 || !strings.Contains(text, "@misc{nemalo_") || !strings.Contains(text, "title = {Test}") || !strings.Contains(text, "language = {ja}") {
		t.Fatal(code, text)
	}
	if code, text := run("library", "citation", root, "--asset", imported.AssetID, "--format", "ris"); code != 0 || !strings.HasPrefix(text, "TY  - GEN\n") || !strings.Contains(text, "ER  - \n") {
		t.Fatal(code, text)
	}
	for _, args := range [][]string{
		{"library", "citation", root}, {"library", "citation", root, "extra", "--asset", imported.AssetID},
		{"library", "citation", root, "--asset", imported.AssetID, "--decode"}, {"library", "citation", root, "--asset", imported.AssetID, "--apply"},
		{"library", "citation", root, "--asset", imported.AssetID, "--format", "yaml"},
		{"library", "citation", root, "--asset", imported.AssetID, "--format", "bibtex", "--json"},
		{"library", "citation", root, "--asset", imported.AssetID, "--format", "ris", "--json"},
	} {
		if code, text := run(args...); code != 2 {
			t.Fatal("invalid citation request accepted", args, code, text)
		}
	}
	if code, _ := run("library", "citation", root, "--asset", "sha256:"+strings.Repeat("0", 64), "--json"); code != 1 {
		t.Fatal("absent holding accepted", code)
	}
	if !reflect.DeepEqual(before, citationFiles(t, root)) || !reflect.DeepEqual(stateBefore, citationFiles(t, state)) {
		t.Fatal("citation changed library or user state")
	}
}

func TestWave36CitationCLIPackageProjection(t *testing.T) {
	ctx := context.Background()
	root, state := t.TempDir(), t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	service := app.Service{Scanner: citationScanner{t}}
	source := writeCLIEPUBWithCreator(t, t.TempDir())
	imported, err := service.Import(ctx, library.ImportRequest{Library: root, Source: source, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	before, stateBefore := citationFiles(t, root), citationFiles(t, state)
	run := func(args ...string) (int, string) {
		var out, stderr bytes.Buffer
		code := Execute(ctx, args, &out, &stderr, service, func(string) string { return "" }, func() (config.Paths, error) {
			return config.Paths{Config: filepath.Join(state, "missing"), State: state}, nil
		}, nil)
		return code, out.String() + stderr.String()
	}

	code, text := run("library", "citation", root, "--asset", imported.AssetID, "--package", "--json")
	var env struct {
		Data  app.CitationResult `json:"data"`
		Error string             `json:"error"`
	}
	if err := json.Unmarshal([]byte(text), &env); err != nil || code != 0 || env.Error != "" {
		t.Fatal(code, text, err)
	}
	if !env.Data.PackageVerified || env.Data.PackageStatus != "verified_epub_package" || env.Data.Metadata == nil || env.Data.Metadata.ByteStatus != "not_revalidated" {
		t.Fatalf("unexpected CLI --package result: %+v", env.Data)
	}
	if len(env.Data.CSLJSON) != 1 || len(env.Data.CSLJSON[0].Author) != 1 || env.Data.CSLJSON[0].Author[0].Literal != "Jane Austen" || env.Data.CSLJSON[0].Publisher != "T. Egerton" {
		t.Fatalf("CLI --package missing projected metadata: %+v", env.Data.CSLJSON)
	}
	if code, bib := run("library", "citation", root, "--asset", imported.AssetID, "--package", "--format", "bibtex"); code != 0 || !strings.Contains(bib, "author = {Jane Austen}") || !strings.Contains(bib, "year = {1813}") || !strings.Contains(bib, "publisher = {T. Egerton}") {
		t.Fatalf("CLI --package bibtex unexpected (%d): %s", code, bib)
	}
	if code, ris := run("library", "citation", root, "--asset", imported.AssetID, "--package", "--format", "ris"); code != 0 || !strings.Contains(ris, "AU  - Jane Austen") || !strings.Contains(ris, "PY  - 1813") || !strings.Contains(ris, "PB  - T. Egerton") {
		t.Fatalf("CLI --package ris unexpected (%d): %s", code, ris)
	}
	if !reflect.DeepEqual(before, citationFiles(t, root)) || !reflect.DeepEqual(stateBefore, citationFiles(t, state)) {
		t.Fatal("citation --package changed library or user state")
	}
}

func TestWave40CitationCLIPDFAndAccessibility(t *testing.T) {
	ctx := context.Background()
	root, state := t.TempDir(), t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	service := app.Service{Scanner: citationScanner{t}}

	// Import a synthetic PDF with /Info /Author (no /Metadata XMP).
	pdfBytes := pdftest.Build(
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /Contents 4 0 R >>",
		pdftest.Stream("", "BT ET"),
		"<< /Author (Ada Lovelace) /CreationDate (D:20260101000000Z) >>",
	)
	// Wire /Info 5 0 R into trailer cleanly.
	pdfBytes = bytes.Replace(pdfBytes, []byte("/Root 1 0 R"), []byte("/Root 1 0 R /Info 5 0 R"), 1)
	pdfPath := filepath.Join(t.TempDir(), "notes.pdf")
	if err := os.WriteFile(pdfPath, pdfBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	imported, err := service.Import(ctx, library.ImportRequest{Library: root, Source: pdfPath, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	run := func(args ...string) (int, string) {
		var out, stderr bytes.Buffer
		code := Execute(ctx, args, &out, &stderr, service, func(string) string { return "" }, func() (config.Paths, error) {
			return config.Paths{Config: filepath.Join(state, "missing"), State: state}, nil
		}, nil)
		return code, out.String() + stderr.String()
	}
	code, text := run("library", "citation", root, "--asset", imported.AssetID, "--package", "--json")
	var env struct {
		Data  app.CitationResult `json:"data"`
		Error string             `json:"error"`
	}
	if err := json.Unmarshal([]byte(text), &env); err != nil || code != 0 || env.Error != "" {
		t.Fatalf("PDF CLI citation failed (%d): %s (%v)", code, text, err)
	}
	if !env.Data.PackageVerified || env.Data.PackageStatus != "verified_pdf_package" || env.Data.CSLJSON[0].Author[0].Literal != "Ada Lovelace" || env.Data.CSLJSON[0].Issued != nil {
		t.Fatalf("unexpected CLI PDF package citation: %+v", env.Data)
	}
}

func TestCitationCLITranslatorExports(t *testing.T) {
	for _, tc := range []struct{ version, credits string }{
		{"2.0", `<dc:creator opf:role="trl">Ink and Tide</dc:creator><dc:date opf:event="publication">2012-02-29</dc:date>`},
		{"3.0", `<dc:creator id="team">Ink and Tide</dc:creator><meta refines="#team" property="role" scheme="marc:relators">trl</meta><dc:date>2012-02-29</dc:date>`},
	} {
		t.Run(tc.version, func(t *testing.T) {
			root, state := t.TempDir(), t.TempDir()
			if _, err := library.Initialize(t.Context(), root); err != nil {
				t.Fatal(err)
			}
			opf := `<package xmlns="http://www.idpf.org/2007/opf" version="` + tc.version + `" unique-identifier="book">
				<metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf">
				<dc:identifier id="book">urn:example:tide</dc:identifier><dc:title>City Harbor</dc:title><dc:language>en</dc:language>` + tc.credits + `
				</metadata><manifest><item id="c" href="chapter.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`
			service := app.Service{Scanner: citationScanner{t}}
			source := writeCLICitationEPUB(t, t.TempDir(), opf)
			imported, err := service.Import(t.Context(), library.ImportRequest{Library: root, Source: source, Apply: true})
			if err != nil {
				t.Fatal(err)
			}
			run := func(flags ...string) string {
				t.Helper()
				var out, stderr bytes.Buffer
				args := append([]string{"library", "citation", root, "--asset", imported.AssetID, "--package"}, flags...)
				code := Execute(t.Context(), args, &out, &stderr, service, func(string) string { return "" }, func() (config.Paths, error) {
					return config.Paths{Config: filepath.Join(state, "missing"), State: state}, nil
				}, nil)
				if code != 0 {
					t.Fatalf("citation %v: %s %s", flags, out.String(), stderr.String())
				}
				return out.String()
			}
			var env struct{ Data app.CitationResult }
			if err := json.Unmarshal([]byte(run("--json")), &env); err != nil || len(env.Data.CSLJSON) != 1 {
				t.Fatalf("CSL result: %+v, %v", env.Data, err)
			}
			item := env.Data.CSLJSON[0]
			if len(item.Author) != 0 || len(item.Translator) != 1 || item.Translator[0].Literal != "Ink and Tide" || item.Issued == nil || !reflect.DeepEqual(item.Issued.DateParts, [][]int{{2012, 2, 29}}) {
				t.Errorf("CSL role/date: %+v", item)
			}
			if bib := run("--format", "bibtex"); !strings.Contains(bib, "translator = {{Ink and Tide}}") || strings.Contains(bib, "author =") || !strings.Contains(bib, "date = {2012-02-29}") {
				t.Errorf("BibTeX role/date: %s", bib)
			}
			if ris := run("--format", "ris"); !strings.Contains(ris, "Translator: Ink and Tide") || strings.Contains(ris, "\nAU  - ") || !strings.Contains(ris, "DA  - 2012/02/29/") {
				t.Errorf("RIS role/date: %s", ris)
			}
		})
	}
}

func writeCLIEPUBWithCreator(t *testing.T, dir string) string {
	t.Helper()
	return writeCLICitationEPUB(t, dir, `<package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf"><dc:title>Pride and Prejudice</dc:title><dc:language>en</dc:language><dc:creator opf:role="aut">Jane Austen</dc:creator><dc:date opf:event="publication">1813</dc:date><dc:publisher>T. Egerton</dc:publisher></metadata><manifest><item id="c" href="chapter.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`)
}

func writeCLICitationEPUB(t *testing.T, dir, opf string) string {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, entry := range []struct {
		name  string
		body  string
		store bool
	}{
		{"mimetype", "application/epub+zip", true},
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`, false},
		{"book.opf", opf, false},
		{"chapter.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Hello</p></body></html>`, false},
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
	p := filepath.Join(dir, "book.epub")
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}
