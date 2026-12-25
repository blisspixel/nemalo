package assessment

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
)

func TestWave54XHTMLRawTextBypassAndEncryptionNesting(t *testing.T) {
	ctx := context.Background()
	payload := []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Book text</p><textarea/><script>evil()</script><iframe src="https://evil.example/"/><img src="https://evil.example/p.png" onerror="evil()"/></body></html>`)
	_, active, external, err := htmlDocumentPolicyContext(ctx, payload, true)
	if err != nil {
		t.Fatal(err)
	}
	if !active || !external {
		t.Fatalf("expected active=true external=true for XHTML payload after <textarea/>, got active=%t external=%t", active, external)
	}

	// Build a minimal zip map containing a font file.
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fw, err := zw.Create("OEBPS/font.otf")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write([]byte("font"))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]*zip.File{"OEBPS/font.otf": zr.File[0]}

	// Nested EncryptedData must set other=true.
	nested := []byte(`<encryption xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><EncryptedData><EncryptionMethod Algorithm="http://www.w3.org/2001/04/xmlenc#aes128-cbc"/><EncryptedData><EncryptionMethod Algorithm="http://www.idpf.org/2008/embedding"/><CipherData><CipherReference URI="OEBPS/font.otf"/></CipherData></EncryptedData><CipherData><CipherReference URI="OEBPS/ch1.xhtml"/></CipherData></EncryptedData></encryption>`)
	if _, other, err := parseEncryption(nested, files); err != nil || !other {
		t.Fatalf("nested EncryptedData bypassed DRM check: other=%t err=%v", other, err)
	}

	// Duplicate EncryptionMethod must set other=true.
	dupMethod := []byte(`<encryption xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><EncryptedData><EncryptionMethod Algorithm="http://www.idpf.org/2008/embedding"/><EncryptionMethod Algorithm="http://www.w3.org/2001/04/xmlenc#aes128-cbc"/><CipherData><CipherReference URI="OEBPS/font.otf"/></CipherData></EncryptedData></encryption>`)
	if _, other, err := parseEncryption(dupMethod, files); err != nil || !other {
		t.Fatalf("duplicate EncryptionMethod bypassed DRM check: other=%t err=%v", other, err)
	}
}

func TestWave54CollectNavigationDedupAndCap(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	fw, err := zw.Create("nav.xhtml")
	if err != nil {
		t.Fatal(err)
	}
	_, _ = fw.Write(bytes.Repeat([]byte("a"), 2048))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]*zip.File{"nav.xhtml": zr.File[0]}
	var items strings.Builder
	docs := map[string]EPUBDocument{}
	for i := 0; i < 50; i++ {
		id := "n" + strings.Repeat("0", i/10) + string(rune('a'+i%26)) + string(rune('0'+i/26))
		items.WriteString(`<item id="` + id + `" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/>`)
		docs[id] = EPUBDocument{Path: "nav.xhtml"}
	}
	opf := []byte(`<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><manifest>` + items.String() + `</manifest><spine/></package>`)
	var nav EPUBNavigation
	if err := collectNavigation(files, "book.opf", opf, docs, &nav); err != nil {
		t.Fatal(err)
	}
	if len(nav.Sources) > 16 {
		t.Fatalf("expected collectNavigation capped at <=16 sources, got %d", len(nav.Sources))
	}
	withData := 0
	for _, s := range nav.Sources {
		if len(s.Data) > 0 {
			withData++
		}
	}
	if withData != 1 {
		t.Fatalf("expected only 1 nav body retained, got %d", withData)
	}

	// Spoofed/over-limit member() check.
	if _, err := member(files, "nav.xhtml", 16); !errors.Is(err, ErrLimit) {
		t.Fatalf("expected ErrLimit from member(), got %v", err)
	}
}
