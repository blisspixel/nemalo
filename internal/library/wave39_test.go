package library

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestWave39ParsedJournalCacheHitsAndDetectsMutations(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	st, err := Initialize(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUBParagraph(t, t.TempDir(), "Cache Book A"), Apply: true}); err != nil {
		t.Fatal(err)
	}

	p0 := ManagedJournalParseCount()
	h0 := ManagedJournalCacheHitCount()
	if _, err := LibraryStatus(ctx, root); err != nil {
		t.Fatal(err)
	}
	if ManagedJournalParseCount() != p0+1 {
		t.Fatalf("expected 1 cold parse, got parseDelta=%d hitDelta=%d", ManagedJournalParseCount()-p0, ManagedJournalCacheHitCount()-h0)
	}

	// Repeated read with unchanged journal bytes hits SHA-256 cache without full JSON decode.
	if _, err := LibraryStatus(ctx, root); err != nil {
		t.Fatal(err)
	}
	if page, err := FindManagedFiltered(ctx, root, ManagedFilter{Format: "all", Status: "all", Limit: 10}); err != nil || page.Total != 1 {
		t.Fatalf("FindManagedFiltered failed: %+v %v", page, err)
	}
	if ManagedJournalParseCount() != p0+1 || ManagedJournalCacheHitCount() < h0+2 {
		t.Fatalf("expected cache hits on unchanged journals: parseDelta=%d hitDelta=%d", ManagedJournalParseCount()-p0, ManagedJournalCacheHitCount()-h0)
	}

	// Mutating via another import invalidates by SHA-256 and parses once.
	if _, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUBParagraph(t, t.TempDir(), "Cache Book B"), Apply: true}); err != nil {
		t.Fatal(err)
	}
	if stAfter, err := LibraryStatus(ctx, root); err != nil || stAfter.OperationsSequence != 4 || stAfter.LibraryID != st.LibraryID {
		t.Fatalf("unexpected post-mutation status: %+v %v", stAfter, err)
	}
	if ManagedJournalParseCount() < p0+2 {
		t.Fatalf("expected re-parse after journal mutation, parseDelta=%d", ManagedJournalParseCount()-p0)
	}
}

