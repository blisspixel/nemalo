package present

import (
	"fmt"
	"strings"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
)

// ReadingListChange formats an add or remove outcome on a reading list.
func ReadingListChange(r library.ReadingListChangeResult) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Reading list %s\n", words(r.Action))
	field(&b, "List", Exact(r.Path))
	field(&b, "Entry", Line(r.Entry.ID))
	field(&b, "Title", Line(r.Entry.Title))
	field(&b, "Kind", words(r.Entry.Kind))
	field(&b, "Provider", words(r.Entry.Provider))
	field(&b, "URL", Line(r.Entry.URL))
	field(&b, "Catalog URL", Line(r.Entry.CatalogURL))
	field(&b, "Asset", Line(r.Entry.AssetID))
	field(&b, "Provenance", Line(r.Entry.Provenance))
	field(&b, "Note", Line(r.Entry.Note))
	fmt.Fprintf(&b, "Entries: %d\n", r.Total)
	field(&b, "Durability", words(r.Durability))
	return b.String()
}

// ReadingListStatus formats the offline status view of a reading list.
func ReadingListStatus(r library.ReadingListStatusResult) string {
	var b strings.Builder
	field(&b, "Reading list", Exact(r.Path))
	field(&b, "Library", Exact(r.Library))
	field(&b, "Library ID", Line(r.LibraryID))
	fmt.Fprintf(&b, "Entries: %d\n", r.Total)
	if len(r.Entries) == 0 {
		b.WriteString("No reading-list entries.\n")
	}
	for i, item := range r.Entries {
		fmt.Fprintf(&b, "\n%d. %s [%s]\n", i+1, Line(item.Entry.Title), Line(item.Entry.ID))
		fmt.Fprintf(&b, "  Action: %s | Availability: %s\n", words(item.ActionState), words(item.Availability))
		if item.Entry.Kind == library.ReadingListKindExternal {
			field(&b, "  Provider", words(item.Entry.Provider))
			field(&b, "  URL", Line(item.Entry.URL))
			field(&b, "  Catalog URL", Line(item.Entry.CatalogURL))
		} else {
			field(&b, "  Asset", Line(item.Entry.AssetID))
			if item.HoldingFormat != "" {
				fmt.Fprintf(&b, "  Holding: %s (%s) %s\n", words(item.HoldingFormat), words(item.HoldingStatus), Exact(item.HoldingPath))
			}
		}
		field(&b, "  Provenance", Line(item.Entry.Provenance))
		field(&b, "  Note", Line(item.Entry.Note))
	}
	notes(&b, "Limitation", r.Limitations)
	return b.String()
}

// ReadingListOpen formats a preview or launch of one reading-list entry.
func ReadingListOpen(r app.ReadingListOpenResult) string {
	var b strings.Builder
	if r.Applied {
		b.WriteString("Opened reading-list entry\n")
	} else {
		b.WriteString("Reading-list open preview\n")
	}
	field(&b, "Entry", Line(r.Entry.Entry.ID))
	field(&b, "Title", Line(r.Entry.Entry.Title))
	fmt.Fprintf(&b, "Action: %s | Availability: %s\n", words(r.Entry.ActionState), words(r.Entry.Availability))
	field(&b, "Provider", words(r.Entry.Entry.Provider))
	field(&b, "Target", Exact(r.Target))
	field(&b, "Launched", Line(r.Launched))
	notes(&b, "Limitation", r.Limitations)
	if !r.Applied {
		b.WriteString("Preview only. Nothing was launched or written. Pass --apply to open.\n")
	}
	return b.String()
}
