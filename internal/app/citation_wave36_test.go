package app

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/library"
)

func buildPackageCitationEPUB(t *testing.T, opf string) []byte {
	t.Helper()
	files := map[string]string{
		"mimetype":               "application/epub+zip",
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"book.opf":               opf,
		"unit.xhtml":             `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Synthetic citation chapter.</p></body></html>`,
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	h, err := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := h.Write([]byte(files["mimetype"])); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"META-INF/container.xml", "book.opf", "unit.xhtml"} {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(files[name])); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func importCitationBytes(t *testing.T, ext string, body []byte) (string, library.ImportResult) {
	t.Helper()
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "book"+ext)
	if err := os.WriteFile(src, body, 0o600); err != nil {
		t.Fatal(err)
	}
	svc := Service{Scanner: citationNoScan{t}}
	imported, err := svc.Import(ctx, library.ImportRequest{Library: root, Source: src, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	return root, imported
}

func TestWave36DefaultCitationUnchangedFromJournalOnly(t *testing.T) {
	opf := `<package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf"><dc:title>Pride and Prejudice</dc:title><dc:language>en</dc:language><dc:creator opf:role="aut">Jane Austen</dc:creator><dc:date opf:event="publication">1813</dc:date><dc:publisher>T. Egerton</dc:publisher></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="u"/></spine></package>`
	root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
	svc := Service{Scanner: citationNoScan{t}}
	ctx := context.Background()

	defRes, err := svc.Citation(ctx, root, imported.AssetID)
	if err != nil {
		t.Fatal(err)
	}
	noPkgRes, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: false})
	if err != nil {
		t.Fatal(err)
	}
	defJSON, err := json.Marshal(defRes)
	if err != nil {
		t.Fatal(err)
	}
	noPkgJSON, err := json.Marshal(noPkgRes)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(defJSON, noPkgJSON) {
		t.Fatalf("default Citation and IncludePackage=false differ:\ndef=%s\nnoPkg=%s", defJSON, noPkgJSON)
	}
	if defRes.PackageVerified || defRes.PackageStatus != "" || defRes.Metadata == nil || defRes.Metadata.ByteStatus != "not_revalidated" {
		t.Fatalf("unexpected default package fields: %+v", defRes)
	}
	item := defRes.CSLJSON[0]
	if len(item.Author) != 0 || item.Issued != nil || item.Publisher != "" {
		t.Fatalf("journal-only citation leaked package fields: %+v", item)
	}
}

