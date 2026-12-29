package nativecheck

import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
)

// Exact synthetic inputs from issue 200. See testdata/pdf/README.md.
//
//go:embed testdata/pdf/minimal.pdf
var pdfMinimal []byte

//go:embed testdata/pdf/matrix.pdf
var pdfMatrix []byte

const (
	pdfMinimalHash = "02599da8753441d09fb0413e0f41f9dea97208ded038211adfa5044c62d97a5d"
	pdfMatrixHash  = "f1c0ed1ea75c2daab48418cff0433cb1b81518e00cf93c5976521f249ae70358"
	pdfProbeText   = "Range probe 17"
)

func (s *suite) pdfStreams() {
	const source, libraryDir = "pdf-stream-source", "pdf-stream-library"
	s.mkdir(source)
	s.mkdir(libraryDir)
	commands := &s.result.PDFStreams
	if s.result.FixtureSHA256 == nil {
		s.result.FixtureSHA256 = map[string]string{}
	}
	lib := s.path(libraryDir)
	fixtures := []struct {
		name string
		data []byte
		hash string
	}{
		{"minimal", pdfMinimal, pdfMinimalHash},
		{"matrix", pdfMatrix, pdfMatrixHash},
	}
	for _, f := range fixtures {
		s.require(fmt.Sprintf("%x", sha256.Sum256(f.data)) == f.hash, f.name+": changed PDF fixture")
		s.write(source+"/"+f.name+".pdf", f.data)
		s.result.FixtureSHA256["pdf_"+f.name] = f.hash
	}
	before := s.snapshot(source)
	s.callInto(commands, "pdf-init", 0, nil, "library", "init", lib)
	for _, f := range fixtures {
		var plan, held library.ImportResult
		args := []string{"library", "import", lib, s.path(source + "/" + f.name + ".pdf")}
		s.callInto(commands, "pdf-preview-"+f.name, 0, &plan, args...)
		s.require(!plan.Applied && plan.Plan != "", f.name+": invalid PDF import preview")
		s.callInto(commands, "pdf-import-"+f.name, 0, &held, append(args, "--apply", "--plan", plan.Plan)...)
		s.require(held.Applied && held.Status == "review" && held.Reason == "unscanned" && held.AssetID == "sha256:"+f.hash && held.SHA256 == f.hash, f.name+": PDF bytes or review state changed")
	}
	heldBefore := s.snapshot(libraryDir)
	minimal, matrix := "sha256:"+pdfMinimalHash, "sha256:"+pdfMatrixHash
	one := s.pdfPage(lib, minimal, "partial", 0, 1, true)
	var first content.Result
	for unit, kind := range []string{"flate", "full", "ascii85", "reverse", "wrong-order", "missing-marker", "damaged-marker"} {
		got := s.pdfPage(lib, matrix, kind, unit, 7, unit < 4)
		if unit == 0 {
			first = got
		}
	}
	if !s.guard() {
		return
	}

	// The controls deliberately use the same words. Wrong page and wrong
	// asset must both fail without returning the matching quotation.
	for _, tc := range []struct {
		name, ref string
		unit      int
		binding   string
	}{
		{"wrong-page", first.Evidence.Reference, 1, "retrieval"},
		{"wrong-asset", one.Evidence.Reference, 0, "asset"},
	} {
		got := s.pdfRead(lib, matrix, tc.name, 1, "--unit", strconv.Itoa(tc.unit), "--max-bytes", "4096", "--evidence-reference", tc.ref)
		s.requireNoEvidenceLeak(tc.name, got)
		s.require(got.StaleBinding == tc.binding, tc.name+": unexpected stale binding")
	}

	// Check the cursor inside a text range and across a page boundary.
	part := s.pdfRead(lib, minimal, "start", 0, "--unit", "0", "--max-bytes", "7")
	s.require(part.Text == pdfProbeText[:7] && part.Status == "partial_range" && part.Continuation != "" && part.Locator != nil && part.Locator.Start == 0 && part.Locator.End == 7 && !part.EndOfUnit, "PDF first range lost its continuation")
	tail := s.pdfRead(lib, minimal, "finish", 0, "--cursor", part.Continuation)
	s.require(tail.Text == pdfProbeText[7:] && tail.EndOfSource && tail.Continuation == "" && tail.Locator != nil && tail.Locator.Unit == 0 && tail.Locator.Start == 7 && tail.Locator.End == len(pdfProbeText) && tail.RepresentationID == one.RepresentationID, "PDF continuation changed the range")
	next := s.pdfRead(lib, matrix, "next-page", 0, "--cursor", first.Continuation)
	s.require(next.Text == pdfProbeText && next.Locator != nil && next.Locator.Unit == 1 && next.Locator.Start == 0 && next.Locator.End == len(pdfProbeText) && next.RepresentationID == first.RepresentationID, "PDF continuation lost the next page")
	s.unchanged(source, before)
	s.unchanged(libraryDir, heldBefore)
	s.require(len(*commands) == 34, "incomplete PDF stream case sequence")
}

