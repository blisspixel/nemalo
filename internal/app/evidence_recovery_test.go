package app

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestCompactEvidenceAfterOfflineCopyAndInterruptedJournal(t *testing.T) {
	req, _ := evidenceHolding(t, "original.epub", evidenceBook(t))
	req.UnitsMode, req.MaxBytes = "selected", 8
	service := Service{Scanner: citationNoScan{t}}
	first, err := service.Content(t.Context(), req)
	if err != nil || first.Continuation == "" || len(first.Units) != 1 {
		t.Fatalf("initial passage: %s %v", first.Status, err)
	}
	replay := replaySelection(t, req, first)
	root := filepath.Join(t.TempDir(), "restored")
	copyDirRecursive(t, req.Root, root)
	replay.Catalog, replay.Root = root, root
	checkReplay := func() {
		t.Helper()
		got, err := service.Content(t.Context(), replay)
		// A relocated library has a different display path. Every binding,
		// the quotation and the continuation must survive unchanged.
		want := first
		want.Library = root
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("restored replay: %s %v", got.Status, err)
		}
	}
	checkReplay()

	// Simulate an interrupted append to the disposable copy only.
	journal := filepath.Join(root, ".nemalo", "operations.jsonl")
	before, err := os.ReadFile(journal)
	if err != nil {
		t.Fatal(err)
	}
	torn := append(before, `{"schema_version":`...)
	if err := os.WriteFile(journal, torn, 0600); err != nil {
		t.Fatal(err)
	}
	type outcome struct {
		result content.Result
		err    error
	}
	reads := make(chan outcome, 2)
	for range cap(reads) {
		go func() {
			got, err := (Service{}).Content(t.Context(), replay)
			reads <- outcome{got, err}
		}()
	}
	for range cap(reads) {
		read := <-reads
		noEvidencePayload(t, read.result, read.err)
		if read.result.Status != "needs_review" {
			t.Fatal(read.result.Status)
		}
	}
	if got, err := os.ReadFile(journal); err != nil || !bytes.Equal(got, torn) {
		t.Fatal("read changed interrupted journal", err)
	}

	// Only a writer may recover the tail. Adding another book cannot
	// silently retarget the saved passage to the new holding.
	source := filepath.Join(t.TempDir(), "another.epub")
	if err := os.WriteFile(source, epubWithText("A different passage."), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Import(t.Context(), library.ImportRequest{Library: root, Source: source, Apply: true}); err != nil {
		t.Fatal(err)
	}
	state, err := library.CheckLibrary(t.Context(), root)
	if err != nil || state.Holdings != 2 || state.Verified != 2 || len(state.Issues) != 0 {
		t.Fatalf("after recovery: %+v %v", state, err)
	}
	checkReplay()
}
