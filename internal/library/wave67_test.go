package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeSyntheticPacket(t *testing.T, root, dirName, fileName string, content []byte, sourceID string, titles, creators, dates []string) string {
	t.Helper()
	pkt := filepath.Join(root, dirName)
	if err := os.MkdirAll(pkt, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkt, fileName), content, 0o600); err != nil {
		t.Fatal(err)
	}
	sum := sha256.Sum256(content)
	shaHex := hex.EncodeToString(sum[:])

	var r packetReceipt
	r.SchemaVersion = 1
	r.Complete = true
	r.Status = "untrusted_intake"
	r.FinalURL = "https://arxiv.org/pdf/" + strings.TrimPrefix(sourceID, "arxiv:")
	r.Antivirus = "not_scanned"
	r.Transfer.SHA256 = shaHex
	r.Transfer.Bytes = int64(len(content))
	r.Intent = &struct {
		Request struct {
			SourceID  string           `json:"source_id"`
			File      string           `json:"source_file"`
			Recording *SourceRecording `json:"recording"`
		} `json:"request"`
		Selection struct {
			Titles   []string `json:"titles"`
			Creators []string `json:"creators"`
			Dates    []string `json:"dates"`
			Rights   []string `json:"rights_statements"`
			Licenses []string `json:"declared_license_urls"`
			LibriVox *struct {
				ProjectID string `json:"project_id"`
				Status    string `json:"status"`
				Project   *struct {
					Title       string `json:"title"`
					ArchiveItem string `json:"archive_item"`
				} `json:"project"`
			} `json:"librivox"`
			Identifiers []declaredIdentifier `json:"declared_identifiers"`
		} `json:"selection"`
	}{}
	r.Intent.Request.SourceID = sourceID
	r.Intent.Request.File = strings.TrimPrefix(sourceID, "arxiv:") + ".pdf"
	r.Intent.Selection.Titles = titles
	r.Intent.Selection.Creators = creators
	r.Intent.Selection.Dates = dates

	data, err := json.Marshal(r)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pkt, "receipt.json"), data, 0o600); err != nil {
		t.Fatal(err)
	}
	return pkt
}

func TestWave67ArxivAndPMCPacketsCarryDeclaredMetadataAndQueryMatches(t *testing.T) {
	ctx := context.Background()
	lib := t.TempDir()
	srcRoot := t.TempDir()
	if _, err := Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}

	arxivPDF := []byte("%PDF-1.7\n%gpqa synthetic body\n%%EOF\n")
	arxivPkt := writeSyntheticPacket(
		t, srcRoot, "arxiv-pkt", "content.pdf", arxivPDF,
		"arxiv:2311.12022v1",
		[]string{"GPQA: A Graduate-Level Google-Proof Q&A Benchmark"},
		[]string{"David Rein", "Betty Li Hou"},
		[]string{"2023-11-20"},
	)

	pmcPDF := []byte("%PDF-1.7\n%pmc synthetic body\n%%EOF\n")
	pmcPkt := writeSyntheticPacket(
		t, srcRoot, "pmc-pkt", "content.pdf", pmcPDF,
		"pmc:PMC9876543.1",
		[]string{"Genomic Sequence Fidelity Under Stress"},
		[]string{"Ada Lovelace"},
		[]string{"2024-02-15"},
	)

	imp1, err := Import(ctx, ImportRequest{Library: lib, Source: arxivPkt, Apply: true})
	if err != nil {
		t.Fatalf("arxiv Import failed: %v", err)
	}
	if len(imp1.Titles) != 0 || len(imp1.Holding.Titles) != 0 {
		t.Fatalf("expected verified Titles to remain empty for PDF holding, got imp=%v holding=%v", imp1.Titles, imp1.Holding.Titles)
	}
	src := imp1.Holding.Sources[0]
	if !slices.Equal(src.DeclaredTitles, []string{"GPQA: A Graduate-Level Google-Proof Q&A Benchmark"}) {
		t.Fatalf("unexpected declared titles: %+v", src.DeclaredTitles)
	}
	if !slices.Equal(src.DeclaredCreators, []string{"David Rein", "Betty Li Hou"}) {
		t.Fatalf("unexpected declared creators: %+v", src.DeclaredCreators)
	}
	if !slices.Equal(src.DeclaredDates, []string{"2023-11-20"}) {
		t.Fatalf("unexpected declared dates: %+v", src.DeclaredDates)
	}

	if _, err := Import(ctx, ImportRequest{Library: lib, Source: pmcPkt, Apply: true}); err != nil {
		t.Fatalf("pmc Import failed: %v", err)
	}

	for _, tc := range []struct {
		query string
		want  int
		id    string
	}{
		{"GPQA", 1, imp1.AssetID},
		{"david rein", 1, imp1.AssetID},
		{"2023-11-20", 1, imp1.AssetID},
		{"2311.12022", 1, imp1.AssetID},
		{"Genomic Sequence", 1, ""},
		{"lovelace", 1, ""},
		{"2024-02", 1, ""},
		{"PMC9876543", 1, ""},
		{"nonexistent-paper", 0, ""},
	} {
		page, err := FindManaged(ctx, lib, tc.query, "all", "all", 10, 0)
		if err != nil {
			t.Fatalf("FindManaged(%q) error: %v", tc.query, err)
		}
		if page.Total != tc.want || len(page.Holdings) != tc.want {
			t.Fatalf("FindManaged(%q) total=%d len=%d want=%d", tc.query, page.Total, len(page.Holdings), tc.want)
		}
		if tc.id != "" && page.Holdings[0].ID != tc.id {
			t.Fatalf("FindManaged(%q) got ID %s, want %s", tc.query, page.Holdings[0].ID, tc.id)
		}
	}
}

