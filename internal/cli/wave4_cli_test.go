package cli

import (
	"archive/zip"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestBookmarkSaveAcceptsCursorOnly(t *testing.T) {
	ctx := context.Background()
	lib := t.TempDir()
	if _, err := library.Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}
	if _, err := library.EnableBookmarks(ctx, lib); err != nil {
		t.Fatal(err)
	}
	epub := writeEPUBWithChapters(t, t.TempDir(), "book.epub", []string{"Alpha paragraph for bookmarking.\nBeta paragraph follows here."})
	imp, err := library.Import(ctx, library.ImportRequest{Library: lib, Source: epub, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	code, out, errOut := execute(t, []string{"content", "read", lib, "--root", lib, "--asset", imp.AssetID, "--unit", "0", "--max-bytes", "16", "--json"}, nil)
	if code != 0 {
		t.Fatalf("read failed: %d %s", code, errOut)
	}
	var readEnv struct {
		Data content.Result `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &readEnv); err != nil {
		t.Fatal(err)
	}
	cursor := readEnv.Data.Continuation
	if cursor == "" {
		t.Fatal("expected continuation cursor")
	}

	// Save with --cursor alone (plus --asset).
	code, out, errOut = execute(t, []string{"bookmark", "save", lib, "--asset", imp.AssetID, "--cursor", cursor, "--json"}, nil)
	if code != 0 {
		t.Fatalf("cursor-only bookmark save failed: code=%d stderr=%s stdout=%s", code, errOut, out)
	}
	var cursorEnv struct {
		Data library.Bookmark `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &cursorEnv); err != nil {
		t.Fatal(err)
	}
	bm := cursorEnv.Data
	if bm.AssetID != imp.AssetID || bm.Representation != "epub-text/2" || bm.RepresentationID != readEnv.Data.RepresentationID || bm.Unit != 0 || bm.Offset != 16 {
		t.Fatalf("unexpected bookmark from cursor: %+v", bm)
	}

	// Compare with explicit 4-field form in a second library: journal event fields match.
	lib2 := t.TempDir()
	if _, err := library.Initialize(ctx, lib2); err != nil {
		t.Fatal(err)
	}
	if _, err := library.EnableBookmarks(ctx, lib2); err != nil {
		t.Fatal(err)
	}
	if _, err := library.Import(ctx, library.ImportRequest{Library: lib2, Source: epub, Apply: true}); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = execute(t, []string{"bookmark", "save", lib2, "--asset", imp.AssetID, "--representation", "epub-text/2", "--representation-id", readEnv.Data.RepresentationID, "--unit", "0", "--text-offset", "16", "--cursor", cursor, "--json"}, nil)
	if code != 0 {
		t.Fatalf("4-field bookmark save failed: code=%d stderr=%s", code, errOut)
	}
	var explicitEnv struct {
		Data library.Bookmark `json:"data"`
	}
	if err := json.Unmarshal([]byte(out), &explicitEnv); err != nil {
		t.Fatal(err)
	}
	bm2 := explicitEnv.Data
	if bm.AssetID != bm2.AssetID || bm.Representation != bm2.Representation || bm.RepresentationID != bm2.RepresentationID || bm.Unit != bm2.Unit || bm.Offset != bm2.Offset || bm.Cursor != bm2.Cursor {
		t.Fatalf("cursor-only bookmark %+v != explicit bookmark %+v", bm, bm2)
	}
}

func TestCheckAndImportPreviewFlagUnreadableEPUB(t *testing.T) {
	ctx := context.Background()
	chapters := make([]string, assessment.MaxContentEPUBUnits+1)
	for i := range chapters {
		chapters[i] = "text"
	}
	over := writeEPUBWithChapters(t, t.TempDir(), "large.epub", chapters)

	code, out, errOut := execute(t, []string{"check", over}, nil)
	if code != 0 {
		t.Fatalf("check failed: code=%d stderr=%s", code, errOut)
	}
	if !strings.Contains(out, "Readable through content: no (") {
		t.Fatalf("expected content readability warning in check output:\n%s", out)
	}

	lib := t.TempDir()
	if _, err := library.Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = execute(t, []string{"library", "import", lib, over}, nil)
	if code != 0 {
		t.Fatalf("import preview failed: code=%d stderr=%s", code, errOut)
	}
	if !strings.Contains(out, "Readable through content: no (") {
		t.Fatalf("expected content readability warning in import preview:\n%s", out)
	}
}

func writeEPUBWithChapters(t *testing.T, dir, filename string, chapters []string) string {
	t.Helper()
	path := filepath.Join(dir, filename)
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	zw := zip.NewWriter(f)
	add := func(name string, body []byte, store bool) {
		var w interface{ Write([]byte) (int, error) }
		var err error
		if store {
			w, err = zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		} else {
			w, err = zw.Create(name)
		}
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	add("mimetype", []byte("application/epub+zip"), true)
	add("META-INF/container.xml", []byte(`<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`), false)
	var manifest, spine strings.Builder
	for i, ch := range chapters {
		id := "u" + strconv.Itoa(i)
		name := id + ".xhtml"
		manifest.WriteString(`<item id="` + id + `" href="` + name + `" media-type="application/xhtml+xml"/>`)
		spine.WriteString(`<itemref idref="` + id + `"/>`)
		add(name, []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><p>`+ch+`</p></body></html>`), false)
	}
	add("book.opf", []byte(`<?xml version="1.0"?><package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Book</dc:title><dc:language>en</dc:language></metadata><manifest>`+manifest.String()+`</manifest><spine>`+spine.String()+`</spine></package>`), false)
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	if err := f.Close(); err != nil {
		t.Fatal(err)
	}
	return path
}
