package app

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
)

func buildCitationPDF(xmp string, info string, bodyText string) []byte {
	objects := []string{
		"",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /Contents 4 0 R >>",
		pdftest.Stream("", "BT /F1 12 Tf 72 700 Td ("+bodyText+") Tj ET"),
	}
	catalog := "<< /Type /Catalog /Pages 2 0 R"
	if xmp != "" {
		objects = append(objects, pdftest.Stream("/Type /Metadata /Subtype /XML", xmp))
		catalog += fmt.Sprintf(" /Metadata %d 0 R", len(objects))
	}
	objects[0] = catalog + " >>"
	infoRef := ""
	if info != "" {
		objects = append(objects, info)
		infoRef = fmt.Sprintf(" /Info %d 0 R", len(objects))
	}

	var b bytes.Buffer
	b.WriteString("%PDF-2.0\n%\xe2\xe3\xcf\xd3\n")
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
	fmt.Fprintf(&b, "trailer\n<< /Size %d /Root 1 0 R%s >>\nstartxref\n%d\n%%%%EOF\n", len(objects)+1, infoRef, xref)
	return b.Bytes()
}

func TestWave40EPUBAccessibilityCitationProjection(t *testing.T) {
	ctx := context.Background()
	svc := Service{Scanner: citationNoScan{t}}
	opf := `<package xmlns="http://www.idpf.org/2007/opf" version="3.0">
  <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
    <dc:title>Accessible Manual</dc:title>
    <dc:language>en</dc:language>
    <dc:creator id="c1">Ada Lovelace</dc:creator>
    <meta refines="#c1" property="role" scheme="marc:relators">aut</meta>
    <meta property="dcterms:conformsTo">EPUB-A11Y-11_WCAG-21-AA</meta>
    <link rel="dcterms:conformsTo" href="http://idpf.org/epub/a11y/accessibility-20170105.html#wcag-aa"/>
    <meta property="schema:accessMode">textual</meta>
    <meta property="schema:accessModeSufficient">textual</meta>
    <meta property="schema:accessibilityFeature">structuralNavigation</meta>
    <meta property="schema:accessibilityHazard">none</meta>
    <meta property="schema:accessibilitySummary">Complete semantic markup and alt text.</meta>
    <meta property="a11y:certifiedBy">Benetech</meta>
  </metadata>
  <manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest>
  <spine><itemref idref="u"/></spine>
</package>`
	root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
	defRes, err := svc.Citation(ctx, root, imported.AssetID)
	if err != nil {
		t.Fatal(err)
	}
	if defRes.Accessibility != nil {
		t.Fatalf("journal-only citation exposed accessibility metadata: %+v", defRes.Accessibility)
	}
	got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
	if err != nil {
		t.Fatal(err)
	}
	if !got.PackageVerified || got.PackageStatus != "verified_epub_package" || got.Metadata == nil || got.Metadata.ByteStatus != "not_revalidated" {
		t.Fatalf("unexpected package state: %+v", got)
	}
	if got.MetadataSHA256 != defRes.MetadataSHA256 {
		t.Fatalf("metadata_sha256 mutated under --package")
	}
	if got.Accessibility == nil || len(got.Accessibility.ConformsTo) != 2 || got.Accessibility.Summary != "Complete semantic markup and alt text." || !slices.Equal(got.Accessibility.CertifiedBy, []string{"Benetech"}) {
		t.Fatalf("unexpected accessibility projection: %+v", got.Accessibility)
	}
}

