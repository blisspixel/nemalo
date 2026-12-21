package app

import (
	"context"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/library"
)

func TestReadingListOpenPreviewAndApply(t *testing.T) {
	ctx := context.Background()
	lib := t.TempDir()
	handoff := t.TempDir()
	if _, err := library.Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}
	held := holdAppBook(t, ctx, lib, "book.epub", epubWithText("Example reading text."))

	var openedURLs []string
	var openedFiles []string
	svc := Service{
		Handoff: handoff,
		OpenURL: func(_ context.Context, appName, rawURL string) error {
			openedURLs = append(openedURLs, appName+"|"+rawURL)
			return nil
		},
		Launch: func(_ context.Context, appName, file string) error {
			openedFiles = append(openedFiles, appName+"|"+file)
			return nil
		},
	}

	listFile := filepath.Join(t.TempDir(), "list.json")
	if _, err := svc.ReadingListAdd(ctx, library.ReadingListAddRequest{
		Path:     listFile,
		Library:  lib,
		ID:       "libby-1",
		Title:    "Example",
		Provider: "libby",
		URL:      "https://share.libbyapp.com/title/42",
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReadingListAdd(ctx, library.ReadingListAddRequest{
		Path:    listFile,
		Library: lib,
		ID:      "local-1",
		Title:   "Example",
		AssetID: held.AssetID,
	}); err != nil {
		t.Fatal(err)
	}

	// Preview external never invokes OpenURL.
	extPreview, err := svc.ReadingListOpen(ctx, ReadingListOpenRequest{List: listFile, Library: lib, ID: "libby-1"})
	if err != nil || extPreview.Applied || extPreview.Target != "https://share.libbyapp.com/title/42" || len(openedURLs) != 0 {
		t.Fatal(extPreview, err, openedURLs)
	}

	// Apply external invokes OpenURL with validated HTTPS URL.
	extApply, err := svc.ReadingListOpen(ctx, ReadingListOpenRequest{List: listFile, Library: lib, ID: "libby-1", Apply: true})
	if err != nil || !extApply.Applied || len(openedURLs) != 1 || openedURLs[0] != "|https://share.libbyapp.com/title/42" {
		t.Fatal(extApply, err, openedURLs)
	}

	// Preview local holding writes nothing to handoff.
	locPreview, err := svc.ReadingListOpen(ctx, ReadingListOpenRequest{List: listFile, Library: lib, ID: "local-1"})
	if err != nil || locPreview.Applied || locPreview.Target != held.AssetID || len(openedFiles) != 0 {
		t.Fatal(locPreview, err)
	}

	// Apply local holding opens verified read-only handoff copy.
	locApply, err := svc.ReadingListOpen(ctx, ReadingListOpenRequest{List: listFile, Library: lib, ID: "local-1", Apply: true})
	if err != nil || !locApply.Applied || locApply.Export == nil || !strings.HasPrefix(locApply.Export.Path, handoff) || len(openedFiles) != 1 {
		t.Fatal(locApply, err)
	}

	// Missing local holding fails without launching anything.
	if _, err := svc.ReadingListAdd(ctx, library.ReadingListAddRequest{
		Path: listFile, ID: "missing-1", Title: "Missing", AssetID: "sha256:" + strings.Repeat("0", 64),
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.ReadingListOpen(ctx, ReadingListOpenRequest{List: listFile, Library: lib, ID: "missing-1", Apply: true}); err == nil {
		t.Fatal("expected error opening missing local holding")
	}
}
