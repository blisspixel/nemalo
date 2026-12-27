package content

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/assessment"
	"golang.org/x/net/html"
)

var errResourceReference = errors.New("resource reference does not match parent/member identity")

func localReference(member, reference string) (string, string, string) {
	u, err := url.Parse(reference)
	if err != nil {
		return "", "", "invalid_reference"
	}
	if u.Scheme != "" || u.Host != "" || u.User != nil || strings.HasPrefix(reference, "//") {
		return "", "", "external_not_fetched"
	}
	if u.RawQuery != "" || strings.HasPrefix(u.Path, "/") || strings.ContainsAny(u.Path, "\\:\x00") {
		return "", "", "invalid_reference"
	}
	name := member
	if u.Path != "" {
		name = path.Join(path.Dir(member), u.Path)
	}
	if !fs.ValidPath(name) {
		return "", "", "invalid_reference"
	}
	return name, u.Fragment, "local"
}

func resolveImages(d *document, members map[string]assessment.EPUBMember) {
	for i := range d.parts {
		image := d.parts[i].Image
		if image == nil {
			continue
		}
		name, fragment, status := localReference(d.unit.Member, image.Source)
		image.Status = status
		if image.Source == "" || fragment != "" {
			image.Status = "unsupported_resource_reference"
			continue
		}
		if status != "local" {
			continue
		}
		m, ok := members[name]
		if !ok {
			image.Status = "missing_member"
			continue
		}
		if !strings.HasPrefix(m.Media, "image/") {
			image.Status = "unsupported_resource_type"
			continue
		}
		if m.Bytes > 8<<20 {
			image.Status = "resource_budget_exceeded"
			continue
		}
		// Bound the member identity before hashing the representation. Issued
		// references must fit the same request budget on every round trip.
		if !referenceFits(d.parts[i].ID, name, m.SHA256) {
			image.Status = "reference_budget_exceeded"
			continue
		}
		image.Status, image.Member, image.SHA256, image.Bytes = "local_resource", name, m.SHA256, int(m.Bytes)
	}
}

func getStructured(ctx context.Context, req Request, result Result) (Result, error) {
	result.Extractor, result.Representation = structuredExtractor, req.Representation
	result.Limitations[0] = "Source-bound extraction or original member bytes, not rendered layout, a summary, or proof of reading."
	var c cursor
	var err error
	if req.Cursor != "" {
		c, err = parseCursor(req.Cursor)
		if err != nil {
			result.Status = "invalid_request"
			return result, err
		}
		if c.AssetID != req.AssetID || c.Extractor != structuredExtractor || c.Representation != req.Representation {
			result.Status = "stale_reference"
			return result, errors.New("reference belongs to another asset or representation")
		}
		req.Unit, req.Offset, req.Part = c.Unit, c.Offset, c.Part
		applyCursorOptions(&req, c)
	}
	if req.Resource && (req.Cursor == "" || c.Member == "") {
		result.Status = "invalid_request"
		return result, errors.New("resource read requires an issued local-resource cursor")
	}
	if !req.Resource && c.Member != "" {
		result.Status = "invalid_request"
		return result, errors.New("resource references require content resource")
	}
	data, err := resolveSource(ctx, req, &result)
	if err != nil {
		return result, err
	}
	if !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		result.Status = "unsupported_extraction"
		return result, errUnsupported
	}
	documents, resource, skippedSpine, err := loadDocuments(ctx, req, c, data, false)
	if err != nil {
		result.Status = documentStatus(ctx, err)
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return result, err
	}
	result.Limitations = appendUniqueLimitation(result.Limitations, missingSpineLimitation(skippedSpine))
	if err = resolveLinks(ctx, documents); err != nil {
		result.Status = "cancelled"
		return result, err
	}
	units, texts, parts := []Unit{}, []string{}, [][]Part{}
	for _, d := range documents {
		units = append(units, d.unit)
		texts = append(texts, d.text)
		parts = append(parts, d.parts)
	}
	encoded, err := json.Marshal(struct {
		Extractor    string
		Units        []Unit
		Texts        []string
		Parts        [][]Part
		SkippedSpine int `json:"SkippedSpine,omitempty"`
	}{structuredExtractor, units, texts, parts, skippedSpine})
	if err != nil {
		return result, err
	}
	if len(encoded) > 32<<20 {
		result.Status = "budget_exceeded"
		return result, errBudget
	}
	hash := sha256.Sum256(encoded)
	result.RepresentationID = "sha256:" + hex.EncodeToString(hash[:])
	result.Units = units
	if req.Cursor != "" && c.RepresentationID != result.RepresentationID {
		result.Status = "stale_reference"
		return result, errors.New("source representation changed")
	}
	bindReferences(documents, req.AssetID, result.RepresentationID)
	if req.UnitsOnly {
		result.Status = "units_available"
		return finishStructured(ctx, result)
	}
	if req.Unit >= len(documents) {
		result.Status = "invalid_request"
		return result, errors.New("reading-order unit is outside source")
	}
	d := documents[req.Unit]
	if req.Resource {
		return readStructuredResource(ctx, req, result, c, d, resource)
	}
	return readStructuredRange(ctx, req, result, d)
}

