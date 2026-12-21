package assessment

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"unicode/utf16"
)

func encodeUTF16WithBOM(s string, bigEndian bool) []byte {
	var buf bytes.Buffer
	if bigEndian {
		buf.Write([]byte{0xFE, 0xFF})
	} else {
		buf.Write([]byte{0xFF, 0xFE})
	}
	for _, u := range utf16.Encode([]rune(s)) {
		if bigEndian {
			buf.WriteByte(byte(u >> 8))
			buf.WriteByte(byte(u))
		} else {
			buf.WriteByte(byte(u))
			buf.WriteByte(byte(u >> 8))
		}
	}
	return buf.Bytes()
}

func TestACSMProtectedLoanStubDetectedAndKeptInReview(t *testing.T) {
	ctx := context.Background()
	stub := `<?xml version="1.0" encoding="UTF-8"?>
<fulfillmentToken fulfillmentType="loan" xmlns="http://ns.adobe.com/adept">
  <distributor>urn:uuid:00000000-0000-0000-0000-000000000001</distributor>
  <resourceItemInfo>
    <metadata><dc:title xmlns:dc="http://purl.org/dc/elements/1.1/">Loaned Book</dc:title></metadata>
  </resourceItemInfo>
</fulfillmentToken>
`
	for _, name := range []string{"URLLink.acsm", "renamed.bin"} {
		path := filepath.Join(t.TempDir(), name)
		if err := os.WriteFile(path, []byte(stub), 0o600); err != nil {
			t.Fatal(err)
		}
		report, err := Check(ctx, path, Options{}, nil)
		if err == nil || report.DetectedFormat != "acsm" || report.Status != "needs_review" {
			t.Fatalf("%s: got status=%q format=%q err=%v", name, report.Status, report.DetectedFormat, err)
		}
		if report.Checks.Signature != "adobe_acsm_fulfillment_stub" || report.Checks.ContentReview != "protected_loan_stub_acsm" {
			t.Fatalf("%s: unexpected checks %+v", name, report.Checks)
		}
		if !slices.ContainsFunc(report.Findings, func(f string) bool {
			return len(f) > 0 && f[:23] == "protected_loan_stub_acs"
		}) {
			t.Fatalf("%s: missing protected_loan_stub_acsm finding in %+v", name, report.Findings)
		}
	}

	// Prefixed namespace and UTF-16 BOM tokens are recognized.
	prefixed := []byte("<?xml version=\"1.0\"?><!-- comment --><adept:fulfillmentToken xmlns:adept=\"http://ns.adobe.com/adept\"></adept:fulfillmentToken>")
	utf16Decl := `<?xml version="1.0" encoding="UTF-16"?><fulfillmentToken xmlns="http://ns.adobe.com/adept"></fulfillmentToken>`
	for _, sample := range [][]byte{
		prefixed,
		encodeUTF16WithBOM(utf16Decl, false),
		encodeUTF16WithBOM(utf16Decl, true),
	} {
		path := filepath.Join(t.TempDir(), "token.acsm")
		if err := os.WriteFile(path, sample, 0o600); err != nil {
			t.Fatal(err)
		}
		report, err := Check(ctx, path, Options{}, nil)
		if err == nil || report.DetectedFormat != "acsm" || report.Status != "needs_review" {
			t.Fatalf("expected acsm detection, got status=%q format=%q err=%v", report.Status, report.DetectedFormat, err)
		}
	}

	// Non-ACSM XML mentioning <fulfillmentToken in a comment or body text is not classified as acsm.
	for _, decoy := range []string{
		`<?xml version="1.0"?><!-- <fulfillmentToken xmlns="http://ns.adobe.com/adept"/> --><book><title>Notes</title></book>`,
		`<note xmlns="https://example.org/ns"><body text="&lt;fulfillmentToken">http://ns.adobe.com/adept</body></note>`,
		`<fulfillmentToken xmlns="https://example.org/other">not adobe</fulfillmentToken>`,
	} {
		path := filepath.Join(t.TempDir(), "decoy.xml")
		if err := os.WriteFile(path, []byte(decoy), 0o600); err != nil {
			t.Fatal(err)
		}
		report, _ := Check(ctx, path, Options{}, nil)
		if report.DetectedFormat == "acsm" {
			t.Fatalf("false positive acsm detection on %s", decoy)
		}
	}
}

func FuzzDetectACSM(f *testing.F) {
	f.Add([]byte(`<fulfillmentToken xmlns="http://ns.adobe.com/adept"/>`))
	f.Add([]byte(`<?xml version="1.0"?><!-- <fulfillmentToken xmlns="http://ns.adobe.com/adept"/> --><book/>`))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 32<<10 {
			return
		}
		_ = detectACSM(data)
	})
}
