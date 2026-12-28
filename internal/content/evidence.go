package content

import "github.com/blisspixel/nemalo/internal/library"

// ReadSelection repeats the original bounded selection. It contains neither
// filesystem roots nor decoder permission. A reference cannot supply authority.
type ReadSelection struct {
	Representation string `json:"representation,omitempty"`
	Unit           int    `json:"unit,omitempty"`
	Offset         int    `json:"text_offset,omitempty"`
	MaxBytes       int    `json:"max_bytes"`
	Cursor         string `json:"cursor,omitempty"`
	Part           string `json:"part,omitempty"`
	Sample         int64  `json:"sample,omitempty"`
	Packet         *int   `json:"packet,omitempty"`
	PCMSample      *int64 `json:"pcm_sample,omitempty"`
	Navigation     string `json:"navigation,omitempty"`
	Label          string `json:"label,omitempty"`
	UnitsMode      string `json:"units,omitempty"`
	CrossUnits     bool   `json:"cross_units,omitempty"`
	EndAt          string `json:"end_at,omitempty"`
}

// LegacySelection preserves the request projection used by v1 and v2 tokens,
// including the adapter's byte limit before cursor inheritance.
func LegacySelection(r Request) ReadSelection {
	return ReadSelection{Representation: r.Representation, Unit: r.Unit, Offset: r.Offset, MaxBytes: r.MaxBytes, Cursor: r.Cursor, Part: r.Part, Sample: r.Sample, Packet: r.Packet, PCMSample: r.PCMSample, Navigation: r.Navigation, Label: r.Label}
}

// Selection reports the effective bounds for an explicit replay. Leave the
// cursor intact: repeating its unit or offset alongside it would be invalid.
func Selection(r Request) ReadSelection {
	boundedCursor := false
	if r.Cursor != "" {
		if c, err := parseCursor(r.Cursor); err == nil {
			switch c.Representation {
			case "", "epub-text/1", "epub-text/2", "epub-structure/1", "pdf-text/1", "pdf-layout/1":
				applyCursorOptions(&r, c)
				boundedCursor = c.MaxBytes > 0
			}
		}
	}
	s := LegacySelection(r)
	if r.UnitsMode == "none" || r.UnitsMode == "selected" {
		s.UnitsMode = r.UnitsMode
	} else if boundedCursor {
		// Include the default on both inherited and explicit cursor reads.
		// Repeating the effective bound must produce the same v3 selection.
		s.UnitsMode = "all"
	}
	s.CrossUnits, s.EndAt = r.CrossUnits, r.EndAt
	return s
}

// Evidence describes this returned range, not a reader's interpretation or
// whole-work coverage. The enclosing Result retains all original typed facts.
type Evidence struct {
	Schema           string                  `json:"schema"`
	Kind             string                  `json:"kind"`
	Metadata         library.HoldingMetadata `json:"metadata"`
	MetadataSHA256   string                  `json:"metadata_sha256"`
	Extractor        string                  `json:"extractor"`
	Representation   string                  `json:"representation"`
	RepresentationID string                  `json:"representation_id"`
	Selection        ReadSelection           `json:"selection"`
	Quotation        string                  `json:"quotation,omitempty"`
	Locator          *Locator                `json:"locator,omitempty"`
	PCMRange         *PCMLocator             `json:"pcm_range,omitempty"`
	DeliveredSHA256  string                  `json:"delivered_sha256,omitempty"`
	DeliveredBytes   int                     `json:"delivered_bytes,omitempty"`
	RetrievalSHA256  string                  `json:"retrieval_sha256"`
	Reference        string                  `json:"reference,omitempty"`
	Coverage         EvidenceCoverage        `json:"coverage"`
	Limitations      []string                `json:"limitations"`
}

type EvidenceCoverage struct {
	Scope            string    `json:"scope"`
	ReturnedUnits    []int     `json:"returned_units"`
	UnsupportedUnits []int     `json:"unsupported_units"`
	Gaps             []Gap     `json:"gaps"`
	Extraction       *Coverage `json:"extraction,omitempty"`
	HasContinuation  bool      `json:"has_continuation"`
	EndOfUnit        bool      `json:"end_of_unit"`
	EndOfSource      bool      `json:"end_of_source"`
	RangeStatus      string    `json:"range_status,omitempty"`
}