var errAccessRestricted = errors.New("container access restrictions require review")

func missingSpineLimitation(skipped int) string {
	switch {
	case skipped <= 0:
		return ""
	case skipped == 1:
		return "1 spine entry had no manifest item and was skipped; reading order text may be incomplete."
	default:
		return fmt.Sprintf("%d spine entries had no manifest item and was skipped; reading order text may be incomplete.", skipped)
	}
}

func appendUniqueLimitation(limitations []string, note string) []string {
	if note == "" || slices.Contains(limitations, note) {
		return limitations
	}
	return append(limitations, note)
}

// loadDocuments runs the shared structured extractor over every reading-order
// document. Tolerant loading, used by epub-text/2, records an unsupported
// document as an explicit empty unit; strict loading fails the whole source.
// Spine itemrefs without a manifest item are skipped and counted so content
// readers can surface incomplete text instead of blocking the whole EPUB.
// Malformed XML, budgets, and container access restrictions fail either way.
func loadDocuments(ctx context.Context, req Request, c cursor, data []byte, tolerant bool) ([]document, []byte, int, error) {
	documents := []document{}
	totalText, totalParts := 0, 0
	packagePath := ""
	visit := func(source assessment.EPUBDocument) error {
		if len(documents) >= maxUnits {
			return newBudgetError("units", maxUnits, int64(len(documents)+1))
		}
		if len(source.Path) > 4096 {
			return newBudgetError("member_path_bytes", 4096, int64(len(source.Path)))
		}
		if len(source.Package) > 4096 {
			return newBudgetError("package_path_bytes", 4096, int64(len(source.Package)))
		}
		if len(source.Data) > maxText {
			return newBudgetError("document_bytes", maxText, int64(len(source.Data)))
		}
		if source.Index != len(documents) || (packagePath != "" && source.Package != packagePath) {
			return errUnsupported
		}
		packagePath = source.Package
		if source.Linear != "" && source.Linear != "yes" && source.Linear != "no" {
			return errUnsupported
		}
		linear := source.Linear
		if linear == "" {
			linear = "yes"
		}
		var d document
		err := errUnsupported
		if source.Media == "application/xhtml+xml" {
			d, err = extractDocumentWithMode(ctx, source.Data, maxText-totalText, tolerant)
		}
		if errors.Is(err, errUnsupported) && tolerant {
			d = document{unit: Unit{Extraction: "unsupported_document"}}
		} else if err != nil {
			var be *budgetError
			if errors.As(err, &be) && be.detail.Budget == "parts" && be.note == "" {
				return newBudgetErrorWithNote(be.detail.Budget, be.detail.Limit, be.detail.Observed, fmt.Sprintf("unit %d (%s); use --representation epub-text/2 for text access", source.Index, source.Path))
			}
			return err
		} else {
			d.unit.Extraction = "structured_text_with_coverage"
		}
		totalText += len(d.text)
		if !tolerant {
			totalParts += len(d.parts)
			if totalParts > maxStructuredParts {
				return newBudgetErrorWithNote("parts", maxStructuredParts, int64(totalParts), fmt.Sprintf("unit %d (%s); use --representation epub-text/2 for text access", source.Index, source.Path))
			}
		}
		d.unit.Index, d.unit.Kind, d.unit.Package, d.unit.Member, d.unit.Linear, d.unit.TextBytes = source.Index, "epub_reading_order_document", source.Package, source.Path, linear, len(d.text)
		d.unit.Parts = len(d.parts)
		for _, p := range d.parts {
			if p.Gap != "" {
				d.unit.KnownGaps++
			}
		}
		if req.Representation == "epub-source/1" && source.Index == req.Unit {
			d.raw = source.Data
		}
		resolveImages(&d, source.Members)
		if req.Resource && source.Index == req.Unit && !matchesResource(d, c) {
			return errResourceReference
		}
		documents = append(documents, d)
		return nil
	}
	var checks assessment.Checks
	var resource []byte
	var skippedSpine int
	var err error
	if req.Resource {
		checks, resource, skippedSpine, err = assessment.VisitEPUBResourceTolerant(ctx, bytes.NewReader(data), int64(len(data)), visit, c.Member, 8<<20)
	} else {
		checks, skippedSpine, err = assessment.VisitEPUBTolerant(ctx, bytes.NewReader(data), int64(len(data)), visit)
	}
	if err == nil && len(checks.AccessRestrictions) > 0 {
		err = errAccessRestricted
	}
	if err == nil && len(documents) == 0 {
		if skippedSpine > 0 {
			err = fmt.Errorf("EPUB has no readable reading-order documents (%d spine entries reference missing manifest items)", skippedSpine)
		} else {
			err = errors.New("EPUB has no reading-order documents")
		}
	}
	return documents, resource, skippedSpine, err
}

