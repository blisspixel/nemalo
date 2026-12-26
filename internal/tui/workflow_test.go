package tui

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/inventory"
	"github.com/charmbracelet/colorprofile"
)

type pagedCatalog struct{ offsets *[]int }

func (p pagedCatalog) Search(_ context.Context, query string, _, offset int) (discovery.Page, error) {
	*p.offsets = append(*p.offsets, offset)
	return discovery.Page{Source: "openlibrary", Query: query, Offset: offset, Total: 25, Results: []discovery.Result{{Title: fmt.Sprintf("Page at %d", offset)}}}, nil
}

func TestNavigationPreservesScopedDraftsAndResults(t *testing.T) {
	m := newModel(context.Background(), app.Service{})
	m.input.SetValue("Dante")
	m.status = "Previous search"
	m.setReport("Search evidence")
	m.Update(tea.KeyPressMsg{Code: '6', Mod: tea.ModAlt})
	if m.mode != "holdings" || m.input.Value() != "" || strings.Contains(m.viewport.GetContent(), "Search evidence") {
		t.Fatal("search leaked into holdings")
	}
	m.input.SetValue("catalog.json")
	m.secondary.SetValue("Italian")
	m.Update(tea.KeyPressMsg{Code: tea.KeyTab, Mod: tea.ModShift})
	if m.mode != "evaluate" {
		t.Fatal("reverse navigation ignored")
	}
	m.Update(tea.KeyPressMsg{Code: '1', Mod: tea.ModAlt})
	if m.input.Value() != "Dante" || m.status != "Previous search" || m.viewport.GetContent() != "Search evidence" {
		t.Fatal("search draft lost")
	}
	m.switchMode("holdings")
	if m.input.Value() != "catalog.json" || m.secondary.Value() != "Italian" {
		t.Fatal("library fields lost")
	}
	m.seedLibraryForms("new.json", "new-root")
	if m.drafts["holdings"].input != "catalog.json" {
		t.Fatal("active draft unexpectedly replaced")
	}
	m.switchMode("search")
	m.seedLibraryForms("other.json", "other-root")
	if m.drafts["holdings"].input != "catalog.json" || m.drafts["audit"].input != "new.json" {
		t.Fatal("existing library context overwritten")
	}
	m.busy = true
	m.Update(tea.KeyPressMsg{Code: '8', Mod: tea.ModAlt})
	if m.mode != "search" {
		t.Fatal("busy shortcut switched operations")
	}
}

func TestSearchPagingAndEditedInputGuard(t *testing.T) {
	offsets := []int{}
	m := newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{"openlibrary": pagedCatalog{&offsets}}})
	m.input.SetValue("Dante")
	m.Update(m.start(true)())
	for _, expected := range []int{10, 20} {
		_, cmd := m.Update(tea.KeyPressMsg{Code: tea.KeyRight, Mod: tea.ModCtrl})
		if cmd == nil {
			t.Fatal("next page unavailable")
		}
		m.Update(cmd())
		if m.offset != expected {
			t.Fatal("wrong search offset", m.offset)
		}
	}
	if m.turnPage(true) != nil {
		t.Fatal("advanced past last page")
	}
	m.Update(m.turnPage(false)())
	if m.offset != 10 {
		t.Fatal("previous page ignored")
	}
	m.Update(result{id: m.id, data: discovery.Page{}, err: fmt.Errorf("temporary source failure")})
	if m.total != 25 || m.offset != 10 {
		t.Fatal("failed page erased navigation context")
	}
	m.input.SetValue("changed")
	if m.turnPage(true) != nil || !strings.Contains(m.status, "Inputs changed") {
		t.Fatal("paging submitted edited query")
	}
	m.Update(m.start(true)())
	if m.offset != 0 || len(offsets) != 5 {
		t.Fatal("new query retained old offset", offsets)
	}
	m.Update(key(tea.KeyF2))
	if m.total != 0 || m.viewport.GetContent() != "" {
		t.Fatal("old provider results retained")
	}
	m.busy = true
	if m.turnPage(true) != nil {
		t.Fatal("busy paging dispatched")
	}
}

