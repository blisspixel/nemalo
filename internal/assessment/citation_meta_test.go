package assessment

import (
	"archive/zip"
	"bytes"
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestCitationNamespacesAndRefinements(t *testing.T) {
	opf := "\ufeff" + `<package xmlns="http://www.idpf.org/2007/opf" xmlns:d="http://purl.org/dc/elements/1.1/" xmlns:x="urn:other">
	<x:metadata><d:creator>Wrong parent</d:creator></x:metadata>
	<metadata>
		<x:creator>Other creator</x:creator><creator>Not Dublin Core</creator>
		<x:publisher>Other publisher</x:publisher><x:date>1900</x:date>
		<x:meta property="schema:accessMode">visual</x:meta>
		<x:link rel="dcterms:conformsTo" href="other"/>
		<d:creator id="a">First</d:creator>
		<x:meta refines="#a" property="role">aut</x:meta>
		<meta refines="#a" property="role">edt</meta>
		<d:creator id="b">Second</d:creator>
		<meta refines="#b" property="role" scheme="custom">aut</meta>
		<d:creator id="c">Third</d:creator><meta refines="#c" property="role"/>
		<d:creator role="">Fourth</d:creator>
		<d:date>1998-06-01</d:date><d:publisher>Press</d:publisher>
	</metadata></package>`
	got, err := ParseEPUBCitationMetadata([]byte(opf))
	want := []EPUBCreator{{"First", "edt"}, {"Second", "conflicting"}, {"Third", "conflicting"}, {"Fourth", "conflicting"}}
	if err != nil || !slices.Equal(got.Creators, want) || got.Accessibility != nil ||
		!slices.Equal(got.Dates, []EPUBDate{{Value: "1998-06-01"}}) || !slices.Equal(got.Publishers, []string{"Press"}) {
		t.Fatalf("got %+v, %v", got, err)
	}
}

func TestCitationRoleFragments(t *testing.T) {
	opf := `<package xmlns="http://www.idpf.org/2007/opf" xmlns:d="http://purl.org/dc/elements/1.1/" xmlns:x="urn:other">
	<metadata>
		<meta refines="#%C3%A9d" property="role">edt</meta>
		<d:creator id="éd" x:id="a">Editor</d:creator>
		<d:creator id="a">Translator</d:creator>
		<meta refines="#%61" property="role">trl</meta>
		<d:creator id="b">Conflict</d:creator>
		<meta refines="#b" property="role">aut</meta>
		<meta refines="#%62" property="role">ill</meta>
		<d:creator id="c">Unrefined</d:creator>
		<meta refines="other.opf#c" property="role">edt</meta>
	</metadata></package>`
	got, err := ParseEPUBCitationMetadata([]byte(opf))
	want := []EPUBCreator{{"Editor", "edt"}, {"Translator", "trl"}, {"Conflict", "conflicting"}, {"Unrefined", ""}}
	if err != nil || !slices.Equal(got.Creators, want) {
		t.Fatalf("got %+v, %v", got.Creators, err)
	}
}

func TestCitationRefusesPartialDeclarations(t *testing.T) {
	const start = `<package xmlns="http://www.idpf.org/2007/opf" xmlns:d="http://purl.org/dc/elements/1.1/"><metadata>`
	const end = `</metadata></package>`
	for _, tc := range []struct {
		name, body string
		limit      bool
	}{
		{"nested", "<d:creator>One<meta/>Two</d:creator>", false},
		{"duplicate target", `<d:creator id="a">A</d:creator><d:creator id="a">B</d:creator>`, false},
		{"contributor collision", `<d:contributor id="a">A</d:contributor><d:creator id="a">B</d:creator><meta refines="#a" property="role">aut</meta>`, false},
		{"manifest collision", `<d:creator id="a">A</d:creator></metadata><manifest><item id="a"/></manifest><metadata>`, false},
		{"duplicate id attribute", `<d:creator id="a" id="b">A</d:creator><meta refines="#a" property="role">trl</meta>`, false},
		{"duplicate refines", `<d:creator id="a">A</d:creator><meta refines="#a" refines="#b" property="role">trl</meta>`, false},
		{"duplicate property", `<d:creator id="a">A</d:creator><meta refines="#a" property="role" property="display-seq">trl</meta>`, false},
		{"duplicate scheme", `<d:creator id="a">A</d:creator><meta refines="#a" property="role" scheme="custom" scheme="marc:relators">aut</meta>`, false},
		{"bad escape", `<d:creator id="a">A</d:creator><meta refines="#%a" property="role">trl</meta>`, false},
		{"encoded control", `<d:creator id="a">A</d:creator><meta refines="#a%00" property="role">trl</meta>`, false},
		{"extra document", end + start, false},
		{"invalid event", `<d:date event="">1998</d:date>`, false},
		{"invalid characters", "<d:date>1998\u202e</d:date>", false},
		{"split value", "<d:publisher>A" + strings.Repeat(" ", 2100) + "<![CDATA[" + strings.Repeat("b", 500) + "]]></d:publisher>", true},
		{"creator overflow", strings.Repeat("<d:creator>A</d:creator>", maxCitationCreators) + `<d:creator role="aut">B</d:creator>`, true},
		{"date overflow", strings.Repeat("<d:date>1998</d:date>", maxCitationDates) + "<d:date>2026</d:date>", true},
		{"publisher overflow", strings.Repeat("<d:publisher>A</d:publisher>", maxCitationPublishers) + "<d:publisher>B</d:publisher>", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ParseEPUBCitationMetadata([]byte(start + tc.body + end))
			if err == nil || errors.Is(err, ErrLimit) != tc.limit || len(got.Creators)+len(got.Dates)+len(got.Publishers) != 0 {
				t.Fatalf("partial declaration or wrong error: %+v, %v", got, err)
			}
		})
	}
}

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
