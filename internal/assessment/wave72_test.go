package assessment

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
	"github.com/blisspixel/nemalo/internal/scanner"
)

func patchZIPMember(t *testing.T, src []byte, memberName string, setEncrypted, zeroCRC bool) []byte {
	t.Helper()
	out := append([]byte(nil), src...)
	pos := 0
	found := false
	for {
		rel := bytes.Index(out[pos:], []byte("PK\x01\x02"))
		if rel < 0 {
			break
		}
		at := pos + rel
		if at+46 > len(out) {
			break
		}
		nameLen := int(binary.LittleEndian.Uint16(out[at+28 : at+30]))
		if at+46+nameLen <= len(out) && string(out[at+46:at+46+nameLen]) == memberName {
			local := int(binary.LittleEndian.Uint32(out[at+42 : at+46]))
			if local+30 > len(out) || !bytes.Equal(out[local:local+4], []byte("PK\x03\x04")) {
				t.Fatalf("invalid local header offset for %q", memberName)
			}
			if setEncrypted {
				binary.LittleEndian.PutUint16(out[at+8:at+10], binary.LittleEndian.Uint16(out[at+8:at+10])|0x1)
				binary.LittleEndian.PutUint16(out[local+6:local+8], binary.LittleEndian.Uint16(out[local+6:local+8])|0x1)
			}
			if zeroCRC {
				binary.LittleEndian.PutUint32(out[at+16:at+20], 0)
				binary.LittleEndian.PutUint32(out[local+14:local+18], 0)
			}
			found = true
			break
		}
		pos = at + 46
	}
	if !found {
		t.Fatalf("ZIP member %q not found", memberName)
	}
	return out
}

func TestWave72EPUBZipCRCZeroAndEncryptedFlags(t *testing.T) {
	ctx := context.Background()
	opf := `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="uid">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:title>Archive Check</dc:title>
    <dc:language>en</dc:language>
    <dc:identifier id="uid">urn:uuid:wave72</dc:identifier>
  </metadata>
  <manifest>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="c1" href="ch1.xhtml" media-type="application/xhtml+xml"/>
  </manifest>
  <spine><itemref idref="c1"/></spine>
</package>`
	epub := buildWave68EPUB(t, opf, map[string][]byte{
		"OEBPS/nav.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><nav epub:type="toc"><ol><li><a href="ch1.xhtml">One</a></li></ol></nav></body></html>`),
		"OEBPS/ch1.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Hello</p></body></html>`),
	})

	zeroContentCRC := patchZIPMember(t, epub, "OEBPS/ch1.xhtml", false, true)
	if _, err := InspectContext(ctx, bytes.NewReader(zeroContentCRC), int64(len(zeroContentCRC)), "epub"); err == nil || !strings.Contains(err.Error(), "CRC") {
		t.Fatalf("expected CRC error on zero-CRC EPUB member, got %v", err)
	}

	zeroOPFCRC := patchZIPMember(t, epub, "OEBPS/book.opf", false, true)
	if _, err := InspectEPUBMetadata(ctx, bytes.NewReader(zeroOPFCRC), int64(len(zeroOPFCRC))); err == nil || (!errors.Is(err, zip.ErrChecksum) && !strings.Contains(err.Error(), "CRC")) {
		t.Fatalf("expected CRC error on zero-CRC OPF metadata member, got %v", err)
	}

	encMember := patchZIPMember(t, epub, "OEBPS/ch1.xhtml", true, false)
	if _, err := InspectContext(ctx, bytes.NewReader(encMember), int64(len(encMember)), "epub"); err == nil || !strings.Contains(err.Error(), "encrypted") {
		t.Fatalf("expected encrypted ZIP flag error in InspectContext, got %v", err)
	}
	if _, err := InspectEPUBMetadata(ctx, bytes.NewReader(encMember), int64(len(encMember))); err == nil || !strings.Contains(err.Error(), "encrypted") {
		t.Fatalf("expected encrypted ZIP flag error in InspectEPUBMetadata, got %v", err)
	}
}

