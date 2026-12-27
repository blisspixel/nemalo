package library

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
	"unicode"

	"github.com/blisspixel/nemalo/internal/safeio"
)

const (
	// NotesStoreSchema identifies a user-owned reading-notes file outside .nemalo.
	NotesStoreSchema        = "nemalo-reading-notes/1"
	NotesImportResultSchema = "nemalo-notes-import/1"
	NotesListResultSchema   = "nemalo-notes-list/1"
	NotesRemoveResultSchema = "nemalo-notes-remove/1"
	NotesPlanPrefix         = "nemalo-notes-import-plan/1"

	LinkConfidenceCorroborated = "corroborated_identifier"
	LinkConfidenceAmbiguous    = "ambiguous_multiple_holdings"
	LinkConfidenceUnmatched    = "unmatched"

	maxNotesFileBytes       = 4 << 20
	maxNotesEntriesPerBatch = 5000
	maxNotesBatches         = 500
	maxNoteQuoteBytes       = 16 << 10
	maxNoteBodyBytes        = 8 << 10
)

// NotesStore is a user-owned portable collection of imported reading-note
// batches kept outside .nemalo.
type NotesStore struct {
	Schema        string      `json:"schema"`
	SchemaVersion int         `json:"schema_version"`
	Batches       []NoteBatch `json:"batches"`
}

// NoteBatch is one imported reading-notes export with exact source hash and
// corroborated identifier linking provenance.
type NoteBatch struct {
	BatchID             string      `json:"batch_id"`
	ImportedAt          string      `json:"imported_at,omitempty"`
	SourceFormat        string      `json:"source_format"`
	SourceSHA256        string      `json:"source_sha256"`
	WorkTitle           string      `json:"work_title"`
	WorkAuthors         []string    `json:"work_authors,omitempty"`
	DeclaredIdentifiers []string    `json:"declared_identifiers"`
	LinkConfidence      string      `json:"link_confidence"`
	AssetID             string      `json:"asset_id,omitempty"`
	MatchedIdentifier   string      `json:"matched_identifier,omitempty"`
	CandidateAssetIDs   []string    `json:"candidate_asset_ids,omitempty"`
	Entries             []NoteEntry `json:"entries"`
}

// NoteEntry is one exported highlight, reader note, or bookmark entry.
type NoteEntry struct {
	Kind      string `json:"kind"`
	Quote     string `json:"quote,omitempty"`
	Note      string `json:"note,omitempty"`
	Chapter   string `json:"chapter,omitempty"`
	Timestamp string `json:"timestamp,omitempty"`
	Location  string `json:"location,omitempty"`
}

// NotesImportRequest previews or applies importing one exported notes file.
type NotesImportRequest struct {
	Input   string
	Output  string
	Library string
	Apply   bool
	Plan    string
}

// NotesImportResult is the preview or applied outcome of importing reading notes.
type NotesImportResult struct {
	Schema          string    `json:"schema"`
	SchemaVersion   int       `json:"schema_version"`
	ApplyRequested  bool      `json:"apply_requested"`
	Applied         bool      `json:"applied"`
	AlreadyRecorded bool      `json:"already_recorded,omitempty"`
	Input           string    `json:"input"`
	Output          string    `json:"output"`
	Library         string    `json:"library,omitempty"`
	LibraryID       string    `json:"library_id,omitempty"`
	Plan            string    `json:"plan,omitempty"`
	Batch           NoteBatch `json:"batch"`
	TotalBatches    int       `json:"total_batches"`
	Durability      string    `json:"durability,omitempty"`
	Limitations     []string  `json:"limitations"`
}

// NoteBatchView pairs a stored batch with current holding presence when a
// library is attached.
type NoteBatchView struct {
	Batch          NoteBatch `json:"batch"`
	HoldingPresent bool      `json:"holding_present"`
}

// NotesListResult lists stored reading-note batches offline.
type NotesListResult struct {
	Schema        string          `json:"schema"`
	SchemaVersion int             `json:"schema_version"`
	Path          string          `json:"path"`
	Library       string          `json:"library,omitempty"`
	LibraryID     string          `json:"library_id,omitempty"`
	TotalBatches  int             `json:"total_batches"`
	Batches       []NoteBatchView `json:"batches"`
	Limitations   []string        `json:"limitations"`
}

// NotesRemoveResult reports removing one imported batch by ID (undo).
type NotesRemoveResult struct {
	Schema        string    `json:"schema"`
	SchemaVersion int       `json:"schema_version"`
	Path          string    `json:"path"`
	Removed       NoteBatch `json:"removed"`
	TotalBatches  int       `json:"total_batches"`
	Durability    string    `json:"durability"`
}

