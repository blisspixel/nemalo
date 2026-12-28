# Formats and compatibility

This is the consolidated list of everything Nemalo writes to disk or exchanges
with other programs, with its version and how it is read. It is the contract the
1.0 release freezes ([roadmap stage 6](../ROADMAP.md#order-of-work-to-10)). Until
then it describes current behavior and may still change by addition. The policy
is [decision 0096](decisions/0096-on-disk-compatibility-policy.md).

## Compatibility policy

- Every Nemalo-written record or file carries a version; current ones are all 1
  unless listed otherwise. A reader accepts only versions it knows and refuses
  others without changing bytes.
- Formats change by addition. A newer Nemalo opens older libraries in place,
  without migration: a library written by the `0.1.0-alpha.2` release is a
  committed test fixture that every build must open, verify and keep using.
- An older Nemalo refuses newer control files and record versions. From this
  release on, that refusal says a newer Nemalo may have written them; other
  malformed state keeps the plain review refusal.
- Identifiers below never change meaning. Changed rules get a new identifier,
  and earlier ones stay selectable with valid continuations.

## Library folder

| Path | Contents | Version | Read |
| --- | --- | --- | --- |
| `.nemalo/writer.lock` | Empty file held with an OS lock by the one writer | none | must exist; never remove it to release a writer |
| `.nemalo/journal.jsonl` | Two initialization records: library identity | 1 or 2 | strict ([0006](decisions/0006-library-control-state.md), [0134](decisions/0134-journal-compaction-and-v2-capacity.md)); version 2 unlocks 64 MiB operations and 128 MiB holdings caps |
| `.nemalo/operations.jsonl` | Import/rescan intent/completed records, or v2 `checkpoint` and `compact_intent` | 1 or 2 | strict ([0009](decisions/0009-managed-epub-import.md), [0134](decisions/0134-journal-compaction-and-v2-capacity.md)) |
| `.nemalo/holdings.jsonl` | Resolved holdings: hash, format, status, verified container metadata, and packet sources (including additive `declared_titles`, `declared_creators`, `declared_dates`, [0142](decisions/0142-source-declared-holding-metadata.md)) | 1 or 2 | strict |
| `.nemalo/cleanup.jsonl` | Cleanup, restore and purge records | 1 | strict ([0022](decisions/0022-recoverable-source-cleanup.md)) |
| `.nemalo/bookmarks.jsonl` | Explicit bookmark events; exists only once enabled | 1 | strict ([0027](decisions/0027-explicit-local-bookmarks.md)) |
| `.nemalo/narrations.jsonl` | User narration declarations and withdrawals | 1 | strict ([0055](decisions/0055-user-narration-declarations.md)) |
| `assets/sha256/<2 hex>/<hash>.<format>` | Stored bytes, named by SHA-256 | layout | verified by `library check` |
| `cleanup/<hex>/files/<path>` | Held source copies from a cleanup | layout | bound to the manifest |
| `cleanup/<hex>/manifest.json` | Cleanup entries and plan digest | 1 | canonical, version checked, hash bound to its journal record |
| `cleanup/<hex>/purge-<n>.json` | Purge plan; version 2 adds archive groups | 1 or 2 | canonical; 1 must have no groups, 2 must have them |

Strict means: canonical JSON lines only, no unknown or duplicate fields, exact
sequence and identity checks, and refusal with the library left for review. Any
other entry in `.nemalo` is refused. Temporary names beginning `.nemalo-` or
`nemalo-` are private working files.

## Intake packets and other files

| File | Contents | Version | Read |
| --- | --- | --- | --- |
| Packet `intent.json` | The exact acquisition request | 1 | other versions are not resumed |
| Packet `transfer.json` | Validator and progress for byte resume | 1 | other versions are not resumed |
| Packet `receipt.json` | Completed transfer, checks and scan | 1 | above 1 refused as possibly newer; missing refused as not Nemalo intake |
| Packet `content.<format>` | The downloaded bytes | none | hashed against the receipt |
| `recording-intent.json`, `recording.json` | Whole-recording intent and result | 1 | other versions are retained, not imported |
| Quarantine `<UTC>-<hash>/<name>.quarantined` | A detected download, never executed | none | not read by Nemalo |
| `config.json` | `schema_version` (optional), `library`, `review`, `gutenberg_catalog`, `on_detection`, `covers`, `theme` (`system`, `light`, or `dark`), `network` (optional boolean), `quiet` (optional boolean) | 1 (absent means 1) | higher refused as possibly newer; unknown fields refused; written only by the user; absent `network` means MCP catalog tools are on, `quiet` compacts repeated boilerplate notices ([0141](decisions/0141-quiet-compact-output-mode.md)), and an older Nemalo refuses a file that contains a newer optional field ([0111](decisions/0111-mcp-catalog-tools-by-default.md), [0122](decisions/0122-selective-color-themes-and-guided-reading.md)) |
| Catalog snapshot (user-named) | Byte identities of an explicit root | 1 | strict ([0004](decisions/0004-portable-library-snapshots.md)) |
| Collection file (user-written) | Exact selections | 1 | strict ([0050](decisions/0050-collections.md)) |
| Bookmark export | `kind` `nemalo-bookmarks/1` | 1 | unknown fields refused |
| Reading list | User-chosen JSON outside `.nemalo/`, `schema` `nemalo-reading-list/1` | 1 | strict outside `.nemalo/`, zero write exposure via MCP ([0128](decisions/0128-local-reading-list-and-provider-handoffs.md)) |
| Reading notes | User-chosen JSON outside `.nemalo/`, `schema` `nemalo-reading-notes/1` (imports Libby Reading Journey, `koreader_json`, or portable batch) | 1 | strict outside `.nemalo/`, zero write exposure via MCP ([0129](decisions/0129-open-loan-assessment-and-exported-reading-notes.md), [0136](decisions/0136-koreader-notes-and-tui-lists.md)) |
| Narration declaration input | `schema` `narration-declaration/1` | 1 | strict |
| Job journals `<state>/jobs/<id>.jsonl` with `.lock`, `.cancel` | Durable MCP jobs | 1 | strict for writer and passive snapshot; a torn final line is tolerated ([0045](decisions/0045-durable-mcp-jobs.md), [0098](decisions/0098-settle-remaining-format-items.md)) |
| Job library context | `nemalo-job-library/1` | 1 | jobs without it are omitted from snapshots ([0088](decisions/0088-non-mutating-library-job-snapshot.md)) |
| Desktop UI preferences `<config>/desktop-prefs.json` | Explicit native desktop UI settings only (`theme_mode`, `font_size`, `measure_index`, `rate_wpm`, `last_library_path`); stores zero reading history, positions, or bookmarks | 1 | written only on user UI changes in `apps/windows`, `apps/macos`, and `apps/linux`; malformed or invalid values fall back to safe defaults ([0125](decisions/0125-native-desktop-shells-over-stdio-rpc.md)) |
| Release trust bundle (caller-provided) | `schema` `nemalo-release-trust/1`: `repo`, optional `min_version`, bounded UTC FIPS 204 ML-DSA keys, and `revoked_key_ids` | 1 | strict unknown-field refusal via regular non-link file loaded for `nemalo update --trust-bundle FILE` ([0144](decisions/0144-post-quantum-release-verification-profile.md)) |
| Detached release signature (`<archive>.pqsig.json`) | `schema` `nemalo-release-sig/1`: signed repo/version/goos/goarch/archive/digest/key metadata plus ML-DSA signature under context `nemalo-release-pq/1` | 1 | strict unknown-field verification required only when `--trust-bundle FILE` is supplied ([0144](decisions/0144-post-quantum-release-verification-profile.md)) |

Intake reads take only the fields they need, so the version, not unknown-field
refusal, gates compatibility there.

## Envelopes

- CLI `--json`: `{"schema_version":1,"command":...,"action":...,"status":"ok"|"error","data":...,"notice_ids":...,"error":...,"error_code":...,"error_message":...}`.
  `action`, `status`, `notice_ids` (populated when `--quiet` / `-q` or `config.quiet`
  compacts registered standing boilerplate from `limitations` arrays,
  [0141](decisions/0141-quiet-compact-output-mode.md)), `error_code`, and
  `error_message` are additive within schema version 1; `error` retains the raw
  error string while `error_message` carries the plain single-line sentence.
- CLI `error_code` values:

  | Code | Exit | Meaning |
  | --- | --- | --- |
  | `invalid_usage` | 2 | Unknown command/action, bad flag, missing/extra argument, or out-of-range flag |
  | `config_error` | 2 | Unreadable, malformed, or invalid configuration file or setting |
  | `terminal_required` | 2 | `tui` or `read` invoked without an interactive terminal |
  | `missing_library` | 1 | Explicit or configured library directory does not exist |
  | `not_initialized` | 1 | Directory exists but has not been initialized with `library init` |
  | `not_found` | 1 | Missing file, asset, bookmark, job, or release |
  | `invalid_cursor` | 1 or 2 | Malformed, mismatched, or stale continuation or reference token |
  | `budget_exceeded` | 1 | Content, inventory, or transfer limit exceeded |
  | `journal_full` | 1 | A bounded control journal under `.nemalo/` is at capacity; existing records were preserved |
  | `unsupported` | 1 | Unsupported format, representation, or extraction |
  | `changed_source` | 1 | Source/stored bytes changed or preview plan digest no longer matches |
  | `busy` | 1 | Library or acquisition lock held by another process |
  | `needs_review` | 1 | Corrupt control state, review findings, or unverified state |
  | `cancelled` | 1 | Caller cancellation or operation deadline reached |
  | `network_error` | 1 | Provider HTTP, transport, or rate-limit failure |
  | `permission_denied` | 1 | Filesystem permission or scope/containment refusal |
  | `operation_failed` | 1 | Other operational failure |
- MCP tools: `{"schema_version":1,"tool":...,"data":...,"error":...}`
  ([0014](decisions/0014-read-only-mcp-server.md)). Capabilities report the
  executable version, which plugin manifests repeat, and `providers`
  (`schema_version` 1) names which provider operations this server will run
  ([0113](decisions/0113-mcp-oapen-file.md)).
- Local desktop stdio JSON-RPC 2.0 (`nemalo-rpc/1`, `nemalo rpc --transport stdio`,
  [0124](decisions/0124-local-stdio-rpc-bridge.md)): newline-delimited JSON-RPC
  2.0 frames over private stdin/stdout pipes (2 MiB maximum request line, zero
  TCP sockets). Standard error codes `-32700` (parse error), `-32600` (invalid
  request), `-32601` (method not found), `-32602` (invalid params), and `-32603`
  (internal error), plus Nemalo codes `-32001` (operation failed), `-32003`
  (network disabled), and `-32004` (`journal_full`, control journal capacity
  reached).
- `library.State` (`library status`) and `library.LibraryCheck` (`library check`)
  also include additive `journals` entries reporting `bytes`, `limit_bytes`,
  `percent`, `warning` (`true` at 90% or above capacity), `estimated_remaining`,
  and `assumed_record_bytes` for `operations.jsonl`, `holdings.jsonl`,
  `narrations.jsonl`, and `bookmarks.jsonl`
  ([0133](decisions/0133-journal-headroom-and-typed-capacity-refusal.md)).
- Result payloads inside `data` carry their own `schema_version` 1. `library.ImportResult` also includes additive `write_outcome` (`preview`, `not_completed`, `written`, `no_op_already_held`) alongside capability `durability`. Within a
  version their fields are only added; the field contract test in
  `internal/contract` fails on any removed, renamed or retyped field
  ([decision 0097](decisions/0097-versioned-field-contract.md)).

## Identifiers

| Kind | Identifiers |
| --- | --- |
| Representations and extractors | `epub-text/1` (`nemalo.epub.text/1`), `epub-text/2` default (`nemalo.epub.text/2`), `epub-structure/1` and `epub-source/1` (`nemalo.epub.structure/1`), `epub-nav/1`, `epub-page-list/1`, `pdf-text/1` (`nemalo.pdf.text/1`), `pdf-layout/1` (`nemalo.pdf.layout/1`), `mpeg-audio/1` (`nemalo.mpeg.frames/1`), `mp4-audio/1` (`nemalo.mp4.samples/2`), `mp4-audio/2` (`nemalo.mp4.packets/1`), `mp4-pcm/1` (`nemalo.ffmpeg.pcm/1`). See [content access](CONTENT-ACCESS.md). |
| Continuations | Content cursor (base64url JSON, version 1; no `representation` means `epub-text/1`; optional `max_bytes`, `cross_units`, `end_at`), passage search cursor (base64url JSON, version 1, `content search`, [0114](decisions/0114-library-passage-search.md)), `mp4pcm1:` decoded-audio cursor, [`nemaloevidence3:`](decisions/0145-replayable-content-selections.md) (portable extended selections), `nemaloevidence2:` (portable) and `nemaloevidence1:` (original path) evidence references |
| Result schemas | `nemalo-evidence/1` (additive `selection.units`, `selection.cross_units`, `selection.end_at`), `nemalo-evidence-check/1`, `nemalo-citation/1` (additive `accessibility`), `nemalo-compact/1`, `holding-metadata/1`, `recording-manifest/1`, `recording-bytes/1`, `nemalo-job-snapshot/1`, `user_declaration/1`, `nemalo-reading-list-status/1`, `nemalo-reading-list-change/1`, `nemalo-reading-list-open/1`, `nemalo-notes-import/1`, `nemalo-notes-list/1`, `nemalo-notes-remove/1` |
| Plan digests | `nemalo-import-plan/2`, `nemalo-compact-plan/1`, `nemalo-purge-plan/1` and `/2`, `nemalo-archive-leaves/1`, `narration-plan/1`, `collection-acquire/1`, `nemalo-notes-import-plan/1`; the cleanup plan digest has no tag and its construction is frozen, because manifests record it |
| Cleanup proofs | `archive-tree/1`, `/2`, `/3`, `rar5-frames/1`, `rar4-frames/1`, `rar5-set/1`, `rar4-set/1`, `rar5-old-set/1`, `rar4-old-set/1`, `zip-stream/1`, `zip-segments/1`. Unknown proofs retain bytes. See [architecture](ARCHITECTURE.md). |
| Acceptance reports | `nemalo-native-check/1`, `nemalo-terminal-check/1`, `nemalo-cross-edition-check/1`, `nemalo-rpc-check/1`, `nemalo-installed-tools-check/1` (tooling only) |
| State IDs | `library:`, `operation:`, `cleanup:`, `bookmark:`, `job:`, `rl:`, `notes:` followed by 32 hex digits |
| Selected PMC sources | `pmc:PMCnumber.N` binds the explicitly selected distributed version; the file is `PMCnumber.N.pdf`. Existing receipt and holding source fields carry these values, and declared DOI/PMID values normalize into managed holding `Source.Identities` so PMC papers participate in `library citation` and `library related` (including multi-version `pmc:PMCnumber` grouping). Version objects can change, so the source ID is not byte identity. No new record schema or collection selection is introduced ([0100](decisions/0100-pmc-selected-article-versions.md)). |
| Selected OAPEN sources | `oapen:20.500.12657/N` binds one Library handle. The selected ORIGINAL file keeps its declared name. Existing receipt and holding source fields carry these values, and declared `oapen.identifier.doi`/`isbn` and `dc.identifier.doi`/`isbn` values normalize into managed holding `Source.Identities` for `library citation` and `library related`. No new record schema is introduced ([0109](decisions/0109-oapen-library-handle.md)). |

## Freeze status

No item is left unsettled ([decision 0098](decisions/0098-settle-remaining-format-items.md)).
The 1.0 release candidate declares this document frozen; until then it may
change only by addition under the policy above.
