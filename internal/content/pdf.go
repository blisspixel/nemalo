package content

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/pdftext"
)

type pdfTextView struct {
	extractor string
	units     []Unit
	texts     []string
	gaps      [][]Gap
	findings  []string
	id        string
}

func (v pdfTextView) approxBytes() int64 {
	total := int64(len(v.id)) + int64(len(v.units))*256 + 256
	for i, t := range v.texts {
		total += int64(len(t)) + 32
		if i < len(v.gaps) {
			total += int64(len(v.gaps[i])) * 128
		}
	}
	for _, f := range v.findings {
		total += int64(len(f)) + 16
	}
	return total
}

func isPDFRepresentation(rep string) bool {
	return rep == "pdf-text/1" || rep == "pdf-layout/1"
}

type pdfSpec struct {
	representation string
	extractor      string
	cacheKind      string
	extract        func(context.Context, []byte, pdftext.Limits) (pdftext.Document, error)
	limitations    []string
	unknown        string
}

func pdfSpecFor(rep string) (pdfSpec, bool) {
	switch rep {
	case "pdf-text/1":
		return pdfSpec{
			representation: "pdf-text/1",
			extractor:      pdftext.Extractor,
			cacheKind:      "pdf_text_v1",
			extract:        pdftext.Extract,
			limitations: []string{
				"Text is in content-stream order. Reading order across columns, layout, and hyphenation are not reconstructed.",
				"Unit index is the zero-based physical page index; page_label is the printed label the document declares, if any.",
				"No OCR: a scanned page reports no_text_layer. Font codes without a Unicode mapping are located gaps, never guessed.",
				"Rights and edition metadata are not established by a byte-identity catalog; unknown.",
				"No antivirus scan, safety guarantee, reading history, or consumption acknowledgement.",
			},
			unknown: "Column reading order, layout, and text inside images are not established.",
		}, true
	case "pdf-layout/1":
		return pdfSpec{
			representation: "pdf-layout/1",
			extractor:      pdftext.LayoutExtractor,
			cacheKind:      "pdf_layout_v1",
			extract:        pdftext.ExtractLayout,
			limitations: []string{
				"Text lines and paragraphs are grouped from glyph positions and widths; multi-column reading order and semantic layout are not verified.",
				"Unit index is the zero-based physical page index; page_label is the printed label the document declares, if any.",
				"No OCR: a scanned page reports no_text_layer. Font codes without a Unicode mapping are located gaps, never guessed.",
				"Rights and edition metadata are not established by a byte-identity catalog; unknown.",
				"No antivirus scan, safety guarantee, reading history, or consumption acknowledgement.",
			},
			unknown: "Semantic column order, table layout, and text inside images are not established.",
		}, true
	default:
		return pdfSpec{}, false
	}
}

func obtainPDFTextView(ctx context.Context, spec pdfSpec, data []byte, asset library.Asset, cache *DerivationCache) (pdfTextView, error) {
	key := cacheKey{
		kind:           spec.cacheKind,
		sha256:         asset.SHA256,
		bytes:          asset.Bytes,
		extractor:      spec.extractor,
		representation: spec.representation,
	}
	val, err := cache.getOrBuild(ctx, key, func(buildCtx context.Context) (any, int64, error) {
		v, status, err := buildPDFTextView(buildCtx, spec, data)
		if err != nil {
			return nil, 0, derivedError{status: status, err: err}
		}
		return v, v.approxBytes(), nil
	})
	if err != nil {
		return pdfTextView{}, err
	}
	return val.(pdfTextView), nil
}

