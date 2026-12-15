# Nemalo for macOS (SwiftUI / AppKit)

Native macOS desktop shell for Nemalo built with Swift Package Manager,
SwiftUI, AppKit, and AVFoundation (`AVSpeechSynthesizer`). Zero third-party
Swift packages, zero web views, zero browser wrappers, and zero Python.

## Architecture

- `Sources/NemaloCore`: pure Swift library providing the newline-delimited
  local stdio JSON-RPC 2.0 client (`nemalo rpc --transport stdio`), typed
  protocol models, WCAG-verified selective-color Light / Dark / System theme
  resolver, and paused reader pacing state machine.
- `Sources/NemaloMac`: native macOS 14+ SwiftUI and AppKit shell with
  `NavigationSplitView`, native `NSOpenPanel` pickers, `NSImage` cover display,
  offline passage search, CoreText serif typography, Pages / Guided Highlight /
  ORP RSVP reading modes, and offline `AVSpeechSynthesizer` Read Aloud with
  live `willSpeakRangeOfSpeechString` word-boundary updates.
- `Tests/NemaloCoreTests`: XCTest unit tests and live `nemalo rpc` stdio
  round-trip integration tests (activated when `NEMALO_TEST_BINARY` points to a
  compiled `nemalo` binary).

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
