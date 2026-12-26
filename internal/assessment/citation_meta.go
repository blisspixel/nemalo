package assessment

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	maxCitationCreators         = 64
	maxCitationDates            = 32
	maxCitationPublishers       = 16
	maxCitationValueBytes       = 500
	maxCitationXMLElems         = 2048
	maxAccessibilityConformsTo  = 16
	maxAccessibilityModes       = 16
	maxAccessibilitySufficient  = 16
	maxAccessibilityFeatures    = 32
	maxAccessibilityHazards     = 16
	maxAccessibilityCertifiedBy = 16
	opfNamespace                = "http://www.idpf.org/2007/opf"
)

// EPUBCreator is a single package dc:creator declaration and its normalized MARC
// relator role (such as "aut", "edt", or "trl") when explicitly declared.
type EPUBCreator struct {
	Name string `json:"name"`
	Role string `json:"role,omitempty"`
}

// EPUBDate is a single package dc:date declaration and optional opf:event.
type EPUBDate struct {
	Value string `json:"value"`
	Event string `json:"event,omitempty"`
}

// EPUBAccessibilityMetadata holds bounded declared W3C EPUB Accessibility 1.1
// package metadata without inferring or certifying conformance.
type EPUBAccessibilityMetadata struct {
	ConformsTo            []string `json:"conforms_to,omitempty"`
	AccessModes           []string `json:"access_modes,omitempty"`
	AccessModesSufficient []string `json:"access_modes_sufficient,omitempty"`
	Features              []string `json:"features,omitempty"`
	Hazards               []string `json:"hazards,omitempty"`
	Summary               string   `json:"summary,omitempty"`
	CertifiedBy           []string `json:"certified_by,omitempty"`
}

// Empty reports whether no accessibility declarations were found.
func (a EPUBAccessibilityMetadata) Empty() bool {
	return len(a.ConformsTo) == 0 &&
		len(a.AccessModes) == 0 &&
		len(a.AccessModesSufficient) == 0 &&
		len(a.Features) == 0 &&
		len(a.Hazards) == 0 &&
		a.Summary == "" &&
		len(a.CertifiedBy) == 0
}

// EPUBCitationMetadata holds bounded untrusted bibliographic and accessibility
// declarations read directly from an EPUB OPF package document.
type EPUBCitationMetadata struct {
	PackageVersion string                     `json:"package_version,omitempty"`
	Creators       []EPUBCreator              `json:"creators"`
	Dates          []EPUBDate                 `json:"dates"`
	Publishers     []string                   `json:"publishers"`
	Accessibility  *EPUBAccessibilityMetadata `json:"accessibility,omitempty"`
	Omitted        int                        `json:"omitted,omitempty"`
}

