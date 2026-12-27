package library

import (
	"fmt"
	"strings"
	"testing"
)

func TestWave73UniqueKeysRejectsUnicodeSimpleFoldDuplicates(t *testing.T) {
	for _, tc := range []struct {
		name string
		raw  string
		ok   bool
	}{
		{"distinct_lowercase", `{"s":1,"t":2}`, true},
		{"latin_long_s_fold", "{\"s\":1,\"\u017f\":2}", false},
		{"kelvin_k_fold", "{\"k\":1,\"\u212a\":2}", false},
	} {
		err := uniqueKeys([]byte(tc.raw))
		if (err == nil) != tc.ok {
			t.Fatalf("%s: err=%v wantOK=%t", tc.name, err, tc.ok)
		}
	}
}

func TestWave73ParseLibbyReadingJourneyBoundsBatchSize(t *testing.T) {
	var okBuf strings.Builder
	okBuf.WriteString(`{"title":"Sample Work","highlights":[`)
	for i := 0; i < 120; i++ {
		if i > 0 {
			okBuf.WriteByte(',')
		}
		fmt.Fprintf(&okBuf, `{"quote":"Line %d"}`, i)
	}
	okBuf.WriteString(`]}`)

	batch, err := parseLibbyReadingJourney([]byte(okBuf.String()), strings.Repeat("a", 64))
	if err != nil {
		t.Fatalf("expected small Libby batch to parse cleanly: %v", err)
	}
	if len(batch.Entries) != 120 {
		t.Fatalf("expected 120 entries, got %d", len(batch.Entries))
	}

	var overBuf strings.Builder
	overBuf.WriteString(`{"title":"Sample Work","highlights":[`)
	for i := 0; i < maxNotesEntriesPerBatch+1; i++ {
		if i > 0 {
			overBuf.WriteByte(',')
		}
		overBuf.WriteString(`{"quote":"q"}`)
	}
	overBuf.WriteString(`]}`)

	if _, err := parseLibbyReadingJourney([]byte(overBuf.String()), strings.Repeat("b", 64)); err == nil {
		t.Fatal("expected parseLibbyReadingJourney to fail when exceeding maxNotesEntriesPerBatch")
	}
}
