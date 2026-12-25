package content

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"
)

// An illustrated chapter like those in Project Gutenberg EPUBs (issue 5).
const illustrated = `<h1>CHAPTER I</h1><div class="fig"><img src="i1.png" alt="The old sea-dog"/></div>` +
	`<p>Squire Trelawney asked me to write it down.</p><table><tr><td>layout</td></tr></table>` +
	`<p>He was a tall, strong man.</p><p><img src="i2.png"/><img src="i3.png" alt=""/></p><p>End.</p>`

func textV2(t *testing.T, bodies []string, mutate func(map[string]string)) Request {
	t.Helper()
	req := fixture(t, bodies, mutate)
	req.Representation = "epub-text/2"
	return req
}

func TestTextV2ReadsIllustratedDocumentsWithLocatedGaps(t *testing.T) {
	req := textV2(t, []string{illustrated}, nil)
	req.MaxBytes = 65536
	r, err := Get(context.Background(), req)
	if err != nil || r.Status != "complete_range" || r.Representation != "epub-text/2" || r.Extractor != TextExtractorV2 || !r.EndOfSource {
		t.Fatal(r, err)
	}
	want := "CHAPTER I\nSquire Trelawney asked me to write it down.\nHe was a tall, strong man.\nEnd.\n"
	if r.Text != want {
		t.Fatalf("text %q", r.Text)
	}
	if len(r.Gaps) != 4 || r.Coverage == nil || r.Coverage.Text != "known_extraction_gaps" || len(r.Coverage.KnownGaps) != 4 {
		t.Fatal("gaps not disclosed", r.Gaps, r.Coverage)
	}
	first, table, absent, empty := r.Gaps[0], r.Gaps[1], r.Gaps[2], r.Gaps[3]
	if first.Element != "img" || first.Reason != "image_pixels_not_text" || first.Image == nil || first.Image.Alt == nil || *first.Image.Alt != "The old sea-dog" || first.Image.Source != "i1.png" {
		t.Fatal("image gap", first)
	}
	// Each gap's offset is the text position where the element occurred.
	if want[:first.Offset] != "CHAPTER I\n" || want[:table.Offset] != "CHAPTER I\nSquire Trelawney asked me to write it down.\n" || table.Element != "table" || table.Reason != "table_relationships_not_extracted" {
		t.Fatal("gap offsets", first.Offset, table)
	}
	// Absent alt text is null, not an empty string or a generated description.
	if absent.Image == nil || absent.Image.Alt != nil || empty.Image == nil || empty.Image.Alt == nil || *empty.Image.Alt != "" {
		t.Fatal("alt provenance", absent.Image, empty.Image)
	}
	if strings.Contains(r.Text, "layout") {
		t.Fatal("table text flattened into prose")
	}
	b, _ := json.Marshal(r.Gaps[2])
	if !strings.Contains(string(b), `"alt":null`) {
		t.Fatal("absent alt not serialized as null", string(b))
	}
}

