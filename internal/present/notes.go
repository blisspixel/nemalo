package present

import (
	"fmt"
	"strings"

	"github.com/blisspixel/nemalo/internal/library"
)

// NotesImport formats a preview or applied reading-notes batch import.
func NotesImport(r library.NotesImportResult) string {
	var b strings.Builder
	switch {
	case r.AlreadyRecorded:
		b.WriteString("Notes import already recorded\n")
	case r.Applied:
		b.WriteString("Notes imported\n")
	case r.ApplyRequested:
		b.WriteString("Notes import not completed\n")
	default:
		b.WriteString("Notes import preview\n")
	}
	field(&b, "Batch", Line(r.Batch.BatchID))
	field(&b, "Source format", words(r.Batch.SourceFormat))
	field(&b, "Input", Exact(r.Input))
	field(&b, "Output", Exact(r.Output))
	field(&b, "Library", Exact(r.Library))
	field(&b, "Title", Line(r.Batch.WorkTitle))
	field(&b, "Authors", list(r.Batch.WorkAuthors))
	field(&b, "Declared identifiers", list(r.Batch.DeclaredIdentifiers))
	field(&b, "Link confidence", words(r.Batch.LinkConfidence))
	field(&b, "Linked asset", Line(r.Batch.AssetID))
	field(&b, "Matched identifier", Line(r.Batch.MatchedIdentifier))
	field(&b, "Candidate assets", list(r.Batch.CandidateAssetIDs))
	fmt.Fprintf(&b, "Entries: %d | Total batches: %d\n", len(r.Batch.Entries), r.TotalBatches)
	notes(&b, "Limitation", r.Limitations)
	if r.Applied {
		field(&b, "Durability", words(r.Durability))
	} else {
		field(&b, "Durability on apply", words(r.Durability))
		field(&b, "Plan", Line(r.Plan))
		if !r.ApplyRequested && r.Plan != "" {
			args := []string{"nemalo", "notes", "import", "--input", r.Input, "--output", r.Output}
			if r.Library != "" {
				args = append(args, r.Library)
			}
			args = append(args, "--apply", "--plan", r.Plan)
			if c := command(args...); c != "" {
				fmt.Fprintf(&b, "Preview only. No notes file was written.\nNext: %s\n", c)
			} else {
				b.WriteString("Preview only. No notes file was written. Pass --apply --plan to record.\n")
			}
		} else {
			b.WriteString("Preview only. No notes file was written. Pass --apply --plan to record.\n")
		}
	}
	return b.String()
}

// NotesList formats stored reading-note batches offline.
func NotesList(r library.NotesListResult) string {
	var b strings.Builder
	field(&b, "Notes", Exact(r.Path))
	field(&b, "Library", Exact(r.Library))
	field(&b, "Library ID", Line(r.LibraryID))
	fmt.Fprintf(&b, "Batches: %d\n", r.TotalBatches)
	if len(r.Batches) == 0 {
		b.WriteString("No imported reading-note batches.\n")
	}
	for i, view := range r.Batches {
		batch := view.Batch
		fmt.Fprintf(&b, "\n%d. %s [%s]\n", i+1, Line(batch.WorkTitle), Line(batch.BatchID))
		field(&b, "  Authors", list(batch.WorkAuthors))
		field(&b, "  Identifiers", list(batch.DeclaredIdentifiers))
		fmt.Fprintf(&b, "  Link confidence: %s | Entries: %d\n", words(batch.LinkConfidence), len(batch.Entries))
		if batch.AssetID != "" {
			presence := "not currently in library"
			if view.HoldingPresent {
				presence = "held offline in library"
			}
			fmt.Fprintf(&b, "  Linked asset: %s (%s; %s)\n", Line(batch.AssetID), Line(batch.MatchedIdentifier), presence)
		}
		if len(batch.CandidateAssetIDs) > 0 {
			field(&b, "  Candidate assets", list(batch.CandidateAssetIDs))
		}
		for _, entry := range batch.Entries {
			fmt.Fprintf(&b, "  - [%s]", words(entry.Kind))
			if entry.Chapter != "" {
				fmt.Fprintf(&b, " %s", Line(entry.Chapter))
			}
			if entry.Location != "" {
				fmt.Fprintf(&b, " (%s)", Line(entry.Location))
			}
			b.WriteByte('\n')
			if entry.Quote != "" {
				fmt.Fprintf(&b, "    quote: %s\n", Line(entry.Quote))
			}
			if entry.Note != "" {
				fmt.Fprintf(&b, "    note: %s\n", Line(entry.Note))
			}
		}
	}
	notes(&b, "Limitation", r.Limitations)
	return b.String()
}

// NotesRemove formats batch removal (undo) output.
func NotesRemove(r library.NotesRemoveResult) string {
	var b strings.Builder
	b.WriteString("Removed notes batch\n")
	field(&b, "Notes", Exact(r.Path))
	field(&b, "Batch", Line(r.Removed.BatchID))
	field(&b, "Title", Line(r.Removed.WorkTitle))
	fmt.Fprintf(&b, "Remaining batches: %d\n", r.TotalBatches)
	field(&b, "Durability", words(r.Durability))
	return b.String()
}
