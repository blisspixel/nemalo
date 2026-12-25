package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
)

// legacyScanPassageHolding reproduces the pre-Wave-34 per-chunk s.Content loop
// so differential tests prove identical PassageResult JSON against single-pass
// content.LoadPassageBook.
func (s Service) legacyScanPassageHolding(ctx context.Context, libraryDir string, holding library.Holding, representation string, terms []string, room, startUnit int, gapsIn bool) (passageScan, error) {
	scan := passageScan{hits: []PassageHit{}, coverage: PassageCoverage{AssetID: holding.ID, Format: holding.Format}}
	listed, err := s.Content(ctx, content.Request{SchemaVersion: 1, Catalog: libraryDir, Root: libraryDir, AssetID: holding.ID, Representation: representation, UnitsOnly: true, MaxBytes: 4096})
	if outcome, detail, halt := classifyPassage(ctx, listed, err); halt != nil || outcome != "" {
		if halt != nil {
			return scan, halt
		}
		scan.finished = true
		scan.coverage.Outcome, scan.coverage.Detail = outcome, detail
		return scan, nil
	}
	if listed.Status != "units_available" || listed.RepresentationID == "" {
		scan.finished = true
		scan.coverage.Outcome, scan.coverage.Detail = "failed", passageDetail(listed.Status)
		return scan, nil
	}
	if startUnit > len(listed.Units) {
		startUnit = len(listed.Units)
	}
	title := ""
	if len(holding.Titles) > 0 {
		title = holding.Titles[0]
	}
	rep := listed.Representation
	if rep == "" {
		rep = representation
	}
	sawText, sawNoText, sawGaps := false, false, gapsIn
	sawTruncated, sawUnsupported := false, false
	budgetDetail, failDetail := "", ""
	sawBudget, sawFailed, sawMissing := false, false, false
	examined := 0
	for i := startUnit; i < len(listed.Units); i++ {
		if examined >= passageUnitLimit {
			scan.nextUnit = i
			scan.gaps = sawGaps || sawNoText
			scan.sawText = sawText
			scan.sawTruncated = sawTruncated
			scan.sawUnsupported = sawUnsupported
			return scan, nil
		}
		examined++
		unit := listed.Units[i]
		switch unit.Extraction {
		case "no_text_layer":
			sawNoText = true
			sawGaps = true
			continue
		case "unsupported_document":
			sawUnsupported = true
			continue
		}
		if unit.KnownGaps > 0 || unit.Extraction == "supported_text_with_gaps" {
			sawGaps = true
		}
		text, truncated, readGaps, outcome, detail, halt := s.legacyPassageUnitText(ctx, libraryDir, holding.ID, representation, unit.Index)
		if halt != nil {
			return scan, halt
		}
		if readGaps {
			sawGaps = true
		}
		switch outcome {
		case "budget":
			sawBudget, budgetDetail = true, detail
		case "missing":
			sawMissing = true
		case "failed":
			sawFailed, failDetail = true, detail
		default:
			if truncated {
				sawTruncated = true
				continue
			}
			sawText = true
			if room <= 0 {
				continue
			}
			span, ok := content.MatchPassage(text, terms)
			if !ok {
				continue
			}
			token, err := content.TextCursor(holding.ID, rep, listed.RepresentationID, unit.Index, span.Start)
			if err != nil {
				sawFailed, failDetail = true, "content_error"
				break
			}
			scan.hits = append(scan.hits, PassageHit{
				SchemaVersion: 1, AssetID: holding.ID, Format: holding.Format, Title: title,
				Representation: rep, Extractor: listed.Extractor, RepresentationID: listed.RepresentationID,
				Unit: unit.Index, PageLabel: unit.PageLabel, Start: span.Start, End: span.End,
				ExcerptStart: span.ExcerptStart, ExcerptEnd: span.ExcerptEnd, Excerpt: span.Excerpt, Cursor: token,
			})
			room--
			continue
		}
		break
	}
	scan.finished = true
	scan.gaps = sawGaps || sawNoText
	switch {
	case sawBudget:
		scan.coverage.Outcome, scan.coverage.Detail = "budget", budgetDetail
	case sawFailed:
		scan.coverage.Outcome, scan.coverage.Detail = "failed", failDetail
	case sawMissing:
		scan.coverage.Outcome, scan.coverage.Detail = "missing", "missing_asset"
	case sawTruncated || sawUnsupported:
		scan.coverage.Outcome = "incomplete"
		scan.coverage.Detail = "unit_truncated"
		if sawUnsupported {
			scan.coverage.Detail = "unsupported_unit"
		}
	case !sawText && sawNoText:
		scan.coverage.Outcome = "no_text_layer"
	case sawGaps || sawNoText:
		scan.coverage.Outcome = "searched_with_gaps"
	default:
		scan.coverage.Outcome = "searched"
	}
	return scan, nil
}

