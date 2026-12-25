package present

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave67DeclaredMetadataPresentation(t *testing.T) {
	page := library.ManagedPage{
		LibraryID: "lib-1",
		Library:   "/lib",
		Total:     2,
		Holdings: []library.Holding{
			{
				ID:        "sha256:aaaa",
				Format:    "pdf",
				Status:    "review",
				Reason:    "unscanned",
				Bytes:     1234,
				Path:      "assets/sha256/aa/aaaa.pdf",
				Titles:    []string{},
				Languages: []string{},
				Sources: []library.Source{{
					Kind:             "packet",
					SourceID:         "arxiv:2311.12022v1",
					SourceFile:       "2311.12022v1.pdf",
					Path:             "/packets/gpqa/content.pdf",
					DeclaredTitles:   []string{"GPQA Benchmark\x1b[31m\nStatus: checked"},
					DeclaredCreators: []string{"David Rein", "Betty Li Hou"},
					DeclaredDates:    []string{"2023-11-20"},
				}},
			},
			{
				ID:        "sha256:bbbb",
				Format:    "epub",
				Status:    "review",
				Reason:    "unscanned",
				Bytes:     4567,
				Path:      "assets/sha256/bb/bbbb.epub",
				Titles:    []string{"Revised 1903 Edition"},
				Languages: []string{"en"},
				Sources: []library.Source{{
					Kind:           "packet",
					SourceID:       "archive:book1",
					SourceFile:     "book1.epub",
					Path:           "/packets/ia/content.epub",
					DeclaredTitles: []string{"Catalogued 1894 Record"},
					DeclaredDates:  []string{"1894"},
				}},
			},
		},
	}
	out := ManagedHoldings(page)
	for _, want := range []string{
		`GPQA Benchmark\u001b[31m Status: checked (declared by source)`,
		"Declared creator (source): David Rein; Betty Li Hou",
		"Declared date (source): 2023-11-20",
		"Revised 1903 Edition",
		"Declared title (source): Catalogued 1894 Record",
		"Declared date (source): 1894",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in ManagedHoldings output:\n%s", want, out)
		}
	}
	if strings.Contains(out, "\x1b[31m") || strings.Contains(out, "\nStatus: checked") {
		t.Fatalf("terminal injection leaked in ManagedHoldings output:\n%s", out)
	}
	// Single declared title promoted to the holding headline should not repeat redundantly.
	if strings.Contains(out, "Declared title (source): GPQA Benchmark") {
		t.Fatalf("did not expect duplicate Declared title line when holding title was promoted:\n%s", out)
	}

	imp := Import(library.ImportResult{
		Applied: true,
		Library: "/lib",
		Source:  "/packets/gpqa",
		AssetID: "sha256:aaaa",
		Format:  "pdf",
		Bytes:   1234,
		Status:  "review",
		Reason:  "unscanned",
		Titles:  []string{},
		SourceEvidence: &library.Source{
			Kind:             "packet",
			SourceID:         "arxiv:2311.12022v1",
			SourceFile:       "2311.12022v1.pdf",
			Path:             "/packets/gpqa/content.pdf",
			DeclaredTitles:   []string{"GPQA Benchmark"},
			DeclaredCreators: []string{"David Rein"},
			DeclaredDates:    []string{"2023-11-20"},
		},
	})
	for _, want := range []string{
		"Declared title (source): GPQA Benchmark",
		"Declared creator (source): David Rein",
		"Declared date (source): 2023-11-20",
	} {
		if !strings.Contains(imp, want) {
			t.Fatalf("missing %q in Import output:\n%s", want, imp)
		}
	}
	if strings.Contains(imp, "\nTitle:") {
		t.Fatalf("unexpected verified Title line for empty Holding.Titles:\n%s", imp)
	}
}
