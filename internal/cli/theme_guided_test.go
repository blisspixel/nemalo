package cli

import (
	"bytes"
	"context"
	"io"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/tui"
)

func TestCLIThemeAndGuidedFlags(t *testing.T) {
	dir := t.TempDir()
	paths := func() (config.Paths, error) {
		return config.Paths{Config: filepath.Join(dir, "missing.json"), State: filepath.Join(dir, "state"), Cache: filepath.Join(dir, "cache")}, nil
	}
	savedTTY := stdinTerminal
	savedRead := readTerminal
	t.Cleanup(func() {
		stdinTerminal = savedTTY
		readTerminal = savedRead
	})
	stdinTerminal = func() bool { return true }

	var gotTUI TerminalOptions
	var out, errOut bytes.Buffer
	code := Execute(context.Background(), []string{"tui", "--theme", "light"}, &out, &errOut, app.New(), func(string) string { return "" }, paths, func(_ context.Context, _ app.Service, o TerminalOptions) error {
		gotTUI = o
		return nil
	})
	if code != 0 || gotTUI.Theme != "light" {
		t.Fatalf("tui --theme light: code=%d theme=%q err=%q", code, gotTUI.Theme, errOut.String())
	}

	// NEMALO_THEME env flows through and --theme overrides it.
	out.Reset()
	errOut.Reset()
	code = Execute(context.Background(), []string{"tui"}, &out, &errOut, app.New(), func(k string) string {
		if k == "NEMALO_THEME" {
			return "dark"
		}
		return ""
	}, paths, func(_ context.Context, _ app.Service, o TerminalOptions) error {
		gotTUI = o
		return nil
	})
	if code != 0 || gotTUI.Theme != "dark" {
		t.Fatalf("tui NEMALO_THEME=dark: code=%d theme=%q err=%q", code, gotTUI.Theme, errOut.String())
	}

	// Invalid theme fails cleanly with exit code 2.
	out.Reset()
	errOut.Reset()
	code = Execute(context.Background(), []string{"tui", "--theme", "neon"}, &out, &errOut, app.New(), func(string) string { return "" }, paths, func(context.Context, app.Service, TerminalOptions) error {
		return nil
	})
	if code != 2 || !strings.Contains(errOut.String(), "theme must be system, light, or dark") {
		t.Fatalf("tui --theme neon: code=%d err=%q", code, errOut.String())
	}

	// read --guided --theme dark passes through cleanly.
	var gotRead tui.ReadOptions
	readTerminal = func(_ context.Context, _ app.Service, _ io.Writer, o tui.ReadOptions) (*tui.Closed, error) {
		gotRead = o
		return nil, nil
	}
	asset := "sha256:" + strings.Repeat("a", 64)
	out.Reset()
	errOut.Reset()
	code = Execute(context.Background(), []string{"read", "catalog.json", "--root", "books", "--asset", asset, "--guided", "--rate", "270", "--theme", "dark"}, &out, &errOut, app.New(), func(string) string { return "" }, paths, func(context.Context, app.Service, TerminalOptions) error {
		return nil
	})
	if code != 0 || !gotRead.Guided || gotRead.Speed || gotRead.Rate != 270 || gotRead.Theme != "dark" {
		t.Fatalf("read --guided --theme dark: code=%d got=%+v err=%q", code, gotRead, errOut.String())
	}

	// --speed, --guided, and --speak are mutually exclusive (exit code 2).
	for _, pair := range [][]string{{"--speed", "--guided"}, {"--speed", "--speak"}, {"--guided", "--speak"}} {
		out.Reset()
		errOut.Reset()
		args := append([]string{"read", "catalog.json", "--root", "books", "--asset", asset}, pair...)
		code = Execute(context.Background(), args, &out, &errOut, app.New(), func(string) string { return "" }, paths, func(context.Context, app.Service, TerminalOptions) error {
			return nil
		})
		if code != 2 || !strings.Contains(errOut.String(), "use at most one of --speed, --guided, or --speak") {
			t.Fatalf("read %v: code=%d err=%q", pair, code, errOut.String())
		}
	}

	// read --speak --rate 240 passes Speak: true cleanly.
	out.Reset()
	errOut.Reset()
	code = Execute(context.Background(), []string{"read", "catalog.json", "--root", "books", "--asset", asset, "--speak", "--rate", "240"}, &out, &errOut, app.New(), func(string) string { return "" }, paths, func(context.Context, app.Service, TerminalOptions) error {
		return nil
	})
	if code != 0 || !gotRead.Speak || gotRead.Speed || gotRead.Guided || gotRead.Rate != 240 {
		t.Fatalf("read --speak: code=%d got=%+v err=%q", code, gotRead, errOut.String())
	}
}
