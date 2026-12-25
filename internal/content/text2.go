package content

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/library"
	"golang.org/x/net/html"
)

type derivedError struct {
	status string
	err    error
}

func (e derivedError) Error() string { return e.err.Error() }
func (e derivedError) Unwrap() error { return e.err }

type textV1View struct {
	units       []Unit
	texts       []string
	unsupported []int
	id          string
}

func (v textV1View) approxBytes() int64 {
	total := int64(len(v.id)) + int64(len(v.units))*256 + int64(len(v.unsupported))*8 + 128
	for _, t := range v.texts {
		total += int64(len(t)) + 16
	}
	return total
}

func obtainTextV1View(ctx context.Context, data []byte, asset library.Asset, cache *DerivationCache) (textV1View, error) {
	key := cacheKey{
		kind:           "epub_text_v1",
		sha256:         asset.SHA256,
		bytes:          asset.Bytes,
		extractor:      Extractor,
		representation: "epub-text/1",
	}
	val, err := cache.getOrBuild(ctx, key, func(buildCtx context.Context) (any, int64, error) {
		v, status, err := buildTextV1View(buildCtx, data)
		if err != nil {
			return nil, 0, derivedError{status: status, err: err}
		}
		return v, v.approxBytes(), nil
	})
	if err != nil {
		return textV1View{}, err
	}
	return val.(textV1View), nil
}

func buildTextV1View(ctx context.Context, data []byte) (textV1View, string, error) {
	epubExtractPassCount.Add(1)
	var v textV1View
	texts := []string{}
	units := []Unit{}
	total := 0
	packagePath := ""
	checks, err := assessment.VisitEPUB(ctx, bytes.NewReader(data), int64(len(data)), func(d assessment.EPUBDocument) error {
		if len(units) >= maxUnits {
			return newBudgetError("units", maxUnits, int64(len(units)+1))
		}
		if len(d.Package) > 4096 {
			return newBudgetError("package_path_bytes", 4096, int64(len(d.Package)))
		}
		if len(d.Path) > 4096 {
			return newBudgetError("member_path_bytes", 4096, int64(len(d.Path)))
		}
		if d.Index != len(units) {
			return errUnsupported
		}
		if packagePath != "" && packagePath != d.Package {
			return errUnsupported
		}
		packagePath = d.Package
		if d.Linear != "" && d.Linear != "yes" && d.Linear != "no" {
			return errUnsupported
		}
		if len(d.Data) > maxText {
			return newBudgetError("document_bytes", maxText, int64(len(d.Data)))
		}
		text, extractErr := "", error(errUnsupported)
		if d.Media == "application/xhtml+xml" {
			text, extractErr = extractText(ctx, d.Data, maxText-total)
		}
		extraction := "supported_plain_text"
		if errors.Is(extractErr, errUnsupported) {
			extraction = "unsupported_document"
			v.unsupported = append(v.unsupported, d.Index)
		} else if extractErr != nil {
			return extractErr
		}
		total += len(text)
		linear := d.Linear
		if linear == "" {
			linear = "yes"
		}
		units = append(units, Unit{Index: d.Index, Kind: "epub_reading_order_document", Package: d.Package, Member: d.Path, Linear: linear, TextBytes: len(text), Extraction: extraction})
		texts = append(texts, text)
		return nil
	})
	if err != nil || len(checks.Warnings) != 0 || len(units) == 0 {
		status := "malformed_content"
		if errors.Is(err, errUnsupported) || (err == nil && len(checks.Warnings) != 0) {
			status = "unsupported_extraction"
		}
		if errors.Is(err, errBudget) || errors.Is(err, assessment.ErrLimit) || errors.Is(err, html.ErrBufferExceeded) {
			status = "budget_exceeded"
		}
		if ctx.Err() != nil {
			status, err = "cancelled", ctx.Err()
		}
		if err == nil {
			err = errors.New("extraction requires review")
			if len(checks.Warnings) > 0 {
				err = errors.New("extraction requires review: " + strings.Join(checks.Warnings, ", "))
			}
		}
		return v, status, err
	}
	representation, err := json.Marshal(struct {
		Extractor string
		Units     []Unit
		Texts     []string
	}{Extractor, units, texts})
	if err != nil {
		return v, "malformed_content", err
	}
	hash := sha256.Sum256(representation)
	v.units = units
	v.texts = texts
	v.id = "sha256:" + hex.EncodeToString(hash[:])
	return v, "", nil
}

