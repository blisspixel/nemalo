package release

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func TestWave71WrongRepoTrustBundleFailsBeforeNewestAPICall(t *testing.T) {
	now := time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)
	k1 := generateTestMLDSAKey(t, PQAlgMLDSA65)
	wrongBundle := TrustBundle{
		Schema: PQTrustBundleSchema,
		Repo:   "other/repo",
		Keys: []TrustedKey{
			makeTrustedKey(t, "k1", PQAlgMLDSA65, k1, now.Add(-time.Hour), now.Add(time.Hour), false),
		},
	}
	src := &Source{API: "http://127.0.0.1:1", Download: "http://127.0.0.1:1", Repo: "blisspixel/nemalo", UserAgent: "test"}
	_, err := src.Run(context.Background(), Request{Current: "0.6.0", Target: filepath.Join(t.TempDir(), "nemalo"), TrustBundle: &wrongBundle}, now)
	if !errors.Is(err, ErrPQPayloadMismatch) {
		t.Fatalf("expected ErrPQPayloadMismatch before calling newest API, got %v", err)
	}
}

func TestWave71InstallAtomicRetainsDisplacedBackupOnSecondRenameFailure(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Unix installAtomic path only")
	}
	dir := t.TempDir()
	exe := filepath.Join(dir, "nemalo")
	prev := PreviousPath(exe)
	if err := os.WriteFile(exe, []byte("current-bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(prev, []byte("older-bin"), 0o755); err != nil {
		t.Fatal(err)
	}
	origRename := replaceRename
	defer func() { replaceRename = origRename }()
	calls := 0
	replaceRename = func(oldpath, newpath string) error {
		calls++
		if calls == 2 {
			return errors.New("injected second rename failure")
		}
		return origRename(oldpath, newpath)
	}
	backup, warning, err := installWithWarning(exe, []byte("new-bin"))
	if err != nil {
		t.Fatalf("expected post-swap warning instead of error, got %v", err)
	}
	if warning == "" || backup != prev+".new" {
		t.Fatalf("expected backup=%q and warning, got backup=%q warning=%q", prev+".new", backup, warning)
	}
	gotExe, _ := os.ReadFile(exe)
	gotBackup, _ := os.ReadFile(backup)
	if string(gotExe) != "new-bin" || string(gotBackup) != "current-bin" {
		t.Fatalf("unexpected files after post-swap rename failure: exe=%q backup=%q", gotExe, gotBackup)
	}
}