func TestWave72EPUBMediaTypeSVGUppercaseAndDataImageURLs(t *testing.T) {
	ctx := context.Background()
	for _, sample := range []string{
		`<html xmlns="http://www.w3.org/1999/xhtml"><body><a HREF="javascript:alert(1)">x</a></body></html>`,
		`<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink"><a xlink:HREF="data:text/html,x">x</a></svg>`,
	} {
		active, _, err := xhtmlPolicyIndicators(ctx, []byte(sample))
		if err != nil || !active {
			t.Fatalf("expected active URL in %s, active=%t err=%v", sample, active, err)
		}
	}

	if !htmlActiveURL("image", "href", "data:image/svg+xml,<svg/>") {
		t.Fatal("expected SVG data URI on <image> to be treated as active")
	}
	if !htmlActiveURL("feImage", "href", "data:text/html,<script/>") {
		t.Fatal("expected HTML data URI on <feImage> to be treated as active")
	}
	if !htmlActiveURL("image", "href", "data:image/png") {
		t.Fatal("expected malformed data URI without comma on <image> to be treated as active")
	}
	if htmlActiveURL("image", "href", "data:image/png;base64,AAAA") {
		t.Fatal("expected PNG data URI on <image> to be allowed")
	}

	opf := `<?xml version="1.0"?>
<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="uid">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:title>SVG and Mixed Media</dc:title>
    <dc:language>en</dc:language>
    <dc:identifier id="uid">urn:uuid:wave72-svg</dc:identifier>
  </metadata>
  <manifest>
    <item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>
    <item id="c1" href="ch1.xhtml" media-type="Application/XHTML+XML; charset=utf-8"/>
    <item id="svg1" href="pic.svg" media-type="image/svg+xml"/>
  </manifest>
  <spine><itemref idref="c1"/></spine>
</package>`
	epub := buildWave68EPUB(t, opf, map[string][]byte{
		"OEBPS/nav.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><nav epub:type="toc"><ol><li><a href="ch1.xhtml">One</a></li></ol></nav></body></html>`),
		"OEBPS/ch1.xhtml": []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><script>x()</script><p>Text</p></body></html>`),
		"OEBPS/pic.svg":   []byte(`<svg xmlns="http://www.w3.org/2000/svg"><script>alert(1)</script></svg>`),
	})
	c, err := InspectContext(ctx, bytes.NewReader(epub), int64(len(epub)), "epub")
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, r := range c.AccessRestrictions {
		if r == "active_content" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("expected deduplicated single active_content restriction, got %v", c.AccessRestrictions)
	}
	if !slices.Contains(c.Warnings, "active or externally referenced content in OEBPS/pic.svg") {
		t.Fatalf("expected SVG active-content warning, got %v", c.Warnings)
	}
}

func buildEncryptedPDF(t *testing.T) []byte {
	t.Helper()
	zeros := strings.Repeat("00", 32)
	objects := []string{
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R >>",
		fmt.Sprintf("<< /Filter /Standard /V 1 /R 2 /O <%s> /U <%s> /P -4 >>", zeros, zeros),
	}
	var b bytes.Buffer
	b.WriteString("%PDF-1.7\n%\xe2\xe3\xcf\xd3\n")
	offsets := make([]int, len(objects))
	for i, body := range objects {
		offsets[i] = b.Len()
		fmt.Fprintf(&b, "%d 0 obj\n%s\nendobj\n", i+1, body)
	}
	xref := b.Len()
	fmt.Fprintf(&b, "xref\n0 %d\n0000000000 65535 f \n", len(objects)+1)
	for _, o := range offsets {
		fmt.Fprintf(&b, "%010d 00000 n \n", o)
	}
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R /Encrypt 4 0 R /ID [<00112233445566778899aabbccddeeff> <00112233445566778899aabbccddeeff>] >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, xref)
	return b.Bytes()
}

func TestWave72PDFAccessRestrictions(t *testing.T) {
	ctx := context.Background()
	encPDF := buildEncryptedPDF(t)
	ec, err := InspectContext(ctx, bytes.NewReader(encPDF), int64(len(encPDF)), "pdf")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(ec.AccessRestrictions, "pdf_encrypted") {
		t.Fatalf("expected pdf_encrypted restriction, got %v", ec.AccessRestrictions)
	}
	if !slices.Contains(ec.Warnings, "pdf_encrypted_page_tree_not_read") {
		t.Fatalf("expected pdf_encrypted_page_tree_not_read warning, got %v", ec.Warnings)
	}

	activePDF := pdftest.Build(
		`<< /Type /Catalog /Pages 2 0 R /OpenAction << /S /JavaScript /JS (app.alert(1)) >> >>`,
		`<< /Type /Pages /Kids [3 0 R] /Count 1 >>`,
		`<< /Type /Page /Parent 2 0 R >>`,
	)
	ac, err := InspectContext(ctx, bytes.NewReader(activePDF), int64(len(activePDF)), "pdf")
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(ac.AccessRestrictions, "active_content") {
		t.Fatalf("expected active_content restriction on active PDF, got %v", ac.AccessRestrictions)
	}
}

func TestWave72CheckManyInRootBatchesStopCallbackOnce(t *testing.T) {
	root, _, names, _ := batchRoot(t, 3)
	var scanCalls [][]string
	av := batchScanner{&scanCalls, func(files []string) []scanner.Result {
		t.Fatal("flush should not run when callback stops before batch flushes")
		return nil
	}}
	opts := []Options{{Scan: true}, {Scan: true}, {Scan: false}}
	errStop := errors.New("stop batch")
	callbacks := 0
	err := CheckManyInRootBatches(context.Background(), root, names, opts, av, func(_ int, _ Report, _ error) error {
		callbacks++
		return errStop
	})
	if !errors.Is(err, errStop) {
		t.Fatalf("expected errStop, got %v", err)
	}
	if callbacks != 1 {
		t.Fatalf("expected onResult called once on early stop, got %d", callbacks)
	}
	if len(scanCalls) != 0 {
		t.Fatalf("expected zero scanner calls before stop, got %d", len(scanCalls))
	}
}
