package inventory

import (
	"bytes"
	"context"
	"encoding/binary"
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

func TestPAR2VerifyRejectsSkippedSlicesConflictingIFSCAndUnsafeDeviceNames(t *testing.T) {
	l := par2Limits()
	l.VerifyPAR2 = true
	data := bytes.Repeat([]byte("SliceGuard"), 128) // 1280 bytes

	// 1. Slice size exceeding par2MaxVerifySliceLen must report not_verified + incomplete, never verified.
	t.Run("oversized slice limit", func(t *testing.T) {
		dir := t.TempDir()
		par2 := inventorytest.File(
			inventorytest.Main(3, par2MaxVerifySliceLen+4, 1, 30),
			inventorytest.DescriptionFor(3, 30, []byte("book.epub"), data),
			inventorytest.IFSCFor(3, 30, par2MaxVerifySliceLen+4, data),
		)
		writePAR2Files(t, dir, map[string][]byte{"bigslice.par2": par2, "book.epub": data})
		r, err := Inspect(context.Background(), dir, l)
		if err == nil || r.Complete || r.PAR2 == nil || r.PAR2.ProtectedData != "incomplete" {
			t.Fatalf("oversized slice must not verify: %+v err=%v", r.PAR2, err)
		}
		v := r.PAR2.Sets[0].Verifications[0]
		if v.Status != "not_verified" || v.Detail != "slice_size_exceeds_verification_limit" {
			t.Fatalf("unexpected verification result: %+v", v)
		}
	})

	// 2. Missing Main packet with IFSC must report not_verified + incomplete.
	t.Run("missing main packet", func(t *testing.T) {
		dir := t.TempDir()
		par2 := inventorytest.File(
			inventorytest.DescriptionFor(4, 31, []byte("book.epub"), data),
			inventorytest.IFSCFor(4, 31, 2048, data),
		)
		writePAR2Files(t, dir, map[string][]byte{"nomain.par2": par2, "book.epub": data})
		r, err := Inspect(context.Background(), dir, l)
		if err == nil || r.Complete || r.PAR2 == nil || r.PAR2.ProtectedData != "incomplete" {
			t.Fatalf("missing main must not verify: %+v err=%v", r.PAR2, err)
		}
		v := r.PAR2.Sets[0].Verifications[0]
		if v.Status != "not_verified" || v.Detail != "conflicting_or_missing_set_metadata" {
			t.Fatalf("unexpected verification result: %+v", v)
		}
	})

	// 3. Tiny slice size causing excessive slice count must report not_verified + incomplete cleanly.
	t.Run("tiny slice count limit", func(t *testing.T) {
		dir := t.TempDir()
		big := bytes.Repeat([]byte("TinySliceTest!00"), 14000) // 224,000 bytes -> 56,000 slices at sliceBytes=4 (>52,428)
		par2 := inventorytest.File(
			inventorytest.Main(5, 4, 1, 32),
			inventorytest.DescriptionFor(5, 32, []byte("book.epub"), big),
			inventorytest.IFSCFor(5, 32, 2048, big),
		)
		writePAR2Files(t, dir, map[string][]byte{"tinyslice.par2": par2, "book.epub": big})
		r, err := Inspect(context.Background(), dir, l)
		if err == nil || r.Complete || r.PAR2 == nil || r.PAR2.ProtectedData != "incomplete" {
			t.Fatalf("excessive slice count must not verify: %+v err=%v", r.PAR2, err)
		}
		v := r.PAR2.Sets[0].Verifications[0]
		if v.Status != "not_verified" || v.Detail != "slice_count_exceeds_verification_limit" {
			t.Fatalf("unexpected verification result: %+v", v)
		}
	})

	// 4. Conflicting IFSC packets must report not_verified + incomplete, never verified.
	t.Run("conflicting ifsc", func(t *testing.T) {
		dir := t.TempDir()
		other := append([]byte{}, data...)
		other[0] ^= 0xff
		par2 := inventorytest.File(
			inventorytest.Main(6, 2048, 1, 33),
			inventorytest.DescriptionFor(6, 33, []byte("book.epub"), data),
			inventorytest.IFSCFor(6, 33, 2048, data),
			inventorytest.IFSCFor(6, 33, 2048, other),
		)
		writePAR2Files(t, dir, map[string][]byte{"conflict.par2": par2, "book.epub": data})
		r, err := Inspect(context.Background(), dir, l)
		if err == nil || r.Complete || r.PAR2 == nil || r.PAR2.ProtectedData != "incomplete" {
			t.Fatalf("conflicting IFSC must not verify: %+v err=%v", r.PAR2, err)
		}
		v := r.PAR2.Sets[0].Verifications[0]
		if v.Status != "not_verified" || v.Detail != "conflicting_ifsc_packets" {
			t.Fatalf("unexpected verification result: %+v", v)
		}
	})

	// 5. Hardened filename checks reject C1 controls, bidi overrides, trailing dot/space, and Windows device names.
	for _, bad := range []string{
		"book\u202eepub",
		"book\u0085.epub",
		"book.epub ",
		"book.epub.",
		"CON",
		"nul.epub",
		"COM1.txt",
		"lpt9",
		"CONIN$",
	} {
		if safePAR2DeclaredFilename(bad) {
			t.Fatalf("unsafe filename accepted: %q", bad)
		}
	}
	for _, ok := range []string{"book.epub", "01 - Chapter One.mp3", "readme"} {
		if !safePAR2DeclaredFilename(ok) {
			t.Fatalf("valid filename rejected: %q", ok)
		}
	}

	// 6. Corrupt checksum on IFSC packet must report not_verified + incomplete.
	t.Run("mismatched ifsc checksum", func(t *testing.T) {
		dir := t.TempDir()
		ifsc := inventorytest.IFSCFor(7, 34, 2048, data)
		// Flip one byte in the IFSC packet body (past 64-byte header) so packet MD5 mismatches.
		ifsc[len(ifsc)-1] ^= 0xff
		par2 := inventorytest.File(
			inventorytest.Main(7, 2048, 1, 34),
			inventorytest.DescriptionFor(7, 34, []byte("book.epub"), data),
			ifsc,
		)
		writePAR2Files(t, dir, map[string][]byte{"badifsc.par2": par2, "book.epub": data})
		r, err := Inspect(context.Background(), dir, l)
		if err == nil || r.Complete || r.PAR2 == nil || r.PAR2.ProtectedData != "incomplete" {
			t.Fatalf("mismatched IFSC must not verify: %+v err=%v", r.PAR2, err)
		}
		v := r.PAR2.Sets[0].Verifications[0]
		if v.Status != "not_verified" || v.Detail != "unusable_ifsc_packet" {
			t.Fatalf("unexpected verification result: %+v", v)
		}
	})
}

func FuzzSafePAR2DeclaredFilenameAndIFSC(f *testing.F) {
	f.Add("book.epub", make([]byte, 36))
	f.Add("CON.txt", []byte("short"))
	f.Add("a\u202eb", make([]byte, 56))
	f.Fuzz(func(t *testing.T, name string, body []byte) {
		if len(body) > 65536 {
			t.Skip()
		}
		if safePAR2DeclaredFilename(name) {
			if strings.ContainsAny(name, "/\\:\x00") || name == "." || name == ".." || isWindowsReservedDeviceName(name) {
				t.Fatalf("unsafe filename slipped through: %q", name)
			}
		}
		id, list, err := parseIFSC(body)
		if err == nil {
			if len(id) != 32 || len(list)*20+16 != len(body) {
				t.Fatalf("inconsistent IFSC parse: id=%q count=%d len=%d", id, len(list), len(body))
			}
		}
		var _ = binary.LittleEndian
	})
}