func (s *suite) pdfRead(lib, asset, name string, exit int, selection ...string) content.Result {
	args := []string{"content", "read", lib, "--root", lib, "--asset", asset, "--representation", "pdf-text/1"}
	var got content.Result
	s.callInto(&s.result.PDFStreams, "pdf-"+name, exit, &got, append(args, selection...)...)
	return got
}

func (s *suite) pdfPage(lib, asset, name string, unit, pages int, valid bool) content.Result {
	base := []string{"--unit", strconv.Itoa(unit), "--text-offset", "0", "--max-bytes", "4096"}
	got := s.pdfRead(lib, asset, name, 0, append(base, "--evidence")...)
	want := ""
	if valid {
		want = pdfProbeText
	}
	last := unit == pages-1
	loc := content.Locator{SchemaVersion: 1, AssetID: asset, Extractor: got.Extractor, RepresentationID: got.RepresentationID, Unit: unit, End: len(want), OffsetUnit: "utf8_bytes"}
	s.require(got.Status == "complete_range" && got.AssetID == asset && got.Representation == "pdf-text/1" && got.RepresentationID != "" && got.Extractor != "" && got.Text == want &&
		got.Locator != nil && *got.Locator == loc && got.EndOfUnit && got.EndOfSource == last && (got.Continuation == "") == last, name+": unexpected PDF text, locator or continuation")
	ev := got.Evidence
	selection := content.ReadSelection{Representation: "pdf-text/1", Unit: unit, MaxBytes: 4096}
	s.require(ev != nil && strings.HasPrefix(ev.Reference, "nemaloevidence2:") && ev.Quotation == want && ev.Locator != nil && *ev.Locator == loc &&
		ev.Metadata.AssetID == asset && ev.Selection == selection && ev.Coverage.HasContinuation == !last &&
		slices.Equal(ev.Coverage.ReturnedUnits, []int{unit}) && slices.Equal(ev.Coverage.Gaps, got.Gaps), name+": evidence disagrees with PDF page")
	s.require(len(got.Units) == pages && got.Coverage != nil && got.Units[unit].TextBytes == len(want), name+": unexpected PDF manifest")
	if !s.guard() {
		return got
	}
	s.require(pdfRetrievalMatches(got, selection), name+": PDF evidence retrieval SHA-256 disagrees with the returned range")
	if valid {
		s.require(len(got.Gaps) == 0 && got.Units[unit].KnownGaps == 0 && got.Coverage.Text == "complete_selected_range", name+": valid PDF stream reported a gap")
	} else {
		s.require(len(got.Gaps) == 1 && got.Gaps[0].Element == "unreadable_content" && got.Gaps[0].Offset == 0 && got.Units[unit].KnownGaps == 1 && got.Coverage.Text == "known_extraction_gaps", name+": malformed PDF stream omitted its gap")
	}
	again := s.pdfRead(lib, asset, name+"-repeat", 0, append(base, "--evidence")...)
	replay := s.pdfRead(lib, asset, name+"-replay", 0, append(base, "--evidence-reference", ev.Reference)...)
	s.require(reflect.DeepEqual(got, again) && reflect.DeepEqual(got, replay), name+": PDF repeat or replay changed evidence")
	return got
}

// Recompute the portable v2 digest from the decoded CLI result. Only
// small integers occur in these fixtures. Normalization sorts object keys.
func pdfRetrievalMatches(result content.Result, selection content.ReadSelection) bool {
	want := result.Evidence.RetrievalSHA256
	result.Evidence, result.Limitations = nil, nil
	result.Library, result.SourcePath, result.CatalogID = "", "", ""
	raw, err := json.Marshal(map[string]any{"result": result, "selection": selection})
	var normalized map[string]any
	if err != nil || json.Unmarshal(raw, &normalized) != nil {
		return false
	}
	canonical, err := json.Marshal(normalized)
	return err == nil && fmt.Sprintf("%x", sha256.Sum256(canonical)) == want
}
