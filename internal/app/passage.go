package app

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

// Tests lower these to page inside one request. Production opens at most
// eight holdings and finishes a normal asset up to content.MaxEPUBUnits
// (2048) reading-order documents in slices of passageUnitLimit.
var (
	passageOpenLimit   = 8
	passageUnitLimit   = 512
	passageHoldingCap  = 2000
	passageExplicitCap = 100
	passageTextCap     = 1 << 20
)

// PassageRequest is one page of a library passage search. Holdings and
// Collection are mutually exclusive. An empty selection is the filtered
// library. Continuation is this search's own token, not a content cursor.
type PassageRequest struct {
	Library      string
	Query        string
	Format       string
	Status       string
	Language     string
	Holdings     []string
	Collection   string
	Limit        int
	Continuation string
}

// PassageResult is one page. Complete is true only when every selected
// holding was fully searched and nothing on this page or an earlier page was
// incomplete. Hits and Coverage are empty slices when there are none.
type PassageResult struct {
	SchemaVersion   int               `json:"schema_version"`
	Status          string            `json:"status"`
	Complete        bool              `json:"complete"`
	Query           string            `json:"query"`
	Terms           []string          `json:"terms"`
	LibraryID       string            `json:"library_id,omitempty"`
	Library         string            `json:"library"`
	Hits            []PassageHit      `json:"hits"`
	Coverage        []PassageCoverage `json:"coverage"`
	Searched        int               `json:"searched"`
	Deferred        int               `json:"deferred"`
	LanguageUnknown int               `json:"language_unknown,omitempty"`
	Continuation    string            `json:"continuation,omitempty"`
	Limitations     []string          `json:"limitations"`
}

// PassageHit is one matching EPUB document or PDF page. The cursor reads
// that passage back through content read. Schema version 1 is a contract root.
type PassageHit struct {
	SchemaVersion    int    `json:"schema_version"`
	AssetID          string `json:"asset_id"`
	Format           string `json:"format"`
	Title            string `json:"title,omitempty"`
	Representation   string `json:"representation"`
	Extractor        string `json:"extractor"`
	RepresentationID string `json:"representation_id"`
	Unit             int    `json:"unit"`
	PageLabel        string `json:"page_label,omitempty"`
	Start            int    `json:"start"`
	End              int    `json:"end"`
	ExcerptStart     int    `json:"excerpt_start"`
	ExcerptEnd       int    `json:"excerpt_end"`
	Excerpt          string `json:"excerpt"`
	Cursor           string `json:"cursor"`
}

// PassageCoverage is one finished holding, or a collection item that is not
// a holding. It is not a contract root.
type PassageCoverage struct {
	AssetID string `json:"asset_id,omitempty"`
	Format  string `json:"format,omitempty"`
	Outcome string `json:"outcome"`
	Detail  string `json:"detail,omitempty"`
}

type passageCursor struct {
	SchemaVersion  int      `json:"schema_version"`
	Digest         string   `json:"digest"`
	Query          string   `json:"query"`
	Format         string   `json:"format"`
	Status         string   `json:"status"`
	Language       string   `json:"language"`
	Holdings       []string `json:"holdings"`
	CollectionSHA  string   `json:"collection_sha256"`
	Asset          int      `json:"asset"`
	Unit           int      `json:"unit"`
	Gaps           bool     `json:"gaps"`
	SawText        bool     `json:"saw_text,omitempty"`
	SawTruncated   bool     `json:"saw_truncated,omitempty"`
	SawUnsupported bool     `json:"saw_unsupported,omitempty"`
	Open           bool     `json:"open"`
	Matched        bool     `json:"matched"`
}

type passageSelection struct {
	libraryID      string
	library        string
	language       string
	unknown        int
	format, status string
	collectionSHA  string
	requested      []string
	holdings       []library.Holding
	extras         []PassageCoverage
}

