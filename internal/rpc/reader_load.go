package rpc

import (
	"context"
	"encoding/json"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/reader"
)

// ReaderToken is one displayable item prepared by the shared internal/reader
// engine for native desktop shells (Pages, Guided Highlight, and ORP RSVP).
type ReaderToken struct {
	Index   int    `json:"index"`
	Kind    string `json:"kind"`
	Text    string `json:"text"`
	Before  string `json:"before,omitempty"`
	Focus   string `json:"focus,omitempty"`
	After   string `json:"after,omitempty"`
	Unit    int    `json:"unit"`
	Offset  int    `json:"offset"`
	Pause   string `json:"pause,omitempty"`
	DwellMS int64  `json:"dwell_ms"`
	Join    bool   `json:"join,omitempty"`
	Soft    bool   `json:"soft,omitempty"`
}

// ReaderUtterance is one spoken sentence, heading, or explicit gap announcement
// bound to token indices and exact source byte coordinates.
type ReaderUtterance struct {
	StartIndex  int    `json:"start_index"`
	EndIndex    int    `json:"end_index"`
	StartUnit   int    `json:"start_unit"`
	StartOffset int    `json:"start_offset"`
	EndUnit     int    `json:"end_unit"`
	EndOffset   int    `json:"end_offset"`
	Kind        string `json:"kind"`
	Text        string `json:"text"`
}

// ReaderLoadResult delivers one bounded reading chunk together with exact
// source coordinates, ORP pacing tokens, and Read Aloud utterance segments.
type ReaderLoadResult struct {
	AssetID          string            `json:"asset_id"`
	Representation   string            `json:"representation"`
	RepresentationID string            `json:"representation_id,omitempty"`
	Unit             int               `json:"unit"`
	UnitLabel        string            `json:"unit_label"`
	Offset           int               `json:"offset"`
	EndOffset        int               `json:"end_offset"`
	Continuation     string            `json:"continuation,omitempty"`
	EndOfUnit        bool              `json:"end_of_unit"`
	RangeStatus      string            `json:"range_status,omitempty"`
	Rate             int               `json:"rate"`
	Units            []content.Unit    `json:"units"`
	Text             string            `json:"text"`
	Tokens           []ReaderToken     `json:"tokens"`
	Utterances       []ReaderUtterance `json:"utterances"`
}

