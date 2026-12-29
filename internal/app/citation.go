package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/pdftext"
	"github.com/blisspixel/nemalo/internal/textsafe"
)

// CSLName represents a CSL personal or literal name.
type CSLName struct {
	Literal string `json:"literal"`
}

// CSLDate represents a CSL date-parts value ([YYYY], [YYYY, MM], or [YYYY, MM, DD]).
type CSLDate struct {
	DateParts [][]int `json:"date-parts"`
}

// CSLItem is a narrow standard-field export. Nemalo's provenance and unknowns
// live in the sidecar, not arbitrary properties in CSL objects.
type CSLItem struct {
	ID         string    `json:"id"`
	Type       string    `json:"type"`
	Title      string    `json:"title,omitempty"`
	Author     []CSLName `json:"author,omitempty"`
	Editor     []CSLName `json:"editor,omitempty"`
	Translator []CSLName `json:"translator,omitempty"`
	Issued     *CSLDate  `json:"issued,omitempty"`
	Publisher  string    `json:"publisher,omitempty"`
	Language   string    `json:"language,omitempty"`
	ISBN       string    `json:"ISBN,omitempty"`
	DOI        string    `json:"DOI,omitempty"`
}

// CitationOptions configures optional verified package inspection for CitationWithOptions.
type CitationOptions struct {
	IncludePackage bool
}

type CitationField struct {
	Field         string   `json:"field"`
	Origin        string   `json:"origin"`
	Status        string   `json:"status"`
	Candidates    []string `json:"candidates"`
	BytesVerified bool     `json:"bytes_verified,omitempty"`
}

type CitationResult struct {
	SchemaVersion   int                                   `json:"schema_version"`
	Schema          string                                `json:"schema"`
	Status          string                                `json:"status"`
	PackageVerified bool                                  `json:"package_verified,omitempty"`
	PackageStatus   string                                `json:"package_status,omitempty"`
	Accessibility   *assessment.EPUBAccessibilityMetadata `json:"accessibility,omitempty"`
	CSLJSON         []CSLItem                             `json:"csl_json,omitempty"`
	Metadata        *library.HoldingMetadata              `json:"metadata,omitempty"`
	MetadataSHA256  string                                `json:"metadata_sha256,omitempty"`
	Fields          []CitationField                       `json:"fields,omitempty"`
	UnknownFields   []string                              `json:"unknown_fields,omitempty"`
	Limitations     []string                              `json:"limitations"`
}

// Citation exports only a selected committed holding's recorded declarations.
// It neither opens stored content/receipts nor probes a provider or decoder.
func (s Service) Citation(ctx context.Context, directory, asset string) (out CitationResult, err error) {
	return s.CitationWithOptions(ctx, directory, asset, CitationOptions{})
}

