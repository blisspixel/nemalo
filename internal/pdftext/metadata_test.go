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

func xmpPacket(body string) string {
	return `<r:RDF xmlns:r="` + rdfNamespace + `" xmlns:d="` + dcNamespace + `" xmlns:f="urn:other">` + body + `</r:RDF>`
}

func TestCitationXMPOnlyDocumentProperties(t *testing.T) {
	body := `<f:Description d:creator="Foreign"><d:date>1910</d:date></f:Description>
		<r:Description d:publisher="Press">
			<f:resource><r:Description d:creator="Resource"><d:date>1900</d:date></r:Description></f:resource>
			<d:creator><r:Seq><r:li>First</r:li><r:li>Second</r:li></r:Seq></d:creator>
			<d:date>2001</d:date>
		</r:Description>`
	meta, err := ParsePDFXMPMetadata([]byte(xmpPacket(body)))
	if err != nil || !slices.Equal(meta.XMPCreators, []string{"First", "Second"}) ||
		!slices.Equal(meta.XMPPublishers, []string{"Press"}) || !slices.Equal(meta.XMPDates, []string{"2001"}) {
		t.Fatalf("unexpected document properties: %+v, %v", meta, err)
	}
}

func TestCitationXMPRejectsAmbiguousStructure(t *testing.T) {
	valid := xmpPacket(`<r:Description d:creator="First"/>`)
	for name, raw := range map[string]string{
		"two roots":                valid + valid,
		"resource instead of text": xmpPacket(`<r:Description d:creator="First"><d:creator r:resource="urn:other"/></r:Description>`),
		"trailing mixed list":      xmpPacket(`<r:Description><d:creator><r:Seq><r:li>First</r:li></r:Seq>Other</d:creator></r:Description>`),
		"trailing text":            valid + " extra",
		"repeated attribute":       xmpPacket(`<r:Description xmlns:c="` + dcNamespace + `" d:creator="First" c:creator="Second"/>`),
		"foreign list":             xmpPacket(`<r:Description><d:creator><f:Seq><r:li>Other</r:li></f:Seq></d:creator></r:Description>`),
		"unqualified item":         xmpPacket(`<r:Description><d:creator><r:Seq><li>Other</li></r:Seq></d:creator></r:Description>`),
		"mixed list":               xmpPacket(`<r:Description><d:creator>First<r:Seq><r:li>Other</r:li></r:Seq></d:creator></r:Description>`),
		"nested item":              xmpPacket(`<r:Description><d:creator><r:Seq><r:li>First<f:name>Other</f:name></r:li></r:Seq></d:creator></r:Description>`),
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ParsePDFXMPMetadata([]byte(raw))
			if !errors.Is(err, ErrMalformed) || got.XMPPresent || len(got.XMPCreators) != 0 {
				t.Fatalf("expected malformed with no declarations, got %+v, %v", got, err)
			}
		})
	}
}

func TestCitationRejectsPartialPDFBibliography(t *testing.T) {
	good := `<r:Description d:publisher="Press" d:creator="First"/>`
	for _, tc := range []struct {
		name, fields, info string
		want               error
	}{
		{"unsafe second creator", `<d:creator>Second&#x202e;</d:creator>`, "", ErrMalformed},
		{"split long creator", `<d:creator>First` + strings.Repeat(" ", 2000) + `<![CDATA[` + strings.Repeat("x", 501) + `]]></d:creator>`, "", ErrBudget},
		{"overlong Info", "", "<< /Author (" + strings.Repeat("a", 501) + ") >>", ErrBudget},
		{"too many publishers", strings.Repeat("<d:publisher>Press</d:publisher>", maxPDFCitationPublishers-1) + "<d:publisher>Other</d:publisher>", "", ErrBudget},
		{"too many dates", strings.Repeat("<d:date>2000</d:date>", maxPDFCitationDates) + "<d:date>2001</d:date>", "", ErrBudget},
		{"too many creators", strings.Repeat("<d:creator>First</d:creator>", maxPDFCitationCreators-1) + "<d:creator>Second</d:creator>", "", ErrBudget},
	} {
		t.Run(tc.name, func(t *testing.T) {
			data := buildPDFWithInfoAndXMP(xmpPacket(good+"<r:Description>"+tc.fields+"</r:Description>"), tc.info)
			got, err := InspectCitationMetadata(t.Context(), data)
			if !errors.Is(err, tc.want) || got.XMPPresent || len(got.XMPCreators)+len(got.XMPPublishers)+len(got.XMPDates)+len(got.InfoAuthors) != 0 {
				t.Fatalf("expected %v with no declarations, got %+v, %v", tc.want, got, err)
			}
		})
	}
}

