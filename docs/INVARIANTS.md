# Subsystem invariants and decision index

This reference records subsystem boundaries and decision constraints moved out
of `AGENTS.md` so instruction files stay concise. Source, tests, and the linked
decision records in `docs/decisions/` remain authoritative.

## Application seams

- Shared operations live in `internal/app`; CLI, JSON, TUI, MCP, and local
  stdio RPC (`internal/rpc`) call those services and share `internal/present`.
  Never move domain policy into a TUI update handler, an MCP handler, or a
  native desktop UI shell under `apps/` (decisions 0124, 0125).
- Provider networking is in `internal/discovery`; read-only root-scoped
  inventory is in `internal/inventory`; configuration is in `internal/config`;
  verification logic is tested in `internal/verify`.
- `internal/safeio` owns capability-bound roots and existing-file opens;
  `internal/textsafe` owns JSON and generated-prose escaping (decision 0008).
  Preserve parent aliases, opened-identity checks, lifetime compressed-reader
  budgets, and parse-equivalent escaping; never reopen a validated pathname for
  later sensitive use.

## Inventory, providers, and acquisition

- Inventory reads no file bodies by default. `inspect --par2` (decision 0059)
  opts into bounded metadata reads through the same opened handle and budgets as
  hashes. Adding `--verify-par2` (decision 0127, refused without `--par2`) adds
  bounded IFSC parsing and read-only companion verification strictly within the
  single directory holding the PAR2 set, rejecting path traversal, C0/C1 and
  Unicode bidi controls, trailing dots/spaces, Windows reserved device names,
  and non-regular entries. Conflicting IFSC packets or slice verification limits
  yield `not_verified` and incomplete status rather than verified. Set IDs and filenames remain untrusted declarations, MD5
  and CRC32 are format checksums only (never security identities), parity
  recovery slices stay unread, no auto-repair runs, and recovery material stays
  preserved.
- Provider adapters share the metadata HTTP client in `internal/discovery`
  (decisions 0005, 0126): fixed hosts, checked direct destinations, bounded
  JSON, and quota handling. Source evaluation and discovery search (`openlibrary`,
  `archive`, `openalex`, `librivox`, `europepmc`, local `gutenberg`) are
  declaration evidence, never file rights, safety, or write authorization.
- Gutenberg search and catalog evaluation read a local `pg_catalog.csv`
  (decision 0028); do not query `www.gutenberg.org` or download ebook bodies
  from it. `catalog fetch gutenberg` downloads that CSV. `evaluate --files` and
  `acquire gutenberg:NUMBER --file NAME` fetch one bibliographic record and one
  pinned EPUB from `gutenberg.pglaf.org` only (decision 0029), with no host
  fallback and no Gutenberg MCP tool. OpenAlex single-work evaluation also
  recognizes `oapen:` identifiers and offers deterministic `oa-N-<host>.pdf`
  candidates on a fixed 32-host OA allowlist when `is_oa: true`, a recognized
  open license, and an `https://` `pdf_url` are declared; direct `doi:` /
  `openalex:` acquisition enforces redirect allowlists, non-PDF `Content-Type`
  refusal, and `%PDF-` header checks (decision 0140).
- arXiv (decision 0047): explicit `arxiv:IDvN` only, `export.arxiv.org` and
  `oaipmh.arxiv.org` only, one request every three seconds, no search or MCP
  tool, and a latest-version license never applies to an older version.
- Collections (decision 0050) are user files of exact selections; holdings are
  their only resolved record, and `collection acquire` reuses the acquire
  service per item.
- Bounded collection harness (`internal/collection`, `cmd/collection`,
  `collections/foundations.json`): keep downloaded validation content and local
  reports outside the checkout. Reuse shared transfer and assessment blocks
  rather than growing a second policy.
- Selected acquisition (`internal/acquisition`) shares `internal/transfer` and
  the checked file HTTP adapter (decision 0007): fresh evaluation, exact
  selection, exclusive packets, synced intent, retained failures, and untrusted
  status. Recordings reuse packet code per track (decision 0018) and only reuse
  a receipt-complete rehashed track. Byte resume (decision 0023) continues only
  matching strong-ETag bytes and verifies the whole file.

## Assessment, scanners, and managed library state

- File/container checks live in `internal/assessment`; installed antivirus lives
  in `internal/scanner` (decision 0012). Keep measured facts, semantic
  completeness, scanner opt-in, cloud-policy disclosure, and snapshot/hash
  binding separate; no remediation, and missing/incomplete scans are never
  clean. Do not use `clamdscan`: daemon limits can report a partially scanned
  file as OK.
