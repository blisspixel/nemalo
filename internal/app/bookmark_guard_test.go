package app

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestBoundBookmarkUsesCurrentRepresentation(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	s := Service{}
	book := holdAppBook(t, ctx, root, "book.epub", epubWithText("A synthetic reader location."))
	first, err := s.Content(ctx, content.Request{
		SchemaVersion: 1, Catalog: root, Root: root, AssetID: book.AssetID,
		Representation: "epub-text/2", MaxBytes: 4096,
	})
	if err != nil || first.Locator == nil {
		t.Fatal(err)
	}
	state, err := s.EnableBookmarks(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	target, err := s.BindBookmarkTarget(ctx, root, state.LibraryID)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, ".nemalo", "bookmarks.jsonl")
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	req := BookmarkSave{
		Library: root, AssetID: book.AssetID, Representation: "epub-text/2",
		RepresentationID: first.RepresentationID, Unit: first.Locator.Unit, Offset: first.Locator.Start,
	}
	bad := req
	bad.RepresentationID = "sha256:" + strings.Repeat("ab", 32)
	if _, _, err := s.SaveBoundBookmark(ctx, target, state.LibraryID, bad); err == nil {
		t.Fatal("accepted wrong representation identity")
	}
	if after, err := os.ReadFile(path); err != nil || !bytes.Equal(before, after) {
		t.Fatal("failed validation changed the journal", err)
	}
	mark, receipt, err := s.SaveBoundBookmark(ctx, target, state.LibraryID, req)
	if err != nil {
		t.Fatal(err)
	}
	got, err := s.SetBoundBookmarkNote(ctx, receipt, "reader note")
	if err != nil || got.ID != mark.ID || got.Note != "reader note" {
		t.Fatal(got, err)
	}
}
