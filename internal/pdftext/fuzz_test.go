package pdftext

import (
	"context"
	"testing"
	"unicode"
	"unicode/utf8"
)

func FuzzExtractLayout(f *testing.F) {
	f.Add([]byte("%PDF-1.4\n1 0 obj << /Type /Catalog /Pages 2 0 R >> endobj\n2 0 obj << /Type /Pages /Kids [3 0 R] /Count 1 >> endobj\n3 0 obj << /Type /Page /Parent 2 0 R /Resources << /Font << /F1 << /Type /Font /Subtype /Type1 /BaseFont /Helvetica >> >> >> /Contents 4 0 R >> endobj\n4 0 obj << /Length 44 >> stream\nBT /F1 12 Tf 72 700 Td [(Hello)-250(World)] TJ ET\nendstream endobj\ntrailer << /Root 1 0 R >>\n%%EOF"))
	f.Add([]byte("%PDF-1.4\n1 0 obj << >> endobj\ntrailer << /Root 1 0 R >>\n%%EOF"))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 1<<18 {
			t.Skip()
		}
		limits := Defaults()
		limits.Operators, limits.StreamBytes, limits.TotalStreamBytes = 100000, 1<<20, 4<<20
		first, err1 := ExtractLayout(context.Background(), data, limits)
		second, err2 := ExtractLayout(context.Background(), data, limits)
		if (err1 == nil) != (err2 == nil) {
			t.Fatalf("non-deterministic layout error: %v vs %v", err1, err2)
		}
		if err1 != nil {
			return
		}
		if len(first.Pages) != len(second.Pages) {
			t.Fatal("non-deterministic layout page count")
		}
		for i, p := range first.Pages {
			if !utf8.ValidString(p.Text) || p.Text != second.Pages[i].Text {
				t.Fatalf("invalid or non-deterministic layout text on page %d", i)
			}
			for _, g := range p.Gaps {
				if g.Offset < 0 || g.Offset > len(p.Text) || (g.Offset < len(p.Text) && !utf8.RuneStart(p.Text[g.Offset])) {
					t.Fatalf("invalid layout gap offset %d in len %d", g.Offset, len(p.Text))
				}
			}
		}
	})
}

// FuzzParsePDFXMPMetadata verifies XMP metadata extraction never panics,
// is deterministic, enforces item/byte bounds, and emits no control or Unicode
// format characters.
func FuzzParsePDFXMPMetadata(f *testing.F) {
	f.Add([]byte(`<x:xmpmeta xmlns:x="adobe:ns:meta/"><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"><rdf:Description xmlns:dc="http://purl.org/dc/elements/1.1/" dc:publisher="Press"><dc:creator><rdf:Seq><rdf:li>Author One</rdf:li></rdf:Seq></dc:creator><dc:date><rdf:Seq><rdf:li>2020-01-01</rdf:li></rdf:Seq></dc:date></rdf:Description></rdf:RDF></x:xmpmeta>`))
	f.Add([]byte(`<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns:dc="http://purl.org/dc/elements/1.1/"><rdf:Description><dc:creator>Direct Author</dc:creator></rdf:Description></rdf:RDF>`))
	f.Add([]byte("not xml"))
	f.Add([]byte(`<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns:dc="http://purl.org/dc/elements/1.1/"><rdf:Description><dc:creator>` + "\x07bad\u202e" + `</dc:creator></rdf:Description></rdf:RDF>`))

	f.Fuzz(func(t *testing.T, xmp []byte) {
		if len(xmp) > 1<<18 {
			t.Skip()
		}
		first, err1 := ParsePDFXMPMetadata(xmp)
		second, err2 := ParsePDFXMPMetadata(xmp)
		if (err1 == nil) != (err2 == nil) {
			t.Fatalf("non-deterministic XMP parse error: %v vs %v", err1, err2)
		}
		if err1 != nil {
			return
		}
		if len(first.XMPCreators) > maxPDFCitationCreators || len(first.XMPPublishers) > maxPDFCitationPublishers || len(first.XMPDates) > maxPDFCitationDates {
			t.Fatalf("XMP metadata exceeded bounds: %+v", first)
		}
		if len(first.XMPCreators) != len(second.XMPCreators) || len(first.XMPPublishers) != len(second.XMPPublishers) || len(first.XMPDates) != len(second.XMPDates) {
			t.Fatal("non-deterministic XMP result")
		}
		checkClean := func(s string) {
			if !utf8.ValidString(s) || len(s) > maxPDFCitationValueBytes {
				t.Fatalf("invalid or oversized value: %q", s)
			}
			for _, r := range s {
				if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || unicode.Is(unicode.Cf, r) {
					t.Fatalf("control or Cf rune %U survived in %q", r, s)
				}
			}
		}
		for _, s := range first.XMPCreators {
			checkClean(s)
		}
		for _, s := range first.XMPPublishers {
			checkClean(s)
		}
		for _, s := range first.XMPDates {
			checkClean(s)
		}
	})
}