// CitationWithOptions exports recorded journal declarations and, when
// opts.IncludePackage is true for an EPUB or PDF holding, verifies stored
// bytes once to project declared creators, publication date, publisher, and
// (for EPUB) W3C EPUB Accessibility 1.1 metadata without modifying stored
// Metadata.ByteStatus or evidence references.
func (s Service) CitationWithOptions(ctx context.Context, directory, asset string, opts CitationOptions) (out CitationResult, err error) {
	limitations := []string{
		"Recorded declarations, not a fresh byte, registry, rights or safety check. Stored content and acquisition receipt paths are not opened.",
		"Only unambiguous recorded title, language and classified ISBN/DOI values are exported. Author, date, publisher, edition label and bibliographic type remain unknown; document is a generic export fallback.",
		"Private intake paths and transfer URLs are omitted. Recording byte identities are journal evidence, and narrator credits are not authorship.",
	}
	if opts.IncludePackage {
		limitations = []string{
			"Recorded holding metadata (byte_status remains not_revalidated) supplemented by verified EPUB OPF or PDF XMP/Info package declarations when held as an EPUB or PDF. Receipt paths are not opened and no network or scanner runs.",
			"Projected fields come strictly from declared OPF metadata (including EPUB Accessibility 1.1) or PDF catalog XMP and /Info Author metadata; PDF /CreationDate and /ModDate, audio formats, and narrator ID3 tags are never projected.",
			"Private intake paths and transfer URLs are omitted. Bibliographic type document is an explicit export fallback, and ambiguous authors, dates, or publishers stay in the sidecar.",
		}
	}
	out = CitationResult{SchemaVersion: 1, Schema: "nemalo-citation/1", Status: "unavailable", Limitations: limitations}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	defer func() {
		if err != nil {
			out.Status = "unavailable"
			out.PackageVerified, out.PackageStatus = false, ""
			out.Accessibility = nil
			out.CSLJSON, out.Metadata, out.Fields, out.UnknownFields = nil, nil, nil, nil
			out.MetadataSHA256 = ""
			switch {
			case ctx.Err() != nil:
				out.Status = "cancelled"
			case errors.Is(err, library.ErrMetadataBudget):
				out.Status = "budget_exceeded"
			}
		}
	}()
	if !opts.IncludePackage {
		err = library.WithHoldingMetadata(ctx, directory, asset, func(metadata library.HoldingMetadata) error {
			out.Metadata = &metadata
			var err error
			out.MetadataSHA256, err = canonicalDigest(metadata)
			if err != nil {
				return err
			}
			out.CSLJSON, out.Fields, out.UnknownFields = citationFields(metadata)
			out.Status = "declared_metadata"
			encoded, err := textsafe.MarshalJSON(out, false)
			if err != nil {
				return err
			}
			if len(encoded) > 1<<20 {
				return library.ErrMetadataBudget
			}
			return ctx.Err()
		})
		return out, err
	}

	metadata, assetBytes, err := library.VerifyManagedAsset(ctx, directory, asset)
	if err != nil {
		return out, err
	}
	out.Metadata = &metadata
	out.MetadataSHA256, err = canonicalDigest(metadata)
	if err != nil {
		return out, err
	}
	items, fields, unknown := citationFields(metadata)
	switch metadata.Format {
	case "epub":
		pkgMeta, err := assessment.InspectEPUBMetadata(ctx, bytes.NewReader(assetBytes), int64(len(assetBytes)))
		if err != nil {
			if errors.Is(err, assessment.ErrLimit) {
				return out, errors.Join(library.ErrMetadataBudget, err)
			}
			return out, err
		}
		out.PackageVerified = true
		out.PackageStatus = "verified_epub_package"
		out.Accessibility = pkgMeta.Accessibility
		applyPackageCitation(&items[0], &fields, &unknown, pkgMeta)
	case "pdf":
		pdfMeta, err := pdftext.InspectCitationMetadata(ctx, assetBytes)
		if errors.Is(err, pdftext.ErrBudget) {
			return out, errors.Join(library.ErrMetadataBudget, err)
		}
		if err != nil {
			return out, err
		}
		out.PackageVerified = true
		out.PackageStatus = "verified_pdf_package"
		applyPDFCitation(&items[0], &fields, &unknown, pdfMeta)
	default:
		out.PackageStatus = "unsupported_format"
	}
	out.CSLJSON, out.Fields, out.UnknownFields = items, fields, unknown
	out.Status = "declared_metadata"
	encoded, err := textsafe.MarshalJSON(out, false)
	if err != nil {
		return out, err
	}
	if len(encoded) > 1<<20 {
		return out, library.ErrMetadataBudget
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return out, ctxErr
	}
	return out, nil
}