func TestWave36PackageCitationEPUB2AndEPUB3AndRoleless(t *testing.T) {
	ctx := context.Background()
	svc := Service{Scanner: citationNoScan{t}}

	t.Run("epub2_explicit_roles_and_publication_event", func(t *testing.T) {
		opf := `<package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf"><dc:title>Collected Essays</dc:title><dc:language>en</dc:language><dc:creator opf:role="aut">Ada Lovelace</dc:creator><dc:creator opf:role="edt">Charles Babbage</dc:creator><dc:creator opf:role="trl">Augustus De Morgan</dc:creator><dc:creator>Ignored Without Aut Priority</dc:creator><dc:date opf:event="modification">2026-01-01</dc:date><dc:date opf:event="publication">1843-08-17</dc:date><dc:publisher>Taylor and Francis</dc:publisher></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="u"/></spine></package>`
		root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
		defRes, err := svc.Citation(ctx, root, imported.AssetID)
		if err != nil {
			t.Fatal(err)
		}
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		if !got.PackageVerified || got.PackageStatus != "verified_epub_package" || got.Metadata == nil || got.Metadata.ByteStatus != "not_revalidated" {
			t.Fatalf("unexpected package status or byte status: %+v", got)
		}
		if got.MetadataSHA256 != defRes.MetadataSHA256 {
			t.Fatalf("metadata_sha256 changed under --package: %s vs %s", got.MetadataSHA256, defRes.MetadataSHA256)
		}
		item := got.CSLJSON[0]
		if len(item.Author) != 1 || item.Author[0].Literal != "Ada Lovelace" {
			t.Fatalf("author = %+v", item.Author)
		}
		if len(item.Editor) != 1 || item.Editor[0].Literal != "Charles Babbage" {
			t.Fatalf("editor = %+v", item.Editor)
		}
		if len(item.Translator) != 1 || item.Translator[0].Literal != "Augustus De Morgan" {
			t.Fatalf("translator = %+v", item.Translator)
		}
		if item.Issued == nil || len(item.Issued.DateParts) != 1 || !slices.Equal(item.Issued.DateParts[0], []int{1843, 8, 17}) {
			t.Fatalf("issued = %+v", item.Issued)
		}
		if item.Publisher != "Taylor and Francis" {
			t.Fatalf("publisher = %q", item.Publisher)
		}
		for _, cleared := range []string{"author", "issued", "publisher"} {
			if slices.Contains(got.UnknownFields, cleared) {
				t.Fatalf("projected field %q remained in unknown_fields: %v", cleared, got.UnknownFields)
			}
		}
		for _, f := range got.Fields {
			if f.Field == "author" || f.Field == "editor" || f.Field == "translator" || f.Field == "issued" || f.Field == "publisher" {
				if !f.BytesVerified {
					t.Fatalf("projected field %+v missing bytes_verified=true", f)
				}
			}
		}
	})

	t.Run("epub3_refines_roles", func(t *testing.T) {
		opf := `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>EPUB 3 Title</dc:title><dc:language>en</dc:language><dc:creator id="c1">Mary Shelley</dc:creator><meta refines="#c1" property="role" scheme="marc:relators">aut</meta><dc:creator id="c2">Percy Shelley</dc:creator><meta refines="#c2" property="role" scheme="marc:relators">edt</meta><dc:date>1818-01</dc:date><dc:publisher>Lackington</dc:publisher></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="u"/></spine></package>`
		root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		item := got.CSLJSON[0]
		if len(item.Author) != 1 || item.Author[0].Literal != "Mary Shelley" || len(item.Editor) != 1 || item.Editor[0].Literal != "Percy Shelley" {
			t.Fatalf("EPUB 3 refines projection failed: %+v", item)
		}
		if item.Issued == nil || len(item.Issued.DateParts) != 1 || !slices.Equal(item.Issued.DateParts[0], []int{1818, 1}) {
			t.Fatalf("issued = %+v", item.Issued)
		}
	})

	t.Run("gutenberg_1342_roleless_creator_and_missing_publisher", func(t *testing.T) {
		opf := `<package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Pride and Prejudice</dc:title><dc:language>en</dc:language><dc:creator>Jane Austen</dc:creator><dc:date>1998-06-01</dc:date></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="u"/></spine></package>`
		root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		item := got.CSLJSON[0]
		if len(item.Author) != 1 || item.Author[0].Literal != "Jane Austen" {
			t.Fatalf("roleless author = %+v", item.Author)
		}
		if item.Publisher != "" || !slices.Contains(got.UnknownFields, "publisher") {
			t.Fatalf("missing publisher unexpected: %+v %v", item, got.UnknownFields)
		}
		foundRoleless := false
		for _, f := range got.Fields {
			if f.Field == "author" && f.Origin == "package_declaration_roleless" && f.BytesVerified {
				foundRoleless = true
			}
		}
		if !foundRoleless {
			t.Fatalf("expected package_declaration_roleless origin in fields: %+v", got.Fields)
		}
	})
}