- Portable snapshots, holdings, audits, library identity/init/status, and OS
  locks live in `internal/library` (decisions 0004, 0006). Keep explicit audit
  roots, exclusive outside-root outputs, all duplicate locations, retained
  corrupt state, canonical records, and OS-held locks. The initialization
  journal stays two records; managed operations use intent/completed pairs, and
  every writer completes a trailing rescan intent before its own work. Do not
  remove a lock file to bypass an active writer. Library journals enforce fixed caps
  with typed `ErrJournalFull` (`journal_full` / RPC `-32004`), report `journals`
  headroom (`estimated_remaining`, `assumed_record_bytes`, `>= 90%` warnings) in
  `library status` and `library check`, and preserve existing records on refusal
  (decision 0133). Preview-first `library compact` atomically deduplicates
  `holdings.jsonl`, upgrades `journal.jsonl` to schema version 2 (64 MiB ops,
  128 MiB holdings), writes SHA-256-bound `checkpoint` records with
  `compact_intent` recovery, refuses older v1 executables at `journal.jsonl`
  line 1, and accelerates warm reads via a SHA-256-keyed LRU parse cache
  (decision 0134). Packet imports record bounded `declared_titles`,
  `declared_creators`, and `declared_dates` on `Source` provenance without
  mutating verified container `Holding.Titles`, allowing `library list --query`
  and TUI cards to find and label source-declared metadata (decision 0142).
- User narration statements live in `.nemalo/narrations.jsonl` (decision 0055):
  exact held recording selections and `recording-bytes/1` identities with one
  synced declaration or withdrawal fact. Keep user assertions, provider evidence
  (LibriVox-only), and byte equality distinct; writes require a preview plan.
- User reading lists (`nemalo-reading-list/1`, decision 0128) and imported
  reading notes (`nemalo-reading-notes/1`, decision 0129) live in explicit
  user-chosen files strictly outside `.nemalo/`, `assets/`, and `cleanup/`,
  enforcing `safeio` symlink/reparse containment and zero write exposure via
  MCP (read-only `reading_list_status` and `notes_list` only). External
  handoffs never match local holdings by title or perform implicit network or
  credential operations; reading notes accept Libby Reading Journey,
  `koreader_json` (ignoring private device paths/hashes), and portable batches
  linking only by uniquely corroborated edition identifiers (`isbn:`/`doi:`), and
  the TUI exposes read-only `Reading list` and `Notes` steps without opening
  external links (decisions 0129, 0136). Adobe ACSM fulfillment stubs (`acsm`)
  remain non-importable protected loan stubs (`protected_loan_stub_acsm`).
- `library check` (decision 0024) is read-only and never repairs.
- Readers and players receive verified copies (`library open`/`export`), never
  stored files, launched only via `internal/launch` argument arrays
  (decision 0016).

## Archive staging, cleanup, and purge proofs

- Archive extraction lives in `internal/staging` (decisions 0017, 0043, 0046,
  0056, 0057, 0058): flat indexed staging names, never member paths; RAR and 7z
  only through an installed 7-Zip by exact name to stdout; one archive staged at
  a time; account for every member and every entry beside a packet; ingest
  reuses Import without claiming archive-wide atomicity.
- Shared `assessment.OpenZIP` bounds directory parsing, ZIP64 count-driven
  preallocation, and lifetime compressed reads; retain EPUB's tighter budgets.
- Nested intake (`staging.ExtractTree`, decision 0058) enforces four archive
  levels and shared budgets across failed attempts, reader work, diagnostic
  stdout/stderr, subprocess calls, and deadlines, with exact chain provenance
  distinct from literal `!/` names.
- Source cleanup (`library/cleanup.go`, `restore.go`, decision 0022) moves only
  held, verified bytes via verified copy, hard-link publish, then source
  removal; resumes from the recorded manifest; never replaces on restore.
  `library/purge.go` (decision 0041) removes held copies through its own
  previewed plan and manifest; receipts and intents stay.
- Every cleanup proof requires complete physical/output coverage, verified held
  leaves, exact source snapshot bindings, shared 16 MiB proof-read and 64 GiB
  source-hash budgets, fresh whole-source purge re-verification, and immutable
  partial recovery. Unknown proofs retain bytes; known malformed bindings stop
  before any independent removal; raw restore never replaces targets.
- Versioned proof IDs keep their exact scopes:
  - Plain ZIP: `staging.ZIPAccounted` (decision 0060).
  - Split ZIP byte chunks and disk segments: `zip-stream/1`, `zip-segments/1`
    (decisions 0061, 0062).
  - Nested ZIP/7z trees and all new 7z moves: `archive-tree/1` (decisions 0051,
    0063, 0065).
  - Standalone RAR5 and RAR4: `rar5-frames/1`, `rar4-frames/1` (decisions 0064,
    0066, 0067, 0068, 0069, 0070).
  - Trees with covered standalone RAR nodes: `archive-tree/2` (decisions 0071,
    0072).
  - Modern root RAR5 and RAR4 volume sets: `rar5-set/1`, `rar4-set/1`
    (decisions 0073, 0074, 0075, 0076).
  - Old-name root RAR4 and RAR5 volume sets: `rar4-old-set/1`, `rar5-old-set/1`
    (decisions 0077, 0078, 0079).
  - Nested volume-set trees: `archive-tree/3` (decisions 0080, 0082).
  - Historical RAR-named or unversioned 7z entries without a supported proof
    cannot resume cleanup or purge; retain their bytes for restore.

