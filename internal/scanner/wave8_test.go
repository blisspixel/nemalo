package scanner

import (
	"context"
	"path/filepath"
	"testing"
)

func TestClamAVDetectionNotDowngradedByLimitStringInPath(t *testing.T) {
	file := filepath.Join(t.TempDir(), "dir: Heuristics.Limits.Exceeded", "sample.epub")
	a := Adapter{
		Resolve: func() (string, string, error) {
			return "clamav", "/usr/bin/clamscan", nil
		},
		Run: func(ctx context.Context, exe string, args []string) (string, int, bool, error) {
			return file + ": Eicar-Signature FOUND\n", 1, false, nil
		},
	}
	res := a.Scan(context.Background(), file)
	if res.Status != "findings" {
		t.Fatalf("detection downgraded to %q (error=%q)", res.Status, res.Error)
	}
}
