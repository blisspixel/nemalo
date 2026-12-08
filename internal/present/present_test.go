package present

import (
	"runtime"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/acquisition"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/inventory"
)

func TestSearchEscapesTerminalControls(t *testing.T) {
	page := discovery.Page{Total: 1, Results: []discovery.Result{{Title: "Title\x1b[31m", ID: "openlibrary:OL1W", Authors: []string{"Name\x00"}, LandingPage: "https://openlibrary.org/works/OL1W"}}}
	text := Search(page)
	if strings.ContainsAny(text, "\x1b\x00") || !strings.Contains(text, "download availability is not resolved") {
		t.Fatal(text)
	}
	if !strings.Contains(Search(discovery.Page{}), "No results") {
		t.Fatal("empty results hidden")
	}
}

func TestInventoryFindings(t *testing.T) {
	text := Inventory(inventory.Report{Root: "/books", Entries: []inventory.Entry{{Path: "bad\x1b.epub", Kind: "ebook_candidate", SHA256: "abc", Finding: "limited\x00"}}})
	if strings.ContainsAny(text, "\x1b\x00") || !strings.Contains(text, "not scanned") || !strings.Contains(text, "SHA-256: abc") {
		t.Fatal(text)
	}
}

func TestSearchShowsOpenAlexClaims(t *testing.T) {
	page := discovery.Page{Source: "openalex", Query: "graphene", Order: discovery.OrderRelevance, Total: 2, Results: []discovery.Result{
		{ID: "openalex:W1", Title: "Graphene sensors", DOI: "10.1234/abc", PMCID: "PMC123", Year: 2021, WorkType: "article", Retracted: true, LandingPage: "https://openalex.org/W1"},
		{ID: "openalex:W2", Title: "Plain"},
	}}
	out := Search(page)
	for _, want := range []string{"OpenAlex search for graphene", "   Catalog: article, 2021\n", "   Retracted: stated by the provider\n", "   DOI: 10.1234/abc\n", "   PMCID: PMC123 (evaluate pmc:PMC123)\n"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in\n%s", want, out)
		}
	}
	if strings.Count(out, "Retracted:") != 1 || strings.Count(out, "DOI:") != 1 || strings.Count(out, "Catalog:") != 1 {
		t.Fatal(out)
	}
}

func TestEvaluationShowsOpenAlexLocations(t *testing.T) {
	e := discovery.Evaluation{Complete: true, ID: "doi:10.1234/abc", Source: "openalex", Title: []string{"Graphene sensors"}, Access: "discovery_only", Files: []discovery.OfferedFile{},
		OpenAccess: &discovery.OpenAccess{Open: true, Status: "green", Count: 3, Locations: []discovery.OpenLocation{
			{Open: false, LandingPage: "https://example.org/a\x1b[2J"},
			{Open: true, Source: "PubMed Central", SourceType: "repository", LandingPage: "https://www.ncbi.nlm.nih.gov/pmc/articles/123", License: "cc-by", Version: "publishedVersion", Identifier: "pmc:PMC123"},
			{Open: true, Source: "arXiv", PDFURL: "https://arxiv.org/pdf/1706.03762v5", Identifier: "arxiv:1706.03762v5"},
		}}}
	out := Evaluation(e)
	for _, want := range []string{"Open access (stated by OpenAlex): open, green; 3 location(s) listed, 3 declared\n", "Location 1. unnamed source (not open)\n", `   Page: https://example.org/a\u001b[2J` + "\n",
		"Location 2. PubMed Central (open, repository)\n", "   License: cc-by\n", "   Version: publishedVersion\n", "   Evaluate: nemalo evaluate pmc:PMC123\n", "   PDF: https://arxiv.org/pdf/1706.03762v5\n"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in\n%s", want, out)
		}
	}
	if next := NextAfterEvaluation(e, nil); next != "Next: nemalo evaluate pmc:PMC123\n" {
		t.Fatalf("next %q", next)
	}
	e.OpenAccess.Locations = e.OpenAccess.Locations[:1]
	if next := NextAfterEvaluation(e, nil); next != "" {
		t.Fatalf("next without an identifier %q", next)
	}
}

