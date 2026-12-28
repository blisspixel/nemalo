package app

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/scanner"
)

type evidenceWriterScan func()

func (scan evidenceWriterScan) Scan(context.Context, string) scanner.Result {
	scan()
	return scanner.Result{Tool: "synthetic", Status: "unavailable"}
}

func TestCompactEvidenceDuringAppliedImport(t *testing.T) {
	ctx := t.Context()
	req, _ := evidenceHolding(t, "original.epub", evidenceBook(t))
	before, err := library.LibraryStatus(ctx, req.Root)
	if err != nil {
		t.Fatal(err)
	}
	type reader struct {
		service Service
		want    content.Result
		replay  content.Request
		busy    content.Result
		err     error
	}
	modes := [...]struct {
		name  string
		units int
	}{{"selected", 1}, {"none", 0}}
	var readers [len(modes)]reader
	for i, mode := range modes {
		r := &readers[i]
		r.service.DerivationCache = content.NewDerivationCache(1 << 20)
		req.UnitsMode, req.MaxBytes = mode.name, 8
		r.want, err = r.service.Content(ctx, req)
		if err != nil || r.want.Text == "" || r.want.Continuation == "" || len(r.want.Units) != mode.units {
			t.Fatalf("initial %s read: %s %v", mode.name, r.want.Status, err)
		}
		r.replay = replaySelection(t, req, r.want)
	}

	source := filepath.Join(t.TempDir(), "another.epub")
	if err := os.WriteFile(source, epubWithText("A different passage."), 0600); err != nil {
		t.Fatal(err)
	}
	// Applied import scans under the exclusive library lock. Keep it there
	// until both independent readers have attempted their warmed replays.
	scans := 0
	writer := Service{Scanner: evidenceWriterScan(func() {
		scans++
		var wg sync.WaitGroup
		for i := range readers {
			r := &readers[i]
			wg.Go(func() {
				r.busy, r.err = r.service.Content(ctx, r.replay)
			})
		}
		wg.Wait()
	})}
	result, err := writer.Import(ctx, library.ImportRequest{Library: req.Root, Source: source, Apply: true, Scan: true})
	if err != nil || !result.Applied || result.AlreadyHeld || result.Status != "review" || scans != 1 {
		t.Fatalf("import: %+v, scans=%d, error=%v", result, scans, err)
	}
	after, err := library.LibraryStatus(ctx, req.Root)
	if err != nil || after.OperationsSequence != before.OperationsSequence+2 {
		t.Fatalf("expected one import intent and completion: %+v, %v", after, err)
	}
	check, err := library.CheckLibrary(ctx, req.Root)
	if err != nil || check.Holdings != 2 || check.Verified != 2 || len(check.Issues) != 0 {
		t.Fatalf("after import: %+v, %v", check, err)
	}
	for _, r := range readers {
		noEvidencePayload(t, r.busy, r.err)
		if !errors.Is(r.err, library.ErrBusy) || r.busy.StaleBinding != "" || r.busy.Status != "unavailable" {
			t.Fatalf("%s replay under writer lock: %+v, %v", r.replay.UnitsMode, r.busy, r.err)
		}
		got, err := r.service.Content(ctx, r.replay)
		if err != nil || !reflect.DeepEqual(got, r.want) {
			t.Fatalf("%s replay after import: %s %v", r.replay.UnitsMode, got.Status, err)
		}
	}
}