var ErrNotesPlanChanged = errors.New("notes import preview no longer matches the input, output, or library; nothing was written; preview again")

func notesDurability() string {
	if safeio.DirSyncSupported() {
		return "notes file and directory entries synced on writes"
	}
	return "notes file synced on writes; directory-entry power-loss durability depends on filesystem"
}

func notesLimitations() []string {
	return []string{
		"Exported notes are annotations and never establish book ownership, loan entitlement, or full-text validity.",
		"Notes link to a holding only by corroborated edition identifiers (ISBN/DOI), never by title or author strings alone.",
	}
}

func validNoteBatchID(id string) bool {
	return validStateID(id, "notes")
}

func (e NoteEntry) validate() error {
	switch e.Kind {
	case "highlight", "note", "bookmark":
	default:
		return errors.New("notes entry kind must be highlight, note, or bookmark")
	}
	if !validMultiLineText(e.Quote, maxNoteQuoteBytes) {
		return errors.New("notes entry quote exceeds limit or contains invalid text")
	}
	if !validMultiLineText(e.Note, maxNoteBodyBytes) {
		return errors.New("notes entry note exceeds limit or contains invalid text")
	}
	if e.Chapter != "" && !validSingleLineText(e.Chapter, 500) {
		return errors.New("notes entry chapter exceeds limit or contains invalid control bytes")
	}
	if e.Timestamp != "" && !validSingleLineText(e.Timestamp, 64) {
		return errors.New("notes entry timestamp exceeds limit or contains invalid control bytes")
	}
	if e.Location != "" && !validSingleLineText(e.Location, 256) {
		return errors.New("notes entry location exceeds limit or contains invalid control bytes")
	}
	if e.Quote == "" && e.Note == "" && e.Kind != "bookmark" {
		return errors.New("highlight or note entry must include quote or note text")
	}
	return nil
}

func (b NoteBatch) validate() error {
	if !validNoteBatchID(b.BatchID) {
		return errors.New("notes batch requires a valid notes: identifier")
	}
	if b.SourceFormat != "libby-reading-journey" && b.SourceFormat != NotesStoreSchema && b.SourceFormat != "koreader_json" {
		return errors.New("notes batch source_format is unsupported")
	}
	if !validHash(b.SourceSHA256) {
		return errors.New("notes batch requires a valid source_sha256")
	}
	if !validSingleLineText(b.WorkTitle, 500) {
		return errors.New("notes batch requires a single-line work_title")
	}
	if len(b.WorkAuthors) > 20 {
		return errors.New("notes batch supports at most 20 authors")
	}
	for _, a := range b.WorkAuthors {
		if !validSingleLineText(a, 200) {
			return errors.New("notes batch author exceeds limit or contains control characters")
		}
	}
	for _, id := range b.DeclaredIdentifiers {
		if !validSingleLineText(id, 260) {
			return errors.New("notes batch identifier exceeds limit or contains control characters")
		}
	}
	switch b.LinkConfidence {
	case LinkConfidenceCorroborated:
		if !validAssetID(b.AssetID) || !validSingleLineText(b.MatchedIdentifier, 260) || len(b.CandidateAssetIDs) != 0 {
			return errors.New("corroborated notes batch requires valid asset_id and matched_identifier")
		}
	case LinkConfidenceAmbiguous:
		if b.AssetID != "" || b.MatchedIdentifier != "" || len(b.CandidateAssetIDs) < 2 || len(b.CandidateAssetIDs) > 128 {
			return errors.New("ambiguous notes batch requires 2 to 128 candidate_asset_ids without asset_id")
		}
		for _, cid := range b.CandidateAssetIDs {
			if !validAssetID(cid) {
				return errors.New("ambiguous notes batch candidate_asset_id is invalid")
			}
		}
	case LinkConfidenceUnmatched:
		if b.AssetID != "" || b.MatchedIdentifier != "" || len(b.CandidateAssetIDs) != 0 {
			return errors.New("unmatched notes batch must not carry asset_id or candidates")
		}
	default:
		return errors.New("notes batch link_confidence is invalid")
	}
	if len(b.Entries) == 0 || len(b.Entries) > maxNotesEntriesPerBatch {
		return fmt.Errorf("notes batch must contain 1 to %d entries", maxNotesEntriesPerBatch)
	}
	for _, entry := range b.Entries {
		if err := entry.validate(); err != nil {
			return err
		}
	}
	return nil
}

