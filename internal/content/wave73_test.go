package content

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestWave73ReferenceFitsIncludesMaxBytesAndStructuredCursorLimit(t *testing.T) {
	// 205 ampersands expand to 1230 JSON bytes (\u0026) and fit without MaxBytes (2044 bytes)
	// but exceed 2048 bytes once MaxBytes=65536 is encoded on a continuation cursor.
	borderlinePart := "id:" + strings.Repeat("&", 205) + "x"
	if referenceFits(borderlinePart, "", "") {
		t.Fatalf("expected referenceFits to reject borderline XML-escaped part %d bytes once MaxBytes is included", len(borderlinePart))
	}

	req := Request{
		SchemaVersion:  1,
		AssetID:        "sha256:" + strings.Repeat("a", 64),
		Unit:           0,
		Offset:         0,
		MaxBytes:       4,
		Representation: "epub-structure/1",
		Part:           borderlinePart,
	}
	res := Result{
		SchemaVersion:    1,
		RepresentationID: "sha256:" + strings.Repeat("b", 64),
		Units:            []Unit{{Index: 0, Member: "ch1.xhtml"}},
	}
	d := document{
		unit:  Unit{Index: 0, Member: "ch1.xhtml"},
		text:  "abcdefghij",
		parts: []Part{{ID: borderlinePart, Start: 0, End: 10}},
	}
	out, err := readStructuredRange(context.Background(), req, res, d)
	if !errors.Is(err, errBudget) || out.Status != "budget_exceeded" {
		t.Fatalf("expected errBudget/budget_exceeded when continuation cursor exceeds 2048 bytes, got status=%q err=%v", out.Status, err)
	}
}

func TestWave73LocateNormalizedStreamingParityAndTruncation(t *testing.T) {
	ctx := context.Background()
	sample := strings.NewReplacer(
		`\u201c`, "\u201c",
		`\u201d`, "\u201d",
		`\u2014`, "\u2014",
		`\u00ad`, "\u00ad",
		`\n`, "\n",
	).Replace(`alpha   \u00ad beta \u201cCurly Quotes\u201d hyph-\n  enated em\u2014dash beta beta `)

	units := []Unit{{Index: 0, Member: "u0.xhtml"}, {Index: 1, Member: "u1.xhtml"}}
	texts := []string{
		sample + " middle " + sample,
		"trailing hyph-\n  enated",
	}
	baseReq := Request{
		SchemaVersion:  1,
		AssetID:        "sha256:" + strings.Repeat("1", 64),
		Representation: "epub-text/2",
		MatchMode:      "normalized",
	}
	repID := "sha256:" + strings.Repeat("2", 64)

	for _, q := range []string{
		`alpha beta "curly quotes" hyphenated em-dash`,
		"hyphenated",
		"beta",
	} {
		req := baseReq
		req.Find = q
		got, err := locateNormalized(ctx, req, Result{SchemaVersion: 1, AssetID: req.AssetID, Representation: req.Representation, RepresentationID: repID}, units, texts)
		if err != nil {
			t.Fatalf("locateNormalized(%q) error: %v", q, err)
		}
		if len(got.Matches) == 0 {
			t.Fatalf("expected matches for %q", q)
		}
		for _, m := range got.Matches {
			sub := texts[m.Unit][m.Start:m.End]
			if !strings.HasPrefix(m.MatchedText, sub) && len(sub) <= maxMatchedPreviewB {
				t.Fatalf("match snippet mismatch for %q: matched=%q span=%q", q, m.MatchedText, sub)
			}
			// Cross-check against normalizeForLocate for each matched span.
			entries, norm := normalizeForLocate(sub)
			qEntries, qNorm := normalizeForLocate(q)
			if norm != qNorm || len(entries) != len(qEntries) {
				t.Fatalf("span %q normalized to %q (want %q)", sub, norm, qNorm)
			}
		}
	}

	// Verify truncation stops cleanly at maxMatches (100).
	var many strings.Builder
	for i := 0; i < maxMatches+15; i++ {
		fmt.Fprintf(&many, "needle %d ", i)
	}
	truncReq := baseReq
	truncReq.Find = "needle"
	truncRes, err := locateNormalized(ctx, truncReq, Result{SchemaVersion: 1, AssetID: truncReq.AssetID, Representation: truncReq.Representation, RepresentationID: repID}, units[:1], []string{many.String()})
	if err != nil {
		t.Fatalf("truncation locateNormalized failed: %v", err)
	}
	if truncRes.Status != "matches_truncated" || len(truncRes.Matches) != maxMatches {
		t.Fatalf("expected matches_truncated with %d matches, got status=%q len=%d", maxMatches, truncRes.Status, len(truncRes.Matches))
	}
}