func (s Service) legacyPassageUnitText(ctx context.Context, libraryDir, asset, representation string, unit int) (string, bool, bool, string, string, error) {
	var b strings.Builder
	offset := 0
	gaps := false
	for {
		got, err := s.Content(ctx, content.Request{SchemaVersion: 1, Catalog: libraryDir, Root: libraryDir, AssetID: asset, Representation: representation, Unit: unit, Offset: offset, MaxBytes: 65536})
		if outcome, detail, halt := classifyPassage(ctx, got, err); halt != nil || outcome != "" {
			return "", false, gaps, outcome, detail, halt
		}
		if len(got.Gaps) > 0 {
			gaps = true
		}
		if b.Len()+len(got.Text) > passageTextCap {
			return "", true, gaps, "", "", nil
		}
		b.WriteString(got.Text)
		if got.EndOfUnit {
			return b.String(), false, gaps, "", "", nil
		}
		if got.Locator == nil || got.Locator.End <= offset {
			return "", false, gaps, "failed", "content_error", nil
		}
		offset = got.Locator.End
	}
}

func TestPassageDifferentialAgainstChunkedContent(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	largeBody := strings.Repeat("alpha beta gamma delta ", 4000) // >64 KiB, spans chunks
	holdAppBook(t, ctx, root, "mixed.epub", epubWithDocuments(
		"First chapter with kelpwort and an omitted <img src=\"img.png\" alt=\"figure\"/> inline.",
		largeBody+" kelpwort near end.",
		"日本語テスト 漢字とひらがな kelpwort.",
	))
	holdAppBook(t, ctx, root, "paper.pdf", pdftest.Pages("", "kelpwort on page one", "second page text"))
	holdAppBook(t, ctx, root, "gap.pdf", gappedPDF("kelpwort beside graphic"))
	holdAppBook(t, ctx, root, "scan.pdf", scannedPDF())
	missing := holdAppBook(t, ctx, root, "gone.epub", epubWithText("kelpwort"))
	if err := os.Remove(filepath.Join(root, filepath.FromSlash(missing.Path))); err != nil {
		t.Fatal(err)
	}

	sUncached := Service{}
	sCached := Service{DerivationCache: content.NewDerivationCache(16 << 20)}

	sel, err := loadPassageSelection(ctx, PassageRequest{Library: root, Query: "kelpwort"}, "all", "all")
	if err != nil {
		t.Fatal(err)
	}
	for _, h := range sel.holdings {
		rep, ok := passageRepresentation(h.Format)
		if !ok {
			continue
		}
		terms := []string{"kelpwort"}
		gotNew, errNew := sUncached.scanPassageHolding(ctx, sel.library, sel.libraryID, h, rep, terms, 10, 0, false, false, false, false)
		gotCached, errCached := sCached.scanPassageHolding(ctx, sel.library, sel.libraryID, h, rep, terms, 10, 0, false, false, false, false)
		gotLegacy, errLegacy := sUncached.legacyScanPassageHolding(ctx, sel.library, h, rep, terms, 10, 0, false)
		if !errors.Is(errNew, errLegacy) || !errors.Is(errCached, errLegacy) {
			t.Fatalf("holding %s errors differ: new=%v cached=%v legacy=%v", h.ID, errNew, errCached, errLegacy)
		}
		if !reflect.DeepEqual(gotNew, gotLegacy) || !reflect.DeepEqual(gotCached, gotLegacy) {
			t.Fatalf("holding %s differential mismatch:\nnew=%+v\ncached=%+v\nlegacy=%+v", h.ID, gotNew, gotCached, gotLegacy)
		}
	}

	// Verify passageUnitLimit pagination parity and passageTextCap truncation parity.
	oldUnit, oldCap := passageUnitLimit, passageTextCap
	passageUnitLimit = 1
	passageTextCap = 128
	t.Cleanup(func() {
		passageUnitLimit = oldUnit
		passageTextCap = oldCap
	})
	for _, h := range sel.holdings {
		rep, ok := passageRepresentation(h.Format)
		if !ok {
			continue
		}
		for startUnit := 0; startUnit < 2; startUnit++ {
			gotNew, _ := sUncached.scanPassageHolding(ctx, sel.library, sel.libraryID, h, rep, []string{"kelpwort"}, 10, startUnit, false, false, false, false)
			gotLegacy, _ := sUncached.legacyScanPassageHolding(ctx, sel.library, h, rep, []string{"kelpwort"}, 10, startUnit, false)
			if !reflect.DeepEqual(gotNew, gotLegacy) {
				t.Fatalf("holding %s startUnit=%d mismatch:\nnew=%+v\nlegacy=%+v", h.ID, startUnit, gotNew, gotLegacy)
			}
		}
	}
}

