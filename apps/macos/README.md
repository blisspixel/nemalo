# Nemalo for macOS (SwiftUI / AppKit)

Native macOS desktop shell for Nemalo built with Swift Package Manager,
SwiftUI, AppKit, and AVFoundation (`AVSpeechSynthesizer`). Zero third-party
Swift packages, zero web views, zero browser wrappers, and zero Python.

## Architecture

- `Sources/NemaloCore`: pure Swift library providing the newline-delimited
  local stdio JSON-RPC 2.0 client (`nemalo rpc --transport stdio`), typed
  protocol models, WCAG-verified selective-color Light / Dark / System theme
  resolver, paused reader pacing state machine, and atomic local UI preference
  store (theme, font size, column measure, WPM, and last library directory
  only; zero reading history).
- `Sources/NemaloMac`: native macOS 14+ SwiftUI and AppKit shell with
  `NavigationSplitView`, native `NSOpenPanel` pickers, `NSImage` cover display,
  offline passage search, format-aware holding details with verified external
  handoff, SHA-256 verified copy export (`library.export`), and CSL-JSON
  citation export (`library.citation_export` for CSL-JSON, BibTeX, RIS, and
  Summary with optional verified `--package` inspection and EPUB Accessibility
  1.1 display), CoreText serif typography, Pages / Guided Highlight /
  pixel-pinned true-center ORP RSVP / offline `AVSpeechSynthesizer` Read Aloud
  with live `willSpeakRangeOfSpeechString` word-boundary updates, auto-scroll
  and seamless chunk auto-continuation, chapter picker and Prev/Next Chapter
  controls (`Cmd+[` / `Cmd+]`), inline exact Find-in-Book (`Cmd+F`), Focus Mode
  (`Cmd+Shift+F`), explicit bookmark lifecycle with notes and deletion, full
  Discover / Evaluate / Acquire / preview-first Local Intake with `write_outcome`
  display, `Lists & Notes` (external reading lists with preview-first
  `reading_list.open` and exported reading-notes import/undo), and `Jobs &
  Health` with `Journals` capacity, preview/apply compaction to schema v2
  (`library.compact`), `Evidence Reference Check` (`evidence.check`), and live
  tool and security diagnostics (`doctor.report`).
- `Tests/NemaloCoreTests`: XCTest unit tests and live `nemalo rpc` stdio
  round-trip integration tests (activated when `NEMALO_TEST_BINARY` points to a
  compiled `nemalo` binary).

## Bookmark sessions

Open a book after enabling bookmarks on Home. Saving requires all four
[bound methods](../../docs/INTERFACES.md#bound-bookmark-rpc). An older core
can still read books. A blank note leaves the saved note unchanged. Drafts
stay in memory per library and book. If a reply is lost or a location saves
without its note, review the original library on Home and reopen the book
before saving again. Typing a folder does not change the active library.

## Build and test

Build the cgo-free Go core first from the repository root:

```sh
CGO_ENABLED=0 go build -trimpath -o bin/nemalo ./cmd/nemalo
```

Run unit and live stdio JSON-RPC integration tests:

```sh
NEMALO_TEST_BINARY="$(pwd)/bin/nemalo" swift test --package-path apps/macos
```

Build the native release executable:

```sh
swift build --package-path apps/macos -c release
```

Place `nemalo` on `PATH` or set `NEMALO_CORE_BIN` before launching
`apps/macos/.build/release/NemaloMac`.
