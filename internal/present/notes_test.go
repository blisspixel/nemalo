package present

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/library"
)

func TestNotesPresentationEscapesUntrustedText(t *testing.T) {
	batch := library.NoteBatch{
		BatchID:             "notes:" + strings.Repeat("a", 32),
		SourceFormat:        "libby-reading-journey",
		SourceSHA256:        strings.Repeat("b", 64),
		WorkTitle:           "Book\x1b\nStatus: owned",
		WorkAuthors:         []string{"Author\x00One"},
		DeclaredIdentifiers: []string{"isbn:9780306406157"},
		LinkConfidence:      library.LinkConfidenceUnmatched,
		Entries: []library.NoteEntry{{
			Kind:    "highlight",
			Chapter: "Ch\x1b1",
			Quote:   "Quote\x1b[2J\nforged",
			Note:    "Note\x00text",
		}},
	}
	imp := NotesImport(library.NotesImportResult{Input: "in.json", Output: "notes.json", Plan: "p", Batch: batch})
	lst := NotesList(library.NotesListResult{Path: "notes.json", TotalBatches: 1, Batches: []library.NoteBatchView{{Batch: batch}}})
	rem := NotesRemove(library.NotesRemoveResult{Path: "notes.json", Removed: batch, TotalBatches: 0})
	for _, out := range []string{imp, lst, rem} {
		if strings.ContainsAny(out, "\x1b\x00") || strings.Contains(out, "\nStatus: owned") || strings.Contains(out, "\nforged") {
			t.Fatal("control escape failed:", out)
		}
	}
	if !strings.Contains(imp, "Notes import preview") || !strings.Contains(lst, "Link confidence: unmatched") {
		t.Fatal(imp, lst)
	}
}
