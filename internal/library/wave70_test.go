package library

import (
	"strings"
	"testing"
)

func TestWave70ValidHoldingDeclaredBoundsAndNonPacketEmptySlice(t *testing.T) {
	if validDeclaredBoundedList([]string{
		strings.Repeat("a", 2000),
		strings.Repeat("b", 2000),
		strings.Repeat("c", 2000),
		strings.Repeat("d", 2000),
		strings.Repeat("x", 200),
	}) {
		t.Fatal("expected declared list exceeding 8 KiB rejected")
	}

	sha := strings.Repeat("a", 64)
	h := Holding{
		SchemaVersion: 1,
		LibraryID:     "lib-1",
		ID:            "sha256:" + sha,
		SHA256:        sha,
		Format:        "pdf",
		Path:          assetRel(sha, "pdf"),
		Bytes:         123,
		Status:        "checked",
		Reason:        "checks_and_scan_recorded",
		Titles:        []string{},
		Languages:     []string{},
		Sources: []Source{
			{Kind: "file", Path: "/tmp/paper.pdf", DeclaredTitles: []string{}},
		},
	}
	if validHolding(h, "lib-1") {
		t.Fatal("expected non-nil empty DeclaredTitles rejected on kind=file source")
	}
}
