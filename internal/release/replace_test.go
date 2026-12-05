package release

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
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
	kept, err := Install(target, []byte("two"))
	if err != nil || kept != previous {
		t.Fatal(kept, err)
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
	if _, err := Rollback(target); err != nil {
		t.Fatal(err)
	}
	if mustRead(t, target) != "one" || mustRead(t, previous) != "two" {
		t.Fatal(mustRead(t, target), mustRead(t, previous))
	}
	if _, err := Rollback(target); err != nil {
		t.Fatal(err)
	}
	if mustRead(t, target) != "two" || mustRead(t, previous) != "one" {
		t.Fatal("second rollback", mustRead(t, target), mustRead(t, previous))
	}
}

func TestInstallRefusesALinkOrMissingPrevious(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, "nemalo")
	if err := os.WriteFile(target, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := Rollback(target); err == nil || err.Error() != "there is no previous executable beside this one" {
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