func (s *Server) handleReaderLoad(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Catalog        string `json:"catalog"`
		Root           string `json:"root"`
		AssetID        string `json:"asset_id"`
		Representation string `json:"representation"`
		Unit           int    `json:"unit"`
		Offset         int    `json:"offset"`
		Cursor         string `json:"cursor"`
		MaxBytes       int    `json:"max_bytes"`
		Rate           int    `json:"rate"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	cat := s.defaultLibrary(p.Catalog)
	root := p.Root
	if root == "" {
		root = cat
	}
	if cat == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "catalog/library and asset_id are required"}
	}
	rate := p.Rate
	if rate <= 0 {
		rate = reader.DefaultRate
	}
	rate = reader.AdjustRate(rate, 0)
	maxBytes := p.MaxBytes
	if maxBytes < 0 {
		return nil, &Error{Code: CodeInvalidParams, Message: "max_bytes must be non-negative"}
	}
	if maxBytes == 0 {
		maxBytes = 32768
	}
	if maxBytes > 65536 {
		maxBytes = 65536
	}

	var unitsRes content.Result
	var chunk content.Result
	var rep string
	var err error
	if p.Cursor != "" {
		chunk, err = s.opts.Service.Content(ctx, content.Request{
			SchemaVersion:    1,
			Catalog:          cat,
			Root:             root,
			AssetID:          p.AssetID,
			Representation:   p.Representation,
			Cursor:           p.Cursor,
			MaxBytes:         maxBytes,
			MaxBytesExplicit: p.MaxBytes > 0,
		})
		if err != nil {
			return nil, opErr(err)
		}
		rep = chunk.Representation
		if rep == "" {
			rep = p.Representation
		}
		if rep == "" {
			unitsRes, err = s.opts.Service.TextUnits(ctx, cat, root, p.AssetID)
		} else {
			unitsRes, err = s.opts.Service.Content(ctx, content.Request{
				SchemaVersion:  1,
				Catalog:        cat,
				Root:           root,
				AssetID:        p.AssetID,
				Representation: rep,
				UnitsOnly:      true,
				MaxBytes:       4096,
			})
		}
		if err != nil {
			return nil, opErr(err)
		}
		if rep == "" {
			rep = unitsRes.Representation
		}
	} else {
		if p.Representation == "" {
			unitsRes, err = s.opts.Service.TextUnits(ctx, cat, root, p.AssetID)
		} else {
			unitsRes, err = s.opts.Service.Content(ctx, content.Request{
				SchemaVersion:  1,
				Catalog:        cat,
				Root:           root,
				AssetID:        p.AssetID,
				Representation: p.Representation,
				UnitsOnly:      true,
				MaxBytes:       4096,
			})
		}
		if err != nil {
			return nil, opErr(err)
		}
		rep = unitsRes.Representation

		chunk, err = s.opts.Service.Content(ctx, content.Request{
			SchemaVersion:  1,
			Catalog:        cat,
			Root:           root,
			AssetID:        p.AssetID,
			Representation: rep,
			Unit:           p.Unit,
			Offset:         p.Offset,
			MaxBytes:       maxBytes,
		})
		if err != nil {
			return nil, opErr(err)
		}
		if chunk.Representation != "" {
			rep = chunk.Representation
		}
	}

	doc := reader.New(rep, unitsRes.Units)
	if chunk.Locator != nil {
		doc.StartAt(reader.Position{Unit: chunk.Locator.Unit, Offset: chunk.Locator.Start})
	}
	if err := doc.Append(chunk); err != nil {
		return nil, opErr(err)
	}
	doc.Finish()

	tokens := make([]ReaderToken, 0, len(doc.Items))
	for i, it := range doc.Items {
		tok := ReaderToken{
			Index:   i,
			Kind:    itemKindName(it.Kind),
			Text:    it.Text,
			Unit:    it.Pos.Unit,
			Offset:  it.Pos.Offset,
			Pause:   pauseName(it.Pause),
			DwellMS: reader.Dwell(it, rate).Milliseconds(),
			Join:    it.Join,
			Soft:    it.Soft,
		}
		if it.Kind == reader.Word {
			tok.Before, tok.Focus, tok.After = reader.Focus(it.Text)
		}
		tokens = append(tokens, tok)
	}

	rawU := doc.Utterances(0, len(doc.Items)+1)
	utterances := make([]ReaderUtterance, 0, len(rawU))
	for _, u := range rawU {
		utterances = append(utterances, ReaderUtterance{
			StartIndex:  u.StartItem,
			EndIndex:    u.EndItem,
			StartUnit:   u.Start.Unit,
			StartOffset: u.Start.Offset,
			EndUnit:     u.End.Unit,
			EndOffset:   u.End.Offset,
			Kind:        itemKindName(u.Kind),
			Text:        u.Text,
		})
	}

	out := ReaderLoadResult{
		AssetID:        p.AssetID,
		Representation: rep,
		Continuation:   chunk.Continuation,
		EndOfUnit:      chunk.EndOfUnit,
		RangeStatus:    chunk.RangeStatus,
		Rate:           rate,
		Units:          unitsRes.Units,
		Text:           chunk.Text,
		Tokens:         tokens,
		Utterances:     utterances,
	}
	if chunk.Locator != nil {
		out.RepresentationID = chunk.Locator.RepresentationID
		out.Unit = chunk.Locator.Unit
		out.Offset = chunk.Locator.Start
		out.EndOffset = chunk.Locator.End
		out.UnitLabel = doc.Label(chunk.Locator.Unit)
	}
	return out, nil
}

func itemKindName(k reader.Kind) string {
	switch k {
	case reader.Word:
		return "word"
	case reader.Break:
		return "break"
	case reader.Gap:
		return "gap"
	case reader.Heading:
		return "heading"
	default:
		return "unknown"
	}
}

func pauseName(p reader.Pause) string {
	switch p {
	case reader.Clause:
		return "clause"
	case reader.Sentence:
		return "sentence"
	case reader.Paragraph:
		return "paragraph"
	default:
		return ""
	}
}
