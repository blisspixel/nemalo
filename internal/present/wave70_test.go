package present

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave70CompactTextNoticesPreservesProseAndMultiSourceTitle(t *testing.T) {
	prose := "Plain source text, not rendered layout, a summary, or proof of reading."
	rendered := strings.Join([]string{
		"Unit 0 | bytes 0..70 (utf8 bytes)",
		"",
		prose,
		"Limitation: " + prose,
		"Delivery is not evidence of reading or understanding.",
	}, "\n") + "\n"
	got := CompactTextNotices(rendered)
	if !strings.Contains(got, "\n"+prose+"\n") {
		t.Fatalf("expected unprefixed prose line preserved, got:\n%s", got)
	}
	if strings.Contains(got, "Limitation: "+prose) {
		t.Fatalf("expected prefixed standing limitation omitted, got:\n%s", got)
	}

	// Recorded intent snapshot limitations must stay untouched by CompactJSONLimitations.
	payload := map[string]any{
		"intent": map[string]any{
			"selection": map[string]any{
				"limitations": []string{prose},
			},
		},
	}
	out, ids := CompactJSONLimitations(payload)
	if len(ids) != 0 {
		t.Fatalf("expected intent.selection.limitations preserved untouched, got ids=%v out=%v", ids, out)
	}

	// Multi-source holding keeps Declared title (source) under the second source.
	page := library.ManagedPage{
		Holdings: []library.Holding{
			{
				ID:     "sha256:" + strings.Repeat("a", 64),
				Format: "pdf",
				Status: "checked",
				Sources: []library.Source{
					{Kind: "packet", SourceID: "arxiv:1"},
					{Kind: "packet", SourceID: "pmc:2", DeclaredTitles: []string{"Paper Title"}},
				},
			},
		},
	}
	txt := ManagedHoldings(page)
	if !strings.Contains(txt, "Declared title (source): Paper Title") {
		t.Fatalf("expected multi-source declared title attribution retained, got:\n%s", txt)
	}
}