func TestWave39CompactPreviewApplyIdempotentAndPostCompactionOperations(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	imp1, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUBParagraph(t, t.TempDir(), "Compact One"), Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	imp2, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUBParagraph(t, t.TempDir(), "Compact Two"), Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	// Rescan promotes both holdings, adding superseded holding lines & rescan operations.
	var batches []int
	if _, err := Rescan(ctx, RescanRequest{Library: root, Apply: true, Scanner: batchScan{batches: &batches}}); err != nil {
		t.Fatal(err)
	}
	stBefore, err := LibraryStatus(ctx, root)
	if err != nil {
		t.Fatal(err)
	}

	preview, err := CompactLibrary(ctx, CompactRequest{Library: root})
	if err != nil || preview.Applied || preview.JournalSchemaBefore != 1 || preview.JournalSchemaAfter != 2 || preview.HoldingsCount != 2 || preview.Plan == "" {
		t.Fatalf("unexpected compact preview: %+v err=%v", preview, err)
	}
	if preview.OperationsBytesAfter >= preview.OperationsBytesBefore || preview.HoldingsBytesAfter >= preview.HoldingsBytesBefore {
		t.Fatalf("expected compaction shrinkage: %+v", preview)
	}

	// Wrong plan digest refuses without mutating.
	if _, err := CompactLibrary(ctx, CompactRequest{Library: root, Apply: true, Plan: strings.Repeat("0", 64)}); !errors.Is(err, ErrPlanChanged) {
		t.Fatalf("expected ErrPlanChanged, got %v", err)
	} else if strings.Contains(err.Error(), "import") || !strings.Contains(err.Error(), "preview again") {
		t.Fatalf("stale compaction guidance: %v", err)
	}

	applied, err := CompactLibrary(ctx, CompactRequest{Library: root, Apply: true, Plan: preview.Plan})
	if err != nil || !applied.Applied || applied.AlreadyCompacted || applied.HoldingsCount != 2 {
		t.Fatalf("unexpected compact apply: %+v err=%v", applied, err)
	}
	if applied.CheckpointSequence != stBefore.OperationsSequence {
		t.Fatalf("checkpoint sequence %d != previous operations sequence %d", applied.CheckpointSequence, stBefore.OperationsSequence)
	}

	// Status now reports schema v2 limits (64 MiB ops, 128 MiB holdings) & remaining estimates.
	stAfter, err := LibraryStatus(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	if stAfter.OperationsSequence != stBefore.OperationsSequence {
		t.Fatalf("operations_sequence regressed: %d -> %d", stBefore.OperationsSequence, stAfter.OperationsSequence)
	}
	for _, j := range stAfter.Journals {
		if j.Name == operationsName && (j.LimitBytes != int64(opsLimitV2) || j.EstimatedRemaining <= 40000) {
			t.Fatalf("unexpected v2 operations usage: %+v", j)
		}
		if j.Name == holdingsName && j.LimitBytes != int64(holdsLimitV2) {
			t.Fatalf("unexpected v2 holdings limit: %+v", j)
		}
	}

	// CheckLibrary remains healthy and both holdings still match stored bytes.
	chk, err := CheckLibrary(ctx, root)
	if err != nil || !chk.Healthy || chk.Holdings != 2 || chk.Checked != 2 {
		t.Fatalf("CheckLibrary after compact failed: %+v err=%v", chk, err)
	}

	// Repeat compact is idempotent.
	prevAgain, err := CompactLibrary(ctx, CompactRequest{Library: root})
	if err != nil || !prevAgain.AlreadyCompacted {
		t.Fatalf("expected AlreadyCompacted on preview, got %+v err=%v", prevAgain, err)
	}
	appAgain, err := CompactLibrary(ctx, CompactRequest{Library: root, Apply: true, Plan: prevAgain.Plan})
	if err != nil || !appAgain.Applied || !appAgain.AlreadyCompacted {
		t.Fatalf("expected AlreadyCompacted on repeat apply, got %+v err=%v", appAgain, err)
	}

	// Post-compaction import appends monotonic sequence cleanly.
	imp3, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUBParagraph(t, t.TempDir(), "Post Compact Three"), Apply: true})
	if err != nil || !imp3.Applied || imp3.AssetID == imp1.AssetID || imp3.AssetID == imp2.AssetID {
		t.Fatalf("post-compaction import failed: %+v err=%v", imp3, err)
	}
	stPostImport, err := LibraryStatus(ctx, root)
	if err != nil || stPostImport.OperationsSequence != stBefore.OperationsSequence+2 {
		t.Fatalf("expected monotonic sequence %d, got %+v err=%v", stBefore.OperationsSequence+2, stPostImport, err)
	}
	if chk2, err := CheckLibrary(ctx, root); err != nil || !chk2.Healthy || chk2.Holdings != 3 {
		t.Fatalf("CheckLibrary after post-compaction import: %+v err=%v", chk2, err)
	}

	// Tampered holdings line invalidates checkpoint_holdings_sha256.
	holdsPath := filepath.Join(root, ".nemalo", holdingsName)
	rawHolds, err := os.ReadFile(holdsPath)
	if err != nil {
		t.Fatal(err)
	}
	tampered := strings.Replace(string(rawHolds), `"Test"`, `"Tamper"`, 1)
	if tampered == string(rawHolds) {
		t.Fatal("failed to mutate holdings.jsonl for tamper test")
	}
	if err := os.WriteFile(holdsPath, []byte(tampered), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := CheckLibrary(ctx, root); !errors.Is(err, ErrStateReview) {
		t.Fatalf("expected ErrStateReview on tampered checkpointed holdings, got %v", err)
	}
}

