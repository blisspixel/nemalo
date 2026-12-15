# Nemalo for Linux (GTK4 / libadwaita)

Native Linux desktop shell for Nemalo written in C17 with GTK4, libadwaita,
GLib/GIO, Pango, and JSON-GLib. Built with a plain `Makefile` and `pkg-config`.
Zero web views (no WebKitGTK), zero browser wrappers, and zero Python build or
runtime dependencies.

## Architecture

- `src/rpc_client.c`: newline-delimited local stdio JSON-RPC 2.0 client over
  `GSubprocess` pipes (`nemalo rpc --transport stdio`), offline by default with
  clean EOF exit.
- `src/reader_state.c`: paused reader pacing state machine shared by the GTK4
  UI and headless C tests (4-word unpause ramp-up, 10/25 WPM adjustments,
  honest >350 WPM skimming notice, sentence navigation).
- `src/theme.c`: WCAG-verified selective-color Light / Dark / System palette
  resolver and GTK4 CSS builder synchronized with `AdwStyleManager`.
- `src/window.c` and `src/main.c`: native GTK4 + libadwaita desktop shell
  (`AdwNavigationSplitView`, `GtkFileDialog`, `GdkTexture` covers, Pango serif
  typography, Pages / Guided Highlight / ORP RSVP / offline Read Aloud via
  `spd-say` or `espeak-ng`, AT-SPI accessibility labels, and keyboard
  shortcuts).
- `tests/test_core.c`: headless GLib unit tests and live `nemalo rpc` stdio
  round-trip integration tests (activated when `NEMALO_TEST_BINARY` points to a
  compiled `nemalo` binary).

## Build and test

Install system development libraries (Ubuntu/Debian example):

```sh
sudo apt-get install -y build-essential pkg-config libgtk-4-dev libadwaita-1-dev libjson-glib-dev
```

Build the cgo-free Go core first from the repository root:

```sh
CGO_ENABLED=0 go build -trimpath -o bin/nemalo ./cmd/nemalo
```

Build and run unit plus live stdio JSON-RPC integration tests:

```sh
NEMALO_TEST_BINARY="$(pwd)/bin/nemalo" make -C apps/linux test
make -C apps/linux all
```

Place `nemalo` on `PATH` or set `NEMALO_CORE_BIN` before launching
`apps/linux/build/nemalo-gtk`.
