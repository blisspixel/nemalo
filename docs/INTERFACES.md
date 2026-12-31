# Interface coverage

[Issue 219](https://github.com/blisspixel/nemalo/issues/219) tracks complete
workflows. This audit starts at [fea6218](https://github.com/blisspixel/nemalo/commit/fea62181ec25d3eb9ee4d82863508b9ea82d914c).
Each cell names an entry point or a limit found in source. "Missing" means
no corresponding control or tool was found. An RPC method by itself does
not establish that the shell exposes it. The plugins use the scoped MCP
tools and grant no additional authority.

| Task | CLI and JSON | Terminal | Scoped MCP | Linux GTK | macOS SwiftUI | Windows WinUI |
| --- | --- | --- | --- | --- | --- | --- |
| Find and evaluate | search, evaluate, per-source all results | Discover steps | catalog tools with network consent, no Gutenberg | Single source, evaluate | Single source, evaluate | Single source, evaluate |
| Acquire a selected item | acquire to intake | Review then confirm | Archive or OAPEN job with write and network | Acquire | Acquire | Acquire |
| Check and import | inspect, scan, import, ingest, rescan | Check files, Manage | file_check without AV, approved import and rescan job | Import review and library check | Import review and library check | Import review and library check |
| Browse holdings | Filter and page | Filter and page | library_list | Query, format, previous and next | Query and format, first 100 | Query and format, first 100 |
| Collections and reading lists | Collection and list commands | Collections, revisions, list status | Status and collection diff | Reading list, collection diff missing | Reading list, collection diff missing | Reading list, collection diff missing |
| Bookmarks and notes | Explicit bookmarks and notes | Continue and Notes | notes_list, bookmark actions missing | Bookmarks and notes import | Bookmarks and notes import | Bookmarks and notes import |
| Read and search offline | content, reader | Passages, pages and paced reading | Search and bounded reads | Text, chapters and Find | Text, chapters and Find | Text, chapters and Find |
| Audio and read aloud | Audio access and speech | Reader speech | Bounded data, decode opt-in, no voice UI | External audio, system speech | External audio, system speech | External audio, system speech |
| Citation and evidence | Citation, issue and replay references | Read evidence and citation | library_citation, content_read, evidence_check | Citation export and reference check | Citation export and reference check | Citation export and reference check |
| Jobs and recovery | Job control and library recovery | Job observation only | List, get and cancel with write grant | Jobs snapshot, cancel missing | Jobs snapshot, cancel missing | Jobs snapshot, cancel missing |
| Export and backup | Verified export, cleanup restore | Verified external handoff, cleanup restore | No full backup | Verified copy export | Verified copy export | Verified copy export |
| Diagnostics and policy | doctor and configuration | Home status | nemalo_capabilities and scopes | Health and network toggle | Health and network toggle | Health and network toggle |

No interface provides a complete disaster recovery bundle, torrent workflow
or automated rights clearance. A reference check alone does not replay the
source. Audio handoff and synthesized speech are separate from an integrated
audiobook player. See the [command guide](DEVELOPMENT.md),
[terminal steps](TUI.md), [agent permission table](AGENT-INTEGRATION.md#shared-tool-contract)
and [RPC handlers](../internal/rpc/server.go). Compare actual controls in
[GTK](../apps/linux/src/window.c), [SwiftUI](../apps/macos/Sources/NemaloMac/AppViewModel.swift)
and [WinUI](../apps/windows/Nemalo.Windows/MainWindow.xaml.cs).

## Verification and next work

[Baseline CI](https://github.com/blisspixel/nemalo/actions/runs/52857275898)
covered native builds, desktop core tests and stdio round trips. The
[native harness](ACCEPTANCE.md) also exercises CLI, terminal and MCP paths.
These checks do not qualify interactive desktop sessions, speech quality,
native pickers, assistive technology, installer behavior for a desktop app
or an unscripted agent host. Keep those observations separate under
[#62](https://github.com/blisspixel/nemalo/issues/62) and repeat candidate
checks under [#63](https://github.com/blisspixel/nemalo/issues/63).

1. At baseline all three shells requested offset zero with a limit of 100.
   For each shell, use 101 distinct synthetic books. Compare IDs against
   CLI pages at offsets 0 and 100. Check Previous, empty results, changed
   filters, library changes and failed requests. Never act on a selected
   book from a previous page. Repeat with keyboard and screen reader.
2. Compare approved agent job cancellation with each human interface.
   Show the job identity and last durable status after restart. Verify
   that closing a window is distinguishable from cancelling a job.
3. Before new discovery or transport work, compare the
   [offline catalog controls](https://github.com/blisspixel/nemalo/issues/217#issuecomment-8268120158)
   and [private recovery drill](https://github.com/blisspixel/nemalo/issues/177#issuecomment-8268120468).
   Keep [optional transport](https://github.com/blisspixel/nemalo/issues/218)
   disabled pending independent acquisition and redistribution consent,
   bounded health and scan checks, verified readback and owned cleanup.
