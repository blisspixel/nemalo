package inventory

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/inventory/inventorytest"
)

func TestPAR2VerifyProtectedFilesCleanDamagedMissingAndUnsafe(t *testing.T) {
	// 1. Clean set with two slices (including a short padded final slice).
	dir := t.TempDir()
	data := bytes.Repeat([]byte("NemaloPAR2Verify"), 200) // 3200 bytes -> 2 slices of 2048 bytes (second slice padded with 896 zeros)
	par2 := inventorytest.File(
		inventorytest.Main(1, 2048, 1, 10),
		inventorytest.DescriptionFor(1, 10, []byte("book.epub"), data),
		inventorytest.IFSCFor(1, 10, 2048, data),
		inventorytest.Creator(1, "Synthetic"),
	)
	writePAR2Files(t, dir, map[string][]byte{
		"set.par2":  par2,
		"book.epub": data,
	})

	// Verify without PAR2 must be refused.
	badLimits := Defaults()
	badLimits.VerifyPAR2 = true
	if _, err := Inspect(context.Background(), dir, badLimits); err == nil {
		t.Fatal("VerifyPAR2 without PAR2 accepted")
	}

	l := par2Limits()
	l.VerifyPAR2 = true
	r, err := Inspect(context.Background(), dir, l)
	if err != nil || !r.Complete || r.PAR2 == nil || !r.PAR2.Complete {
		t.Fatalf("clean verify failed: %+v err=%v", r, err)
	}
	if r.PAR2.Scope != "packet_metadata_and_file_verification" || r.PAR2.ProtectedData != "verified" || r.PAR2.Recoverability != "not_assessed" {
		t.Fatalf("unexpected clean PAR2Report: %+v", r.PAR2)
	}
	if len(r.PAR2.Sets) != 1 || len(r.PAR2.Sets[0].Verifications) != 1 {
		t.Fatalf("unexpected sets: %+v", r.PAR2.Sets)
	}
	v := r.PAR2.Sets[0].Verifications[0]
	if v.Status != "verified" || !v.MD5First16KMatch || !v.MD5Match || v.SlicesTotal != 2 || v.SlicesMatched != 2 || v.SlicesDamaged != 0 || v.ObservedBytes != int64(len(data)) {
		t.Fatalf("unexpected clean verification: %+v", v)
	}

	// 2. Corrupt one byte in the second slice -> damaged, 1 matched slice, 1 damaged slice, zero mutation.
	damaged := append([]byte{}, data...)
	damaged[2500] ^= 0xff
	if err := os.WriteFile(filepath.Join(dir, "book.epub"), damaged, 0o600); err != nil {
		t.Fatal(err)
	}
	r2, err := Inspect(context.Background(), dir, l)
	if err != nil || !r2.Complete || r2.PAR2.ProtectedData != "damaged_or_missing" {
		t.Fatalf("damaged verify: %+v err=%v", r2, err)
	}
	v2 := r2.PAR2.Sets[0].Verifications[0]
	if v2.Status != "damaged" || v2.MD5Match || v2.SlicesTotal != 2 || v2.SlicesMatched != 1 || v2.SlicesDamaged != 1 {
		t.Fatalf("unexpected damaged verification: %+v", v2)
	}
	afterBytes, err := os.ReadFile(filepath.Join(dir, "book.epub"))
	if err != nil || !bytes.Equal(afterBytes, damaged) {
		t.Fatal("verification mutated source bytes")
	}

	// 3. Missing companion file -> missing status.
	if err := os.Remove(filepath.Join(dir, "book.epub")); err != nil {
		t.Fatal(err)
	}
	r3, err := Inspect(context.Background(), dir, l)
	if err != nil || !r3.Complete || r3.PAR2.ProtectedData != "damaged_or_missing" || r3.PAR2.Sets[0].Verifications[0].Status != "missing" {
		t.Fatalf("missing verify: %+v err=%v", r3, err)
	}

	// 4. Untrusted path-traversal declared filename is never opened and reported as unsafe_declared_name.
	outsideDir := t.TempDir()
	secret := []byte("outside-root-secret")
	if err := os.WriteFile(filepath.Join(outsideDir, "secret.txt"), secret, 0o600); err != nil {
		t.Fatal(err)
	}
	unsafeDir := filepath.Join(outsideDir, "inner")
	if err := os.MkdirAll(unsafeDir, 0o700); err != nil {
		t.Fatal(err)
	}
	evilPAR2 := inventorytest.File(
		inventorytest.Main(2, 1024, 1, 20),
		inventorytest.DescriptionFor(2, 20, []byte("../secret.txt"), secret),
	)
	writePAR2Files(t, unsafeDir, map[string][]byte{"evil.par2": evilPAR2})
	r4, err := Inspect(context.Background(), unsafeDir, l)
	if err == nil || r4.Complete || r4.PAR2 == nil || r4.PAR2.ProtectedData != "incomplete" {
		t.Fatalf("traversal PAR2 should be incomplete: %+v err=%v", r4, err)
	}
	if len(r4.PAR2.Sets) != 1 || len(r4.PAR2.Sets[0].Verifications) != 1 || r4.PAR2.Sets[0].Verifications[0].Status != "unsafe_declared_name" {
		t.Fatalf("traversal was not blocked: %+v", r4.PAR2.Sets)
	}
	if strings.Contains(r4.PAR2.Sets[0].Verifications[0].Path, "secret") {
		t.Fatalf("traversal leaked target path: %+v", r4.PAR2.Sets[0].Verifications[0])
	}
}