func TestPassage400UnitsCallCountsAndCacheReuse(t *testing.T) {
	ctx := context.Background()
	root, asset := setupBenchEPUBLibrary(t, 400, 200)

	// Measure one SearchPassages over the 400-unit EPUB: must make 1 journal
	// parse, 1 asset verification read, and 1 EPUB extraction pass (not 401).
	s := Service{}
	jBefore := library.ManagedJournalParseCount()
	vBefore := content.AssetVerifyCount()
	eBefore := content.EPUBExtractCount()

	res, err := s.SearchPassages(ctx, PassageRequest{Library: root, Query: "rarebenchneedle"})
	if err != nil || len(res.Hits) != 1 || !res.Complete {
		t.Fatalf("SearchPassages 400-unit failed: status=%q hits=%d complete=%v err=%v", res.Status, len(res.Hits), res.Complete, err)
	}
	if d := library.ManagedJournalParseCount() - jBefore; d != 1 {
		t.Fatalf("journal parses on 400-unit search = %d, want 1", d)
	}
	if d := content.AssetVerifyCount() - vBefore; d != 1 {
		t.Fatalf("asset verify passes on 400-unit search = %d, want 1", d)
	}
	if d := content.EPUBExtractCount() - eBefore; d != 1 {
		t.Fatalf("EPUB extract passes on 400-unit search = %d, want 1", d)
	}

	// Sequential reads with DerivationCache: 20 reads verify bytes 20 times
	// while extracting the EPUB only once.
	cachedSvc := Service{DerivationCache: content.NewDerivationCache(content.DefaultDerivationCacheBytes)}
	vBefore = content.AssetVerifyCount()
	eBefore = content.EPUBExtractCount()
	cursor := ""
	for i := 0; i < 20; i++ {
		req := content.Request{
			SchemaVersion:    1,
			Catalog:          root,
			Root:             root,
			AssetID:          asset,
			MaxBytes:         128,
			MaxBytesExplicit: true,
			UnitsMode:        "none",
		}
		if cursor == "" {
			req.Unit = 0
		} else {
			req.Cursor = cursor
		}
		got, err := cachedSvc.Content(ctx, req)
		if err != nil {
			t.Fatalf("cached read %d failed: %v", i, err)
		}
		cursor = got.Continuation
	}
	if d := content.AssetVerifyCount() - vBefore; d != 20 {
		t.Fatalf("expected 20 fresh asset verifications, got %d", d)
	}
	if d := content.EPUBExtractCount() - eBefore; d != 1 {
		t.Fatalf("expected 1 EPUB extraction across 20 cached reads, got %d", d)
	}
	if res.Hits[0].Cursor == "" {
		t.Fatal("empty hit cursor")
	}
}