func (s NotesStore) validate() error {
	if s.Schema != NotesStoreSchema || s.SchemaVersion != 1 {
		if s.SchemaVersion > 1 {
			return fmt.Errorf("notes store schema_version %d is not supported by this Nemalo; it may come from a newer version", s.SchemaVersion)
		}
		return errors.New("notes store requires schema nemalo-reading-notes/1 and schema_version 1")
	}
	if len(s.Batches) > maxNotesBatches {
		return fmt.Errorf("notes store supports at most %d batches", maxNotesBatches)
	}
	seen := make(map[string]bool, len(s.Batches))
	for _, batch := range s.Batches {
		if err := batch.validate(); err != nil {
			return err
		}
		if seen[batch.BatchID] {
			return errors.New("notes store contains duplicate batch_id")
		}
		seen[batch.BatchID] = true
	}
	return nil
}

func parseNotesExportBytes(data []byte) (NoteBatch, error) {
	if err := uniqueKeys(data); err != nil {
		return NoteBatch{}, errors.New("notes export contains duplicate JSON keys or invalid nesting")
	}
	sum := sha256.Sum256(data)
	sourceSHA := hex.EncodeToString(sum[:])

	// Check if portable nemalo-reading-notes/1 store first.
	var probe struct {
		Schema        string `json:"schema"`
		SchemaVersion int    `json:"schema_version"`
	}
	if err := json.Unmarshal(data, &probe); err != nil {
		return NoteBatch{}, errors.New("notes export is malformed JSON")
	}
	if probe.SchemaVersion > 1 && probe.Schema == NotesStoreSchema {
		return NoteBatch{}, fmt.Errorf("notes export schema_version %d is not supported by this Nemalo", probe.SchemaVersion)
	}
	if probe.Schema == NotesStoreSchema {
		var store NotesStore
		if err := decodeStrictJSON(data, &store, "notes export"); err != nil {
			return NoteBatch{}, errors.New("notes export is malformed JSON")
		}
		if err := store.validate(); err != nil {
			return NoteBatch{}, err
		}
		if len(store.Batches) != 1 {
			return NoteBatch{}, errors.New("portable notes import requires exactly one batch")
		}
		b := store.Batches[0]
		b.SourceFormat = NotesStoreSchema
		b.SourceSHA256 = sourceSHA
		b.AssetID, b.MatchedIdentifier, b.CandidateAssetIDs = "", "", nil
		b.LinkConfidence = LinkConfidenceUnmatched
		b.ImportedAt = ""
		b.DeclaredIdentifiers = normalizeDeclaredIDs(b.DeclaredIdentifiers)
		return b, nil
	}

	var topMap map[string]json.RawMessage
	if err := json.Unmarshal(data, &topMap); err != nil {
		return NoteBatch{}, errors.New("notes export is malformed JSON")
	}
	_, hasEntries := topMap["entries"]
	_, hasDocs := topMap["documents"]
	_, hasJourney := topMap["readingJourney"]
	_, hasHighlights := topMap["highlights"]
	_, hasBookmarks := topMap["bookmarks"]
	_, hasNotes := topMap["notes"]
	if (hasEntries || hasDocs) && !hasJourney && !hasHighlights && !hasBookmarks && !hasNotes {
		return parseKOReaderJSON(data, sourceSHA, hasDocs)
	}

	return parseLibbyReadingJourney(data, sourceSHA)
}

type koreaderEntryWire struct {
	Time    json.RawMessage `json:"time"`
	Sort    string          `json:"sort"`
	Text    string          `json:"text"`
	Note    string          `json:"note"`
	Drawer  string          `json:"drawer"`
	Page    json.RawMessage `json:"page"`
	PageNo  json.RawMessage `json:"pageno"`
	Chapter string          `json:"chapter"`
	Color   string          `json:"color"`
}

type koreaderDocWire struct {
	Title       string              `json:"title"`
	Author      string              `json:"author"`
	Authors     []string            `json:"authors"`
	ISBN        string              `json:"isbn"`
	DOI         string              `json:"doi"`
	Identifiers []string            `json:"identifiers"`
	Entries     []koreaderEntryWire `json:"entries"`
	// Private e-reader device fields ("file", "md5sum") are omitted intentionally.
}