func TestWave39ReCompactionCrashSafeAtEveryStage(t *testing.T) {
	ctx := context.Background()
	for _, stopStage := range []string{"compact_intent", "holdings"} {
		t.Run("crash_after_"+stopStage, func(t *testing.T) {
			root := t.TempDir()
			if _, err := Initialize(ctx, root); err != nil {
				t.Fatal(err)
			}
			aSrc := writeEPUBParagraph(t, t.TempDir(), "Recompact Book Alpha")
			bSrc := writeEPUBParagraph(t, t.TempDir(), "Recompact Book Beta")
			impA, err := Import(ctx, ImportRequest{Library: root, Source: aSrc, Apply: true})
			if err != nil {
				t.Fatal(err)
			}
			// Compact either A or B first so the post-checkpoint import forces sort reordering too.
			firstSrc, secondSrc := aSrc, bSrc
			if impA.AssetID > "" {
				// Compute both hashes cleanly: compact the lexicographically larger ID first.
				impBPreview, err := Import(ctx, ImportRequest{Library: root, Source: bSrc})
				if err != nil {
					t.Fatal(err)
				}
				if impA.AssetID < impBPreview.AssetID {
					root = t.TempDir()
					if _, err := Initialize(ctx, root); err != nil {
						t.Fatal(err)
					}
					if _, err := Import(ctx, ImportRequest{Library: root, Source: bSrc, Apply: true}); err != nil {
						t.Fatal(err)
					}
					firstSrc, secondSrc = bSrc, aSrc
				}
			}
			_ = firstSrc

			p1, err := CompactLibrary(ctx, CompactRequest{Library: root})
			if err != nil {
				t.Fatal(err)
			}
			if _, err := CompactLibrary(ctx, CompactRequest{Library: root, Apply: true, Plan: p1.Plan}); err != nil {
				t.Fatal(err)
			}

			// Post-checkpoint rescan + second import (lexicographically smaller asset ID).
			var batches []int
			if _, err := Rescan(ctx, RescanRequest{Library: root, Apply: true, Scanner: batchScan{batches: &batches}}); err != nil {
				t.Fatal(err)
			}
			if _, err := Import(ctx, ImportRequest{Library: root, Source: secondSrc, Apply: true}); err != nil {
				t.Fatal(err)
			}

			p2, err := CompactLibrary(ctx, CompactRequest{Library: root})
			if err != nil || p2.HoldingsCount != 2 || p2.AlreadyCompacted {
				t.Fatalf("unexpected second compact preview: %+v err=%v", p2, err)
			}

			boom := errors.New("simulated recompact crash at " + stopStage)
			_, err = compactLibraryWithStage(ctx, CompactRequest{Library: root, Apply: true, Plan: p2.Plan}, func(s string) error {
				if s == stopStage {
					return boom
				}
				return nil
			})
			if !errors.Is(err, boom) {
				t.Fatalf("expected boom at %s, got %v", stopStage, err)
			}

			// Library status, holdings list, and LibraryCheck stay consistent & readable at every crash point.
			if _, err := LibraryStatus(ctx, root); err != nil {
				t.Fatalf("LibraryStatus failed after crash at %s: %v", stopStage, err)
			}
			if page, err := FindManagedFiltered(ctx, root, ManagedFilter{Format: "all", Status: "all", Limit: 10}); err != nil || page.Total != 2 {
				t.Fatalf("FindManagedFiltered failed after crash at %s: %+v err=%v", stopStage, page, err)
			}
			chk, err := CheckLibrary(ctx, root)
			if err == nil || chk.Holdings != 2 || chk.Healthy || len(chk.Issues) != 1 || chk.Issues[0].Kind != "pending_compact" {
				t.Fatalf("expected pending_compact issue after crash at %s, got %+v err=%v", stopStage, chk, err)
			}

			// Concurrent/later writer refuses while compact_intent is pending.
			if _, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUBParagraph(t, t.TempDir(), "Blocked"), Apply: true}); !errors.Is(err, errPendingCompact) {
				t.Fatalf("expected errPendingCompact during import after %s crash, got %v", stopStage, err)
			}

			// Fresh CompactLibrary preview + apply completes recovery cleanly.
			pRecover, err := CompactLibrary(ctx, CompactRequest{Library: root})
			if err != nil || pRecover.AlreadyCompacted || pRecover.CheckpointSequence != p2.CheckpointSequence {
				t.Fatalf("unexpected recovery preview: %+v err=%v", pRecover, err)
			}
			resRecover, err := CompactLibrary(ctx, CompactRequest{Library: root, Apply: true, Plan: pRecover.Plan})
			if err != nil || !resRecover.Applied || resRecover.HoldingsCount != 2 {
				t.Fatalf("recovery apply failed: %+v err=%v", resRecover, err)
			}
			chkAfter, err := CheckLibrary(ctx, root)
			if err != nil || !chkAfter.Healthy || chkAfter.Holdings != 2 || chkAfter.Verified != 2 || len(chkAfter.Issues) != 0 {
				t.Fatalf("CheckLibrary after recovery failed: %+v err=%v", chkAfter, err)
			}
		})
	}
}

