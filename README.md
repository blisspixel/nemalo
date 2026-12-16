# Nemalo

**Knowledge is power.**

Nemalo is an open-source, local-first library and discovery system for books,
ebooks and audiobooks. Find resources, evaluate sources, acquire selected files,
and care for a portable library under your control. Selected paper versions use
the same collection. Textbook providers remain later work.

Built in Go, with CLI, TUI, JSON, scoped MCP, and local stdio JSON-RPC
interfaces, plus thin native desktop UI shells for Windows (WinUI 3), macOS
(SwiftUI / AppKit), and Linux (GTK4 / libadwaita) with zero web wrappers.
No telemetry or required AI service.

![Nemalo browsing library holdings](docs/images/tui-holdings.png)

## What it does

Nemalo is a usable local library for books, ebooks, and audiobooks. This source can:

- Discover and evaluate books, audiobooks, and papers through Open Library,
  Internet Archive, OpenAlex, LibriVox, Europe PMC, and a local Project
  Gutenberg catalog; acquire selected ebooks, explicit arXiv and PMC paper
  versions, OAPEN Library original files, and audiobook recordings into
  verifiable intake packets.
- Inspect downloads, PAR2 recovery sets (metadata plus opt-in read-only
  `--verify-par2` companion verification without auto-repair), and supported
  archives (ZIP, RAR4/RAR5, 7z), import into a content-addressed library, audit
  and verify stored bytes (including read-only `library check --after`
  continuation past 64 GiB), and recover interrupted operations. Sources stay
  intact on import; cleanup is staged and reversible.
- Browse holdings and collections, observe scoped recorded jobs, open verified
  copies in external readers, and read EPUBs and PDFs in the terminal or native
  desktop shells (`apps/windows`, `apps/macos`, `apps/linux`) with chapter
  headers, contents, exact-text finding, selective-color Light / Dark / System
  themes, Guided Page Highlight, ORP RSVP pacing, offline synthesized Read
  Aloud, and explicit bookmarks. Search selected holdings offline for whole
  words across spaced and unspaced scripts (including NFC/combining-mark
  normalization and minimal covering excerpts), with no index and no reading
  record.
- Retrieve bounded, source-bound text, MP3 ranges and original MP4 packets through
  shared CLI, JSON and MCP services, with coverage gaps reported. MCP catalog
  search and evaluation are on unless `--no-network` or config `"network": false`.
  Explicitly selected installed FFmpeg access returns decoded MP4 ranges as
  small WAV files.
- Return exact cited evidence and recorded citation metadata (CSL-JSON, BibTeX,
  and RIS presentation exports, plus explicit TUI reports), with source
  identities, range bounds, gaps and unknown fields retained.

Command limits, flags, and provider rules are in the guides below.
A published release can be a commit behind this tree. A check reports the
measurements it made. See the [command guide](docs/DEVELOPMENT.md), the
[roadmap](ROADMAP.md), and
[published releases](https://github.com/blisspixel/nemalo/releases).

## Install

Linux and macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/blisspixel/nemalo/main/scripts/install.sh | sh
```

Windows PowerShell:

```powershell
irm https://raw.githubusercontent.com/blisspixel/nemalo/main/scripts/install.ps1 | iex
```

The installers verify the release archive against its published checksums.
For version pinning, uninstalling and source builds, see
[installation](docs/INSTALLING.md).

## Quick start

Acquire one public-domain book and read it. This worked example uses *Pride and
Prejudice*; use any title instead. Each command prints the next step: `search`
shows the book's ID and `evaluate` its file names.

```sh
nemalo catalog fetch gutenberg --output ~/pg_catalog.csv
nemalo search "pride and prejudice" --source gutenberg --catalog ~/pg_catalog.csv
nemalo evaluate gutenberg:1342 --files
nemalo acquire gutenberg:1342 --file 1342.epub.noimages --output ~/intake/pride
mkdir ~/books && nemalo library init ~/books
nemalo library import ~/books ~/intake/pride --apply
nemalo read ~/books --root ~/books --asset sha256:HASH
```

In PowerShell, use a folder such as `$env:USERPROFILE\books` in place of
`~/books`. Set `NEMALO_LIBRARY` or `library` in `config.json` to omit repeating
the library path on later commands. `import` prints the read command with the
book's real hash. A missing library, an uninitialized folder, and a download
folder that is not an intake packet name the command that continues. `read`
needs a terminal; without one it names `content read`. `content search` finds
whole words in that library. Run `nemalo doctor` for scanner setup, `nemalo
version` for this release and its release page, `nemalo update --check` to ask
whether a newer published release exists, `nemalo tui` for the terminal
interface, and `nemalo help COMMAND` for options and limits. Local intake stays
offline; explicit provider requests use the network.

![Nemalo reading a bounded source passage](docs/images/tui-reading.png)

These application-view captures show the Go TUI. The
[terminal guide](docs/TUI.md#application-view-captures) records their dates,
inputs and capture method, with a discovery view and keyboard controls.

## Documentation

| Guide | Contents |
| --- | --- |
| [Installation](docs/INSTALLING.md) | Native packages, version pinning, uninstalling and source builds |
| [Operation and development](docs/DEVELOPMENT.md) | Implemented commands, configuration, capability boundaries and verification |
| [Terminal guide](docs/TUI.md) | Browsing, reading, shortcuts and application-view captures |
| [Content access](docs/CONTENT-ACCESS.md) | Source-bound text, audio, locators, continuations and gaps |
| [Formats](docs/FORMATS.md) | On-disk files, versions, identifiers and compatibility |
| [Acquisition](docs/ACQUISITION.md) | Selected downloads, intake receipts and recovery |
| [Agent integration](docs/AGENT-INTEGRATION.md) | MCP permissions and plugin installation |
| [Sources](docs/SOURCES.md) | Providers, rights and integration constraints |
| [Product](docs/PRODUCT.md) and [roadmap](ROADMAP.md) | Product contract, remaining work and release gates |
| [Architecture](docs/ARCHITECTURE.md) | Shared services, data protection and decisions |
| [Validation](docs/VALIDATION.md) and [research](docs/RESEARCH.md) | Measured evidence, limitations and primary references |
| [Releases](docs/RELEASING.md) | Packaging, checksums and native validation requirements |

Contributing: read [AGENTS.md](AGENTS.md), then run `go run ./cmd/verify` and
`go test -race ./...` (race checks require a native C compiler).
Security reports: see the [reporting policy](SECURITY.md).

Licensed under [Apache 2.0](LICENSE). Downloaded content retains its own rights.