func parseKOReaderJSON(data []byte, sourceSHA string, hasDocs bool) (NoteBatch, error) {
	var top struct {
		Documents   []koreaderDocWire   `json:"documents"`
		Title       string              `json:"title"`
		Author      string              `json:"author"`
		Authors     []string            `json:"authors"`
		ISBN        string              `json:"isbn"`
		DOI         string              `json:"doi"`
		Identifiers []string            `json:"identifiers"`
		Entries     []koreaderEntryWire `json:"entries"`
	}
	if err := json.Unmarshal(data, &top); err != nil {
		return NoteBatch{}, errors.New("notes export is malformed JSON")
	}
	doc := koreaderDocWire{
		Title:       top.Title,
		Author:      top.Author,
		Authors:     top.Authors,
		ISBN:        top.ISBN,
		DOI:         top.DOI,
		Identifiers: top.Identifiers,
		Entries:     top.Entries,
	}
	if hasDocs {
		if len(top.Documents) > 1 {
			return NoteBatch{}, errors.New("KOReader multi-book export requires single-document JSON; split by book before importing")
		}
		if len(top.Documents) != 1 {
			return NoteBatch{}, errors.New("KOReader export contains no documents")
		}
		doc = top.Documents[0]
	}

	workTitle := singleLineClean(doc.Title)
	if !validNote(workTitle, 500) {
		return NoteBatch{}, errors.New("notes export requires a valid work title")
	}
	var authors []string
	if doc.Author != "" {
		authors = append(authors, doc.Author)
	}
	authors = append(authors, doc.Authors...)
	cleanAuthors := make([]string, 0, len(authors))
	for _, a := range authors {
		a = singleLineClean(a)
		if a == "" {
			continue
		}
		if len(cleanAuthors) >= 20 {
			break
		}
		if !validSingleLineText(a, 200) {
			return NoteBatch{}, errors.New("notes export author exceeds limit")
		}
		cleanAuthors = append(cleanAuthors, a)
	}
	var rawIDs []string
	if doc.ISBN != "" {
		rawIDs = append(rawIDs, doc.ISBN)
	}
	if doc.DOI != "" {
		rawIDs = append(rawIDs, doc.DOI)
	}
	rawIDs = append(rawIDs, doc.Identifiers...)

	entries := make([]NoteEntry, 0, min(len(doc.Entries), maxNotesEntriesPerBatch))
	for _, item := range doc.Entries {
		if len(entries) >= maxNotesEntriesPerBatch {
			return NoteBatch{}, fmt.Errorf("notes export exceeds %d entries", maxNotesEntriesPerBatch)
		}
		quote := strings.TrimSpace(item.Text)
		note := strings.TrimSpace(item.Note)
		kind := koreaderEntryKind(item.Sort, quote, note)
		rawTS, err := parseRawScalar(item.Time)
		if err != nil {
			return NoteBatch{}, errors.New("notes export contains an invalid entry timestamp")
		}
		ts := formatKOReaderTimestamp(rawTS)
		pageStr, err := parseRawScalar(item.Page)
		if err != nil {
			return NoteBatch{}, errors.New("notes export contains an invalid entry location")
		}
		if pageStr == "" {
			pageStr, err = parseRawScalar(item.PageNo)
			if err != nil {
				return NoteBatch{}, errors.New("notes export contains an invalid entry location")
			}
		}
		loc := ""
		if cleanPage := singleLineClean(pageStr); cleanPage != "" {
			if strings.HasPrefix(strings.ToLower(cleanPage), "page:") {
				loc = cleanPage
			} else {
				loc = "page:" + cleanPage
			}
		}
		e := NoteEntry{
			Kind:      kind,
			Quote:     quote,
			Note:      note,
			Chapter:   singleLineClean(item.Chapter),
			Timestamp: ts,
			Location:  loc,
		}
		if err := e.validate(); err != nil {
			return NoteBatch{}, err
		}
		entries = append(entries, e)
	}
	if len(entries) == 0 {
		return NoteBatch{}, errors.New("notes export contains no highlights, notes, or bookmarks")
	}

	return NoteBatch{
		SourceFormat:        "koreader_json",
		SourceSHA256:        sourceSHA,
		WorkTitle:           workTitle,
		WorkAuthors:         cleanAuthors,
		DeclaredIdentifiers: normalizeDeclaredIDs(rawIDs),
		LinkConfidence:      LinkConfidenceUnmatched,
		Entries:             entries,
	}, nil
}

func koreaderEntryKind(sortHint, quote, note string) string {
	switch strings.ToLower(strings.TrimSpace(sortHint)) {
	case "bookmark":
		return "bookmark"
	case "note":
		return "note"
	case "highlight":
		return "highlight"
	}
	if quote != "" {
		return "highlight"
	}
	if note != "" {
		return "note"
	}
	return "bookmark"
}

func formatKOReaderTimestamp(raw string) string {
	clean := singleLineClean(raw)
	if clean == "" {
		return ""
	}
	if sec, err := strconv.ParseInt(clean, 10, 64); err == nil && sec >= 0 && sec <= 4102444800 {
		return time.Unix(sec, 0).UTC().Format(time.RFC3339)
	}
	return clean
}