func buildPDFTextView(ctx context.Context, spec pdfSpec, data []byte) (pdfTextView, string, error) {
	pdfExtractPassCount.Add(1)
	var v pdfTextView
	v.extractor = spec.extractor
	doc, err := spec.extract(ctx, data, pdftext.Defaults())
	if err != nil {
		status := "malformed_content"
		switch {
		case ctx.Err() != nil:
			status, err = "cancelled", ctx.Err()
		case errors.Is(err, pdftext.ErrNotPDF), errors.Is(err, pdftext.ErrEncrypted):
			status = "unsupported_extraction"
		case errors.Is(err, pdftext.ErrBudget):
			status = "budget_exceeded"
		}
		return v, status, err
	}
	units, texts, gaps := make([]Unit, len(doc.Pages)), make([]string, len(doc.Pages)), make([][]Gap, len(doc.Pages))
	for i, p := range doc.Pages {
		u := Unit{Index: p.Index, Kind: "pdf_page", Linear: "yes", TextBytes: len(p.Text), Extraction: "supported_text", PageLabel: p.Label, KnownGaps: len(p.Gaps)}
		for j, g := range p.Gaps {
			gaps[i] = append(gaps[i], Gap{Part: fmt.Sprintf("page-%d-gap-%d", p.Index, j), Element: g.Kind, Reason: g.Detail, Offset: g.Offset, Count: g.Count})
			if g.Kind == "no_text_layer" {
				u.Extraction = "no_text_layer"
			}
		}
		if u.Extraction == "supported_text" && len(p.Gaps) > 0 {
			u.Extraction = "supported_text_with_gaps"
		}
		units[i], texts[i] = u, p.Text
	}
	if len(units) == 0 {
		return v, "malformed_content", errors.New("the PDF has no pages")
	}
	encoded, err := json.Marshal(struct {
		Extractor string
		Units     []Unit
		Texts     []string
		Gaps      [][]Gap
	}{spec.extractor, units, texts, gaps})
	if err != nil {
		return v, "malformed_content", err
	}
	hash := sha256.Sum256(encoded)
	v.units, v.texts, v.gaps, v.findings = units, texts, gaps, doc.Findings
	v.id = "sha256:" + hex.EncodeToString(hash[:])
	return v, "", nil
}

