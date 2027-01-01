# Nemalo

**Knowledge is power.**

Nemalo is an open-source, local-first library and discovery system for books,
ebooks, and audiobooks. Search public catalogs, evaluate editions and rights,
acquire selected files into verifiable intake packets, and manage a portable
content-addressed library under your own control. Selected open-access papers
use the same core library.

Built in Go with CLI, TUI, JSON, scoped MCP, and local stdio JSON-RPC
interfaces, plus thin native desktop UI shells for Windows (WinUI 3), macOS
(SwiftUI / AppKit), and Linux (GTK4 / libadwaita) without web wrappers or
telemetry.

![Nemalo browsing library holdings](docs/images/tui-holdings.png)

## Capabilities

- **Discovery and selected acquisition:** Search Open Library, Internet
  Archive, OpenAlex, LibriVox, Europe PMC, and a local Project Gutenberg
  catalog. Evaluate files, rights declarations, and editions before acquiring
  selected ebooks, explicit arXiv and PubMed Central paper versions, OAPEN
  Library original files, allowlisted OpenAlex/DOI open-access PDFs, or
  ordered audiobook recordings.
- **Assessment and portable library management:** Inspect untrusted download
  folders, PAR2 sets (metadata plus opt-in read-only `--verify-par2`
  verification without auto-repair), and ZIP, RAR4/RAR5, and 7z archives.
  Refuse protected `.acsm` loan stubs cleanly. Import into a content-addressed
  library with durable journals, read-only `library check --after` audits past
  64 GiB, crash recovery, and recoverable source cleanup.
- **Reading, bookmarks, lists, and offline search:** Open verified copies in
  external readers or read EPUBs and PDFs directly in the terminal (`nemalo read`
  / `nemalo tui`) and native desktop shells (`apps/`) with declared contents,
  exact find, selective-color Light / Dark / System themes, Guided Page
  Highlight, ORP RSVP pacing, offline synthesized Read Aloud, explicit local
  bookmarks, external Libby/Palace reading-list handoffs (`nemalo reading-list`),
  and opt-in exported reading notes (`nemalo notes`). Tolerant EPUB content
  reading continues past dangling OPF spine `itemref` entries lacking a manifest
  item while explicitly reporting skipped entries as non-standing limits
  (decision 0143). Search held prose offline
  by whole words across spaced and unspaced scripts with zero index or reading
  record. Offline holding queries also match retained audiobook track titles,
  credited reader names and IDs, and linked narration titles and IDs.
- **Source-bound evidence and citations:** Retrieve bounded text (`epub-text/2`,
  `pdf-text/1`, position-grouped `pdf-layout/1`), MP3 ranges, original MP4
  packets, and opt-in FFmpeg PCM slices over CLI, JSON, and scoped MCP
  (`units: "selected"` / `"none"` for compact sequential reads, exact or opt-in
  `--match normalized` quotation locate), retaining source identities, source-declared
  packet titles/creators/dates (`library list --query`, decision 0142), byte
  offsets, gaps, and unknown fields with portable `nemaloevidence2:` and
  [`nemaloevidence3:`](docs/decisions/0145-replayable-content-selections.md)
  references, batch `library evidence-check`, and CSL-JSON, BibTeX, and RIS
  `library citation` exports (plus opt-in `--package` verified EPUB
  Accessibility 1.1 / OPF and PDF XMP/Info bibliographic projection). Use
  `--quiet` / `-q` or `config.quiet` to compact repeated boilerplate notices in
  scripted sessions.
- **Control state and scaling:** Check per-journal headroom (`journals`,
  `estimated_remaining`, and `>= 90%` warnings) in `library status` / `library
  check` before writes hit typed `journal_full` limits, and compact committed
  journals losslessly with `library compact` to schema version 2 (64 MiB
  operations, 128 MiB holdings, and SHA-256-verified cache acceleration).

## Install

