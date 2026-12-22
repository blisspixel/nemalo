package library

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func padOperationsJournalTo(t *testing.T, root string, libID string, h ImportResult, targetBytes int) {
	t.Helper()
	opsPath := filepath.Join(root, ".nemalo", operationsName)
	data, err := os.ReadFile(opsPath)
	if err != nil {
		t.Fatal(err)
	}
	lines := bytes.Split(bytes.TrimSuffix(data, []byte{'\n'}), []byte{'\n'})
	seq := len(lines)
	padSource := strings.Repeat("p", 4000)
	var buf bytes.Buffer
	buf.Write(data)
	for i := 1; buf.Len() < targetBytes; i++ {
		rem := targetBytes - buf.Len()
		srcStr := padSource
		if rem < 9000 {
			srcStr = "p"
		}
		opID := fmt.Sprintf("operation:%032x", 1000+i)
		var pair bytes.Buffer
		pairSeq := seq
		for _, ev := range []string{"rescan_intent", "rescan_completed"} {
			pairSeq++
			op := operation{
				SchemaVersion: 1,
				Sequence:      pairSeq,
				LibraryID:     libID,
				OperationID:   opID,
				Event:         ev,
				Source:        srcStr,
				AssetID:       h.AssetID,
				Format:        h.Format,
				Bytes:         h.Bytes,
				Status:        h.Status,
				Reason:        h.Reason,
				At:            time.Unix(1700001000+int64(pairSeq), 0).UTC().Format(time.RFC3339Nano),
			}
			rec, err := recordBytes(op)
			if err != nil {
				t.Fatal(err)
			}
			pair.Write(rec)
		}
		if buf.Len()+pair.Len() > maxOperations {
			break
		}
		buf.Write(pair.Bytes())
		seq = pairSeq
	}
	if buf.Len() > maxOperations {
		t.Fatalf("padded beyond maxOperations (%d > %d)", buf.Len(), maxOperations)
	}
	if err := os.WriteFile(opsPath, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
}

func TestWave37JournalHeadroomAndWarning(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	st, err := Initialize(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if len(st.Journals) != 4 {
		t.Fatalf("expected 4 journals from Initialize, got %+v", st.Journals)
	}
	imp, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUB(t, t.TempDir()), Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	st, err = LibraryStatus(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	for _, j := range st.Journals {
		if j.Warning {
			t.Fatalf("unexpected early warning on small library: %+v", j)
		}
	}

	// Fill operations.jsonl to >= 90% capacity while remaining valid and healthy.
	padOperationsJournalTo(t, root, st.LibraryID, imp, (maxOperations*91)/100)
	st, err = LibraryStatus(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	var opsUsage JournalUsage
	for _, j := range st.Journals {
		if j.Name == operationsName {
			opsUsage = j
		}
	}
	if !opsUsage.Warning || opsUsage.Percent < 90 || opsUsage.LimitBytes != int64(maxOperations) {
		t.Fatalf("expected >= 90%% warning on operations.jsonl, got %+v", opsUsage)
	}

	chk, err := CheckLibrary(ctx, root)
	if err != nil {
		t.Fatalf("CheckLibrary failed on healthy >=90%% library: %v", err)
	}
	if !chk.Healthy || len(chk.Journals) != 4 {
		t.Fatalf("unexpected CheckLibrary result: %+v", chk)
	}
	hasNext := false
	for _, n := range chk.Next {
		if strings.Contains(n, operationsName) && strings.Contains(n, "journal_full") {
			hasNext = true
		}
	}
	if !hasNext {
		t.Fatalf("CheckLibrary missing journal headroom advisory in Next: %+v", chk.Next)
	}
	_ = slices.Contains(chk.Next, "")
}

func TestWave37ErrJournalFullPreservesRecords(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	st, err := Initialize(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	imp, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUB(t, t.TempDir()), Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	// Leave < 800 bytes remaining in operations.jsonl so the next import fails roomFor.
	padOperationsJournalTo(t, root, st.LibraryID, imp, maxOperations-750)

	opsPath := filepath.Join(root, ".nemalo", operationsName)
	holdsPath := filepath.Join(root, ".nemalo", holdingsName)
	beforeOps, err := os.ReadFile(opsPath)
	if err != nil {
		t.Fatal(err)
	}
	beforeHolds, err := os.ReadFile(holdsPath)
	if err != nil {
		t.Fatal(err)
	}

	other := writeEPUBParagraph(t, t.TempDir(), "Distinct book triggers journal_full.")
	_, err = Import(ctx, ImportRequest{Library: root, Source: other, Apply: true})
	if !errors.Is(err, ErrJournalFull) || !strings.Contains(err.Error(), "nemalo library status") {
		t.Fatalf("expected wrapped ErrJournalFull, got %v", err)
	}
	afterOps, err := os.ReadFile(opsPath)
	if err != nil || !bytes.Equal(beforeOps, afterOps) {
		t.Fatalf("operations.jsonl modified on journal_full refusal: %v", err)
	}
	afterHolds, err := os.ReadFile(holdsPath)
	if err != nil || !bytes.Equal(beforeHolds, afterHolds) {
		t.Fatalf("holdings.jsonl modified on journal_full refusal: %v", err)
	}

	// Verify bookmark journal also wraps ErrJournalFull.
	if _, err = EnableBookmarks(ctx, root); err != nil {
		t.Fatal(err)
	}
	prevMax := maxBookmarkBytes
	maxBookmarkBytes = 256
	t.Cleanup(func() { maxBookmarkBytes = prevMax })
	_, err = SaveBookmark(ctx, root, testLocation(5, 0, 0))
	if !errors.Is(err, ErrJournalFull) {
		t.Fatalf("expected ErrJournalFull on bookmark cap, got %v", err)
	}
}
