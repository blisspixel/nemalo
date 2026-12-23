package assessment

import (
	"archive/zip"
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestParseEPUBAccessibilityMetadataAndLinkAndMultiRootfile(t *testing.T) {
	opf := `<package xmlns="http://www.idpf.org/2007/opf" version="3.0">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:title>Accessible Edition</dc:title>
    <dc:language>en</dc:language>
    <dc:creator id="c1">Ada Lovelace</dc:creator>
    <meta refines="#c1" property="role" scheme="marc:relators">aut</meta>
    <meta property="dcterms:conformsTo">http://www.idpf.org/epub/a11y/accessibility-20170105.html#wcag-aa</meta>
    <link rel="dcterms:conformsTo" href="http://idpf.org/epub/a11y/accessibility-20170105.html#wcag-aa"/>
    <link rel="record" href="http://example.org/ignored-rel"/>
    <meta property="schema:accessMode">textual</meta>
    <meta property="schema:accessMode">visual</meta>
    <meta property="schema:accessModeSufficient">textual</meta>
    <meta property="schema:accessibilityFeature">structuralNavigation</meta>
    <meta property="schema:accessibilityFeature">alternativeText</meta>
    <meta property="schema:accessibilityHazard">none</meta>
    <meta property="schema:accessibilitySummary">Complete alternative text and heading hierarchy.</meta>
    <meta property="schema:accessibilitySummary">Duplicate summary omitted.</meta>
    <meta property="a11y:certifiedBy">Example Certifier</meta>
    <meta refines="#other" property="dcterms:conformsTo">ignored-refined</meta>
  </metadata>
</package>`
	parsed, err := ParseEPUBCitationMetadata([]byte(opf))
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Accessibility == nil || parsed.Accessibility.Empty() {
		t.Fatalf("expected Accessibility metadata, got %+v", parsed.Accessibility)
	}
	a := parsed.Accessibility
	if len(a.ConformsTo) != 2 {
		t.Fatalf("ConformsTo = %v, want 2 entries", a.ConformsTo)
	}
	if len(a.AccessModes) != 2 || len(a.AccessModesSufficient) != 1 {
		t.Fatalf("access modes = %v sufficient = %v", a.AccessModes, a.AccessModesSufficient)
	}
	if len(a.Features) != 2 || len(a.Hazards) != 1 || len(a.CertifiedBy) != 1 {
		t.Fatalf("features=%v hazards=%v certifiedBy=%v", a.Features, a.Hazards, a.CertifiedBy)
	}
	if a.Summary != "Complete alternative text and heading hierarchy." {
		t.Fatalf("Summary = %q", a.Summary)
	}
	if parsed.Omitted != 1 {
		t.Fatalf("Omitted = %d, want 1 for extra summary", parsed.Omitted)
	}

	// Control bytes (C0 in XML 1.0 -> XML syntax error; C1/BiDi Cf -> sanitized & counted in Omitted).
	ctrlOPF := `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata><meta property="schema:accessibilityFeature">` + string([]byte{0x07}) + `bad</meta></metadata></package>`
	if _, err := ParseEPUBCitationMetadata([]byte(ctrlOPF)); err == nil {
		t.Fatal("expected XML control-byte OPF to fail")
	}
	badOPF := `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata><meta property="schema:accessibilityHazard">none` + "\u202e" + `</meta><meta property="schema:accessibilityFeature">` + strings.Repeat("x", maxCitationValueBytes+10) + `</meta></metadata></package>`
	badParsed, err := ParseEPUBCitationMetadata([]byte(badOPF))
	if err != nil {
		t.Fatal(err)
	}
	if badParsed.Accessibility != nil {
		t.Fatalf("expected invalid control/Cf accessibility values to be dropped: %+v", badParsed.Accessibility)
	}
	if badParsed.Omitted != 2 {
		t.Fatalf("Omitted = %d, want 2", badParsed.Omitted)
	}

	// Multi-rootfile InspectEPUBMetadata merges accessibility fields cleanly with bounds.
	var extraFeatures strings.Builder
	for i := 0; i < 40; i++ {
		extraFeatures.WriteString(`<meta property="schema:accessibilityFeature">f` + string(rune('a'+(i%26))) + string(rune('0'+(i/26))) + `</meta>`)
	}
	opf1 := `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata><meta property="schema:accessMode">textual</meta>` + extraFeatures.String() + `</metadata><manifest><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`
	opf2 := `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata><meta property="schema:accessMode">visual</meta><meta property="schema:accessibilityFeature">extraAfterCap</meta></metadata><manifest><item id="c" href="c.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c"/></spine></package>`
	container := `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="a.opf" media-type="application/oebps-package+xml"/><rootfile full-path="b.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, entry := range []struct {
		name  string
		body  string
		store bool
	}{
		{"mimetype", "application/epub+zip", true},
		{"META-INF/container.xml", container, false},
		{"a.opf", opf1, false},
		{"b.opf", opf2, false},
		{"c.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Body</p></body></html>`, false},
	} {
		m := zip.Deflate
		if entry.store {
			m = zip.Store
		}
		h, err := z.CreateHeader(&zip.FileHeader{Name: entry.name, Method: m})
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
	merged, err := InspectEPUBMetadata(context.Background(), bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	if merged.Accessibility == nil || len(merged.Accessibility.AccessModes) != 2 || len(merged.Accessibility.Features) != maxAccessibilityFeatures {
		t.Fatalf("merged accessibility = %+v", merged.Accessibility)
	}
	if merged.Omitted < 9 {
		t.Fatalf("expected overflow Omitted >= 9, got %d", merged.Omitted)
	}
}