func TestHoldingsPaginationAndBudget(t *testing.T) {
	root := t.TempDir()
	for i := range 51 {
		if err := os.WriteFile(filepath.Join(root, fmt.Sprintf("%02d.txt", i)), []byte(fmt.Sprint(i)), 0600); err != nil {
			t.Fatal(err)
		}
	}
	catalogFile := filepath.Join(t.TempDir(), "catalog.json")
	service := app.New()
	if _, err := service.Snapshot(context.Background(), root, catalogFile, inventory.Defaults(), false); err != nil {
		t.Fatal(err)
	}
	m := newModel(context.Background(), service)
	m.format = "all"
	m.switchMode("holdings")
	m.input.SetValue(catalogFile)
	m.Update(m.start(true)())
	m.Update(m.turnPage(true)())
	if m.offset != 50 || m.total != 51 || !strings.Contains(m.viewport.GetContent(), "from offset 50") {
		t.Fatal("last holdings asset inaccessible")
	}
	if m.turnPage(true) != nil {
		t.Fatal("past last holdings page")
	}
	m.Update(m.turnPage(false)())
	if m.offset != 0 {
		t.Fatal("holdings previous page ignored")
	}
	m.switchMode("inspect")
	m.Update(key(tea.KeyF3))
	if !m.largeBudget {
		t.Fatal("larger budget unavailable")
	}
	if !strings.Contains(m.contextLine(), "5 GiB") {
		t.Fatal("budget not disclosed")
	}
	m.input.SetValue(root)
	m.Update(m.start(true)())
	m.Update(key(tea.KeyF3))
	if m.largeBudget {
		t.Fatal("budget not restored")
	}
	m.switchMode("check")
	m.Update(key(tea.KeyF3))
	if m.largeBudget {
		t.Fatal("irrelevant budget shortcut changed policy")
	}
	m.switchMode("holdings")
	m.format = "epub"
	m.total = 10
	m.setReport("old EPUB results")
	m.Update(key(tea.KeyF4))
	if m.format != "pdf" || m.total != 0 || m.viewport.GetContent() != "" {
		t.Fatal("format switch retained stale results")
	}
	m.busy = true
	m.Update(key(tea.KeyF4))
	if m.format != "pdf" {
		t.Fatal("format changed during operation")
	}
	m.busy = false
	for _, expected := range []string{"mp3", "m4b", "m4a", "all", "epub"} {
		m.Update(key(tea.KeyF4))
		if m.format != expected {
			t.Fatal("format cycling incomplete")
		}
	}
}

func TestResponsiveFramesAndLongErrors(t *testing.T) {
	m := newModel(context.Background(), app.Service{})
	for _, size := range [][2]int{{40, 20}, {80, 24}, {110, 34}, {160, 45}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		for _, name := range modes {
			m.switchMode(name)
			view := m.View().Content
			if lipgloss.Height(view) > size[1] || lipgloss.Width(view) > size[0] {
				t.Fatalf("%s overflows %dx%d: %dx%d", name, size[0], size[1], lipgloss.Width(view), lipgloss.Height(view))
			}
		}
	}
	m.Update(tea.WindowSizeMsg{Width: 80, Height: 24})
	err := fmt.Errorf("unavailable %s", strings.Repeat("detail ", 200))
	m.Update(result{id: m.id, data: discovery.Page{}, err: err})
	if lipgloss.Height(m.View().Content) > 24 || !strings.Contains(m.report, strings.TrimSpace(err.Error())) {
		t.Fatal("long error breaks layout or loses evidence")
	}
	for _, size := range [][2]int{{1, 1}, {30, 8}} {
		m.Update(tea.WindowSizeMsg{Width: size[0], Height: size[1]})
		if lipgloss.Height(m.View().Content) > size[1] || lipgloss.Width(m.View().Content) > size[0] {
			t.Fatal("small terminal overflow")
		}
	}
}

