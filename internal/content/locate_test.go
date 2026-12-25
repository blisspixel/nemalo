package content

import (
	"context"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNormalizedLocateFoldsAndExactByteSpans(t *testing.T) {
	ctx := context.Background()
	body := `<p>First paragraph ends</p>` +
		`<p>with \u201cCurly   Quotes\u201d and em\u2014dash and co\u00adop.</p>` +
		`<p>PDF hyphen-\nated word on next line.</p>`
	// Unescape the readable \uXXXX literals used to keep source ASCII.
	body = strings.NewReplacer(
		`\u201c`, "\u201c",
		`\u201d`, "\u201d",
		`\u2014`, "\u2014",
		`\u00ad`, "\u00ad",
		`\n`, "\n",
	).Replace(body)

	req := textV2(t, []string{body}, nil)
	req.MaxBytes = 4096

	// 1. Default exact mode misses typographic / line-break differences.
	exactReq := req
	exactReq.Find = `ends with "curly quotes" and em-dash and coop`
	exactRes, err := Get(ctx, exactReq)
	if err != nil || exactRes.Status != "no_matches" || exactRes.MatchMode != "" {
		t.Fatalf("expected exact mode miss, got %+v err=%v", exactRes, err)
	}

	// 2. Normalized mode locates the exact source span and reports applied folds.
	normReq := exactReq
	normReq.MatchMode = "normalized"
	normRes, err := Get(ctx, normReq)
	if err != nil || normRes.Status != "matches_found" || normRes.MatchMode != "normalized" || len(normRes.Matches) != 1 {
		t.Fatalf("normalized locate failed: %+v err=%v", normRes, err)
	}
	m := normRes.Matches[0]
	if !strings.HasPrefix(m.MatchedText, "ends\nwith \u201cCurly   Quotes\u201d") || !strings.HasSuffix(m.MatchedText, "co\u00adop") {
		t.Fatalf("unexpected MatchedText: %q", m.MatchedText)
	}
	if got := strings.Join(m.AppliedFolds, ","); got != "case,whitespace,quotes,dashes,soft_hyphen" {
		t.Fatalf("applied folds = %q, want case,whitespace,quotes,dashes,soft_hyphen", got)
	}
	// Continuation cursor points back to exact real source bytes.
	readBack, err := Get(ctx, Request{SchemaVersion: 1, Catalog: req.Catalog, Root: req.Root, AssetID: req.AssetID, Cursor: m.Cursor, MaxBytes: m.End - m.Start})
	if err != nil || readBack.Text != m.MatchedText || readBack.Locator.Start != m.Start {
		t.Fatalf("cursor readback mismatch: %+v vs match %+v err=%v", readBack, m, err)
	}
	if !strings.Contains(strings.Join(normRes.Limitations, " "), "Normalized locate") {
		t.Fatalf("missing normalized limitation disclosure: %+v", normRes.Limitations)
	}

	// 3. Line-end hyphen fold across CRLF/LF + indentation, while em-dash before
	// newline does NOT delete the em-dash.
	hyphReq := normReq
	hyphReq.Find = "hyphenated word"
	hyphRes, err := Get(ctx, hyphReq)
	if err != nil || len(hyphRes.Matches) != 1 || hyphRes.Matches[0].MatchedText != "hyphen-\nated word" || strings.Join(hyphRes.Matches[0].AppliedFolds, ",") != "line_end_hyphen" {
		t.Fatalf("line_end_hyphen locate failed: %+v err=%v", hyphRes, err)
	}

	// 4. Invalid match mode rejected cleanly.
	bad := normReq
	bad.MatchMode = "fuzzy"
	if err := bad.Validate(); err == nil {
		t.Fatal("expected invalid match mode refusal")
	}
	noFind := Request{SchemaVersion: 1, Catalog: req.Catalog, Root: req.Root, AssetID: req.AssetID, MaxBytes: 4096, MatchMode: "normalized"}
	if err := noFind.Validate(); err == nil {
		t.Fatal("expected match mode without find refusal")
	}
}

func TestNormalizedLocateHandlesEmptyNormalizedQueryAndAdversarialWhitespace(t *testing.T) {
	ctx := context.Background()
	text := "alpha" + strings.Repeat(" ", 5000) + "beta"
	res, err := locate(ctx, Request{
		AssetID:        "sha256:" + strings.Repeat("0", 64),
		Representation: "epub-text/2",
		Find:           "alpha beta",
		MatchMode:      "normalized",
	}, Result{Extractor: TextExtractorV2, Representation: "epub-text/2", RepresentationID: "sha256:" + strings.Repeat("1", 64), Units: []Unit{{Index: 0, Member: "a.xhtml"}}}, []Unit{{Index: 0, Member: "a.xhtml"}}, []string{text})
	if err != nil || len(res.Matches) != 1 {
		t.Fatalf("adversarial whitespace locate failed: %+v err=%v", res, err)
	}
	if len(res.Matches[0].MatchedText) > maxMatchedPreviewB {
		t.Fatalf("matched preview exceeded bound: %d", len(res.Matches[0].MatchedText))
	}
	if res.Matches[0].End-res.Matches[0].Start != len(text) {
		t.Fatalf("expected exact source span %d, got %d..%d", len(text), res.Matches[0].Start, res.Matches[0].End)
	}

	// Query that normalizes to empty yields clean no_matches without panicking.
	emptyRes, err := locate(ctx, Request{
		AssetID:        "sha256:" + strings.Repeat("0", 64),
		Representation: "epub-text/2",
		Find:           "\u00ad   \u00ad",
		MatchMode:      "normalized",
	}, Result{Extractor: TextExtractorV2, Representation: "epub-text/2", Units: []Unit{{Index: 0}}}, []Unit{{Index: 0}}, []string{text})
	if err != nil || emptyRes.Status != "no_matches" || len(emptyRes.Matches) != 0 {
		t.Fatalf("empty normalized query failed: %+v err=%v", emptyRes, err)
	}
}

func FuzzNormalizedLocate(f *testing.F) {
	f.Add("Hello \u201cWorld\u201d\nhyphen-\n  ated co\u00adop en\u2013dash.", `"hello world" hyphenated coop en-dash`)
	f.Add("Simple ASCII text", "ascii")
	f.Add("\u00ad---\r\n   ", "-")
	f.Fuzz(func(t *testing.T, source, query string) {
		if len(source) > 16384 || len(query) > 1000 || !utf8.ValidString(source) || !utf8.ValidString(query) {
			t.Skip()
		}
		res, err := locate(context.Background(), Request{
			AssetID:        "sha256:" + strings.Repeat("0", 64),
			Representation: "epub-text/2",
			Find:           query,
			MatchMode:      "normalized",
		}, Result{Extractor: TextExtractorV2, Representation: "epub-text/2", RepresentationID: "sha256:" + strings.Repeat("1", 64), Units: []Unit{{Index: 0, Member: "u.xhtml"}}}, []Unit{{Index: 0, Member: "u.xhtml"}}, []string{source})
		if err != nil {
			t.Fatal(err)
		}
		for _, m := range res.Matches {
			if m.Start < 0 || m.End < m.Start || m.End > len(source) {
				t.Fatalf("invalid match byte bounds %d..%d in len %d", m.Start, m.End, len(source))
			}
			if !utf8.RuneStart(source[m.Start]) || (m.End < len(source) && !utf8.RuneStart(source[m.End])) {
				t.Fatalf("match bounds split UTF-8 rune: %d..%d", m.Start, m.End)
			}
			if len(m.MatchedText) > maxMatchedPreviewB || !utf8.ValidString(m.MatchedText) {
				t.Fatalf("invalid matched preview: %q", m.MatchedText)
			}
		}
	})
}