type libbyTitleWire struct {
	Text        string   `json:"text"`
	Title       string   `json:"title"`
	Author      string   `json:"author"`
	Authors     []string `json:"authors"`
	ISBN        string   `json:"isbn"`
	DOI         string   `json:"doi"`
	Identifiers []string `json:"identifiers"`
}

type libbyJourneyItemWire struct {
	Quote     string          `json:"quote"`
	Text      string          `json:"text"`
	Note      string          `json:"note"`
	Chapter   string          `json:"chapter"`
	Timestamp json.RawMessage `json:"timestamp"`
	Percent   json.RawMessage `json:"percent"`
	Location  string          `json:"location"`
}

type libbyJourneyBodyWire struct {
	Title       json.RawMessage        `json:"title"`
	Author      string                 `json:"author"`
	Authors     []string               `json:"authors"`
	ISBN        string                 `json:"isbn"`
	DOI         string                 `json:"doi"`
	Identifiers []string               `json:"identifiers"`
	Highlights  []libbyJourneyItemWire `json:"highlights"`
	Bookmarks   []libbyJourneyItemWire `json:"bookmarks"`
	Notes       []libbyJourneyItemWire `json:"notes"`
}

func parseLibbyReadingJourney(data []byte, sourceSHA string) (NoteBatch, error) {
	var top struct {
		ReadingJourney *libbyJourneyBodyWire  `json:"readingJourney"`
		Title          json.RawMessage        `json:"title"`
		Author         string                 `json:"author"`
		Authors        []string               `json:"authors"`
		ISBN           string                 `json:"isbn"`
		DOI            string                 `json:"doi"`
		Identifiers    []string               `json:"identifiers"`
		Highlights     []libbyJourneyItemWire `json:"highlights"`
		Bookmarks      []libbyJourneyItemWire `json:"bookmarks"`
		Notes          []libbyJourneyItemWire `json:"notes"`
	}
	if err := json.Unmarshal(data, &top); err != nil {
		return NoteBatch{}, errors.New("notes export is malformed JSON")
	}
	body := top.ReadingJourney
	if body == nil {
		body = &libbyJourneyBodyWire{
			Title:       top.Title,
			Author:      top.Author,
			Authors:     top.Authors,
			ISBN:        top.ISBN,
			DOI:         top.DOI,
			Identifiers: top.Identifiers,
			Highlights:  top.Highlights,
			Bookmarks:   top.Bookmarks,
			Notes:       top.Notes,
		}
	}

	var workTitle string
	var authors []string
	var rawIDs []string
	if body.Author != "" {
		authors = append(authors, body.Author)
	}
	authors = append(authors, body.Authors...)
	if body.ISBN != "" {
		rawIDs = append(rawIDs, body.ISBN)
	}
	if body.DOI != "" {
		rawIDs = append(rawIDs, body.DOI)
	}
	rawIDs = append(rawIDs, body.Identifiers...)

	if len(bytes.TrimSpace(body.Title)) > 0 {
		var s string
		if err := json.Unmarshal(body.Title, &s); err == nil {
			workTitle = s
		} else {
			var tw libbyTitleWire
			if err := json.Unmarshal(body.Title, &tw); err != nil {
				return NoteBatch{}, errors.New("notes export title block is malformed")
			}
			workTitle = tw.Text
			if workTitle == "" {
				workTitle = tw.Title
			}
			if tw.Author != "" {
				authors = append(authors, tw.Author)
			}
			authors = append(authors, tw.Authors...)
			if tw.ISBN != "" {
				rawIDs = append(rawIDs, tw.ISBN)
			}
			if tw.DOI != "" {
				rawIDs = append(rawIDs, tw.DOI)
			}
			rawIDs = append(rawIDs, tw.Identifiers...)
		}
	}

	workTitle = singleLineClean(workTitle)
	if !validNote(workTitle, 500) {
		return NoteBatch{}, errors.New("notes export requires a valid work title")
	}
	cleanAuthors := make([]string, 0, len(authors))
	for _, a := range authors {
		a = singleLineClean(a)
		if a == "" {
			continue
		}
		if len(cleanAuthors) >= 20 {
			break
		}
		if !validSingleLineText(a, 200) {
			return NoteBatch{}, errors.New("notes export author exceeds limit")
		}
		cleanAuthors = append(cleanAuthors, a)
	}

	entries := make([]NoteEntry, 0, min(len(body.Highlights)+len(body.Notes)+len(body.Bookmarks), maxNotesEntriesPerBatch))
	appendItems := func(kind string, items []libbyJourneyItemWire) error {
		for _, item := range items {
			if len(entries) >= maxNotesEntriesPerBatch {
				return fmt.Errorf("notes export exceeds %d entries", maxNotesEntriesPerBatch)
			}
			quote := strings.TrimSpace(item.Quote)
			if quote == "" {
				quote = strings.TrimSpace(item.Text)
			}
			note := strings.TrimSpace(item.Note)
			ts, err := parseRawScalar(item.Timestamp)
			if err != nil {
				return errors.New("notes export contains an invalid entry timestamp")
			}
			loc := singleLineClean(item.Location)
			if loc == "" {
				pct, err := parseRawScalar(item.Percent)
				if err != nil {
					return errors.New("notes export contains an invalid entry location")
				}
				if pct != "" {
					loc = "percent:" + pct
				}
			}
			e := NoteEntry{
				Kind:      kind,
				Quote:     quote,
				Note:      note,
				Chapter:   singleLineClean(item.Chapter),
				Timestamp: singleLineClean(ts),
				Location:  loc,
			}
			if err := e.validate(); err != nil {
				return err
			}
			entries = append(entries, e)
		}
		return nil
	}
	if err := appendItems("highlight", body.Highlights); err != nil {
		return NoteBatch{}, err
	}
	if err := appendItems("note", body.Notes); err != nil {
		return NoteBatch{}, err
	}
	if err := appendItems("bookmark", body.Bookmarks); err != nil {
		return NoteBatch{}, err
	}
	if len(entries) == 0 {
		return NoteBatch{}, errors.New("notes export contains no highlights, notes, or bookmarks")
	}

	return NoteBatch{
		SourceFormat:        "libby-reading-journey",
		SourceSHA256:        sourceSHA,
		WorkTitle:           workTitle,
		WorkAuthors:         cleanAuthors,
		DeclaredIdentifiers: normalizeDeclaredIDs(rawIDs),
		LinkConfidence:      LinkConfidenceUnmatched,
		Entries:             entries,
	}, nil
}