func TestColorPreferencesAndBusyInput(t *testing.T) {
	t.Setenv("TERM", "xterm-256color")
	t.Setenv("NO_COLOR", "")
	m := newModel(context.Background(), app.Service{})
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	if !m.color || !strings.Contains(m.View().Content, "\x1b[") {
		t.Fatal("capable terminal has no styles")
	}
	// Roles are the terminal's own ANSI colours, never fixed truecolor values
	// that assume a background (issue 32).
	if strings.Contains(m.View().Content, "38;2;") {
		t.Fatal("truecolor foreground emitted")
	}
	for r, want := range map[role]string{accent: "34", success: "32", warning: "33", danger: "31", muted: "2"} {
		if got := m.paint("x", r, false); !strings.Contains(got, "\x1b["+want+"m") || strings.Contains(got, "38;2;") {
			t.Fatalf("role %d painted %q, want ANSI %s", r, got, want)
		}
	}
	t.Setenv("NO_COLOR", "1")
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.TrueColor})
	if m.color || strings.Contains(m.paint("plain", accent, true), "\x1b") {
		t.Fatal("NO_COLOR ignored")
	}
	t.Setenv("NO_COLOR", "")
	t.Setenv("TERM", "dumb")
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.ANSI})
	if m.color {
		t.Fatal("dumb terminal styled")
	}
	t.Setenv("TERM", "xterm-256color")
	m.Update(tea.ColorProfileMsg{Profile: colorprofile.NoTTY})
	if m.color {
		t.Fatal("nonterminal styled")
	}
	m.input.SetValue("original")
	m.busy = true
	m.Update(tea.KeyPressMsg{Text: "x", Code: 'x'})
	if m.input.Value() != "original" {
		t.Fatal("running operation's input changed")
	}
}

type orderedCatalog struct{ orders *[]string }

func (o orderedCatalog) Search(_ context.Context, q string, _, _ int) (discovery.Page, error) {
	*o.orders = append(*o.orders, "relevance")
	return discovery.Page{Query: q, Order: "relevance", Results: []discovery.Result{}}, nil
}

func (o orderedCatalog) SearchOrdered(_ context.Context, q, order string, _, _ int) (discovery.Page, error) {
	*o.orders = append(*o.orders, order)
	return discovery.Page{Query: q, Order: order, Results: []discovery.Result{}}, nil
}

func TestSearchOrderToggleIsArchiveOnly(t *testing.T) {
	var orders []string
	m := newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{"archive": orderedCatalog{&orders}, "openlibrary": orderedCatalog{&orders}}})
	m.switchMode("search")
	m.Update(key(tea.KeyF3))
	if m.searchOrder() != "relevance" {
		t.Fatal("Open Library offered another order")
	}
	m.Update(key(tea.KeyF2))
	m.Update(key(tea.KeyF3))
	if m.searchOrder() != "downloads" || !strings.Contains(m.status, "downloads") || !strings.Contains(m.View().Content, "order downloads") {
		t.Fatal("order toggle", m.status)
	}
	m.input.SetValue("librivox frankenstein")
	_, cmd := m.Update(key(tea.KeyEnter))
	m.Update(cmd())
	m.Update(key(tea.KeyF3))
	m.Update(key(tea.KeyF3))
	if m.searchOrder() != "relevance" {
		t.Fatal("order did not cycle back to relevance", m.searchOrder())
	}
	m.Update(key(tea.KeyF3))
	m.Update(key(tea.KeyF2))
	if m.searchOrder() != "relevance" || len(orders) != 1 || orders[0] != "downloads" {
		t.Fatal("provider switch kept an Archive order, or a request used the wrong order", orders)
	}
}

type openAlexCatalog struct{}

func (openAlexCatalog) Search(_ context.Context, q string, _, _ int) (discovery.Page, error) {
	return discovery.Page{Source: "openalex", Query: q, Order: discovery.OrderRelevance, Total: 2, Results: []discovery.Result{
		{ID: "openalex:W1", Title: "Graphene sensors", Authors: []string{"A. Author"}, Languages: []string{"en"}, Access: "discovery_only", DOI: "10.1234/abc", PMCID: "PMC123", Year: 2021, WorkType: "article", Retracted: true, LandingPage: "https://openalex.org/W1"},
		{ID: "openalex:W2", Title: "No PMC copy", Authors: []string{}, Languages: []string{}, Access: "discovery_only"},
	}}, nil
}