## Content access, terminal reading, and MCP

- Source-bound retrieval lives in `internal/content` (see
  `docs/CONTENT-ACCESS.md`). Preserve stateless offline reads, exact-byte and
  extractor-bound references, explicit unsupported units, no silent continuation
  skips, and no inferred consumption. `content.DerivationCache` (decision 0130)
  reuses immutable derived extraction structures only after verifying stored
  file bytes and SHA-256 on every request. Portable `nemaloevidence2:` and
  [`nemaloevidence3:`](decisions/0145-replayable-content-selections.md) tokens
  retain backward-compatible `nemaloevidence1:` verification, deterministic
  `stale_binding` failures, and offline batch `evidence_check` without opening
  bodies (decision 0131). Opt-in `library citation --package` /
  `include_package` projects verified EPUB OPF/Accessibility 1.1 or PDF catalog
  XMP/Info `/Author` declarations (never PDF file timestamps or audio ID3 tags)
  while keeping default exports journal-only (decisions 0132, 0135).
- Default EPUB representation is `epub-text/2` (decision 0011); derive plain
  text from the structured extractor, extract large XHTML members past 1,024
  non-gap elements using 4,096 gap and 65,536 anchor caps while keeping
  `representation_id` and `part:N` IDs stable (decision 0137), allow up to
  16,384 parts per member in `epub-structure/1`, keep earlier representations
  selectable and continuations valid, skip dangling spine `itemref` entries
  lacking a manifest item during content reads only while enforcing all
  container/XHTML/encryption checks and explicitly surfacing skipped-spine
  limitations plus `searched_with_gaps` coverage (decision 0143), and allocate
  a new extractor ID when rules change.
- `content locate` defaults to exact byte-literal matching and supports opt-in
  `--match normalized` (folding case, whitespace, quotes, dashes, soft hyphens,
  and line-end hyphens while returning exact UTF-8 byte spans, `matched_text`,
  and `applied_folds`, decision 0139).
- Standing notice compaction (`--quiet` / `-q`, `NEMALO_QUIET`, `config.quiet`,
  decision 0141) is stateless and matches only registered standing boilerplate
  while always preserving findings, warnings, stale bindings, retractions,
  errors, and any non-standing limitation prose.
- Declared EPUB contents are `epub-nav/1` (decision 0026); do not add a heading
  level to `epub-structure/1` part kinds.
- Terminal reader is `internal/reader` (layout, pacing, and utterance
  segmentation only, no I/O or state, decisions 0025, 0122, 0123). Selective-color
  themes live in `internal/theme` (decision 0122); offline speech synthesis
  drivers live in `internal/speech` (decision 0123) and sanitize untrusted
  source text before OS speech invocation. Explicit bookmarks are
  `.nemalo/bookmarks.jsonl` (decision 0027), written only by bookmark commands
  and never exposed via MCP.
- PDF parsing is `internal/pdftext` (`pdf-text/1`, decision 0021; position-grouped
  `pdf-layout/1` and non-destructive `fragmented_lines` / `split_tokens` quality
  gaps, decision 0138): stay within parser budgets and guards; unmapped codes
  are gaps, never guesses.
- MP3 frame indexing is `internal/audio` (`mpeg-audio/1`, decision 0015). M4B
  and M4A sample tables use `audio.ProbeMP4` (`mp4-audio/1`, decision 0039) and
  verified packet access (`mp4-audio/2`, decisions 0083, 0085).
- Optional full decode is `internal/decode` over installed FFmpeg (decisions
  0042, 0086): `check --decode`, explicit `mp4-pcm/1 --decode`, and MCP
  `content_decode_units`/`content_decode_read` only with `--allow-decode`. Never
  decode implicitly in import, acquisition, TUI, or default content paths.
- `internal/mcpserver` (decision 0014) calls `internal/app`, returns CLI data in
  its envelope, and scopes every path. Write tools require `--allow-write`; long
  operations run as durable jobs in `internal/jobs` (decision 0045) with an OS
  lock and shared admission lock. Catalog tools are on unless `--no-network` or
  config `"network": false`; `--allow-network` forces them on (decision 0111).
- Plugin packages in `plugins/nemalo/` (decision 0019) invoke `nemalo` from
  PATH, bundle nothing, share one skill, and match `internal/cli.Version`.
- Decision 0081 applies only to owned coverage-counter scratch after child exit
  and required merge/publication; never use it for application sources, stores,
  or recovery fixtures.
- Release owner verification (`nemalo update --trust-bundle FILE`) is strictly
  opt-in: ordinary `nemalo update` and installers keep checking `SHA256SUMS`,
  no production keys live in the repository, trust bundles must be regular
  non-symlink files under strict schema decoding (`nemalo-release-trust/1`), and
  missing, invalid, revoked, expired, mismatched, or downgraded
  `<archive>.pqsig.json` signatures reject before replacement, retaining both the
  running executable and `.previous` backup
  ([decision 0144](decisions/0144-post-quantum-release-verification-profile.md)).