func TestWave36PackageCitationAmbiguousMalformedAndNonAuthorRoles(t *testing.T) {
	ctx := context.Background()
	svc := Service{Scanner: citationNoScan{t}}

	t.Run("non_author_roles_and_conflicting_refines", func(t *testing.T) {
		opf := `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf"><dc:title>Illustrated Edition</dc:title><dc:language>en</dc:language><dc:creator opf:role="ill">John Tenniel</dc:creator><dc:creator id="c1" opf:role="aut">Conflict Name</dc:creator><meta refines="#c1" property="role" scheme="marc:relators">edt</meta></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="u"/></spine></package>`
		root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		item := got.CSLJSON[0]
		if len(item.Author) != 0 || len(item.Editor) != 0 || !slices.Contains(got.UnknownFields, "author") {
			t.Fatalf("unexpected non-author or conflicting projection: %+v", got)
		}
		foundUnprojected := false
		for _, f := range got.Fields {
			if f.Field == "author" && f.Status == "unprojected_role" && len(f.Candidates) == 2 {
				foundUnprojected = true
			}
		}
		if !foundUnprojected {
			t.Fatalf("expected unprojected_role with candidates: %+v", got.Fields)
		}
	})

	t.Run("ambiguous_dates_and_publishers", func(t *testing.T) {
		opf := `<package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf"><dc:title>Ambiguous</dc:title><dc:language>en</dc:language><dc:date opf:event="publication">2001</dc:date><dc:date opf:event="publication">2002</dc:date><dc:publisher>Alpha</dc:publisher><dc:publisher>Beta</dc:publisher></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="u"/></spine></package>`
		root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		item := got.CSLJSON[0]
		if item.Issued != nil || item.Publisher != "" {
			t.Fatalf("ambiguous date/publisher projected: %+v", item)
		}
		seen := map[string]string{}
		for _, f := range got.Fields {
			if f.Field == "issued" || f.Field == "publisher" {
				seen[f.Field] = f.Status
			}
		}
		if seen["issued"] != "ambiguous" || seen["publisher"] != "ambiguous" {
			t.Fatalf("expected ambiguous field statuses, got %+v", seen)
		}
	})

	t.Run("malformed_calendar_dates_unusable", func(t *testing.T) {
		opf := `<package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Bad Dates</dc:title><dc:language>en</dc:language><dc:date>2026-02-30</dc:date><dc:date>circa 1900</dc:date><dc:date>2020-01-01Tgarbage</dc:date></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="u"/></spine></package>`
		root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		if got.CSLJSON[0].Issued != nil {
			t.Fatalf("malformed date projected: %+v", got.CSLJSON[0].Issued)
		}
		foundUnusable := false
		for _, f := range got.Fields {
			if f.Field == "issued" && f.Status == "unusable" && len(f.Candidates) == 3 {
				foundUnusable = true
			}
		}
		if !foundUnusable {
			t.Fatalf("expected issued status=unusable: %+v", got.Fields)
		}
	})

	t.Run("w3cdtf_timestamp_with_tz_accepted", func(t *testing.T) {
		opf := `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Valid Timestamp</dc:title><dc:language>en</dc:language><dc:date>2020-01-01T12:30:00Z</dc:date></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="u"/></spine></package>`
		root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		if got.CSLJSON[0].Issued == nil || len(got.CSLJSON[0].Issued.DateParts) != 1 || !slices.Equal(got.CSLJSON[0].Issued.DateParts[0], []int{2020, 1, 1}) {
			t.Fatalf("expected W3C-DTF timestamp projection, got %+v", got.CSLJSON[0].Issued)
		}
	})

	t.Run("modification_only_date_ignored", func(t *testing.T) {
		opf := `<package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:opf="http://www.idpf.org/2007/opf"><dc:title>Mod Only</dc:title><dc:language>en</dc:language><dc:date opf:event="modification">2026-05-01</dc:date></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="u"/></spine></package>`
		root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		if got.CSLJSON[0].Issued != nil || !slices.Contains(got.UnknownFields, "issued") {
			t.Fatalf("modification date leaked to issued: %+v", got)
		}
	})
}

func TestWave36PackageCitationTamperedEPUBAndMP3NonProjection(t *testing.T) {
	ctx := context.Background()
	svc := Service{Scanner: citationNoScan{t}}

	t.Run("tampered_epub_refused", func(t *testing.T) {
		opf := `<package xmlns="http://www.idpf.org/2007/opf" version="2.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Integrity</dc:title><dc:language>en</dc:language><dc:creator>Author</dc:creator></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="u"/></spine></package>`
		root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
		stored := filepath.Join(root, filepath.FromSlash(imported.Path))
		data, err := os.ReadFile(stored)
		if err != nil {
			t.Fatal(err)
		}
		data[len(data)-1] ^= 0xff
		if err := os.WriteFile(stored, data, 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err == nil || !strings.Contains(err.Error(), "changed") {
			t.Fatalf("expected byte mismatch error, got err=%v result=%+v", err, got)
		}
		if got.Status != "unavailable" || got.PackageVerified || len(got.CSLJSON) != 0 {
			t.Fatalf("tampered citation leaked data: %+v", got)
		}
	})

	t.Run("mp3_reports_unsupported_format", func(t *testing.T) {
		root, imported := importCitationBytes(t, ".mp3", bytes.Repeat(tinyMP3(), 4))
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		if got.PackageVerified || got.PackageStatus != "unsupported_format" || got.Status != "declared_metadata" {
			t.Fatalf("unexpected MP3 package citation result: %+v", got)
		}
		if len(got.CSLJSON) != 1 || len(got.CSLJSON[0].Author) != 0 || got.CSLJSON[0].Issued != nil || got.CSLJSON[0].Publisher != "" {
			t.Fatalf("MP3 holding projected bibliographic fields: %+v", got.CSLJSON)
		}
	})
}