func TestWave67DeclaredMetadataBoundedSanitizedAndBackfilled(t *testing.T) {
	ctx := context.Background()
	lib := t.TempDir()
	srcRoot := t.TempDir()
	if _, err := Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}

	// 40 creators + duplicates + newline injection + oversized author entry should
	// truncate cleanly to at most 32 sanitized creators and surface an omission limitation.
	creators := make([]string, 0, 44)
	creators = append(creators, "  ", "", "Bad\nCreator", strings.Repeat("Z", 2001), "Alice", "Alice")
	for i := 1; i <= 38; i++ {
		creators = append(creators, fmt.Sprintf("Author %02d", i))
	}
	pdf := []byte("%PDF-1.7\n%many-authors\n%%EOF\n")
	pkt := writeSyntheticPacket(
		t, srcRoot, "many-authors", "content.pdf", pdf,
		"arxiv:2501.00001v1",
		[]string{"  Collaborative Paper  "},
		creators,
		[]string{"2025"},
	)

	res, err := Import(ctx, ImportRequest{Library: lib, Source: pkt, Apply: true})
	if err != nil {
		t.Fatalf("Import failed: %v", err)
	}
	gotCreators := res.Holding.Sources[0].DeclaredCreators
	if len(gotCreators) != 32 {
		t.Fatalf("expected 32 bounded creators, got %d", len(gotCreators))
	}
	if gotCreators[0] != "Alice" || gotCreators[1] != "Author 01" {
		t.Fatalf("unexpected creator order/dedupe: %v", gotCreators[:3])
	}
	if !slices.ContainsFunc(res.Limitations, func(s string) bool {
		return strings.Contains(s, "declared source metadata")
	}) {
		t.Fatalf("expected declared metadata omission limitation, got %v", res.Limitations)
	}

	// Giant byte budget check across 10 x 1500-byte entries must never exceed 64 KiB record limit.
	hugeCreators := make([]string, 10)
	for i := range hugeCreators {
		hugeCreators[i] = fmt.Sprintf("C%02d-%s", i, strings.Repeat("a", 1500))
	}
	pdf2 := []byte("%PDF-1.7\n%huge-authors\n%%EOF\n")
	pkt2 := writeSyntheticPacket(t, srcRoot, "huge-authors", "content.pdf", pdf2, "arxiv:2501.00002v1", []string{"Huge List"}, hugeCreators, nil)
	res2, err := Import(ctx, ImportRequest{Library: lib, Source: pkt2, Apply: true})
	if err != nil {
		t.Fatalf("huge Import should truncate cleanly instead of failing 64 KiB record cap: %v", err)
	}
	if len(res2.Holding.Sources[0].DeclaredCreators) >= 10 {
		t.Fatalf("expected byte budget cap below 10 huge entries, got %d", len(res2.Holding.Sources[0].DeclaredCreators))
	}

	// Blank-only metadata must not produce a false omission note.
	pdf3 := []byte("%PDF-1.7\n%blank-meta\n%%EOF\n")
	pkt3 := writeSyntheticPacket(t, srcRoot, "blank-meta", "content.pdf", pdf3, "arxiv:2501.00003v1", []string{"   ", ""}, nil, nil)
	res3, err := Import(ctx, ImportRequest{Library: lib, Source: pkt3, Apply: true})
	if err != nil {
		t.Fatalf("blank meta Import failed: %v", err)
	}
	for _, lim := range res3.Limitations {
		if strings.Contains(lim, "omitted") {
			t.Fatalf("unexpected omission limitation on blank metadata: %v", res3.Limitations)
		}
	}

	// Re-importing same packet path after adding declared metadata fills empty source metadata.
	pkt3Updated := writeSyntheticPacket(t, srcRoot, "blank-meta", "content.pdf", pdf3, "arxiv:2501.00003v1", []string{"Backfilled Title"}, []string{"Backfill Author"}, []string{"2025-05"})
	if pkt3Updated != pkt3 {
		t.Fatalf("expected same packet path")
	}
	res3b, err := Import(ctx, ImportRequest{Library: lib, Source: pkt3, Apply: true})
	if err != nil {
		t.Fatalf("re-import backfill failed: %v", err)
	}
	if !slices.Equal(res3b.Holding.Sources[0].DeclaredTitles, []string{"Backfilled Title"}) {
		t.Fatalf("expected backfilled DeclaredTitles, got %+v", res3b.Holding.Sources[0])
	}
}

func TestWave67ValidHoldingRejectsNonPacketDeclaredMetadata(t *testing.T) {
	sum := strings.Repeat("a", 64)
	base := Holding{
		SchemaVersion: 1,
		LibraryID:     "lib-1",
		ID:            "sha256:" + sum,
		SHA256:        sum,
		Bytes:         128,
		Format:        "pdf",
		Status:        "review",
		Reason:        "unscanned",
		Path:          assetRel(sum, "pdf"),
		Titles:        []string{},
		Languages:     []string{},
		Sources: []Source{{
			Kind:           "file",
			Path:           "/tmp/paper.pdf",
			DeclaredTitles: []string{"Not From Packet"},
		}},
	}
	if validHolding(base, "lib-1") {
		t.Fatal("expected validHolding to reject DeclaredTitles on non-packet source")
	}
	base.Sources[0].Kind = "packet"
	if !validHolding(base, "lib-1") {
		t.Fatal("expected validHolding to accept DeclaredTitles on packet source")
	}
	base.Sources[0].DeclaredDates = []string{"bad\nline"}
	if validHolding(base, "lib-1") {
		t.Fatal("expected validHolding to reject newline in DeclaredDates")
	}
}
