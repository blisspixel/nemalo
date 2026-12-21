package library

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestReadingListOutsideControlAndProviderValidation(t *testing.T) {
	ctx := context.Background()
	lib := t.TempDir()
	if _, err := Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}
	listDir := t.TempDir()
	listFile := filepath.Join(listDir, "reading.json")

	// Reject paths targeting .nemalo or library assets/cleanup.
	for _, badPath := range []string{
		filepath.Join(lib, ".nemalo", "reading.json"),
		filepath.Join(lib, "assets", "reading.json"),
		filepath.Join(lib, "cleanup", "reading.json"),
	} {
		if _, err := ReadingListAdd(ctx, ReadingListAddRequest{
			Path: badPath, Library: lib, Title: "Blocked",
			Provider: "libby", URL: "https://share.libbyapp.com/title/1234",
		}); err == nil {
			t.Fatalf("expected containment refusal for %s", badPath)
		}
	}

	// Reject invalid URLs, schemes, credentials, and mismatched hosts.
	for _, tc := range []struct {
		name     string
		provider string
		url      string
	}{
		{"http scheme", "libby", "http://share.libbyapp.com/title/123"},
		{"javascript scheme", "library_catalog", "javascript:alert(1)"},
		{"file scheme", "library_catalog", "file:///etc/passwd"},
		{"userinfo", "libby", "https://patron:pin@share.libbyapp.com/title/123"},
		{"bad libby host", "libby", "https://evil.example/title/123"},
		{"libby root path", "libby", "https://share.libbyapp.com/"},
		{"bad palace host", "palace", "https://notpalace.example/WA0060"},
		{"localhost", "library_catalog", "https://localhost/book"},
		{"private ip", "library_catalog", "https://10.0.0.5/book"},
		{"unknown provider", "other", "https://example.org/book"},
	} {
		if _, err := ReadingListAdd(ctx, ReadingListAddRequest{
			Path:     listFile,
			Title:    "Test",
			Provider: tc.provider,
			URL:      tc.url,
		}); err == nil {
			t.Fatalf("%s unexpectedly accepted %q", tc.name, tc.url)
		}
	}
	if _, err := os.Stat(listFile); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("rejected adds wrote reading list file", err)
	}
}

func TestReadingListProofLocalVsExternalSameTitleOffline(t *testing.T) {
	ctx := context.Background()
	lib := t.TempDir()
	if _, err := Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}
	epub := writeEPUBWithTitle(t, t.TempDir(), "Shared Title")
	held, err := Import(ctx, ImportRequest{Library: lib, Source: epub, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	holdingsBefore := mustRead(t, filepath.Join(lib, ".nemalo", holdingsName))

	listFile := filepath.Join(t.TempDir(), "list.json")
	libbyRes, err := ReadingListAdd(ctx, ReadingListAddRequest{
		Path:       listFile,
		Library:    lib,
		ID:         "libby-shared",
		Title:      "Shared Title",
		Provider:   "libby",
		URL:        "https://share.libbyapp.com/title/987654",
		CatalogURL: "https://www.krl.org/resources/download/",
		Provenance: "Kitsap Regional Library",
	})
	if err != nil || libbyRes.Action != "added" || libbyRes.Total != 1 {
		t.Fatal(libbyRes, err)
	}
	palaceRes, err := ReadingListAdd(ctx, ReadingListAddRequest{
		Path:       listFile,
		Library:    lib,
		ID:         "palace-wa0060",
		Title:      "Shared Title",
		Provider:   "palace",
		URL:        "https://catalog.thepalaceproject.org/WA0060",
		Provenance: "Kitsap Palace catalog",
	})
	if err != nil || palaceRes.Total != 2 {
		t.Fatal(palaceRes, err)
	}
	localRes, err := ReadingListAdd(ctx, ReadingListAddRequest{
		Path:    listFile,
		Library: lib,
		ID:      "local-shared",
		Title:   "Shared Title",
		AssetID: held.AssetID,
	})
	if err != nil || localRes.Total != 3 {
		t.Fatal(localRes, err)
	}

	// Status with library attached: external entries never match local holdings by title.
	status, err := ReadingListStatus(ctx, listFile, lib)
	if err != nil || status.Total != 3 || status.LibraryID == "" {
		t.Fatal(status, err)
	}
	if status.Entries[0].ActionState != ReadingListActionOpenProvider || status.Entries[0].Availability != ReadingListAvailabilityUnknown || status.Entries[0].HoldingPath != "" {
		t.Fatal("libby entry misclassified:", status.Entries[0])
	}
	if status.Entries[1].ActionState != ReadingListActionOpenProvider || status.Entries[1].Availability != ReadingListAvailabilityUnknown {
		t.Fatal("palace entry misclassified:", status.Entries[1])
	}
	if status.Entries[2].ActionState != ReadingListActionReadOffline || status.Entries[2].Availability != ReadingListAvailabilityLocalHeld || status.Entries[2].HoldingFormat != "epub" {
		t.Fatal("local entry not resolved offline:", status.Entries[2])
	}

	// Status without a library still keeps external entries as open_in_provider and marks local holding missing.
	offlineNoLib, err := ReadingListStatus(ctx, listFile, "")
	if err != nil || offlineNoLib.Entries[0].ActionState != ReadingListActionOpenProvider || offlineNoLib.Entries[2].ActionState != ReadingListActionMissingLocal {
		t.Fatal(offlineNoLib, err)
	}

	// Removal removes only the targeted entry and leaves library holdings untouched.
	rem, err := ReadingListRemove(ctx, listFile, lib, "palace-wa0060")
	if err != nil || rem.Action != "removed" || rem.Total != 2 || rem.Entry.ID != "palace-wa0060" {
		t.Fatal(rem, err)
	}
	if !bytes.Equal(holdingsBefore, mustRead(t, filepath.Join(lib, ".nemalo", holdingsName))) {
		t.Fatal("reading list operations modified library holdings")
	}
}

func writeEPUBWithTitle(t *testing.T, dir, title string) string {
	t.Helper()
	return writeEPUBMetadata(t, dir, "Chapter One text for reading.", "<dc:title>"+title+"</dc:title>")
}

func FuzzParseReadingList(f *testing.F) {
	f.Add([]byte(`{"schema":"nemalo-reading-list/1","schema_version":1,"entries":[{"id":"e1","title":"Book","kind":"external_handoff","provider":"libby","url":"https://share.libbyapp.com/title/1","added_at":"2026-12-21T00:00:00Z"}]}`))
	f.Add([]byte(`{}`))
	f.Add([]byte(`{"schema":"nemalo-reading-list/1","schema_version":2,"entries":[]}`))
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 65536 {
			t.Skip()
		}
		if err := uniqueKeys(data); err != nil {
			return
		}
		var list ReadingList
		if err := decodeStrictJSON(data, &list, "reading list"); err != nil {
			return
		}
		_ = list.Validate()
	})
}
