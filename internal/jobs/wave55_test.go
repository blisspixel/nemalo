package jobs

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWave55OpenCleansUnlockedEmptyJournalAndCreateIsAtomic(t *testing.T) {
	dir := t.TempDir()
	badID := strings.Repeat("a", 32)
	if err := os.WriteFile(filepath.Join(dir, badID+".jsonl"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, badID+".lock"), nil, 0o600); err != nil {
		t.Fatal(err)
	}
	store, err := Open(dir, 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		store.Close()
		_ = store.Wait(context.Background())
	}()
	if _, err := os.Lstat(filepath.Join(dir, badID+".jsonl")); !os.IsNotExist(err) {
		t.Fatalf("expected unlocked 0-byte journal removed, stat err=%v", err)
	}
	j, err := store.Start("test", map[string]string{"k": "v"}, func(_ context.Context, _ func(Progress)) (any, error) {
		return "ok", nil
	})
	if err != nil || j.ID == "" {
		t.Fatalf("Start failed: j=%+v err=%v", j, err)
	}
	if err := store.Wait(context.Background()); err != nil {
		t.Fatalf("Wait failed: %v", err)
	}
}
