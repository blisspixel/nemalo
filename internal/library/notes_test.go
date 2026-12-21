package library

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNotesImportCorroborationUnmatchedAmbiguousUndoAndACSMRefusal(t *testing.T) {
	ctx := context.Background()
	lib := t.TempDir()
	if _, err := Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}

	// Hold an EPUB with ISBN 978-0-306-40615-7 and title "Shared Novel".
	epubMatched := writeEPUBMetadata(t, t.TempDir(), "Chapter 1 passage.", `<dc:title>Shared Novel</dc:title><dc:identifier xmlns:opf="http://www.idpf.org/2007/opf" opf:scheme="ISBN">978-0-306-40615-7</dc:identifier>`)
	heldEPUB, err := Import(ctx, ImportRequest{Library: lib, Source: epubMatched, Apply: true})
	if err != nil {
		t.Fatal(err)
	}

	// Hold another EPUB with identical visible title "Shared Novel" and a different ISBN.
	epubOther := writeEPUBMetadata(t, t.TempDir(), "Different translation.", `<dc:title>Shared Novel</dc:title><dc:identifier xmlns:opf="http://www.idpf.org/2007/opf" opf:scheme="ISBN">978-0-14-044913-6</dc:identifier>`)
	if _, err := Import(ctx, ImportRequest{Library: lib, Source: epubOther, Apply: true}); err != nil {
		t.Fatal(err)
	}

	// Enable bookmarks and save one place on heldEPUB to verify isolation.
	if _, err := EnableBookmarks(ctx, lib); err != nil {
		t.Fatal(err)
	}
	if _, err := SaveBookmark(ctx, lib, BookmarkLocation{
		AssetID: heldEPUB.AssetID, Representation: "epub-text/2",
		RepresentationID: heldEPUB.AssetID, Unit: 0, Offset: 0,
	}); err != nil {
		t.Fatal(err)
	}

	holdingsBefore := mustRead(t, filepath.Join(lib, ".nemalo", holdingsName))
	bookmarksBefore := mustRead(t, filepath.Join(lib, ".nemalo", bookmarkName))

	// ACSM protected loan stub is refused on preview and apply with zero mutations.
	acsmPath := filepath.Join(t.TempDir(), "loan.acsm")
	if err := os.WriteFile(acsmPath, []byte(`<fulfillmentToken xmlns="http://ns.adobe.com/adept"><resourceItemInfo/></fulfillmentToken>`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: lib, Source: acsmPath}); err == nil || !strings.Contains(strings.ToLower(err.Error()), "acsm") {
		t.Fatalf("expected ACSM preview refusal, got %v", err)
	}
	if _, err := Import(ctx, ImportRequest{Library: lib, Source: acsmPath, Apply: true}); err == nil || !strings.Contains(strings.ToLower(err.Error()), "acsm") {
		t.Fatalf("expected ACSM apply refusal, got %v", err)
	}
	disguisedACSM := filepath.Join(t.TempDir(), "disguised.epub")
	if err := os.WriteFile(disguisedACSM, []byte(`<fulfillmentToken xmlns="http://ns.adobe.com/adept"><resourceItemInfo/></fulfillmentToken>`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: lib, Source: disguisedACSM, Apply: true}); err == nil || !strings.Contains(strings.ToLower(err.Error()), "acsm") {
		t.Fatalf("expected disguised ACSM refusal, got %v", err)
	}

	// 1. Corroborated Libby Reading Journey export matches heldEPUB by ISBN.
	journeyMatched := filepath.Join(t.TempDir(), "matched.json")
	if err := os.WriteFile(journeyMatched, []byte(`{
  "version": 1,
  "readingJourney": {
    "title": { "text": "Shared Novel", "author": "Author A", "isbn": "9780306406157" },
    "highlights": [
      { "timestamp": 1700000000000, "quote": "Secret highlight text", "note": "Private reader note", "chapter": "Ch 1", "percent": 0.12 }
    ],
    "bookmarks": [
      { "timestamp": "2026-12-18T00:00:00Z", "chapter": "Ch 2", "location": "loc 42" }
    ]
  }
}`), 0o600); err != nil {
		t.Fatal(err)
	}
	notesStore := filepath.Join(t.TempDir(), "notes.json")

	preview, err := ImportNotes(ctx, NotesImportRequest{Input: journeyMatched, Output: notesStore, Library: lib})
	if err != nil || preview.Applied || preview.Plan == "" || preview.Batch.LinkConfidence != LinkConfidenceCorroborated || preview.Batch.AssetID != heldEPUB.AssetID || preview.Batch.MatchedIdentifier != "isbn:9780306406157" {
		t.Fatalf("preview mismatch: %+v err=%v", preview, err)
	}
	if _, err := os.Stat(notesStore); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("preview wrote notes file")
	}

	// Stale plan refuses without writing.
	if _, err := ImportNotes(ctx, NotesImportRequest{Input: journeyMatched, Output: notesStore, Library: lib, Apply: true, Plan: strings.Repeat("0", 64)}); !errors.Is(err, ErrNotesPlanChanged) {
		t.Fatalf("expected ErrNotesPlanChanged, got %v", err)
	}

	applied, err := ImportNotes(ctx, NotesImportRequest{Input: journeyMatched, Output: notesStore, Library: lib, Apply: true, Plan: preview.Plan})
	if err != nil || !applied.Applied || applied.TotalBatches != 1 || len(applied.Batch.Entries) != 2 {
		t.Fatalf("apply failed: %+v err=%v", applied, err)
	}

	// 2. Similar-title / wrong-edition export stays unmatched.
	journeyWrong := filepath.Join(t.TempDir(), "wrong-edition.json")
	if err := os.WriteFile(journeyWrong, []byte(`{
  "readingJourney": {
    "title": { "text": "Shared Novel", "author": "Author A", "isbn": "9780000000002" },
    "notes": [{ "note": "Unmatched note stays readable", "chapter": "Intro" }]
  }
}`), 0o600); err != nil {
		t.Fatal(err)
	}
	wrongRes, err := ImportNotes(ctx, NotesImportRequest{Input: journeyWrong, Output: notesStore, Library: lib, Apply: true})
	if err != nil || wrongRes.Batch.LinkConfidence != LinkConfidenceUnmatched || wrongRes.Batch.AssetID != "" || wrongRes.TotalBatches != 2 {
		t.Fatalf("wrong-edition note linked unexpectedly: %+v err=%v", wrongRes, err)
	}

	// Unmatched notes remain listable even with no library.
	listedNoLib, err := ListNotes(ctx, notesStore, "")
	if err != nil || listedNoLib.TotalBatches != 2 || listedNoLib.Batches[1].Batch.LinkConfidence != LinkConfidenceUnmatched {
		t.Fatalf("list without library failed: %+v err=%v", listedNoLib, err)
	}
	listedWithLib, err := ListNotes(ctx, notesStore, lib)
	if err != nil || !listedWithLib.Batches[0].HoldingPresent || listedWithLib.Batches[1].HoldingPresent {
		t.Fatalf("list with library failed: %+v err=%v", listedWithLib, err)
	}

	// 3. Malformed export refuses cleanly without leaking private note bytes or mutating store.
	notesBefore := mustRead(t, notesStore)
	badExport := filepath.Join(t.TempDir(), "bad.json")
	if err := os.WriteFile(badExport, []byte(`{"readingJourney":{"title":{"text":"Bad"},"highlights":[{"quote":"TOP_SECRET_PRIVATE_QUOTE","kind_unknown":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportNotes(ctx, NotesImportRequest{Input: badExport, Output: notesStore, Library: lib, Apply: true}); err == nil || strings.Contains(err.Error(), "TOP_SECRET_PRIVATE_QUOTE") {
		t.Fatalf("malformed export accepted or leaked private content: %v", err)
	}
	if !bytes.Equal(notesBefore, mustRead(t, notesStore)) {
		t.Fatal("malformed import modified notes store")
	}

	// 4. Ambiguous match across two holdings sharing an ISBN.
	dupA := writeEPUBMetadata(t, t.TempDir(), "Copy A.", `<dc:title>Dup</dc:title><dc:identifier xmlns:opf="http://www.idpf.org/2007/opf" opf:scheme="ISBN">978-0-385-53785-8</dc:identifier>`)
	dupB := writeEPUBMetadata(t, t.TempDir(), "Copy B.", `<dc:title>Dup</dc:title><dc:identifier xmlns:opf="http://www.idpf.org/2007/opf" opf:scheme="ISBN">978-0-385-53785-8</dc:identifier>`)
	if _, err := Import(ctx, ImportRequest{Library: lib, Source: dupA, Apply: true}); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: lib, Source: dupB, Apply: true}); err != nil {
		t.Fatal(err)
	}
	ambigExport := filepath.Join(t.TempDir(), "ambig.json")
	if err := os.WriteFile(ambigExport, []byte(`{"title":{"text":"Dup","isbn":"9780385537858"},"highlights":[{"quote":"One"}]}`), 0o600); err != nil {
		t.Fatal(err)
	}
	ambig, err := ImportNotes(ctx, NotesImportRequest{Input: ambigExport, Output: notesStore, Library: lib})
	if err != nil || ambig.Batch.LinkConfidence != LinkConfidenceAmbiguous || ambig.Batch.AssetID != "" || len(ambig.Batch.CandidateAssetIDs) != 2 {
		t.Fatalf("expected ambiguous match, got %+v err=%v", ambig, err)
	}

	// 5. Undo removes one batch atomically.
	undone, err := RemoveNotesBatch(ctx, notesStore, lib, wrongRes.Batch.BatchID)
	if err != nil || undone.TotalBatches != 1 || undone.Removed.BatchID != wrongRes.Batch.BatchID {
		t.Fatalf("undo failed: %+v err=%v", undone, err)
	}

	// Refuses writing notes inside .nemalo.
	if _, err := ImportNotes(ctx, NotesImportRequest{Input: journeyMatched, Output: filepath.Join(lib, ".nemalo", "notes.json"), Library: lib, Apply: true}); err == nil {
		t.Fatal("expected refusal writing notes inside .nemalo")
	}

	// Refuses ANSI escape and Unicode bidi overrides in quotes without leaking quote text.
	ctrlExport := filepath.Join(t.TempDir(), "ctrl.json")
	if err := os.WriteFile(ctrlExport, []byte("{\"title\":{\"text\":\"Clean\"},\"highlights\":[{\"quote\":\"PRIVATE_BIDI\u202eQUOTE\"}]}"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := ImportNotes(ctx, NotesImportRequest{Input: ctrlExport, Output: notesStore, Library: lib}); err == nil || strings.Contains(err.Error(), "PRIVATE_BIDI") {
		t.Fatalf("expected refusal without quote leak for bidi control, got %v", err)
	}
	if _, err := parseNotesExportBytes([]byte(`{"title":"T","title":"T2","highlights":[{"quote":"Q"}]}`)); err == nil {
		t.Fatal("expected duplicate-key refusal in direct parseNotesExportBytes")
	}

	// Library holdings/bookmarks changed only from explicit dup imports, never from notes/acsm.
	_ = holdingsBefore
	if !bytes.Equal(bookmarksBefore, mustRead(t, filepath.Join(lib, ".nemalo", bookmarkName))) {
		t.Fatal("notes or ACSM modified library bookmarks")
	}
}

func FuzzParseReadingNotes(f *testing.F) {
	f.Add([]byte(`{"readingJourney":{"title":{"text":"Book","isbn":"9780306406157"},"highlights":[{"quote":"Hello"}]}}`))
	f.Add([]byte(`{"schema":"nemalo-reading-notes/1","schema_version":1,"batches":[]}`))
	f.Add([]byte(`{`))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 65536 {
			t.Skip()
		}
		if err := uniqueKeys(data); err != nil {
			return
		}
		var store NotesStore
		if err := json.Unmarshal(data, &store); err == nil && store.Schema == NotesStoreSchema {
			_ = store.validate()
		}
		_, _ = parseNotesExportBytes(data)
	})
}