// documentStatus maps a loader failure to its stable operation status.
func documentStatus(ctx context.Context, err error) string {
	switch {
	case ctx.Err() != nil:
		return "cancelled"
	case errors.Is(err, errResourceReference):
		return "stale_reference"
	case errors.Is(err, errBudget) || errors.Is(err, assessment.ErrLimit) || errors.Is(err, html.ErrBufferExceeded):
		return "budget_exceeded"
	case errors.Is(err, errUnsupported) || errors.Is(err, errAccessRestricted):
		return "unsupported_extraction"
	}
	return "malformed_content"
}

func readStructuredResource(ctx context.Context, req Request, result Result, c cursor, d document, resource []byte) (Result, error) {
	h := sha256.Sum256(resource)
	if !matchesResource(d, c) || hex.EncodeToString(h[:]) != c.MemberSHA256 {
		result.Status = "stale_reference"
		return result, errResourceReference
	}
	if req.Offset > len(resource) {
		result.Status = "invalid_request"
		return result, errors.New("resource offset outside source")
	}
	end := min(len(resource), req.Offset+req.MaxBytes)
	result.Resource = &ResourceData{Member: c.Member, SHA256: c.MemberSHA256, TotalBytes: len(resource), Encoding: "base64", Data: resource[req.Offset:end]}
	result.Locator = &Locator{SchemaVersion: 1, AssetID: req.AssetID, Extractor: structuredExtractor, RepresentationID: result.RepresentationID, Unit: req.Unit, Start: req.Offset, End: end, Member: c.Member, OffsetUnit: "resource_bytes"}
	result.Status = "complete_range"
	if end < len(resource) {
		result.Status = "partial_range"
		c.Offset = end
		result.Continuation = encodeCursor(c)
	}
	result.Coverage = &Coverage{Text: "not_applicable", KnownGaps: []string{}, ReferencedOutsideRange: []string{}, Unknown: []string{"Resource bytes were not rendered, decoded, or security-scanned."}}
	return finishStructured(ctx, result)
}

func matchesResource(d document, c cursor) bool {
	for _, p := range d.parts {
		if p.ID == c.Part && p.Image != nil && p.Image.Member == c.Member && p.Image.SHA256 == c.MemberSHA256 && p.Image.Status == "local_resource" {
			return true
		}
	}
	return false
}