func applyPackageCitation(item *CSLItem, fields *[]CitationField, unknown *[]string, pkg assessment.EPUBCitationMetadata) {
	// 1. Creators: explicit aut -> author, edt -> editor, trl -> translator;
	// role-less creators project as author only when no explicit aut role exists.
	var explicitAuthors, rolelessCreators, editors, translators []string
	var allCreators []string
	seenRoleless, seenAut, seenEdt, seenTrl := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, c := range pkg.Creators {
		allCreators = append(allCreators, c.Name)
		switch c.Role {
		case "aut":
			if !seenAut[c.Name] {
				seenAut[c.Name] = true
				explicitAuthors = append(explicitAuthors, c.Name)
			}
		case "edt":
			if !seenEdt[c.Name] {
				seenEdt[c.Name] = true
				editors = append(editors, c.Name)
			}
		case "trl":
			if !seenTrl[c.Name] {
				seenTrl[c.Name] = true
				translators = append(translators, c.Name)
			}
		case "":
			if !seenRoleless[c.Name] {
				seenRoleless[c.Name] = true
				rolelessCreators = append(rolelessCreators, c.Name)
			}
		}
	}
	authors := explicitAuthors
	authorOrigin := "package_declaration"
	if len(authors) == 0 && len(rolelessCreators) > 0 {
		authors = rolelessCreators
		authorOrigin = "package_declaration_roleless"
	}
	for _, name := range authors {
		item.Author = append(item.Author, CSLName{Literal: name})
	}
	for _, name := range editors {
		item.Editor = append(item.Editor, CSLName{Literal: name})
	}
	for _, name := range translators {
		item.Translator = append(item.Translator, CSLName{Literal: name})
	}
	if len(item.Author) > 0 {
		*fields = append(*fields, CitationField{
			Field: "author", Origin: authorOrigin, Status: "package_declaration", Candidates: authors, BytesVerified: true,
		})
		removeUnknown(unknown, "author")
	} else {
		status := "unknown"
		if len(allCreators) > 0 {
			status = "unprojected_role"
		}
		*fields = append(*fields, CitationField{
			Field: "author", Origin: "package_declaration", Status: status, Candidates: allCreators, BytesVerified: true,
		})
	}
	if len(editors) > 0 {
		*fields = append(*fields, CitationField{
			Field: "editor", Origin: "package_declaration", Status: "package_declaration", Candidates: editors, BytesVerified: true,
		})
	}
	if len(translators) > 0 {
		*fields = append(*fields, CitationField{
			Field: "translator", Origin: "package_declaration", Status: "package_declaration", Candidates: translators, BytesVerified: true,
		})
	}

	// 2. Issued date: prefer explicit opf:event="publication" when present;
	// otherwise un-evented dc:date (never modification or creation events).
	hasPublicationEvent := false
	for _, d := range pkg.Dates {
		if d.Event == "publication" {
			hasPublicationEvent = true
			break
		}
	}
	var dateCandidates []string
	for _, d := range pkg.Dates {
		if hasPublicationEvent {
			if d.Event != "publication" {
				continue
			}
		} else if d.Event != "" {
			continue
		}
		dateCandidates = append(dateCandidates, d.Value)
	}
	projectIssuedDates(item, fields, unknown, "package_declaration", dateCandidates)

	// 3. Publisher: project only a single unique non-empty dc:publisher.
	projectPublishers(item, fields, unknown, "package_declaration", pkg.Publishers)
	sort.Strings(*unknown)
}

func applyPDFCitation(item *CSLItem, fields *[]CitationField, unknown *[]string, meta pdftext.CitationMetadata) {
	xmpAuthors := uniqueNonEmptyStrings(meta.XMPCreators)
	infoAuthors := uniqueNonEmptyStrings(meta.InfoAuthors)
	switch {
	case len(xmpAuthors) > 0 && len(infoAuthors) > 0:
		if slices.Equal(xmpAuthors, infoAuthors) {
			for _, name := range xmpAuthors {
				item.Author = append(item.Author, CSLName{Literal: name})
			}
			*fields = append(*fields, CitationField{
				Field: "author", Origin: "pdf_xmp_and_info", Status: "package_declaration", Candidates: xmpAuthors, BytesVerified: true,
			})
			removeUnknown(unknown, "author")
		} else {
			combined := uniqueNonEmptyStrings(append(append([]string{}, xmpAuthors...), infoAuthors...))
			*fields = append(*fields, CitationField{
				Field: "author", Origin: "pdf_xmp_and_info", Status: "ambiguous", Candidates: combined, BytesVerified: true,
			})
		}
	case len(xmpAuthors) > 0:
		for _, name := range xmpAuthors {
			item.Author = append(item.Author, CSLName{Literal: name})
		}
		*fields = append(*fields, CitationField{
			Field: "author", Origin: "pdf_xmp", Status: "package_declaration", Candidates: xmpAuthors, BytesVerified: true,
		})
		removeUnknown(unknown, "author")
	case len(infoAuthors) > 0:
		for _, name := range infoAuthors {
			item.Author = append(item.Author, CSLName{Literal: name})
		}
		*fields = append(*fields, CitationField{
			Field: "author", Origin: "pdf_info", Status: "package_declaration", Candidates: infoAuthors, BytesVerified: true,
		})
		removeUnknown(unknown, "author")
	default:
		*fields = append(*fields, CitationField{
			Field: "author", Origin: "pdf_xmp_and_info", Status: "unknown", Candidates: []string{}, BytesVerified: true,
		})
	}
	// PDF /Info /CreationDate and /ModDate are file timestamps, never bibliographic dates.
	projectIssuedDates(item, fields, unknown, "pdf_xmp", meta.XMPDates)
	projectPublishers(item, fields, unknown, "pdf_xmp", meta.XMPPublishers)
	sort.Strings(*unknown)
}

