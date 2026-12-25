package tui

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave67BrowserDisplaysSourceDeclaredMetadata(t *testing.T) {
	m := &model{width: 116, height: 36}
	m.populate(library.ManagedPage{
		LibraryID: "lib-1",
		Library:   "/lib",
		Total:     1,
		Holdings: []library.Holding{{
			ID:        "sha256:aaaa",
			Format:    "pdf",
			Status:    "review",
			Reason:    "unscanned",
			Bytes:     2048,
			Path:      "assets/sha256/aa/aaaa.pdf",
			Titles:    []string{},
			Languages: []string{},
			Sources: []library.Source{{
				Kind:             "packet",
				SourceID:         "arxiv:2311.12022v1",
				SourceFile:       "2311.12022v1.pdf",
				Path:             "/packets/gpqa/content.pdf",
				DeclaredTitles:   []string{"GPQA Paper"},
				DeclaredCreators: []string{"David Rein"},
				DeclaredDates:    []string{"2023-11-20"},
			}},
		}},
	})
	if len(m.entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(m.entries))
	}
	e := m.entries[0]
	if e.title != "GPQA Paper (declared by source)" {
		t.Fatalf("unexpected entry title: %q", e.title)
	}
	for _, want := range []string{
		"declared title (source): GPQA Paper",
		"declared creator (source): David Rein",
		"declared date (source): 2023-11-20",
	} {
		if !strings.Contains(e.detail, want) {
			t.Fatalf("missing %q in card detail:\n%s", want, e.detail)
		}
	}
}