// getPDFTextWithCache serves pdf-text/1 and pdf-layout/1: one unit per physical
// page (zero-based index) with its printed label, extracted text, and located gaps.
func getPDFTextWithCache(ctx context.Context, req Request, result Result, cache *DerivationCache) (Result, error) {
	spec, ok := pdfSpecFor(req.Representation)
	if !ok {
		result.Status = "unsupported_representation"
		return result, errors.New("unsupported PDF representation")
	}
	result.Extractor, result.Representation = spec.extractor, spec.representation
	result.Limitations = slices.Clone(spec.limitations)
	var c cursor
	var err error
	if req.Cursor != "" {
		c, err = parseCursor(req.Cursor)
		if err != nil {
			return result, err
		}
		if c.AssetID != req.AssetID || c.Extractor != spec.extractor || c.Representation != spec.representation || c.Part != "" || c.Member != "" || c.MemberSHA256 != "" {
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
	view, err := obtainPDFTextView(ctx, spec, data, asset, cache)
	if err != nil {
		var de derivedError
		if errors.As(err, &de) {
			result.Status = de.status
			return result, de.err
		}
		result.Status = "malformed_content"
		return result, err
	}
	units, texts, gaps := slices.Clone(view.units), view.texts, view.gaps
	result.RepresentationID = view.id
	result.Units = units
	if req.Cursor != "" && c.RepresentationID != result.RepresentationID {
		result.Status = "stale_reference"
		return result, errors.New("continuation representation changed")
	}
	if len(view.findings) > 0 {
		result.Limitations = append(result.Limitations, "Document findings: "+strings.Join(view.findings, "; "))
	}
	if req.UnitsOnly {
		result.Status = "units_available"
		return finishStructured(ctx, result)
	}
	if req.Find != "" {
		return locate(ctx, req, result, units, texts)
	}
	if req.Unit >= len(texts) || req.Offset > len(texts[req.Unit]) || (req.Offset < len(texts[req.Unit]) && !utf8.RuneStart(texts[req.Unit][req.Offset])) {
		result.Status = "invalid_request"
		return result, errors.New("page or UTF-8 byte offset is outside the extracted source")
	}
	var buf strings.Builder
	var ranges []Locator
	result.Gaps = []Gap{}
	result.Coverage = &Coverage{Text: "complete_selected_range", KnownGaps: []string{}, ReferencedOutsideRange: []string{}, Unknown: []string{spec.unknown}}
	lastUnit, lastEnd := req.Unit, req.Offset
	uOff := req.Offset
	for u := req.Unit; u < len(texts); u++ {
		if u > req.Unit && !req.CrossUnits {
			break
		}
		rem := req.MaxBytes - buf.Len()
		if rem <= 0 {
			break
		}
		text := texts[u]
		end := utf8Bound(text, uOff, rem)
		if req.EndAt == "break" && end < len(text) {
			end = trimEndAtBreak(text, nil, uOff, end)
		}
		if u > req.Unit && end == uOff && len(text) > 0 {
			break
		}
		buf.WriteString(text[uOff:end])
		ranges = append(ranges, Locator{SchemaVersion: 1, AssetID: req.AssetID, Extractor: spec.extractor, RepresentationID: result.RepresentationID, Unit: u, Start: uOff, End: end, OffsetUnit: "utf8_bytes", PageLabel: units[u].PageLabel})
		unitEnd := end == len(text)
		// As for EPUB, a zero-width gap belongs to the range that starts at its
		// offset, or to the last range of the page, so each is disclosed once.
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
		result.Continuation = encodeCursor(cursor{SchemaVersion: 1, AssetID: req.AssetID, Extractor: spec.extractor, RepresentationID: result.RepresentationID, Unit: nextUnit, Offset: nextOffset, Representation: spec.representation, MaxBytes: req.MaxBytes, CrossUnits: req.CrossUnits, EndAt: req.EndAt})
	}
	applyUnitsMode(&result, req.UnitsMode, req.Unit, lastUnit)
	return finishStructured(ctx, result)
}

// Match is one exact occurrence of a requested text. Start and End are UTF-8
// byte offsets in the unit text, the same offsets a read locator uses, and
// Cursor reads from Start.
type Match struct {
	Unit      int    `json:"unit"`
	Start     int    `json:"start"`
	End       int    `json:"end"`
	PageLabel string `json:"page_label,omitempty"`
	Member    string `json:"member,omitempty"`
	Cursor    string `json:"cursor"`
}

const maxMatches = 100

// locate finds exact, case-sensitive occurrences of req.Find in the extracted
// text, bound to the same representation ID as reads, so a quotation can be
// cited by unit and offsets and read back exactly. Nothing is normalized.
func locate(ctx context.Context, req Request, result Result, units []Unit, texts []string) (Result, error) {
	result.Matches = []Match{}
	result.Status = "no_matches"
	for i, text := range texts {
		for at := 0; at <= len(text); {
			if err := ctx.Err(); err != nil {
				result.Status = "cancelled"
				return result, err
			}
			j := strings.Index(text[at:], req.Find)
			if j < 0 {
				break
			}
			start := at + j
			if len(result.Matches) == maxMatches {
				result.Status, result.Units = "matches_truncated", nil
				return finishStructured(ctx, result)
			}
			result.Matches = append(result.Matches, Match{Unit: i, Start: start, End: start + len(req.Find), PageLabel: units[i].PageLabel, Member: units[i].Member,
				Cursor: encodeCursor(cursor{SchemaVersion: 1, AssetID: req.AssetID, Extractor: result.Extractor, RepresentationID: result.RepresentationID, Unit: i, Offset: start, Representation: result.Representation})})
			result.Status = "matches_found"
			at = start + max(1, len(req.Find))
		}
	}
	result.Units = nil
	return finishStructured(ctx, result)
}