func TestSearchShowsCatalogTypeAndIssued(t *testing.T) {
	page := discovery.Page{Source: "gutenberg", Query: "pride", Order: discovery.OrderRelevance, Total: 2, Results: []discovery.Result{
		{ID: "gutenberg:1342", Title: "Pride and Prejudice", MediaType: "Text", Issued: "1998-06-01"},
		{ID: "gutenberg:20687", Title: "Pride and Prejudice", MediaType: "Sound\x1b[2J"},
		{ID: "archive:x", Title: "Other"},
	}}
	out := Search(page)
	if !strings.Contains(out, "   Catalog: Text, issued 1998-06-01\n") || !strings.Contains(out, `   Catalog: Sound\u001b[2J`+"\n") || strings.Count(out, "Catalog:") != 2 {
		t.Fatal(out)
	}
	if CatalogClaim(discovery.Result{Issued: "2007-02-03"}) != "issued 2007-02-03" || CatalogClaim(discovery.Result{}) != "" {
		t.Fatal("claim forms")
	}
}

func TestMultiSearchShowsEverySourceSeparately(t *testing.T) {
	page := discovery.Page{Source: "openlibrary", Query: "q", Order: discovery.OrderRelevance, Total: 1, Results: []discovery.Result{{Title: "Found", ID: "openlibrary:OL1W"}}}
	out := MultiSearch(app.MultiPage{Query: "q\x1b", Limit: 5, Sources: []app.SourcePage{
		{Source: "openlibrary", Status: "complete", Page: &page},
		{Source: "archive", Status: "failed", Detail: "timeout\x00"},
		{Source: "gutenberg", Status: "not_configured", Detail: "no local Gutenberg catalog"},
	}})
	for _, want := range []string{"not ranked against each other", "1. Found", "Internet Archive: search failed: timeout", "Project Gutenberg: not configured"} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in\n%s", want, out)
		}
	}
	if strings.ContainsAny(out, "\x1b\x00") {
		t.Fatal("control bytes reached the terminal")
	}
}

func TestShellArgAndContentTerminalEscapingHardening(t *testing.T) {
	// Control bytes after a quote/backslash must still be rejected by ShellArg.
	for _, unsafe := range []string{"foo'\x1b[31m", `bar\"` + "\n" + "evil", "bad\tvalue", "bad\rvalue"} {
		if got, ok := ShellArg(unsafe); ok {
			t.Fatalf("ShellArg accepted unsafe %q -> %q", unsafe, got)
		}
	}
	// PowerShell curly single-quote delimiters must be rejected on Windows.
	if runtime.GOOS == "windows" {
		if got, ok := ShellArg("a\u2019;whoami"); ok {
			t.Fatalf("Windows ShellArg accepted Unicode quote delimiter: %q", got)
		}
	}
	// Untrusted cursors, continuations, and page references must be terminal-escaped.
	res := content.Result{
		Status:       "matches_found",
		AssetID:      "sha256:abcd",
		Continuation: "tok\x1b[31m",
		Matches: []content.Match{
			{Unit: 0, Start: 0, End: 5, Cursor: "cur\x1b[2J"},
		},
	}
	rendered := ContentCommandFor(res, "", "")
	if strings.ContainsAny(rendered, "\x1b\x00") {
		t.Fatalf("control bytes leaked into ContentCommandFor:\n%s", rendered)
	}
	// Windows PowerShell must quote @ splatting, --% stop-parsing, and , array splitting.
	if runtime.GOOS == "windows" {
		for _, special := range []string{"@args", "--%", `C:\a,C:\b`} {
			got, ok := ShellArg(special)
			if !ok || !strings.HasPrefix(got, "'") || !strings.HasSuffix(got, "'") {
				t.Fatalf("Windows ShellArg did not quote %q: got=%q ok=%v", special, got, ok)
			}
		}
	}
	// PassagesFor preserves active filters in the continuation command.
	pRes := app.PassageResult{
		Status: "matches_found", Query: "whale", Library: "/lib", Continuation: "tok123",
	}
	pReq := app.PassageRequest{Library: "/lib", Query: "whale", Format: "epub", Status: "checked", Language: "en"}
	pOut := PassagesFor(pRes, pReq)
	if !strings.Contains(pOut, "--format epub") || !strings.Contains(pOut, "--status checked") || !strings.Contains(pOut, "--language en") || !strings.Contains(pOut, "--cursor tok123") {
		t.Fatalf("PassagesFor dropped filters in continuation:\n%s", pOut)
	}
	// RecordingFor substitutes configured library into Next: ingest command.
	recOut := RecordingFor(acquisition.RecordingResult{Status: "complete", Complete: true, Output: "/intake/rec"}, "/my/lib")
	if !strings.Contains(recOut, "Next: nemalo library ingest /my/lib /intake/rec --apply") {
		t.Fatalf("RecordingFor did not substitute library:\n%s", recOut)
	}
}