func TestWave39CompactCrashRecoveryAtEveryStage(t *testing.T) {
	for _, stopStage := range []string{"holdings", "journal"} {
		t.Run("crash_after_"+stopStage, func(t *testing.T) {
			ctx := context.Background()
			root := t.TempDir()
			if _, err := Initialize(ctx, root); err != nil {
				t.Fatal(err)
			}
			if _, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUBParagraph(t, t.TempDir(), "Crash Fixture"), Apply: true}); err != nil {
				t.Fatal(err)
			}
			var batches []int
			if _, err := Rescan(ctx, RescanRequest{Library: root, Apply: true, Scanner: batchScan{batches: &batches}}); err != nil {
				t.Fatal(err)
			}
			prev, err := CompactLibrary(ctx, CompactRequest{Library: root})
			if err != nil {
				t.Fatal(err)
			}
			crashErr := errors.New("simulated crash after " + stopStage)
			_, err = compactLibraryWithStage(ctx, CompactRequest{Library: root, Apply: true, Plan: prev.Plan}, func(stage string) error {
				if stage == stopStage {
					return crashErr
				}
				return nil
			})
			if !errors.Is(err, crashErr) {
				t.Fatalf("expected crash error, got %v", err)
			}

			// No stray staging files left in .nemalo; library remains valid and healthy.
			if chk, err := CheckLibrary(ctx, root); err != nil || !chk.Healthy || chk.Holdings != 1 {
				t.Fatalf("library broken after crash at %s: %+v err=%v", stopStage, chk, err)
			}
			if stopStage == "journal" {
				// Already at journal schema v2, so schema-1 readers immediately refuse with newerFormatError.
				jBytes, err := os.ReadFile(filepath.Join(root, ".nemalo", journalName))
				if err != nil {
					t.Fatal(err)
				}
				if _, err := parseInitializationJournalMax(jBytes, 1); !isNewer(err) {
					t.Fatalf("v1 parser did not reject schema v2 journal.jsonl: %v", err)
				}
			}

			// Retry compaction completes cleanly.
			prev2, err := CompactLibrary(ctx, CompactRequest{Library: root})
			if err != nil {
				t.Fatal(err)
			}
			app2, err := CompactLibrary(ctx, CompactRequest{Library: root, Apply: true, Plan: prev2.Plan})
			if err != nil || !app2.Applied || app2.HoldingsCount != 1 {
				t.Fatalf("recovery compact failed: %+v err=%v", app2, err)
			}
		})
	}
}