func (openAlexCatalog) Evaluate(_ context.Context, id string) (discovery.Evaluation, error) {
	return discovery.Evaluation{Complete: true, ID: id, Source: "openalex", Title: []string{"Graphene sensors"}, Access: "discovery_only", Restrictions: map[string]string{}, Files: []discovery.OfferedFile{},
		OpenAccess: &discovery.OpenAccess{Open: true, Status: "green", Count: 2, Locations: []discovery.OpenLocation{
			{Open: true, Source: "A journal", SourceType: "journal", LandingPage: "https://doi.org/10.1234/abc", License: "cc-by", Version: "publishedVersion"},
			{Open: true, Source: "PubMed Central", SourceType: "repository", LandingPage: "https://www.ncbi.nlm.nih.gov/pmc/articles/123", Version: "acceptedVersion", Identifier: "pmc:PMC123"},
		}}}, nil
}

// OpenAlex is the fourth provider, before LibriVox and Europe PMC. Its works
// show their stated claims. e
// evaluates the work, which lists its stated locations, and only a location
// stating a pmc: or arxiv: identifier can be prepared as the next evaluation.
func TestOpenAlexSearchInTheTUI(t *testing.T) {
	m := newModel(context.Background(), app.Service{Providers: map[string]app.Searcher{"openalex": openAlexCatalog{}}})
	m.switchMode("search")
	m.Update(tea.WindowSizeMsg{Width: 120, Height: 40})
	for range 3 {
		m.Update(key(tea.KeyF2))
	}
	if m.source != "openalex" || !strings.Contains(m.View().Content, "OpenAlex works") {
		t.Fatalf("provider %q", m.source)
	}
	m.input.SetValue("graphene")
	_, cmd := m.Update(key(tea.KeyEnter))
	m.Update(cmd())
	m.Update(key(tea.KeyF6))
	m.Update(key(tea.KeyEnter))
	detail := m.preview.GetContent()
	for _, want := range []string{"stated retracted", "10.1234/abc", "PMC123", "e prepares this work's open access locations", "no file, rights or edition is resolved"} {
		if !strings.Contains(detail, want) {
			t.Fatalf("missing %q in\n%s", want, detail)
		}
	}
	m.Update(key(tea.KeyEnter))
	m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	if m.mode != "evaluate" || m.input.Value() != "openalex:W1" || !strings.Contains(m.status, "stated locations") {
		t.Fatalf("e prepared %q in %s", m.input.Value(), m.mode)
	}
	_, cmd = m.Update(key(tea.KeyEnter))
	if cmd == nil {
		t.Fatal("Enter did not request the work")
	}
	m.Update(cmd())
	if len(m.entries) != 2 || !strings.Contains(m.status, "2 locations stated by OpenAlex") {
		t.Fatalf("entries %d, status %q", len(m.entries), m.status)
	}
	m.Update(key(tea.KeyF6))
	m.Update(key(tea.KeyEnter))
	if detail := m.preview.GetContent(); !strings.Contains(detail, "Nemalo opens none of these URLs") || !strings.Contains(detail, "no pmc:, arxiv:, or oapen: identifier") {
		t.Fatalf("first location detail\n%s", detail)
	}
	m.Update(key(tea.KeyEnter))
	for _, c := range registry {
		if c.key == "e" && slices.Contains(c.steps, "evaluate") && c.when(m) == "" {
			t.Fatal("e offered for a location without an identifier")
		}
	}
	// d never treats an OpenAlex work as a file selection.
	m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	if !strings.Contains(m.status, "discovery only") {
		t.Fatalf("d status %q", m.status)
	}
	m.Update(key(tea.KeyDown))
	m.Update(tea.KeyPressMsg{Code: 'e', Text: "e"})
	if m.mode != "evaluate" || m.input.Value() != "pmc:PMC123" || !strings.Contains(m.status, "stated identifier") {
		t.Fatalf("e prepared %q in %s", m.input.Value(), m.mode)
	}
	m.switchMode("search")
	m.Update(key(tea.KeyF2))
	if m.source != "librivox" {
		t.Fatalf("provider cycle did not continue to LibriVox: %q", m.source)
	}
	m.Update(key(tea.KeyF2))
	if m.source != "europepmc" {
		t.Fatalf("provider cycle did not continue to Europe PMC: %q", m.source)
	}
	m.Update(key(tea.KeyF2))
	if m.source != "openlibrary" {
		t.Fatalf("provider cycle did not return to Open Library: %q", m.source)
	}
}