Linux and macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/blisspixel/nemalo/main/scripts/install.sh | sh
```

Windows PowerShell:

```powershell
irm https://raw.githubusercontent.com/blisspixel/nemalo/main/scripts/install.ps1 | iex
```

Both installers verify the downloaded archive against the published release
`SHA256SUMS`. You can also check the [SLSA build attestations](docs/RELEASING.md)
for the archives and checksum file. For releases with an owner signature,
`nemalo update --trust-bundle FILE` verifies it offline using independently
supplied ML-DSA keys ([decision 0144](docs/decisions/0144-post-quantum-release-verification-profile.md)).
The [v0.6.8 assets](https://github.com/blisspixel/nemalo/releases/tag/v0.6.8)
have [build provenance](https://github.com/blisspixel/nemalo/attestations/88744973)
and no separate owner signatures.

See [docs/INSTALLING.md](docs/INSTALLING.md) for version pinning,
uninstalling, `nemalo update`, Go source builds, native desktop shell builds,
and Claude Code plugin setup.

## Quick start

Acquire one public-domain ebook and read it offline (using *Pride and
Prejudice* as an example; substitute any title):

```sh
nemalo catalog fetch gutenberg --output ~/pg_catalog.csv
nemalo search "pride and prejudice" --source gutenberg --catalog ~/pg_catalog.csv
nemalo evaluate gutenberg:1342 --files
nemalo acquire gutenberg:1342 --file 1342.epub.noimages --output ~/intake/pride
mkdir ~/books && nemalo library init ~/books
nemalo library import ~/books ~/intake/pride --apply
nemalo read ~/books --root ~/books --asset sha256:HASH
```

`import` prints the exact `read` command with the real asset hash (or `content
read` when run without a terminal). Set `NEMALO_LIBRARY` or `"library"` in
`config.json` to omit repeating the library path. On Windows PowerShell, use a
folder such as `$env:USERPROFILE\books` in place of `~/books`.

To cite that edition, substitute the same asset ID in both commands.
The first reads the library journal. The second verifies the stored EPUB
and includes the author and publication date declared in its package.

```sh
nemalo library citation ~/books --asset sha256:HASH --json
nemalo library citation ~/books --asset sha256:HASH --package --format bibtex
```

For the [Gutenberg edition](https://www.gutenberg.org/ebooks/1342) checked on
2026-12-27, the package names Jane Austen and dates the ebook to June 1,
1998. The novel first appeared in 1813. See [citation provenance](docs/CONTENT-ACCESS.md)
for how Nemalo handles missing or conflicting declarations.

Useful next commands: `nemalo tui` (terminal interface), `nemalo doctor`
(scanner and tool setup), `nemalo content search --query "words"` (offline
whole-word search), `nemalo version`, `nemalo update --check`, and `nemalo help
COMMAND`.

![Nemalo reading a bounded source passage](docs/images/tui-reading.png)

## Interfaces

Compare [workflows and limits by interface](docs/INTERFACES.md). Linux desktop
users can page through filtered holdings. The macOS and Windows desktop
lists show the first 100 matches.

| Surface | Entry point | Details |
| --- | --- | --- |
| CLI and JSON | `nemalo <command> [--json]` | Scriptable core commands, previews before writes, stable JSON `error_code`s ([command guide](docs/DEVELOPMENT.md)) |
| Terminal UI | `nemalo tui [--plain]` | Task sections, local `/` filters, EPUB covers, reading modes ([terminal guide](docs/TUI.md)) |
| Scoped MCP | `nemalo mcp serve --transport stdio` | Read-only default, explicit directory scopes, optional `--allow-write` jobs ([agent integration](docs/AGENT-INTEGRATION.md)) |
| Local JSON-RPC and native apps | `nemalo rpc --transport stdio` | Zero-port stdio pipe feeding `apps/windows` (WinUI 3), `apps/macos` (SwiftUI/AppKit), and `apps/linux` (GTK4/libadwaita) |

The [desktop bookmark workflow](docs/INTERFACES.md#bound-bookmark-rpc)
requires a core with bound bookmark methods. With an older core, reading
remains available and the reader explains why saving is unavailable.

## Security and privacy

- **Offline-first intake:** Local library, content, bookmark, reading-list, and
  notes operations never touch the network; discovery and acquisition run only on
  explicit request against fixed HTTPS endpoints.
- **Sources preserved by default:** Imports copy and verify bytes without
  deleting originals; cleanup stages copies into a recoverable holding area
  requiring verified previews and plans before permanent purge.
- **Untrusted input isolation:** Archives, metadata, provider JSON, URLs, and
  extracted text are treated as untrusted, bounded by strict size/time limits,
  confined with capability-bound `safeio` roots, and never executed.
- **Zero telemetry:** No analytics, crash uploads, reading-progress tracking,
  or required cloud AI services. See [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md)
  and [SECURITY.md](SECURITY.md).

## What is next

[v0.6.8](https://github.com/blisspixel/nemalo/releases/tag/v0.6.8) stops
PDF extraction when a font map would exceed the document budget and
refuses to combine citation credits from different resources. Pending
terminal reviews keep Enter and Esc visible. If a compaction plan is
stale, preview it again before applying it.
See the [changelog](CHANGELOG.md), [release checks](docs/VALIDATION.md#release-v068-attestation-and-gates-on-2026-12-30-utc)
and [test plan for the remaining issues](docs/OPEN-ISSUES.md).

For [#200](https://github.com/blisspixel/nemalo/issues/200), the
[PDF stream checks](internal/nativecheck/testdata/pdf/README.md) distinguish
valid ASCII85 text from damaged streams. Since v0.6.8, [all six native targets](docs/VALIDATION.md#pdf-replay-and-windows-builds-on-2026-12-30-utc)
have passed 65 checks, including rejection of a reference from the wrong PDF
view even when the page and quotation match. If an earlier page was empty,
[reopen and verify the passage](docs/CONTENT-ACCESS.md#pdf-stream-decoding)
before citing it. The remaining test checks whether Deepr retains the
correct page and quotation and leaves its store untouched on rejection.

The next steps toward a release candidate depend on what people see and hear.

1. [Check mouse navigation and covers](docs/ACCEPTANCE.md#mouse-and-cover-checks)
   in real terminals. Compare the [automated replay](docs/ACCEPTANCE.md#replay-the-terminal-checks)
   with scrolling across pages without moving the pointer.
   Resolve layout problems before accessibility sessions ([#65](https://github.com/blisspixel/nemalo/issues/65), [#70](https://github.com/blisspixel/nemalo/issues/70), [#72](https://github.com/blisspixel/nemalo/issues/72)).
2. Test screen readers, magnification, keyboard controls and agent hosts in
   person. Automated tests cannot tell us what a reader hears or whether a host
   needs the full list of book sections on every read ([#62](https://github.com/blisspixel/nemalo/issues/62), [#153](https://github.com/blisspixel/nemalo/issues/153)).
3. Apply any fixes, repeat the release checks and audit the docs before
   freezing formats for the 1.0 release candidate ([#63](https://github.com/blisspixel/nemalo/issues/63)).

In parallel, [confirm scheduled dependency checks](docs/OPEN-ISSUES.md#windows-support-and-dependency-updates)
for GitHub Actions, Go and Windows NuGet ([#213](https://github.com/blisspixel/nemalo/issues/213)).
The Windows shell stays on [serviced .NET 10 LTS](https://github.com/blisspixel/nemalo/issues/211).

Keep research ([#148](https://github.com/blisspixel/nemalo/issues/148)), citation metadata ([#151](https://github.com/blisspixel/nemalo/issues/151)) and an optional server
([#177](https://github.com/blisspixel/nemalo/issues/177)) separate from the freeze.
In the [offline comparison](docs/VALIDATION.md#offline-export-and-two-readers-on-2026-12-28),
export preserved reading positions and a full library copy preserved evidence.
[Literal manuscript reading](docs/OPEN-ISSUES.md#literal-source-qualification-after-the-format-review)
([#207](https://github.com/blisspixel/nemalo/issues/207)) is a proposal for
after the format review. Standalone Markdown, TeX and Lean files remain
outside library import.
Explaining works and investigating topics
([#37](https://github.com/blisspixel/nemalo/issues/37)) and aggregating sources for other tools ([#38](https://github.com/blisspixel/nemalo/issues/38)) come after 1.0.

## Documentation

| Guide | Contents |
| --- | --- |
| [Installation](docs/INSTALLING.md) | Native packages, pinning, uninstalling, `nemalo update`, Go and desktop source builds |
| [Operation and development](docs/DEVELOPMENT.md) | Implemented commands, configuration, capability boundaries, and verification |
| [Terminal guide](docs/TUI.md) | Browsing, reading, shortcuts, and application-view captures |
| [Content access](docs/CONTENT-ACCESS.md) | Source-bound text, audio, locators, continuations, evidence, and gaps |
| [Structured EPUB](docs/STRUCTURED-EPUB.md) | EPUB structural parts, notes, raw XML source access, and local resources |
| [Formats](docs/FORMATS.md) | On-disk journals, schemas, envelopes, error codes, and compatibility rules |
| [Acquisition](docs/ACQUISITION.md) | Selected downloads, intake receipts, resume validators, and recovery |
| [Agent integration](docs/AGENT-INTEGRATION.md) | Scoped MCP tools, permissions, and plugin installation |
| [Sources](docs/SOURCES.md) | Supported providers, rights separation, and integration constraints |
| [Product](docs/PRODUCT.md) and [roadmap](ROADMAP.md) | Product contract, engineering waves, remaining gates, and [changelog](CHANGELOG.md) |
| [Architecture](docs/ARCHITECTURE.md) and [invariants](docs/INVARIANTS.md) | Shared application seams, data protection, and subsystem rules |
| [Validation](docs/VALIDATION.md) and [research](docs/RESEARCH.md) | Measured checks, native receipts, limitations, and primary references |
| [Session checklist](docs/ACCEPTANCE.md) | How to record mouse, cover, assistive technology, keyboard and agent host observations |
| [Releases](docs/RELEASING.md) | Packaging, SLSA attestations, checksums, and native validation gates |

## Contributing and license

Read [AGENTS.md](AGENTS.md) before editing, then run `go run ./cmd/verify` and
`go test -race ./...` (race checks require a native C compiler). Report security
issues following [SECURITY.md](SECURITY.md).

Licensed under [Apache 2.0](LICENSE). Downloaded content retains its own rights.