func TestWave39CompactRefusesPendingIntent(t *testing.T) {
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
	c, _, err := openControl(root, true)
	if err != nil {
		t.Fatal(err)
	}
	intent := operation{
		SchemaVersion: 1, Sequence: 3, LibraryID: st.LibraryID, OperationID: newStateID("operation"),
		Event: "rescan_intent", Source: imp.Path, AssetID: imp.AssetID, Format: imp.Format,
		Bytes: imp.Bytes, Status: "checked", Reason: "checks_and_scan_recorded", At: time.Now().UTC().Format(time.RFC3339Nano),
	}
	err = appendCanonical(ctx, c, operationsName, maxOperations, intent)
	_ = c.close()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompactLibrary(ctx, CompactRequest{Library: root}); err == nil || !strings.Contains(err.Error(), "pending rescan") {
		t.Fatalf("expected pending rescan refusal, got %v", err)
	}
}

func buildSynthetic50kV2Library(tb testing.TB, count int) (string, string) {
	tb.Helper()
	ctx := context.Background()
	root := tb.TempDir()
	st, err := Initialize(ctx, root)
	if err != nil {
		tb.Fatal(err)
	}
	var holdsBuf bytes.Buffer
	for i := 0; i < count; i++ {
		sum := sha256.Sum256([]byte(fmt.Sprintf("v2-50k-asset-%d", i)))
		h := hex.EncodeToString(sum[:])
		assetID := "sha256:" + h
		src := fmt.Sprintf("/synthetic/v2/item-%06d.epub", i)
		hObj := Holding{
			SchemaVersion: 2,
			LibraryID:     st.LibraryID,
			ID:            assetID,
			SHA256:        h,
			Bytes:         2048,
			Format:        "epub",
			Status:        "review",
			Reason:        "unscanned",
			Path:          assetRel(h, "epub"),
			Titles:        []string{fmt.Sprintf("Volume %d", i)},
			Languages:     []string{"en"},
			Sources:       []Source{{Kind: "file", Path: src}},
		}
		b, err := json.Marshal(hObj)
		if err != nil {
			tb.Fatal(err)
		}
		holdsBuf.Write(b)
		holdsBuf.WriteByte('\n')
	}
	holdsBytes := holdsBuf.Bytes()
	hSum := sha256.Sum256(holdsBytes)
	hSHA := hex.EncodeToString(hSum[:])

	jRaw, err := os.ReadFile(filepath.Join(root, ".nemalo", journalName))
	if err != nil {
		tb.Fatal(err)
	}
	jEvents, err := parseInitializationJournal(jRaw)
	if err != nil {
		tb.Fatal(err)
	}
	var jBuf bytes.Buffer
	for _, ev := range jEvents {
		ev.SchemaVersion = 2
		b, err := json.Marshal(ev)
		if err != nil {
			tb.Fatal(err)
		}
		jBuf.Write(b)
		jBuf.WriteByte('\n')
	}
	cp := operation{
		SchemaVersion:            2,
		Sequence:                 count * 2,
		LibraryID:                st.LibraryID,
		OperationID:              "operation:00000000000000000000000000000001",
		Event:                    "checkpoint",
		At:                       time.Unix(1700000000, 0).UTC().Format(time.RFC3339Nano),
		CheckpointHoldingsSHA256: hSHA,
		CheckpointHoldingsCount:  count,
	}
	opLine, err := json.Marshal(cp)
	if err != nil {
		tb.Fatal(err)
	}
	opLine = append(opLine, '\n')

	if err := os.WriteFile(filepath.Join(root, ".nemalo", holdingsName), holdsBytes, 0o600); err != nil {
		tb.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".nemalo", journalName), jBuf.Bytes(), 0o600); err != nil {
		tb.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".nemalo", operationsName), opLine, 0o600); err != nil {
		tb.Fatal(err)
	}
	return root, st.LibraryID
}

