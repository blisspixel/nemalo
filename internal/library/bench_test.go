package library

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func buildBenchJournals(tb testing.TB, targetOpsBytes int) (string, string) {
	tb.Helper()
	ctx := context.Background()
	root := tb.TempDir()
	state, err := Initialize(ctx, root)
	if err != nil {
		tb.Fatal(err)
	}
	var opsBuf, holdsBuf bytes.Buffer
	seq := 0
	for i := 0; opsBuf.Len() < targetOpsBytes; i++ {
		sum := sha256.Sum256([]byte(fmt.Sprintf("synthetic-asset-%d", i)))
		h := hex.EncodeToString(sum[:])
		assetID := "sha256:" + h
		opID := fmt.Sprintf("operation:%032x", i+1)
		src := fmt.Sprintf("/synthetic/intake/book-%06d/content.epub", i)
		hObj := Holding{
			SchemaVersion: 1,
			LibraryID:     state.LibraryID,
			ID:            assetID,
			SHA256:        h,
			Bytes:         1024,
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
			tb.Fatal(err)
		}
		hDigestSum := sha256.Sum256(hLine[:len(hLine)-1])
		hDigest := hex.EncodeToString(hDigestSum[:])
		sDigestSum := sha256.Sum256([]byte(src))
		sDigest := hex.EncodeToString(sDigestSum[:])

		for _, ev := range []string{"import_intent", "import_completed"} {
			seq++
			op := operation{
				SchemaVersion:       1,
				Sequence:            seq,
				LibraryID:           state.LibraryID,
				OperationID:         opID,
				Event:               ev,
				Source:              src,
				AssetID:             assetID,
				Format:              "epub",
				Bytes:               1024,
				Status:              "review",
				Reason:              "unscanned",
				At:                  time.Unix(1700000000+int64(seq), 0).UTC().Format(time.RFC3339Nano),
				ImportSourceSHA256:  sDigest,
				ImportHoldingSHA256: hDigest,
			}
			b, err := recordBytes(op)
			if err != nil {
				tb.Fatal(err)
			}
			opsBuf.Write(b)
		}
		holdsBuf.Write(hLine)
	}
	if err := os.WriteFile(filepath.Join(root, ".nemalo", operationsName), opsBuf.Bytes(), 0o600); err != nil {
		tb.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, ".nemalo", holdingsName), holdsBuf.Bytes(), 0o600); err != nil {
		tb.Fatal(err)
	}
	return root, state.LibraryID
}

func benchmarkLockedManagedSize(b *testing.B, targetOpsBytes int) {
	root, libID := buildBenchJournals(b, targetOpsBytes)
	ctrl, _, err := openControl(root, false)
	if err != nil {
		b.Fatal(err)
	}
	defer ctrl.close()
	for b.Loop() {
		events, lines, err := lockedManaged(ctrl, libID)
		if err != nil || len(events) == 0 || len(lines) == 0 {
			b.Fatalf("lockedManaged: events=%d lines=%d err=%v", len(events), len(lines), err)
		}
	}
}

func BenchmarkLockedManaged_100KiB(b *testing.B) {
	benchmarkLockedManagedSize(b, 100<<10)
}

func BenchmarkLockedManaged_1MiB(b *testing.B) {
	benchmarkLockedManagedSize(b, 1<<20)
}

func BenchmarkLockedManaged_3500KiB(b *testing.B) {
	benchmarkLockedManagedSize(b, 3500<<10)
}
