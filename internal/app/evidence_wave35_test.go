package app

import (
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/scanner"
)

type alwaysCleanScanner struct{}

func (alwaysCleanScanner) Scan(context.Context, string) scanner.Result {
	return scanner.Result{Tool: "synthetic", Status: "no_detections_reported"}
}

func copyDirRecursive(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.WalkDir(src, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		target := filepath.Join(dst, rel)
		if d.IsDir() {
			return os.MkdirAll(target, 0o700)
		}
		in, err := os.Open(p)
		if err != nil {
			return err
		}
		defer in.Close()
		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, in); err != nil {
			_ = out.Close()
			return err
		}
		return out.Close()
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestEvidenceStalenessMatrixAndCopiedLibraryPortability(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	srcDir := t.TempDir()
	copyDir := t.TempDir()
	srcBook := filepath.Join(srcDir, "book.epub")
	srcBookCopy := filepath.Join(copyDir, "book-copy.epub")
	bookData := epubWithText("Portable quotation across moved libraries and lifecycle operations.")
	if err := os.WriteFile(srcBook, bookData, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(srcBookCopy, bookData, 0o600); err != nil {
		t.Fatal(err)
	}

	sNoScan := Service{Scanner: citationNoScan{t}}
	held, err := sNoScan.Import(ctx, library.ImportRequest{Library: root, Source: srcBook, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	req := content.Request{SchemaVersion: 1, Catalog: root, Root: root, AssetID: held.AssetID, MaxBytes: 32, Evidence: true}
	minted, err := sNoScan.Content(ctx, req)
	if err != nil || minted.Evidence == nil || !strings.HasPrefix(minted.Evidence.Reference, evidencePrefixV2) {
		t.Fatalf("expected nemaloevidence2 reference, got %+v err=%v", minted, err)
	}
	v2Ref := minted.Evidence.Reference

	// Also synthesize a legacy nemaloevidence1 token for the exact same read to
	// prove backward-compatible replay at the original path and retrieval binding
	// failure after moving/copying the library.
	plainReq := req
	plainReq.Evidence = false
	plainRes, err := sNoScan.Content(ctx, plainReq)
	if err != nil {
		t.Fatal(err)
	}
	v1Digest, err := retrievalDigest(plainRes, content.Selection(req))
	if err != nil {
		t.Fatal(err)
	}
	v1Ref := encodeEvidenceReference(evidenceReference{
		SchemaVersion:    1,
		AssetID:          held.AssetID,
		LibraryID:        minted.Evidence.Metadata.LibraryID,
		HoldingSHA256:    minted.Evidence.Metadata.HoldingSHA256,
		MetadataSHA256:   minted.Evidence.MetadataSHA256,
		Extractor:        minted.Extractor,
		RepresentationID: minted.RepresentationID,
		RetrievalSHA256:  v1Digest,
	})
	if !strings.HasPrefix(v1Ref, evidencePrefix) {
		t.Fatalf("expected v1 prefix, got %q", v1Ref)
	}
	replayV1Orig := plainReq
	replayV1Orig.EvidenceReference = v1Ref
	if gotV1, err := sNoScan.Content(ctx, replayV1Orig); err != nil || gotV1.Text != minted.Text {
		t.Fatalf("legacy v1 replay at original library failed: %+v err=%v", gotV1, err)
	}

	// 1. Copy the library to another folder: v2 stays current, v1 reports stale_binding="retrieval".
	copiedRoot := filepath.Join(t.TempDir(), "copied-lib")
	copyDirRecursive(t, root, copiedRoot)
	replayCopiedV2 := content.Request{SchemaVersion: 1, Catalog: copiedRoot, Root: copiedRoot, AssetID: held.AssetID, MaxBytes: 32, EvidenceReference: v2Ref}
	if gotCopied, err := sNoScan.Content(ctx, replayCopiedV2); err != nil || gotCopied.Text != minted.Text {
		t.Fatalf("v2 replay in copied library failed: %+v err=%v", gotCopied, err)
	}
	replayCopiedV1 := content.Request{SchemaVersion: 1, Catalog: copiedRoot, Root: copiedRoot, AssetID: held.AssetID, MaxBytes: 32, EvidenceReference: v1Ref}
	failedV1, err := sNoScan.Content(ctx, replayCopiedV1)
	noEvidencePayload(t, failedV1, err)
	if failedV1.Status != "stale_reference" || failedV1.StaleBinding != "retrieval" {
		t.Fatalf("expected stale_binding=retrieval on moved v1 ref, got status=%q binding=%q", failedV1.Status, failedV1.StaleBinding)
	}

	// 2. Bookmarks and cleanup do NOT invalidate v2 reference.
	if _, err := library.EnableBookmarks(ctx, copiedRoot); err != nil {
		t.Fatal(err)
	}
	if _, err := library.SaveBookmark(ctx, copiedRoot, library.BookmarkLocation{
		AssetID:          held.AssetID,
		Representation:   "epub-text/2",
		RepresentationID: minted.RepresentationID,
		Unit:             0,
		Offset:           0,
	}); err != nil {
		t.Fatal(err)
	}
	if gotAfterBM, err := sNoScan.Content(ctx, replayCopiedV2); err != nil || gotAfterBM.Text != minted.Text {
		t.Fatalf("bookmark save invalidated evidence reference: %+v err=%v", gotAfterBM, err)
	}
	cleanPreview, err := sNoScan.Cleanup(ctx, library.CleanupRequest{Library: copiedRoot, Folder: srcDir})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sNoScan.Cleanup(ctx, library.CleanupRequest{Library: copiedRoot, Folder: srcDir, Apply: cleanPreview.Digest}); err != nil {
		t.Fatal(err)
	}
	if gotAfterClean, err := sNoScan.Content(ctx, replayCopiedV2); err != nil || gotAfterClean.Text != minted.Text {
		t.Fatalf("cleanup invalidated evidence reference: %+v err=%v", gotAfterClean, err)
	}

	// 3. Rescan promotion (review -> checked) invalidates with stale_binding="holding".
	sWithScan := Service{Scanner: alwaysCleanScanner{}}
	rescanRes, err := sWithScan.Rescan(ctx, library.RescanRequest{Library: copiedRoot, Apply: true})
	if err != nil || rescanRes.Promoted != 1 {
		t.Fatalf("rescan failed: %+v err=%v", rescanRes, err)
	}
	failedRescan, err := sNoScan.Content(ctx, replayCopiedV2)
	noEvidencePayload(t, failedRescan, err)
	if failedRescan.Status != "stale_reference" || failedRescan.StaleBinding != "holding" {
		t.Fatalf("expected stale_binding=holding after rescan, got status=%q binding=%q", failedRescan.Status, failedRescan.StaleBinding)
	}

	// Mint fresh reference after rescan, then import second provenance copy -> stale_binding="holding".
	reqCopied := content.Request{SchemaVersion: 1, Catalog: copiedRoot, Root: copiedRoot, AssetID: held.AssetID, MaxBytes: 32, Evidence: true}
	minted2, err := sNoScan.Content(ctx, reqCopied)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := sWithScan.Import(ctx, library.ImportRequest{Library: copiedRoot, Source: srcBookCopy, Scan: true, Apply: true}); err != nil {
		t.Fatal(err)
	}
	failedCopy, err := sNoScan.Content(ctx, content.Request{SchemaVersion: 1, Catalog: copiedRoot, Root: copiedRoot, AssetID: held.AssetID, MaxBytes: 32, EvidenceReference: minted2.Evidence.Reference})
	noEvidencePayload(t, failedCopy, err)
	if failedCopy.Status != "stale_reference" || failedCopy.StaleBinding != "holding" {
		t.Fatalf("expected stale_binding=holding after second copy, got status=%q binding=%q", failedCopy.Status, failedCopy.StaleBinding)
	}

	// Check deterministic stale_binding for asset, library, metadata, extractor, representation, retrieval.
	minted3, err := sNoScan.Content(ctx, reqCopied)
	if err != nil {
		t.Fatal(err)
	}
	parsed3, err := parseEvidenceReference(minted3.Evidence.Reference)
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name    string
		mutate  func(*evidenceReference)
		binding string
	}{
		{"library", func(r *evidenceReference) { r.LibraryID = "library:" + strings.Repeat("a", 32) }, "library"},
		{"holding", func(r *evidenceReference) { r.HoldingSHA256 = strings.Repeat("b", 64) }, "holding"},
		{"metadata", func(r *evidenceReference) { r.MetadataSHA256 = strings.Repeat("c", 64) }, "metadata"},
		{"extractor", func(r *evidenceReference) { r.Extractor = "other.extractor/9" }, "extractor"},
		{"representation", func(r *evidenceReference) { r.RepresentationID = "sha256:" + strings.Repeat("d", 64) }, "representation"},
		{"retrieval", func(r *evidenceReference) { r.RetrievalSHA256 = strings.Repeat("e", 64) }, "retrieval"},
	} {
		mut := parsed3
		tc.mutate(&mut)
		badReq := content.Request{SchemaVersion: 1, Catalog: copiedRoot, Root: copiedRoot, AssetID: held.AssetID, MaxBytes: 32, EvidenceReference: encodeEvidenceReference(mut)}
		badRes, badErr := sNoScan.Content(ctx, badReq)
		noEvidencePayload(t, badRes, badErr)
		if badRes.Status != "stale_reference" || badRes.StaleBinding != tc.binding {
			t.Fatalf("%s: got status=%q binding=%q, want stale_reference/%q", tc.name, badRes.Status, badRes.StaleBinding, tc.binding)
		}
	}
	// Wrong asset check.
	wrongAssetRes, wrongAssetErr := sNoScan.Content(ctx, content.Request{SchemaVersion: 1, Catalog: copiedRoot, Root: copiedRoot, AssetID: "sha256:" + strings.Repeat("f", 64), MaxBytes: 32, EvidenceReference: minted3.Evidence.Reference})
	noEvidencePayload(t, wrongAssetRes, wrongAssetErr)
	if wrongAssetRes.Status != "stale_reference" || wrongAssetRes.StaleBinding != "asset" {
		t.Fatalf("wrong asset: got status=%q binding=%q", wrongAssetRes.Status, wrongAssetRes.StaleBinding)
	}
}

func TestEvidenceBatchCheckAndLibrarySequence(t *testing.T) {
	ctx := context.Background()
	emptyLib := t.TempDir()
	if _, err := library.Initialize(ctx, emptyLib); err != nil {
		t.Fatal(err)
	}

	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	s := Service{Scanner: alwaysCleanScanner{}}
	p1 := filepath.Join(t.TempDir(), "b1.epub")
	p2 := filepath.Join(t.TempDir(), "b2.epub")
	if err := os.WriteFile(p1, epubWithText("Batch check book one."), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p2, epubWithText("Batch check book two."), 0o600); err != nil {
		t.Fatal(err)
	}
	h1, err := s.Import(ctx, library.ImportRequest{Library: root, Source: p1, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	h2, err := s.Import(ctx, library.ImportRequest{Library: root, Source: p2, Apply: true})
	if err != nil {
		t.Fatal(err)
	}

	// Verify LibraryStatus exposes operations_sequence.
	st, err := s.LibraryStatus(ctx, root)
	if err != nil || st.OperationsSequence != 4 {
		t.Fatalf("expected operations_sequence=4, got %+v err=%v", st, err)
	}

	ev1, err := s.Content(ctx, content.Request{SchemaVersion: 1, Catalog: root, Root: root, AssetID: h1.AssetID, MaxBytes: 16, Evidence: true})
	if err != nil {
		t.Fatal(err)
	}
	ev2, err := s.Content(ctx, content.Request{SchemaVersion: 1, Catalog: root, Root: root, AssetID: h2.AssetID, MaxBytes: 16, Evidence: true})
	if err != nil {
		t.Fatal(err)
	}

	// Rescan promotes unscanned books; both ev1 and ev2 become stale (holding).
	if _, err := s.Rescan(ctx, library.RescanRequest{Library: root, Apply: true}); err != nil {
		t.Fatal(err)
	}
	ev1Fresh, err := s.Content(ctx, content.Request{SchemaVersion: 1, Catalog: root, Root: root, AssetID: h1.AssetID, MaxBytes: 16, Evidence: true})
	if err != nil {
		t.Fatal(err)
	}
	parsed1, err := parseEvidenceReference(ev1Fresh.Evidence.Reference)
	if err != nil {
		t.Fatal(err)
	}
	wrongLib := parsed1
	wrongLib.LibraryID = "library:" + strings.Repeat("1", 32)
	wrongMeta := parsed1
	wrongMeta.MetadataSHA256 = strings.Repeat("2", 64)
	notHeld := parsed1
	notHeld.AssetID = "sha256:" + strings.Repeat("3", 64)

	refs := []string{
		ev1Fresh.Evidence.Reference,
		ev1.Evidence.Reference,
		ev2.Evidence.Reference,
		encodeEvidenceReference(wrongLib),
		encodeEvidenceReference(wrongMeta),
		encodeEvidenceReference(notHeld),
		"nemaloevidence2:invalid",
	}
	chk, err := s.CheckEvidence(ctx, root, refs)
	if err != nil {
		t.Fatal(err)
	}
	if chk.Schema != "nemalo-evidence-check/1" || chk.ByteStatus != "not_revalidated" || chk.OperationsSequence <= 4 || len(chk.Items) != 7 {
		t.Fatalf("unexpected batch check header: %+v", chk)
	}
	wantStatuses := []struct {
		status  string
		binding string
	}{
		{"current", ""},
		{"stale", "holding"},
		{"stale", "holding"},
		{"stale", "library"},
		{"stale", "metadata"},
		{"not_held", ""},
		{"invalid_reference", ""},
	}
	for i, w := range wantStatuses {
		if chk.Items[i].Status != w.status || chk.Items[i].StaleBinding != w.binding {
			t.Fatalf("item %d: got %+v, want status=%q binding=%q", i, chk.Items[i], w.status, w.binding)
		}
	}
	raw, _ := json.Marshal(chk)
	if strings.Contains(string(raw), "Batch check book") {
		t.Fatalf("evidence check leaked book text: %s", raw)
	}

	// Empty initialized library cleanly returns not_held/stale without error.
	emptyChk, err := s.CheckEvidence(ctx, emptyLib, []string{ev1Fresh.Evidence.Reference})
	if err != nil || len(emptyChk.Items) != 1 || emptyChk.Items[0].Status != "stale" || emptyChk.Items[0].StaleBinding != "library" {
		t.Fatalf("empty library check unexpected: %+v err=%v", emptyChk, err)
	}

	// >100 references rejected.
	tooMany := make([]string, MaxEvidenceCheckReferences+1)
	for i := range tooMany {
		tooMany[i] = ev1Fresh.Evidence.Reference
	}
	if _, err := s.CheckEvidence(ctx, root, tooMany); err == nil {
		t.Fatal("accepted >100 references")
	}
}
