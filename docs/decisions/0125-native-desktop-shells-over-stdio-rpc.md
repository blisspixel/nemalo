# 0125. Native desktop shells over local stdio JSON-RPC

- Status: Accepted
- Date: 2026-12-15
- Amends: [decision 0013](0013-go-only-tooling-and-installer-boundary.md)

## Context

Nemalo's Go core (`CGO_ENABLED=0`, zero Python, zero C runtime dependency in
the Go binary) owns library storage, safety checks, discovery, intake,
citation proofs, content extraction, reading pacing, theme specification, and
offline read-aloud segmentation. CLI, JSON, TUI, and MCP interfaces already
call `internal/app` directly, and [decision 0124](0124-local-stdio-rpc-bridge.md)
added the versioned local stdio JSON-RPC bridge (`nemalo rpc --transport stdio`,
`nemalo-rpc/1`) with zero TCP sockets and zero CGO.

Readers who prefer a desktop graphical interface benefit from native OS
typography, smooth scrolling, high-DPI rendering, OS light/dark appearance
tracking, native file pickers, screen reader accessibility, and native
word-boundary read-aloud synthesis. Wrapping a browser engine (Electron, Tauri,
Wails, WebView2, WKWebView, or WebKitGTK) adds heavyweight web runtime attack
surface, non-native rendering, and unnecessary complexity.

## Decision

1. **Monorepo `apps/` directory for thin native desktop UI shells:**
   Amend decision 0013 specifically to allow thin native platform UI shells
   under `apps/`:
   - `apps/windows`: C# / .NET 10 LTS + WinUI 3 (Windows App SDK, unpackaged,
     DirectWrite typography, WinRT `SpeechSynthesizer` word-boundary speech,
     Windows `FolderPicker`/`FileOpenPicker`, `UISettings` theme tracking).
   - `apps/macos`: Swift / SwiftPM + SwiftUI / AppKit (`CoreText` typography,
     `AVSpeechSynthesizer` word-boundary speech, `NSAppearance` theme tracking).
   - `apps/linux`: C17 + GTK4 + libadwaita (`Pango` typography,
     `AdwStyleManager` theme tracking, offline `speech-dispatcher` / Go core
     speech driver).

2. **Strict boundaries preserved:**
   - The Go application core remains 100% pure Go (`CGO_ENABLED=0`) and remains
     the sole owner of storage, journals, content extraction, validation,
     network policy, antivirus assessment, and provenance.
   - No Python source, runtime, build, or test dependency is permitted anywhere
     in the repository, including `apps/`.
   - No web wrappers or embedded browser views (Electron, Tauri, Wails,
     WebView2, WKWebView, WebKitGTK) are permitted.
   - Native desktop shells communicate with the local `nemalo` executable only
     over private stdin/stdout pipes (`nemalo rpc --transport stdio`), starting
     offline (`--no-network`) by default and enabling network access only when
     the user explicitly toggles it on.
   - Native desktop shells use the shared WCAG-verified selective-color Light,
     Dark, and System palettes from `theme.spec`, start paced modes paused,
     label Read Aloud explicitly as synthesized offline speech, and record zero
     covert reading or playback history.

3. **Native CI verification:**
   Each platform desktop shell builds and runs its automated unit and live
   `nemalo rpc` stdio integration tests natively on its corresponding CI runner
   (`windows-latest`, `macos-latest`, `ubuntu-latest`).

## Consequences

- Desktop users get genuine native typography, accessibility, OS theme
  tracking, and offline word-boundary speech on Windows, macOS, and Linux
  without shipping a browser runtime or duplicating policy logic.
- Go CLI, TUI, JSON, and MCP builds remain completely independent of desktop
  SDKs and continue compiling cleanly with `CGO_ENABLED=0`.
