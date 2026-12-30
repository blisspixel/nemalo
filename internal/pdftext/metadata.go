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
	}

	if info := r.Trailer().Key("Info"); info.Kind() == pdf.Dict {
		if author := info.Key("Author"); author.Kind() == pdf.String {
			if err := appendCitationValue(&meta.InfoAuthors, 1, author.Text()); err != nil {
				return CitationMetadata{}, err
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
	dec := xml.NewDecoder(bytes.NewReader(bytes.TrimPrefix(xmp, []byte("\xef\xbb\xbf"))))
	var stack []xml.Name
	var text strings.Builder
	var field string
	var elements, fieldDepth int
	var list bool
	var subject string
	var haveSubject bool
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
			if len(stack) == 0 && elements != 0 {
				return CitationMetadata{}, fmt.Errorf("%w: multiple XMP roots", ErrMalformed)
			}
			elements++
			if elements > maxPDFXMPElements || len(stack) >= maxPDFXMPDepth {
				return CitationMetadata{}, ErrBudget
			}
			stack = append(stack, t.Name)
			// Match expanded names. A nested resource's creator does not
			// describe the PDF itself, even with the Dublin Core namespace.
			description := documentDescription(stack)
			if description {
				// Split descriptions may share one document subject. Never
				// combine the book's credits with those of another resource.
				current, err := xmpSubject(t.Attr)
				if err != nil {
					return CitationMetadata{}, err
				}
				if haveSubject && current != subject {
					return CitationMetadata{}, fmt.Errorf("%w: multiple XMP subjects", ErrMalformed)
				}
				subject, haveSubject = current, true
			}
			if field != "" {
				switch len(stack) - fieldDepth {
				case 1:
					container := t.Name.Space == rdfNamespace && (t.Name.Local == "Seq" || t.Name.Local == "Bag" || t.Name.Local == "Alt")
					if list || !container || strings.TrimSpace(text.String()) != "" {
						return CitationMetadata{}, fmt.Errorf("%w: expected one XMP citation list", ErrMalformed)
					}
					text.Reset()
					list = true
				case 2:
					if t.Name.Space != rdfNamespace || t.Name.Local != "li" {
						return CitationMetadata{}, fmt.Errorf("%w: expected an RDF list item", ErrMalformed)
					}
				default:
					return CitationMetadata{}, fmt.Errorf("%w: nested XMP citation item", ErrMalformed)
				}
			} else if documentDescription(stack[:len(stack)-1]) && citationProperty(t.Name) {
				field, fieldDepth = t.Name.Local, len(stack)
			}
			seen := make(map[xml.Name]bool, len(t.Attr))
			for _, a := range t.Attr {
				if seen[a.Name] {
					return CitationMetadata{}, fmt.Errorf("%w: duplicate XMP attribute", ErrMalformed)
				}
				seen[a.Name] = true
				if field != "" && a.Name.Space == rdfNamespace {
					switch a.Name.Local {
					case "resource", "nodeID", "parseType":
						return CitationMetadata{}, fmt.Errorf("%w: unsupported XMP citation resource", ErrMalformed)
					}
				}
				if description && citationProperty(a.Name) {
					if err := out.recordXMP(a.Name.Local, a.Value); err != nil {
						return CitationMetadata{}, err
					}
				}
			}
		case xml.CharData:
			switch {
			case len(stack) == 0:
				if len(bytes.TrimSpace(t)) > 0 {
					return CitationMetadata{}, fmt.Errorf("%w: text outside XMP root", ErrMalformed)
				}
			case field != "" && list && len(stack) < fieldDepth+2:
				if len(bytes.TrimSpace(t)) > 0 {
					return CitationMetadata{}, fmt.Errorf("%w: unexpected text around XMP list items", ErrMalformed)
				}
			case field != "":
				// The entire packet is bounded. Validate the complete value,
				// including suffixes following comments or CDATA boundaries.
				text.Write(t)
			}
		case xml.EndElement:
			if field != "" {
				if !list || len(stack) == fieldDepth+2 {
					if err := out.recordXMP(field, text.String()); err != nil {
						return CitationMetadata{}, err
					}
					text.Reset()
				}
				if len(stack) == fieldDepth {
					field, list = "", false
				}
			}
			stack = stack[:len(stack)-1]
		}
	}
	if elements == 0 {
		return CitationMetadata{}, fmt.Errorf("%w: empty XMP metadata XML", ErrMalformed)
	}
	out.XMPPresent = true
	return out, nil
}

// An omitted rdf:about retains the existing empty document subject.
// Compare named subjects literally, without resolving or fetching URIs.
func xmpSubject(attrs []xml.Attr) (string, error) {
	var subject string
	for _, a := range attrs {
		if a.Name.Space == "http://www.w3.org/XML/1998/namespace" && a.Name.Local == "base" {
			return "", fmt.Errorf("%w: unsupported XMP subject base", ErrMalformed)
		}
		if a.Name.Space != rdfNamespace {
			continue
		}
		switch a.Name.Local {
		case "about":
			subject = a.Value
		case "ID", "nodeID", "resource", "parseType":
			return "", fmt.Errorf("%w: unsupported XMP subject selector", ErrMalformed)
		}
	}
	return subject, nil
}

// documentDescription accepts bare RDF and XMP-wrapped RDF packets.
func documentDescription(path []xml.Name) bool {
	if len(path) == 3 && path[0].Space == "adobe:ns:meta/" && (path[0].Local == "xmpmeta" || path[0].Local == "xapmeta") {
		path = path[1:]
	}
	return len(path) == 2 && path[0].Space == rdfNamespace && path[0].Local == "RDF" &&
		path[1].Space == rdfNamespace && path[1].Local == "Description"
}

func citationProperty(name xml.Name) bool {
	return name.Space == dcNamespace && (name.Local == "creator" || name.Local == "publisher" || name.Local == "date")
}

func (m *CitationMetadata) recordXMP(field, raw string) error {
	switch field {
	case "creator":
		return appendCitationValue(&m.XMPCreators, maxPDFCitationCreators, raw)
	case "publisher":
		return appendCitationValue(&m.XMPPublishers, maxPDFCitationPublishers, raw)
	case "date":
		return appendCitationValue(&m.XMPDates, maxPDFCitationDates, raw)
	}
	return ErrMalformed
}

// Dropping one declaration could make a conflict appear unambiguous.
func appendCitationValue(dst *[]string, limit int, raw string) error {
	if !utf8.ValidString(raw) {
		return ErrMalformed
	}
	for _, r := range raw {
		if (unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r') || unicode.Is(unicode.Cf, r) {
			return fmt.Errorf("%w: invalid PDF citation character", ErrMalformed)
		}
	}
	value := strings.Join(strings.Fields(raw), " ")
	if value == "" {
		return nil
	}
	if len(value) > maxPDFCitationValueBytes || len(*dst) >= limit {
		return ErrBudget
	}
	*dst = append(*dst, value)
	return nil
}
