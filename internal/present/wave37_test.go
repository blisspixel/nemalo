package present

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave37PresentLibraryStateAndCheckJournalHeadroom(t *testing.T) {
	journals := []library.JournalUsage{
		{Name: "operations.jsonl", Bytes: 3900000, LimitBytes: 4194304, Percent: 92, Warning: true},
		{Name: "holdings.jsonl", Bytes: 1024, LimitBytes: 8388608, Percent: 0, Warning: false},
	}
	stOut := LibraryState(library.State{
		Root:       "/lib",
		LibraryID:  "library:" + strings.Repeat("1", 32),
		Status:     "initialized",
		Durability: "ok",
		Journals:   journals,
	})
	if !strings.Contains(stOut, "Journal operations.jsonl: 3900000 / 4194304 bytes (92%) (warning: >= 90% capacity)") {
		t.Fatalf("LibraryState missing journal warning line:\n%s", stOut)
	}

	chkOut := LibraryCheck(library.LibraryCheck{
		SchemaVersion: 1,
		Library:       "/lib",
		LibraryID:     "library:" + strings.Repeat("1", 32),
		Healthy:       true,
		Journals:      journals,
		Next:          []string{"Journal operations.jsonl is at 92% capacity."},
	})
	if !strings.Contains(chkOut, "Journal operations.jsonl: 3900000 / 4194304 bytes (92%) (warning: >= 90% capacity)") || !strings.Contains(chkOut, "Next: Journal operations.jsonl") {
		t.Fatalf("LibraryCheck missing journal warning output:\n%s", chkOut)
	}
}
