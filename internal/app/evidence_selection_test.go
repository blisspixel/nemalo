package app

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
)

// Replay only the returned selection, as a client running a fresh call would.
func replaySelection(t *testing.T, req content.Request, got content.Result) content.Request {
	t.Helper()
	if got.Evidence == nil || !strings.HasPrefix(got.Evidence.Reference, evidencePrefixV3) {
		t.Fatalf("missing extended reference: %+v", got.Evidence)
	}
	b, err := json.Marshal(got.Evidence.Selection)
	if err != nil {
		t.Fatal(err)
	}
	var s content.ReadSelection
	if err := json.Unmarshal(b, &s); err != nil {
		t.Fatal(err)
	}
	replay := content.Request{
		SchemaVersion: 1, Root: req.Root, Catalog: req.Catalog, AssetID: req.AssetID,
		Representation: s.Representation, Unit: s.Unit, Offset: s.Offset, Cursor: s.Cursor,
		MaxBytes: s.MaxBytes, MaxBytesExplicit: true, UnitsMode: s.UnitsMode,
		CrossUnits: s.CrossUnits, EndAt: s.EndAt, EvidenceReference: got.Evidence.Reference,
	}
	out, err := (Service{}).Content(t.Context(), replay)
	if err != nil || !reflect.DeepEqual(got, out) {
		t.Fatalf("returned selection failed replay: %s, status=%s error=%v", b, out.Status, err)
	}
	return replay
}

func TestEvidenceSelectionCompactAndInheritedBounds(t *testing.T) {
	for _, rep := range []string{"", "epub-text/1", "epub-structure/1", "pdf-text/1", "pdf-layout/1"} {
		t.Run(rep, func(t *testing.T) {
			name, data := "book.epub", epubWithText("alpha beta delta")
			if strings.HasPrefix(rep, "pdf") {
				name, data = "book.pdf", pdftest.Pages("", "alpha beta delta")
			}
			req, _ := evidenceHolding(t, name, data)
			req.Representation, req.MaxBytes, req.MaxBytesExplicit = rep, 12, true
			req.UnitsMode = "none"
			s := Service{}
			first, err := s.Content(t.Context(), req)
			if err != nil || first.Continuation == "" || len(first.Units) != 0 {
				t.Fatalf("first: %v, %s", err, first.Status)
			}
			replaySelection(t, req, first)
			req.Cursor, req.UnitsMode = first.Continuation, ""
			req.MaxBytes, req.MaxBytesExplicit = 4096, false
			next, err := s.Content(t.Context(), req)
			if err != nil || !next.EndOfSource || next.Text == "" {
				t.Fatalf("continuation: %v, %s", err, next.Status)
			}
			replay := replaySelection(t, req, next)
			if replay.MaxBytes != 12 || replay.UnitsMode != "all" || replay.Cursor != req.Cursor {
				t.Fatal("incorrect inherited selection", next.Evidence.Selection)
			}
			// Even when the tail fits either size and the payload is identical,
			// explicit override and inheritance must remain distinguishable.
			replay.MaxBytes = 4096
			failed, err := s.Content(t.Context(), replay)
			noEvidencePayload(t, failed, err)
			replay.Evidence, replay.EvidenceReference = true, ""
			larger, err := s.Content(t.Context(), replay)
			if err != nil || larger.Text != next.Text || larger.Evidence.Selection.MaxBytes != 4096 {
				t.Fatal("explicit bound was lost", err)
			}
			req.Evidence, req.EvidenceReference = false, larger.Evidence.Reference
			failed, err = s.Content(t.Context(), req)
			noEvidencePayload(t, failed, err)
		})
	}
}

func TestEvidenceCrossUnitReplayAndLegacyProjection(t *testing.T) {
	req, _ := evidenceHolding(t, "book.pdf", pdftest.Pages("", "one", "two three four five"))
	req.Representation, req.MaxBytes, req.MaxBytesExplicit = "pdf-text/1", 12, true
	req.UnitsMode, req.CrossUnits, req.EndAt = "selected", true, "break"
	s := Service{}
	first, err := s.Content(t.Context(), req)
	if err != nil || len(first.Ranges) != 2 || first.Continuation == "" {
		t.Fatalf("first read: %v, %+v", err, first.Ranges)
	}
	replay := replaySelection(t, req, first)
	if replay.UnitsMode != "selected" || !replay.CrossUnits || replay.EndAt != "break" {
		t.Fatal("lost read options", first.Evidence.Selection)
	}
	// Both pages are present, so removing the option leaves the same payload.
	replay.UnitsMode = ""
	failed, err := s.Content(t.Context(), replay)
	noEvidencePayload(t, failed, err)
	if failed.StaleBinding != "retrieval" {
		t.Fatal(failed.StaleBinding)
	}
	req.Cursor, req.MaxBytes, req.MaxBytesExplicit = first.Continuation, 4096, false
	req.CrossUnits, req.EndAt = false, ""
	next, err := s.Content(t.Context(), req)
	if err != nil {
		t.Fatal(err)
	}
	nextReplay := replaySelection(t, req, next)
	if !nextReplay.CrossUnits || nextReplay.EndAt != "break" || nextReplay.MaxBytes != 12 {
		t.Fatal("inherited options missing", next.Evidence.Selection)
	}
	// Reconstruct the exact pre-extension projection without the new helper.
	legacy := content.ReadSelection{Representation: req.Representation, MaxBytes: 4096, Cursor: req.Cursor}
	ref, err := parseEvidenceReference(next.Evidence.Reference)
	if err != nil {
		t.Fatal(err)
	}
	refs := []string{next.Evidence.Reference}
	for version, digest := range map[int]func(content.Result, content.ReadSelection) (string, error){1: retrievalDigest, 2: retrievalDigestV2} {
		ref.SchemaVersion = version
		ref.RetrievalSHA256, err = digest(next, legacy)
		if err != nil {
			t.Fatal(err)
		}
		old := req
		old.Evidence, old.EvidenceReference = false, encodeEvidenceReference(ref)
		refs = append(refs, old.EvidenceReference)
		got, err := s.Content(t.Context(), old)
		if err != nil || !reflect.DeepEqual(got, next) {
			t.Fatalf("legacy v%d replay failed: %v", version, err)
		}
		old.MaxBytes, old.MaxBytesExplicit = 12, true
		failed, err := s.Content(t.Context(), old)
		noEvidencePayload(t, failed, err)
	}
	checked, err := s.CheckEvidence(t.Context(), req.Root, refs)
	if err != nil || len(checked.Items) != len(refs) || checked.ByteStatus != "not_revalidated" {
		t.Fatal(checked, err)
	}
	for _, item := range checked.Items {
		if item.Status != "current" {
			t.Fatal(item.Status)
		}
	}
}