func TestWave40PDFPackageCitationsAndTamperRefusal(t *testing.T) {
	ctx := context.Background()
	svc := Service{Scanner: citationNoScan{t}}

	t.Run("xmp_and_matching_info_project_cleanly", func(t *testing.T) {
		xmp := `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"><rdf:Description xmlns:dc="http://purl.org/dc/elements/1.1/" xmlns:xmp="http://ns.adobe.com/xap/1.0/" dc:publisher="Murray"><dc:creator><rdf:Seq><rdf:li>Jane Austen</rdf:li></rdf:Seq></dc:creator><dc:date><rdf:Seq><rdf:li>1813-01-28</rdf:li></rdf:Seq></dc:date><xmp:CreateDate>2026-01-01T00:00:00Z</xmp:CreateDate></rdf:Description></rdf:RDF></x:xmpmeta>`
		pdfBytes := buildCitationPDF(xmp, "<< /Author (Jane Austen) /CreationDate (D:20260101000000Z) /ModDate (D:20260102000000Z) >>", "matching")
		root, imported := importCitationBytes(t, ".pdf", pdfBytes)
		defRes, err := svc.Citation(ctx, root, imported.AssetID)
		if err != nil {
			t.Fatal(err)
		}
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		if !got.PackageVerified || got.PackageStatus != "verified_pdf_package" || got.Metadata == nil || got.Metadata.ByteStatus != "not_revalidated" {
			t.Fatalf("unexpected PDF package status: %+v", got)
		}
		if got.MetadataSHA256 != defRes.MetadataSHA256 {
			t.Fatalf("metadata_sha256 mutated for PDF package check")
		}
		item := got.CSLJSON[0]
		if len(item.Author) != 1 || item.Author[0].Literal != "Jane Austen" || item.Publisher != "Murray" {
			t.Fatalf("unexpected PDF CSL item: %+v", item)
		}
		if item.Issued == nil || !slices.Equal(item.Issued.DateParts[0], []int{1813, 1, 28}) {
			t.Fatalf("issued = %+v", item.Issued)
		}
	})

	t.Run("xmp_and_conflicting_info_stay_ambiguous", func(t *testing.T) {
		xmp := `<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"><rdf:Description xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:creator><rdf:Seq><rdf:li>Alice XMP</rdf:li></rdf:Seq></dc:creator></rdf:Description></rdf:RDF></x:xmpmeta>`
		pdfBytes := buildCitationPDF(xmp, "<< /Author (Bob Info) >>", "conflict")
		root, imported := importCitationBytes(t, ".pdf", pdfBytes)
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.CSLJSON[0].Author) != 0 || !slices.Contains(got.UnknownFields, "author") {
			t.Fatalf("conflicting author projected or removed from unknown_fields: %+v", got)
		}
		foundAmbiguous := false
		for _, f := range got.Fields {
			if f.Field == "author" && f.Status == "ambiguous" && f.Origin == "pdf_xmp_and_info" && f.BytesVerified {
				foundAmbiguous = len(f.Candidates) == 2
			}
		}
		if !foundAmbiguous {
			t.Fatalf("expected ambiguous pdf_xmp_and_info author field: %+v", got.Fields)
		}
	})

	t.Run("info_only_ignores_creation_and_mod_dates", func(t *testing.T) {
		pdfBytes := buildCitationPDF("", "<< /Author (Mary Shelley) /CreationDate (D:20260101000000Z) /ModDate (D:20260202000000Z) >>", "info-only")
		root, imported := importCitationBytes(t, ".pdf", pdfBytes)
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err != nil {
			t.Fatal(err)
		}
		if len(got.CSLJSON[0].Author) != 1 || got.CSLJSON[0].Author[0].Literal != "Mary Shelley" {
			t.Fatalf("info author = %+v", got.CSLJSON[0].Author)
		}
		if got.CSLJSON[0].Issued != nil || !slices.Contains(got.UnknownFields, "issued") {
			t.Fatalf("PDF file CreationDate/ModDate leaked into issued: %+v", got)
		}
	})

	t.Run("tampered_pdf_refused", func(t *testing.T) {
		pdfBytes := buildCitationPDF("", "<< /Author (Valid) >>", "tamper")
		root, imported := importCitationBytes(t, ".pdf", pdfBytes)
		stored := filepath.Join(root, filepath.FromSlash(imported.Path))
		b, err := os.ReadFile(stored)
		if err != nil {
			t.Fatal(err)
		}
		b[len(b)-1] ^= 0xff
		if err := os.WriteFile(stored, b, 0o600); err != nil {
			t.Fatal(err)
		}
		got, err := svc.CitationWithOptions(ctx, root, imported.AssetID, CitationOptions{IncludePackage: true})
		if err == nil || !strings.Contains(err.Error(), "changed") {
			t.Fatalf("expected PDF mismatch error, got err=%v result=%+v", err, got)
		}
		if got.Status != "unavailable" || got.PackageVerified || len(got.CSLJSON) != 0 {
			t.Fatalf("tampered PDF citation leaked data: %+v", got)
		}
	})
}