func singleLineClean(s string) string {
	cleaned := strings.Map(func(r rune) rune {
		if r == '\r' || r == '\n' || r == '\t' {
			return ' '
		}
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) {
			return -1
		}
		return r
	}, s)
	return strings.TrimSpace(cleaned)
}

func parseRawScalar(raw json.RawMessage) (string, error) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return "", nil
	}
	var str string
	if err := json.Unmarshal(trimmed, &str); err == nil {
		return str, nil
	}
	var num json.Number
	dec := json.NewDecoder(bytes.NewReader(trimmed))
	dec.UseNumber()
	if err := dec.Decode(&num); err == nil {
		return num.String(), nil
	}
	return "", errors.New("unsupported scalar")
}

func normalizeDeclaredIDs(raw []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, item := range raw {
		id := normalizeEditionIdentifier(item)
		if id == "" || seen[id] {
			continue
		}
		seen[id] = true
		out = append(out, id)
	}
	sort.Strings(out)
	return out
}

func normalizeEditionIdentifier(raw string) string {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return ""
	}
	if isbn, ok := canonicalISBN(trimmed); ok {
		return isbn
	}
	if doi, ok := canonicalDOI(trimmed); ok {
		return "doi:" + doi
	}
	return ""
}

func matchHoldingsByIdentifier(declared []string, lines []Holding) (confidence, assetID, matchedID string, candidates []string) {
	if len(declared) == 0 || len(lines) == 0 {
		return LinkConfidenceUnmatched, "", "", nil
	}
	declaredSet := make(map[string]bool, len(declared))
	for _, id := range declared {
		declaredSet[id] = true
	}
	matchMap := map[string]string{}
	for _, h := range latestList(lines) {
		var matched []string
		for _, id := range h.Identities {
			if norm := normalizeHoldingIdentity(id); norm != "" && declaredSet[norm] {
				matched = append(matched, norm)
			}
		}
		for _, src := range h.Sources {
			for _, id := range src.Identities {
				if norm := normalizeHoldingIdentity(id); norm != "" && declaredSet[norm] {
					matched = append(matched, norm)
				}
			}
		}
		if len(matched) > 0 {
			sort.Strings(matched)
			matchMap[h.ID] = matched[0]
		}
	}
	if len(matchMap) == 0 {
		return LinkConfidenceUnmatched, "", "", nil
	}
	ids := make([]string, 0, len(matchMap))
	for k := range matchMap {
		ids = append(ids, k)
	}
	sort.Strings(ids)
	if len(ids) == 1 {
		return LinkConfidenceCorroborated, ids[0], matchMap[ids[0]], nil
	}
	return LinkConfidenceAmbiguous, "", "", ids
}

func normalizeHoldingIdentity(id Identity) string {
	if norm := normalizeEditionIdentifier(id.ID); norm != "" {
		return norm
	}
	if norm := normalizeEditionIdentifier(id.Raw); norm != "" {
		return norm
	}
	return ""
}

