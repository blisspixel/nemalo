package mcpserver

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
)

func textContentBytes(t *testing.T, res *mcp.CallToolResult) int {
	t.Helper()
	total := 0
	for _, c := range res.Content {
		tc, ok := c.(*mcp.TextContent)
		if !ok {
			t.Fatalf("unexpected MCP content part %T", c)
		}
		total += len(tc.Text)
	}
	return total
}

func importChaptersEPUBForMCP(t *testing.T, lib string, count int, bodyBytes int) string {
	t.Helper()
	ctx := context.Background()
	chapters := make([]string, count)
	pad := ""
	if bodyBytes > 40 {
		pad = " " + strings.Repeat("word ", (bodyBytes-32)/5)
	}
	for i := range chapters {
		marker := fmt.Sprintf("Chapter %04d marker%04d.", i, i)
		if i == 0 {
			marker = "Opening passage findable quotation alpha."
		}
		if i == count/2 {
			marker = "Midbook passage findable quotation omega with rareterm."
		}
		chapters[i] = marker + pad
	}
	p := writeChaptersEPUBForMCP(t, filepath.Join(t.TempDir(), fmt.Sprintf("book-%d.epub", count)), chapters)
	imp, err := library.Import(ctx, library.ImportRequest{Library: lib, Source: p, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	return imp.AssetID
}

func importPagesPDFForMCP(t *testing.T, lib string, pages int) string {
	t.Helper()
	ctx := context.Background()
	texts := make([]string, pages)
	for i := range texts {
		texts[i] = fmt.Sprintf("Page %03d synthetic text body for measurement.", i)
	}
	data := pdftest.Pages("0 << /S /D >>", texts...)
	p := filepath.Join(t.TempDir(), fmt.Sprintf("doc-%d.pdf", pages))
	if err := os.WriteFile(p, data, 0o600); err != nil {
		t.Fatal(err)
	}
	imp, err := library.Import(ctx, library.ImportRequest{Library: lib, Source: p, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	return imp.AssetID
}

func TestMCPCompactReadSizesAndBudgets(t *testing.T) {
	ctx := context.Background()
	lib, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := library.Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}

	epub60 := importChaptersEPUBForMCP(t, lib, 60, 200)
	epub400 := importChaptersEPUBForMCP(t, lib, 400, 200)
	epub2048 := importChaptersEPUBForMCP(t, lib, content.MaxEPUBUnits, 100)
	pdf500 := importPagesPDFForMCP(t, lib, 500)

	s := connect(t, app.Service{Scanner: noScanner{t}}, Options{Scopes: []string{lib}, Version: "test"})

	type caseSpec struct {
		name           string
		asset          string
		representation string
		minAllBytes    int
	}
	cases := []caseSpec{
		{name: "epub-60", asset: epub60},
		{name: "epub-400", asset: epub400, minAllBytes: 50001},
		{name: "epub-2048", asset: epub2048, minAllBytes: 250000},
		{name: "pdf-500", asset: pdf500, representation: "pdf-text/1", minAllBytes: 50001},
	}

	for _, tc := range cases {
		readArgs := func(unitsMode string, includeUnits *bool) map[string]any {
			args := map[string]any{
				"catalog":   lib,
				"root":      lib,
				"asset":     tc.asset,
				"unit":      0,
				"max_bytes": 4096,
			}
			if tc.representation != "" {
				args["representation"] = tc.representation
			}
			if unitsMode != "" {
				args["units"] = unitsMode
			}
			if includeUnits != nil {
				args["include_units"] = *includeUnits
			}
			return args
		}

		resAll, _ := call(t, s, "content_read", readArgs("all", nil))
		resSel, _ := call(t, s, "content_read", readArgs("selected", nil))
		resNone, _ := call(t, s, "content_read", readArgs("none", nil))
		f := false
		resIncFalse, _ := call(t, s, "content_read", readArgs("", &f))

		if resAll.IsError || resSel.IsError || resNone.IsError || resIncFalse.IsError {
			t.Fatalf("%s returned error result", tc.name)
		}
		allBytes := textContentBytes(t, resAll)
		selBytes := textContentBytes(t, resSel)
		noneBytes := textContentBytes(t, resNone)
		incFalseBytes := textContentBytes(t, resIncFalse)

		t.Logf("MEASURED %s: all=%d selected=%d none=%d include_units_false=%d", tc.name, allBytes, selBytes, noneBytes, incFalseBytes)

		if tc.minAllBytes > 0 && allBytes < tc.minAllBytes {
			t.Fatalf("%s default units=all TextContent bytes=%d, want >= %d", tc.name, allBytes, tc.minAllBytes)
		}
		if noneBytes >= 8000 {
			t.Fatalf("%s units=none TextContent bytes=%d, want < 8000", tc.name, noneBytes)
		}
		if selBytes >= 8000 {
			t.Fatalf("%s units=selected TextContent bytes=%d, want < 8000", tc.name, selBytes)
		}
		if incFalseBytes != noneBytes {
			t.Fatalf("%s include_units=false bytes=%d != units=none bytes=%d", tc.name, incFalseBytes, noneBytes)
		}
		if tc.name == "epub-400" && allBytes/noneBytes < 10 {
			t.Fatalf("%s expected >10x reduction: all=%d none=%d", tc.name, allBytes, noneBytes)
		}
	}
}

func TestMCPCompactReadGuidance(t *testing.T) {
	for _, write := range []bool{false, true} {
		s := connect(t, app.Service{Scanner: noScanner{t}}, Options{Scopes: []string{t.TempDir()}, Write: write})
		list, err := s.ListTools(t.Context(), nil)
		if err != nil {
			t.Fatal(err)
		}
		var description string
		for _, tool := range list.Tools {
			if tool.Name == "content_read" {
				description = tool.Description
			}
		}
		for _, text := range []string{s.InitializeResult().Instructions, description} {
			for _, term := range []string{"unit=0", `units="selected"`, `units="none"`, "continuations", "content_units only"} {
				if !strings.Contains(text, term) {
					t.Errorf("write=%v missing %q in %q", write, term, text)
				}
			}
		}
	}
}

func TestMCPCompactReplayJourneysUnderByteBudgets(t *testing.T) {
	ctx := context.Background()
	lib, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := library.Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}
	// Each chapter ~550 bytes so 10 chunks of max_bytes=400 span cleanly across units.
	asset := importChaptersEPUBForMCP(t, lib, 400, 500)
	s := connect(t, app.Service{Scanner: noScanner{t}}, Options{Scopes: []string{lib}, Version: "test"})

	// Start directly at unit zero, then follow continuations without a
	// manifest lookup. The units option must be repeated on every call.
	read := func(mode, cursor string) (content.Result, int) {
		t.Helper()
		args := map[string]any{"catalog": lib, "root": lib, "asset": asset, "max_bytes": 400}
		if mode != "" {
			args["units"] = mode
		}
		if cursor == "" {
			args["unit"] = 0
		} else {
			args["cursor"] = cursor
		}
		res, env := call(t, s, "content_read", args)
		if res.IsError {
			t.Fatalf("journey 1 units=%q failed: %v", mode, env["error"])
		}
		raw, err := json.Marshal(env["data"])
		if err != nil {
			t.Fatal(err)
		}
		var got content.Result
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
		return got, textContentBytes(t, res)
	}
	var cursor string
	var compactTotalBytes, selectedTotalBytes, allTotalBytes int
	var compactText, allText strings.Builder
	for i := 0; i < 10; i++ {
		gotCompact, chunkBytes := read("none", cursor)
		selected, selectedBytes := read("selected", cursor)
		gotAll, allBytes := read("", cursor)
		if chunkBytes >= 8192 || selectedBytes >= 8192 {
			t.Fatalf("journey 1 chunk %d exceeded budget: none=%d selected=%d bytes", i, chunkBytes, selectedBytes)
		}
		compactTotalBytes += chunkBytes
		selectedTotalBytes += selectedBytes
		allTotalBytes += allBytes

		loc := gotAll.Locator
		if gotAll.Text == "" || loc == nil || len(gotAll.Units) != 400 || loc.Unit < 0 || loc.Unit >= len(gotAll.Units) {
			t.Fatalf("journey 1 chunk %d missing text, valid locator or full default manifest", i)
		}
		if len(gotCompact.Units) != 0 || len(selected.Units) != 1 || selected.Units[0] != gotAll.Units[loc.Unit] {
			t.Fatalf("journey 1 chunk %d incorrect compact unit selection", i)
		}
		gotAll.Units, selected.Units = nil, nil
		if !reflect.DeepEqual(gotCompact, gotAll) || !reflect.DeepEqual(selected, gotAll) {
			t.Fatalf("journey 1 chunk %d changed more than the units list", i)
		}
		compactText.WriteString(gotCompact.Text)
		allText.WriteString(gotAll.Text)
		if gotCompact.Continuation == "" || gotCompact.Continuation == cursor {
			t.Fatalf("journey 1 chunk %d missing or repeated continuation", i)
		}
		cursor = gotCompact.Continuation
	}
	if allTotalBytes/compactTotalBytes < 10 || allTotalBytes/selectedTotalBytes < 10 {
		t.Fatalf("journey 1 expected at least 10x reduction: all=%d none=%d selected=%d", allTotalBytes, compactTotalBytes, selectedTotalBytes)
	}
	if compactText.String() != allText.String() {
		t.Fatalf("journey 1 concatenated text mismatch")
	}
	if compactTotalBytes >= 50000 || selectedTotalBytes >= 50000 {
		t.Fatalf("journey 1 exceeded 50 KB across ten compact reads: none=%d selected=%d", compactTotalBytes, selectedTotalBytes)
	}

	// A full manifest is an optional, separate cost even on the first read.
	unitsRes, unitsEnv := call(t, s, "content_units", map[string]any{"catalog": lib, "root": lib, "asset": asset})
	if unitsRes.IsError {
		t.Fatalf("content_units failed: %v", unitsEnv["error"])
	}

	// Journey 2: content_locate + evidence-backed content_read with units="selected".
	locRes, locEnv := call(t, s, "content_locate", map[string]any{"catalog": lib, "root": lib, "asset": asset, "text": "rareterm"})
	if locRes.IsError {
		t.Fatalf("journey 2 locate failed: %v", locEnv["error"])
	}
	if locBytes := textContentBytes(t, locRes); locBytes > 50000 {
		t.Fatalf("journey 2 locate exceeded 50k limit: %d", locBytes)
	}
	var locData content.Result
	bLoc, _ := json.Marshal(locEnv["data"])
	_ = json.Unmarshal(bLoc, &locData)
	if len(locData.Matches) == 0 {
		t.Fatal("journey 2 locate found zero matches")
	}
	evRes, evEnv := call(t, s, "content_read", map[string]any{
		"catalog":  lib,
		"root":     lib,
		"asset":    asset,
		"cursor":   locData.Matches[0].Cursor,
		"units":    "selected",
		"evidence": true,
	})
	if evRes.IsError {
		t.Fatalf("journey 2 evidence read failed: %v", evEnv["error"])
	}
	if evBytes := textContentBytes(t, evRes); evBytes >= 16384 {
		t.Fatalf("journey 2 evidence read exceeded 16 KiB budget: %d", evBytes)
	}

	// Journey 3: content_search + content_read on hit cursor with units="selected".
	searchRes, searchEnv := call(t, s, "content_search", map[string]any{"library": lib, "query": "rareterm"})
	if searchRes.IsError {
		t.Fatalf("journey 3 search failed: %v", searchEnv["error"])
	}
	if searchBytes := textContentBytes(t, searchRes); searchBytes > 50000 {
		t.Fatalf("journey 3 search exceeded 50k limit: %d", searchBytes)
	}
	var searchData app.PassageResult
	bSearch, _ := json.Marshal(searchEnv["data"])
	_ = json.Unmarshal(bSearch, &searchData)
	if len(searchData.Hits) == 0 {
		t.Fatal("journey 3 search found zero hits")
	}
	hitRes, hitEnv := call(t, s, "content_read", map[string]any{
		"catalog": lib,
		"root":    lib,
		"asset":   asset,
		"cursor":  searchData.Hits[0].Cursor,
		"units":   "selected",
	})
	if hitRes.IsError {
		t.Fatalf("journey 3 hit read failed: %v", hitEnv["error"])
	}
	if hitBytes := textContentBytes(t, hitRes); hitBytes >= 16384 {
		t.Fatalf("journey 3 hit read exceeded 16 KiB budget: %d", hitBytes)
	}

	t.Logf("JOURNEY BUDGETS (400-unit EPUB): optional_content_units=%d journey1_10reads_all=%d journey1_10reads_none=%d journey1_10reads_selected=%d journey2_evidence=%d journey3_hit=%d",
		textContentBytes(t, unitsRes), allTotalBytes, compactTotalBytes, selectedTotalBytes, textContentBytes(t, evRes), textContentBytes(t, hitRes))
}

func TestMCPExtendedCompactListAndSearchBudgets(t *testing.T) {
	ctx := context.Background()
	lib, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := library.Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}
	// Populate a multi-holding library including 400-unit EPUB, 500-page PDF, and 12 distinct EPUB holdings.
	_ = importChaptersEPUBForMCP(t, lib, 400, 300)
	_ = importPagesPDFForMCP(t, lib, 500)
	for i := 0; i < 12; i++ {
		_ = importChaptersEPUBForMCP(t, lib, 15+i, 120)
	}
	s := connect(t, app.Service{Scanner: noScanner{t}}, Options{Scopes: []string{lib}, Version: "test"})

	// 1. library_list pagination budget check across page sizes.
	listRes, listEnv := call(t, s, "library_list", map[string]any{"catalog": lib, "limit": 10, "offset": 0})
	if listRes.IsError {
		t.Fatalf("library_list failed: %+v", listEnv["error"])
	}
	listBytes := textContentBytes(t, listRes)
	if listBytes >= 50000 {
		t.Fatalf("library_list page exceeded 50k TextContent budget: %d", listBytes)
	}
	var listPage1Data, listPage2Data library.ManagedPage
	bP1, _ := json.Marshal(listEnv["data"])
	_ = json.Unmarshal(bP1, &listPage1Data)
	if listPage1Data.Total != 14 || len(listPage1Data.Holdings) != 10 {
		t.Fatalf("library_list page 1 unexpected counts: total=%d holdings=%d", listPage1Data.Total, len(listPage1Data.Holdings))
	}
	listPage2, listEnv2 := call(t, s, "library_list", map[string]any{"catalog": lib, "limit": 10, "offset": 10})
	if listPage2.IsError {
		t.Fatalf("library_list page 2 failed: %+v", listEnv2["error"])
	}
	listPage2Bytes := textContentBytes(t, listPage2)
	if listPage2Bytes >= 50000 {
		t.Fatalf("library_list page 2 exceeded 50k budget: %d", listPage2Bytes)
	}
	bP2, _ := json.Marshal(listEnv2["data"])
	_ = json.Unmarshal(bP2, &listPage2Data)
	if len(listPage2Data.Holdings) != 4 {
		t.Fatalf("library_list page 2 unexpected holdings count: %d", len(listPage2Data.Holdings))
	}

	// 2. content_search across mixed 400-unit EPUB + 500-page PDF library + compact selected read.
	searchRes, searchEnv := call(t, s, "content_search", map[string]any{"library": lib, "query": "synthetic", "limit": 10})
	if searchRes.IsError {
		t.Fatalf("content_search failed: %+v", searchEnv["error"])
	}
	searchBytes := textContentBytes(t, searchRes)
	if searchBytes >= 50000 {
		t.Fatalf("content_search exceeded 50k budget: %d", searchBytes)
	}
	var searchData app.PassageResult
	bSearch, _ := json.Marshal(searchEnv["data"])
	_ = json.Unmarshal(bSearch, &searchData)
	if len(searchData.Hits) == 0 {
		t.Fatal("content_search returned zero hits")
	}
	readRes, readEnv := call(t, s, "content_read", map[string]any{
		"catalog": lib,
		"root":    lib,
		"asset":   searchData.Hits[0].AssetID,
		"cursor":  searchData.Hits[0].Cursor,
		"units":   "selected",
	})
	if readRes.IsError {
		t.Fatalf("content_read from search hit failed: %+v", readEnv["error"])
	}
	readBytes := textContentBytes(t, readRes)
	if readBytes >= 16384 {
		t.Fatalf("compact hit read exceeded 16 KiB budget: %d", readBytes)
	}

	t.Logf("EXTENDED BUDGETS: library_list_p1=%d library_list_p2=%d content_search_mixed=%d hit_selected_read=%d",
		listBytes, listPage2Bytes, searchBytes, readBytes)
}

func TestCompactNavigationMCP(t *testing.T) {
	lib, _ := managedLibrary(t)
	path := repeatedHeadingsMCPEPUB(t, t.TempDir(), "nav.epub", "Repeated", "en", "9780000000001", "First.", "Second section with a continuation.")
	service := app.Service{Scanner: noScanner{t}}
	book, err := service.Import(t.Context(), library.ImportRequest{Library: lib, Source: path, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	session := connect(t, service, Options{Scopes: []string{lib}})
	args := map[string]any{"catalog": lib, "root": lib, "asset": book.AssetID, "representation": "epub-nav/1", "unit": 1, "max_bytes": 8}
	read := func(want int) map[string]any {
		t.Helper()
		res, env := call(t, session, "content_read", args)
		data, ok := env["data"].(map[string]any)
		units, _ := data["units"].([]any)
		if res.IsError || !ok || len(units) != want || data["text"] == nil || data["continuation"] == nil {
			t.Fatalf("expected navigation passage and %d units, got %v", want, env)
		}
		delete(data, "units")
		return data
	}
	full := read(2)
	args["units"] = "selected"
	if !reflect.DeepEqual(read(1), full) {
		t.Fatal("selected changed navigation result beyond units")
	}
	delete(args, "units")
	args["include_units"] = false
	if !reflect.DeepEqual(read(0), full) {
		t.Fatal("include_units=false changed navigation result beyond units")
	}
	args["evidence"] = true
	if read(2)["evidence"] == nil {
		t.Fatal("missing navigation evidence")
	}
}