func projectIssuedDates(item *CSLItem, fields *[]CitationField, unknown *[]string, origin string, dateCandidates []string) {
	var parsedDates [][]int
	var rawValid []string
	var unusableDates int
	seenValid := map[string]bool{}
	for _, raw := range dateCandidates {
		if parts, norm, ok := parseW3CDTFDateParts(raw); ok {
			if !seenValid[norm] {
				seenValid[norm] = true
				parsedDates = append(parsedDates, parts)
				rawValid = append(rawValid, norm)
			}
		} else {
			unusableDates++
		}
	}
	switch {
	case len(parsedDates) == 1 && unusableDates == 0:
		item.Issued = &CSLDate{DateParts: [][]int{parsedDates[0]}}
		*fields = append(*fields, CitationField{
			Field: "issued", Origin: origin, Status: "package_declaration", Candidates: rawValid, BytesVerified: true,
		})
		removeUnknown(unknown, "issued")
	case len(parsedDates) > 1 || (len(parsedDates) == 1 && unusableDates > 0):
		*fields = append(*fields, CitationField{
			Field: "issued", Origin: origin, Status: "ambiguous", Candidates: dateCandidates, BytesVerified: true,
		})
	case len(dateCandidates) > 0:
		*fields = append(*fields, CitationField{
			Field: "issued", Origin: origin, Status: "unusable", Candidates: dateCandidates, BytesVerified: true,
		})
	default:
		*fields = append(*fields, CitationField{
			Field: "issued", Origin: origin, Status: "unknown", Candidates: []string{}, BytesVerified: true,
		})
	}
}

func projectPublishers(item *CSLItem, fields *[]CitationField, unknown *[]string, origin string, publishers []string) {
	uniquePubs := uniqueNonEmptyStrings(publishers)
	switch len(uniquePubs) {
	case 1:
		item.Publisher = uniquePubs[0]
		*fields = append(*fields, CitationField{
			Field: "publisher", Origin: origin, Status: "package_declaration", Candidates: uniquePubs, BytesVerified: true,
		})
		removeUnknown(unknown, "publisher")
	case 0:
		*fields = append(*fields, CitationField{
			Field: "publisher", Origin: origin, Status: "unknown", Candidates: []string{}, BytesVerified: true,
		})
	default:
		*fields = append(*fields, CitationField{
			Field: "publisher", Origin: origin, Status: "ambiguous", Candidates: uniquePubs, BytesVerified: true,
		})
	}
}

