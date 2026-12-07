package safeio

import (
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestSyncDirAndHook(t *testing.T) {
	dir := t.TempDir()
	sub := filepath.Join(dir, "child")
	if err := os.Mkdir(sub, 0o700); err != nil {
		t.Fatal(err)
	}
	root, err := OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	// Real platform calls succeed on a regular temp directory.
	if err := SyncDir(root); err != nil {
		t.Fatal(err)
	}
	if err := SyncSubdir(root, "child"); err != nil {
		t.Fatal(err)
	}
	if err := SyncSubdir(root, "."); err != nil {
		t.Fatal(err)
	}
	if err := SyncDirPath(dir); err != nil {
		t.Fatal(err)
	}
	if err := SyncDir(nil); err != nil {
		t.Fatal(err)
	}
	if err := SyncSubdir(nil, "child"); err != nil {
		t.Fatal(err)
	}
	if err := SyncDirPath(""); err != nil {
		t.Fatal(err)
	}

	var calls []string
	boom := errors.New("injected sync failure")
	restore := SetSyncDirHook(func(target string) error {
		calls = append(calls, target)
		if filepath.Base(target) == "fail" {
			return boom
		}
		return nil
	})
	defer restore()

	if err := SyncDir(root); err != nil {
		t.Fatal(err)
	}
	if err := SyncSubdir(root, "child"); err != nil {
		t.Fatal(err)
	}
	if err := SyncDirPath(filepath.Join(dir, "fail")); !errors.Is(err, boom) {
		t.Fatalf("got %v, want %v", err, boom)
	}
	if len(calls) != 3 {
		t.Fatalf("got %d calls (%v), want 3", len(calls), calls)
	}
}
