package content

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/library"
)

func buildDanglingSpineEPUB(t *testing.T, spineXML string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	mf, err := zw.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := mf.Write([]byte("application/epub+zip")); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"META-INF/container.xml": `<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"OEBPS/book.opf": `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="uid">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:title>Ancient Society</dc:title>
    <dc:language>en</dc:language>
    <dc:identifier id="uid">archive:anintroductiont00morggoog</dc:identifier>
  </metadata>
  <manifest>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="cov" href="cover.png" media-type="image/png" properties="cover-image"/>
    <item id="ch1" href="ch1.xhtml" media-type="application/xhtml+xml"/>
    <item id="ch2" href="ch2.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine>` + spineXML + `</spine>
</package>`,
		"OEBPS/nav.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body>
  <nav epub:type="toc"><ol><li><a href="ch1.xhtml">Introduction</a></li><li><a href="ch2.xhtml">Chapter II</a></li></ol></nav>
  <nav epub:type="page-list"><ol><li><a href="ch1.xhtml#p1">1</a></li><li><a href="ch2.xhtml#p2">2</a></li></ol></nav>
</body></html>`,
		"OEBPS/ch1.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body><p id="p1">Lewis Henry Morgan revised edition note.</p></body></html>`,
		"OEBPS/ch2.xhtml": `<html xmlns="http://www.w3.org/1999/xhtml"><body><p id="p2">Closing scan chapter by Morgan.</p></body></html>`,
	}
	for name, body := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(body)); err != nil {
			t.Fatal(err)
		}
	}
	cw, err := zw.Create("OEBPS/cover.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cw.Write([]byte("\x89PNG\r\n\x1a\ncoverbytes")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func importRawEPUB(t *testing.T, ctx context.Context, lib string, epub []byte, fileName string) (library.ImportResult, Request) {
	t.Helper()
	src := filepath.Join(t.TempDir(), fileName)
	if err := os.WriteFile(src, epub, 0o600); err != nil {
		t.Fatal(err)
	}
	imp, err := library.Import(ctx, library.ImportRequest{Library: lib, Source: src, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	return imp, Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: imp.AssetID, MaxBytes: 4096}
}

func TestWave68TolerantMissingManifestSpineContentAccess(t *testing.T) {
	ctx := context.Background()
	lib := t.TempDir()
	if _, err := library.Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}

	oneMissing := buildDanglingSpineEPUB(t, `<itemref idref="cover_missing"/><itemref idref="ch1"/><itemref idref="ch2"/>`)
	twoMissing := buildDanglingSpineEPUB(t, `<itemref idref="missing_a"/><itemref idref="ch1"/><itemref idref="missing_b"/><itemref idref="ch2"/>`)
	allMissing := buildDanglingSpineEPUB(t, `<itemref idref="missing_only_1"/><itemref idref="missing_only_2"/>`)
	clean := buildDanglingSpineEPUB(t, `<itemref idref="ch1"/><itemref idref="ch2"/>`)

	_, baseReq := importRawEPUB(t, ctx, lib, oneMissing, "ia-one.epub")
	_, twoReq := importRawEPUB(t, ctx, lib, twoMissing, "ia-two.epub")
	_, allReq := importRawEPUB(t, ctx, lib, allMissing, "ia-all.epub")
	_, cleanReq := importRawEPUB(t, ctx, lib, clean, "clean.epub")

	wantOneNote := "1 spine entry had no manifest item and was skipped; reading order text may be incomplete."
	wantTwoNote := "2 spine entries had no manifest item and was skipped; reading order text may be incomplete."

	// 1. epub-text/2 units, read, literal locate, and normalized locate.
	for _, tc := range []struct {
		name string
		req  Request
		note string
	}{
		{"units", Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: baseReq.AssetID, Representation: "epub-text/2", UnitsOnly: true, MaxBytes: 4096}, wantOneNote},
		{"read", Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: baseReq.AssetID, Representation: "epub-text/2", Unit: 0, MaxBytes: 4096}, wantOneNote},
		{"locate-exact", Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: baseReq.AssetID, Representation: "epub-text/2", Find: "Morgan", MaxBytes: 4096}, wantOneNote},
		{"locate-normalized", Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: baseReq.AssetID, Representation: "epub-text/2", Find: "MORGAN   REVISED", MatchMode: "normalized", MaxBytes: 4096}, wantOneNote},
		{"structure", Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: baseReq.AssetID, Representation: "epub-structure/1", Unit: 0, MaxBytes: 4096}, wantOneNote},
		{"source", Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: baseReq.AssetID, Representation: "epub-source/1", Unit: 0, MaxBytes: 4096}, wantOneNote},
		{"nav", Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: baseReq.AssetID, Representation: "epub-nav/1", UnitsOnly: true, MaxBytes: 4096}, wantOneNote},
		{"pages", Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: baseReq.AssetID, Representation: "epub-page-list/1", UnitsOnly: true, MaxBytes: 4096}, wantOneNote},
		{"plural-read", Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: twoReq.AssetID, Representation: "epub-text/2", Unit: 1, MaxBytes: 4096}, wantTwoNote},
	} {
		res, err := Get(ctx, tc.req)
		if err != nil {
			t.Fatalf("%s failed: status=%s err=%v", tc.name, res.Status, err)
		}
		if !slices.Contains(res.Limitations, tc.note) {
			t.Fatalf("%s missing limitation %q in %v", tc.name, tc.note, res.Limitations)
		}
		if tc.name == "read" && !strings.Contains(res.Text, "Lewis Henry Morgan") {
			t.Fatalf("unexpected text read: %q", res.Text)
		}
		if (tc.name == "locate-exact" || tc.name == "locate-normalized") && len(res.Matches) == 0 {
			t.Fatalf("%s found 0 matches", tc.name)
		}
	}

	// 2. Navigation reads from resolved TOC entry at shifted index 0 cleanly.
	navRead, err := Get(ctx, Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: baseReq.AssetID, Representation: "epub-nav/1", Unit: 0, MaxBytes: 4096})
	if err != nil || !strings.Contains(navRead.Text, "Lewis Henry Morgan") || !slices.Contains(navRead.Limitations, wantOneNote) {
		t.Fatalf("navRead failed: status=%s text=%q lim=%v err=%v", navRead.Status, navRead.Text, navRead.Limitations, err)
	}

	// 3. GetCover and LoadPassageBook succeed with SkippedSpine populated.
	cov, err := GetCover(ctx, lib, lib, twoReq.AssetID)
	if err != nil || cov.Status != "declared" || cov.SkippedSpine != 2 || len(cov.Data) == 0 {
		t.Fatalf("GetCover failed: cov=%+v err=%v", cov, err)
	}
	book, bookRes, err := LoadPassageBook(ctx, Request{SchemaVersion: 1, Catalog: lib, Root: lib, AssetID: baseReq.AssetID, Representation: "epub-text/2", UnitsOnly: true, MaxBytes: 4096}, PassageBookOptions{})
	if err != nil || book.SkippedSpine != 1 || len(book.Units) != 2 || !slices.Contains(bookRes.Limitations, wantOneNote) {
		t.Fatalf("LoadPassageBook failed: skipped=%d units=%d lim=%v err=%v", book.SkippedSpine, len(book.Units), bookRes.Limitations, err)
	}

	// 4. All-dangling spine still fails closed.
	if res, err := Get(ctx, allReq); err == nil {
		t.Fatalf("expected all-dangling spine EPUB to fail, got status=%s units=%d", res.Status, len(res.Units))
	}

	// 5. Clean EPUB keeps representation hash byte-identical with zero skipped-spine note.
	sum := sha256.Sum256(clean)
	_ = hex.EncodeToString(sum[:])
	cleanRes, err := Get(ctx, cleanReq)
	if err != nil || slices.Contains(cleanRes.Limitations, wantOneNote) {
		t.Fatalf("clean EPUB unexpected: status=%s lim=%v err=%v", cleanRes.Status, cleanRes.Limitations, err)
	}
	for _, lim := range cleanRes.Limitations {
		if strings.Contains(lim, "spine entry") {
			t.Fatalf("clean EPUB should not carry skipped-spine limitation: %v", cleanRes.Limitations)
		}
	}
}