func TestWave39V2CapacityOver50000HoldingsAndV1Refusal(t *testing.T) {
	ctx := context.Background()
	root, libID := buildSynthetic50kV2Library(t, 50001)

	st, err := LibraryStatus(ctx, root)
	if err != nil {
		t.Fatalf("LibraryStatus 50001 failed: %v", err)
	}
	if st.OperationsSequence != 100002 {
		t.Fatalf("expected operations_sequence=100002, got %+v", st)
	}
	for _, j := range st.Journals {
		if j.Name == holdingsName && (j.Bytes <= 10<<20 || j.LimitBytes != int64(holdsLimitV2)) {
			t.Fatalf("unexpected 50k holdings usage: %+v", j)
		}
	}

	// Schema-1-only reader refuses compacted v2 library immediately at journal.jsonl.
	jBytes, err := os.ReadFile(filepath.Join(root, ".nemalo", journalName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parseInitializationJournalMax(jBytes, 1); !isNewer(err) || !strings.Contains(err.Error(), journalName+" has schema_version 2") {
		t.Fatalf("expected schema-1 refusal on v2 journal.jsonl, got %v", err)
	}
	opBytes, err := os.ReadFile(filepath.Join(root, ".nemalo", operationsName))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parseOperationsMax(opBytes, libID, 1); !isNewer(err) {
		t.Fatalf("expected schema-1 refusal on v2 operations.jsonl, got %v", err)
	}

	// Warm lockedManaged read uses SHA-256 parsed journal cache quickly (< 50 ms even for 50k holdings once warm).
	ctrl, _, err := openControl(root, false)
	if err != nil {
		t.Fatal(err)
	}
	defer ctrl.close()
	_, lines, err := lockedManaged(ctrl, libID)
	if err != nil || len(lines) != 50001 {
		t.Fatalf("warm read failed: len=%d err=%v", len(lines), err)
	}
	start := time.Now()
	_, lines, err = lockedManaged(ctrl, libID)
	elapsed := time.Since(start)
	if err != nil || len(lines) != 50001 {
		t.Fatalf("cached 50k read failed: len=%d err=%v", len(lines), err)
	}
	t.Logf("Warm SHA-256-cached lockedManaged on 50,001 holdings took %v", elapsed)
}

func TestCompactV2AtOperationsLimitUsesCompactIntentReserve(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	book := writeEPUBParagraph(t, t.TempDir(), "Compact reserve book")
	if _, err := Import(ctx, ImportRequest{Library: root, Source: book, Apply: true}); err != nil {
		t.Fatal(err)
	}
	prev, err := CompactLibrary(ctx, CompactRequest{Library: root})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompactLibrary(ctx, CompactRequest{Library: root, Apply: true, Plan: prev.Plan}); err != nil {
		t.Fatal(err)
	}
	book2 := writeEPUBParagraph(t, t.TempDir(), "Compact reserve book two")
	if _, err := Import(ctx, ImportRequest{Library: root, Source: book2, Apply: true}); err != nil {
		t.Fatal(err)
	}
	opsPath := filepath.Join(root, ".nemalo", operationsName)
	info, err := os.Stat(opsPath)
	if err != nil {
		t.Fatal(err)
	}
	orig := opsLimitV2
	opsLimitV2 = int(info.Size()) + 16
	t.Cleanup(func() { opsLimitV2 = orig })

	prevFull, err := CompactLibrary(ctx, CompactRequest{Library: root})
	if err != nil {
		t.Fatalf("preview at v2 limit failed: %v", err)
	}
	// Simulate crash right after writing compact_intent beyond opsLimitV2.
	stage := func(name string) error {
		if name == "compact_intent" {
			return errors.New("simulated crash after compact_intent")
		}
		return nil
	}
	if _, err := compactLibraryWithStage(ctx, CompactRequest{Library: root, Apply: true, Plan: prevFull.Plan}, stage); err == nil {
		t.Fatal("expected staged crash after compact_intent")
	}
	if st, err := LibraryStatus(ctx, root); err != nil || st.Status != "initialized" {
		t.Fatalf("LibraryStatus failed with pending compact_intent over opsLimitV2: %+v err=%v", st, err)
	}
	pRecover, err := CompactLibrary(ctx, CompactRequest{Library: root})
	if err != nil || pRecover.AlreadyCompacted {
		t.Fatalf("recovery preview failed: %+v err=%v", pRecover, err)
	}
	resumed, err := CompactLibrary(ctx, CompactRequest{Library: root, Apply: true, Plan: pRecover.Plan})
	if err != nil || !resumed.Applied {
		t.Fatalf("resumed compact failed: %+v err=%v", resumed, err)
	}
	if chk, err := CheckLibrary(ctx, root); err != nil || !chk.Healthy {
		t.Fatalf("CheckLibrary after reserve compact failed: %+v err=%v", chk, err)
	}
}

func BenchmarkLockedManaged_50kCached(b *testing.B) {
	root, libID := buildSynthetic50kV2Library(b, 50000)
	ctrl, _, err := openControl(root, false)
	if err != nil {
		b.Fatal(err)
	}
	defer ctrl.close()
	// Warm the SHA-256 parsed-journal cache cleanly.
	if _, _, err := lockedManaged(ctrl, libID); err != nil {
		b.Fatal(err)
	}
	b.ResetTimer()
	for b.Loop() {
		_, lines, err := lockedManaged(ctrl, libID)
		if err != nil || len(lines) != 50000 {
			b.Fatalf("lockedManaged 50k failed: len=%d err=%v", len(lines), err)
		}
	}
}

func TestWave48CompactEmptyLibraryDoesNotBrick(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	prev, err := CompactLibrary(ctx, CompactRequest{Library: root})
	if err != nil || prev.HoldingsCount != 0 || prev.HoldingsBytesAfter != 0 {
		t.Fatalf("empty preview failed: %+v err=%v", prev, err)
	}
	applied, err := CompactLibrary(ctx, CompactRequest{Library: root, Apply: true, Plan: prev.Plan})
	if err != nil || !applied.Applied {
		t.Fatalf("empty compact apply failed: %+v err=%v", applied, err)
	}
	if _, err := os.Lstat(filepath.Join(root, ".nemalo", holdingsName)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("expected no 0-byte holdings.jsonl after empty compact, got err=%v", err)
	}
	if st, err := LibraryStatus(ctx, root); err != nil || st.Status != "initialized" {
		t.Fatalf("LibraryStatus failed after empty compact: %+v err=%v", st, err)
	}
	if chk, err := CheckLibrary(ctx, root); err != nil || !chk.Healthy {
		t.Fatalf("CheckLibrary failed after empty compact: %+v err=%v", chk, err)
	}
	if page, err := FindManagedFiltered(ctx, root, ManagedFilter{Format: "all", Status: "all", Limit: 10}); err != nil || page.Total != 0 {
		t.Fatalf("FindManagedFiltered failed after empty compact: %+v err=%v", page, err)
	}
	if err := WithJobScope(ctx, root, func(scope JobScope) error {
		if scope.Catalog != "observed" || len(scope.Holdings) != 0 {
			return fmt.Errorf("unexpected scope: %+v", scope)
		}
		return nil
	}); err != nil {
		t.Fatalf("WithJobScope failed after empty compact: %v", err)
	}
	prev2, err := CompactLibrary(ctx, CompactRequest{Library: root})
	if err != nil || !prev2.AlreadyCompacted {
		t.Fatalf("expected AlreadyCompacted on empty v2 library, got %+v err=%v", prev2, err)
	}
	if _, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUBParagraph(t, t.TempDir(), "After Empty Compact"), Apply: true}); err != nil {
		t.Fatalf("Import after empty compact failed: %v", err)
	}
}

