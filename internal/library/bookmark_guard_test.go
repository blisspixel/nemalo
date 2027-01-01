package library

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestBoundBookmarkContinuation(t *testing.T) {
	ctx := t.Context()
	base := t.TempDir()
	loc := testLocation(1, 2, 15)
	setup := func(name string) (string, BookmarkTarget, BookmarkReceipt) {
		t.Helper()
		root := filepath.Join(base, name)
		if err := os.Mkdir(root, 0700); err != nil {
			t.Fatal(err)
		}
		if _, err := Initialize(ctx, root); err != nil {
			t.Fatal(err)
		}
		state, err := EnableBookmarks(ctx, root)
		if err != nil {
			t.Fatal(err)
		}
		target, err := BindBookmarkTarget(ctx, root, state.LibraryID)
		if err != nil {
			t.Fatal(err)
		}
		mark, receipt, err := SaveBoundBookmark(ctx, target, root, loc)
		if err != nil || receipt.mark != mark || mark.ID == "" {
			t.Fatal(mark, err)
		}
		return root, target, receipt
	}
	journal := func(root string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, ".nemalo", bookmarkName))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	a, target, receipt := setup("a")
	b, other, _ := setup("b")
	refuse := func(r BookmarkReceipt) {
		t.Helper()
		before, second := journal(a), journal(b)
		if _, err := SetBoundBookmarkNote(ctx, r, "draft"); !errors.Is(err, ErrBookmarkConflict) {
			t.Fatal("expected conflict", err)
		}
		if !bytes.Equal(before, journal(a)) || !bytes.Equal(second, journal(b)) {
			t.Fatal("refusal changed a journal")
		}
	}
	refuse(BookmarkReceipt{})
	wrong := receipt
	wrong.target.libraryID = other.libraryID
	refuse(wrong)
	wrong = receipt
	wrong.mark.Note = "prior"
	refuse(wrong)
	wrong = receipt
	wrong.mark.ID = newStateID("bookmark")
	refuse(wrong)
	wrong = receipt
	wrong.mark.RepresentationID = testLocation(2, 0, 0).AssetID
	refuse(wrong)
	before := journal(b)
	for _, path := range []string{"", b, a + string(os.PathSeparator) + "."} {
		if _, _, err := SaveBoundBookmark(ctx, target, path, testLocation(1, 3, 0)); !errors.Is(err, ErrBookmarkConflict) {
			t.Fatal(path, err)
		}
	}
	got, err := SetBoundBookmarkNote(ctx, receipt, "draft")
	if err != nil || got.ID != receipt.mark.ID || got.Note != "draft" || !bytes.Equal(before, journal(b)) {
		t.Fatal(got, err)
	}
	refuse(receipt)
	_, fresh, err := SaveBoundBookmark(ctx, target, a, loc)
	if err != nil || fresh.mark != got {
		t.Fatal(err)
	}
	for _, note := range []string{"external", "draft"} {
		if _, err := SetBookmarkNote(ctx, a, loc.AssetID, note); err != nil {
			t.Fatal(err)
		}
		refuse(fresh)
	}
	_, fresh, err = SaveBoundBookmark(ctx, target, a, loc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SaveBookmark(ctx, a, testLocation(1, 3, 0)); err != nil {
		t.Fatal(err)
	}
	refuse(fresh)
	_, fresh, err = SaveBoundBookmark(ctx, target, a, loc)
	if err != nil {
		t.Fatal(err)
	}
	lock := filepath.Join(a, ".nemalo", lockName)
	if err := os.Rename(lock, filepath.Join(base, "old-lock")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(lock, nil, 0600); err != nil {
		t.Fatal(err)
	}
	refuse(fresh)
	old := filepath.Join(base, "original")
	if err := os.Rename(a, old); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(b, a); err != nil {
		t.Fatal(err)
	}
	b = old
	refuse(fresh)
	before = journal(a)
	if _, _, err := SaveBoundBookmark(ctx, target, a, testLocation(1, 3, 0)); !errors.Is(err, ErrBookmarkConflict) || !bytes.Equal(before, journal(a)) {
		t.Fatal("save redirected into replacement", err)
	}
}

func TestBoundBookmarkWriterAndTornTail(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	state, err := Initialize(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EnableBookmarks(ctx, root); err != nil {
		t.Fatal(err)
	}
	target, err := BindBookmarkTarget(ctx, root, state.LibraryID)
	if err != nil {
		t.Fatal(err)
	}
	loc := testLocation(1, 1, 2)
	_, receipt, err := SaveBoundBookmark(ctx, target, root, loc)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".nemalo", bookmarkName)
	before := mustRead(t, path)
	release := holdImport(t, root, writeEPUBParagraph(t, t.TempDir(), "Holding the writer lock"))
	_, noteErr := SetBoundBookmarkNote(ctx, receipt, "busy")
	_, _, saveErr := SaveBoundBookmark(ctx, target, root, testLocation(1, 2, 3))
	release()
	if !errors.Is(noteErr, ErrBusy) || !errors.Is(saveErr, ErrBusy) || !bytes.Equal(before, mustRead(t, path)) {
		t.Fatal("bound operations bypassed the writer lock", noteErr, saveErr)
	}
	if _, err := SetBookmarkNote(ctx, root, loc.AssetID, "another writer"); err != nil {
		t.Fatal(err)
	}
	torn := append(mustRead(t, path), []byte(`{"partial"`)...)
	if err := os.WriteFile(path, torn, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := SetBoundBookmarkNote(ctx, receipt, "stale"); !errors.Is(err, ErrBookmarkConflict) || !bytes.Equal(torn, mustRead(t, path)) {
		t.Fatal("stale note repaired or changed the journal", err)
	}
	_, fresh, err := SaveBoundBookmark(ctx, target, root, loc)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := SetBoundBookmarkNote(ctx, fresh, "reviewed"); err != nil || bytes.Contains(mustRead(t, path), []byte(`{"partial"`)) {
		t.Fatal("fresh note did not recover the tail", err)
	}
}

func TestBoundBookmarkMovedControl(t *testing.T) {
	ctx := t.Context()
	base := t.TempDir()
	root := filepath.Join(base, "library")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	state, err := Initialize(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := EnableBookmarks(ctx, root); err != nil {
		t.Fatal(err)
	}
	target, err := BindBookmarkTarget(ctx, root, state.LibraryID)
	if err != nil {
		t.Fatal(err)
	}
	_, receipt, err := SaveBoundBookmark(ctx, target, root, testLocation(1, 1, 1))
	if err != nil {
		t.Fatal(err)
	}
	old := filepath.Join(base, "old")
	if err := os.Rename(root, old); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(filepath.Join(old, ".nemalo"), filepath.Join(root, ".nemalo")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".nemalo", bookmarkName)
	before := mustRead(t, path)
	if _, err := SetBoundBookmarkNote(ctx, receipt, "redirected"); !errors.Is(err, ErrBookmarkConflict) || !bytes.Equal(before, mustRead(t, path)) {
		t.Fatal("accepted replacement parent with original control", err)
	}
}
