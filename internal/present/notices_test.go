package present

import (
	"reflect"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestStandingNoticesRegistryUnique(t *testing.T) {
	ids := map[string]bool{}
	texts := map[string]string{}
	for _, entry := range standingNotices {
		if entry.id == "" || entry.text == "" {
			t.Fatalf("empty standing notice entry: %+v", entry)
		}
		if ids[entry.id] {
			t.Fatalf("duplicate notice id %q", entry.id)
		}
		ids[entry.id] = true
		if prev, dup := texts[entry.text]; dup {
			t.Fatalf("duplicate notice text %q under %q and %q", entry.text, prev, entry.id)
		}
		texts[entry.text] = entry.id
	}
}

func TestCompactTextNoticesPreservesNonStandardAndFindings(t *testing.T) {
	rendered := strings.Join([]string{
		"Source access: complete range",
		"Limitation: Plain source text, not rendered layout, a summary, or proof of reading.",
		"Limitation: Document-specific gap notice that differs from boilerplate.",
		"Finding: Limited checks do not establish safety, semantic completeness, or edition quality.",
		"Warning: Virus signature database is old.",
		"Delivery is not evidence of reading or understanding.",
	}, "\n") + "\n"

	got := CompactTextNotices(rendered)
	for _, keep := range []string{
		"Source access: complete range\n",
		"Limitation: Document-specific gap notice that differs from boilerplate.\n",
		"Finding: Limited checks do not establish safety, semantic completeness, or edition quality.\n",
		"Warning: Virus signature database is old.\n",
		"Notices: 2 standard notice(s) omitted (notice.content.delivery_not_evidence, notice.content.plain_source_text); omit --quiet for full text.\n",
	} {
		if !strings.Contains(got, keep) {
			t.Fatalf("missing expected line %q in:\n%s", keep, got)
		}
	}
	if strings.Contains(got, "Limitation: Plain source text") || strings.Contains(got, "\nDelivery is not evidence") {
		t.Fatalf("registered boilerplate should have been replaced:\n%s", got)
	}
}

func TestCompactTextNoticesKeepsIdenticalBookProseLine(t *testing.T) {
	rendered := strings.Join([]string{
		"Unit 0 | bytes 0..56 (utf8 bytes)",
		"",
		"Delivery is not evidence of reading or understanding.",
		"Delivery is not evidence of reading or understanding.",
	}, "\n") + "\n"

	got := CompactTextNotices(rendered)
	want := strings.Join([]string{
		"Unit 0 | bytes 0..56 (utf8 bytes)",
		"",
		"Delivery is not evidence of reading or understanding.",
		"Notices: 1 standard notice(s) omitted (notice.content.delivery_not_evidence); omit --quiet for full text.",
	}, "\n") + "\n"
	if got != want {
		t.Fatalf("got:\n%q\nwant:\n%q", got, want)
	}
}

func TestCompactTextNoticesNoMatchReturnsVerbatim(t *testing.T) {
	in := "Nemalo version 0.6.0\nCustom note without standing notices.\n"
	if got := CompactTextNotices(in); got != in {
		t.Fatalf("expected verbatim output, got %q", got)
	}
}

func TestCompactJSONLimitations(t *testing.T) {
	type payload struct {
		Status      string                `json:"status"`
		Limitations []string              `json:"limitations"`
		Findings    []string              `json:"findings"`
		Evidence    *content.Evidence     `json:"evidence,omitempty"`
		Import      *library.ImportResult `json:"import,omitempty"`
	}
	sample := payload{
		Status: "ok",
		Limitations: []string{
			"Plain source text, not rendered layout, a summary, or proof of reading.",
			"OpenAlex marks this work as retracted; verify before relying on it.",
			"No OCR: a scanned page reports no_text_layer. Font codes without a Unicode mapping are located gaps, never guessed.",
		},
		Findings: []string{
			"Limited checks do not establish safety, semantic completeness, or edition quality.",
		},
		Evidence: &content.Evidence{
			Limitations: []string{
				"Evidence requires a managed holding and an explicit bounded read. No interpretation or reading history is stored.",
			},
		},
	}

	compacted, ids := CompactJSONLimitations(sample)
	wantIDs := []string{
		"notice.content.pdf_no_ocr",
		"notice.content.plain_source_text",
		"notice.evidence.requires_read",
	}
	if !reflect.DeepEqual(ids, wantIDs) {
		t.Fatalf("got notice ids %v, want %v", ids, wantIDs)
	}
	root := compacted.(map[string]any)
	lims := root["limitations"].([]any)
	if len(lims) != 1 || lims[0] != "OpenAlex marks this work as retracted; verify before relying on it." {
		t.Fatalf("unexpected remaining limitations: %v", lims)
	}
	findings := root["findings"].([]any)
	if len(findings) != 1 || findings[0] != "Limited checks do not establish safety, semantic completeness, or edition quality." {
		t.Fatalf("findings must never be omitted: %v", findings)
	}
	evLims := root["evidence"].(map[string]any)["limitations"].([]any)
	if len(evLims) != 0 {
		t.Fatalf("expected nested evidence limitations to be empty slice, got %v", evLims)
	}

	// Zero matching notices keeps original typed value untouched.
	noMatch := map[string]any{"limitations": []string{"unregistered custom notice"}}
	out, noIDs := CompactJSONLimitations(noMatch)
	if noIDs != nil || !reflect.DeepEqual(out, noMatch) {
		t.Fatalf("expected untouched output when zero notices match, got %v, ids=%v", out, noIDs)
	}
}