func TestCitationXMPValidatesWholeSplitValue(t *testing.T) {
	split := "First" + strings.Repeat(" ", 2100) + "<![CDATA[Last]]>"
	packet := xmpPacket(`<r:Description><d:creator><r:Seq><r:li>` + split + `</r:li></r:Seq></d:creator>
	<d:publisher>` + split + `</d:publisher></r:Description>`)
	meta, err := ParsePDFXMPMetadata([]byte(packet))
	if err != nil || !slices.Equal(meta.XMPCreators, []string{"First Last"}) || !slices.Equal(meta.XMPPublishers, []string{"First Last"}) {
		t.Fatalf("split value lost its suffix: %+v, %v", meta, err)
	}
}

func TestCitationXMPAcceptsExactBudgets(t *testing.T) {
	name := strings.Repeat("é", maxPDFCitationValueBytes/2)
	body := "<r:Description><d:creator><r:Seq>" +
		strings.Repeat("<r:li>"+name+"</r:li>", maxPDFCitationCreators) +
		"</r:Seq></d:creator><d:publisher><r:Alt>" +
		strings.Repeat("<r:li>Press</r:li>", maxPDFCitationPublishers) +
		"</r:Alt></d:publisher>" +
		strings.Repeat("<d:date>2001</d:date>", maxPDFCitationDates) +
		"</r:Description>"
	packet := "\ufeff" + xmpPacket(body)
	got, err := ParsePDFXMPMetadata([]byte(packet))
	if err != nil || len(got.XMPCreators) != maxPDFCitationCreators || got.XMPCreators[0] != name || len(got.XMPPublishers) != maxPDFCitationPublishers || len(got.XMPDates) != maxPDFCitationDates {
		t.Fatalf("exact citation limits: %v, counts %d, %d, %d", err, len(got.XMPCreators), len(got.XMPPublishers), len(got.XMPDates))
	}
}

func TestCitationXMPDocumentSubject(t *testing.T) {
	for name, body := range map[string]string{
		"matching names":     `<r:Description r:about="urn:book" d:creator="Writer"/><r:Description r:about="urn:book"><d:publisher>Press</d:publisher></r:Description>`,
		"omitted and empty":  `<r:Description d:creator="Writer"/><r:Description r:about="" d:publisher="Press"/>`,
		"nested and foreign": `<r:Description f:about="urn:other" d:creator="Writer"><f:cover><r:Description r:nodeID="cover" d:creator="Artist"/></f:cover></r:Description><r:Description d:publisher="Press"/>`,
	} {
		t.Run(name, func(t *testing.T) {
			got, err := ParsePDFXMPMetadata([]byte(xmpPacket(body)))
			if err != nil || !slices.Equal(got.XMPCreators, []string{"Writer"}) || !slices.Equal(got.XMPPublishers, []string{"Press"}) {
				t.Fatalf("unexpected document credits: %+v, %v", got, err)
			}
		})
	}
	for name, body := range map[string]string{
		"cover author":        `<r:Description r:about="" d:creator="Writer"/><r:Description d:creator="Artist" r:about="#cover"/>`,
		"different names":     `<r:Description r:about="urn:book" d:publisher="Press"/><r:Description r:about="urn:photo"><d:date>2020</d:date></r:Description>`,
		"omitted after named": `<r:Description r:about="urn:photo" d:creator="Artist"/><r:Description/>`,
		"blank node":          `<r:Description d:creator="Writer"/><r:Description r:nodeID="cover" d:publisher="Press"/>`,
		"fragment ID":         `<r:Description r:ID="cover" d:creator="Artist"/>`,
		"resource":            `<r:Description r:resource="urn:photo" d:creator="Artist"/>`,
		"parse type":          `<r:Description r:parseType="Resource" d:creator="Artist"/>`,
		"local base":          `<r:Description xml:base="urn:photo" r:about="" d:creator="Artist"/>`,
	} {
		t.Run(name, func(t *testing.T) {
			data := buildPDFWithInfoAndXMP(xmpPacket(body), "<< /Author (Info) >>")
			got, err := InspectCitationMetadata(context.Background(), data)
			if !errors.Is(err, ErrMalformed) || got.XMPPresent || len(got.XMPCreators)+len(got.XMPPublishers)+len(got.XMPDates)+len(got.InfoAuthors) != 0 {
				t.Fatalf("expected malformed with no declarations, got %+v, %v", got, err)
			}
		})
	}
}