// TextExtractorV2 produces exactly the structured extractor's text with located
// gap descriptors instead of parts. Documents the extractor cannot represent
// become explicit unsupported units rather than failing the whole source.
const TextExtractorV2 = "nemalo.epub.text/2"

// DefaultRepresentation is used when a request names no representation and
// carries no continuation. A continuation always selects its own representation.
const DefaultRepresentation = "epub-text/2"

// Gap locates content omitted from the plain text. Offset is the UTF-8 byte
// position in the unit text where the omitted element occurred; the omission is
// zero-width in the text. Part is the epub-structure/1 part ID of the element,
// usable with --representation epub-structure/1 or epub-source/1 to inspect it.
type Gap struct {
	Part    string    `json:"part"`
	Element string    `json:"element"`
	Reason  string    `json:"reason"`
	Offset  int       `json:"offset"`
	Image   *GapImage `json:"image,omitempty"`
	// Count is how many omissions of this kind one PDF gap stands for.
	Count int `json:"count,omitempty"`
}

// GapImage keeps source alt text exactly. A null Alt means the source declared
// none, which is distinct from an empty declared alternative.
type GapImage struct {
	Source string  `json:"source"`
	Alt    *string `json:"alt"`
}

func documentGaps(d document) []Gap {
	gaps := []Gap{}
	for i, p := range d.parts {
		if p.Gap == "" {
			continue
		}
		g := Gap{Part: p.ID, Element: d.elements[i], Reason: p.Gap, Offset: p.Start}
		if p.Image != nil {
			g.Image = &GapImage{Source: p.Image.Source, Alt: p.Image.Alt}
		}
		gaps = append(gaps, g)
	}
	return gaps
}

func getTextV2WithCache(ctx context.Context, req Request, result Result, cache *DerivationCache) (Result, error) {
	result.Extractor, result.Representation = TextExtractorV2, "epub-text/2"
	result.Limitations[2] = "Images, tables, mathematics, embedded media, and hidden content are omitted and located in gaps; CSS and semantic completeness are not reconstructed."
	var c cursor
	var err error
	if req.Cursor != "" {
		c, err = parseCursor(req.Cursor)
		if err != nil {
			return result, err
		}
		if c.AssetID != req.AssetID || c.Extractor != TextExtractorV2 || c.Representation != "epub-text/2" || c.Part != "" || c.Member != "" || c.MemberSHA256 != "" {
			result.Status = "stale_reference"
			return result, errors.New("continuation belongs to another asset, extractor, or representation")
		}
		req.Unit, req.Offset = c.Unit, c.Offset
		applyCursorOptions(&req, c)
	}
	data, asset, err := resolveSourceVerified(ctx, req, &result)
	if err != nil {
		return result, err
	}
	if bytes.HasPrefix(data, []byte("%PDF-")) {
		result.Status = "unsupported_extraction"
		return result, errors.New("this asset is a PDF; request representation pdf-text/1 or pdf-layout/1")
	}
	if !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		result.Status = "unsupported_extraction"
		return result, errUnsupported
	}
	view, err := obtainTextV2View(ctx, data, asset, cache)
	if err != nil {
		var de derivedError
		if errors.As(err, &de) {
			result.Status = de.status
			return result, de.err
		}
		result.Status = documentStatus(ctx, err)
		return result, err
	}
	result.UnsupportedUnits = slices.Clone(view.unsupported)
	result.RepresentationID = view.id
	result.Units = slices.Clone(view.units)
	result.Limitations = appendUniqueLimitation(result.Limitations, missingSpineLimitation(view.skippedSpine))
	if req.Cursor != "" && c.RepresentationID != result.RepresentationID {
		result.Status = "stale_reference"
		return result, errors.New("continuation representation changed")
	}
	if req.UnitsOnly {
		result.Status = "units_available"
		return finishStructured(ctx, result)
	}
	if req.Find != "" {
		return locate(ctx, req, result, view.units, view.texts)
	}
	return readTextV2Range(ctx, req, result, view, req.Unit, req.Offset)
}

