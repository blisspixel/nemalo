package app

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"github.com/blisspixel/nemalo/internal/library"
)

const MaxEvidenceCheckReferences = 100

// EvidenceCheckItem reports the library/holding/metadata match status of one
// evidence reference without opening stored content bytes or emitting quotes.
type EvidenceCheckItem struct {
	Reference    string `json:"reference"`
	Status       string `json:"status"`
	AssetID      string `json:"asset_id,omitempty"`
	StaleBinding string `json:"stale_binding,omitempty"`
}

// EvidenceCheckResult is the read-only batch check response for 1-100 tokens.
type EvidenceCheckResult struct {
	SchemaVersion      int                 `json:"schema_version"`
	Schema             string              `json:"schema"`
	Library            string              `json:"library"`
	LibraryID          string              `json:"library_id"`
	ByteStatus         string              `json:"byte_status"`
	OperationsSequence int                 `json:"operations_sequence"`
	NarrationSequence  int                 `json:"narration_sequence"`
	Items              []EvidenceCheckItem `json:"items"`
	Limitations        []string            `json:"limitations"`
}

// CheckEvidence checks up to MaxEvidenceCheckReferences evidence references
// against the library's committed journals in one read-locked pass without
// opening stored book bytes or returning quotations.
func (s Service) CheckEvidence(ctx context.Context, directory string, references []string) (EvidenceCheckResult, error) {
	out := EvidenceCheckResult{
		SchemaVersion: 1,
		Schema:        "nemalo-evidence-check/1",
		ByteStatus:    "not_revalidated",
		Items:         []EvidenceCheckItem{},
		Limitations: []string{
			"Checks library identity, holding digest, and metadata digest from committed journals only.",
			"Stored asset bytes, extractor outputs, and retrieval payloads were not re-opened or verified; replay with content read --evidence-reference to confirm.",
			"Does not return quotations, file paths, URLs, or decoder/filesystem permissions.",
		},
	}
	if strings.TrimSpace(directory) == "" {
		return out, errors.New("evidence check requires an initialized library directory")
	}
	if len(references) == 0 || len(references) > MaxEvidenceCheckReferences {
		return out, errors.New("evidence check accepts 1 to 100 references")
	}
	abs, err := filepath.Abs(directory)
	if err != nil {
		return out, err
	}
	out.Library = abs

	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()

	parsed := make([]evidenceReference, len(references))
	parseOK := make([]bool, len(references))
	var assets []string
	seenAssets := map[string]bool{}
	for i, token := range references {
		ref, err := parseEvidenceReference(token)
		if err != nil {
			continue
		}
		parsed[i] = ref
		parseOK[i] = true
		if !seenAssets[ref.AssetID] {
			seenAssets[ref.AssetID] = true
			assets = append(assets, ref.AssetID)
		}
	}

	err = library.InspectHoldingsMetadata(ctx, abs, assets, func(libraryID string, opsSeq, narSeq int, views map[string]library.HoldingMetadata) error {
		out.LibraryID = libraryID
		out.OperationsSequence = opsSeq
		out.NarrationSequence = narSeq

		metaHashes := make(map[string]string, len(views))
		for assetID, view := range views {
			h, err := canonicalDigest(view)
			if err != nil {
				return err
			}
			metaHashes[assetID] = h
		}
		for i, token := range references {
			if !parseOK[i] {
				out.Items = append(out.Items, EvidenceCheckItem{
					Reference: token,
					Status:    "invalid_reference",
				})
				continue
			}
			ref := parsed[i]
			item := EvidenceCheckItem{
				Reference: token,
				AssetID:   ref.AssetID,
			}
			if ref.LibraryID != libraryID {
				item.Status = "stale"
				item.StaleBinding = "library"
				out.Items = append(out.Items, item)
				continue
			}
			view, held := views[ref.AssetID]
			if !held {
				item.Status = "not_held"
				out.Items = append(out.Items, item)
				continue
			}
			switch {
			case ref.HoldingSHA256 != view.HoldingSHA256:
				item.Status = "stale"
				item.StaleBinding = "holding"
			case ref.MetadataSHA256 != metaHashes[ref.AssetID]:
				item.Status = "stale"
				item.StaleBinding = "metadata"
			default:
				item.Status = "current"
			}
			out.Items = append(out.Items, item)
		}
		return ctx.Err()
	})
	if err != nil {
		out.Items = []EvidenceCheckItem{}
		return out, err
	}
	return out, nil
}