// SearchPassages finds whole words in extracted EPUB and PDF text. It writes
// nothing, calls no network, and records no reading. Audio and other formats
// are coverage, not opened files.
func (s Service) SearchPassages(ctx context.Context, req PassageRequest) (PassageResult, error) {
	trimmed, terms, err := content.ParsePassageQuery(req.Query)
	if err != nil {
		return PassageResult{}, err
	}
	format, status := req.Format, req.Status
	if format == "" {
		format = "all"
	}
	if status == "" {
		status = "all"
	}
	limit := req.Limit
	if limit == 0 {
		limit = 10
	}
	if err := validatePassageRequest(req, format, status, limit); err != nil {
		return PassageResult{}, err
	}
	var cursor *passageCursor
	if req.Continuation != "" {
		parsed, err := parsePassageCursor(req.Continuation)
		if err != nil {
			return PassageResult{}, err
		}
		cursor = &parsed
	}
	base := func(status string) PassageResult {
		return PassageResult{SchemaVersion: 1, Status: status, Query: trimmed, Terms: terms, Hits: []PassageHit{}, Coverage: []PassageCoverage{}, Limitations: passageLimitations()}
	}
	if ctx.Err() != nil {
		return base("cancelled"), ctx.Err()
	}
	selection, err := loadPassageSelection(ctx, req, format, status)
	if err != nil {
		if ctx.Err() != nil {
			out := base("cancelled")
			return out, ctx.Err()
		}
		return PassageResult{}, err
	}
	out := base("")
	out.LibraryID, out.Library = selection.libraryID, selection.library
	out.LanguageUnknown = selection.unknown
	digest := passageDigest(selection)
	requested := selection.requested
	if cursor != nil {
		if cursor.Query != trimmed || cursor.Format != selection.format || cursor.Status != selection.status || cursor.Language != selection.language || cursor.CollectionSHA != selection.collectionSHA || !slices.Equal(cursor.Holdings, requested) || cursor.Digest != digest {
			out.Status = "stale_selection"
			return out, nil
		}
		if cursor.Asset > len(selection.holdings) || cursor.Unit < 0 {
			return PassageResult{}, errors.New("passage continuation is outside this selection")
		}
		if cursor.Asset == len(selection.holdings) {
			return passageTail(out, *cursor), nil
		}
	}
	start := passageCursor{Asset: 0, Unit: 0}
	if cursor != nil {
		start = *cursor
	}
	return s.scanPassages(ctx, out, selection, terms, limit, start, digest, requested)
}

func validatePassageRequest(req PassageRequest, format, status string, limit int) error {
	if strings.TrimSpace(req.Library) == "" {
		return errors.New("passage search needs a library")
	}
	if len(req.Holdings) > 0 && req.Collection != "" {
		return errors.New("passage search accepts holdings or a collection, not both")
	}
	if limit < 1 || limit > 20 {
		return errors.New("passage search limit must be 1 to 20")
	}
	if !library.ValidFormatFilter(format) {
		return errors.New("format filter must be all or a held format")
	}
	if !library.ValidStatusFilter(status) {
		return errors.New("status filter must be all, checked, or review")
	}
	if len(req.Holdings) > passageExplicitCap {
		return fmt.Errorf("passage search accepts at most %d holdings", passageExplicitCap)
	}
	seen := map[string]bool{}
	for _, id := range req.Holdings {
		if !passageAssetID(id) {
			return errors.New("a holding ID must be sha256: and 64 lowercase hex digits")
		}
		if seen[id] {
			return errors.New("a holding ID is listed twice")
		}
		seen[id] = true
	}
	return nil
}

func passageAssetID(id string) bool {
	if len(id) != 71 || !strings.HasPrefix(id, "sha256:") {
		return false
	}
	b, err := hex.DecodeString(id[7:])
	return err == nil && len(b) == 32 && hex.EncodeToString(b) == id[7:]
}