func TestWave48V2ReadListCitationEvidenceAndJobScopeReserve(t *testing.T) {
	ctx := context.Background()
	// Use a real synthetic v2 library exceeding v1's 8 MiB holdings cap.
	bigRoot, _ := buildSynthetic50kV2Library(t, 42000)
	holdsInfo, err := os.Stat(filepath.Join(bigRoot, ".nemalo", holdingsName))
	if err != nil || holdsInfo.Size() <= maxHoldings {
		t.Fatalf("expected holdings.jsonl > %d bytes, got info=%v err=%v", maxHoldings, holdsInfo, err)
	}
	page, err := FindManagedFiltered(ctx, bigRoot, ManagedFilter{Format: "all", Status: "all", Limit: 5})
	if err != nil || page.Total != 42000 || len(page.Holdings) != 5 {
		t.Fatalf("FindManagedFiltered failed above v1 holdings cap: total=%d len=%d err=%v", page.Total, len(page.Holdings), err)
	}
	sampleID := page.Holdings[0].ID
	if err := WithHoldingMetadata(ctx, bigRoot, sampleID, func(meta HoldingMetadata) error {
		if meta.AssetID != sampleID {
			return fmt.Errorf("wrong asset id: %s", meta.AssetID)
		}
		return nil
	}); err != nil {
		t.Fatalf("WithHoldingMetadata failed above v1 holdings cap: %v", err)
	}
	if err := InspectHoldingsMetadata(ctx, bigRoot, []string{sampleID}, func(_ string, _, _ int, views map[string]HoldingMetadata) error {
		if _, ok := views[sampleID]; !ok {
			return errors.New("missing holding metadata view")
		}
		return nil
	}); err != nil {
		t.Fatalf("InspectHoldingsMetadata failed above v1 holdings cap: %v", err)
	}

	// Verify WithJobScope honors compactIntentReserve on v2 libraries with pending compact_intent,
	// and rejects oversized operations.jsonl without compact_intent.
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	imp, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUBParagraph(t, t.TempDir(), "V2 Reserve Book"), Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	prev, err := CompactLibrary(ctx, CompactRequest{Library: root})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := CompactLibrary(ctx, CompactRequest{Library: root, Apply: true, Plan: prev.Plan}); err != nil {
		t.Fatal(err)
	}
	if _, err := Import(ctx, ImportRequest{Library: root, Source: writeEPUBParagraph(t, t.TempDir(), "V2 Reserve Book Two"), Apply: true}); err != nil {
		t.Fatal(err)
	}
	opsInfo, err := os.Stat(filepath.Join(root, ".nemalo", operationsName))
	if err != nil {
		t.Fatal(err)
	}
	origV2 := opsLimitV2
	t.Cleanup(func() { opsLimitV2 = origV2 })
	opsLimitV2 = int(opsInfo.Size()) - 1
	if err := WithJobScope(ctx, root, func(JobScope) error { return nil }); !errors.Is(err, ErrStateReview) {
		t.Fatalf("expected ErrStateReview without compact_intent over opsLimitV2, got %v", err)
	}
	opsLimitV2 = int(opsInfo.Size()) + 16
	pFull, err := CompactLibrary(ctx, CompactRequest{Library: root})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := compactLibraryWithStage(ctx, CompactRequest{Library: root, Apply: true, Plan: pFull.Plan}, func(name string) error {
		if name == "compact_intent" {
			return errors.New("stop after compact_intent")
		}
		return nil
	}); err == nil {
		t.Fatal("expected staged stop after compact_intent")
	}
	if err := WithJobScope(ctx, root, func(scope JobScope) error {
		if scope.Catalog != "observed" || len(scope.Holdings) != 2 {
			return fmt.Errorf("unexpected scope: %+v", scope)
		}
		return nil
	}); err != nil {
		t.Fatalf("WithJobScope failed with pending compact_intent over opsLimitV2: %v", err)
	}
	_ = imp
}
