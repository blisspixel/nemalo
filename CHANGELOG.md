# Changelog

## 0.6.8

- A stale compaction plan now asks for a new preview without describing
  the operation as an import. The error code remains `changed_source`.

- Both PDF views stop when decoding a font map would exceed the document
  budget. Previously an ASCII85 map could silently fall back to a different
  character.
- PDF package citations refuse conflicting XMP subjects so a cover artist
  cannot be combined with the book author. Journal-only citations still work.
- Pending terminal reviews keep their confirmation controls visible. The
  message log labels guidance as Info and reserves Done for completed actions.

## 0.6.7

- Both PDF readers decode ASCII85 streams with a PDF end marker, including
  chains with Flate in either order. Missing or damaged markers leave an
  extraction gap. Reopen the page if its previous text or gaps changed.
  Saved references and cursors for changed representations become stale.
- Cancelling a backward page turn no longer changes the next search selection.
  Wheeling over a field no longer scrolls hidden details or hides a cover.
  Long instructions point to Messages without reporting a completed action.
- PDF citation export ignores creators of nested resources and refuses partial
  bibliographies when a declaration is malformed or exceeds its limits.
- Narrow terminals show how to recover an empty filter. Long statuses point
  to Messages and no longer describe successful operations as errors.

## 0.6.6

- After editing the catalog or root in Read, reload the list before using
  an old selection. Leaving filtered details restores the original list.
- Read refuses to save a previous library's position after changing both
  fields, even if the new library holds an identical copy of the book.
- Covers fall back to a title card on a colour downgrade, even during loading.
  A delayed or failed cover lookup stays with the library that requested it.
  WezTerm detection respects its Windows build check with inherited Kitty settings.
- BibTeX and RIS retain declared translators. BibTeX keeps names containing
  the word "and" together as one credit.
- Opening a filtered EPUB unit or PDF page now uses its position in the
  book. When nothing matches, reading shortcuts stop and the list shows
  how to edit or clear the filter for the current keyboard focus.
- Ordinary EPUB navigation reads honor compact unit options. Ambiguous page
  labels keep every candidate. Evidence for both retains its full unit list.
- EPUB package citations reject ambiguous role targets and duplicate XML
  attributes. Percent-encoded local role references resolve to their actual IDs.
- Compact and cross-unit evidence reads now report the options needed for
  replay, including inherited text byte limits. Extended selections use
  portable v3 references. Earlier references retain their original rules.
- Keep scrolling through results when the pointer lands between rows or
  below the last item on a shorter page. Empty space ignores clicks.

## 0.6.5

- Each release archive now includes commands for its own platform and a link
  to the command guide at the exact release tag. The changes below were
  tested at `v0.6.4` and first ship with the corrected guide in `v0.6.5`.

- Verified EPUB citations now distinguish Dublin Core declarations from
  unrelated XML with the same element names. An unsupported or empty creator
  role no longer becomes an author by default. Ambiguous XML and over-budget
  bibliographies fail without returning a partial citation. Journal-only
  citations and evidence identities are unchanged.
- BibTeX export keeps the full publication date when the source supplies a
  day. The existing year and month fields remain available to older readers.
- PDF extraction uses fewer allocations on pages with many short text runs.
  The same font mappings, byte limits, cancellation checks and page offsets
  apply to both PDF representations.

## 0.6.3

- Terminal navigation, explicit network paging, MCP compact reads, and macOS RPC
  pipe resilience: kept mouse and keyboard selection in sync in terminal
  results; dismissed pending network pages when opening reports or action menus
  and surfaced the explicit key before remote paging; blocked hidden input and
  review confirmations under the resize warning and prevented committed text
  spelling a key name from triggering shortcuts; kept the real cursor synchronized
  in scrolled fields, revealed filtered lists from details or reports, and
  restored WezTerm covers after closing Messages; added MCP compact sequential
  read guidance without changing the default manifest response; and handled
  broken RPC pipes in the macOS desktop client without altering the host
  application's signal handler.
- Security, installer, and acquisition containment fixes (Wave 73): restricted
  JSON keys in `internal/release` and PMC metadata parsing to ASCII lowercase
  via `isLowerASCIIJSONKey` and switched `internal/library` `uniqueKeys` to
  `unicode.SimpleFold` canonical folding to prevent non-ASCII case-shadowing;
  replaced `os.MkdirAll` in `internal/acquisition` with deepest-ancestor
  `safeio.ResolveExistingPath` validation and `*os.Root`-bounded directory
  creation (`ensureSafeOutputParent`/`ensureSafeDirRoot`); propagated
  `removeRegular(heldPrev)` errors in `installTwoStep`; blocked HTTP redirects
  and capped metadata downloads at 16 MiB in `scripts/install.sh` (`--max-redirect=0`
  and `--max-redirs 0 --max-filesize`), blocked `acquisition_start` MCP outputs
  overlapping any initialized
  library or `.nemalo` control tree; kept ClamAV exit 1 without `" FOUND"`
  lines `"incomplete"` instead of triggering quarantine/deletion, scrubbed
  owned clean file paths before checking `"error"`/`"warning"`/`"skipped"`
  substrings and anchored Defender clean output, guarded Windows `FILETIME`
  `int64` nanosecond overflow, and rejected unencoded RFC 3986 delimiters in
  `ValidateHTTPSURL`.
- PDF, content, library, provider, app, job, RPC, CLI, and TUI correctness
  fixes (Wave 73): bounded `operands` growth on `tokArrayEnd` in
  `internal/pdftext`, scoped active-content depth/self-reference limits to the
  active branch so sibling `/OpenAction`/`/AcroForm`/`/Names`/`/Pages` remain
  scanned, preserved `nil` alignment slots in `beginbfrange` CMap arrays, and
  clamped simple-font `/LastChar > 255` indices in `loadFontWidths`; included
  `MaxBytes` in `referenceFits` and enforced the 2048-byte continuation cursor
  cap in `readStructuredRange`; replaced `normalizeForLocate`'s full-unit
  `[]normEntry` allocation in normalized `content locate` with bounded streaming
  match windows; capped `parseLibbyReadingJourney` batch slice pre-allocation;
  normalized `ctx.Err()` on canceled resumed transfers; cached default download
  HTTP clients in Gutenberg and OpenAlex under mutex synchronization; emitted
  continuation cursors in `SearchPassages` when hit limits fill on a holding
  and populated distinct `Evidence.Coverage.ReturnedUnits`; re-checked job
  journal finality under `TryLock` inside `jobs.Store.unfinished`; normalized
  empty `order` to relevance before Gutenberg checks in
  `rpc.handleDiscoverySearch`; registered all 8 missing standing limitation
  strings in `internal/present`; preserved group `--json` errors, validated
  inventory/`--status`/`--language`/`--on-detection`/`--max-recording-bytes`/MCP
  options before creating job stores with exit `2`, mapped additional `.nemalo`
  containment errors to `"permission_denied"`, and omitted empty stdout on
  unstarted pre-operation CLI failures; preserved all PDF representations
  (`isPDFRepresentation`) in TUI reading commands, fixed TUI bookmark resume
  handoff scope/cursor preservation and standalone `pager.only` retention on
  non-paged representations, and surfaced `bookmarkSaveResult` errors cleanly
  in the TUI pager without altering underlying browser state.
- Desktop lifecycle, documentation reconciliation, and fuzz expansion
  (Wave 73): awaited `MediaSource.OpenAsync` before attaching Windows WinUI 3
  speech cues (`TimedMetadataTracksChanged`) and guarded late async dispatchers
  on closed windows (`MainWindow`), normalized `epub-nav/1`/`epub-structure/1`
  bookmark resumes and reader navigation to `epub-text/2`, fixed chunk-boundary
  Play/Pause inversion and removed Windows `_loadingChunk` drop/unguarded catch,
  bumped macOS `loadGeneration`/`coverGeneration` on `startCore` and library
  reset, added `ReaderSessionState.clear()` on macOS so `resetLibraryScopedState`
  resets reader state cleanly while keeping saved rate and theme preferences,
  cleared stale list/batch state on reading-list and notes-store path changes
  across Linux/macOS/Windows plus async preview binding on Windows/macOS,
  reconciled `docs/INVARIANTS.md`, `docs/CONTENT-ACCESS.md`, and `docs/TUI.md`
  against current source behavior, and added 4 new Go fuzz targets
  (`FuzzParseManagedJournalsV1V2`, `FuzzInspectPDFContainer`,
  `FuzzParseSevenZipListingAndBlock`, and `FuzzProviderParsers`), raising total
  fuzz coverage from 41 to 45 targets.

## 0.6.2

- Storage and assessment security hardening (Wave 72): prevented writable
  `openControl` calls (`library compact --apply` and bookmark mutators) from
  implicitly creating `.nemalo/` inside uninitialized directories; mapped
  uninitialized bookmark writes cleanly to `NotInitialized`; rejected EPUB ZIP
  members with encryption flag `0x1` in `InspectEPUBMetadata` and `container`
  inspection and always verified IEEE CRC32 even when the stored CRC field is
  `0`; normalized parameterized/mixed-case OPF media types via
  `mime.ParseMediaType`; inspected `image/svg+xml` manifest entries and
  uppercase XML `HREF`/`xlink:HREF` URL attributes; restricted `<image>` /
  `<feImage>` `data:` exemptions to raster `image/png`, `image/jpeg`,
  `image/gif`, and `image/webp` URIs (blocking `data:image/svg+xml`,
  `data:text/html`, and comma-less URIs); populated `AccessRestrictions` for
  `pdf_encrypted` and deduplicated `active_content` on PDF and EPUB checks;
  and avoided firing duplicate cancel callbacks for queued items in
  `CheckManyInRootBatches` when `onResult` returns an error.
- Archive framing and TUI focus fixes (Wave 72): required `wholeBlock` and
  `wholeArchive` to use `strictArchiveBlock` while rejecting `ERROR`, wrong
  `Type`, `Multivolume = +`, non-zero `Embedded Stub Size`, and integer-overflow
  or mismatched `Headers Size`/`packed` totals; marked invalid, negative, or
  overflowing non-empty 7-Zip `Packed Size` listings as malformed; checked
  canonical separator-normalized `name` collisions alongside raw names so
  cross-separator entries (`sub\book.epub` and `sub/book.epub`) receive
  `duplicate_name`; cleared `Whole`, set-version, and `CoveredVolumeSets`
  fields whenever `extractSnapshot` or `ExtractSet` returns an error; and
  restored focus to `m.input` when pressing `F2` to leave `gutenberg` while
  focused on the local catalog path input.
- Native desktop shell concurrency, lifecycle, and accessibility fixes
  (Wave 72): kept `client->mutex` locked across JSON parse and response `id`
  checks in Linux `rpc_client.c`, fixed copy-pasted bookmark reset inside
  `refresh_doctor` in `window.c`, expanded reader key-handler guards across
  list/check/switch controls, labelled all unlabeled toolbar/form widgets and
  live RSVP stage rows, and hid decorative RSVP guides via
  `GTK_ACCESSIBLE_ROLE_PRESENTATION`; converted remaining `readLineLocked`
  closure paths in macOS `RpcClient.swift` to `markClosed()`, showed status
  banners in focus mode, added `.onExitCommand` Escape handling, labelled
  chapter/rate/font/measure controls, and unified voiceover announcements for
  `rsvpPinnedRow`; replaced `Task.WhenAny` timeout waits in Windows
  `RpcClient.cs` with `WaitAsync` plus fault-observation continuation; made
  Windows `WindowsSpeechEngine` disposal thread-safe with linked cancellation;
  and updated Windows reader key guards and UI Automation properties on
  `RsvpWordGrid` and RSVP guides.

## 0.6.1

