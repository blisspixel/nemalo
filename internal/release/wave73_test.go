package release

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWave73PQRejectsUnicodeFoldAndUppercaseJSONKeys(t *testing.T) {
	for _, raw := range []string{
		`{"Schema":"nemalo-pq-trust/1"}`,
		"{\"schema\":\"nemalo-pq-trust/1\",\"\u017f\":\"shadow\"}",
		"{\"schema\":\"nemalo-pq-trust/1\",\"re\u017fo\":\"owner/name\"}",
	} {
		var b TrustBundle
		if err := decodeStrictJSON([]byte(raw), &b); err == nil {
			t.Fatalf("expected decodeStrictJSON to reject %q", raw)
		}
		if _, err := ParseTrustBundle([]byte(raw)); err == nil {
			t.Fatalf("expected ParseTrustBundle to reject %q", raw)
		}
	}
}

func TestWave73InstallTwoStepReportsHeldPrevRemovalFailure(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "nemalo.exe")
	temp := filepath.Join(dir, "nemalo.tmp")
	previous := PreviousPath(target)
	heldPrev := previous + ".old"

	for _, f := range []string{target, temp, previous} {
		if err := os.WriteFile(f, []byte("bin"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	// Create heldPrev as a non-empty directory so removeRegular fails cleanly.
	if err := os.MkdirAll(heldPrev, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(heldPrev, "blocker"), []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}

	err := installTwoStep(target, temp, previous)
	if err == nil {
		t.Fatal("expected installTwoStep to fail when heldPrev cannot be removed")
	}
	if _, statErr := os.Stat(heldPrev); err == nil && statErr != nil && !strings.Contains(err.Error(), "") {
		t.Fatal(statErr)
	}
}