func obtainTextV2View(ctx context.Context, data []byte, asset library.Asset, cache *DerivationCache) (textV2View, error) {
	key := cacheKey{
		kind:           "epub_text_v2",
		sha256:         asset.SHA256,
		bytes:          asset.Bytes,
		extractor:      TextExtractorV2,
		representation: "epub-text/2",
	}
	val, err := cache.getOrBuild(ctx, key, func(buildCtx context.Context) (any, int64, error) {
		view, status, err := buildTextV2View(buildCtx, data)
		if err != nil {
			return nil, 0, derivedError{status: status, err: err}
		}
		return view, view.approxBytes(), nil
	})
	if err != nil {
		return textV2View{}, err
	}
	return val.(textV2View), nil
}

func buildTextV2View(ctx context.Context, data []byte) (textV2View, string, error) {
	epubExtractPassCount.Add(1)
	documents, _, skippedSpine, err := loadDocuments(ctx, Request{}, cursor{}, data, true)
	if err != nil {
		status := documentStatus(ctx, err)
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return textV2View{}, status, err
	}
	view, err := viewTextV2(documents, skippedSpine)
	if err != nil {
		return textV2View{}, "budget_exceeded", err
	}
	return view, "", nil
}

func (v textV2View) approxBytes() int64 {
	total := int64(len(v.id)) + int64(len(v.units))*256 + int64(len(v.unsupported))*8 + 256
	for i, t := range v.texts {
		total += int64(len(t)) + 32
		if i < len(v.gaps) {
			total += int64(len(v.gaps[i])) * 128
		}
		if i < len(v.documents) {
			d := v.documents[i]
			total += int64(len(d.breaks)) * 24
			for _, p := range d.parts {
				total += int64(len(p.ID)+len(p.Parent)+len(p.Gap)) + 128
				if p.Link != nil {
					total += int64(len(p.Link.Href) + len(p.Link.Reference))
				}
				if p.Image != nil {
					total += int64(len(p.Image.Source) + len(p.Image.Member))
					if p.Image.Alt != nil {
						total += int64(len(*p.Image.Alt))
					}
				}
			}
			for anchor := range d.anchors {
				total += int64(len(anchor)) + 64
			}
		}
	}
	return total
}

// loadEPUBText resolves the source and loads every reading-order document
// tolerantly, as epub-text/2 and the representations over its text do. It
// returns the verified source bytes too.
func loadEPUBText(ctx context.Context, req Request, result *Result) ([]document, []byte, error) {
	data, err := resolveSource(ctx, req, result)
	if err != nil {
		return nil, nil, err
	}
	if bytes.HasPrefix(data, []byte("%PDF-")) {
		result.Status = "unsupported_extraction"
		return nil, nil, errors.New("this asset is a PDF; request representation pdf-text/1")
	}
	if !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
		result.Status = "unsupported_extraction"
		return nil, nil, errUnsupported
	}
	documents, _, _, err := loadDocuments(ctx, req, cursor{}, data, true)
	if err != nil {
		result.Status = documentStatus(ctx, err)
		if ctx.Err() != nil {
			err = ctx.Err()
		}
		return nil, nil, err
	}
	return documents, data, nil
}

// textV2View is the epub-text/2 view of loaded documents. Its id is hashed
// exactly as epub-text/2 representation identities always have been.
type textV2View struct {
	units        []Unit
	texts        []string
	gaps         [][]Gap
	unsupported  []int
	documents    []document
	id           string
	skippedSpine int
}

func viewTextV2(documents []document, skippedSpine int) (textV2View, error) {
	v := textV2View{units: []Unit{}, texts: []string{}, gaps: [][]Gap{}, documents: documents, skippedSpine: skippedSpine}
	for _, d := range documents {
		u := d.unit
		// Parts belong to the structured representation; text/2 reports gaps.
		u.Parts = 0
		if u.Extraction != "unsupported_document" {
			u.Extraction = "supported_plain_text"
			if u.KnownGaps > 0 {
				u.Extraction = "supported_text_with_gaps"
			}
		} else {
			v.unsupported = append(v.unsupported, u.Index)
		}
		v.units = append(v.units, u)
		v.texts = append(v.texts, d.text)
		v.gaps = append(v.gaps, documentGaps(d))
	}
	encoded, err := json.Marshal(struct {
		Extractor    string
		Units        []Unit
		Texts        []string
		Gaps         [][]Gap
		SkippedSpine int `json:"SkippedSpine,omitempty"`
	}{TextExtractorV2, v.units, v.texts, v.gaps, v.skippedSpine})
	if err != nil {
		return v, err
	}
	if len(encoded) > 32<<20 {
		return v, newBudgetError("encoded_representation_bytes", 32<<20, int64(len(encoded)))
	}
	hash := sha256.Sum256(encoded)
	v.id = "sha256:" + hex.EncodeToString(hash[:])
	return v, nil
}