func loadPassageSelection(ctx context.Context, req PassageRequest, format, status string) (passageSelection, error) {
	var sel passageSelection
	var extras []PassageCoverage
	var wanted map[string]bool
	if req.Collection != "" {
		state, err := library.CollectionStatus(ctx, req.Library, req.Collection)
		if err != nil {
			return sel, err
		}
		sel.collectionSHA = state.SHA256
		wanted = map[string]bool{}
		for _, item := range state.Items {
			switch item.Status {
			case library.CollectionHeld, library.CollectionInReview:
				addPassageIDs(wanted, item.Holdings)
			case library.CollectionIncomplete:
				extras = append(extras, PassageCoverage{Outcome: "incomplete", Detail: "recording_incomplete"})
				addPassageIDs(wanted, item.Holdings)
			default:
				extras = append(extras, PassageCoverage{Outcome: "not_held", Detail: passageItemDetail(item.Item)})
			}
		}
		if len(wanted) > passageExplicitCap {
			return sel, fmt.Errorf("passage search accepts at most %d collection holdings", passageExplicitCap)
		}
	}
	page, holdings, err := listPassageHoldings(ctx, req.Library, format, status, req.Language)
	if err != nil {
		return sel, err
	}
	sel.libraryID, sel.library = page.LibraryID, page.Library
	sel.language, sel.unknown = page.Language, page.LanguageUnknown
	sel.format, sel.status = format, status
	if req.Language != "" {
		sel.language = page.Language
	}
	switch {
	case len(req.Holdings) > 0:
		exists, err := passageExistence(ctx, req.Library, format, status, req.Language, holdings)
		if err != nil {
			return sel, err
		}
		selected := make([]library.Holding, 0, len(req.Holdings))
		seen := map[string]bool{}
		for _, h := range holdings {
			if slices.Contains(req.Holdings, h.ID) && !seen[h.ID] {
				selected = append(selected, h)
				seen[h.ID] = true
			}
		}
		for _, id := range req.Holdings {
			if _, ok := exists[id]; !ok {
				extras = append(extras, PassageCoverage{AssetID: id, Outcome: "not_held", Detail: "not_in_library"})
			}
		}
		sel.holdings = selected
		copied := append([]string{}, req.Holdings...)
		slices.Sort(copied)
		sel.requested = copied
	case wanted != nil:
		selected := make([]library.Holding, 0, len(wanted))
		for _, h := range holdings {
			if wanted[h.ID] {
				selected = append(selected, h)
			}
		}
		sel.holdings = selected
		sel.requested = []string{}
	default:
		sel.holdings = holdings
		sel.requested = []string{}
	}
	sel.extras = extras
	if sel.requested == nil {
		sel.requested = []string{}
	}
	return sel, nil
}

func addPassageIDs(wanted map[string]bool, ids []string) {
	for _, id := range ids {
		wanted[id] = true
	}
}

func passageItemDetail(item library.CollectionItem) string {
	name := item.File
	if name == "" {
		name = item.Recording
	}
	return item.Source + " " + name
}

func listPassageHoldings(ctx context.Context, directory, format, status, language string) (library.ManagedPage, []library.Holding, error) {
	var page library.ManagedPage
	var all []library.Holding
	for offset := 0; ; offset += 100 {
		got, err := library.FindManagedFiltered(ctx, directory, library.ManagedFilter{Format: format, Status: status, Language: language, Limit: 100, Offset: offset})
		if err != nil {
			return got, nil, err
		}
		if offset == 0 {
			page = got
			if got.Total > passageHoldingCap {
				return got, nil, fmt.Errorf("passage search accepts at most %d holdings", passageHoldingCap)
			}
		}
		all = append(all, got.Holdings...)
		if len(got.Holdings) == 0 || offset+len(got.Holdings) >= got.Total {
			break
		}
	}
	if all == nil {
		all = []library.Holding{}
	}
	return page, all, nil
}

// passageExistence reports which explicit IDs are holdings, whether or not
// they pass the filters. An ID that exists and fails a filter is omitted. An
// ID that does not exist is not_held. A library over the cap is an error even
// for one named holding.
func passageExistence(ctx context.Context, directory, format, status, language string, filtered []library.Holding) (map[string]struct{}, error) {
	if format == "all" && status == "all" && language == "" {
		exists := make(map[string]struct{}, len(filtered))
		for _, h := range filtered {
			exists[h.ID] = struct{}{}
		}
		return exists, nil
	}
	_, all, err := listPassageHoldings(ctx, directory, "all", "all", "")
	if err != nil {
		return nil, err
	}
	exists := make(map[string]struct{}, len(all))
	for _, h := range all {
		exists[h.ID] = struct{}{}
	}
	return exists, nil
}

