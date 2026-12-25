package app

import (
	"archive/zip"
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

func epubWithDanglingSpineAndText(body string) []byte {
	files := map[string]string{
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"book.opf":               `<package xmlns="http://www.idpf.org/2007/opf"><metadata><title>IA Scan</title><language>en</language></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="missing_spine"/><itemref idref="u"/></spine></package>`,
		"unit.xhtml":             `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>` + body + `</p></body></html>`,
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, _ := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	_, _ = f.Write([]byte("application/epub+zip"))
	for _, name := range []string{"META-INF/container.xml", "book.opf", "unit.xhtml"} {
		w, _ := z.Create(name)
		_, _ = w.Write([]byte(files[name]))
	}
	_ = z.Close()
	return buf.Bytes()
}

func TestWave68CheckImportStrictAndPassageSearchWithGapsOnMissingManifestSpine(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	data := epubWithDanglingSpineAndText("Ancient society study by Morgan.")
	src := filepath.Join(t.TempDir(), "ia.epub")
	if err := os.WriteFile(src, data, 0o600); err != nil {
		t.Fatal(err)
	}

	// Assessment and library import remain strictly honest about the broken spine.
	report, err := assessment.Check(ctx, src, assessment.Options{}, nil)
	if err == nil {
		t.Fatal("expected assessment.Check to flag review status on broken spine")
	}
	if report.Status != "invalid_or_unsupported" {
		t.Fatalf("expected strict assessment invalid_or_unsupported, got status=%s findings=%v", report.Status, report.Findings)
	}
	held := holdAppBook(t, ctx, root, "ia.epub", data)
	if held.Status != "review" || held.Reason != "invalid_or_unsupported" {
		t.Fatalf("expected review (invalid_or_unsupported), got status=%s reason=%s", held.Status, held.Reason)
	}

	// Reading and locating succeed with an explicit skipped-spine limitation.
	s := Service{}
	read, err := s.Content(ctx, content.Request{SchemaVersion: 1, Catalog: root, Root: root, AssetID: held.AssetID, Representation: "epub-text/2", MaxBytes: 4096})
	if err != nil || !slices.Contains(read.Limitations, "1 spine entry had no manifest item and was skipped; reading order text may be incomplete.") {
		t.Fatalf("Content read failed: status=%s lim=%v err=%v", read.Status, read.Limitations, err)
	}

	// Passage search finds hits in the surviving chapters and marks searched_with_gaps.
	passages, err := s.SearchPassages(ctx, PassageRequest{Library: root, Query: "Morgan"})
	if err != nil {
		t.Fatalf("SearchPassages error: %v", err)
	}
	if passages.Status != "matches_found" || passages.Complete || len(passages.Hits) != 1 || len(passages.Coverage) != 1 || passages.Coverage[0].Outcome != "searched_with_gaps" {
		t.Fatalf("expected matches_found with searched_with_gaps and Complete=false, got %+v", passages)
	}
}