- PQ release trust strictness and test stability (PR #179): rejected duplicate
  or non-lowercase JSON object keys, non-UTF-8 bytes, whitespace or non-strict
  padding bits in base64 keys/signatures, and malformed or wrong-repository
  trust bundles before downloading archives in `internal/release`; gave
  `TestNavigationRefusesUnresolvedAndRemoteTargets` separate 10s per-call
  contexts.
- Core PDF, content, discovery, library, and self-update hardening (Wave 71):
  enforced a single cumulative `/W` width scan budget (`maxCIDWidthScan`) with
  `ctx.Err()` and `x.operators` checks while skipping `/W` parsing in plain
  `pdftext.Extract`; deduplicated aliased indirect PDF fonts by object pointer
  and capped `x.fonts` (`2048`) and aggregate CID width entries (`65536`);
  failed closed on `/Prev` chains past 256 sections in `xrefBounded`; preserved
  `ctx.Err()` during `pageLayout` assembly; flagged `/OpenAction` `/GoTo`
  dictionaries with `/Next` as `pdf_automatic_action`; precomputed canonical
  simple-folded NFD strings in `content.MatchPassage` and added
  `MatchPassageContext` wired into `internal/app`; checked `maxCatalogBytes`
  free space on chunked Gutenberg catalog downloads; propagated non-EOF
  transport/stall errors from `pdfMagicBody.Read`; made `uniqueKeys` in
  `internal/library` reject case-folded duplicate keys and trailing JSON;
  retained the displaced executable backup with a post-swap warning when the
  second rename in Unix `installAtomic` fails; and rejected wrong-repository
  `TrustBundle` values in `release.Source.Run` before contacting `api.github.com`.
- CLI, TUI, installer, plugin, and docs fixes (Wave 71): supported
  `pdf-layout/1` across TUI bookmark resume, measure, contents, links, and unit
  views; enabled `e` on `oapen:` OpenAlex locations and updated Evaluate hints
  for `openalex:` and `doi:`; fixed `RestoreResult` summary counts, normalized
  find notices, and `logTop` overflow guards; rejected `library restore --apply
  --stop`, duplicate positional+`--library` on `collection status`/`acquire`,
  out-of-range `evaluate --editions` and `library related` flags (exit 2), and
  fixed `nemalo --version` dropping trailing flags; fixed `help notes`,
  `help library related`, `docs/FORMATS.md`, and `plugins/nemalo/skills/nemalo/SKILL.md`;
  stopped `scripts/install.ps1` from retrying security `Fail` throws, narrowed
  its disk-full `IOException` catch, cleaned up leaked staged executables on
  `Move-Item` failure, added `0600` temp wgetrc `GITHUB_TOKEN` handling to
  `scripts/install.sh`, and printed only the first line of `nemalo version` in
  both installers.
- Native desktop shell fixes (Wave 71): fixed Windows uninitialized-bookmarks
  overview wipeout, `ReaderSessionState.Clear()`, `_loadGeneration`
  auto-continuation cancellation, surrogate-safe speech sanitization, unique
  temp-file preference writes, and quoted `PATH` lookup; fixed macOS
  `RpcClient.close()` deadlock and stderr FD-reuse race, per-field preference
  decoding, atomic `MacSpeechEngine` start/cancel handling, and global
  `Cmd+Left`/`Cmd+Right` shortcut hijacking; fixed Linux `SIGPIPE` ignoring,
  `0600` atomic preference writes with 64-bit clamping, bookmarks-button reset,
  and `Shift+Left`/`Shift+Right` selection handling; preserved active
  `pdf-layout/1` representation across chapter/unit navigation, cleared stale
  library-scoped views on switch, closed RPC clients on parse/id desync, and
  rendered `sources[].declared_titles` fallbacks across all three desktop shells.

## 0.6.0

- Large EPUB XHTML member headroom (`epub-text/2`, `epub-nav/1`, `epub-page-list/1`,
  `epub-structure/1`, decision 0137, issue 163): separated non-gap structural
  part accounting during plain-text, navigation, and page-list extraction so
  large EPUB XHTML members with more than 1,024 elements extract cleanly with
  per-member caps of 4,096 located gaps and 65,536 `#id` anchors while keeping
  identical `representation_id`, `part:N` gap IDs, and anchor resolution; raised
  the per-member `epub-structure/1` limit to 16,384 structured parts and added
  unit/member/fallback notes on budget overflow.
- Position-grouped `pdf-layout/1` representation and PDF extraction quality gaps
  (decision 0138, issue 167): added `internal/pdftext.ExtractLayout`
  (`nemalo.pdf.layout/1`) using bounded `/Widths`, `/DW`, `/W`, and
  `/MissingWidth` font metrics, 2D affine text/CTM/Form matrices, `TJ` kerning,
  line/word clustering, paragraph spacing, and NaN/Inf/negative font-size
  guards wired across CLI, JSON, RPC, TUI, and MCP alongside non-destructive
  `fragmented_lines` and `split_tokens` quality gaps across `pdf-text/1` and
  `pdf-layout/1` while leaving `pdf-text/1` extracted text unchanged.
- Opt-in normalized matching on `content locate` and TUI find (decision 0139,
  issue 166): kept exact byte-literal `content locate` as the default while
  adding `--match normalized` / `match: "normalized"` across CLI, JSON, RPC,
  MCP, and TUI (`Ctrl+N` in find input and `m` in find results) to fold case,
  whitespace/line breaks, typographic quotes, dashes, soft hyphens, and
  line-end hyphens, returning exact original UTF-8 byte spans, `matched_text`,
  and `applied_folds` (`FuzzNormalizedLocate`).
- Direct open-access PDF evaluation and acquisition for `doi:` and `openalex:`
  works (decision 0140, issue 164): extended `OpenAlex.Evaluate` to recognize
  `oapen:` identifiers and offer deterministic `oa-N-<host>.pdf` candidates
  with `access_status: "openalex_oa_pdf"` when `is_oa: true`, a recognized open
  license, and a valid `https://` `pdf_url` on a curated exact-hostname OA host
  allowlist are present, paired with safe bounded `OpenAlex.Download` redirect,
  `Content-Type`, and `%PDF-` magic-header enforcement and `acquisition`
  handling when sources omit declared byte counts.
- Opt-in compact quiet output mode (decision 0141, issue 168): added
  `--quiet` / `-q`, `NEMALO_QUIET`, and `config.quiet` backed by a stateless
  exact-match standing-notice registry in `internal/present/notices.go` that
  collapses repeated boilerplate disclaimers in text output to a single
  `Notices:` pointer line (while preserving prose matches on the trailing
  delivery footer) and records `Envelope.notice_ids` with sorted IDs in `--json`
  while keeping findings, warnings, retractions, stale bindings, errors, and
  any modified notices in full.
- Source-declared bibliographic metadata on packet holdings (decision 0142,
  issue 170): preserved bounded, deduplicated `declared_titles`,
  `declared_creators`, and `declared_dates` on packet `library.Source`
  provenance while keeping verified container `Holding.Titles` separate; matched
  declared fields alongside `source_id` in `library list --query` and rendered
  ` (declared by source)` fallback titles in CLI and TUI listings.
- Tolerant missing-manifest spine handling during EPUB content access (decision
  0143, issue 171): kept `assessment.Inspect`, `check`, and `library import`
  strict (`review` / `invalid_or_unsupported`), added `*Tolerant` visitors that
  skip dangling `<spine><itemref>` entries lacking a manifest item while keeping
  all ZIP/manifest/active-content/encryption security checks intact, surfaced
  skipped-spine limitations verbatim across CLI/JSON (including `--quiet`) and
  content representations, and marked `content search` coverage as
  `searched_with_gaps`.
- Optional offline post-quantum release verification (`internal/release`,
  `nemalo update --trust-bundle FILE`, decision 0144): added stdlib
  `crypto/mldsa` (`ML-DSA-65` and `ML-DSA-87`, context `nemalo-release-pq/1`,
  zero new dependencies, zero embedded keys) detached release verification
  (`nemalo-release-trust/1` and `nemalo-release-sig/1`, `<archive>.pqsig.json`)
  with `min_version` anti-rollback, UTC key validity windows, key
  rotation/revocation, safe `LoadTrustBundleFile` regular-file loading, atomic
  pre-install rejection retaining both the current and `.previous` executables,
  and unchanged default `nemalo update` and installer behavior (issue 174).
- Pre-release 0.6.0 security and reliability hardening: bounded `ToUnicode`
  CMap destinations to 64 UTF-16 code units, enforced output-byte budgets and
  proportional lookup costs inside `font.decode`, avoided `utf16.Decode`
  whole-string allocation in UCS-2 mode, capped `/W` sub-array scans, kept
  explicit zero CID widths, replaced quadratic `assembleLayoutText` trimming
  with a reusable line buffer and cancellation checks, checked finite layout
  metrics and rejected non-finite lexer numbers; eliminated 32x per-unit
  allocation on non-matching normalized `content locate` scans and fixed
  verbatim soft/line-end hyphen `applied_folds`; dropped pinned `textView`
  references from cached `epub-nav/1` and `epub-page-list/1` entries and
  counted real anchor/part string sizes in `DerivationCache`; replaced linear
  part scans with map indexes in structured EPUB link resolution/range checks;
  failed closed on all-dangling EPUB spines during tolerant reads; replaced
  prefix checks in `RecognizedOpenLicense` with an exact allowlist and anchored
  Creative Commons URL regexes while rejecting trailing empty-port colons;
  ensured `MaxBytes` free-space checks on chunked OpenAlex OA transfers,
  registered unconditional `context.AfterFunc` body closes, gated
  `StrongValidator` on `RangeProvider`, and prevented resume from widening an
  explicit smaller `MaxBytes`; prevented `--quiet` from stripping unprefixed
  prose lines or mutating recorded `intent` snapshots; enforced 8 KiB replay
  bounds and rejected non-nil empty declared slices on non-packet sources;
  kept multi-source declared title attribution in `present.ManagedHoldings`;
  and matched `O(N)` incremental newline scanning in Linux and macOS desktop
  RPC clients.
- Desktop RPC line-reader hardening and TUI screenshot refresh: replaced
  quadratic buffered-line re-scanning in Windows `RpcClient.ReadLineBoundedAsync`
  with an `O(N)` chunk scanner plus multi-chunk and split-CRLF tests, refreshed
  all 12 `116x36` no-color TUI captures under `docs/images/tui-*.png`, updated
  version constants and manifests to `0.6.0`, and reconciled documentation.

## 0.5.2

- Hardened EPUB, content extraction, PAR2, and archive boundaries: bounded
  manifest and spine inspection reads separately in `internal/assessment`,
  expanded XHTML policy indicator scanning for active elements and unprefixed
  external URLs, tracked XML encryption nesting depth and duplicate or
  misplaced `EncryptionMethod`/`CipherReference` elements, capped and
  deduplicated navigation reads, and revalidated assessment snapshots with
  `safeio.Lstat`; rejected active HTML elements and attributes outside
  `<body>` in `internal/content`, checked extracted document byte budgets,
  replaced quadratic link-cycle detection with iterative Tarjan SCC, and
  tightened navigation cursor/offset validation; flagged unusable PAR2
  metadata packets, duplicate filenames across file IDs, missing file
  descriptions for declared main-packet IDs, and slice-padding budget/context
  limits in `internal/inventory`; and validated ZIP snapshot file type/size
  plus clamped 7z deadline sizing in `internal/staging`.
- Hardened library storage, job journals, network transfers, updates, `safeio`,
  `launch`, RPC, and MCP: handled torn tails and zero-byte optional files
  safely in `internal/library`, switched `compact.go` and `VerifyManagedAsset`
  to `safeio.OpenRoot`, verified `.nemalo` identity against the opened control
  root, synced and bounded purge manifests, removed orphan empty cleanup
  holding directories before `cleanup_started`, rejected oversized torn
  bookmark tails, fixed `restore.go` stop handling, and passed raw scanners
  into archive ingestion; made `internal/jobs` journal creation atomic with
  directory sync, cleaned unlocked empty/startless journals on open,
  reconciled unlocked dead peer jobs, and synchronized progress reporting;
  clamped resumed acquisition intent `MaxBytes` to `DefaultMaxBytes` and
  added random nonces with directory sync on quarantine entries; rejected
  compressed or non-identity `Content-Encoding`, mismatched strong ETags on
  206 resume, and `n >= total` retries in Gutenberg catalog downloads while
  saturating archive recording byte totals; preserved existing `.previous`
  backups during failed atomic Unix installs while still refusing non-regular
  `previous` paths and guarded `parseUnix` overflow; called `filepath.Abs`
  before `EvalSymlinks` in `internal/safeio` and added a 30s timeout to
  `launch.URL`; validated `max_bytes >= 0` and defaulted `0` in
  `acquisition.start` RPC; and escaped control/bidi characters via
  `textsafe.MarshalJSON` in MCP `successResult` with case-insensitive Windows
  scope containment.
- Hardened Linux, macOS, and Windows desktop shells: replaced unbounded
  `GDataInputStream` line reads with incremental 16 MiB-capped buffered reads,
  embedded NUL refusal, and object-result checks in Linux `rpc_client.c`,
  fixed `readlink` bounds in `core_locator.c`, reset library-scoped state
  consistently, guarded null reader chunks/metadata, fixed `GtkSwitch`
  `state-set` handling, and wired notes store path change resets; unlocked
  `MacSpeechEngine` before `synthesizer.speak`, added a 16 MiB RPC cap,
  `SIGKILL` escalation on close, dwell clamping, section playback guard, and
  library/pending-plan resets on macOS; and separated `_streamClosed` from
  `_disposed` with incremental 16 MiB response caps in Windows `RpcClient`,
  excluded soft breaks from paragraph counts, added utterance/token bounds,
  avoided cancelling live reader RPC calls with speech tokens, reset
  library-scoped state and pending plans, and added safe hex color fallback.
- Hardened CI workflows and reconciled documentation: failed `fuzz.yml` on
  `go list`/`go test -list` errors, added explicit job timeouts, scoped
  `GITHUB_TOKEN` only to installer invocations, and added Windows missing
  version refusal and `$LASTEXITCODE` checks in `ci.yml`; moved write
  permissions to the `auto-merge` job, added `--`, and matched exact issue
  titles with `jq` in `dependency-auto-merge.yml`; reconciled `ROADMAP.md`,
  `docs/DEVELOPMENT.md`, `docs/RELEASING.md`, and chronological release
  ordering in `docs/VALIDATION.md`.

## 0.5.1

- Hardened core library v2, passage, content cache, PDF text, MP4, and PAR2
  paths: avoided writing an empty `holdings.jsonl` during empty-library
  compaction; applied schema-versioned v2 limits in `withManagedHolding`,
  `InspectHoldingsMetadata`, and `FindManagedFiltered`; reserved
  `compactIntentReserve` when reading `operations.jsonl` in `job_scope`;
  carried `SawText`, `SawTruncated`, and `SawUnsupported` flags across
  paginated `passageCursor` scans; prevented content cache background builders
  from inheriting the first caller's deadline and recovered unexpected panics
  cleanly; cleared `Breaks`/`UnsupportedUnits` on `content.Result` errors;
  bounded PDF `ToUnicode` CMap reads, cloned font stacks across Form XObjects,
  guarded 32-bit/64-bit overflows in CMap and `/PageLabels`, fixed UCS-2 DEL
  and odd-byte handling, and added context/budget checks; used `uint64` for MP4
  `esds` lengths and offset+size checks; and flagged `unusable_ifsc_packet`
  during `--verify-par2`.
- Hardened RPC, SSRF, `safeio`, library control paths, MCP, and installers:
  applied `defaultLibrary` across `reading_list.*` and `notes.*` RPC handlers,
  rejected `--files` with `--editions` on `discovery.evaluate`, validated
  `acquisition.start` params before checking network state, required `asset_id`
  or `cursor` on `bookmarks.save`, propagated `library.compact` errors via
  `opErr`, validated `max_bytes >= 0` and forwarded `representation` with
  `cursor` in `reader_load`, and rejected non-string/number/null JSON-RPC IDs;
  added `192.88.99.0/24`, `2001::/23`, `2002::/16`, `3fff::/20`, and global
  unicast IPv6 `2000::/3` checks in `internal/launch/url.go`; made
  `safeio.space` free-space checks overflow-safe; validated
  `MatchedIdentifier` and `CandidateAssetIDs` in reading notes; blocked
  `assets/` and `cleanup/` inside `writeBookmarkFile`; escaped MCP
  `errorResult` via `textsafe.MarshalJSON`, added `after` cursor support on
  `library_check`, and updated MCP/plugin descriptions; and hardened
  `scripts/install.sh` and `scripts/install.ps1` with strict version regexes,
  approved redirect host loops, bounded downloads, TLS 1.2 enforcement on
  `wget`, and CR/LF rejection on `GITHUB_TOKEN`.
- Hardened Linux (`apps/linux`), macOS (`apps/macos`), and Windows
  (`apps/windows`) native desktop shells and RPC clients: EOF/write-failure
  closed-state tracking, bounded line/error-field parsing, `id: null` error
  handling, speech-engine lifecycle and sanitized-text boundary slicing, soft
  line break handling, focus/modifier guards, generation/network-toggle guards,
  stale Find/detail/citation/library state clearing, break-only footer clamps,
  and `library_catalog` provider tags.
- Polished CLI, TUI, and presenter ergonomics: narrow `changed_source` error
  classification using library plan sentinels, missing non-`.json` managed
  `library audit` dispatch and `uninitializedHint` across managed actions,
  explicit `--resume` target validation on `acquire`, `strconv.ParseBool` in
  `hasJSONFlag`, consistent `--library` vs positional rejection, configured
  `JobsDirectory` in `jobs list/get/cancel`, `present.Exact` in MCP scope
  warnings, updated help/usage entries, `doctor` `Theme`/`Covers`/`Network`
  output, `Library ID` deduplication in `content`, `Exact` paths and split
  `held`/`in review` counts in `CollectionAcquire`, quoted runnable `Next:`
  commands on `Restore`, `NarrationChange`, and `NotesImport`, whole audiobook
  and `--recording` suggestions in `NextAfterEvaluation`, `NEMALO_COVERS` full
  config precedence (`on`/`off`), TUI `BookmarkResume` error surfacing,
  `Esc` cancel-message accuracy, `F2` package verification status branching,
  `notes` overlay scrolling and help, `m.logOpen` mouse guard, `r`/`o` on local
  `readinglist` entries, `DOI`/`PMCID` evaluation cues, `Home` directory
  propagation and `Journals` warning retention, and `position()` pagination.
- Reconciled documentation (`docs/AGENT-INTEGRATION.md`, `docs/ACQUISITION.md`,
  `docs/DEVELOPMENT.md`, `docs/TUI.md`, `docs/FORMATS.md`, `docs/RESEARCH.md`,
  `docs/CONTENT-ACCESS.md`, `ROADMAP.md`) and bumped `cli.Version`,
  `internal/rpc` default, and plugin manifests to `0.5.1`.
- Includes prior `main` updates from PR #159 and PR #160.

## 0.5.0

- Updated direct Go dependencies in `go.mod` (`charm.land/cvt` to `v1.1.0` and
  `github.com/charmbracelet/x/ansi` to `v0.12.2`).
- Extended the local stdio JSON-RPC bridge (`nemalo-rpc/1`) with
  `library.citation_export` (formatting `csl`, `bibtex`, `ris`, and `summary`
  citations with optional `include_package` verification) and
  `reading_list.open` (explicit preview-then-apply handoff for external
  provider URLs or local verified copies), and expanded `nativecheck --rpc` from
  16 to 33 live stdio JSON-RPC calls.
- Added TUI `F2` package-verification toggle (`p`) and citation format cycling
  (`f`: `summary` / `bibtex` / `ris`), Home `Journals` headroom/warning line,
  and Status `Ctrl+K` lossless journal compaction preview and confirm workflow.
- Brought all three native desktop UI shells (`apps/windows`, `apps/macos`, and
  `apps/linux`) to feature parity with `v0.4.0` and `0.5.0` core capabilities:
  `Lists & Notes` (external reading lists with preview-first `reading_list.open`
  and exported reading-notes import/undo), multi-format package-verified
  citations with EPUB Accessibility 1.1 display, `Journals` capacity and
  preview/apply compaction to schema v2 (`library.compact`), `Evidence
  Reference Check` (`evidence.check`), and explicit `write_outcome` display on
  local intake preview and apply.
- Synchronized package/plugin manifests and documentation on `0.5.0`.

## 0.4.0

- Distinguished import write outcomes from filesystem durability capability via
  additive `ImportResult.write_outcome` (`preview`, `not_completed`,
  `no_op_already_held`, `written`), updating preview and exclusive
  already-held no-op human output so they never claim library files or journals
  were synced when no write occurred (issue 142).
- Split `content` request validation and added `content.ValidateAssetID` so
  missing, bare 64-hex, uppercase, or malformed `--asset` identifiers report
  specific asset diagnostics and `did you mean sha256:...` hints instead of
  blaming catalog or `--root` inputs (issue 143).
- Added the first offline local reading-list slice (`nemalo reading-list add`,
  `status`, `open`, `remove`) stored outside `.nemalo/` with strict HTTPS host
  validation for Libby, Palace, and library catalogs, explicit
  `open_in_provider` (`availability_unknown`) versus `read_offline` state
  without title-matching or credentials, and preview-first launch via
  `internal/launch` (issue 144, decision 0128).
- Added Adobe ACSM protected-loan fulfillment stub recognition (`acsm`,
  `protected_loan_stub_acsm`) with clean import refusal, and added opt-in
  exported reading-notes support (`nemalo notes import`, `list`, `remove`)
  outside `.nemalo/` with Libby Reading Journey parsing, corroborated
  ISBN/DOI-only holding links, preview plans, batch undo, and privacy-safe error
  messages (issue 145, decision 0129).
- Hardened PAR2 verification (`inspect --par2 --verify-par2`) so skipped slice
  checks, excessive slice counts, or conflicting IFSC packets report
  `not_verified` and `incomplete`, and rejected C1 controls, Unicode bidi
  overrides, trailing dots/spaces, and Windows reserved device names in declared
  filenames; hardened `discovery.textField`, `librivoxPage`, and Europe PMC DOI
  normalization; added fuzz targets `FuzzParseReadingList`,
  `FuzzParseReadingNotes`, and `FuzzSafePAR2DeclaredFilenameAndIFSC`; and added
  RPC default version parity verification.
- Hardened `launch.ValidateHTTPSURL` (`FuzzValidateHTTPSURL`) against
  non-canonical IPv4 literals, RFC 6890 non-global IP prefixes, zone IDs, and
  internal host suffixes; enforced canonical symlinked-library containment and
  Unicode `Cf`/control rejection across reading lists and reading notes;
  upgraded Adobe ACSM detection to bounded namespace-aware XML with UTF-16 BOM
  support (`FuzzDetectACSM`); and added read-only MCP `reading_list_status`,
  `notes_list`, `librivox`/`europepmc` in `catalog_search`, and `nemalo-rpc/1`
  `reading_list.*`/`notes.*` handlers.
- Overhauled `README.md` for concise navigation and reconciled canonical
  documentation under `docs/` (`AGENT-INTEGRATION.md`, `RESEARCH.md`,
  `DEVELOPMENT.md`, `ARCHITECTURE.md`, `INVARIANTS.md`, `FORMATS.md`) and
  `ROADMAP.md`.
- Added MCP `content_read` compact-mode measurements (`units: "selected"` and
  `"none"` reducing 10 sequential reads on a 400-unit EPUB from 841,902 bytes to
  24,002 bytes, 35.1x smaller) and updated MCP server instructions,
  `content_read` tool description, and shared plugin skill guidance while
  keeping the default `units: "all"` compatible (issue 153).
- Added single-pass journal validation (`library.validateAndParseManaged`),
  single-pass `content.LoadPassageBook` in `Service.SearchPassages`, and a
  bounded 64 MiB LRU + single-flight `content.DerivationCache` across MCP,
  stdio RPC, and TUI, speeding 400-unit EPUB passage search by 316.0x (9,408 ms
  to 29.8 ms), 500-page PDF passage search by 496.7x (5,467 ms to 11.0 ms), and
  sequential 4 KiB reads by 16.2x while retaining fresh byte/SHA-256 verification
  on every read (issue 149, decision 0130).
- Added portable `nemaloevidence2:` tokens (retaining legacy
  `nemaloevidence1:` replay compatibility), deterministic `stale_binding`
  diagnostics (`asset`, `library`, `holding`, `metadata`, `extractor`,
  `representation`, `retrieval`), `operations_sequence`/`narration_sequence` on
  `library status`, and offline batch `library evidence-check` / MCP
  `evidence_check` / RPC `evidence.check` over 1-100 references without
  opening stored book bytes (issue 152, decision 0131).
- Added opt-in `--package` on `library citation` and `include_package` on MCP
  `library_citation` and RPC `library.citation` to verify stored EPUB SHA-256
  bytes once and project declared creators (`aut`, `edt`, `trl`, and roleless
  fallback), strict W3C-DTF publication dates, and unambiguous publishers into
  CSL-JSON, BibTeX, and RIS exports with `bytes_verified: true`, keeping
  default journal-only exports byte-for-byte unchanged (issue 151, decision
  0132).
- Added per-journal `journals` headroom reporting and `>= 90%` warning flags on
  `library status` and `library check`, exported `library.ErrJournalFull`, and
  mapped journal capacity refusals to CLI `error_code: "journal_full"`, stdio
  RPC `CodeJournalFull = -32004`, and MCP `journal_full:` while preserving
  existing committed records untouched (issue 150, decision 0133).
- Hardened `content.DerivationCache.waitInflight` against stale cancelled
  entries when the last waiter exits, validated strict W3C-DTF time suffixes on
  package citation timestamps, and added `FuzzEvidenceReference` and
  `FuzzParseEPUBCitationMetadata` fuzz targets.
- Added preview-first `library compact` (shared CLI, MCP
  `library_compact_preview`/`library_compact_apply` under `--allow-write`, and
  RPC `library.compact`) to deduplicate `holdings.jsonl`, upgrade
  `journal.jsonl` to schema version 2 (64 MiB `operations.jsonl` and 128 MiB
  `holdings.jsonl` limits supporting 50,000+ holdings), write SHA-256-bound
  `checkpoint` records with crash-safe `compact_intent` re-compaction recovery,
  add `estimated_remaining`/`assumed_record_bytes` on `JournalUsage`, and add a
  SHA-256-verified parsed-journal LRU cache (issue 150, decision 0134).
- Extended opt-in `library citation --package` (`include_package: true`) to
  extract declared W3C EPUB Accessibility 1.1 metadata (`accessibility` across
  CSL JSON and human presentation) and verify stored PDF SHA-256 bytes via
  `library.VerifyManagedAsset` to project catalog XMP Dublin Core creators,
  publication dates, and publishers alongside trailer `/Info` `/Author` (marking
  disagreements `ambiguous`, ignoring file `/CreationDate`/`/ModDate`, and
  adding `FuzzParsePDFXMPMetadata`; issue 151, decision 0135).
- Added KOReader JSON highlight export import (`source_format: "koreader_json"`
  ignoring private device paths/hashes and keeping corroborated-identifier links
  only; issue 145), keyboard-accessible read-only TUI `Reading list` and `Notes`
  steps (`issue 144`, `issue 145`) with plain-text status markers and CLI
  presenter parity, and extended MCP replay byte-budget checks covering
  paginated `library_list` and mixed EPUB+PDF `content_search` (issue 153,
  decision 0136).

## 0.3.0

- Added keyless LibriVox title search and Europe PMC literature search.
  Archive-backed LibriVox projects hand off as `archive:` items. Europe PMC
  hits with a PMCID or DOI hand off as `pmc:` or `doi:` identifiers
  (decision 0126).
- Added opt-in read-only PAR2 file verification
  (`inspect --par2 --verify-par2`) without repair or cleanup authority
  (decision 0127).
- Added BibTeX and RIS citation exports, PMC and OAPEN identifier
  normalization, RPC methods `content.navigation`, `content.pages`,
  `library.ingest`, and `library.rescan`, and desktop EPUB contents.
- Hardened speech, the reader, the TUI, RPC, the CLI, and the Windows, macOS,
  and Linux desktop shells, including the macOS stdio pipe read.
- LibriVox search reports one further match when a page is full, so the next
  offset can be requested. A short page is the end of the results.
- TUI search F2 now cycles LibriVox and Europe PMC. `e` prepares `pmc:` and
  `doi:` evaluation and says when a discovery-only row cannot be evaluated.
  Desktop discovery menus show provider names and still send the provider id.
- Updated `charm.land/bubbletea/v2` to `v2.4.1`, `charm.land/cvt` to `v1.0.1`,
  and `github.com/charmbracelet/x/ansi` to `v0.12.1`.

## 0.2.0

- Updated the Go toolchain baseline to Go `1.27.5` and `golang.org/x/net` to
  `v0.65.0` (resolving reachable `govulncheck` advisories `GO-2026-7038`,
  `GO-2026-7049`, `GO-2026-7051`, and `GO-2026-7052`), and updated pinned
  modules and verification tools (`bubbletea/v2` `v2.3.0`, `go-sdk` `v1.9.1`,
  `jsonschema-go` `v0.4.4`, `x/sys` `v0.51.0`, `x/text` `v0.45.0`, and
  `x/vuln` `v1.11.0`; decision 0112).
- Unified single-term and multi-term passage search ranking on the shortest
  covering window in extended grapheme clusters (earliest on ties) while
  preserving exact original UTF-8 byte offsets and excerpt bytes, verified with
  a 23,344-case brute-force Unicode reference test (issue 121, decision 0114).
- Added cross-edition citation replay proof across shared services, CLI, stdio
  MCP, and `nativecheck --cross-edition` on all six native CI architectures:
  original and nearby translated editions reopen bound content, refuse
  wrong-edition references/cursors and changed holdings without leaking text or
  continuations, and issue distinct immutable identities for fresh citations.
- Added WCAG-verified selective-color Light, Dark, and System semantic palettes
  in `internal/theme`, configurable via `config.json`, `NEMALO_THEME`,
  `--theme`, and live session cycling (`Ctrl+T` in TUI, `t` in the reader);
  added fine 10-WPM pacing steps (`,` / `.`), 4-word unpause ramp-up
  (`reader.RampDwell`), and Guided Page Highlight mode (`w` in Read and the
  reader, `nemalo read --guided`) sharing exact source coordinates with Pages
  and ORP RSVP (decision 0122).
- Added offline Read Aloud (`internal/reader/speech.go` utterance segmentation
  with explicit gap announcements, `internal/speech` stdin-isolated drivers for
  macOS `say`, Windows `System.Speech`, and Linux `spd-say`/`espeak-ng`,
  `doctor` speech capability reporting, C1 and Unicode bidi control stripping,
  and paused Read Aloud mode via `a` or `nemalo read --speak` with zero
  recorded reading history; decision 0123).
- Added the local newline-delimited JSON-RPC 2.0 stdio bridge
  (`nemalo rpc --transport stdio`, `nemalo-rpc/1`, 37 methods, zero TCP ports,
  zero CGO, clean EOF exit), verified on the real native binary across all six
  CI targets via `nativecheck --rpc` (decision 0124).
- Accepted decision 0125 and added three thin, non-web-wrapper native desktop
  UI shells over the local stdio JSON-RPC bridge with zero Python dependencies:
  - Windows (`apps/windows`): .NET 10 LTS + WinUI 3 (Windows App SDK `2.7.2`,
    unpackaged `x64` & `ARM64`, DirectWrite typography, `UISettings` OS theme
    tracking, WinRT `SpeechSynthesizer` word-boundary Read Aloud, xUnit v3
    unit + live stdio RPC integration tests).
  - macOS (`apps/macos`): Swift Package Manager native macOS 14+ SwiftUI /
    AppKit + `AVSpeechSynthesizer` word-boundary Read Aloud with zero
    third-party Swift packages and XCTest unit + live stdio RPC tests.
  - Linux (`apps/linux`): pure C17 + plain `Makefile` + GTK4 / libadwaita /
    GLib / JSON-GLib / Pango (zero WebKitGTK, zero Python) with headless C17
    unit + live stdio RPC tests.
  - Shared cross-platform desktop craft: pixel-pinned true-center ORP RSVP
    focal alignment, Pages / Guided Highlight / ORP RSVP / offline Read Aloud,
    smooth auto-scroll, seamless chunk auto-continuation, chapter picker and
    Prev/Next Chapter controls, inline exact Find-in-Book (`content.locate`),
    Focus Mode, explicit bookmark lifecycle with notes and deletion,
    format-aware holding inspection, verified external handoff, SHA-256
    verified copy export (`library.export`), per-view CSL-JSON citation copy,
    full Discover / Evaluate / Acquire / preview-first Local Intake, Tool &
    Security Capabilities diagnostics (`doctor.report` with scanner signature
    freshness), and atomic local UI preferences with zero reading history.
- Added four auto-discovered Go fuzz targets (`FuzzRPCFramingAndDispatch`,
  `FuzzFocusAndUtterances`, `FuzzSanitizeText`, and `FuzzNormalizeAndContrast`,
  bringing the suite to 30 targets), added Dependabot NuGet tracking for
  `/apps/windows`, documented native desktop source builds in
  `docs/INSTALLING.md`, and recorded 2026-12-15 hosted fuzz, installed-tools,
  and native desktop/RPC gates in `docs/VALIDATION.md`.

## 0.1.0

- A configuration fault names the file. JSON syntax and type faults also
  name the line and column. A truncated file says the file ended before
  the JSON object finished, and is not described as a closed connection.
  `doctor` still runs and the next line is to edit that file
  (decision 0118).
- `content units`, `content read`, `content navigation`, `content search`,
  `library list`, and `library check` name `nemalo library init PATH` when
  the folder is not an initialized library. A failed list does not print
  `Matching holdings: 0` (decision 0119).
- A release download retries only a transport failure or HTTP 500, 502,
  503, or 504. A refused redirect or a response over its size limit is
  returned on the first attempt (decision 0115).
- A job records `cancel_requested` once. A thousand later cancel calls do
  not grow the journal. A full progress journal remains readable
  (decision 0120).
- Export, bookmark export, catalog fetch, and acquire refuse a destination
  inside a library control directory, including through a link. Refused
  `library export` prints no copy evidence. Import refuses a linked source with
  a message naming the link and whether it resolves inside the library. The
  library stays initialized (decision 0121).
- MP3 indexing now resynchronizes past damaged stretches longer than 64 KiB
  using three consecutive same-stream headers, flags large unindexed post-audio
  regions (> 4096 bytes) as `mp3_large_unindexed_trailing_region` warnings for
  review instead of benign trailing notes, and adds filterbank preroll for
  MPEG Layer I (2 frames) and Layer II (1 frame). MP4 packet indexes record
  in-memory cursor checkpoints every 4096 packets to bound random-access seeks.
- `content search` now matches NFC-normalized extended grapheme clusters so
  combining marks (Devanagari, Arabic, Hebrew, NFD Latin) stay word-internal,
  matches unspaced scripts (Han, Kana, Thai, Lao, Khmer, Myanmar) at grapheme
  boundaries, and selects the minimal covering window for multi-term excerpts
  while preserving original UTF-8 byte cursors. Local Project Gutenberg catalog
  search now tokenizes queries with full case and diacritic folding and AND
  matching across title, author, subjects, and bookshelves.
- Reader pacing suppresses false sentence pauses after common honorific
  abbreviations (such as `Mr.`, `Mrs.`, and `Dr.`) and paces unspaced scripts
  per character proportional to the selected rate. Single-file acquisition
  tightens its transfer deadline to the declared file size when known and
  within the format cap. `release.Compare` and `buildinfo` enforce matching
  strict SemVer 2.0.0 validation (rejecting leading zeros and empty prerelease
  identifiers). Cover thumbnails box-filter in linear light with rounding.
- `library check` adds read-only continuation (`--after sha256:HASH` and
  additive `start_after`/`resume_after` fields) so libraries exceeding the
  64 GiB per-run byte budget can be verified completely across passes without
  mutating the library journal (decision 0024). CI push triggers now scope to
  `main` and `v*` tags alongside `pull_request` and `workflow_dispatch`.
- Hardened filesystem, parser, escaping, and network boundaries: strict
  resolved-root containment across Windows NTFS junctions in MCP scopes, export,
  import, bookmark, catalog, and acquisition locks; full-string `ShellArg`
  control and PowerShell Unicode quote filtering plus cursor/reference terminal
  escaping; MP4 short `stsd` guard, O(1) constant-size checkpoints, binary-search
  extent lookup, and truncated MP3 trailing frame warnings; mixed-script passage
  boundaries, Hangul NFC catalog folding, hyphenated SemVer prereleases, pinned
  GitHub release TLS/redirect checks, bounded archive entry counts and
  `Retry-After` caps, grapheme-based unspaced reader dwell, low-alpha linear
  cover accuracy, and declared/resumed transfer deadlines.
- Polished CLI and TUI workflows: Home `Enter` opens the selected start when the
  library field is empty; acquisition prefills Manage's Source field; focused
  list rows, card titles, and footer keycaps use crisp bold hierarchy; `j`/`k`
  navigate focused lists, session logs, and evidence views; the reader displays
  live chapter headers, reading percentage, pre-selected Contents entries, and
  whole-token narrow key hints; CLI prints "did you mean...?" suggestions for
  mistyped commands/actions, accepts positional `[LIBRARY]` on `content search`,
  and sizes help option columns dynamically.
- Round 2 security, parser, and UX hardening: Windows `ShellArg` now quotes
  `@`, `%`, and `,` so PowerShell never splats, stops parsing, or splits arrays;
  `safeio.OpenResolvedRootChecked` binds pre-open resolved-path checks to the
  opened capability across export, bookmark, catalog, acquisition, recording,
  resume, and quarantine writes, and normalizes lowercase `\\?\unc\` paths on
  Windows; MP4 `stsc` checks compare in `uint64` for 32-bit safety; ClamAV
  single-file parsing strips the exact file prefix; MCP `jobInScope` enforces
  resolved containment; GitHub release transport errors scrub query tokens;
  `decode.measureAudio` guards empty message slices; `jobs` bounds cancel/tail
  reads and joins its cancel watcher before `Store.Wait` returns; Gutenberg
  post-header deadline tightening closes stalled response bodies; `requestPacer`
  caps `Retry-After` at 24 hours; passage `foldEqual` compares NFD
  decompositions for single-case precomposed characters; PDF/MP3 assessment
  checks exact `ReadAt` byte counts; `install.sh` stages via `mktemp` and
  `install.ps1` disables `api.github.com` redirects and validates HTTPS GitHub
  download redirects; TUI keeps zero-match `/` filters visible, preserves
  standalone `nemalo read` mode on bookmark restore, clears `pageWord` on
  `Enter`, adds `GiB` sizing and UTF-8-safe filter highlights, and adds typed
  summaries for Open Library editions, collection diffs, and managed audits;
  `content search` preserves active filter flags in `Continue with:`, `help`
  suggests closest topics on typos, and `acquire --recording` uses the
  configured library in `Next:`.
- Directory entries are synced on Linux and macOS after publishing renames,
  hard-link publications, and new journal files (`safeio.SyncDir`).
  Windows keeps file sync and documents its directory-entry limit.
- `nemalo update` replaces the executable atomically on Unix (hard-link or
  copy to `.previous`, single rename over target, directory sync) and keeps
  the two-step rename only on Windows. `nemalo update --rollback` reports
  success with a warning if moving the displaced copy to `.previous` fails
  after swapping the executable, and a subsequent `--rollback` still recovers
  it.
- Acquisition output locks now live in a per-user `0700` subfolder, verify
  lock ownership, and key on the canonical resolved directory identity so
  symlinks, junctions, and case aliases take the same lock.
- `library rescan --apply` records each completed scanner batch to the
  journal immediately under a bounded write context so deadline expiry or
  cancellation keeps every finished batch and reports `recorded` and
  `remaining` counts.
- Content retrieval raises the EPUB reading-order ceiling to 2048 units,
  names the budget, limit, and observed count in text and JSON errors,
  flags unreadable EPUBs in `check` and `library import` preview, and
  reports all extraction budgets in `content capabilities`.
- `content read` adds `--units all|selected|none` (and MCP `units` /
  `include_units`), `--cross-units` with per-unit `ranges`, `--end-at break`,
  cursor-carried `--max-bytes` and reading mode, and a runnable continuation
  command in text mode.
- `bookmark save` accepts `--cursor TOKEN` without requiring separate
  representation, representation-id, unit, and offset flags.
- `internal/cli` uses per-command flag sets and short handlers generated
  from one command/flag specification, rejecting unrelated flags (such as
  `inspect --max-bytes`), printing per-action help with numeric ranges, and
  rendering `content capabilities` as human text without `--json`.
- Library, bookmark, and content commands fall back to `--library`,
  `NEMALO_LIBRARY`, or `config.json` `"library"`, resolve relative
  `--library` paths like positionals, imply `--root` for managed library
  directories, and report the library path in use.
- CLI `--json` envelopes add `action`, `status`, `error_code`, and
  `error_message`, and `content search` uses exit 1 for operational
  failures consistently with other commands.
- `internal/nativecheck` replaces deprecated `github.com/charmbracelet/x/vt`
  with `charm.land/cvt` v1.0.0. `AGENTS.md` adopts the shared baseline v1
  block alongside a one-line `CLAUDE.md`.

## 0.1.0-alpha.32

- `nemalo version` reports the release, source commit, commit time, Go
  version, and platform. `version --json` is that identity, including the
  release page. Text output stays `nemalo VERSION` plus the commit when
  the build recorded one, then that page.
- `nemalo doctor` names that release on its own line and in `--json`.
  Doctor stays offline. Whether a newer release exists is
  `nemalo update --check`.
- `nemalo update` installs the newest published release for this platform
  after `SHA256SUMS` matches, and keeps one previous executable beside it.
  `--check` only looks up the release. `--version TAG` installs that
  published release. `--rollback` restores the previous file. The
  downloaded file is not executed. A newer local build names the published
  tag to install. Text and `--json` name the release
  page. `--rollback` names the releases index, because the restored file
  was not executed. `GITHUB_TOKEN` is sent only to api.github.com
  (decision 0115).
- The introduction describes the current library and what it does.

## 0.1.0-alpha.31

- `content search` prints, for each hit, the `content read` command with the
  library, `--root`, `--asset`, and `--cursor`. `--json` is unchanged. MCP
  `content_search` requires both `library` and `query`.
- A provider HTTP failure names the host. A Gutenberg catalog response that
  says the site is down for maintenance includes that reason and the
  `Retry-After` interval, and says records and pinned EPUBs are requested
  from gutenberg.pglaf.org. An HTTP 403 whose body says the address is not
  allowed says the host refused this network address. Other 403 responses
  say the host refused the request. A zero `checked_at` is omitted.
- `install.sh` and `install.ps1` report HTTP 403 or 429 from a release or
  tag lookup as GitHub's API rate limit, including the reset interval when
  `x-ratelimit-reset` is a unix time. The hint names the releases page and
  `GITHUB_TOKEN`. The token is still sent only to api.github.com and is not
  printed (decision 0013).

## 0.1.0-alpha.30

- On Windows, WezTerm 20240203 and any build before nightly
  `20261120-094646` show the EPUB title card. That release's bundled ConPTY
  drops the Kitty graphics placement and left a blank cover column. Other
  WezTerm builds keep the direct placement (decision 0105).

## 0.1.0-alpha.29

- `content search` and MCP `content_search` find whole words in EPUB
  documents and PDF pages. The TUI Passages step opens a hit without
  recording reading. There is no index. `complete` false is not an
  unqualified not-found (decision 0114).
- Unpinned install still chooses the highest non-draft release. When the
  releases list omits one, a higher tag is used only after the by-tag
  release endpoint returns that published release. A tag with no release
  stays ignored (decision 0013).

## 0.1.0-alpha.28

- `nemalo_capabilities` reports provider operations as enabled,
  implemented, or unavailable. `acquisition_start` can download one
  selected OAPEN ORIGINAL file when the server has write, network, and a
  jobs store. It does not search OAPEN, resume that packet, or acquire a
  recording from it. Gutenberg, arXiv, and PMC stay on the CLI and TUI.
  The download still does not import. Import remains a separate preview
  and apply (decision 0113).

## 0.1.0-alpha.27

- A missing library folder names the command that creates it and runs
  `library init`. On Windows that create step is `New-Item`, because
  PowerShell 5 has no `&&`. An existing folder that is not a library names
  `library init` alone. `--json` does not gain these lines.
- `library import` of a folder with no `receipt.json` says it is not an
  intake packet. It names `library import` of the one file when the folder
  holds exactly one importable file, and `library ingest` of the folder.
  A completed packet keeps its existing errors.
- `nemalo read` without a terminal names `content read` with the catalog,
  root, and asset that were passed. A successful import of a held EPUB or
  PDF names `content read` when stdout is not a terminal, and `nemalo read`
  when it is.
- Durable jobs that share a state folder count every unfinished journal
  under one blocking admission lock, including this process. A start whose
  count cannot be read is refused and creates no job. Completing or
  cancelling a job releases that capacity (decision 0045).
- `mcp serve` registers catalog search and evaluation unless `--no-network`
  is set or config.json says `"network": false`. `--allow-network` forces
  them on and cannot be combined with `--no-network`. Writes stay
  `--allow-write`. `acquisition_start` still needs write and network.
  A server with no scope and network off still refuses. An older Nemalo
  refuses a config file that contains `network` (decision 0111).
- CI Intel jobs use `macos-26-intel`. Direct modules are
  `golang.org/x/net` v0.63.0, `golang.org/x/sys` v0.50.0, and
  `golang.org/x/text` v0.44.0. Dependabot stays off (decision 0112).
- Go stays 1.27.4, the newest release. The other direct modules and the
  two development tools are at the newest versions selected on
  2026-12-02, including Bubble Tea v2.2.0, Bubbles v2.2.2, Lip Gloss
  v2.1.1, the MCP Go SDK v1.9.0, Staticcheck v0.8.2, and govulncheck
  from `golang.org/x/vuln` v1.10.0. `actions/setup-go` is v7.1.0.
  A tool error still returns the service envelope: SDK v1.9.0 omits
  the typed output when the result is an error, so Nemalo writes the
  envelope onto the result.

## 0.1.0-alpha.26

- MCP job reads apply the configured scope to recovery diagnostics as well as normal results.

## 0.1.0-alpha.25

- MCP `job_list` returns the newest 100 jobs inside the server's scopes.
  Newer jobs outside those scopes no longer push an older in-scope job off
  the list. `job_get` of a known ID is unchanged (decision 0045).
- The terminal names the next action from search through download, import,
  reading and one-word reading, on the status line and on the selected row.
  A finished download says to import it from Manage. One-word reading opens
  paused and says that Space plays. `Ctrl+\` cycles the sidebar and the side
  details. Plain mode stays linear (decision 0110).
- `evaluate oapen:20.500.12657/N` reads one OAPEN Library item from
  library.oapen.org and lists its ORIGINAL files. `acquire` downloads one
  selected EPUB, PDF, MP3, M4B, or M4A by that bitstream's UUID. `withdrawn`
  must be the string false, and `archived` the string true, before a file
  URL is offered. Bitstream code and rights URI stay declarations. There is
  no OAPEN search, and an interrupted packet cannot be resumed. The same
  evaluation is in the TUI and MCP `catalog_evaluate`. MCP does not acquire
  it (decision 0109).
- Test runs no longer leave acquisition output lock files in the system
  temporary folder; each acquiring test package uses its own folder and
  removes it (decision 0108). Acquisition locking is unchanged.
- On macOS, the installed-tools job still installs the current Homebrew
  ClamAV first. If that build rejects the downloaded virus database, the job
  installs the last Homebrew formula built against OpenSSL 3 and updates
  signatures with that freshclam. Linux keeps the distribution package
  (decision 0093).

## 0.1.0-alpha.24

- `evaluate openalex:WORK` and `evaluate doi:DOI` read one OpenAlex work, free
  and keyless, and list the open access locations OpenAlex states with their
  source, license and version. Nemalo opens none of them. A location on PMC or
  arXiv names its `pmc:` or `arxiv:` identifier to evaluate next. This replaces
  the planned Unpaywall adapter, which needed a contact email; Unpaywall now
  serves the same OpenAlex data. Also in the TUI (`e` on an OpenAlex result)
  and MCP `catalog_evaluate`.
- OpenAlex search now keeps PMCIDs written without the `PMC` prefix, the form
  OpenAlex uses for most works; alpha.23 dropped them.
- MCP `catalog_evaluate` returns a refused identifier as an error envelope
  instead of failing its output schema.
- Help no longer loops when a word is wider than the terminal. In alpha.23,
  `nemalo help evaluate` in a terminal narrower than about 80 columns printed
  blank lines without end; such a word now ends at its first space.
- The native terminal harness now drains a Unix PTY before closing it. Closing
  first could discard the last output a program wrote before exiting, which
  intermittently failed the reader's closing-screen case on Linux. Nemalo itself
  did not change.

## 0.1.0-alpha.23

- `search --source openalex` searches OpenAlex scholarly works, also in the TUI
  Search step (F2) and the MCP `catalog_search` tool. It is keyless, so each
  search counts against OpenAlex's daily budget. Results show a stated DOI,
  PMCID, year, work type and retraction; a PMCID can be evaluated as
  `pmc:PMCID`, and `e` in the TUI prepares that. Nothing is downloaded, and
  `--source all` still searches only the book catalogs.
- WezTerm now shows EPUB covers in holding details, as a Kitty graphics
  placement at the cover's cell. It waits for the frame that blanks those cells,
  so the renderer cannot erase it, and it is lifted while a palette, help, the
  log or a review covers the panel or the details scroll.

## 0.1.0-alpha.22

- Holding details show an EPUB's declared cover in Kitty and Ghostty, through
  Kitty graphics Unicode placeholders, with a title card of the same size
  elsewhere. The cover is read from the book only when its details open, checked
  against its declared type and refused from its header beyond 4096 pixels a side
  or 8 megapixels; nothing is fetched or written. `"covers": "off"` in
  config.json or `NEMALO_COVERS=off` turns covers off.

## 0.1.0-alpha.21

- The terminal interface reports finished work in words from the typed result
  instead of "Complete.", shows elapsed time and phase while work runs, a byte
  bar for acquisitions, outcome toasts in the footer and a session message log
  (`L`). `NEMALO_REDUCE_MOTION`, `--plain` and `TERM=dumb` keep the screen still.
- Race-built content tests extend the request deadline so a slow, contended
  runner cannot fail the full-size navigation fixture; production keeps 15 s.

## 0.1.0-alpha.20

- The terminal interface groups its operations into sections (Home, Discover,
  Library, Collections, Check files, Manage, Jobs) with titled panels, a sections
  sidebar at 100 columns and wider, and a one-line footer. Every existing key and
  Alt shortcut still works; Tab follows section order. `nemalo tui --plain`, or
  `TERM=dumb`, keeps a linear layout without panels for screen readers and
  magnifiers.
- One action registry drives the footer, a searchable `Ctrl+O` palette, a Space
  menu of the selected item's actions and `?` help. Network actions are marked,
  reviews still need their own Enter, and actions that run on Enter, use the
  network or write without a review are only prepared, never run, from a list.
- The interface opens on Home: an offline, read-only overview of the configured
  library (status, holdings by status, scanner availability from the same
  lookups as `doctor`, saved bookmarks, recorded jobs), with first-run choices
  when no library is configured. The configured library prefills the library
  fields of other steps.
- Holdings, search results, evaluation files and jobs share one card with status
  chips from typed values and a short identity; `y` sends the full identity to
  the terminal clipboard with OSC 52. The full report keeps every recorded field.
- Lists align their columns, `/` filters the loaded page as you type without a
  request, Down and Up continue past the ends (network pages only on Enter on
  their own row), and the panel layout accepts clicks and the wheel. Mouse
  behaviour in real terminals is not yet observed; person-run accessibility
  checks remain open.

## 0.1.0-alpha.19

- Evaluate one PubMed Central article version and acquire its explicitly selected
  eligible PDF through the PMC Cloud Service. Preserve version-specific rights,
  retraction and manuscript declarations, NLM acknowledgement, declared size and
  MD5, and measured SHA-256. Use the existing intake, scanner and import services.
  PMC has no search, MCP tool, collection selection or byte resume.
- Share paced request and retry handling between arXiv and PMC, retaining
  arXiv's three-second interval. TUI acquisition reviews resolve an unversioned
  PMC selection and retain interrupted PMC/arXiv packets without offering resume.
- Native CI and installer checks now cover every shipped architecture: Linux,
  macOS and Windows on amd64 and arm64. Windows arm64 has no Go race detector.
  Person-run host and accessibility acceptance remains open.

## 0.1.0-alpha.18

- Fix a panic in EPUB navigation and NCX parsing: a crafted contents document
  could crash the CLI, TUI or MCP server instead of being refused. Found by the
  new hosted fuzzing release step; the failing input is a permanent test case.

- Add `Ctrl+O` in the terminal interface, listing every function-key and
  control-key action of the current view for keyboards and terminals where
  function keys are awkward. Text fields now use the terminal's real cursor, so
  screen magnifiers and readers can follow it, and `r` replays evidence as F3
  does. Write reviews still require their own physical Enter.

- `nemalo doctor` now reports 7-Zip when only `7zz` is installed, as with
  Homebrew's `sevenzip`, matching what archive intake already used.

- Check the schema version of intake receipts, recording receipts and cleanup
  manifests. Refusals caused by an unknown control file or a newer record now
  say a newer Nemalo may have written it. Libraries from earlier alphas open in
  place without migration; see `docs/FORMATS.md`.

- Add a TUI Jobs view (State, F10) over a non-mutating, library-scoped job
  snapshot (`jobs snapshot LIBRARY --json`); it never reconciles or prunes jobs.
  Browse collections and review an acquisition bound to its exact preview.

- In the reader: find exact source text across the whole book, choose declared
  contents or PDF pages, keep the reading place through help and page context,
  and open explicit citation and evidence reports from Read (F2/F4).

- Write-review dialogs accept only physical keystrokes; committed text that
  spells `enter` or `esc` cannot confirm or dismiss a review.

- Add opt-in `nemalo-evidence/1` to managed content reads, with exact source
  quotations or delivered audio hashes, typed ranges, declared identities and
  single-request coverage. Replay compares metadata, the original explicit
  selection and the complete retrieved result; it grants no scope or decoder
  permission. Add read-only CSL-JSON citation export with separate unknowns and
  provenance, and shared agent guidance for structural reading and qualification.
  Record bounded native and semantic review separately from exact hosted stage
  acceptance; this source work is not a release.

- Add explicit `mp4-pcm/1` content access with `--decode` on every invocation,
  including continuation. Reuse the installed FFmpeg adapter to measure and hash
  a complete sequential output while retaining only bounded samples, returned
  as a small mono PCM WAV. MCP adds separate decoder tools only with independent
  `--allow-decode`; ordinary content tools never decode. Keep source declarations,
  encoded ticks, actual output samples and unknown presentation mapping separate.
  Preparation can need 2 GiB private disk and 8 GiB streamed PCM; this is not a
  release or completed stage-wide acceptance.

- Add explicit `mp4-audio/2` original packet access and bounded sample-entry
  evidence through shared CLI/JSON/MCP services. Bind reads to a verified private
  source copy, preserve exact packet continuations and decimal tick strings, and
  keep separate asset, initialization and payload hashes. Preparation can need
  2 GiB temporary disk and 4 GiB source reads. Decoded timing and playable range
  handoff remain unfinished; `mp4-audio/1` stays units-only. MCP content output
  schemas now describe base64 byte strings consistently with the JSON encoder.

- Prepare internal exact MP4 packet selections through the existing parser,
  preserving source byte positions and media-table timing with bounded reads.
  This is groundwork for audio ranges; public `mp4-audio/1` remains units-only
  and no decoder is added to content access.

- Read complete supported nested volume sets through shared intake, preserving
  original source chains and every continuation. Completely covered trees with
  verified held leaves use distinct `archive-tree/3`; fresh purge repeats the
  whole proof and partial recovery binds the original evidence without
  reconstruction. Earlier proof scopes stay unchanged, raw restore needs no
  reader, and unsupported or uncertain sources stay preserved.

- Add internal opt-in nested-volume intake and read-only coverage through the
  existing checked set adapters. Preserve every original part and source chain,
  share work limits across groups, and refuse ambiguous or failed parts. All
  application callers stayed disabled in that read-only increment; existing
  proof IDs gained no authority from its separate child-set evidence.

- Clean completely covered old-name root RAR4/RAR5 sets under distinct versioned
  proofs after exact held-leaf and source checks. Fresh purge repeats the whole
  proof; partial recovery uses immutable original evidence and verified remaining
  bytes. Earlier proofs retain their scopes, raw restore replaces nothing, and
  unsupported material stays preserved. Nested sets need the separate tree
  authority above.

- Add opt-in read-only old-name RAR4/RAR5 set coverage with distinct internal
  evidence, strict physical and reader-table binding, and shared work limits.
  This read-only increment kept application cleanup disabled until its separate
  verified writer contract; that root-only evidence did not cover nested sets.

- Keep EPUBs with active URI indicators in review even when antivirus reports no
  detections. Recognize encoded and whitespace-separated script schemes, data
  navigation, and XHTML XLink aliases without treating metadata attributes as
  navigation. Bound XML inspection and preserve static images, ordinary links,
  extractor identities and eligible source continuations.

- Read old-name RAR sets across supported later starting positions and letter
  rollovers by recognizing exact isolated-reader fallback names. Keep checked
  volume identity, split continuity and a clean assembled table; these sources
  still cannot gain cleanup authority from intake diagnostics alone.

- Change the tagline to "Knowledge is power." in help, the terminal interface and
  packaged guides. Shorten the README and refresh its application-view captures;
  detailed capabilities and limitations remain in the linked operation guides.

## 0.1.0-alpha.17

Seventeenth native prerelease. The roadmap now orders the remaining 1.0 work by dependency and brings cited evidence for agent-led reading before 1.0 ([decision 0048](docs/decisions/0048-cited-evidence-before-1-0.md)). Holdings relate by the identifiers their sources declare, collections of exact selections are resolved against the library and acquired idempotently, and 7z archives and split sets can be cleaned up after import.

- Collections, related holdings, and 7z cleanup were reviewed adversarially before release; the fixes are listed below.
- `library cleanup` moves 7z archives, and split 7z sets as one entry, when every member is held and 7-Zip lists the archive with no comment, offset, or tail and with its header and packed sizes filling the file; restore and purge handle a set volume by volume. A RAR stays, since it can carry blocks no listing accounts for. A ZIP now moves only when its entries and directory cover every byte, and a ZIP or 7z member marked as a directory that holds data is reported and keeps its archive ([decision 0051](docs/decisions/0051-cleanup-of-7z-and-split-sets.md)).
- Review fixes for collections: a receipted recording, or a packet whose receipt records a detection, is no longer resumed or offered for ingest; identical tracks count by position; a packet that cannot resume is reported as retained; a resume starts only within the remaining `--max-total-bytes`, and `--max-recording-bytes` applies; collection files with trailing data or repeated keys are refused.
- Collections: a JSON file of exact selections (Archive files and recordings, Gutenberg EPUBs, arXiv versions). `collection status COLLECTION LIBRARY` and the MCP tool `collection_status` resolve each item against holdings offline; `collection acquire COLLECTION LIBRARY --output INTAKE` previews and, with `--apply`, acquires only what the library does not hold, one item at a time through the acquire service, resuming interrupted packets, leaving other existing packets untouched, and honoring `--max-total-bytes`. Running it again fetches only what is still missing ([decision 0050](docs/decisions/0050-collections.md)).
- An Archive evaluation lists the ISBN and Open Library edition and work keys the item declares, and import records valid ones on the source. `library related LIBRARY [--asset ID]` and the MCP tool `library_related` group holdings that share a stated work, edition, or version, versions of one arXiv paper, a narration, or files of one source item, each with its evidence; nothing is merged and titles are never compared. An ISBN-10 and its ISBN-13 relate as one edition, groups are paged, and a library holding a source identity needs this version or newer ([decision 0049](docs/decisions/0049-declared-identifiers-and-related-holdings.md)).

## 0.1.0-alpha.16

Sixteenth native prerelease. One explicit arXiv paper version can be evaluated and acquired, MCP servers run long work as durable jobs that a terminal can read and cancel, split 7z and RAR volume sets are read whole, and recordings of one reading are related by narration.

- The volume sets, jobs, and arXiv provider were reviewed adversarially before release. A RAR comment can no longer stand in for 7-Zip's volume count, a split 7z must end exactly where its volumes end, and a set in a folder holding `!/` is reported as failed with every volume. A job cancelled from another process while queued does not start. A `Retry-After` from arXiv only delays later requests, one shared client holds one connection per host, and a versioned arXiv answer naming another version is refused.
- `evaluate arxiv:ID[vN]` resolves one arXiv paper version (an unversioned identifier to the latest), with its title, authors, dates, DOI, category, and a PDF length the host declares; the license arXiv records for the latest version is applied only to that version. `acquire arxiv:IDvN --file IDvN.pdf` downloads that PDF from export.arxiv.org, checked against the declared length, then assessed, scanned, and imported like any PDF. Every arXiv request keeps arXiv's pace of one every three seconds ([decision 0047](docs/decisions/0047-arxiv-selected-versions.md); issue 19).
- `nemalo jobs list`, `jobs get ID`, and `jobs cancel ID` read and cancel the durable jobs MCP servers started, from the same journals.
- `library ingest` reads split 7z sets (`NAME.7z.001`, ...) and RAR volume sets (`NAME.part1.rar`, ...) whole through their first volume. A split 7z is joined in order; a RAR set is read only when 7-Zip names it multi-volume with exactly the volumes found. The other volumes are reported as parts of the set, and a set with a missing volume is preserved ([decision 0046](docs/decisions/0046-archive-volume-sets.md)).
- `nemalo mcp serve --allow-write` runs long work as durable jobs: `library_rescan_start`, and with `--allow-network` `acquisition_start` for a selected Archive file or a whole recording, return a job ID at once, and `job_get`, `job_list`, and `job_cancel` read and stop them. Each job is journaled in the state folder and owned through an operating system lock, so its status, progress, and result outlive the call and the connection; the server finishes running jobs before it exits, and a job whose process ended is recorded as interrupted and can be resumed. Only Archive sources are accepted, a server shows only jobs inside its scopes, another process can cancel a job, jobs queued at disconnect do not start, and servers sharing a state folder share one bound ([decision 0045](docs/decisions/0045-durable-mcp-jobs.md)).
- An acquisition holds a lock named by its output folder, so two acquisitions, from jobs or terminals, never write one packet at once.
- `library recordings` relates recordings of the same reading. An audio source records a narration (`librivox:PROJECT`) only when its LibriVox project names the same Archive item back, and recordings in different formats of that reading are grouped under it; different readings of one text stay apart, and nothing is grouped by title. A held M4B is now a single-file recording, probed from its sample tables. A library holding a narration record needs this version or newer ([decision 0044](docs/decisions/0044-narration-identity.md)).
- The MP4 reader is `nemalo.mp4.samples/2`: only audio samples must lie inside media data. Cover art and chapter titles some writers place after the media data are noted, not findings, so such LibriVox M4Bs from Archive are no longer held in review.
- The installers ask for the release list again, up to three times, when it names no release, since GitHub's list has briefly answered with none while releases existed.

## 0.1.0-alpha.15

Fifteenth native prerelease. Held cleanup copies can be purged once the library holds the same verified bytes, audio can be decoded in full by an installed FFmpeg, RAR and 7z archives are read through an installed 7-Zip, and every source can be searched at once.

- The RAR and 7z reader was reviewed adversarially before release. 7-Zip is now held to the handler the file's signature names, so a tar or cpio renamed `.rar` is refused; links stated by a `Mode` or link key, members without a CRC, and names that are also folders are not extracted; a hex attribute word no longer makes a book look like a folder; and one archive has a single extraction deadline and at most 1,000 runs. A `--decode` or `--epubcheck` that does not apply is named in the report.
- `search QUERY --source all` searches Open Library and Internet Archive at once, and the local Gutenberg catalog when one is configured, each by relevance in its own section with its own status. A source that fails or is not configured says why without hiding the others, results are not ranked against each other, and the search fails only when no source completed.
- `library ingest` imports the supported members of RAR and 7z archives when 7-Zip (`7zz`, `7z`, or `7za`) is installed. The archive is copied to a private snapshot and listed; every member is accounted for as in a ZIP, and each eligible member is extracted alone, by exact name with wildcards off, to standard output into a flat staging name, and must match its listed size and CRC. No member name is ever a path on disk, and 7-Zip never waits for a password. Without 7-Zip the archive is preserved as before ([decision 0043](docs/decisions/0043-rar-and-7z-through-7-zip.md)).
- `check FILE --decode` decodes an MP3, M4B, or M4A in full with the installed FFmpeg and FFprobe and reports the decoded duration and decoder errors beside the probed timing. Decoder errors, a requested decode that did not pass, or a decoded duration more than a second from the encoded one are review findings. FFmpeg reads only the snapshot through the file protocol and a fixed demuxer, so no network request or playlist is followed. `doctor` lists both tools ([decision 0042](docs/decisions/0042-optional-ffmpeg-decode.md)).
- A check's five-minute bound now covers only its snapshot and inspection; a scan, EPUBCheck, or decode keeps its own deadline by size, so a large file is not cut short.
- `library purge LIBRARY --cleanup ID` previews, and with `--apply --plan DIGEST` removes, a completed cleanup's held copies whose bytes are a current holding with verified stored bytes, and held ZIPs whose every member is. A packet's receipt and intent, copies that changed, and copies the library cannot vouch for stay. The purge is journaled with a manifest and resumes after an interruption; restore reports a purged file as purged. `--stop` closes a purge that cannot finish, and the TUI previews one with Ctrl+P in State. A library with a purge record needs this version or newer ([decision 0041](docs/decisions/0041-purge-held-sources.md)).
- `check --epubcheck` was validated against the official EPUBCheck 5.4.0: valid Gutenberg EPUBs pass, and a document with an unknown element reports `RSC-005` errors with their location and stays in review ([decision 0038](docs/decisions/0038-optional-epubcheck.md)).
- Restore, cleanup, and check open every folder of a held copy without following links. Before, a link planted in a cleanup's holding area that led into `assets/` let restore remove a stored asset after returning its bytes.

## 0.1.0-alpha.14

Fourteenth native prerelease. M4B audiobooks and M4A tracks join the checked formats, single-file audiobooks up to 2 GiB can be acquired and held, a ClamAV limit is no longer mistaken for a detection, and EPUBs with only font obfuscation are readable.

- The MP4 sample table reader was reviewed adversarially before release. A second sample size table that crashed the probe, protection hidden by box order or a second sample description, empty samples that skipped placement checks, a chapter track that could allocate over 100 MiB from a tiny file, and a 64-bit size overflow are fixed, each with a regression test.
- M4B audiobooks and M4A tracks can be checked, imported, ingested, acquired from Archive with `acquire --file`, and listed with `library list --format m4b`. Their sample tables are read without loading or decoding audio, and every sample must lie inside the file: a cut-short download, misplaced or overlapping samples, a fragmented file, or protected audio keeps it in review, and protection is an access restriction. With a clean scan such a file is `checked`. `content units --representation mp4-audio/1` and the TUI list the timing and the QuickTime or Nero chapters; a player gets the file through `library open`. A library that holds an M4B or M4A needs this version or newer ([decision 0039](docs/decisions/0039-mp4-audio-samples.md)).
- An M4B or M4A may be up to 2 GiB; EPUB, PDF, and MP3 stay at 256 MiB because they are parsed in memory. `acquire --file` defaults its budget to the format's limit. A check refuses a snapshot that would not fit in the temporary folder. An acquisition allows five minutes plus a second per 512 KiB, and a download that delivers nothing for 60 seconds is continued from its bytes like a dropped connection. `mp4-audio/1` reads large holdings at offsets and then hashes the whole file. A library that holds a file over 256 MiB needs this version or newer ([decision 0040](docs/decisions/0040-large-mp4-audio-and-scan-limits.md)).
- ClamAV now scans files up to 2 GiB, with a deadline that grows with file size. A ClamAV limit alert such as `Heuristics.Limits.Exceeded.MaxScanSize` names bytes it did not scan: it is now an incomplete scan, never a detection, so a large file is no longer quarantined as malware for exceeding a limit. A real detection beside it is still a detection.
- `check` shows MP3 frame and MP4 sample facts in its text output.
- The `library import` help and rescan limitations no longer say that only EPUBs can be checked or rescanned.
- `check --epubcheck` runs an installed EPUBCheck on an EPUB and lists its errors and warnings. Reported errors, or a requested check that could not run, are review findings. It is optional and not part of the checked policy ([decision 0038](docs/decisions/0038-optional-epubcheck.md)).
- `library list LIBRARY --language TAG` and MCP `library_list` `language` keep holdings that declare that base language, so `en`, `en-US`, and `eng` are one. Free text such as `English` is never read as a language, and holdings without a readable tag are counted ([decision 0037](docs/decisions/0037-base-language-filter.md)).
- An EPUB whose only encryption is font obfuscation is no longer held for review or refused by content access; the obfuscated fonts are recorded. Other encryption, a wrapped key, an unreadable declaration, or an Adobe or LCP DRM license still keeps it in review, and an obfuscated font is never served as a resource ([decision 0036](docs/decisions/0036-epub-font-obfuscation.md)).

## 0.1.0-alpha.13

Thirteenth native prerelease. PDFs and MP3s can now be checked, agents can import through a previewed plan, LibriVox readers are credited per track, and downloads, catalogs, and the journal recover from interrupted transfers, full disks, and torn writes.

- Evaluating a LibriVox item on Archive reads the LibriVox project its call number names. When the project names the item back and its sections match the tracks by count and declared length, each track is credited with its readers; acquisition and ingest keep them, and `library recordings` lists them as narrators. Otherwise no reader is credited ([decision 0035](docs/decisions/0035-librivox-readers.md)).
- A file request that fails before any body, with a transport error or a 429 or 5xx answer, is sent again up to three times in all, honoring a short `Retry-After`.
- Tests cover every writer refused as busy while another holds the library, racing imports, and an unwritable store or control folder that recovers once writable.
- `nemalo mcp serve --allow-write` adds `library_import_preview` and `library_import_apply`. An apply stores only the plan digest its preview returned and writes nothing when the source, its assessment, the scan choice, or the library changed. Sources are never changed, and the plugins stay read-only ([decision 0034](docs/decisions/0034-mcp-import-tools.md)).
- `library import` previews show a plan digest, and `--apply --plan DIGEST` applies only that plan.
- `check` and import index an MP3's frames. A declared frame count the file does not hold (a cut-short download) or bytes between frames (damage) keep it in review; a trailing nonstandard tag or a differing ID3 length is noted. A cleanly indexed MP3 with a clean scan is now `checked`, and `library rescan` promotes MP3s already held. A library that holds a checked MP3 needs this version or newer ([decision 0033](docs/decisions/0033-mp3-checked-policy.md)).
- `check` and import examine a PDF's active content: JavaScript, launch and automatic actions, embedded files, form submission, remote references, rich media, and XFA forms are findings that keep it in review, and web links are counted. A PDF whose page tree and active content were fully examined and clean, with a clean scan, is now `checked`, like an EPUB. `library rescan` promotes such PDFs already held. A library that holds a checked PDF needs this version or newer ([decision 0032](docs/decisions/0032-pdf-checked-policy.md)).
- A library journal line cut short by a crash or a full disk no longer blocks the library. Its complete lines are read, `library check` reports the interrupted write, and the next library write removes the unterminated bytes. A longer unterminated tail is kept for review. Tests fill the disk during import copies, journal lines, cleanup copies, and exports, and fail the scanner, and each leaves the sources intact and the library recoverable.
- Downloads, imports, ZIP extraction, cleanup copies, and exports check the free space of their folder first and refuse a write that would leave less than 64 MiB free, naming the needed and free sizes. An import is refused before any journal entry. Free space that cannot be read does not refuse a write.
- A transport failure is judged by its cause: a reset, refused, or unreachable socket, a temporary DNS failure, a timeout, or a body that ended early. A refused destination or other request error is not retried.
- Search, evaluation, and the Gutenberg bibliographic record retry a dropped connection, a timeout, or HTTP 429, 500, 502, 503, or 504 at most twice, inside the same 30-second deadline and one-request-per-second pacing, after any `Retry-After`. A wait past the deadline ends the request and says when to try again. A 404 or other error is not retried, and the record is never fetched from another host.
- `catalog fetch gutenberg` continues a download that gutenberg.org drops partway, up to three times, with a `Range` request bound to the first response's strong validator. It accepts only exactly the missing bytes of the same length, starts again when the catalog changed, and still checks the declared length and every row.
- `acquire` continues its own transfer after a dropped connection, up to three times, when the source sent a strong validator. Each continuation is a checked resume of only the missing bytes, and the whole file is verified at the end. A refused resume, a mismatch, the budget, or cancellation stops at once and keeps the packet. Recording tracks continue in place the same way.
- The installers retry a dropped connection, a timeout, or a server error up to three times, starting each try from an empty file. A missing release says so at once, and a failure to write the download says the temporary folder may be full instead of reporting a download failure. A temporary folder that cannot be created falls back to `~/.cache` or `%LOCALAPPDATA%`.

## 0.1.0-alpha.12

Twelfth native prerelease. Closes issues 20 through 35.

- The reader flows a hard-wrapped EPUB paragraph, such as every Project Gutenberg paragraph, as one paragraph. Only a block end gets a blank row and the paragraph hold in word mode. An explicit line break, as in verse, keeps its line. `epub-text/2` and `epub-nav/1` ranges now list these structural line feeds in `breaks`; the text, its offsets, and representation identities are unchanged. Closes issue 23.
- Gutenberg search results show the catalog's Type and Issued date, such as `Text, issued 1998-06-01` or `Sound, issued 2007-02-03`, in the CLI and TUI, and as `media_type` and `issued` in JSON. A text and its recordings no longer look identical. Closes issue 24.
- Each step of the first-book path names the next command: a local Gutenberg evaluation names `evaluate --files`, an evaluation names `acquire` for the first eligible EPUB or PDF, an acquisition names `library import`, a preview names `--apply`, and an import names `read`. Scan guidance follows these lines instead of replacing them. The README quick start goes from the catalog to the reader. Closes issue 25.
- Suggested commands quote source file names and paths for the shell. They were Go-quoted before, and a shell expands `$(...)` inside double quotes. A name with a control or format character is not offered.
- Errors print as one plain sentence. A refused request names the host and the reason instead of the encoded URL, for example `nemalo: request to archive.org failed: archive.org resolved to a non-public address`, and a missing library folder says so. `--json` keeps the full message. Closes issue 27.
- `library init`, `acquire`, `library import`, and `catalog fetch` print only the error when they fail before doing anything, instead of a block of empty values. An interrupted catalog download says how much arrived and that nothing was kept. Closes issue 28.
- Human output reads as labelled values and sentences instead of Go values. Empty values and lists are left out, status tokens read as words (`Status: review (unscanned)`, `File rights: not resolved at file level`), and source text is shown without Go quotes on one row with control characters escaped. This covers search, evaluate, acquire, check, content, bookmarks, and every library command. `--json` keeps every field and exact token. Closes issue 29.
- The terminal interface follows the same rules: browser rows, details panes, review screens, and status messages show file names and paths without Go quotes, status values as words, and no empty lists. A path is quoted only when spaces or control characters would otherwise hide its exact value. Closes issue 30.
- `nemalo doctor` prints a short text summary by default: paths, configuration, the recommended scanner and its signature age, the descriptor bridge, optional tools, and a `Next:` line for each thing that needs action. `doctor --json` is the full report, which was the default before. Closes issue 31.
- `p` and `s` in TUI Read open the reader exactly where the last successful excerpt began, including after a continuation, instead of at the start of its unit. An excerpt of a declared entry reopens that entry there, so pages stop at its declared end even after it crossed into another spine file. A failed read does not move the place, and another asset or root never reuses it. At the end of a declared entry, a page key says so instead of waiting for another range. Closes issue 20.
- `f` in the reader lists the page's EPUB links with their source labels and status. A source-declared note reference is marked as one; other links are not presumed to be notes. Enter reads one note's bounded part, or the paragraph a `[1]` marker starts, and Escape returns to the exact passage, paused in word mode. Long notes continue within their part. Notes nest four deep. External, missing, and off-spine targets are never followed, and bookmarks stay with the passage. `epub-structure/1` ranges now carry the same `breaks` as `epub-text/2`. Closes issue 21.
- List an EPUB's declared page labels, such as `iv` or `42`, with `content pages`, MCP `content_pages`, or `g` in TUI Read, and read from one with `epub-page-list/1` by reference or exact label. A duplicate label lists its candidates. The package's stated pagination source is shown, or `unknown`. A page end is given only when the next marker follows. Page labels are the book's own markers, never generated, and the table of contents and its ids are unchanged ([decision 0031](docs/decisions/0031-epub-page-list.md)). Closes issue 22.
- A failed `content` request prints only the error.
- `nemalo help` is a one-screen overview grouped by find, acquire, check, keep, and read. `nemalo help COMMAND` and `COMMAND --help` print that command's options and limits, with today's text. Help wraps to a terminal narrower than 80 columns. `nemalo --version` and `nemalo version` print the version and, when built from a source checkout, the commit. Closes issue 34.
- The TUI uses the terminal's own ANSI colours: blue accent, green for done, yellow for work and attention, red for failures and detections, and dim context. It no longer emits truecolor values that assumed a dark background, which left about 2:1 contrast on light themes. The status line's colour comes from the operation's result, not from words in the status. Closes issue 32.
- TUI mode labels never split from their number: when every name does not fit, the other modes show their numbers and the selected mode keeps its name. Field hints and context lines end at a whole word, the footer is one line when it fits, and the reader no longer repeats the unit label above its own heading. Closes issue 33.
- Closing the reader prints one line, such as `Closed at Chapter One, 12% through. Nothing about this reading was recorded.`, naming the book's declared contents entry, or the unit, and how far through it is. The exact unit and byte stay in the full report and in `nemalo read`'s return command. A saved bookmark is mentioned only when it is at another place. Closes issue 35.

## 0.1.0-alpha.11

Eleventh native prerelease.

- The installers choose the highest semantic version among published releases. The GitHub releases list does not put that version first. After 0.1.0-alpha.10 was published, the first list item was still v0.1.0-alpha.9
  ([decision 0013](docs/decisions/0013-release-installer-scripts.md)).
- List editions of one Open Library work, then read one edition. A page whose entry count differs from the requested window is refused. When that edition's `ocaid` names one Archive item, evaluation continues with that item's existing metadata. Search does not read work-level Archive identifiers. Acquire remains `archive:ITEM`. There is no Open Library edition MCP tool
  ([decision 0030](docs/decisions/0030-openlibrary-selected-edition.md)).

## 0.1.0-alpha.10

Tenth native prerelease.

- Acquire one selected Project Gutenberg EPUB. `evaluate gutenberg:NUMBER --files` fetches one bibliographic record from gutenberg.pglaf.org and lists the files that record names. `acquire gutenberg:NUMBER --file NAME --output NEW_DIRECTORY` downloads one of `N.epub.noimages`, `N.epub.images`, or `N.epub3.images` into untrusted intake. The record has no checksum. A declared extent that differs from the response length is recorded, and the transfer checks the response length. Other formats are listed and not downloaded. Search still reads only the local catalog. There is no Gutenberg MCP tool
  ([decision 0029](docs/decisions/0029-gutenberg-selected-epub.md)).
- An interrupted download is offered for `--resume` only when that response had a strong validator. A packet that has partial bytes and no strong validator says to start a new output.

## 0.1.0-alpha.9

Ninth native prerelease. Closes issues 11, 12, 13, 14, 15, 16, 17, and 18.

- Search and evaluate a local Project Gutenberg catalog. `catalog fetch gutenberg --output FILE` downloads the official CSV. Search does not contact gutenberg.org, ranks results on this machine, and lists no ebook files
  ([decision 0028](docs/decisions/0028-gutenberg-local-catalog.md)).
- A failed search prints only the error. It does not print a zero-match page.
- `library cleanup` on a missing library prints only `library not found`. It does not print a preview.
- `nemalo read` names a missing `--root` or `--asset`. For a managed library, `--root` is the catalog folder. `read` and `tui` require an interactive terminal and say so, with exit 2, before starting the interface.
- The reader footer keeps `q close` visible at 80 columns. `?` lists the keys. A resize, or a switch between pages and one word at a time, repaints the whole frame.
- In Evaluate, `a` or `d` with an empty Intake field asks for a folder (Ctrl+N) before review.
- An acquisition that fails before any bytes says to start a new output. `--resume` is offered when the packet has a transfer record and partial bytes.

## 0.1.0-alpha.8

Eighth native prerelease. Closes issues 9 and 10.

- `nemalo read` and `p` or `s` in TUI Read open a full-screen reader for EPUB
  and PDF text: pages sized to the terminal, or one word at a time with
  sentence pauses, starting paused at 250 words per minute. Omitted images and
  tables are shown where they were omitted, PDF pages keep their lines, and an
  unreadable unit stops reading until you choose the next one. Closing prints
  the position to return to and does not save a bookmark
  ([decision 0025](docs/decisions/0025-terminal-reading.md)).
- `content navigation` and `--representation epub-nav/1` (MCP
  `content_navigation`; TUI Read: `c`) list source-declared EPUB 3 nav and
  EPUB 2 NCX entries. A read follows one entry until the next entry that is
  not nested inside it. A short result and the end of a spine file are
  reported separately from that end. When both sources exist, a read names
  `--navigation nav-doc` or `--navigation ncx`. `epub-structure/1` heading
  parts are unchanged
  ([decision 0026](docs/decisions/0026-epub-navigation-and-chapter-selection.md)).
- Explicit bookmarks: `bookmark enable`, `disable`, `list`, `save`, `note`,
  `delete`, `export`, `import`, and `resume`. Enable creates
  `.nemalo/bookmarks.jsonl`. Reading, repeating, continuing, and closing write
  nothing. In the TUI, `m` saves the place on screen and `'` restores it. A
  changed or missing file is reported and is not remapped. A note stays
  separate from the book. There is no reading acknowledgement. MCP does not
  read or write bookmarks. A library with the bookmark file needs this version
  or newer to open its control directory
  ([decision 0027](docs/decisions/0027-explicit-local-bookmarks.md)).

## 0.1.0-alpha.7

Seventh native prerelease.

- `library check LIBRARY` (MCP `library_check`; TUI Audit with a library folder)
  verifies the whole library read-only: stored and held bytes, untracked and
  partial store files, unfinished operations, and review counts with next steps.
- TUI: `d` on an interrupted packet reviews resuming it, and after a cleanup F9
  previews restoring it.
- Resume an interrupted download: `acquire ... --file NAME --output PACKET
  --resume` requests only the missing bytes with `If-Range` on the strong ETag
  recorded before the body, accepts only exactly that range, and verifies the
  whole file as one transfer. Interrupted recording tracks resume in place.
- Recoverable source cleanup: `library cleanup LIBRARY FOLDER` previews every
  entry with a disposition, reason, and plan digest; `--apply --plan DIGEST`
  moves into `<library>/cleanup/<id>/` loose files whose exact bytes the library
  holds (stored bytes verified), intake packets whose receipt binds held content,
  and ZIPs whose every member is held, through verified copies and a journal that
  resumes after an interruption. `--stop` closes a cleanup that cannot finish.
  `library restore` returns every held file without replacing anything, and
  `library restore --stop` closes a restore that cannot finish. TUI: F9
  in State. Nothing is purged. Libraries with a cleanup journal cannot be opened
  by earlier prereleases.

## 0.1.0-alpha.6

Sixth native prerelease. Closes issues 1 and 2.

- PDF pages and text: `--representation pdf-text/1` reads one unit per physical
  page with its printed page label, text in content-stream order, and located
  gaps for images, font codes without a Unicode mapping, and pages without a text
  layer, in CLI, JSON, TUI Read, and MCP. `check` walks the page tree and records
  page count and labels; a file with only PDF header and end markers now needs
  review. Uses `github.com/digitorus/pdf` for object parsing, behind budgets.
- `content locate --text` (MCP `content_locate`) finds exact quotations in EPUB
  or PDF text and returns page or unit, offsets, and a cursor that reads each back.
- Recording manifests: `library recordings LIBRARY [--source archive:ITEM]`,
  the MCP `library_recordings` tool, and `t` in TUI Holdings list each held
  recording's tracks in declared order with exact assets, missing positions, and
  conflicts. With a source, each track's stored bytes are verified and indexed
  for probed duration, chapters, and offset in the recording. Track titles and
  declared durations are now recorded at acquisition.

## 0.1.0-alpha.5

Fifth native prerelease.

- List and search a managed library: `library list LIBRARY` with `--query`,
  `--format`, and `--status checked|review`, in the TUI Holdings operation, and
  through the MCP `library_list` tool.
- Open a holding in the default application or `--app` through a verified
  read-only copy in the Nemalo handoff folder (TUI: `o`), and export a verified
  copy with `library export`. Stored files are never handed to readers, because
  some readers write annotations into the files they open.
- Ingest a whole folder with `library ingest LIBRARY FOLDER [--apply] [--scan]`
  (TUI: F8 with a folder): loose EPUB, PDF, and MP3 files, intake packets, and
  ZIP members extracted into private staging with path, size, ratio, and CRC
  checks, through the same import and journal. Every entry is accounted for and
  the folder is never changed. Archive members are recorded as
  `ARCHIVE!/MEMBER`, which earlier prereleases cannot read. An intake packet
  without a receipt is listed, never imported as a loose file.
- Acquire a whole LibriVox recording with `acquire archive:ITEM --recording
  FORMAT --output DIRECTORY` (TUI: `a` in Evaluate). Evaluation lists each
  item's recordings in declared track order. Tracks become ordinary intake
  packets with shared checks, scans, and quarantine; ClamAV scans them in
  batches; `recording.json` is written last. `--resume` keeps completed tracks
  and refetches the rest under new names. Ingest records each track's place,
  shown as "Track N of M", which earlier prereleases cannot read.
- Install the read-only MCP tools as a Claude Code plugin
  (`/plugin marketplace add blisspixel/nemalo`, then
  `/plugin install nemalo@nemalo`), which asks for the library folder, or as an
  Agent Plugins 1.0 package. Both include a skill that explains the tools and
  how to read their evidence. The `nemalo` executable must be on PATH.

## 0.1.0-alpha.4

Fourth native prerelease.

- Index MP3 frames with `--representation mpeg-audio/1`: probed sample rate,
  channels, frames, and encoded duration, kept separate from declared info-frame
  counts, encoder delay and padding, and ID3 text, length, and chapters. Reads
  return whole-frame byte ranges with decoder preroll and exact sample bounds,
  over CLI, JSON, MCP, and TUI Read. Nothing is decoded. Ranges decoded bit-exactly
  against a whole-file FFmpeg decode on synthesized and LibriVox files.
- Validated the MCP server with a real host: Claude Code on Windows read one
  book, switched to another, and resumed the first from its continuation at
  the exact byte where it stopped.
- Check MCP tool paths lexically against the scopes before any filesystem
  access, so a Windows UNC path cannot trigger a network connection, and
  return one error for missing and outside paths. Skip a configured folder
  that does not exist yet instead of refusing to start.
- Bound audio indexing memory: compact per-frame records and ID3 text capped
  before decoding.

## 0.1.0-alpha.3

Third native prerelease. It resolves
issues 3 through 8.

- Accept Internet Archive downloads redirected to `eu` data nodes, beside `us`
  and `ca`. Arbitrary archive.org subdomains stay refused.
- Keep Archive search in Archive's relevance order instead of identifier order.
  `--sort identifier` pages repeatably and `--sort downloads` ranks by declared
  download count, a popularity signal. Each result names its order. TUI F3
  cycles the Archive order.
- Make `epub-text/2` the default text representation. Illustrated documents stay
  readable; each omitted image, table, MathML, SVG, or media element is located
  as a gap with its source alt text, and human output marks it in place.
  `epub-text/1` and its continuations are unchanged.
- Scan each download once during `acquire` with the installed scanner. A
  detection is quarantined under the Nemalo state directory (or deleted with
  `on_detection`), never imported, and the item's other files and a search are
  offered. `--no-scan` opts out. A clean acquisition scan bound to the same
  SHA-256 lets the packet import as checked without scanning again.
- Add `library rescan LIBRARY [--apply]` and TUI Ctrl+R in State. It scans review
  EPUBs that lack scan evidence, with ClamAV batches that load signatures once.
- Report signature age and the platform install command from `doctor`, and end
  unscanned `check`, `import`, and `acquire` output with one next step.
- Create missing parent folders for `acquire --output`, only after evaluation
  succeeds.
- Add `scripts/install.sh` and `scripts/install.ps1`, which verify release
  archives against `SHA256SUMS`.
- Add `nemalo mcp serve`, a read-only MCP server on stdio built on the official
  Go SDK v1.8.0. Its tools call the same services as the CLI and return the
  same data; catalog tools need `--allow-network`, and every path must resolve
  inside a configured scope.
- Fix the journal check that reported an interrupted scan-upgrade import of an
  already held EPUB as corrupt state.

Validation for this release: on the six Project Gutenberg EPUBs from issue 5,
`epub-text/1` read 28 of 54 units and `epub-text/2` read all 54, locating 84
omissions. Live acquisitions were scanned by Defender on Windows and by ClamAV
1.5.4 on Ubuntu; Treasure Island was delivered from an `eu` node. On Ubuntu,
six sequential `check --scan` runs took 59.5 seconds and one batched rescan of
seven files took 17.5 seconds, detecting an EICAR test member. Libraries with
rescan journal events cannot be opened by earlier prereleases. The Defender
detection pattern is covered by synthetic tests, not a live detection.

## 0.1.0-alpha.2

Second native prerelease.

- Import one assessed EPUB, PDF, MP3, or completed intake packet into an
  initialized library. Preview writes nothing. `checked` requires a passed EPUB
  check and a recorded no-detection scan. Other assessed files stay in review.
- Record an explicit ISBN, DOI, or Open Library work or edition key from an
  EPUB package as evidence. Each file stays under its SHA-256.
- Report the directory descriptor bridge and the recommended scanner from
  `doctor`. Windows uses Microsoft Defender. Linux and macOS use ClamAV.
- Compare a publisher SHA-256 with `--expected-sha256` when one is supplied.
  Nemalo also records the SHA-256 it measured.

A scan is recommended for a file you did not produce. Nothing is installed
automatically. A matching checksum shows the bytes are the published bytes.
A no-detection scan and a matching checksum do not prove the file is free of
malware. Cleanup, archive extraction, download resume, recording and track
identities, PDF page trees, decoded audio, and MCP remain planned. Hosted CI
runs on Ubuntu, macOS, and Windows. It does not boot Omarchy.

## 0.1.0-alpha.1

First native release of the local library and discovery commands.

- Search Open Library and Archive, evaluate source assets, and acquire selected
  Archive EPUB/PDF/MP3 files into provenance-bearing untrusted intake packets.
- Inventory, assess with optional antivirus, snapshot, browse, audit, and initialize
  library control state through shared Go CLI/TUI services.
- Retrieve source-bound EPUB text, structured parts, notes, source XML, and local
  resource bytes with exact continuation and explicit extraction gaps.
- Bind filesystem validation to held capabilities, bound compressed parser work,
  and preserve safe, parse-equivalent multilingual terminal output.
- Package cgo-free Linux, macOS, and Windows archives with SHA-256 checksums.

Resumable downloads, archive extraction, checked publication, mutable managed
catalogs, complete audiobook management, and MCP remain planned. See the
[roadmap](ROADMAP.md) and [capability limits](docs/DEVELOPMENT.md).

## Development history

### Since 0.1.0-alpha.1

### Development: scanner and checksum recommendations

- Recommend Microsoft Defender on Windows and ClamAV `clamscan` on Linux and
  macOS for a file the user did not produce. `doctor` names that default.
- A publisher SHA-256 confirms the published bytes. Nemalo records its own
  SHA-256 either way. Neither a checksum nor a no-detection scan proves the
  file is safe. Nothing is installed automatically.

### Development: Omarchy desktop compatibility

- Report the Linux `/proc/self/fd` and macOS `/dev/fd` directory bridge from
  `doctor`. Import still hard-links only inside the library directory.
- Treat `foot`, Ghostty, Alacritty, and Kitty as truecolor. Leave tmux at
  256-color. Omarchy 4.0.4 does not bind Nemalo's Alt, F2 through F8, or Ctrl+C keys.
- The checked Linux build remains the cgo-free `linux/amd64` archive. Hosted CI
  runs that archive on Ubuntu. See [development notes](docs/DEVELOPMENT.md).

### Development: EPUB package identifier evidence

- Record an explicit ISBN, DOI, or Open Library work/edition key from an EPUB
  package as identity evidence. Preserve other package identifiers as unassigned.
- Keep each file under its SHA-256. The same identifier on two files does not
  merge them, and a title match assigns no work, recording, or track.
- Leave PDF and MP3 bibliographic identifiers unread. See
  [decision 0010](docs/decisions/0010-bibliographic-identity.md).

### Development: managed single-file import

- Copy one assessed EPUB, PDF, MP3, or completed intake packet into an initialized
  library through shared services, CLI, and a terminal review that does not scan.
- Sync import intent before the copy. Resume only one trailing intent for the same
  source. Retain corrupt journals. A later import without a scan does not downgrade
  a checked EPUB.
- Store the bytes beside `.nemalo` by SHA-256. Leave a conflicting file in place,
  reject an unexpected extra hard link, and reject a store parent that is not a
  real directory before writing a new intent.
- Record `checked` only when limited EPUB checks passed and the scan reported no
  detections. Name a scan-only gap with the scanner status. Managed reads use the
  256 MiB import cap; snapshot reads stay 32 MiB.
- Work and edition identity, archive extraction, download resume, folder cleanup,
  and a full checked-library policy remain outstanding. See
  [decision 0009](docs/decisions/0009-managed-epub-import.md).

### Before 0.1.0-alpha.1

### Development: structured EPUB access

- Address the EPUB scope of issues 1 and 2 with versioned capability negotiation,
  paragraphs/headings/stanzas, inherited language/direction, and source-bound parts.
- Resolve local note/backlink references and disclose cycles without auto-following.
  Expose source alt text, captions, and bounded image-member bytes with parent/member
  hashes. Remote resources remain unfetched; missing alt text stays explicit.
- Locate unsupported tables/math/hidden content as gaps instead of flattening them.
  Add bounded original XHTML/XML retrieval, preserving table spans and source math.
- Add TUI unit selection, exact repeat/continuation, explicit-root staging from
  Holdings, escaped source lines, and session navigation without consumption records.
- Keep the existing plain-text representation available. Add hostile-boundary,
  range-coverage, note/resource, CLI/TUI recovery, and repeated-retrieval tests.
  PDF/OCR, decoded audio ranges, MCP, and external caller validation remain open.

### Development: source-bound EPUB access

- Address the first Nemalo-owned slice of issue 1 with offline content units/read
  CLI/JSON over shared services and the existing bounded EPUB container parser.
- Revalidate exact source bytes; add versioned locators, deterministic continuation,
  explicit unsupported document gaps, bounded errors, and no reading-history writes.
- Test more than 300 actual retrieval cycles, retries, interleaved works, Unicode,
  stanza breaks, stale references, changed/missing content, limits, and cancellation.
  MCP, paper/audio ranges, and external caller integration remain open.

### Development: managed library initialization

- Add explicit library init/status in CLI/JSON/TUI, stable library identity,
  native reader/writer locks, synced initialization intent/completion, and
  idempotent completion/resume without modifying existing content.
- Retain/reject corrupt, oversized, linked, replaced, or unexpected control state;
  add cross-process crash tests and TUI write-scope review.
- Promote the existing x/sys module to direct use without new modules or versions.
  Content publication, mutable catalogs, and import/cleanup recovery remain planned.

### Development: terminal browsing and documentation

- Replace teal with an adaptive indigo/neutral palette; retain no-color focus markers.
- Add selectable search/holdings, wide-terminal evidence panes, focused details,
  complete reports, and staged Archive evaluation without automatic requests.
- Prevent wide-character report overflow with grapheme-aware wrapping and test
  odd/even terminal widths, focus isolation, selection, and evidence preservation.
- Shorten the README; move the full product contract and terminal guide into linked docs.

### Development: validation and terminal usability

- Revalidated the external collection and added four resources using Gutenberg,
  Archive, and arXiv; retained all source files and per-asset evidence outside Git.
- Fixed Archive pagination using documented page indexes, with actual document-ID
  tests and bounded adjacent-page handling for unaligned offsets.
- Added direct/reverse TUI navigation, per-operation drafts/results, search/holdings
  pagination, labeled forms, explicit read-budget selection, and adaptive color.
- Added CLI/TUI exact filename-format filters and title-first holdings; EPUB-only
  views exclude receipts without claiming filename validity.
- Added real-data rendered TUI images and updated validation limits/evidence.

### Development:

- Establish Nemalo as an Apache-2.0 Go CLI/TUI application, with no Python prototype
  in the repository. Use `nemalo` as the command/integration identifier.
- Add shared read-only inventory with explicit roots, link skipping, bounds,
  optional SHA-256 hashes, and incomplete-result reporting.
- Add bounded Open Library discovery with stable IDs, paging, cancellation,
  rate control, checked redirects, and clear discovery-only availability.
- Add strict configuration/path precedence, capability reporting, and schema-versioned
  JSON results. CLI and TUI use the same application services and safe formatting.
- Pin Go and verification tools; add offline tests and a native three-OS CI workflow
  enforcing formatting, compilation, vet, Staticcheck, 80% coverage, race checks,
  vulnerability checks, and cgo-free executable smokes.

- Add a Go-only real-resource collection harness with a 100-resource manifest,
  13 languages, complete exposed audiobook track sets, bounded container checks,
  per-asset receipts, and rehashing without overwriting changed files.
- Exercise all 100 selected resources outside the checkout, including 118 audiobook
  tracks. Record container/hash evidence and an external Windows Defender scan;
  retain incomplete-attempt evidence and distinguish unperformed checks.
- Add shared file health checks in CLI/TUI: actual signatures, EPUB structure,
  measured text/documents, expected size/hash comparisons, and review findings.
- Add explicit installed antivirus adapters with bounded private snapshots,
  no remediation, hash revalidation, and unsuccessful unknown/missing scan states.
- Add portable immutable byte-identity snapshots, exact duplicate locations,
  optional historical EPUB/file-health metadata, literal holdings search, and
  explicit-root preservation audits in CLI/TUI. Save complete catalogs exclusively
  outside source roots without replacing existing outputs or mutating content.
- Add Internet Archive discovery and item/file evaluation alongside Open Library,
  with source-declared rights, access restrictions, candidate assets, and explicit
  unverified DRM/file-rights states through CLI/TUI and structured output.
- Consolidate provider metadata HTTP handling with bounded JSON, checked direct
  destinations/redirects, cancellable pacing, and Retry-After handling.
- Update the tagline to "Find knowledge. Care for it. Realize its potential."

These entries record development history. The version sections above are the release notes. Current capability limits are documented in docs/DEVELOPMENT.md.