func passageDigest(sel passageSelection) string {
	var b bytes.Buffer
	write := func(s string) {
		fmt.Fprintf(&b, "%d:%s\n", len(s), s)
	}
	write(sel.libraryID)
	write(sel.format)
	write(sel.status)
	write(sel.language)
	write(sel.collectionSHA)
	fmt.Fprintf(&b, "%d\n", len(sel.requested))
	for _, id := range sel.requested {
		write(id)
	}
	fmt.Fprintf(&b, "%d\n", len(sel.holdings))
	for _, h := range sel.holdings {
		write(h.ID)
		write(h.SHA256)
		fmt.Fprintf(&b, "%d\n", h.Bytes)
		write(h.Format)
		write(h.Status)
	}
	sum := sha256.Sum256(b.Bytes())
	return hex.EncodeToString(sum[:])
}

func passageTail(out PassageResult, cursor passageCursor) PassageResult {
	switch {
	case cursor.Open:
		out.Status, out.Complete = "partial", false
	case cursor.Matched:
		out.Status, out.Complete = "matches_found", true
	default:
		out.Status, out.Complete = "no_matches", true
	}
	return out
}

func (s Service) scanPassages(ctx context.Context, out PassageResult, sel passageSelection, terms []string, limit int, start passageCursor, digest string, requested []string) (PassageResult, error) {
	open := start.Open
	matched := start.Matched
	if start.Asset == 0 && start.Unit == 0 {
		for _, extra := range sel.extras {
			out.Coverage = append(out.Coverage, extra)
			open = true
		}
	}
	next := start.Asset
	unit := start.Unit
	paused := false
	opened := 0
	for next < len(sel.holdings) {
		if err := ctx.Err(); err != nil {
			out.Status = "cancelled"
			out.Deferred = len(sel.holdings) - next
			return out, err
		}
		holding := sel.holdings[next]
		representation, text := passageRepresentation(holding.Format)
		if !text {
			out.Coverage = append(out.Coverage, PassageCoverage{AssetID: holding.ID, Format: holding.Format, Outcome: "unsupported"})
			open = true
			next++
			unit = 0
			continue
		}
		if opened >= passageOpenLimit {
			break
		}
		opened++
		sameAsset := next == start.Asset
		scanned, err := s.scanPassageHolding(ctx, sel.library, sel.libraryID, holding, representation, terms, limit-len(out.Hits), unit,
			start.Gaps && sameAsset, start.SawText && sameAsset, start.SawTruncated && sameAsset, start.SawUnsupported && sameAsset)
		if err != nil {
			out.Hits = append(out.Hits, scanned.hits...)
			out.Status = "cancelled"
			out.Deferred = len(sel.holdings) - next
			return out, err
		}
		out.Hits = append(out.Hits, scanned.hits...)
		if len(scanned.hits) > 0 {
			matched = true
		}
		if !scanned.finished {
			unit = scanned.nextUnit
			paused = true
			start.Gaps = scanned.gaps
			start.SawText = scanned.sawText
			start.SawTruncated = scanned.sawTruncated
			start.SawUnsupported = scanned.sawUnsupported
			break
		}
		out.Coverage = append(out.Coverage, scanned.coverage)
		if passageSearched(scanned.coverage.Outcome) {
			out.Searched++
		}
		if passageOpens(scanned.coverage.Outcome) {
			open = true
		}
		next++
		unit = 0
		if len(out.Hits) >= limit {
			break
		}
	}
	out.Deferred = len(sel.holdings) - next
	finishedAll := !paused && next >= len(sel.holdings)
	out.Complete = finishedAll && !open
	switch {
	case len(out.Hits) > 0:
		out.Status = "matches_found"
	case out.Complete && matched:
		out.Status = "matches_found"
	case out.Complete:
		out.Status = "no_matches"
	default:
		out.Status = "partial"
	}
	if !finishedAll {
		token := passageCursor{
			SchemaVersion: 1, Digest: digest, Query: out.Query, Format: sel.format, Status: sel.status,
			Language: sel.language, Holdings: requested, CollectionSHA: sel.collectionSHA,
			Asset: next, Unit: unit, Gaps: start.Gaps && paused,
			SawText: start.SawText && paused, SawTruncated: start.SawTruncated && paused, SawUnsupported: start.SawUnsupported && paused,
			Open: open, Matched: matched,
		}
		if !paused {
			token.Unit = 0
			token.Gaps = false
			token.SawText = false
			token.SawTruncated = false
			token.SawUnsupported = false
		}
		encoded, err := encodePassageCursor(token)
		if err != nil {
			return PassageResult{}, err
		}
		out.Continuation = encoded
	}
	return out, nil
}

