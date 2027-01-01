# Nemalo for Windows (WinUI 3)

Native Windows desktop shell for Nemalo built on .NET 10 LTS and WinUI 3
(Windows App SDK, unpackaged). Zero web views, zero browser wrappers, and zero
Python dependencies.

## Bookmark sessions

Enable bookmarks on Home and open the book. The reader button and `Ctrl+B`
require all four [bound methods](../../docs/INTERFACES.md#bound-bookmark-rpc).
Blank drafts preserve an existing note. Drafts stay in memory by library
and book. After an unconfirmed save, check the original library on Home
and reopen the book before saving again. A location can be saved even if
the note was interrupted.

## Architecture

- `Nemalo.Core`: pure .NET 10 library containing the newline-delimited local
  stdio JSON-RPC 2.0 client (`nemalo rpc --transport stdio`), typed protocol
  models, WCAG-verified selective-color Light / Dark / System theme resolver,
  paused reader pacing state machine, and atomic local UI preference store
  (theme, font size, column measure, WPM, and last library directory only; zero
  reading history).
- `Nemalo.Windows`: unpackaged WinUI 3 desktop UI with native DirectWrite
  typography, `UISettings` OS appearance tracking, native `FolderPicker` and
  `FileOpenPicker` dialogs, cover art display, offline passage search,
  format-aware holding details with verified external handoff, SHA-256 verified
  copy export (`library.export`), multi-format citation export
  (`library.citation_export` for CSL-JSON, BibTeX, RIS, and Summary with optional
  verified `--package` inspection and EPUB Accessibility 1.1 display), Pages /
  Guided Highlight / pixel-pinned true-center ORP RSVP / offline WinRT
  `SpeechSynthesizer` Read Aloud with live `SpeechCue` word-boundary updates,
  auto-scroll and seamless chunk auto-continuation, chapter picker and
  Prev/Next Chapter controls, inline exact Find-in-Book (`Ctrl+F`), Focus Mode
  (`F11`), explicit bookmark lifecycle with notes and deletion, full Discover /
  Evaluate / Acquire / preview-first Local Intake with `write_outcome` display,
  `Lists & Notes` (external reading lists with preview-first `reading_list.open`
  and exported reading-notes import/undo), and `Jobs & Health` with `Journals`
  capacity, preview/apply compaction to schema v2 (`library.compact`),
  `Evidence Reference Check` (`evidence.check`), and live tool and security
  diagnostics (`doctor.report`).
- `Nemalo.Core.Tests`: xUnit v3 unit tests and live `nemalo.exe rpc` stdio
  round-trip integration tests (activated when `NEMALO_TEST_BINARY` points to a
  compiled `nemalo.exe`).

## Build and test

Build the cgo-free Go core first from the repository root:

```powershell
$env:CGO_ENABLED = '0'
go build -trimpath -o bin/nemalo.exe ./cmd/nemalo
```

Run unit and live stdio JSON-RPC integration tests:

```powershell
$env:NEMALO_TEST_BINARY = (Resolve-Path 'bin/nemalo.exe').Path
Set-Location apps/windows
dotnet test --project Nemalo.Core.Tests/Nemalo.Core.Tests.csproj -c Release
```

Build the unpackaged WinUI 3 desktop app (x64 or ARM64):

```powershell
Set-Location apps/windows
dotnet build Nemalo.Windows/Nemalo.Windows.csproj -c Release -p:Platform=x64
```

Place `nemalo.exe` alongside `Nemalo.Windows.exe` or set `NEMALO_CORE_BIN` to
its path before launching.
