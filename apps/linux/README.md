# Nemalo for Linux (GTK4 / libadwaita)

Native Linux desktop shell for Nemalo written in C17 with GTK4, libadwaita,
GLib/GIO, Pango, and JSON-GLib. Built with a plain `Makefile` and `pkg-config`.
Zero web views (no WebKitGTK), zero browser wrappers, and zero Python build or
runtime dependencies.

## Browse the library

Use Filter Library or press Enter in the query field. Previous and Next
move through up to 100 matches at a time. The range shows the filtered
total. Changing the query or format pauses paging until you apply the
filter again. A new page clears the selected book. If more matches remain
at the maximum offset of 100,000, narrow the filter.

## Bookmark sessions

Enable bookmarks on Home and open the book. Saving requires all four
[bound methods](../../docs/INTERFACES.md#bound-bookmark-rpc). A blank
draft preserves an existing note. If a draft from another session is still
visible, copy it and clear the field before saving in the new session.
If a reply is lost, reload the original library and verify its bookmark
before reopening the book. The GTK call is synchronous. Closing the window
cannot undo a write that the core already accepted.

For a window-level check on Ubuntu, install the test-only packages
`xvfb xauth xdotool dbus-daemon` alongside the GTK build tools. From the
repository root with a built core, run
`NEMALO_TEST_BINARY="$PWD/bin/nemalo" make -C apps/linux window-test`.
The target starts a private X display, session bus and temporary home.
It drives the actual window with GTK control signals and a virtual Ctrl+B
keystroke, then checks the separate journals of two synthetic libraries.
This leaves physical keyboard, pointer and assistive technology checks open.

## Architecture

- `src/rpc_client.c`: newline-delimited local stdio JSON-RPC 2.0 client over
  `GSubprocess` pipes (`nemalo rpc --transport stdio`), offline by default with
  clean EOF exit.
- `src/reader_state.c`: paused reader pacing state machine shared by the GTK4
  UI and headless C tests (4-word unpause ramp-up, 10/25 WPM adjustments,
  honest >350 WPM skimming notice, sentence navigation).
- `src/theme.c`: WCAG-verified selective-color Light / Dark / System palette
  resolver and GTK4 CSS builder synchronized with `AdwStyleManager`.
- `src/prefs.c`: atomic local UI preference store (`XDG_CONFIG_HOME/nemalo/desktop-prefs.json`)
  storing theme mode, font size, column measure, WPM, and last library
  directory only, with clamping, corrupt-JSON fallback, and zero reading
  history.
- `src/window.c` and `src/main.c`: native GTK4 + libadwaita desktop shell
  (`AdwNavigationSplitView`, `GtkFileDialog`, `GdkTexture` covers, Pango serif
  typography, format-aware holding details with verified external handoff,
  SHA-256 verified copy export via `library.export`, multi-format citation
  export (`library.citation_export` for CSL-JSON, BibTeX, RIS, and Summary with
  optional verified `--package` inspection and EPUB Accessibility 1.1 display),
  Pages / Guided Highlight / pixel-pinned true-center ORP RSVP via
  `GtkSizeGroup` / offline Read Aloud via `spd-say` or `espeak-ng`, auto-scroll
  and seamless chunk auto-continuation, chapter picker and Prev/Next Chapter
  controls, inline exact Find-in-Book via `Ctrl+F`, Focus Mode via `F11`,
  explicit bookmark lifecycle with notes and deletion, full Discover / Evaluate
  / Acquire / preview-first Local Intake with `write_outcome` display, `Lists &
  Notes` (external reading lists with preview-first `reading_list.open` and
  exported reading-notes import/undo), `Jobs & Health` with `Journals` capacity,
  preview/apply compaction to schema v2 (`library.compact`), `Evidence Reference
  Check` (`evidence.check`), live tool and security diagnostics via
  `doctor.report`, AT-SPI accessibility labels, and keyboard shortcuts).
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
