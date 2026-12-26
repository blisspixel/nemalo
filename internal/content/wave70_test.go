package content

import (
	"context"
	"testing"
)

func TestWave70LocateVerbatimSoftHyphenHasNoFold(t *testing.T) {
	src := "a\u00adb"
	qry := "a\u00adb"
	sEntries, sNorm := normalizeForLocate(src)
	qEntries, qNorm := normalizeForLocate(qry)
	if sNorm != qNorm || len(sEntries) != len(qEntries) {
		t.Fatalf("unexpected normalization %q vs %q", sNorm, qNorm)
	}
	if folds := collectAppliedFolds(src, qry, sEntries, qEntries); len(folds) != 0 {
		t.Fatalf("expected no applied_folds for verbatim match, got %v", folds)
	}
	only, err := normalizeTextOnly(context.Background(), src)
	if err != nil || only != sNorm {
		t.Fatalf("normalizeTextOnly=%q err=%v, want %q", only, err, sNorm)
	}
}