func TestTextV2MatchesStructuredTextAndUsesItsPartIDs(t *testing.T) {
	req := textV2(t, []string{illustrated, "<p>Two</p>"}, nil)
	req.MaxBytes = 65536
	plain, err := Get(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	req.Representation = "epub-structure/1"
	structured, err := Get(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	if plain.Text != structured.Text || plain.RepresentationID == structured.RepresentationID {
		t.Fatal("text/2 must share structure/1 text but not its representation identity")
	}
	if len(plain.Breaks) == 0 || fmt.Sprint(plain.Breaks) != fmt.Sprint(structured.Breaks) {
		t.Fatal("structure/1 must mark the same breaks over the same text", plain.Breaks, structured.Breaks)
	}
	for _, g := range plain.Gaps {
		found := false
		for _, p := range structured.Parts {
			found = found || (p.ID == g.Part && p.Gap == g.Reason && p.Start == g.Offset)
		}
		if !found {
			t.Fatal("gap does not identify a structured part", g)
		}
	}
}

func TestTextV2ChunksDiscloseEachGapOnce(t *testing.T) {
	req := textV2(t, []string{illustrated, `<img src="cover.png" alt="Cover"/>`, "<p>Après 日本語😀</p>"}, nil)
	req.MaxBytes = 7
	var text strings.Builder
	seen := map[string]int{}
	calls := 0
	for {
		r, err := Get(context.Background(), req)
		if err != nil || !utf8.ValidString(r.Text) || len(r.Text) > req.MaxBytes {
			t.Fatal(r, err)
		}
		again, _ := Get(context.Background(), req)
		b1, _ := json.Marshal(r)
		b2, _ := json.Marshal(again)
		if !bytes.Equal(b1, b2) {
			t.Fatal("retry is not deterministic")
		}
		text.WriteString(r.Text)
		for _, g := range r.Gaps {
			if g.Offset < r.Locator.Start || g.Offset > r.Locator.End {
				t.Fatal("gap outside delivered range", g, r.Locator)
			}
			seen[string(rune('0'+r.Locator.Unit))+g.Part]++
		}
		calls++
		if r.EndOfSource {
			if r.Continuation != "" {
				t.Fatal("continuation after end of source")
			}
			break
		}
		if calls > 200 || r.Continuation == "" {
			t.Fatal("no progress", r)
		}
		req.Cursor, req.Unit, req.Offset = r.Continuation, 0, 0
		req.Representation = "" // A continuation selects its own representation.
	}
	if len(seen) != 5 {
		t.Fatal("gap count across ranges", seen)
	}
	for id, n := range seen {
		if n != 1 {
			t.Fatal("gap disclosed more than once", id, n)
		}
	}
	if !strings.Contains(text.String(), "He was a tall, strong man.\nEnd.\nAprès 日本語😀\n") {
		t.Fatalf("reassembled text %q", text.String())
	}
}

func TestTextV2ImageOnlyUnitIsEmptyTextWithGapsNotUnsupported(t *testing.T) {
	req := textV2(t, []string{`<div><img src="cover.png" alt="Cover"/></div>`, "<p>Next</p>"}, nil)
	req.UnitsOnly = true
	r, err := Get(context.Background(), req)
	if err != nil || len(r.UnsupportedUnits) != 0 || r.Units[0].Extraction != "supported_text_with_gaps" || r.Units[0].TextBytes != 0 || r.Units[0].KnownGaps != 1 || r.Units[1].Extraction != "supported_plain_text" {
		t.Fatal(r, err)
	}
	req.UnitsOnly = false
	r, err = Get(context.Background(), req)
	if err != nil || r.Status != "complete_range" || r.Text != "" || len(r.Gaps) != 1 || r.Coverage.Text != "known_extraction_gaps" || !r.EndOfUnit || r.EndOfSource || r.Continuation == "" {
		t.Fatal("image-only unit must disclose its omission and continue", r, err)
	}
}

func TestTextV2UnsupportedDocumentStaysExplicitPerUnit(t *testing.T) {
	req := textV2(t, []string{"<p>One</p>", "placeholder", "<p>Three</p>"}, func(files map[string]string) {
		// An SVG reading-order document cannot be represented as XHTML text.
		files["book.opf"] = strings.Replace(files["book.opf"], `href="unit1.xhtml" media-type="application/xhtml+xml"`, `href="unit1.xhtml" media-type="image/svg+xml"`, 1)
	})
	req.UnitsOnly = true
	r, err := Get(context.Background(), req)
	if err != nil || len(r.UnsupportedUnits) != 1 || r.UnsupportedUnits[0] != 1 || r.Units[1].Extraction != "unsupported_document" || r.Units[1].TextBytes != 0 {
		t.Fatal(r, err)
	}
	req.UnitsOnly, req.MaxBytes = false, 64
	r, err = Get(context.Background(), req)
	if err != nil || r.Text != "One\n" {
		t.Fatal(r, err)
	}
	// The continuation stops at the unsupported unit instead of skipping it.
	next := req
	next.Cursor, next.Representation = r.Continuation, ""
	r, err = Get(context.Background(), next)
	if err == nil || r.Status != "unsupported_extraction" || r.Text != "" || r.Continuation != "" {
		t.Fatal("continuation silently skipped an unsupported unit", r, err)
	}
	req.Unit = 2
	r, err = Get(context.Background(), req)
	if err != nil || r.Text != "Three\n" || !r.EndOfSource {
		t.Fatal(r, err)
	}
}

func TestTextV2RefusesActiveContainersAndMalformedXML(t *testing.T) {
	for _, tc := range []struct{ body, status string }{
		{"<script>window.x=1</script>", "unsupported_extraction"},
		{"<p>unclosed", "malformed_content"},
	} {
		req := textV2(t, []string{"<p>fine</p>", tc.body}, nil)
		r, err := Get(context.Background(), req)
		if err == nil || r.Status != tc.status || r.Text != "" || r.Units != nil || r.Gaps != nil {
			t.Fatal(tc.body, r, err)
		}
	}
}

func TestTextV2ToleratesMissingPackageMetadataUnlikeV1(t *testing.T) {
	strip := func(files map[string]string) {
		files["book.opf"] = strings.Replace(files["book.opf"], "<language>mul</language>", "", 1)
	}
	req := fixture(t, []string{"<p>Readable</p>"}, strip)
	if _, err := Get(context.Background(), req); err == nil {
		t.Fatal("text/1 contract changed: it refuses any assessment warning")
	}
	req.Representation, req.MaxBytes = "epub-text/2", 64
	r, err := Get(context.Background(), req)
	if err != nil || r.Text != "Readable\n" {
		t.Fatal(r, err)
	}
}

func TestRepresentationSelectionDefaultsAndContinuations(t *testing.T) {
	req := fixture(t, []string{"<p>One two three</p>", "<p>Four</p>"}, nil)
	req.Representation = ""
	r, err := Get(context.Background(), req)
	if err != nil || r.Representation != DefaultRepresentation || r.Extractor != TextExtractorV2 {
		t.Fatal("default representation", r, err)
	}
	// An existing epub-text/1 continuation keeps its extractor with no flag.
	req.Representation = "epub-text/1"
	v1, err := Get(context.Background(), req)
	if err != nil || v1.Continuation == "" {
		t.Fatal(v1, err)
	}
	req.Representation, req.Cursor = "", v1.Continuation
	r, err = Get(context.Background(), req)
	if err != nil || r.Extractor != Extractor || r.Representation != "epub-text/1" || r.Locator.Start != v1.Locator.End {
		t.Fatal("text/1 continuation moved to another extractor", r, err)
	}
	// Explicit mismatches are stale references, never remapped positions.
	for _, rep := range []string{"epub-text/2", "epub-structure/1"} {
		req.Representation = rep
		r, err = Get(context.Background(), req)
		if err == nil || r.Status != "stale_reference" || r.Text != "" {
			t.Fatal(rep, r, err)
		}
	}
	req.Representation, req.Cursor = "epub-text/2", ""
	v2, err := Get(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	req.Representation, req.Cursor = "epub-text/1", v2.Continuation
	if r, err = Get(context.Background(), req); err == nil || r.Status != "stale_reference" {
		t.Fatal("text/2 continuation accepted by text/1", r, err)
	}
	req.Representation, req.Cursor = "", "not-a-cursor"
	if r, err = Get(context.Background(), req); err == nil || r.Text != "" {
		t.Fatal("invalid continuation accepted", r, err)
	}
	for _, mutate := range []func(*Request){
		func(r *Request) { r.Part = "id:x" },
		func(r *Request) { r.Resource = true },
	} {
		bad := fixture(t, []string{"<p>One</p>"}, nil)
		bad.Representation = "epub-text/2"
		mutate(&bad)
		if r, err := Get(context.Background(), bad); err == nil || r.Text != "" {
			t.Fatal("part/resource accepted by plain text", r, err)
		}
	}
	if Available().Default != DefaultRepresentation || Available().Representations[0].ID != DefaultRepresentation {
		t.Fatal("capabilities do not report the default representation")
	}
}

func TestTextV2StaleAfterSourceChange(t *testing.T) {
	a := textV2(t, []string{"<p>Same words here</p>"}, nil)
	r, err := Get(context.Background(), a)
	if err != nil || r.Continuation == "" {
		t.Fatal(r, err)
	}
	b := textV2(t, []string{"<p>Same words here</p><img src=\"x.png\"/>"}, nil)
	c, err := parseCursor(r.Continuation)
	if err != nil {
		t.Fatal(err)
	}
	c.AssetID = b.AssetID
	b.Cursor = encodeCursor(c)
	if r, err := Get(context.Background(), b); err == nil || r.Status != "stale_reference" {
		t.Fatal("gap change did not invalidate the representation", r, err)
	}
}

// A hard-wrapped Project Gutenberg paragraph (issue 23): its source line feeds
// stay in the text, and only structure is marked as a break.
func TestTextV2MarksOnlyStructuralLineFeeds(t *testing.T) {
	body := "<h1>Chapter 3</h1>\n\n<p>On his approaching them soon afterwards, though\nwithout seeming to\nhave any intention,</p><p>she said,—</p>\n" +
		"<p class=\"poem\">The first line<br/>\nthe second line<br/>\n</p>\n<pre>keep\nthese lines</pre><div>A div\nwraps too</div>"
	req := textV2(t, []string{body}, nil)
	req.MaxBytes = 65536
	r, err := Get(context.Background(), req)
	if err != nil {
		t.Fatal(r, err)
	}
	want := "Chapter 3\n\n\nOn his approaching them soon afterwards, though\nwithout seeming to\nhave any intention,\nshe said,—\n\nThe first line\n\nthe second line\n\n\nkeep\nthese lines\nA div\nwraps too\n"
	if r.Text != want {
		t.Fatalf("text changed: %q", r.Text)
	}
	got := []string{}
	for _, b := range r.Breaks {
		if r.Text[b.Offset] != '\n' {
			t.Fatal("break is not a line feed", b)
		}
		before := r.Text[:b.Offset]
		if i := strings.LastIndexAny(before, "\n"); i >= 0 {
			before = before[i+1:]
		}
		got = append(got, b.Kind+":"+before)
	}
	wantBreaks := []string{"block:Chapter 3", "block:have any intention,", "block:she said,—", "line:The first line", "block:the second line", "line:keep", "block:these lines", "block:wraps too"}
	if strings.Join(got, "|") != strings.Join(wantBreaks, "|") {
		t.Fatalf("breaks\n got %q\nwant %q", got, wantBreaks)
	}
	// Ranges carry only their own breaks, each once, whatever the range size.
	for size := 4; size <= len(want); size++ {
		req.MaxBytes, req.Cursor = size, ""
		var all []Break
		for {
			r, err := Get(context.Background(), req)
			if err != nil {
				t.Fatal(err)
			}
			for _, b := range r.Breaks {
				if b.Offset < r.Locator.Start || b.Offset >= r.Locator.End {
					t.Fatal("break outside its range", b, r.Locator)
				}
			}
			all = append(all, r.Breaks...)
			if r.EndOfSource {
				break
			}
			req.Cursor = r.Continuation
		}
		if len(all) != len(wantBreaks) {
			t.Fatalf("range size %d delivered %d breaks", size, len(all))
		}
	}
}

// Breaks describe layout over the same text, so they do not change the
// representation identity that bookmarks and continuations are bound to.
func TestTextV2BreaksAreNotRepresentationIdentity(t *testing.T) {
	ids := map[string]string{}
	for _, body := range []string{"<p>a</p><p>b</p>", "<p>a<br/>b\n</p>"} {
		req := textV2(t, []string{body}, nil)
		req.MaxBytes = 4096
		r, err := Get(context.Background(), req)
		if err != nil || r.Text != "a\nb\n" {
			t.Fatalf("%q %v", r.Text, err)
		}
		ids[r.RepresentationID] = r.Breaks[0].Kind
	}
	if len(ids) != 1 {
		t.Fatal("identical text and gaps must share a representation identity", ids)
	}
}

func TestTextV2LargeGutenbergMemberBeyond1024Parts(t *testing.T) {
	// Reproduce issue #163: a long Gutenberg XHTML member with >1024 paragraphs,
	// footnote anchors, and an embedded image.
	var body2500 strings.Builder
	body2500.WriteString(`<h1 id="ch1">De Officiis</h1>`)
	for i := range 1250 {
		fmt.Fprintf(&body2500, `<p>Section %d <a href="#fn%d">[%d]</a></p>`, i, i, i)
	}
	body2500.WriteString(`<img src="plate.png" alt="Plate"/>`)
	for i := range 1250 {
		fmt.Fprintf(&body2500, `<p id="fn%d">Note %d text.</p>`, i, i)
	}

	req := textV2(t, []string{body2500.String()}, func(files map[string]string) {
		files["nav.xhtml"] = `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><nav epub:type="toc"><ol><li><a href="unit0.xhtml#fn1200">Note 1200</a></li></ol></nav></body></html>`
		files["book.opf"] = strings.Replace(files["book.opf"], `</manifest>`, `<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/></manifest>`, 1)
	})
	req.MaxBytes = 2000
	readRes, err := Get(context.Background(), req)
	if err != nil || readRes.Status != "partial_range" || !strings.HasPrefix(readRes.Text, "De Officiis\nSection 0") {
		t.Fatalf("2500-part text/2 read failed: %+v err=%v", readRes, err)
	}

	locReq := req
	locReq.Find = "Note 1200 text."
	locRes, err := Get(context.Background(), locReq)
	if err != nil || len(locRes.Matches) != 1 {
		t.Fatalf("2500-part locate failed: %+v err=%v", locRes, err)
	}

	navReq := req
	navReq.Representation, navReq.UnitsOnly, navReq.MaxBytes = "epub-nav/1", true, 4096
	navRes, err := Get(context.Background(), navReq)
	if err != nil || len(navRes.Navigation) != 1 || len(navRes.Navigation[0].Entries) != 1 || navRes.Navigation[0].Entries[0].Status != "resolved" {
		t.Fatalf("2500-part nav resolution failed: %+v err=%v", navRes, err)
	}

	// Structured representation up to 16384 parts succeeds on units and exact part
	// reads and matches epub-text/2 gap part:N IDs.
	fullReq := req
	fullReq.MaxBytes = 65536
	fullText, err := Get(context.Background(), fullReq)
	if err != nil || len(fullText.Gaps) != 1 {
		t.Fatalf("full text/2 gaps: %+v err=%v", fullText, err)
	}
	structUnitsReq := fullReq
	structUnitsReq.Representation, structUnitsReq.UnitsOnly = "epub-structure/1", true
	structUnits, err := Get(context.Background(), structUnitsReq)
	if err != nil || len(structUnits.Units) != 1 || structUnits.Units[0].Parts <= 2500 {
		t.Fatalf("2500-part structure/1 units failed: %+v err=%v", structUnits, err)
	}
	structPartReq := fullReq
	structPartReq.Representation, structPartReq.Part = "epub-structure/1", fullText.Gaps[0].Part
	structPart, err := Get(context.Background(), structPartReq)
	if err != nil || len(structPart.Parts) != 1 || structPart.Parts[0].ID != fullText.Gaps[0].Part || structPart.Parts[0].Gap != fullText.Gaps[0].Reason {
		t.Fatalf("gap part ID %q missing from epub-structure/1: %+v err=%v", fullText.Gaps[0].Part, structPart, err)
	}

	// 20,000 parts in one member exceeds epub-structure/1 (16384) cleanly while
	// still reading under epub-text/2.
	hugeReq := textV2(t, []string{strings.Repeat("<p>Line.</p>", 20000)}, nil)
	hugeReq.MaxBytes = 2000
	hugeText, err := Get(context.Background(), hugeReq)
	if err != nil || hugeText.Status != "partial_range" || !strings.HasPrefix(hugeText.Text, "Line.\n") {
		t.Fatalf("20000-part text/2 read failed: %+v err=%v", hugeText, err)
	}
	hugeStruct := hugeReq
	hugeStruct.Representation = "epub-structure/1"
	hugeStructRes, err := Get(context.Background(), hugeStruct)
	if err == nil || hugeStructRes.Status != "budget_exceeded" || !strings.Contains(err.Error(), "unit 0") || !strings.Contains(err.Error(), "unit0.xhtml") || !strings.Contains(err.Error(), "epub-text/2") {
		t.Fatalf("expected actionable budget error for 20000-part structure/1, got res=%+v err=%v", hugeStructRes, err)
	}
}
