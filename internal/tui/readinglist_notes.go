package tui

import (
	"fmt"
	"strings"

	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/present"
)

func (m *model) readingListEntries(r library.ReadingListStatusResult) []entry {
	line, words, list := present.Line, present.Words, present.List
	out := make([]entry, 0, len(r.Entries))
	for _, item := range r.Entries {
		e := item.Entry
		title := firstOf(line(e.Title), line(e.ID), "Untitled")
		actionChip := chip{words(item.ActionState), muted}
		switch item.ActionState {
		case library.ReadingListActionReadOffline:
			actionChip = chip{"Read offline", success}
		case library.ReadingListActionOpenProvider:
			actionChip = chip{"Open in provider", netRole}
		case library.ReadingListActionMissingLocal:
			actionChip = chip{"Missing local holding", warning}
		}
		availChip := chip{words(item.Availability), muted}
		if item.Availability == library.ReadingListAvailabilityLocalHeld {
			availChip = chip{"Local held", success}
		} else if item.Availability == library.ReadingListAvailabilityUnknown {
			availChip = chip{"Availability unknown", muted}
		}

		c := card{
			title:    title,
			facts:    nonEmpty(words(e.Kind), list(e.Authors)),
			chips:    []chip{actionChip, availChip},
			identity: line(e.AssetID),
			caveat:   "Offline reading-list view only. External provider links are handoffs and are never opened from the TUI.",
		}
		if e.Kind == library.ReadingListKindExternal {
			c.lists = append(c.lists,
				cardList{"Entry ID", []string{line(e.ID)}},
				cardList{"Action state", []string{words(item.ActionState) + " (" + words(item.Availability) + ")"}},
				cardList{"Provider", []string{words(e.Provider)}},
				cardList{"URL", []string{line(e.URL)}},
			)
			if e.CatalogURL != "" {
				c.lists = append(c.lists, cardList{"Catalog URL", []string{line(e.CatalogURL)}})
			}
		} else {
			c.lists = append(c.lists,
				cardList{"Entry ID", []string{line(e.ID)}},
				cardList{"Action state", []string{words(item.ActionState) + " (" + words(item.Availability) + ")"}},
			)
			if item.HoldingFormat != "" {
				c.lists = append(c.lists, cardList{"Holding", []string{
					fmt.Sprintf("%s (%s) %s", words(item.HoldingFormat), words(item.HoldingStatus), present.Exact(item.HoldingPath)),
				}})
			}
		}
		if e.Provenance != "" {
			c.lists = append(c.lists, cardList{"Provenance", []string{line(e.Provenance)}})
		}
		if e.Note != "" {
			c.lists = append(c.lists, cardList{"Note", []string{line(e.Note)}})
		}
		if e.AddedAt != "" {
			c.lists = append(c.lists, cardList{"Added", []string{line(e.AddedAt)}})
		}

		summary := joinParts(words(item.ActionState), words(item.Availability))
		if e.Provider != "" {
			summary = joinParts(words(item.ActionState), words(item.Availability), words(e.Provider))
		}
		out = append(out, entry{
			title:    title,
			summary:  summary,
			right:    words(e.Kind),
			detail:   m.render(c),
			sourceID: line(e.ID),
			identity: line(e.AssetID),
			managed:  item.ActionState == library.ReadingListActionReadOffline && e.AssetID != "",
			pdf:      strings.EqualFold(item.HoldingFormat, "pdf"),
			audio:    strings.EqualFold(item.HoldingFormat, "mp3"),
			mp4:      strings.EqualFold(item.HoldingFormat, "m4b") || strings.EqualFold(item.HoldingFormat, "m4a"),
		})
	}
	return out
}

func (m *model) notesListEntries(r library.NotesListResult) []entry {
	line, words, list := present.Line, present.Words, present.List
	out := make([]entry, 0, len(r.Batches))
	for _, view := range r.Batches {
		b := view.Batch
		title := firstOf(line(b.WorkTitle), line(b.BatchID), "Untitled batch")
		confChip := chip{words(b.LinkConfidence), muted}
		linkLabel := words(b.LinkConfidence)
		switch b.LinkConfidence {
		case library.LinkConfidenceCorroborated:
			presence := "not currently in library"
			if view.HoldingPresent {
				presence = "held offline in library"
				confChip = chip{"Corroborated (held offline)", success}
			} else {
				confChip = chip{"Corroborated (holding absent)", warning}
			}
			linkLabel = "corroborated identifier (" + presence + ")"
		case library.LinkConfidenceAmbiguous:
			confChip = chip{"Ambiguous multiple holdings", warning}
		case library.LinkConfidenceUnmatched:
			confChip = chip{"Unmatched", muted}
		}

		c := card{
			title:    title,
			facts:    nonEmpty(words(b.SourceFormat), fmt.Sprintf("%d entries", len(b.Entries)), list(b.WorkAuthors)),
			chips:    []chip{confChip},
			identity: line(b.AssetID),
			caveat:   "Notes never confer ownership or entitlement and link only by corroborated edition identifiers.",
		}
		c.lists = append(c.lists,
			cardList{"Batch ID", []string{line(b.BatchID)}},
			cardList{"Link status", []string{linkLabel}},
		)
		if len(b.DeclaredIdentifiers) > 0 {
			c.lists = append(c.lists, cardList{"Identifiers", []string{list(b.DeclaredIdentifiers)}})
		}
		if b.MatchedIdentifier != "" {
			c.lists = append(c.lists, cardList{"Matched ID", []string{line(b.MatchedIdentifier)}})
		}
		if len(b.CandidateAssetIDs) > 0 {
			c.lists = append(c.lists, cardList{"Candidates", []string{list(b.CandidateAssetIDs)}})
		}
		if b.ImportedAt != "" {
			c.lists = append(c.lists, cardList{"Imported", []string{line(b.ImportedAt)}})
		}
		const maxPreview = 10
		preview := make([]string, 0, min(len(b.Entries), maxPreview))
		for i, ne := range b.Entries {
			if i >= maxPreview {
				preview = append(preview, fmt.Sprintf("... %d more entry(s) in F5 full report", len(b.Entries)-maxPreview))
				break
			}
			var parts []string
			parts = append(parts, "["+words(ne.Kind)+"]")
			if ne.Chapter != "" {
				parts = append(parts, line(ne.Chapter))
			}
			if ne.Location != "" {
				parts = append(parts, "("+line(ne.Location)+")")
			}
			if ne.Quote != "" {
				parts = append(parts, line(ne.Quote))
			}
			if ne.Note != "" {
				parts = append(parts, "note: "+line(ne.Note))
			}
			preview = append(preview, strings.Join(parts, " "))
		}
		if len(preview) > 0 {
			c.lists = append(c.lists, cardList{"Entries", preview})
		}

		right := fmt.Sprintf("%d entries", len(b.Entries))
		if b.LinkConfidence == library.LinkConfidenceCorroborated && view.HoldingPresent {
			right = "held offline"
		}
		out = append(out, entry{
			title:    title,
			summary:  joinParts(words(b.LinkConfidence), words(b.SourceFormat)),
			right:    right,
			detail:   m.render(c),
			sourceID: line(b.BatchID),
			identity: line(b.AssetID),
		})
	}
	return out
}
