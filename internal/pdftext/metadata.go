package pdftext

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/digitorus/pdf"
)

const (
	maxPDFXMPBytes           = 2 << 20
	maxPDFXMPElements        = 2048
	maxPDFXMPDepth           = 64
	maxPDFCitationCreators   = 64
	maxPDFCitationPublishers = 16
	maxPDFCitationDates      = 32
	maxPDFCitationValueBytes = 500
	dcNamespace              = "http://purl.org/dc/elements/1.1/"
	rdfNamespace             = "http://www.w3.org/1999/02/22-rdf-syntax-ns#"
)

// CitationMetadata holds bounded untrusted bibliographic declarations read
// directly from a PDF catalog's XMP Metadata stream and the trailer /Info
// dictionary (/Author only; never file /CreationDate or /ModDate).
type CitationMetadata struct {
	Version       string   `json:"version,omitempty"`
	XMPPresent    bool     `json:"xmp_present"`
	XMPCreators   []string `json:"xmp_creators"`
	XMPPublishers []string `json:"xmp_publishers"`
	XMPDates      []string `json:"xmp_dates"`
	InfoAuthors   []string `json:"info_authors"`
	Omitted       int      `json:"omitted,omitempty"`
}

// InspectCitationMetadata reads bounded catalog XMP Dublin Core declarations
// and trailer /Info /Author from PDF bytes without decoding page content.
func InspectCitationMetadata(ctx context.Context, data []byte) (meta CitationMetadata, err error) {
	defer func() {
		if e := recover(); e != nil {
			meta, err = CitationMetadata{}, fmt.Errorf("%w: %v", ErrMalformed, e)
		}
	}()
	r, src, err := open(ctx, data)
	if err != nil {
		return meta, err
	}
	meta = CitationMetadata{
		Version:       r.PDFVersion,
		XMPCreators:   []string{},
		XMPPublishers: []string{},
		XMPDates:      []string{},
		InfoAuthors:   []string{},
	}
	root := r.Trailer().Key("Root")
	if root.Kind() != pdf.Dict {
		return CitationMetadata{}, fmt.Errorf("%w: no document catalog", ErrMalformed)
	}
	if md := root.Key("Metadata"); md.Kind() == pdf.Stream {
		rc := md.Reader()
		xmpBytes, readErr := io.ReadAll(io.LimitReader(rc, maxPDFXMPBytes+1))
		_ = rc.Close()
		if readErr != nil {
			if ctx.Err() != nil {
				return CitationMetadata{}, ctx.Err()
			}
			if src.err != nil {
				return CitationMetadata{}, ErrBudget
			}
			return CitationMetadata{}, fmt.Errorf("%w: %v", ErrMalformed, readErr)
		}
		if len(xmpBytes) > maxPDFXMPBytes {
			return CitationMetadata{}, ErrBudget
		}
		if ctx.Err() != nil {
			return CitationMetadata{}, ctx.Err()
		}
		if src.err != nil {
			return CitationMetadata{}, ErrBudget
		}
		parsed, err := ParsePDFXMPMetadata(xmpBytes)
		if err != nil {
			return CitationMetadata{}, err
		}
		meta.XMPPresent = parsed.XMPPresent
		meta.XMPCreators = parsed.XMPCreators
		meta.XMPPublishers = parsed.XMPPublishers
		meta.XMPDates = parsed.XMPDates
		meta.Omitted += parsed.Omitted
	}

	if info := r.Trailer().Key("Info"); info.Kind() == pdf.Dict {
		if author := info.Key("Author"); author.Kind() == pdf.String {
			raw := author.Text()
			if clean, ok := sanitizePDFCitationValue(raw, maxPDFCitationValueBytes); ok {
				meta.InfoAuthors = append(meta.InfoAuthors, clean)
			} else if strings.TrimSpace(raw) != "" {
				meta.Omitted++
			}
		}
	}
	if err := ctx.Err(); err != nil {
		return CitationMetadata{}, err
	}
	if src.err != nil {
		return CitationMetadata{}, ErrBudget
	}
	return meta, nil
}

