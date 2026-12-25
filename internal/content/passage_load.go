package content

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"path/filepath"
	"slices"

	"github.com/blisspixel/nemalo/internal/library"
)

// PassageUnit is one extracted unit prepared for whole-word passage search.
type PassageUnit struct {
	Index      int
	Extraction string
	PageLabel  string
	KnownGaps  int
	Text       string
}

// PassageBook holds one request's single-pass extracted units for passage search.
type PassageBook struct {
	Representation   string
	Extractor        string
	RepresentationID string
	SkippedSpine     int
	Units            []PassageUnit
}

// PassageBookOptions configures optional verified asset metadata and derivation
// reuse for LoadPassageBook. Asset verification on disk still runs every call.
type PassageBookOptions struct {
	Cache     *DerivationCache
	Asset     *library.Asset
	CatalogID string
}

// LoadPassageBook verifies req's asset on disk once and returns every unit's
// extracted text for epub-text/2 or pdf-text/1 without repeated reads.
func LoadPassageBook(ctx context.Context, req Request, opts PassageBookOptions) (book PassageBook, result Result, err error) {
	result = Result{SchemaVersion: 1, Status: "invalid_request", Extractor: Extractor, Limitations: []string{
		"Plain source text, not rendered layout, a summary, or proof of reading.",
		"Reading-order documents are not necessarily chapters. No page counts inferred.",
		"CSS visibility, typography, images, and semantic completeness are not reconstructed.",
		"Rights and edition metadata are not established by a byte-identity catalog; unknown.",
		"No antivirus scan, safety guarantee, reading history, or consumption acknowledgement.",
	}}
	defer func() {
		if err != nil {
			var be *budgetError
			if errors.As(err, &be) {
				d := be.detail
				result.Budget = &d
			}
			err = diagnosticError{err}
			book = PassageBook{}
		}
	}()
	if err = req.Validate(); err != nil {
		return PassageBook{}, result, err
	}
	result.AssetID = req.AssetID
	ctx, cancel := context.WithTimeout(ctx, requestDeadline)
	defer cancel()
	if err = ctx.Err(); err != nil {
		result.Status = "cancelled"
		return PassageBook{}, result, err
	}
	if req.Representation != "epub-text/2" && req.Representation != "pdf-text/1" {
		result.Status = "unsupported_representation"
		return PassageBook{}, result, errors.New("passage search requires epub-text/2 or pdf-text/1")
	}
	var data []byte
	var asset library.Asset
	if opts.Asset != nil && opts.CatalogID != "" {
		asset = *opts.Asset
		absLib, absErr := filepath.Abs(req.Catalog)
		if absErr != nil {
			return PassageBook{}, result, absErr
		}
		absRoot, absErr := filepath.Abs(req.Root)
		if absErr != nil {
			return PassageBook{}, result, absErr
		}
		if absLib != absRoot {
			return PassageBook{}, result, errors.New("managed content requires the library directory as both catalog and root")
		}
		if len(asset.Locations) == 0 || len(asset.Locations[0].Path) > 4096 {
			result.Status = "budget_exceeded"
			return PassageBook{}, result, errBudget
		}
		result.CatalogID = opts.CatalogID
		result.Library = absLib
		result.SourcePath = asset.Locations[0].Path
		var status string
		data, status, err = readAsset(ctx, absLib, result.SourcePath, asset)
		if err != nil {
			result.Status = status
			return PassageBook{}, result, err
		}
	} else {
		data, asset, err = resolveSourceVerified(ctx, req, &result)
		if err != nil {
			return PassageBook{}, result, err
		}
	}

	switch req.Representation {
	case "epub-text/2":
		result.Extractor, result.Representation = TextExtractorV2, "epub-text/2"
		if bytes.HasPrefix(data, []byte("%PDF-")) {
			result.Status = "unsupported_extraction"
			return PassageBook{}, result, errors.New("this asset is a PDF; request representation pdf-text/1")
		}
		if !bytes.HasPrefix(data, []byte("PK\x03\x04")) {
			result.Status = "unsupported_extraction"
			return PassageBook{}, result, errUnsupported
		}
		view, err := obtainTextV2View(ctx, data, asset, opts.Cache)
		if err != nil {
			var de derivedError
			if errors.As(err, &de) {
				result.Status = de.status
				err = de.err
			} else {
				result.Status = documentStatus(ctx, err)
			}
			return PassageBook{}, result, err
		}
		result.UnsupportedUnits = slices.Clone(view.unsupported)
		result.RepresentationID = view.id
		result.Units = slices.Clone(view.units)
		result.Limitations = appendUniqueLimitation(result.Limitations, missingSpineLimitation(view.skippedSpine))
		result.Status = "units_available"
		// Enforce the same 1 MiB result budget as UnitsOnly requests.
		encoded, encErr := json.Marshal(result)
		if encErr != nil {
			return PassageBook{}, result, encErr
		}
		if len(encoded) > 1<<20 {
			result.Status = "budget_exceeded"
			return PassageBook{}, result, newBudgetError("result_bytes", 1<<20, int64(len(encoded)))
		}
		units := make([]PassageUnit, len(view.units))
		for i, u := range view.units {
			units[i] = PassageUnit{
				Index:      u.Index,
				Extraction: u.Extraction,
				PageLabel:  u.PageLabel,
				KnownGaps:  u.KnownGaps,
				Text:       view.texts[i],
			}
		}
		return PassageBook{
			Representation:   "epub-text/2",
			Extractor:        TextExtractorV2,
			RepresentationID: view.id,
			SkippedSpine:     view.skippedSpine,
			Units:            units,
		}, result, nil

	case "pdf-text/1":
		spec, _ := pdfSpecFor("pdf-text/1")
		view, err := obtainPDFTextView(ctx, spec, data, asset, opts.Cache)
		if err != nil {
			var de derivedError
			if errors.As(err, &de) {
				result.Status = de.status
				err = de.err
			} else if ctx.Err() != nil {
				result.Status = "cancelled"
			} else {
				result.Status = "malformed_content"
			}
			return PassageBook{}, result, err
		}
		result.Extractor, result.Representation = view.extractor, "pdf-text/1"
		result.RepresentationID = view.id
		result.Units = slices.Clone(view.units)
		if len(view.findings) > 0 {
			result.Limitations = append(result.Limitations, "Document findings: "+joinStrings(view.findings, "; "))
		}
		result.Status = "units_available"
		encoded, encErr := json.Marshal(result)
		if encErr != nil {
			return PassageBook{}, result, encErr
		}
		if len(encoded) > 1<<20 {
			result.Status = "budget_exceeded"
			return PassageBook{}, result, newBudgetError("result_bytes", 1<<20, int64(len(encoded)))
		}
		units := make([]PassageUnit, len(view.units))
		for i, u := range view.units {
			units[i] = PassageUnit{
				Index:      u.Index,
				Extraction: u.Extraction,
				PageLabel:  u.PageLabel,
				KnownGaps:  u.KnownGaps,
				Text:       view.texts[i],
			}
		}
		return PassageBook{
			Representation:   "pdf-text/1",
			Extractor:        view.extractor,
			RepresentationID: view.id,
			Units:            units,
		}, result, nil
	}
	return PassageBook{}, result, errors.New("unsupported representation")
}

func joinStrings(items []string, sep string) string {
	if len(items) == 0 {
		return ""
	}
	n := len(sep) * (len(items) - 1)
	for _, s := range items {
		n += len(s)
	}
	b := make([]byte, 0, n)
	for i, s := range items {
		if i > 0 {
			b = append(b, sep...)
		}
		b = append(b, s...)
	}
	return string(b)
}
