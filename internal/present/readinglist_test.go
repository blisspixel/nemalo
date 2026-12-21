package present

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestReadingListPresentationEscapesUntrustedFields(t *testing.T) {
	entry := library.ReadingListEntry{
		ID:         "rl-1",
		Title:      "Title\x1b\nStatus: owned",
		Kind:       library.ReadingListKindExternal,
		Provider:   "libby",
		URL:        "https://share.libbyapp.com/title/1",
		Provenance: "Library\x00Name",
		Note:       "Note\x1b[2J",
	}
	st := ReadingListStatus(library.ReadingListStatusResult{
		Path:  "/tmp/list.json",
		Total: 1,
		Entries: []library.ReadingListEntryStatus{{
			Entry:        entry,
			ActionState:  library.ReadingListActionOpenProvider,
			Availability: library.ReadingListAvailabilityUnknown,
		}},
	})
	op := ReadingListOpen(app.ReadingListOpenResult{
		Entry:  library.ReadingListEntryStatus{Entry: entry, ActionState: library.ReadingListActionOpenProvider, Availability: library.ReadingListAvailabilityUnknown},
		Target: entry.URL,
	})
	ch := ReadingListChange(library.ReadingListChangeResult{Action: "added", Path: "/tmp/list.json", Entry: entry, Total: 1})
	for _, text := range []string{st, op, ch} {
		if strings.ContainsAny(text, "\x1b\x00") || strings.Contains(text, "\nStatus: owned") {
			t.Fatal("terminal control leaked into reading list presentation:", text)
		}
	}
	if !strings.Contains(st, "Action: open in provider | Availability: availability unknown") || !strings.Contains(op, "Preview only.") {
		t.Fatal(st, op)
	}
}