// ParsePDFXMPMetadata parses bounded Dublin Core creator, publisher, and date
// declarations from raw PDF XMP metadata XML bytes. File timestamps such as
// xmp:CreateDate and xmp:ModifyDate are ignored.
func ParsePDFXMPMetadata(xmp []byte) (CitationMetadata, error) {
	out := CitationMetadata{
		XMPCreators:   []string{},
		XMPPublishers: []string{},
		XMPDates:      []string{},
		InfoAuthors:   []string{},
	}
	if len(xmp) == 0 || len(xmp) > maxPDFXMPBytes {
		return out, fmt.Errorf("%w: XMP metadata size outside limits", ErrMalformed)
	}
	dec := xml.NewDecoder(bytes.NewReader(xmp))
	var stack []xml.Name
	elemCount := 0
	sawElement := false
	dcField := ""
	dcDepth := 0
	sawLI := false
	inLI := false
	liDepth := 0
	var directBuf, liBuf strings.Builder

	recordField := func(field, raw string) {
		val, ok := sanitizePDFCitationValue(raw, maxPDFCitationValueBytes)
		if !ok {
			if strings.TrimSpace(raw) != "" {
				out.Omitted++
			}
			return
		}
		switch field {
		case "creator":
			if len(out.XMPCreators) < maxPDFCitationCreators {
				out.XMPCreators = append(out.XMPCreators, val)
			} else {
				out.Omitted++
			}
		case "publisher":
			if len(out.XMPPublishers) < maxPDFCitationPublishers {
				out.XMPPublishers = append(out.XMPPublishers, val)
			} else {
				out.Omitted++
			}
		case "date":
			if len(out.XMPDates) < maxPDFCitationDates {
				out.XMPDates = append(out.XMPDates, val)
			} else {
				out.Omitted++
			}
		}
	}

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return CitationMetadata{}, fmt.Errorf("%w: invalid XMP XML", ErrMalformed)
		}
		switch t := tok.(type) {
		case xml.StartElement:
			elemCount++
			if elemCount > maxPDFXMPElements || len(stack) >= maxPDFXMPDepth {
				return CitationMetadata{}, ErrBudget
			}
			sawElement = true
			stack = append(stack, t.Name)
			// Shorthand dc:creator / dc:publisher / dc:date attributes on rdf:Description.
			if (t.Name.Space == rdfNamespace && t.Name.Local == "Description") || t.Name.Local == "Description" {
				for _, a := range t.Attr {
					if a.Name.Space == dcNamespace {
						switch a.Name.Local {
						case "creator", "publisher", "date":
							recordField(a.Name.Local, a.Value)
						}
					}
				}
			}
			switch {
			case dcField == "" && t.Name.Space == dcNamespace && (t.Name.Local == "creator" || t.Name.Local == "publisher" || t.Name.Local == "date"):
				dcField = t.Name.Local
				dcDepth = len(stack)
				sawLI = false
				directBuf.Reset()
			case dcField != "" && !inLI && len(stack) > dcDepth && t.Name.Local == "li" && (t.Name.Space == "" || t.Name.Space == rdfNamespace):
				inLI = true
				liDepth = len(stack)
				sawLI = true
				liBuf.Reset()
			}
		case xml.CharData:
			switch {
			case inLI && liBuf.Len() < maxPDFCitationValueBytes*4:
				liBuf.Write(t)
			case dcField != "" && !inLI && len(stack) == dcDepth && directBuf.Len() < maxPDFCitationValueBytes*4:
				directBuf.Write(t)
			}
		case xml.EndElement:
			if inLI && len(stack) == liDepth {
				recordField(dcField, liBuf.String())
				inLI = false
				liDepth = 0
				liBuf.Reset()
			}
			if dcField != "" && len(stack) == dcDepth {
				if !sawLI {
					recordField(dcField, directBuf.String())
				}
				dcField = ""
				dcDepth = 0
				sawLI = false
				directBuf.Reset()
			}
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if !sawElement {
		return CitationMetadata{}, fmt.Errorf("%w: empty XMP metadata XML", ErrMalformed)
	}
	out.XMPPresent = true
	return out, nil
}

func sanitizePDFCitationValue(raw string, maxBytes int) (string, bool) {
	if !utf8.ValidString(raw) {
		return "", false
	}
	for _, r := range raw {
		if r == 0 || (r < 0x20 && r != '\t' && r != '\n' && r != '\r') || r == 0x7f || (r >= 0x80 && r <= 0x9f) || unicode.Is(unicode.Cf, r) {
			return "", false
		}
	}
	collapsed := strings.Join(strings.Fields(raw), " ")
	if collapsed == "" || len(collapsed) > maxBytes {
		return "", false
	}
	return collapsed, true
}