func passageRepresentation(format string) (string, bool) {
	switch format {
	case "epub":
		return "epub-text/2", true
	case "pdf":
		return "pdf-text/1", true
	default:
		return "", false
	}
}

func passageSearched(outcome string) bool {
	switch outcome {
	case "searched", "searched_with_gaps", "no_text_layer", "incomplete", "missing", "failed", "budget":
		return true
	default:
		return false
	}
}

func passageOpens(outcome string) bool {
	return outcome != "searched" && outcome != ""
}

type passageScan struct {
	hits           []PassageHit
	coverage       PassageCoverage
	finished       bool
	nextUnit       int
	gaps           bool
	sawText        bool
	sawTruncated   bool
	sawUnsupported bool
}

func (s Service) scanPassageHolding(ctx context.Context, libraryDir, libraryID string, holding library.Holding, representation string, terms []string, room, startUnit int, gapsIn, sawTextIn, sawTruncatedIn, sawUnsupportedIn bool) (passageScan, error) {
	scan := passageScan{hits: []PassageHit{}, coverage: PassageCoverage{AssetID: holding.ID, Format: holding.Format}}
	asset := library.Asset{
		ID:     holding.ID,
		SHA256: holding.SHA256,
		Bytes:  holding.Bytes,
		Locations: []library.Location{{
			Path:          filepath.FromSlash(holding.Path),
			CandidateKind: "managed_holding",
		}},
	}
	book, listed, err := content.LoadPassageBook(ctx, content.Request{
		SchemaVersion:  1,
		Catalog:        libraryDir,
		Root:           libraryDir,
		AssetID:        holding.ID,
		Representation: representation,
		UnitsOnly:      true,
		MaxBytes:       4096,
	}, content.PassageBookOptions{
		Cache:     s.DerivationCache,
		Asset:     &asset,
		CatalogID: libraryID,
	})
	if outcome, detail, halt := classifyPassage(ctx, listed, err); halt != nil || outcome != "" {
		if halt != nil {
			return scan, halt
		}
		scan.finished = true
		scan.coverage.Outcome, scan.coverage.Detail = outcome, detail
		return scan, nil
	}
	if listed.Status != "units_available" || book.RepresentationID == "" {
		scan.finished = true
		scan.coverage.Outcome, scan.coverage.Detail = "failed", passageDetail(listed.Status)
		return scan, nil
	}
	if startUnit > len(book.Units) {
		startUnit = len(book.Units)
	}
	title := ""
	if len(holding.Titles) > 0 {
		title = holding.Titles[0]
	}
	rep := book.Representation
	if rep == "" {
		rep = representation
	}
	sawText, sawNoText, sawGaps := sawTextIn, false, gapsIn || book.SkippedSpine > 0
	sawTruncated, sawUnsupported := sawTruncatedIn, sawUnsupportedIn
	examined := 0
	for i := startUnit; i < len(book.Units); i++ {
		if examined >= passageUnitLimit {
			scan.nextUnit = i
			scan.gaps = sawGaps || sawNoText
			scan.sawText = sawText
			scan.sawTruncated = sawTruncated
			scan.sawUnsupported = sawUnsupported
			return scan, nil
		}
		examined++
		unit := book.Units[i]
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
		if len(unit.Text) > passageTextCap {
			sawTruncated = true
			continue
		}
		sawText = true
		if room <= 0 {
			continue
		}
		span, ok, err := content.MatchPassageContext(ctx, unit.Text, terms)
		if err != nil {
			return scan, err
		}
		if !ok {
			continue
		}
		token, err := content.TextCursor(holding.ID, rep, book.RepresentationID, unit.Index, span.Start)
		if err != nil {
			scan.finished = true
			scan.coverage.Outcome, scan.coverage.Detail = "failed", "content_error"
			return scan, nil
		}
		scan.hits = append(scan.hits, PassageHit{
			SchemaVersion: 1, AssetID: holding.ID, Format: holding.Format, Title: title,
			Representation: rep, Extractor: book.Extractor, RepresentationID: book.RepresentationID,
			Unit: unit.Index, PageLabel: unit.PageLabel, Start: span.Start, End: span.End,
			ExcerptStart: span.ExcerptStart, ExcerptEnd: span.ExcerptEnd, Excerpt: span.Excerpt, Cursor: token,
		})
		room--
	}
	scan.finished = true
	scan.gaps = sawGaps || sawNoText
	switch {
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

// classifyPassage turns one content call into coverage. Only the caller's
// context is cancellation. The content deadline, while that context is still
// active, is a budget for this holding.
func classifyPassage(parent context.Context, got content.Result, err error) (outcome, detail string, halt error) {
	if parent.Err() != nil {
		return "", "", parent.Err()
	}
	if err == nil {
		return "", "", nil
	}
	switch {
	case got.Status == "missing_asset" || errors.Is(err, os.ErrNotExist):
		return "missing", "missing_asset", nil
	case got.Status == "budget_exceeded" || errors.Is(err, context.DeadlineExceeded):
		if got.Budget != nil {
			return "budget", fmt.Sprintf("%s %d exceeds limit %d", got.Budget.Budget, got.Budget.Observed, got.Budget.Limit), nil
		}
		return "budget", "budget_exceeded", nil
	case got.Status == "cancelled":
		return "budget", "content_deadline", nil
	default:
		return "failed", passageDetail(got.Status), nil
	}
}

func passageDetail(status string) string {
	switch status {
	case "not_in_library", "unit_truncated", "unsupported_unit", "missing_asset", "budget_exceeded", "content_deadline", "content_error",
		"unsupported_extraction", "malformed_content", "changed_source", "unavailable", "stale_reference", "invalid_request":
		return status
	default:
		return "content_error"
	}
}

func passageLimitations() []string {
	return []string{
		"Words match with Unicode simple case fold. This is not NFKC, mark stripping, stemming, or full case fold, so ß does not match ss and İ does not match i.",
		"Every word must occur as a whole word in the same EPUB document or PDF page. One hit is returned for each matching unit.",
		"The excerpt is an exact substring of extracted text. A span wider than 240 bytes is clipped, so the excerpt can be shorter than the span.",
		"Only epub-text/2 and pdf-text/1 are searched. There is no OCR, audio transcription, model, network call, or index.",
		"complete false means this result is not an exhaustive search and is not an unqualified not-found.",
		"A hit cursor opens in content read. Search writes nothing and records no reading.",
	}
}

func parsePassageCursor(token string) (passageCursor, error) {
	var c passageCursor
	b, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil {
		return c, errors.New("invalid passage continuation encoding")
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, errors.New("invalid passage continuation encoding")
	}
	if c.Holdings == nil {
		c.Holdings = []string{}
	}
	canonical, err := json.Marshal(c)
	if err != nil || !bytes.Equal(b, canonical) || base64.RawURLEncoding.EncodeToString(canonical) != token || c.SchemaVersion != 1 || c.Asset < 0 || c.Unit < 0 || c.Digest == "" || c.Query == "" {
		return c, errors.New("invalid passage continuation schema or fields")
	}
	return c, nil
}

func encodePassageCursor(c passageCursor) (string, error) {
	if c.Holdings == nil {
		c.Holdings = []string{}
	}
	b, err := json.Marshal(c)
	if err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}