func uniqueNonEmptyStrings(values []string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range values {
		if v != "" && !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

func removeUnknown(unknown *[]string, field string) {
	out := (*unknown)[:0]
	for _, u := range *unknown {
		if u != field {
			out = append(out, u)
		}
	}
	*unknown = out
}

// parseW3CDTFDateParts validates strict YYYY, YYYY-MM, or YYYY-MM-DD (or
// YYYY-MM-DDThh:mm:ss...) with real Gregorian calendar bounds.
func parseW3CDTFDateParts(raw string) ([]int, string, bool) {
	s := strings.TrimSpace(raw)
	if len(s) < 4 {
		return nil, "", false
	}
	// Validate optional W3C-DTF time suffix if present after YYYY-MM-DD.
	if len(s) > 10 && (s[10] == 'T' || s[10] == 't') {
		if !validW3CDTFTime(s[11:]) {
			return nil, "", false
		}
		s = s[:10]
	}
	switch len(s) {
	case 4:
		y, ok := parseDigits(s, 1000, 9999)
		if !ok {
			return nil, "", false
		}
		return []int{y}, s, true
	case 7:
		if s[4] != '-' {
			return nil, "", false
		}
		y, ok1 := parseDigits(s[:4], 1000, 9999)
		m, ok2 := parseDigits(s[5:7], 1, 12)
		if !ok1 || !ok2 {
			return nil, "", false
		}
		return []int{y, m}, s, true
	case 10:
		if s[4] != '-' || s[7] != '-' {
			return nil, "", false
		}
		y, ok1 := parseDigits(s[:4], 1000, 9999)
		m, ok2 := parseDigits(s[5:7], 1, 12)
		d, ok3 := parseDigits(s[8:10], 1, 31)
		if !ok1 || !ok2 || !ok3 {
			return nil, "", false
		}
		t := time.Date(y, time.Month(m), d, 0, 0, 0, 0, time.UTC)
		if t.Year() != y || int(t.Month()) != m || t.Day() != d {
			return nil, "", false
		}
		return []int{y, m, d}, s, true
	default:
		return nil, "", false
	}
}

func validW3CDTFTime(t string) bool {
	if len(t) < 5 || t[2] != ':' {
		return false
	}
	if _, ok := parseDigits(t[:2], 0, 23); !ok {
		return false
	}
	if _, ok := parseDigits(t[3:5], 0, 59); !ok {
		return false
	}
	rest := t[5:]
	if len(rest) > 0 && rest[0] == ':' {
		if len(rest) < 3 {
			return false
		}
		if _, ok := parseDigits(rest[1:3], 0, 60); !ok {
			return false
		}
		rest = rest[3:]
		if len(rest) > 0 && rest[0] == '.' {
			rest = rest[1:]
			digits := 0
			for digits < len(rest) && rest[digits] >= '0' && rest[digits] <= '9' {
				digits++
			}
			if digits == 0 {
				return false
			}
			rest = rest[digits:]
		}
	}
	if rest == "" || rest == "Z" || rest == "z" {
		return true
	}
	if len(rest) == 6 && (rest[0] == '+' || rest[0] == '-') && rest[3] == ':' {
		_, okH := parseDigits(rest[1:3], 0, 23)
		_, okM := parseDigits(rest[4:6], 0, 59)
		return okH && okM
	}
	return false
}

func parseDigits(s string, minVal, maxVal int) (int, bool) {
	for i := 0; i < len(s); i++ {
		if s[i] < '0' || s[i] > '9' {
			return 0, false
		}
	}
	v, err := strconv.Atoi(s)
	if err != nil || v < minVal || v > maxVal {
		return 0, false
	}
	return v, true
}

// canonicalDigest preserves JSON numbers and recursively orders object keys.
// This is the versioned Nemalo encoding, not an external JSON signature format.
func canonicalDigest(value any) (string, error) {
	encoded, err := json.Marshal(value)
	if err != nil {
		return "", err
	}
	var normalized any
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.UseNumber()
	if err := decoder.Decode(&normalized); err != nil {
		return "", err
	}
	encoded, err = json.Marshal(normalized)
	if err != nil {
		return "", err
	}
	hash := sha256.Sum256(encoded)
	return hex.EncodeToString(hash[:]), nil
}

func citationFields(metadata library.HoldingMetadata) ([]CSLItem, []CitationField, []string) {
	item := CSLItem{ID: metadata.AssetID, Type: "document"}
	unknown := []string{"author", "issued", "publisher", "edition", "type", "URL"}
	fields := []CitationField{{Field: "type", Origin: "export_fallback", Status: "bibliographic_type_unknown", Candidates: []string{"document"}}}
	selectField := func(field, origin string, candidates []string) string {
		unique := []string{}
		seen := map[string]bool{}
		for _, value := range candidates {
			if value != "" && !seen[value] {
				seen[value] = true
				unique = append(unique, value)
			}
		}
		status, selected := "unknown", ""
		if len(unique) == 1 {
			status, selected = "recorded_declaration", unique[0]
		} else {
			unknown = append(unknown, field)
			if len(unique) > 1 {
				status = "ambiguous"
			}
		}
		fields = append(fields, CitationField{Field: field, Origin: origin, Status: status, Candidates: unique})
		return selected
	}
	item.Title = selectField("title", "holding_titles", metadata.Titles)
	item.Language = selectField("language", "holding_languages", metadata.Languages)
	identities := append([]library.Identity{}, metadata.Identities...)
	for _, source := range metadata.Sources {
		identities = append(identities, source.Identities...)
	}
	var isbn, doi []string
	for _, identity := range identities {
		if value, ok := strings.CutPrefix(identity.ID, "isbn:"); ok && identity.Role == "edition" {
			isbn = append(isbn, value)
		}
		if value, ok := strings.CutPrefix(identity.ID, "doi:"); ok && identity.Role == "publication_version" {
			doi = append(doi, value)
		}
	}
	item.ISBN = selectField("ISBN", "classified_recorded_identifiers", isbn)
	item.DOI = selectField("DOI", "classified_recorded_identifiers", doi)
	sort.Strings(unknown)
	return []CSLItem{item}, fields, unknown
}
