package library

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWave72CompactApplyUninitializedLeavesNoControlDir(t *testing.T) {
	ctx := context.Background()
	uninit := t.TempDir()

	if _, err := CompactLibrary(ctx, CompactRequest{
		Library: uninit,
		Apply:   true,
		Plan:    strings.Repeat("a", 64),
	}); err == nil {
		t.Fatal("expected CompactLibrary(Apply: true) on uninitialized directory to fail")
	}
	if _, err := os.Stat(filepath.Join(uninit, ".nemalo")); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no .nemalo directory after rejected compact apply, got err=%v", err)
	}
}

func TestWave72BookmarkMutatorsUninitializedLeaveNoControlDir(t *testing.T) {
	ctx := context.Background()
	other := t.TempDir()
	if _, err := Initialize(ctx, other); err != nil {
		t.Fatal(err)
	}
	if _, err := EnableBookmarks(ctx, other); err != nil {
		t.Fatal(err)
	}
	exportPath := filepath.Join(t.TempDir(), "marks.json")
	if _, err := ExportBookmarks(ctx, other, exportPath); err != nil {
		t.Fatal(err)
	}

	uninit := t.TempDir()
	loc := testLocation(1, 2, 3)

	assertNotInit := func(name string, err error) {
		t.Helper()
		var notInit *NotInitialized
		if !errors.As(err, &notInit) {
			t.Fatalf("%s: expected *NotInitialized, got %v", name, err)
		}
		if _, statErr := os.Stat(filepath.Join(uninit, ".nemalo")); !errors.Is(statErr, os.ErrNotExist) {
			t.Fatalf("%s created .nemalo in uninitialized directory: %v", name, statErr)
		}
	}

	_, err := EnableBookmarks(ctx, uninit)
	assertNotInit("EnableBookmarks", err)

	_, err = DisableBookmarks(ctx, uninit)
	assertNotInit("DisableBookmarks", err)

	_, err = SaveBookmark(ctx, uninit, loc)
	assertNotInit("SaveBookmark", err)

	_, err = SetBookmarkNote(ctx, uninit, loc.AssetID, "note")
	assertNotInit("SetBookmarkNote", err)

	_, err = DeleteBookmark(ctx, uninit, loc.AssetID)
	assertNotInit("DeleteBookmark", err)

	_, err = ImportBookmarks(ctx, uninit, exportPath, false)
	assertNotInit("ImportBookmarks", err)
}