func deterministicNotesBatchID(libraryID string, b NoteBatch) (string, error) {
	digest, err := canonicalDigest(struct {
		LibraryID           string      `json:"library_id"`
		SourceFormat        string      `json:"source_format"`
		SourceSHA256        string      `json:"source_sha256"`
		WorkTitle           string      `json:"work_title"`
		WorkAuthors         []string    `json:"work_authors,omitempty"`
		DeclaredIdentifiers []string    `json:"declared_identifiers"`
		LinkConfidence      string      `json:"link_confidence"`
		AssetID             string      `json:"asset_id,omitempty"`
		MatchedIdentifier   string      `json:"matched_identifier,omitempty"`
		CandidateAssetIDs   []string    `json:"candidate_asset_ids,omitempty"`
		Entries             []NoteEntry `json:"entries"`
	}{
		LibraryID:           libraryID,
		SourceFormat:        b.SourceFormat,
		SourceSHA256:        b.SourceSHA256,
		WorkTitle:           b.WorkTitle,
		WorkAuthors:         b.WorkAuthors,
		DeclaredIdentifiers: b.DeclaredIdentifiers,
		LinkConfidence:      b.LinkConfidence,
		AssetID:             b.AssetID,
		MatchedIdentifier:   b.MatchedIdentifier,
		CandidateAssetIDs:   b.CandidateAssetIDs,
		Entries:             b.Entries,
	})
	if err != nil {
		return "", err
	}
	return "notes:" + digest[:32], nil
}

func notesImportPlan(output, libraryID string, b NoteBatch) (string, error) {
	digest, err := canonicalDigest(struct {
		Prefix    string    `json:"prefix"`
		Output    string    `json:"output"`
		LibraryID string    `json:"library_id"`
		Batch     NoteBatch `json:"batch"`
	}{
		Prefix:    NotesPlanPrefix,
		Output:    output,
		LibraryID: libraryID,
		Batch: NoteBatch{
			BatchID:             b.BatchID,
			SourceFormat:        b.SourceFormat,
			SourceSHA256:        b.SourceSHA256,
			WorkTitle:           b.WorkTitle,
			WorkAuthors:         b.WorkAuthors,
			DeclaredIdentifiers: b.DeclaredIdentifiers,
			LinkConfidence:      b.LinkConfidence,
			AssetID:             b.AssetID,
			MatchedIdentifier:   b.MatchedIdentifier,
			CandidateAssetIDs:   b.CandidateAssetIDs,
			Entries:             b.Entries,
		},
	})
	return digest, err
}

func readNotesStoreFile(ctx context.Context, notesPath, libraryDir string) (string, NotesStore, error) {
	abs, data, err := readUserJSONBytes(ctx, notesPath, libraryDir, "notes store", maxNotesFileBytes)
	if err != nil {
		return "", NotesStore{}, err
	}
	var store NotesStore
	if err := decodeStrictJSON(data, &store, "notes store"); err != nil {
		return "", NotesStore{}, err
	}
	if store.Batches == nil {
		store.Batches = []NoteBatch{}
	}
	if err := store.validate(); err != nil {
		return "", NotesStore{}, err
	}
	return abs, store, nil
}

