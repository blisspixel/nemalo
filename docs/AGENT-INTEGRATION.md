# MCP and Agent Plugins

Research checked 2026-10-08. A read-only stdio server is implemented
([decision 0014](decisions/0014-read-only-mcp-server.md)), with Claude Code and
Agent Plugins packages ([decision 0019](decisions/0019-agent-plugin-packages.md));
`--allow-write` adds import tools that apply only a previewed plan
([decision 0034](decisions/0034-mcp-import-tools.md)), and acquisition and rescan
run as durable jobs read with `job_get`
([decision 0045](decisions/0045-durable-mcp-jobs.md)).
Nemalo provides tools to an agent host; it does not need to embed an LLM or implement
an agent runtime. All executable Nemalo components use Go.

## Standards and dependency decision

The current [MCP specification](https://modelcontextprotocol.io/specification/2026-07-28)
is revision 2026-07-28. The official Go SDK's
[compatibility table](https://github.com/modelcontextprotocol/go-sdk#version-compatibility)
lists support for that revision from v1.7.0. The pin checked on
2026-12-14 is [v1.9.1](https://github.com/modelcontextprotocol/go-sdk/releases/tag/v1.9.1).
It negotiates the same revision.

Use `github.com/modelcontextprotocol/go-sdk` as a justified protocol dependency,
reviewing its transitive modules and license. Do not hand-roll JSON-RPC, version
compatibility, or transports to reach an arbitrary zero-dependency target.

[Agent Plugins 1.0.0](https://agent-plugins.org/specification) defines portable
packaging for skills and MCP configuration. It is distinct from the MCP protocol
and from any particular agent SDK. Nemalo ships a plugin package under
`plugins/nemalo/` for compatible hosts; it does not become a general plugin
loader. Each host's component and transport support must be tested before
claiming compatibility.

## Initial transport

Start with a local stdio server launched by the host:

```sh
nemalo mcp serve --transport stdio --scope /path/to/library
nemalo mcp serve --scope /path/to/library --allow-network
```

Implemented tools are all read-only: `nemalo_capabilities`, `library_status`,
`library_list`, `library_recordings`, `library_related`, `library_citation`, `evidence_check`, `collection_diff`, `collection_status`, `reading_list_status`, `notes_list`, `library_audit`, `library_check`, `file_check` (no antivirus), and
`content_capabilities`, `content_units`, `content_navigation`, `content_pages`, `content_read`, `content_locate`, `content_search`, `content_source`,
`content_resource`.
`content_search` finds whole words in EPUB and PDF text of one library. It is
read-only, writes no index, and records no reading
([decision 0114](decisions/0114-library-passage-search.md)).
`library_citation` exports a selected managed holding's recorded declarations as
the standard `csl_json` item array, with separate unknown fields and provenance
(and optional `include_package: true` to verify stored EPUB or PDF SHA-256
bytes once for OPF creator/date/publisher/Accessibility 1.1 or PDF catalog XMP
and trailer `/Info` `/Author` projection without projecting PDF file timestamps
or audio ID3 tags;
[decision 0132](decisions/0132-opt-in-package-citation-declarations.md),
[decision 0135](decisions/0135-epub-accessibility-and-pdf-package-citations.md)).
By default it opens neither stored bodies nor acquisition receipt paths.
`evidence_check` checks 1-100 `nemaloevidence3:`, `nemaloevidence2:` or `nemaloevidence1:`
references against committed journals without reopening stored content
([decision 0131](decisions/0131-portable-evidence-and-stale-bindings.md)).
`library_status` also exposes `operations_sequence`, `narration_sequence`, and
per-journal `journals` capacity headroom including `estimated_remaining`
([decision 0133](decisions/0133-journal-headroom-and-typed-capacity-refusal.md)). `content_read`
and independently enabled `content_decode_read` accept optional `evidence: true`
or `evidence_reference` for a managed read. Repeat all original `selection`
parameters explicitly when comparing a reference. For v3 this includes the
effective byte limit and any returned `units`, `cross_units` and `end_at`.
For legacy tokens repeat the original request with omitted options left
out. References supply no paths or decoder permission.
Evidence names the exact returned range and metadata, reports gaps
and bounds, and contains no generated interpretation or consumption record.
Other operations reject these options. The shared portable skill covers
question-led structural reading, qualification and explicit unread coverage.
See [evidence and citation export](CONTENT-ACCESS.md#evidence-and-citation-export).

`content_navigation` lists source-declared EPUB contents;
a read of one entry uses `content_read` with representation `epub-nav/1`.
`collection_diff` takes `before` and `after` collection-file paths inside scope
and compares their exact selections, notes, names, and retained order, with both
file hashes. It needs no library, contacts no provider, and writes nothing. A
diff does not authorize acquisition or establish rights or upstream freshness
([decision 0053](decisions/0053-collection-revision-previews.md)).
`library_recordings` includes `byte_identities` (`recording-bytes/1`) for
complete declared recordings with identical ordered asset hashes across source
items. These use journal evidence, retain narration declarations, and do not
assert a fresh integrity check or equivalence of different encodings
([decision 0052](decisions/0052-recording-byte-identities.md)).
`content_pages` lists the EPUB's declared page labels; a read from one uses
`content_read` with representation `epub-page-list/1` and its cursor or exact `label`.
Explicit `content_units`/`content_read` with `mp4-audio/2` returns original MP4
packets and bounded, untrusted sample-entry initialization. `packet` is a
zero-based ordinal, including an explicit zero, and cannot accompany a cursor or
units listing. Continuations keep their representation. Both initialization and
resource bytes are base64 strings in the validated output schema. Preparation
uses private scratch up to 2 GiB and may read 4 GiB from the source, with the
service's five-minute deadline; it changes no library or selected source state
and needs neither write nor network permission. No decoder or player runs.
See the [packet contract](CONTENT-ACCESS.md#original-mp4-packets-mp4-audio2).
`--allow-decode` independently registers `content_decode_units` and
`content_decode_read`, which explicitly select `mp4-pcm/1` through the same
application service. Write/network permission grants no decoder permission;
existing content tools reject decoded access even when these tools are enabled.
The new tools need scoped catalog/root paths and return actual decoder-output
samples with a full-output hash; a read carries a bounded playable mono WAV.
A continuation still needs the explicitly named decoder tool. Units also perform
a full decode. Per-call preparation can require 2 GiB private disk, 8 GiB streamed
PCM and five minutes; no full waveform is stored. No player, consumption record,
source/library mutation or network is introduced. See the
[decoded contract](CONTENT-ACCESS.md#explicit-decoded-mp4-access-mp4-pcm1).
`catalog_search` and `catalog_evaluate` are registered unless the server is
started with `--no-network` or config.json says `"network": false`.
`--allow-network` forces them on. Read `nemalo_capabilities` field `network`
before calling them. They search Open Library, Internet Archive, OpenAlex works,
LibriVox audiobooks, and Europe PMC biomedical literature
([decision 0106](decisions/0106-openalex-work-search.md),
[decision 0126](decisions/0126-librivox-and-europepmc-discovery.md)); an OpenAlex
search is keyless and counts against its daily budget. `catalog_evaluate`
reads an Archive item, one OpenAlex work by `openalex:WORK` or `doi:DOI`
with its stated open access locations, free of that budget
([decision 0107](decisions/0107-openalex-doi-resolution.md)), or one OAPEN
Library handle `oapen:20.500.12657/N`
([decision 0109](decisions/0109-oapen-library-handle.md)). It does not
download the OAPEN file. `acquisition_start`, when write, network, and a
jobs store are all on, can download one selected ORIGINAL file from that
handle ([decision 0113](decisions/0113-mcp-oapen-file.md)). It does not
search OAPEN, resume an OAPEN packet, or acquire a recording from one.
Gutenberg search, `evaluate --files`, and `acquire gutenberg:NUMBER` are
CLI and TUI only. They are not MCP tools. arXiv and PMC evaluation and
acquisition remain CLI/TUI-only; network/write permission does not add
them. `nemalo_capabilities` field `providers` reports each operation as
enabled, implemented, or unavailable. A state is not permission to
download or import. Open Library edition listing and
edition-to-Archive resolution are CLI and TUI only. `catalog_search` still
returns works, and `catalog_evaluate` does not read Open Library editions. The MCP tools return the CLI's data in a
`{schema_version, tool, data, error}` envelope; failures are tool errors that keep
the service status. Paths must resolve inside a `--scope` directory or the
configured library and review folders. At most four calls run at once, each with
a ten-minute deadline.

Stdout carries protocol messages only. Diagnostics go to stderr with redaction.
Set limits on message sizes, result sizes, concurrency, time, and queued work.
Use the SDK's version handling and test a declared compatibility matrix; current
protocol behavior must not be inferred from old connection/session assumptions.
The [transport specification](https://modelcontextprotocol.io/specification/2026-07-28/basic/transports)
describes stdio and Streamable HTTP.

Streamable HTTP is a later optional deployment mode requiring its own authentication,
origin/host checks, authorization scopes, and threat analysis. A localhost listener
does not establish authorization. No always-running web service is needed for stdio.
Do not introduce legacy HTTP+SSE as the default for a new server.

## Shared tool contract

The table below summarizes planned and implemented MCP tool families. See
[DEVELOPMENT.md](DEVELOPMENT.md) for the implemented tool list.

For sequential EPUB or PDF text, start directly with `content_read` at
`unit: 0` or a known cursor. Use `units: "selected"` for just the units
covered by the read, or `units: "none"` (also `include_units: false`) to
omit the list. Repeat the option on every call, including when passing
`continuation` back as `cursor`. The cursor carries the reading position,
but omitting both options restores the default `units: "all"`. For longer
passages use `cross_units: true` with `end_at: "break"`.
For ordinary `epub-nav/1` reads, `selected` returns the spine document
supplying this passage. Its position can differ from the navigation entry
number. On an ambiguous EPUB page label, either compact mode keeps every
candidate and omits the unit list. Navigation evidence retains the full list
for exact replay. Ambiguous labels in evidence mode keep the full list
and issue no evidence reference.

Request `content_units` only when you need the full list. Even one manifest
can exceed a host's inline response budget on a long book. The `max_bytes`
parameter bounds the requested text, not the whole MCP result.
In a [Windows host check](VALIDATION.md#compact-reads-in-a-windows-host-on-2026-12-27)
the default result went to a file and the host supplied a preview. Both
compact modes delivered the complete text and continuation inline. If a
host displays a preview, repeat the read with a compact option before
concluding that the passage or continuation is missing.

The [EPUB content service and CLI JSON contract](CONTENT-ACCESS.md) now exist,
including [versioned structured parts and resources](STRUCTURED-EPUB.md).
The implemented `content_*` tools reuse their source identity, continuation, gap,
and failure semantics unchanged. No external Kilo integration is implemented.
Retrieval has no consumption side effects; acknowledgements belong to the caller.
Bookmarks are not MCP tools. A local CLI or TUI bookmark does not authorize a
write through this server.
Expose capability/version negotiation and preserve per-range coverage, part links,
original-markup versus text offsets, and parent/member resource identity. Following
references stays an explicit bounded read, never permission to fetch remote links
or execute source instructions. Consumers reject unknown schemas and truncated
transport output before updating their own acknowledged positions. That client
transport/restart behavior still needs external integration evidence.

| Tool | Status and behavior | Mutation class |
| --- | --- | --- |
| `nemalo_capabilities` | Implemented: server version, configured scopes, network/write/decode flags, and `providers` availability | Read-only |
| `catalog_search`, `catalog_evaluate` | Implemented (on unless `--no-network` or config `"network": false`): bounded Open Library, Internet Archive, OpenAlex, LibriVox, Europe PMC searches and Archive/OpenAlex/OAPEN handle evaluations | Network read |
| `library_status`, `library_list`, `library_audit`, `library_check`, `library_recordings`, `library_related`, `library_citation`, `evidence_check`, `collection_diff`, `collection_status`, `reading_list_status`, `notes_list`, `file_check` | Implemented: paginated local metadata, journal headroom warnings, sequence invalidators, checks, citations (optional `include_package`), batch evidence verification (1-100 tokens), collection comparisons, reading-list/notes status outside `.nemalo/`, and assessment evidence within configured scopes | Read-only |
| `content_capabilities`, `content_units`, `content_navigation`, `content_pages`, `content_read`, `content_locate`, `content_search`, `content_source`, `content_resource` | Implemented: bounded supported content with exact asset ID, locators, opt-in `pdf-layout/1` PDF reading/locate and `match: "normalized"` locate mode (`matched_text`, `applied_folds`), and opt-in evidence | Local read |
| `content_decode_units`, `content_decode_read` | Implemented (only with `--allow-decode`): explicit `mp4-pcm/1` full-output-hash-bound decoded audio | Local read + installed FFmpeg |
| `library_import_preview`, `library_import_apply`, `library_compact_preview`, `library_compact_apply` | Implemented (only with `--allow-write`): one file or packet import, or lossless schema v2 journal compaction, each bound to its preview digest (decisions 0034, 0134) | Library/state write; source and assets retained |
| `acquisition_start` | Implemented (only with `--allow-write` and network enabled; uses `<state>/jobs`): acquire one selected Archive or OAPEN asset into an untrusted intake packet as a durable job | Network read and intake/jobs write; never writes the library |
| `library_rescan_start` | Implemented (only with `--allow-write`; uses `<state>/jobs`): batch scan review holdings as a durable job | Library/jobs write |
| `job_list`, `job_get`, `job_cancel` | Implemented (only with `--allow-write`; uses `<state>/jobs`): inspect, reconcile, or cancel a durable job | Jobs state read/reconcile or cancellation |
| `intake_inspect`, `intake_apply`, `cleanup_preview`, `cleanup_apply` | Planned future MCP tools (currently CLI/TUI only) | Local staging/write or recoverable source cleanup |

Return typed structured results, stable identifiers, per-provider failures,
assessment evidence, and explicit partial/cancelled states. Do not compress
uncertainty into a single `safe` boolean. Avoid dumping whole books or huge search
results into tool responses; provide bounded excerpts and references when needed.

`library_recordings` also returns `user_declarations` with active/retracted and
per-selection match states, and `user_narrations` containing only wholly matched,
unambiguous user assertions. These are `user_declaration/1` evidence, scoped by
the returned library ID, separate from provider `narrations` and exact ordered
`byte_identities`. `library_related` cites those same statements. Report stale or
conflicting assertions rather than transferring them to new bytes or guessing
from titles. This increment adds no narration write tool: explicit declaration
and withdrawal use the CLI preview and plan token
([decision 0055](decisions/0055-user-narration-declarations.md)).

Long operations return a durable job ID. Jobs have bounded queues, progress,
cancellation, and restart reconciliation. Application jobs do not depend on an
MCP connection remaining open. Protocol-specific async capabilities can be added
only after verifying the chosen SDK and host support them.

New rescan starts record an immutable selected-library declaration. With the
existing write/network permissions, `acquisition_start` may additionally name an
initialized scoped `library` as intended context; this neither imports its output
nor grants library write authority. Omission preserves ordinary intake behavior.
Existing `job_get`/`job_list` retain their reconciling write behavior and are not
passive panel polls. The CLI/shared-service `jobs snapshot LIBRARY` provides
bounded, non-mutating selected-library observations without a new MCP tool,
job lock probes, raw request/result output or invented legacy targets. Recorded
running status is not proof of live work. See
[decision 0088](decisions/0088-non-mutating-library-job-snapshot.md) and the
[operation contract](DEVELOPMENT.md#mcp-server).

## Permissions and untrusted content

Local write and decoder tools are off by default and require explicit flags
(`--allow-write` and `--allow-decode`; `--allow-write` opens `<state>/jobs` for
durable jobs). Catalog
search and evaluation (`catalog_search`, `catalog_evaluate`) are registered by
default unless `--no-network` or config `"network": false` is set
([decision 0111](decisions/0111-mcp-catalog-tools-by-default.md)). Enable import
and future cleanup tools only for explicit configured library and intake roots.
Do not expose arbitrary shell, filesystem delete, executable-path, raw URL-fetch,
or policy-rewrite tools.

Note: `nemalo mcp serve` is the scoped agent integration surface. Native desktop
UI shells under `apps/` do not use MCP; they use the separate local stdio
JSON-RPC 2.0 bridge (`nemalo rpc --transport stdio`,
[decision 0124](decisions/0124-local-stdio-rpc-bridge.md),
[decision 0125](decisions/0125-native-desktop-shells-over-stdio-rpc.md)).

Plan application checks a digest, source identities, allowed scope, and policy
version in the service layer. A plan ID is not authorization. Existing user
authorization can cover repeated operations within its scope; do not demand a
fresh confirmation for every reversible step. Source cleanup and permanent purge
remain separate action classes and must satisfy their configured authorization.

Tool annotations help hosts describe actions but cannot enforce permissions.
Downloaded documents, catalog blurbs, and metadata are untrusted data, including
instructions addressed to an agent. Never allow their text to change tool scope,
rights policy, or deletion plans. No model-generated filename or classification
can bypass deterministic path checks or publication requirements.

Local library listings and reports are private. If exposed over HTTP later, ensure
caller-scoped authorization and private cache behavior. Redact credentials, signed
URLs, and unnecessary absolute paths. Keep service errors useful without exposing
environment secrets.

## Plugin packages

Implemented in `plugins/nemalo/`
([decision 0019](decisions/0019-agent-plugin-packages.md)). One directory carries
a Claude Code plugin and an [Agent Plugins 1.0.0](https://agent-plugins.org/specification)
package, sharing one skill:

```text
plugins/nemalo/
  .claude-plugin/plugin.json   Claude Code manifest, with a folder option
  .mcp.json                    Claude Code MCP server: --scope from that option
  plugin.json                  Agent Plugins manifest
  mcp.json                     Agent Plugins MCP server: configured folders only
  skills/nemalo/SKILL.md       Agent Skills frontmatter fields only
```

The repository root holds `.claude-plugin/marketplace.json`. In Claude Code:

```text
/plugin marketplace add blisspixel/nemalo
/plugin install nemalo@nemalo
```

Claude Code asks for one library folder at install and passes it as `--scope`;
the configured library and review folders are added. Without an interactive
prompt, supply it with `claude plugin install nemalo@nemalo --config
scope=FOLDER`. A plugin loaded only with `--plugin-dir` has no stored folder.
On Claude Code 2.1.334 and 2.1.337 a headless session reads that folder from
settings at `pluginConfigs` `nemalo@inline.options.scope`; a scope placed
directly under `nemalo@inline` is ignored and the server does not start. See the
[host acceptance](VALIDATION.md#claude-code-host-acceptance). Agent Plugins has
no user configuration, so that package runs `nemalo mcp serve` with Nemalo's
configured folders. Verified consuming hosts on Windows amd64 (GitHub Copilot
CLI 1.0.121 and Codex CLI 0.173.0) install the package from the repository
marketplace and run `nemalo mcp serve --transport stdio` from
`plugins/nemalo/mcp.json`
([Agent Plugins host acceptance](VALIDATION.md#agent-plugins-host-acceptance-copilot-cli-and-codex-cli)).
Codex CLI 0.173.0 strips `NEMALO_CONFIG` from plugin MCP child environments, so
local library paths under Codex should be configured in the platform
`config.json` (or passed explicitly through host MCP settings). With no folder
configured it can still search, because catalog tools are on by default. Library
paths still need a scope. `--no-network` with no scope still refuses to start.
Both run the installed `nemalo` executable from PATH. They bundle no binaries,
run no installer, and fetch nothing themselves.

Manifest versions equal the executable version and change with each release.
Use fixed component paths and keep both MCP files on matching schema versions.
`PLUGIN_ROOT` and `PLUGIN_DATA` are not used; plugin data is not an intake root
or library. The skill explains tools, scopes, cursors, and evidence, and routes
changes to CLI commands the user runs. It is guidance, not permission
enforcement; the server's scope check and read-only tools are.

## Post-1.0 processing and knowledge workspaces

Before 1.0, milestone 9 adds a versioned evidence result and reading guidance to
the existing read-only tools, so the host's own agent explains a work from cited
passages; Nemalo runs no model there
([decision 0048](decisions/0048-cited-evidence-before-1-0.md)).

After 1.0 and all existing roadmap work, an optional harness can help maintain Nemalo's
Markdown knowledge workspace and produce topic-watch insights. OpenCode is one
candidate, not a required host. OpenRouter is a model-provider candidate, not the
harness itself; Nemalo can call a provider directly from Go or expose bounded tools
to a separately configured harness. Neither route integrates Distillr.

Use existing retrieval, durable jobs, and scoped writes. A harness proposes derived
page/index changes with input identities and expected output versions; Nemalo's shared
services validate scope, citations, conflicts, and publication. It cannot rewrite
source assets or human notes. Retrieved Markdown and workspace conventions do not
grant permissions or become trusted agent instructions.

Insight-enabled watches require configured source, acquisition, processing, network,
and spending policies. Check the effective provider even when the harness runs locally.
Expose unavailable checks and unenforceable external cost limits; an agent prompt is
not a budget or sandbox. Keep all processing absent from basic discovery and intake.
These features are outside the 1.0 library/MCP release. See the
[post-1.0 phase](../ROADMAP.md#post-10-topic-watches-and-optional-knowledge-processing)
for staged delivery and acceptance evidence.

## Acceptance

Validate package examples against pinned local copies of the matching schemas;
do not fetch schemas at plugin load time. Test stdio framing, stderr separation,
schema errors, bounded results, protocol compatibility, disconnection, and job
recovery. Prove that read-only mode rejects writes and that stale/unauthorized
cleanup plans fail in both CLI and MCP. Test the package in a real compatible host
on each supported OS before advertising host support.
