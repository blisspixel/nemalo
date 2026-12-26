package staging

import (
	"context"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestWave72WholeBlockAndWholeArchiveHardening(t *testing.T) {
	if !wholeBlock([]byte("x\n--\nPath = a.7z\nPhysical Size = 50\n----------\n"), "Physical Size", 50) {
		t.Fatal("expected clean wholeBlock to pass")
	}
	for name, out := range map[string]string{
		"error_key": "x\n--\nPath = a.7z\nERROR = Missing volume\nPhysical Size = 50\n----------\n",
		"warnings":  "x\n--\nPath = a.7z\nWARNINGS:\nTail data\nPhysical Size = 50\n----------\n",
		"dup_key":   "x\n--\nPath = a.7z\nType = 7z\nType = 7z\nPhysical Size = 50\n----------\n",
		"tail_size": "x\n--\nPath = a.7z\nTail Size = 10\nPhysical Size = 50\n----------\n",
		"no_end":    "x\n--\nPath = a.7z\nPhysical Size = 50\n",
	} {
		if wholeBlock([]byte(out), "Physical Size", 50) {
			t.Fatalf("%s unexpectedly passed wholeBlock", name)
		}
	}

	dir := t.TempDir()
	exe, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("GORACE", strings.TrimSpace(os.Getenv("GORACE")+" atexit_sleep_ms=0"))
	t.Setenv("NEMALO_FAKE_7Z", dir)
	t.Setenv("NEMALO_FAKE_7Z_TYPE", "-t7z")
	if err := os.WriteFile(filepath.Join(dir, "list.code"), []byte("0"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "listing.txt"), []byte("Path = book.epub\nSize = 10\n\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	setHeader := func(h string) {
		if err := os.WriteFile(filepath.Join(dir, "header.txt"), []byte(h), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	lim := Defaults()
	setHeader("Type = 7z\nPhysical Size = 100\nHeaders Size = 40\n")
	if !wholeArchive(context.Background(), exe, "7z", "book.7z", "Physical Size", 100, 60, lim) {
		t.Fatal("expected valid 7z header to pass wholeArchive")
	}
	for name, tc := range map[string]struct {
		header string
		packed int64
	}{
		"error_key":         {"Type = 7z\nERROR = CRC fail\nPhysical Size = 100\nHeaders Size = 40\n", 60},
		"wrong_type":        {"Type = Rar5\nPhysical Size = 100\nHeaders Size = 40\n", 60},
		"multivolume":       {"Type = 7z\nMultivolume = +\nPhysical Size = 100\nHeaders Size = 40\n", 60},
		"embedded_stub":     {"Type = 7z\nEmbedded Stub Size = 64\nPhysical Size = 100\nHeaders Size = 40\n", 60},
		"headers_overflow":  {"Type = 7z\nPhysical Size = 100\nHeaders Size = 9223372036854775807\n", 60},
		"negative_packed":   {"Type = 7z\nPhysical Size = 100\nHeaders Size = 105\n", -5},
		"overflow_wrap_sum": {"Type = 7z\nPhysical Size = 100\nHeaders Size = " + "9223372036854775807\n", math.MinInt64 + 101},
	} {
		setHeader(tc.header)
		if wholeArchive(context.Background(), exe, "7z", "book.7z", "Physical Size", 100, tc.packed, lim) {
			t.Fatalf("%s unexpectedly passed wholeArchive", name)
		}
	}
}

func TestWave72ParseListingMalformedPackedSize(t *testing.T) {
	for name, bad := range map[string]string{
		"non_numeric": "Path = book.epub\nSize = 10\nPacked Size = abc\n\n",
		"negative":    "Path = book.epub\nSize = 10\nPacked Size = -1\n\n",
		"overflow":    "Path = book.epub\nSize = 10\nPacked Size = 999999999999999999999999999\n\n",
	} {
		entries, err := parseListing([]byte(bad))
		if err != nil {
			t.Fatalf("%s: unexpected parseListing error %v", name, err)
		}
		if len(entries) != 1 || !entries[0].malformed {
			t.Fatalf("%s: expected malformed=true, got %+v", name, entries)
		}
	}
	solid, err := parseListing([]byte("Path = book.epub\nSize = 10\nPacked Size = \n\n"))
	if err != nil {
		t.Fatalf("solid empty packed size failed: %v", err)
	}
	if len(solid) != 1 || solid[0].malformed {
		t.Fatalf("expected empty solid Packed Size to be valid, got %+v", solid)
	}
}

func TestWave72CrossSeparatorDuplicateNameAndErrorClearsWhole(t *testing.T) {
	good := []byte("an epub body")
	src, dst := sevenFixture(t, []sevenMember{
		{name: `sub\book.epub`, body: good},
		{name: `sub/book.epub`, body: good},
	})
	x, err := Extract(context.Background(), src, "bundle.rar", dst, books, Defaults())
	if err != nil {
		t.Fatal(err)
	}
	if len(x.Members) != 2 {
		t.Fatalf("expected 2 members, got %+v", x.Members)
	}
	wantBackslash := "unsafe_name"
	if runtime.GOOS == "windows" {
		wantBackslash = "duplicate_name"
	}
	if x.Members[0].Disposition != wantBackslash || x.Members[1].Disposition != "duplicate_name" || x.Members[0].Staged != "" || x.Members[1].Staged != "" {
		t.Fatalf("expected dispositions [%s duplicate_name] with nothing staged, got %+v", wantBackslash, x.Members)
	}

	rsrc, rdst, names, _, _ := rar5SetFixture(t, 2)
	lim := rar5SetLimits()
	lim.Members = 0
	lim.child = true
	lim.NestedVolumeSets = true
	rx, rerr := ExtractSet(context.Background(), rsrc, names, rdst, books, lim)
	if rerr == nil {
		t.Fatal("expected ExtractSet failure on tight member limit")
	}
	if rx.Whole || rx.RARSetVersion != 0 || rx.OldRARSetVersion != 0 || rx.CoveredVolumeSets != 0 {
		t.Fatalf("expected failed ExtractSet to clear whole/set coverage, got %+v", rx)
	}
}
