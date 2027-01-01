package library

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestFindManagedFiltersLatestHoldings(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := FindManaged(ctx, root, "", "all", "all", 10, 0); err == nil {
		t.Fatal("uninitialized library listed")
	}
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	empty, err := FindManaged(ctx, root, "", "all", "all", 10, 0)
	if err != nil || empty.Total != 0 || empty.Holdings == nil || empty.LibraryID == "" {
		t.Fatal(empty, err)
	}
	books := importUnscanned(t, root, "Alpha", "Beta", "Gamma")
	pdf := filepath.Join(t.TempDir(), "paper.pdf")
	if err := os.WriteFile(pdf, []byte("%PDF-1.7\n%%EOF"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: root, Source: pdf, Apply: true}); err != nil {
		t.Fatal(err)
	}
	// Scanning one book appends a newer holding line; the list shows the latest.
	if _, err := Import(ctx, ImportRequest{Library: root, Source: books[1].Source, Apply: true, Scan: true, Scanner: cleanScan{}}); err != nil {
		t.Fatal(err)
	}
	all, err := FindManaged(ctx, root, "", "all", "all", 10, 0)
	if err != nil || all.Total != 4 || len(all.Holdings) != 4 || all.Holdings[0].ID != books[0].AssetID {
		t.Fatal("listing order or count", all, err)
	}
	for _, tc := range []struct {
		query, format, status string
		want                  int
	}{
		{"", "epub", "all", 3},
		{"", "pdf", "all", 1},
		{"", "all", "checked", 1},
		{"", "epub", "review", 2},
		{"UNSCANNED", "all", "all", 2},
		{books[2].SHA256[:12], "all", "all", 1},
		{"paper.pdf", "all", "all", 1},
		{"no such title", "all", "all", 0},
	} {
		p, err := FindManaged(ctx, root, tc.query, tc.format, tc.status, 10, 0)
		if err != nil || p.Total != tc.want || len(p.Holdings) != tc.want {
			t.Fatal(tc, p.Total, err)
		}
	}
	page, err := FindManaged(ctx, root, "", "all", "all", 2, 1)
	if err != nil || page.Total != 4 || len(page.Holdings) != 2 || page.Holdings[0].ID != books[1].AssetID || page.Holdings[0].Status != "checked" {
		t.Fatal("paging", page, err)
	}
	for _, bad := range []struct {
		format, status string
		limit, offset  int
	}{{"exe", "all", 10, 0}, {"all", "pending", 10, 0}, {"all", "all", 0, 0}, {"all", "all", 101, 0}, {"all", "all", 10, -1}} {
		if _, err := FindManaged(ctx, root, "", bad.format, bad.status, bad.limit, bad.offset); err == nil {
			t.Fatal("invalid filter accepted", bad)
		}
	}
}

func TestFindManagedAudioCreditsFromRetainedSources(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	// Two separately credited synthetic tracks and a whole-book encoding name
	// the same linked narration. A source whose link names another item does not.
	first, second := mp3Track(41), mp3Track(42)
	whole, unrelated := mp4Audiobook(30), mp4Audiobook(31)
	files := map[string][]byte{
		"first/content.mp3": first,
		"first/receipt.json": audioReceipt(t, first, "synthetic-book", "part01.mp3", "731", "synthetic-book", map[string]any{
			"source_format": "64Kbps MP3", "position": 1, "tracks": 2, "title": "Chapter Lantern",
			"readers": []map[string]string{{"librivox_reader_id": "987654321", "name": "Ada Synthetic Reader"}},
		}),
		"second/content.mp3": second,
		"second/receipt.json": audioReceipt(t, second, "synthetic-book", "part02.mp3", "731", "synthetic-book", map[string]any{
			"source_format": "64Kbps MP3", "position": 2, "tracks": 2, "title": "Chapter Harbour",
			"readers": []map[string]string{{"librivox_reader_id": "876543219", "name": "Grace Synthetic Reader"}},
		}),
		"whole/content.m4b":      whole,
		"whole/receipt.json":     audioReceipt(t, whole, "synthetic-book", "whole.m4b", "731", "synthetic-book", nil),
		"unrelated/content.m4b":  unrelated,
		"unrelated/receipt.json": audioReceipt(t, unrelated, "unrelated", "other.m4b", "999", "wrong-item", nil),
	}
	folder := t.TempDir()
	writeTree(t, folder, files)
	if _, err := Ingest(ctx, IngestRequest{Library: root, Folder: folder, Apply: true}); err != nil {
		t.Fatal(err)
	}
	journals := map[string][]byte{}
	for _, name := range []string{holdingsName, operationsName} {
		raw, err := os.ReadFile(filepath.Join(root, ".nemalo", name))
		if err != nil {
			t.Fatal(err)
		}
		journals[name] = raw
	}
	for _, tc := range []struct {
		query, format, status string
		want                  int
	}{
		{"  ADA SYNTHETIC READER  ", "all", "all", 1},
		{"grace synthetic reader", "all", "all", 1},
		{"987654321", "mp3", "all", 1},
		{"chapter lantern", "mp3", "all", 1},
		{"CHAPTER HARBOUR", "mp3", "all", 1},
		{"reading 731", "all", "all", 3},
		{"LIBRIVOX:731", "mp3", "review", 2},
		{"librivox:731", "m4b", "all", 1},
		{"librivox:731", "mp3", "checked", 0},
		{"ada synthetic reader", "m4b", "all", 0},
		{"librivox:999", "all", "all", 0},
		{"unrecorded narrator", "all", "all", 0},
		{"", "all", "all", 4},
	} {
		page, err := FindManaged(ctx, root, tc.query, tc.format, tc.status, 10, 0)
		if err != nil || page.Total != tc.want || len(page.Holdings) != tc.want {
			t.Fatalf("%+v: total=%d page=%d err=%v", tc, page.Total, len(page.Holdings), err)
		}
	}
	firstPage, err := FindManaged(ctx, root, "librivox:731", "all", "all", 1, 0)
	if err != nil || len(firstPage.Holdings) != 1 {
		t.Fatal(firstPage, err)
	}
	nextPage, err := FindManaged(ctx, root, "librivox:731", "all", "all", 1, 1)
	if err != nil || nextPage.Total != 3 || len(nextPage.Holdings) != 1 || nextPage.Holdings[0].ID == firstPage.Holdings[0].ID {
		t.Fatal(nextPage, err)
	}
	for name, before := range journals {
		after, err := os.ReadFile(filepath.Join(root, ".nemalo", name))
		if err != nil || !bytes.Equal(after, before) {
			t.Fatalf("query changed %s: %v", name, err)
		}
	}
}
