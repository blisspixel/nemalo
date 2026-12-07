package acquisition

import (
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/safeio"
)

func TestLockOutputExcludesAliasPaths(t *testing.T) {
	base := t.TempDir()
	realDir := filepath.Join(base, "real")
	if err := os.Mkdir(realDir, 0o700); err != nil {
		t.Fatal(err)
	}
	alias := filepath.Join(base, "alias")
	if err := os.Symlink(realDir, alias); err != nil {
		if runtime.GOOS == "windows" {
			// On Windows without Developer Mode, create a directory junction instead.
			if out, jerr := exec.Command("cmd", "/c", "mklink", "/J", alias, realDir).CombinedOutput(); jerr != nil {
				t.Skipf("symlink and junction unavailable: %v / %s", err, string(out))
			}
		} else {
			t.Fatal(err)
		}
	}

	// Test both an existing target folder and a not-yet-created child inside it.
	for _, pair := range [][2]string{
		{realDir, alias},
		{filepath.Join(realDir, "packet"), filepath.Join(alias, "packet")},
	} {
		release, err := lockOutput(pair[0])
		if err != nil {
			t.Fatal(pair[0], err)
		}
		_, err = lockOutput(pair[1])
		release()
		if !errors.Is(err, safeio.ErrLocked) {
			t.Fatalf("alias %s -> %s: got %v, want safeio.ErrLocked", pair[0], pair[1], err)
		}
	}

	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		upper := filepath.Join(realDir, "PacketCase")
		lower := filepath.Join(realDir, "packetcase")
		release, err := lockOutput(upper)
		if err != nil {
			t.Fatal(err)
		}
		_, err = lockOutput(lower)
		release()
		if !errors.Is(err, safeio.ErrLocked) {
			t.Fatalf("case alias got %v, want safeio.ErrLocked", err)
		}
	}
}

func TestLockOutputRefusesForeignOwnerAndNonRegularLock(t *testing.T) {
	fakeTemp := t.TempDir()
	prevBase := lockDirBase
	prevOwner := lockOwnerCheck
	lockDirBase = func() string { return fakeTemp }
	t.Cleanup(func() {
		lockDirBase = prevBase
		lockOwnerCheck = prevOwner
	})

	target := filepath.Join(t.TempDir(), "packet")
	// First acquire cleanly to create the per-user lock dir and lock file.
	release, err := lockOutput(target)
	if err != nil {
		t.Fatal(err)
	}
	release()

	// Simulate a lock file owned by another user.
	lockOwnerCheck = func(info fs.FileInfo) error {
		if !info.IsDir() {
			return errors.New("refusing acquisition lock not owned by the current user")
		}
		return nil
	}
	if _, err := lockOutput(target); err == nil || !strings.Contains(err.Error(), "not owned") {
		t.Fatalf("expected foreign-owner file refusal, got %v", err)
	}

	// Simulate a lock directory owned by another user.
	lockOwnerCheck = func(fs.FileInfo) error {
		return errors.New("refusing acquisition lock not owned by the current user")
	}
	if _, err := lockOutput(target); err == nil || !strings.Contains(err.Error(), "not owned") {
		t.Fatalf("expected foreign-owner dir refusal, got %v", err)
	}
}
