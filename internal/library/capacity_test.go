package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func fileSize(t *testing.T, p string) int64 {
	t.Helper()
	st, err := os.Stat(p)
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		t.Fatal(err)
	}
	return st.Size()
}

func TestJournalCapacityMeasurements(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	opsPath := filepath.Join(root, ".nemalo", operationsName)
	holdsPath := filepath.Join(root, ".nemalo", holdingsName)

	// 1. Single EPUB import.
	epubSrc := writeEPUB(t, t.TempDir())
	beforeOps, beforeHolds := fileSize(t, opsPath), fileSize(t, holdsPath)
	impEPUB, err := Import(ctx, ImportRequest{Library: root, Source: epubSrc, Apply: true})
	if err != nil || !impEPUB.Applied {
		t.Fatal(impEPUB, err)
	}
	epubOps := fileSize(t, opsPath) - beforeOps
	epubHolds := fileSize(t, holdsPath) - beforeHolds

	// 2. Rescan promotion of that EPUB.
	beforeOps, beforeHolds = fileSize(t, opsPath), fileSize(t, holdsPath)
	var batches []int
	rescanRes, err := Rescan(ctx, RescanRequest{Library: root, Apply: true, Scanner: batchScan{batches: &batches}})
	if err != nil || !rescanRes.Applied || rescanRes.Promoted != 1 {
		t.Fatal(rescanRes, err)
	}
	rescanOps := fileSize(t, opsPath) - beforeOps
	rescanHolds := fileSize(t, holdsPath) - beforeHolds

	// 3. Single MP3 track import.
	mp3Src := filepath.Join(t.TempDir(), "track.mp3")
	if err := os.WriteFile(mp3Src, mp3Track(4), 0o600); err != nil {
		t.Fatal(err)
	}
	beforeOps, beforeHolds = fileSize(t, opsPath), fileSize(t, holdsPath)
	impMP3, err := Import(ctx, ImportRequest{Library: root, Source: mp3Src, Apply: true})
	if err != nil || !impMP3.Applied {
		t.Fatal(impMP3, err)
	}
	mp3Ops := fileSize(t, opsPath) - beforeOps
	mp3Holds := fileSize(t, holdsPath) - beforeHolds

	// 4. Compute exact synthetic holdings that fit within maxOperations (4 MiB) and maxHoldings (8 MiB).
	libID := "library:00000000000000000000000000000001"
	var totalOps, totalHolds, fitCount int
	var firstFull bool
	for i := 0; !firstFull; i++ {
		sum := sha256.Sum256([]byte(fmt.Sprintf("capacity-%d", i)))
		h := hex.EncodeToString(sum[:])
		assetID := "sha256:" + h
		opID := fmt.Sprintf("operation:%032x", i+1)
		src := fmt.Sprintf("/synthetic/intake/book-%06d/content.epub", i)
		hObj := Holding{
			SchemaVersion: 1,
			LibraryID:     libID,
			ID:            assetID,
			SHA256:        h,
			Bytes:         4096,
			Format:        "epub",
			Status:        "review",
			Reason:        "unscanned",
			Path:          assetRel(h, "epub"),
			Titles:        []string{fmt.Sprintf("Synthetic Book %d", i)},
			Languages:     []string{"en"},
			Sources:       []Source{{Kind: "file", Path: src}},
		}
		hLine, err := recordBytes(hObj)
		if err != nil {
			t.Fatal(err)
		}
		hDigestSum := sha256.Sum256(hLine[:len(hLine)-1])
		hDigest := hex.EncodeToString(hDigestSum[:])
		sDigestSum := sha256.Sum256([]byte(src))
		sDigest := hex.EncodeToString(sDigestSum[:])

		stepOps := 0
		for seqOffset, ev := range []string{"import_intent", "import_completed"} {
			op := operation{
				SchemaVersion:       1,
				Sequence:            i*2 + seqOffset + 1,
				LibraryID:           libID,
				OperationID:         opID,
				Event:               ev,
				Source:              src,
				AssetID:             assetID,
				Format:              "epub",
				Bytes:               4096,
				Status:              "review",
				Reason:              "unscanned",
				At:                  time.Unix(1700000000+int64(i*2+seqOffset+1), 0).UTC().Format(time.RFC3339Nano),
				ImportSourceSHA256:  sDigest,
				ImportHoldingSHA256: hDigest,
			}
			b, err := recordBytes(op)
			if err != nil {
				t.Fatal(err)
			}
			stepOps += len(b)
		}
		if totalOps+stepOps > maxOperations || totalHolds+len(hLine) > maxHoldings {
			firstFull = true
			break
		}
		totalOps += stepOps
		totalHolds += len(hLine)
		fitCount++
	}

	if epubOps <= 0 || epubHolds <= 0 || rescanOps <= 0 || rescanHolds <= 0 || mp3Ops <= 0 || mp3Holds <= 0 || fitCount == 0 {
		t.Fatalf("unexpected non-positive measurement")
	}
	t.Logf("EPUB import: ops=%d B, holds=%d B | Rescan: ops=%d B, holds=%d B | MP3 import: ops=%d B, holds=%d B | 4 MiB/8 MiB synthetic ceiling: %d holdings (ops=%d/%d B, holds=%d/%d B)",
		epubOps, epubHolds, rescanOps, rescanHolds, mp3Ops, mp3Holds, fitCount, totalOps, maxOperations, totalHolds, maxHoldings)
}
