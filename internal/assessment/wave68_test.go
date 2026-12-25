package assessment

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func buildWave68EPUB(t *testing.T, opf string, extra map[string][]byte) []byte {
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
	entries := []struct {
		name string
		data []byte
	}{
		{"META-INF/container.xml", []byte(`<?xml version="1.0"?><container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="OEBPS/book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)},
		{"OEBPS/book.opf", []byte(opf)},
	}
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(e.data); err != nil {
			t.Fatal(err)
		}
	}
	for name, body := range extra {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(body); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestWave68TolerantSpineSkipsMissingManifestButPreservesStrictInspect(t *testing.T) {
	ctx := context.Background()
	opf := `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="uid">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:title>Archive Scan</dc:title>
    <dc:language>en</dc:language>
    <dc:identifier id="uid">urn:uuid:1234</dc:identifier>
  </metadata>
  <manifest>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="cov" href="cover.png" media-type="image/png" properties="cover-image"/>
    <item id="c1" href="ch1.xhtml" media-type="application/xhtml+xml"/>
    <item id="c2" href="ch2.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine>
    <itemref idref="dangling_front"/>
    <itemref idref="c1"/>
    <itemref idref="dangling_mid"/>
    <itemref idref="c2"/>
  </spine>
</package>`
	data := buildWave68EPUB(t, opf, map[string][]byte{
		"OEBPS/nav.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><nav epub:type="toc"><ol><li><a href="ch1.xhtml">One</a></li></ol></nav></body></html>`),
		"OEBPS/cover.png": []byte("\x89PNG\r\n\x1a\ncov"),
		"OEBPS/ch1.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Chapter one text.</p></body></html>`),
		"OEBPS/ch2.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Chapter two text.</p></body></html>`),
	})
	r := bytes.NewReader(data)
	size := int64(len(data))

	// Strict inspection and strict content visitors still reject missing manifest items.
	if _, err := InspectContext(ctx, r, size, "epub"); err == nil || !strings.Contains(err.Error(), "missing manifest item") {
		t.Fatalf("expected strict InspectContext error on missing manifest item, got %v", err)
	}
	if _, err := VisitEPUB(ctx, r, size, func(EPUBDocument) error { return nil }); err == nil {
		t.Fatal("expected strict VisitEPUB error")
	}
	if _, _, err := VisitEPUBResource(ctx, r, size, nil, "OEBPS/cover.png", 1<<20); err == nil {
		t.Fatal("expected strict VisitEPUBResource error")
	}
	if _, _, err := ReadEPUBNavigation(ctx, r, size); err == nil {
		t.Fatal("expected strict ReadEPUBNavigation error")
	}
	if _, _, err := ReadEPUBCover(ctx, r, size, 1<<20); err == nil {
		t.Fatal("expected strict ReadEPUBCover error")
	}

	// Tolerant visitors skip dangling itemrefs and index readable docs sequentially (0, 1).
	var got []EPUBDocument
	checks, skipped, err := VisitEPUBTolerant(ctx, r, size, func(d EPUBDocument) error {
		got = append(got, d)
		return nil
	})
	if err != nil || skipped != 2 || checks.EPUB == nil || checks.EPUB.ReadingOrderDocuments != 2 {
		t.Fatalf("VisitEPUBTolerant failed: skipped=%d checks=%+v err=%v", skipped, checks, err)
	}
	if len(got) != 2 || got[0].Path != "OEBPS/ch1.xhtml" || got[0].Index != 0 || got[1].Path != "OEBPS/ch2.xhtml" || got[1].Index != 1 {
		t.Fatalf("unexpected visited sequence: %+v", got)
	}

	if _, res, resSkipped, err := VisitEPUBResourceTolerant(ctx, r, size, nil, "OEBPS/cover.png", 1<<20); err != nil || resSkipped != 2 || !bytes.Equal(res, []byte("\x89PNG\r\n\x1a\ncov")) {
		t.Fatalf("VisitEPUBResourceTolerant failed: skipped=%d len=%d err=%v", resSkipped, len(res), err)
	}
	if nav, _, navSkipped, err := ReadEPUBNavigationTolerant(ctx, r, size); err != nil || navSkipped != 2 || len(nav.Sources) != 1 {
		t.Fatalf("ReadEPUBNavigationTolerant failed: skipped=%d sources=%d err=%v", navSkipped, len(nav.Sources), err)
	}
	if _, cov, covSkipped, err := ReadEPUBCoverTolerant(ctx, r, size, 1<<20); err != nil || covSkipped != 2 || cov.Declaration != "cover-image" {
		t.Fatalf("ReadEPUBCoverTolerant failed: skipped=%d cov=%+v err=%v", covSkipped, cov, err)
	}

	// Security boundaries remain strict in tolerant mode: active content & repeated spine fail closed.
	activeOPF := strings.ReplaceAll(opf, `<item id="c2" href="ch2.xhtml" media-type="application/xhtml+xml"/>`, `<item id="c2" href="ch2.xhtml" media-type="application/xhtml+xml"/>`)
	activeData := buildWave68EPUB(t, activeOPF, map[string][]byte{
		"OEBPS/nav.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body></body></html>`),
		"OEBPS/cover.png": []byte("\x89PNG\r\n\x1a\ncov"),
		"OEBPS/ch1.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><script>evil()</script><p>Hi</p></body></html>`),
		"OEBPS/ch2.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Two</p></body></html>`),
	})
	activeChecks, _, err := VisitEPUBTolerant(ctx, bytes.NewReader(activeData), int64(len(activeData)), func(EPUBDocument) error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if len(activeChecks.AccessRestrictions) == 0 {
		t.Fatal("expected active_content access restriction to remain reported in tolerant mode")
	}

	// Repeated reading order and missing ZIP member on manifest still trigger restrictions/errors.
	dupOPF := strings.ReplaceAll(opf, `<itemref idref="c2"/>`, `<itemref idref="c1"/>`)
	dupData := buildWave68EPUB(t, dupOPF, map[string][]byte{
		"OEBPS/nav.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body></body></html>`),
		"OEBPS/cover.png": []byte("\x89PNG\r\n\x1a\ncov"),
		"OEBPS/ch1.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Hi</p></body></html>`),
		"OEBPS/ch2.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Two</p></body></html>`),
	})
	dupChecks, _, err := VisitEPUBTolerant(ctx, bytes.NewReader(dupData), int64(len(dupData)), func(EPUBDocument) error { return nil })
	if err != nil || len(dupChecks.AccessRestrictions) == 0 {
		t.Fatalf("expected repeated_reading_order restriction in tolerant mode, got checks=%+v err=%v", dupChecks, err)
	}

	// Missing file referenced by manifest item still errors.
	missFileData := buildWave68EPUB(t, opf, map[string][]byte{
		"OEBPS/nav.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body></body></html>`),
		"OEBPS/cover.png": []byte("\x89PNG\r\n\x1a\ncov"),
		"OEBPS/ch1.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Hi</p></body></html>`),
	})
	if _, _, err := VisitEPUBTolerant(ctx, bytes.NewReader(missFileData), int64(len(missFileData)), nil); err == nil || errors.Is(err, context.Canceled) {
		t.Fatalf("expected missing manifest member file error, got %v", err)
	}
}
