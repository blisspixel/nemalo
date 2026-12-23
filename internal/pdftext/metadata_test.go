package pdftext

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
)

func buildPDFWithInfoAndXMP(xmp string, info string) []byte {
	objects := []string{
		"",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /Contents 4 0 R >>",
		pdftest.Stream("", "BT ET"),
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

func TestInspectCitationMetadataXMPAndInfo(t *testing.T) {
	ctx := context.Background()
	xmp := `<?xpacket begin="" id="W5M0MpCehiHzreSzNTczkc9d"?>
<x:xmpmeta xmlns:x="adobe:ns:meta/">
 <rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#">
  <rdf:Description rdf:about=""
    xmlns:dc="http://purl.org/dc/elements/1.1/"
    xmlns:xmp="http://ns.adobe.com/xap/1.0/"
    xmlns:pdf="http://ns.adobe.com/pdf/1.3/"
    dc:publisher="Attr Press">
   <dc:creator><rdf:Seq><rdf:li>Ada Lovelace</rdf:li></rdf:Seq></dc:creator>
   <dc:publisher><rdf:Bag><rdf:li>Element Press</rdf:li></rdf:Bag></dc:publisher>
   <dc:date><rdf:Seq><rdf:li>1843-08-17</rdf:li></rdf:Seq></dc:date>
   <xmp:CreateDate>2026-01-01T00:00:00Z</xmp:CreateDate>
   <xmp:ModifyDate>2026-02-02T00:00:00Z</xmp:ModifyDate>
   <pdf:Producer>IgnoredProducer</pdf:Producer>
  </rdf:Description>
 </rdf:RDF>
</x:xmpmeta>
<?xpacket end="w"?>`

	pdfBytes := buildPDFWithInfoAndXMP(xmp, "<< /Author (Ada Lovelace) /CreationDate (D:20260101000000Z) /ModDate (D:20260202000000Z) /Producer (Ignored) >>")
	meta, err := InspectCitationMetadata(ctx, pdfBytes)
	if err != nil {
		t.Fatal(err)
	}
	if !meta.XMPPresent || !slices.Equal(meta.XMPCreators, []string{"Ada Lovelace"}) || !slices.Equal(meta.XMPDates, []string{"1843-08-17"}) {
		t.Fatalf("unexpected XMP metadata: %+v", meta)
	}
	if !slices.Equal(meta.XMPPublishers, []string{"Attr Press", "Element Press"}) {
		t.Fatalf("XMPPublishers = %v", meta.XMPPublishers)
	}
	if !slices.Equal(meta.InfoAuthors, []string{"Ada Lovelace"}) {
		t.Fatalf("InfoAuthors = %v", meta.InfoAuthors)
	}

	// File without XMP or Author ignores /CreationDate and /ModDate completely.
	noMetaPDF := buildPDFWithInfoAndXMP("", "<< /CreationDate (D:20260101000000Z) /ModDate (D:20260202000000Z) >>")
	meta2, err := InspectCitationMetadata(ctx, noMetaPDF)
	if err != nil {
		t.Fatal(err)
	}
	if meta2.XMPPresent || len(meta2.XMPCreators) != 0 || len(meta2.XMPDates) != 0 || len(meta2.InfoAuthors) != 0 {
		t.Fatalf("expected empty citation metadata without leaking CreationDate/ModDate: %+v", meta2)
	}
}

func TestParsePDFXMPMetadataBudgetsAndSanitization(t *testing.T) {
	// Malformed XML returns ErrMalformed.
	if _, err := ParsePDFXMPMetadata([]byte("not xml")); !errors.Is(err, ErrMalformed) {
		t.Fatalf("expected ErrMalformed for invalid XML, got %v", err)
	}
	// Exceeding element budget returns ErrBudget.
	var huge strings.Builder
	huge.WriteString(`<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns:dc="http://purl.org/dc/elements/1.1/"><rdf:Description>`)
	for i := 0; i < maxPDFXMPElements+10; i++ {
		huge.WriteString(`<dc:creator>A</dc:creator>`)
	}
	huge.WriteString(`</rdf:Description></rdf:RDF></x:xmpmeta>`)
	if _, err := ParsePDFXMPMetadata([]byte(huge.String())); !errors.Is(err, ErrBudget) {
		t.Fatalf("expected ErrBudget on XMP element flood, got %v", err)
	}
}