func readStructuredRange(ctx context.Context, req Request, result Result, d document) (Result, error) {
	text := d.text
	offsetUnit := "utf8_bytes"
	if req.Representation == "epub-source/1" {
		text = string(d.raw)
		offsetUnit = "member_utf8_bytes"
	}
	begin, limit := 0, len(text)
	selectedSourceStart, selectedSourceEnd := 0, 0
	if req.Part != "" {
		found := false
		for _, p := range d.parts {
			if p.ID == req.Part {
				found = true
				selectedSourceStart, selectedSourceEnd = p.SourceStart, p.SourceEnd
				begin, limit = p.Start, p.End
				if req.Representation == "epub-source/1" {
					begin, limit = p.SourceStart, p.SourceEnd
				}
			}
		}
		if !found {
			result.Status = "missing_part"
			return result, errors.New("part not present in selected source unit")
		}
		if req.Cursor == "" && req.Offset == 0 {
			req.Offset = begin
		}
	}
	if req.Offset < begin || req.Offset > limit || (req.Offset < len(text) && !utf8.RuneStart(text[req.Offset])) {
		result.Status = "invalid_request"
		return result, errors.New("offset is outside selected part or splits UTF-8")
	}
	end := min(limit, req.Offset+req.MaxBytes)
	for end < len(text) && !utf8.RuneStart(text[end]) {
		end--
	}
	result.Text = text[req.Offset:end]
	result.Locator = &Locator{SchemaVersion: 1, AssetID: req.AssetID, Extractor: structuredExtractor, RepresentationID: result.RepresentationID, Unit: req.Unit, Start: req.Offset, End: end, Member: d.unit.Member, OffsetUnit: offsetUnit}
	if req.Representation == "epub-structure/1" {
		result.Breaks = rangeBreaks(text, d.breaks, req.Offset, end)
	}
	result.Status = "complete_range"
	if end < limit {
		result.Status = "partial_range"
	}
	result.EndOfUnit = end == len(text)
	result.EndOfSource = result.EndOfUnit && req.Unit == len(result.Units)-1
	if end < limit || (!result.EndOfSource && req.Part == "") {
		next := cursor{SchemaVersion: 1, AssetID: req.AssetID, Extractor: structuredExtractor, RepresentationID: result.RepresentationID, Unit: req.Unit, Offset: end, Representation: req.Representation, Part: req.Part, MaxBytes: req.MaxBytes}
		if end == limit {
			next.Unit++
			next.Offset = 0
		}
		token := encodeCursor(next)
		if len(token) > 2048 {
			result.Status = "budget_exceeded"
			return result, errBudget
		}
		result.Continuation = token
	}
	result.Coverage = &Coverage{Text: "complete_selected_range", KnownGaps: []string{}, ReferencedOutsideRange: []string{}, Unknown: []string{"CSS visibility, rendered layout, accessibility quality, and semantic completeness are not established."}}
	if end < limit {
		result.Coverage.Text = "bounded_selected_range"
	}
	partByID := make(map[string]Part, len(d.parts))
	for _, part := range d.parts {
		if part.ID != "" {
			partByID[part.ID] = part
		}
	}
	for _, p := range d.parts {
		if req.Part != "" && (p.SourceStart >= selectedSourceEnd || p.SourceEnd <= selectedSourceStart) {
			continue
		}
		start, stop := p.Start, p.End
		if req.Representation == "epub-source/1" {
			start, stop = p.SourceStart, p.SourceEnd
		}
		if (start < end && stop > req.Offset) || (start == stop && start >= req.Offset && (start < end || (start == end && end == limit))) {
			result.Parts = append(result.Parts, p)
			if p.Gap != "" && req.Representation != "epub-source/1" {
				result.Coverage.KnownGaps = append(result.Coverage.KnownGaps, p.ID)
				result.Coverage.Text = "known_extraction_gaps"
			}
			if p.Link != nil {
				target, parseErr := parseCursor(p.Link.Reference)
				targetStart, targetEnd := 0, len(text)
				if target.Part != "" {
					if cand, ok := partByID[target.Part]; ok {
						targetStart, targetEnd = cand.Start, cand.End
						if req.Representation == "epub-source/1" {
							targetStart, targetEnd = cand.SourceStart, cand.SourceEnd
						}
					}
				}
				if parseErr != nil || target.Unit != req.Unit || targetStart < req.Offset || targetEnd > end {
					result.Coverage.ReferencedOutsideRange = append(result.Coverage.ReferencedOutsideRange, p.ID)
				}
			}
		}
	}
	applyUnitsMode(&result, req.UnitsMode, req.Unit, req.Unit)
	return finishStructured(ctx, result)
}

func finishStructured(ctx context.Context, result Result) (Result, error) {
	if err := ctx.Err(); err != nil {
		result.Status = "cancelled"
		return result, err
	}
	b, err := json.Marshal(result)
	if err != nil {
		return result, err
	}
	if len(b) > 1<<20 {
		result.Status = "budget_exceeded"
		return result, newBudgetError("result_bytes", 1<<20, int64(len(b)))
	}
	return result, nil
}