// ImportNotes previews or writes one exported reading-notes batch outside
// .nemalo, linking to a managed holding only when edition identifiers match.
func ImportNotes(ctx context.Context, req NotesImportRequest) (NotesImportResult, error) {
	if req.Input == "" || req.Output == "" {
		return NotesImportResult{}, errors.New("notes import requires --input FILE and --output NOTES_FILE")
	}
	if req.Plan != "" && !req.Apply {
		return NotesImportResult{}, errors.New("--plan applies only with --apply")
	}
	absOut, err := validateOutsideLibraryControl(req.Output, req.Library, "notes store")
	if err != nil {
		return NotesImportResult{}, err
	}
	absIn, data, err := readUserJSONBytes(ctx, req.Input, req.Library, "notes export", maxNotesFileBytes)
	if err != nil {
		return NotesImportResult{}, err
	}
	batch, err := parseNotesExportBytes(data)
	if err != nil {
		return NotesImportResult{}, err
	}

	var absLib, libID string
	var lines []Holding
	if req.Library != "" {
		absLib, libID, lines, err = readLibraryHoldings(ctx, req.Library, "notes import requires an initialized library when linking against a library; run library init on this explicit directory")
		if err != nil {
			return NotesImportResult{}, err
		}
		batch.LinkConfidence, batch.AssetID, batch.MatchedIdentifier, batch.CandidateAssetIDs = matchHoldingsByIdentifier(batch.DeclaredIdentifiers, lines)
	}

	batch.BatchID, err = deterministicNotesBatchID(libID, batch)
	if err != nil {
		return NotesImportResult{}, err
	}
	if err := batch.validate(); err != nil {
		return NotesImportResult{}, err
	}

	var store NotesStore
	_, loadedStore, err := readNotesStoreFile(ctx, absOut, req.Library)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return NotesImportResult{}, err
		}
		store = NotesStore{Schema: NotesStoreSchema, SchemaVersion: 1, Batches: []NoteBatch{}}
	} else {
		store = loadedStore
	}

	plan, err := notesImportPlan(absOut, libID, batch)
	if err != nil {
		return NotesImportResult{}, err
	}
	if req.Plan != "" && req.Plan != plan {
		return NotesImportResult{}, ErrNotesPlanChanged
	}

	res := NotesImportResult{
		Schema:         NotesImportResultSchema,
		SchemaVersion:  1,
		ApplyRequested: req.Apply,
		Input:          absIn,
		Output:         absOut,
		Library:        absLib,
		LibraryID:      libID,
		Plan:           plan,
		Batch:          batch,
		TotalBatches:   len(store.Batches),
		Durability:     notesDurability(),
		Limitations:    notesLimitations(),
	}
	if !req.Apply {
		return res, nil
	}

	for _, existing := range store.Batches {
		if existing.BatchID == batch.BatchID {
			res.Applied = true
			res.AlreadyRecorded = true
			res.Batch = existing
			return res, nil
		}
	}

	batch.ImportedAt = time.Now().UTC().Format(time.RFC3339)
	store.Batches = append(store.Batches, batch)
	if err := store.validate(); err != nil {
		return NotesImportResult{}, err
	}
	written, err := writeUserJSONFile(ctx, absOut, req.Library, "notes store", maxNotesFileBytes, store)
	if err != nil {
		return NotesImportResult{}, err
	}
	res.Output = written
	res.Applied = true
	res.Batch = batch
	res.TotalBatches = len(store.Batches)
	return res, nil
}

// ListNotes reads saved reading-note batches offline, checking optional
// holding availability without modifying library or notes state.
func ListNotes(ctx context.Context, notesPath, libraryDir string) (NotesListResult, error) {
	abs, store, err := readNotesStoreFile(ctx, notesPath, libraryDir)
	if err != nil {
		return NotesListResult{}, err
	}
	res := NotesListResult{
		Schema:        NotesListResultSchema,
		SchemaVersion: 1,
		Path:          abs,
		TotalBatches:  len(store.Batches),
		Batches:       make([]NoteBatchView, 0, len(store.Batches)),
		Limitations:   notesLimitations(),
	}
	var holdings map[string]Holding
	if libraryDir != "" {
		absLib, libID, lines, err := readLibraryHoldings(ctx, libraryDir, "notes list requires an initialized library; run library init on this explicit directory")
		if err != nil {
			return NotesListResult{}, err
		}
		res.Library = absLib
		res.LibraryID = libID
		holdings = latestHoldings(lines)
	}
	for _, b := range store.Batches {
		present := false
		if b.AssetID != "" && holdings != nil {
			_, present = holdings[b.AssetID]
		}
		res.Batches = append(res.Batches, NoteBatchView{
			Batch:          b,
			HoldingPresent: present,
		})
	}
	return res, nil
}

// RemoveNotesBatch removes one imported batch by ID as an explicit undo path.
func RemoveNotesBatch(ctx context.Context, notesPath, libraryDir, batchID string) (NotesRemoveResult, error) {
	if !validNoteBatchID(batchID) {
		return NotesRemoveResult{}, errors.New("notes remove requires a valid --batch notes:HEX ID")
	}
	abs, store, err := readNotesStoreFile(ctx, notesPath, libraryDir)
	if err != nil {
		return NotesRemoveResult{}, err
	}
	var removed *NoteBatch
	kept := make([]NoteBatch, 0, len(store.Batches))
	for _, b := range store.Batches {
		if b.BatchID == batchID {
			cp := b
			removed = &cp
			continue
		}
		kept = append(kept, b)
	}
	if removed == nil {
		return NotesRemoveResult{}, fmt.Errorf("notes batch %q not found", batchID)
	}
	store.Batches = kept
	written, err := writeUserJSONFile(ctx, abs, libraryDir, "notes store", maxNotesFileBytes, store)
	if err != nil {
		return NotesRemoveResult{}, err
	}
	return NotesRemoveResult{
		Schema:        NotesRemoveResultSchema,
		SchemaVersion: 1,
		Path:          written,
		Removed:       *removed,
		TotalBatches:  len(store.Batches),
		Durability:    notesDurability(),
	}, nil
}