// readTextV2Range reads epub-text/2 text from unit and offset, with its gaps,
// breaks, and an epub-text/2 continuation. The locator is always in
// epub-text/2 coordinates and identity.
func readTextV2Range(ctx context.Context, req Request, result Result, v textV2View, unit, offset int) (Result, error) {
	texts, units, gaps := v.texts, v.units, v.gaps
	if unit >= len(texts) || offset > len(texts[unit]) || (offset < len(texts[unit]) && !utf8.RuneStart(texts[unit][offset])) {
		result.Status = "invalid_request"
		return result, errors.New("unit or UTF-8 byte offset is outside the extracted source")
	}
	if units[unit].Extraction == "unsupported_document" {
		// A continuation stops here. Skipping to a later unit needs an explicit request.
		result.Status = "unsupported_extraction"
		return result, errUnsupported
	}
	var buf strings.Builder
	var ranges []Locator
	result.Gaps = []Gap{}
	result.Breaks = []Break{}
	result.Coverage = &Coverage{Text: "complete_selected_range", KnownGaps: []string{}, ReferencedOutsideRange: []string{}, Unknown: []string{"CSS visibility, rendered layout, accessibility quality, and semantic completeness are not established."}}
	lastUnit, lastEnd := unit, offset
	uOff := offset
	for u := unit; u < len(texts); u++ {
		if u > unit {
			if !req.CrossUnits || units[u].Extraction == "unsupported_document" {
				break
			}
		}
		rem := req.MaxBytes - buf.Len()
		if rem <= 0 {
			break
		}
		text := texts[u]
		end := utf8Bound(text, uOff, rem)
		if req.EndAt == "break" && end < len(text) {
			end = trimEndAtBreak(text, v.documents[u].breaks, uOff, end)
		}
		if u > unit && end == uOff && len(text) > 0 {
			break
		}
		buf.WriteString(text[uOff:end])
		ranges = append(ranges, Locator{SchemaVersion: 1, AssetID: req.AssetID, Extractor: TextExtractorV2, RepresentationID: v.id, Unit: u, Start: uOff, End: end, Member: units[u].Member, OffsetUnit: "utf8_bytes"})
		result.Breaks = append(result.Breaks, rangeBreaks(text, v.documents[u].breaks, uOff, end)...)
		unitEnd := end == len(text)
		// A zero-width gap belongs to the range that starts at its offset, or to the
		// final range of the unit, so consecutive ranges disclose each gap exactly once.
		for _, g := range gaps[u] {
			if (g.Offset >= uOff && g.Offset < end) || (g.Offset == end && unitEnd) {
				result.Gaps = append(result.Gaps, g)
				result.Coverage.KnownGaps = append(result.Coverage.KnownGaps, g.Part)
			}
		}
		lastUnit, lastEnd = u, end
		uOff = 0
		if !unitEnd || !req.CrossUnits {
			break
		}
	}
	result.Text = buf.String()
	firstLoc := ranges[0]
	result.Locator = &firstLoc
	if req.CrossUnits {
		result.Ranges = ranges
	}
	result.EndOfUnit, result.EndOfSource = lastEnd == len(texts[lastUnit]), lastEnd == len(texts[lastUnit]) && lastUnit == len(texts)-1
	result.Status = "complete_range"
	if !result.EndOfUnit {
		result.Status = "partial_range"
		result.Coverage.Text = "bounded_selected_range"
	}
	if len(result.Coverage.KnownGaps) > 0 {
		result.Coverage.Text = "known_extraction_gaps"
	}
	if !result.EndOfSource {
		nextUnit, nextOffset := lastUnit, lastEnd
		if result.EndOfUnit {
			nextUnit, nextOffset = lastUnit+1, 0
		}
		result.Continuation = encodeCursor(cursor{SchemaVersion: 1, AssetID: req.AssetID, Extractor: TextExtractorV2, RepresentationID: v.id, Unit: nextUnit, Offset: nextOffset, Representation: "epub-text/2", MaxBytes: req.MaxBytes, CrossUnits: req.CrossUnits, EndAt: req.EndAt})
	}
	applyUnitsMode(&result, req.UnitsMode, unit, lastUnit)
	return finishStructured(ctx, result)
}