// InspectEPUBMetadata reads declared dc:creator, dc:date, and dc:publisher
// entries from a bounded EPUB container without reading content documents or
// rendering markup.
func InspectEPUBMetadata(ctx context.Context, r io.ReaderAt, size int64) (EPUBCitationMetadata, error) {
	var out EPUBCitationMetadata
	if size < 1 || size > MaxParsedBytes {
		return out, errors.Join(ErrLimit, errors.New("EPUB file size outside limits"))
	}
	z, err := OpenZIP(ctx, r, size, 2<<20, 64<<20, 10000)
	if err != nil {
		return out, err
	}
	if len(z.File) == 0 || len(z.File) > 10000 {
		return out, errors.Join(ErrLimit, errors.New("EPUB member count outside limits"))
	}
	if err := compressedLayout(z.File, size); err != nil {
		return out, err
	}
	files := make(map[string]*zip.File, len(z.File))
	for _, f := range z.File {
		if err := ctx.Err(); err != nil {
			return out, err
		}
		name := strings.TrimSuffix(f.Name, "/")
		if !fs.ValidPath(name) || strings.ContainsAny(name, "\\:\x00") || f.Mode()&fs.ModeSymlink != 0 || (!f.FileInfo().IsDir() && !f.Mode().IsRegular()) || files[f.Name] != nil {
			return out, fmt.Errorf("unsafe or duplicate EPUB member %q", f.Name)
		}
		if f.Flags&0x1 != 0 {
			return out, fmt.Errorf("encrypted EPUB ZIP member %q", f.Name)
		}
		files[f.Name] = f
	}
	mt, err := member(files, "mimetype", 128)
	if err != nil || string(mt) != "application/epub+zip" || z.File[0].Name != "mimetype" || z.File[0].Method != zip.Store {
		return out, errors.New("invalid EPUB mimetype placement, compression, or value")
	}
	container, err := member(files, "META-INF/container.xml", 1<<20)
	if err != nil {
		return out, err
	}
	var doc struct {
		XMLName xml.Name `xml:"urn:oasis:names:tc:opendocument:xmlns:container container"`
		Roots   []struct {
			Path  string `xml:"full-path,attr"`
			Media string `xml:"media-type,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if err := xml.Unmarshal(container, &doc); err != nil || len(doc.Roots) == 0 || len(doc.Roots) > 8 {
		return out, errors.New("invalid EPUB container document")
	}
	out = EPUBCitationMetadata{
		Creators:   []EPUBCreator{},
		Dates:      []EPUBDate{},
		Publishers: []string{},
	}
	for _, entry := range doc.Roots {
		if err := ctx.Err(); err != nil {
			return EPUBCitationMetadata{}, err
		}
		if !fs.ValidPath(entry.Path) || strings.ContainsAny(entry.Path, "\\:") || entry.Media != "application/oebps-package+xml" {
			return EPUBCitationMetadata{}, errors.New("invalid EPUB package path or media type")
		}
		data, err := member(files, entry.Path, 2<<20)
		if err != nil {
			return EPUBCitationMetadata{}, err
		}
		parsed, err := ParseEPUBCitationMetadata(data)
		if err != nil {
			return EPUBCitationMetadata{}, err
		}
		if out.PackageVersion == "" {
			out.PackageVersion = parsed.PackageVersion
		}
		for _, c := range parsed.Creators {
			if len(out.Creators) < maxCitationCreators {
				out.Creators = append(out.Creators, c)
			} else {
				out.Omitted++
			}
		}
		for _, d := range parsed.Dates {
			if len(out.Dates) < maxCitationDates {
				out.Dates = append(out.Dates, d)
			} else {
				out.Omitted++
			}
		}
		for _, p := range parsed.Publishers {
			if len(out.Publishers) < maxCitationPublishers {
				out.Publishers = append(out.Publishers, p)
			} else {
				out.Omitted++
			}
		}
		mergeEPUBAccessibility(&out.Accessibility, parsed.Accessibility, &out.Omitted)
		out.Omitted += parsed.Omitted
	}
	return out, nil
}

// ParseEPUBCitationMetadata parses bounded dc:creator (including opf:role and
// EPUB 3 refines role metadata), dc:date (including opf:event), dc:publisher,
// and W3C EPUB Accessibility 1.1 metadata from raw OPF XML bytes.
func ParseEPUBCitationMetadata(opf []byte) (EPUBCitationMetadata, error) {
	out := EPUBCitationMetadata{
		Creators:   []EPUBCreator{},
		Dates:      []EPUBDate{},
		Publishers: []string{},
	}
	if len(opf) == 0 || len(opf) > 2<<20 {
		return out, errors.New("OPF package size outside limits")
	}
	dec := xml.NewDecoder(bytes.NewReader(opf))
	type rawCreator struct {
		id   string
		name string
		role string
	}
	var creators []rawCreator
	refineRoles := map[string]string{}
	conflictRoles := map[string]bool{}
	var a11y EPUBAccessibilityMetadata
	var stack []string
	var activeTag string
	var activeID string
	var activeRole string
	var activeEvent string
	var activeRefines string
	var activeProp string
	var activeScheme string
	var activeRel string
	var activeHref string
	var textBuf strings.Builder
	sawPackage := false
	elemCount := 0

	for {
		tok, err := dec.Token()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return EPUBCitationMetadata{}, errors.New("invalid OPF XML")
		}
		switch t := tok.(type) {
		case xml.StartElement:
			elemCount++
			if elemCount > maxCitationXMLElems || len(stack) >= 64 {
				return EPUBCitationMetadata{}, errors.Join(ErrLimit, errors.New("OPF XML exceeds element or depth budget"))
			}
			local := t.Name.Local
			if len(stack) == 0 {
				if local != "package" || (t.Name.Space != "" && t.Name.Space != opfNamespace) {
					return EPUBCitationMetadata{}, errors.New("invalid OPF package root element")
				}
				sawPackage = true
				for _, a := range t.Attr {
					if a.Name.Local == "version" && a.Name.Space == "" {
						if clean, ok := sanitizeCitationToken(a.Value, 32); ok {
							out.PackageVersion = clean
						}
					}
				}
			}
			stack = append(stack, local)
			if len(stack) == 3 && stack[1] == "metadata" {
				activeTag = local
				activeID, activeRole, activeEvent, activeRefines, activeProp, activeScheme, activeRel, activeHref = "", "", "", "", "", "", "", ""
				textBuf.Reset()
				for _, a := range t.Attr {
					switch a.Name.Local {
					case "id":
						if a.Name.Space == "" {
							activeID, _ = sanitizeCitationToken(a.Value, 200)
						}
					case "role":
						if a.Name.Space == "" || a.Name.Space == opfNamespace {
							activeRole, _ = sanitizeCitationToken(a.Value, 64)
						}
					case "event":
						if a.Name.Space == "" || a.Name.Space == opfNamespace {
							activeEvent, _ = sanitizeCitationToken(a.Value, 64)
						}
					case "refines":
						if a.Name.Space == "" {
							activeRefines, _ = sanitizeCitationToken(a.Value, 200)
						}
					case "property":
						if a.Name.Space == "" {
							activeProp, _ = sanitizeCitationToken(a.Value, 128)
						}
					case "scheme":
						if a.Name.Space == "" {
							activeScheme, _ = sanitizeCitationToken(a.Value, 128)
						}
					case "rel":
						if a.Name.Space == "" {
							activeRel, _ = sanitizeCitationValue(a.Value, 256)
						}
					case "href":
						if a.Name.Space == "" {
							activeHref = a.Value
						}
					}
				}
			}
		case xml.CharData:
			if activeTag != "" && textBuf.Len() < maxCitationValueBytes*4 {
				textBuf.Write(t)
			}
		case xml.EndElement:
			if len(stack) == 3 && stack[1] == "metadata" && activeTag == t.Name.Local {
				val, ok := sanitizeCitationValue(textBuf.String(), maxCitationValueBytes)
				switch activeTag {
				case "creator":
					if ok {
						if len(creators) < maxCitationCreators {
							creators = append(creators, rawCreator{
								id:   activeID,
								name: val,
								role: strings.ToLower(activeRole),
							})
						} else {
							out.Omitted++
						}
					} else if strings.TrimSpace(textBuf.String()) != "" {
						out.Omitted++
					}
				case "date":
					if ok {
						if len(out.Dates) < maxCitationDates {
							out.Dates = append(out.Dates, EPUBDate{
								Value: val,
								Event: strings.ToLower(activeEvent),
							})
						} else {
							out.Omitted++
						}
					} else if strings.TrimSpace(textBuf.String()) != "" {
						out.Omitted++
					}
				case "publisher":
					if ok {
						if len(out.Publishers) < maxCitationPublishers {
							out.Publishers = append(out.Publishers, val)
						} else {
							out.Omitted++
						}
					} else if strings.TrimSpace(textBuf.String()) != "" {
						out.Omitted++
					}
				case "meta":
					switch {
					case activeProp == "role" && strings.HasPrefix(activeRefines, "#") && (activeScheme == "" || strings.EqualFold(activeScheme, "marc:relators")):
						if ok {
							targetID := activeRefines[1:]
							role := strings.ToLower(val)
							if targetID != "" && role != "" {
								if prev, exists := refineRoles[targetID]; exists && prev != role {
									conflictRoles[targetID] = true
								} else {
									refineRoles[targetID] = role
								}
							}
						}
					case activeRefines == "":
						applyEPUBAccessibilityMeta(&a11y, activeProp, val, ok, textBuf.String(), &out.Omitted)
					}
				case "link":
					if activeRefines == "" && hasRelToken(activeRel, "dcterms:conformsTo") {
						if hrefVal, hrefOK := sanitizeCitationValue(activeHref, maxCitationValueBytes); hrefOK {
							appendUniqueBounded(&a11y.ConformsTo, hrefVal, maxAccessibilityConformsTo, &out.Omitted)
						} else if strings.TrimSpace(activeHref) != "" {
							out.Omitted++
						}
					}
				}
				activeTag = ""
				textBuf.Reset()
			}
			if len(stack) > 0 {
				stack = stack[:len(stack)-1]
			}
		}
	}
	if !sawPackage {
		return EPUBCitationMetadata{}, errors.New("OPF package root missing")
	}
	for _, c := range creators {
		role := c.role
		if c.id != "" {
			if conflictRoles[c.id] {
				role = "conflicting"
			} else if refRole, ok := refineRoles[c.id]; ok {
				if role != "" && role != refRole {
					role = "conflicting"
				} else {
					role = refRole
				}
			}
		}
		out.Creators = append(out.Creators, EPUBCreator{Name: c.name, Role: role})
	}
	if !a11y.Empty() {
		out.Accessibility = &a11y
	}
	return out, nil
}

func hasRelToken(rel, target string) bool {
	for _, tok := range strings.Fields(rel) {
		if strings.EqualFold(tok, target) {
			return true
		}
	}
	return false
}

func applyEPUBAccessibilityMeta(a *EPUBAccessibilityMetadata, prop, val string, ok bool, raw string, omitted *int) {
	var target *[]string
	var maxItems int
	switch prop {
	case "dcterms:conformsTo":
		target, maxItems = &a.ConformsTo, maxAccessibilityConformsTo
	case "schema:accessMode":
		target, maxItems = &a.AccessModes, maxAccessibilityModes
	case "schema:accessModeSufficient":
		target, maxItems = &a.AccessModesSufficient, maxAccessibilitySufficient
	case "schema:accessibilityFeature":
		target, maxItems = &a.Features, maxAccessibilityFeatures
	case "schema:accessibilityHazard":
		target, maxItems = &a.Hazards, maxAccessibilityHazards
	case "schema:accessibilitySummary":
		if !ok {
			if strings.TrimSpace(raw) != "" {
				*omitted++
			}
			return
		}
		if a.Summary == "" {
			a.Summary = val
		} else {
			*omitted++
		}
		return
	case "a11y:certifiedBy":
		target, maxItems = &a.CertifiedBy, maxAccessibilityCertifiedBy
	default:
		return
	}
	if !ok {
		if strings.TrimSpace(raw) != "" {
			*omitted++
		}
		return
	}
	appendUniqueBounded(target, val, maxItems, omitted)
}

func appendUniqueBounded(dst *[]string, val string, maxItems int, omitted *int) {
	if slices.Contains(*dst, val) {
		return
	}
	if len(*dst) < maxItems {
		*dst = append(*dst, val)
		return
	}
	*omitted++
}

func mergeEPUBAccessibility(dst **EPUBAccessibilityMetadata, src *EPUBAccessibilityMetadata, omitted *int) {
	if src == nil || src.Empty() {
		return
	}
	if *dst == nil {
		*dst = &EPUBAccessibilityMetadata{}
	}
	a := *dst
	for _, v := range src.ConformsTo {
		appendUniqueBounded(&a.ConformsTo, v, maxAccessibilityConformsTo, omitted)
	}
	for _, v := range src.AccessModes {
		appendUniqueBounded(&a.AccessModes, v, maxAccessibilityModes, omitted)
	}
	for _, v := range src.AccessModesSufficient {
		appendUniqueBounded(&a.AccessModesSufficient, v, maxAccessibilitySufficient, omitted)
	}
	for _, v := range src.Features {
		appendUniqueBounded(&a.Features, v, maxAccessibilityFeatures, omitted)
	}
	for _, v := range src.Hazards {
		appendUniqueBounded(&a.Hazards, v, maxAccessibilityHazards, omitted)
	}
	if src.Summary != "" {
		if a.Summary == "" {
			a.Summary = src.Summary
		} else {
			*omitted++
		}
	}
	for _, v := range src.CertifiedBy {
		appendUniqueBounded(&a.CertifiedBy, v, maxAccessibilityCertifiedBy, omitted)
	}
}

func sanitizeCitationToken(raw string, maxBytes int) (string, bool) {
	s := strings.TrimSpace(raw)
	if s == "" || len(s) > maxBytes || !utf8.ValidString(s) {
		return "", false
	}
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) || unicode.Is(unicode.Cf, r) {
			return "", false
		}
	}
	return s, true
}

func sanitizeCitationValue(raw string, maxBytes int) (string, bool) {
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
