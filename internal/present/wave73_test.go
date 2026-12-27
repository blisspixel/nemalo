package present

import (
	"slices"
	"strings"
	"testing"
)

func TestWave73AllRegisteredStandingNoticesRoundTrip(t *testing.T) {
	if len(standingNotices) == 0 {
		t.Fatal("standingNotices must not be empty")
	}
	for _, entry := range standingNotices {
		rendered := "Header line\nLimitation: " + entry.text + "\n"
		compacted := CompactTextNotices(rendered)
		if strings.Contains(compacted, entry.text) {
			t.Fatalf("notice %s was not compacted from text output", entry.id)
		}
		if !strings.Contains(compacted, entry.id) {
			t.Fatalf("compacted text missing notice ID %s: %s", entry.id, compacted)
		}

		payload := map[string]any{
			"limitations": []string{entry.text, "Keep custom limitation"},
		}
		out, ids := CompactJSONLimitations(payload)
		if !slices.Contains(ids, entry.id) {
			t.Fatalf("JSON compaction missing notice ID %s, got %v", entry.id, ids)
		}
		lims := out.(map[string]any)["limitations"].([]any)
		if len(lims) != 1 || lims[0] != "Keep custom limitation" {
			t.Fatalf("unexpected remaining JSON limitations for %s: %v", entry.id, lims)
		}
	}
}
