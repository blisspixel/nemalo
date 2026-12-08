package cli

import (
	"context"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestUnknownCommandAndActionSuggestions(t *testing.T) {
	var out, errOut strings.Builder
	paths := func() (config.Paths, error) { return config.Paths{Config: t.TempDir() + "/missing.json"}, nil }

	code := Execute(context.Background(), []string{"serch"}, &out, &errOut, app.Service{}, func(string) string { return "" }, paths, nil)
	if code != 2 || !strings.Contains(errOut.String(), `did you mean "search"`) {
		t.Fatalf("top-level suggestion: code=%d err=%q", code, errOut.String())
	}

	out.Reset()
	errOut.Reset()
	code = Execute(context.Background(), []string{"library", "stauts"}, &out, &errOut, app.Service{}, func(string) string { return "" }, paths, nil)
	if code != 2 || !strings.Contains(errOut.String(), `did you mean "status"`) {
		t.Fatalf("group action suggestion: code=%d err=%q", code, errOut.String())
	}

	// Distant gibberish gets no bogus suggestion.
	out.Reset()
	errOut.Reset()
	code = Execute(context.Background(), []string{"zzzzzzzz"}, &out, &errOut, app.Service{}, func(string) string { return "" }, paths, nil)
	if code != 2 || strings.Contains(errOut.String(), "did you mean") {
		t.Fatalf("gibberish should not suggest: code=%d err=%q", code, errOut.String())
	}

	// Help topics also suggest closest command/action on typos.
	out.Reset()
	errOut.Reset()
	code = Execute(context.Background(), []string{"help", "serch"}, &out, &errOut, app.Service{}, func(string) string { return "" }, paths, nil)
	if code != 2 || !strings.Contains(errOut.String(), `did you mean "search"`) {
		t.Fatalf("help top-level suggestion: code=%d err=%q", code, errOut.String())
	}
	out.Reset()
	errOut.Reset()
	code = Execute(context.Background(), []string{"help", "library", "stauts"}, &out, &errOut, app.Service{}, func(string) string { return "" }, paths, nil)
	if code != 2 || !strings.Contains(errOut.String(), `did you mean "library status"`) {
		t.Fatalf("help action suggestion: code=%d err=%q", code, errOut.String())
	}
}

func TestContentSearchAcceptsPositionalLibrary(t *testing.T) {
	ctx := context.Background()
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	bookPath := writeEPUBWithChapters(t, t.TempDir(), "positional.epub", []string{"<p>Positional library search works.</p>"})
	if _, err := library.Import(ctx, library.ImportRequest{Library: root, Source: bookPath, Apply: true}); err != nil {
		t.Fatal(err)
	}
	paths := func() (config.Paths, error) { return config.Paths{Config: t.TempDir() + "/missing.json"}, nil }
	var out, errOut strings.Builder
	code := Execute(ctx, []string{"content", "search", root, "--query", "Positional"}, &out, &errOut, app.Service{}, func(string) string { return "" }, paths, nil)
	if code != 0 || !strings.Contains(out.String(), "Positional") {
		t.Fatalf("positional content search failed: code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
}
