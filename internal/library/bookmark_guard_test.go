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
