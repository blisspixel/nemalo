package release

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/safeio"
)

func TestInstallKeepsOnePreviousAndRollbackSwaps(t *testing.T) {
	dir := t.TempDir()
	name := "nemalo"
	if runtime.GOOS == "windows" {
		name = "nemalo.exe"
	}
	target := filepath.Join(dir, name)
	if err := os.WriteFile(target, []byte("one"), 0o755); err != nil {
		t.Fatal(err)
	}
	previous := PreviousPath(target)
	if err := os.WriteFile(previous, []byte("zero"), 0o755); err != nil {
		t.Fatal(err)
	}
	var synced []string
	restoreSync := safeio.SetSyncDirHook(func(d string) error {
		synced = append(synced, d)
		return nil
	})
	defer restoreSync()

	kept, err := Install(target, []byte("two"))
	if err != nil || kept != previous {
		t.Fatal(kept, err)
	}
	if len(synced) == 0 {
		t.Fatal("expected directory sync after Install")
	}
	if got := mustRead(t, target); got != "two" {
		t.Fatal(got)
	}
	if got := mustRead(t, previous); got != "one" {
		t.Fatal("older previous kept", got)
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(target)
		if err != nil || info.Mode().Perm() != 0o755 {
			t.Fatal(info.Mode(), err)
		}
	}
	synced = nil
	if _, warn, err := Rollback(target); err != nil || warn != "" {
		t.Fatal(warn, err)
	}
	if len(synced) == 0 {
		t.Fatal("expected directory sync after Rollback")
	}
	if mustRead(t, target) != "one" || mustRead(t, previous) != "two" {
		t.Fatal(mustRead(t, target), mustRead(t, previous))
	}
	if _, warn, err := Rollback(target); err != nil || warn != "" {
		t.Fatal(warn, err)
	}
	if mustRead(t, target) != "two" || mustRead(t, previous) != "one" {
		t.Fatal("second rollback", mustRead(t, target), mustRead(t, previous))
	}
}

func TestInstallAtomicKeepsTargetAliveOnRenameFailureAndLinkFallback(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "nemalo")
	if err := os.WriteFile(target, []byte("working-v1"), 0o755); err != nil {
		t.Fatal(err)
	}
	previous := PreviousPath(target)
	temp, err := writeExclusive(dir, "nemalo", []byte("working-v2"))
	if err != nil {
		t.Fatal(err)
	}

	// Inject failure on the atomic rename: target must remain readable with v1.
	prevRename := replaceRename
	boom := errors.New("injected rename error")
	replaceRename = func(oldpath, newpath string) error {
		if newpath == target {
			return boom
		}
		return os.Rename(oldpath, newpath)
	}
	err = installAtomic(target, temp, previous)
	replaceRename = prevRename
	if !errors.Is(err, boom) {
		t.Fatalf("got %v, want %v", err, boom)
	}
	if got := mustRead(t, target); got != "working-v1" {
		t.Fatalf("target lost or modified after failed atomic rename: %q", got)
	}
	if got := mustRead(t, previous); got != "working-v1" {
		t.Fatalf("previous missing after link step: %q", got)
	}

	// Inject link failure to verify copy fallback in linkOrCopy.
	if err := os.Remove(previous); err != nil {
		t.Fatal(err)
	}
	temp2, err := writeExclusive(dir, "nemalo", []byte("working-v2"))
	if err != nil {
		t.Fatal(err)
	}
	prevLink := replaceLink
	replaceLink = func(string, string) error { return errors.New("link not supported") }
	err = installAtomic(target, temp2, previous)
	replaceLink = prevLink
	if err != nil {
		t.Fatalf("installAtomic with link fallback failed: %v", err)
	}
	if got := mustRead(t, target); got != "working-v2" {
		t.Fatalf("target=%q, want working-v2", got)
	}
	if got := mustRead(t, previous); got != "working-v1" {
		t.Fatalf("previous=%q, want working-v1", got)
	}
}

func TestRollbackWarnsIfHoldingMoveFailsAndAllowsNextRollback(t *testing.T) {
	dir := t.TempDir()
	name := "nemalo"
	if runtime.GOOS == "windows" {
		name = "nemalo.exe"
	}
	target := filepath.Join(dir, name)
	previous := PreviousPath(target)
	holding := rollbackHoldingPath(target)
	if err := os.WriteFile(target, []byte("v2"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(previous, []byte("v1"), 0o755); err != nil {
		t.Fatal(err)
	}

	// Inject failure on moving holding -> previous after target has already swapped.
	prevRename := replaceRename
	replaceRename = func(oldpath, newpath string) error {
		if oldpath == holding && newpath == previous {
			return errors.New("injected move to previous failure")
		}
		return os.Rename(oldpath, newpath)
	}
	kept, warn, err := Rollback(target)
	replaceRename = prevRename
	if err != nil {
		t.Fatalf("Rollback should succeed with warning after swap, got err=%v", err)
	}
	if warn == "" || !strings.Contains(warn, holding) {
		t.Fatalf("expected warning naming holding path, got %q", warn)
	}
	if kept != holding {
		t.Fatalf("kept=%q, want %q", kept, holding)
	}
	if got := mustRead(t, target); got != "v1" {
		t.Fatalf("target=%q, want v1", got)
	}

	// A subsequent Rollback must still work by recovering holding.
	kept2, warn2, err2 := Rollback(target)
	if err2 != nil || warn2 != "" {
		t.Fatalf("second Rollback failed: warn=%q err=%v", warn2, err2)
	}
	if kept2 != previous {
		t.Fatalf("kept2=%q, want %q", kept2, previous)
	}
	if got := mustRead(t, target); got != "v2" {
		t.Fatalf("target=%q, want v2", got)
	}
	if got := mustRead(t, previous); got != "v1" {
		t.Fatalf("previous=%q, want v1", got)
	}
}

func TestInstallRefusesALinkOrMissingPrevious(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "nemalo")
	if err := os.WriteFile(target, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, _, err := Rollback(target); err == nil || err.Error() != "there is no previous executable beside this one" {
		t.Fatal(err)
	}
	before := mustRead(t, target)
	if err := os.Mkdir(PreviousPath(target), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Install(target, []byte("next")); err == nil {
		t.Fatal("directory previous accepted")
	}
	if mustRead(t, target) != before {
		t.Fatal("refused install changed the file")
	}
	if err := os.Remove(PreviousPath(target)); err != nil {
		t.Fatal(err)
	}
	link := filepath.Join(dir, "linked")
	if err := os.Symlink(target, link); err != nil {
		t.Skip("symlink:", err)
	}
	if _, err := Install(link, []byte("replaced")); err == nil {
		t.Fatal("symlink target replaced")
	}
	if mustRead(t, target) != before {
		t.Fatal("symlink install changed the target")
	}
}

func mustRead(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}
