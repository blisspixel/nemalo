# Nemalo roadmap

This roadmap is a product and engineering plan, not a claim that the planned
features are implemented. The product is a local library and discovery system,
focused on books, ebooks, and audiobooks. It unifies discovery,
evaluation, acquisition, verification, ingest, organization, preservation, access,
and automation. Ebooks, research papers, audiobooks, MCP, Agent Plugins, structured
APIs, and TUI belong to the vision from the outset. Milestones stage delivery over
one Linux-first Go core, not a cleanup utility with discovery bolted on later.

## Version 1.0: library and discovery

The first stable release must make finding, collecting, and using books dependable.
Its acceptance centers on:

- Search legitimate sources; compare editions, languages, formats, rights, and
  availability; acquire selected ebooks and audiobook recordings reliably.
- Ingest messy folders and supported archives through the same assessment pipeline
  as downloads. Preserve uncertain material and make source cleanup recoverable.
- Maintain useful metadata, collections, exact duplicate handling, distinct editions
  and narrations, complete audiobook track sets, and traceable provenance.
- Check library integrity, recover interrupted operations, and preserve user data.
- Find holdings locally, retrieve references, and hand off actual ebook/audio assets
  to suitable readers or players. Built-in playback is not required.
- Provide native Go CLI, JSON, and scoped MCP/Agent Plugins interfaces over shared
  services, with the verification and platform evidence specified below.
- Return cited evidence from holdings, bound to exact assets, versions, extractors,
  and locators with stated coverage, so a person's own agent can explain a work
  or answer a question from it. Nemalo runs no model for this.

Milestones deliver these workflows incrementally; the first end-to-end slice is
earlier than 1.0. Papers/textbooks and their provider plan remain in scope as library
expansion, but catalog breadth must not displace reliable book/audiobook workflows.
Additional capabilities below are not a blanket checklist for releasing 1.0.

Model processing inside Nemalo, generated Markdown knowledge workspaces, video,
podcast, feed, and web capture, topic watches, and inference/harness integrations
are post-1.0. Cited evidence and agent-led reading over the existing MCP tools are
1.0 work (milestone 9), because 1.0 freezes the reference contracts that later
analysis depends on ([decision 0048](docs/decisions/0048-cited-evidence-before-1-0.md)).
Do not build model, workspace, or capture infrastructure while the library release
remains unfinished.

## First end-to-end slice

Status: complete. Search, evaluate, acquire, assess and scan, import as checked
with provenance, open or export a verified copy, and `library check` run end to end
for Archive, Gutenberg, and arXiv sources through CLI, JSON, TUI, and MCP.

Build the smallest coherent lifecycle early: search a permitted source, evaluate
a specific edition/asset, acquire it, assess it through the same pipeline as an
existing local file, publish with provenance, retrieve/open it, and check integrity.
Expose typed CLI/JSON contracts and the initial MCP read tools over those services.

Milestones are dependency groups rather than a strict sequence. Provider search
and evaluation start alongside the foundation. Checked publication depends on
assessment; source deletion depends on recovery. Neither optional cleanup nor an
exhaustive source catalog is a prerequisite for discovery and acquisition.

The first production slice needs foundation, local intake, checked EPUB publication,
one real discovery/acquisition provider, preservation checks, local access, and
initial agent integration. Destructive cleanup remains unavailable until milestone 4
passes. Further providers, paper/audio policies, TUI, and richer content retrieval
broaden this same system rather than create separate applications. CLI and TUI
are first-class 1.0 interfaces; thin native non-web-wrapper desktop UI shells
(`apps/windows`, `apps/macos`, `apps/linux`) consume the local stdio JSON-RPC
bridge under [decision 0125](docs/decisions/0125-native-desktop-shells-over-stdio-rpc.md),
while browser-based web interfaces remain outside the current scope.

## Order of work to 1.0

Each stage depends on the ones before it; work inside a stage can proceed in any
order. A stage is finished when its milestone acceptance items are met and
verified, not when code exists. No stage has a time estimate.

1. **Identity and collections** (milestone 1, collections workstream). Recording
   identity beyond LibriVox, alternate hosts of one recording deduplicated by
   recording evidence and exact hashes, and relationships between distinct
   editions and versions of one work recorded from explicit identifier evidence,
   never merged. Declarative collections: intent plus resolved edition, version,
   recording, and asset records, idempotent repeat acquisition, and a diff before
   any update. First, because evidence, collections, and stored records cite
   these identities, and changing them after 1.0 breaks libraries. Progress:
   source-declared edition and work identifiers and `library related`
   ([decision 0049](docs/decisions/0049-declared-identifiers-and-related-holdings.md)),
   and collections resolved by holdings with idempotent acquisition
   ([decision 0050](docs/decisions/0050-collections.md)), with offline revision
   previews of exact selection, note, name, and order changes
   ([decision 0053](docs/decisions/0053-collection-revision-previews.md)). Complete recordings
   with identical ordered asset hashes now share a byte identity across source
   items, including without LibriVox evidence
   ([decision 0052](docs/decisions/0052-recording-byte-identities.md)). Explicit
   user declarations now relate different encodings and track divisions beyond
   LibriVox, bound to held selections and ordered asset identities, with visible
   unresolved evidence and withdrawal
   ([decision 0055](docs/decisions/0055-user-narration-declarations.md)).
   Holdings queries use retained track titles, reader names and IDs, and linked
   narration titles and IDs without inferring credits or merging assets.
   Status: implemented and verified for this stage's declared-evidence and
   collection contracts. The acceptance audit below records the evidence and
   remaining release/platform limits; registry confirmation and broader provider
   coverage do not replace unknown evidence with inferred identities.
2. **Intake completeness** (milestones 2 and 4). Status: implemented and
   verified for the bounded contracts, with
   [issue 57](https://github.com/blisspixel/nemalo/issues/57) closed after its
   [acceptance receipt](https://github.com/blisspixel/nemalo/issues/57#issuecomment-6368967562)
   was read back while open. The writer passed all six hosted jobs and
   Go/Actions CodeQL at `1a9e67b`.
   Supported modern/old-name RAR4/RAR5 volume sets, ZIP byte chunks and disk
   segments, split 7z and bounded nested trees share canonical intake and
   complete member accounting. PAR2 metadata remains declaration/checksum
   evidence without recovery or cleanup authority; recovery material stays.
   Native Windows reparse-point boundaries have a separate required test gate.
   Import preserves sources. Cleanup needs complete physical/output coverage,
   verified held leaves, exact source hashes, versioned proof bindings, fresh
   whole-source purge and immutable partial recovery. Unknown, incomplete,
   ambiguous and unsupported material stays preserved. Earlier proof IDs keep
   their scopes; later nested-volume authority is `archive-tree/3`
   ([decision 0082](docs/decisions/0082-nested-volume-tree-cleanup.md)).
   The [acceptance audit](docs/VALIDATION.md#stage-2-archive-intake-and-recoverable-cleanup),
   [archive operations](docs/DEVELOPMENT.md) and linked decisions record the
   supported layouts, earlier read-only prerequisites, tests and limitations.
   This source acceptance is separate from a release and broader host/reader
   conformance.
3. **Audio access** (milestone 8). M4B and M4A byte ranges and decoded timing in
   content access, bounded ranges usable by an external player, and output
   demonstrated with a real audiobook reader or server. Status: implemented and
   verified for the bounded contracts at `5091ce7`, with all six hosted jobs and
   Go/Actions CodeQL passing. [Issue 60](https://github.com/blisspixel/nemalo/issues/60)
   closed after its [acceptance receipt](https://github.com/blisspixel/nemalo/issues/60#issuecomment-6374231710)
   was read back exactly while open. The
   [AAC range research](docs/RESEARCH.md#aac-range-boundaries-and-decoder-state)
   records the decoder-state constraint addressed by full sequential decoding.
   Internal exact packet evidence now reuses the checked MP4 tables under
   [decision 0083](docs/decisions/0083-source-bound-mp4-packet-evidence.md).
   Explicit public `mp4-audio/2` adds bounded original packets and sample-entry
   evidence through shared CLI/JSON/MCP services, backed by a verified private
   copy ([decision 0085](docs/decisions/0085-verified-mp4-packet-access.md)).
   The original-packet increment and its test-only CI repair passed all six
   hosted jobs and Go/Actions CodeQL at `9e248a8`; its
   [acceptance receipt](https://github.com/blisspixel/nemalo/issues/60#issuecomment-6372689487)
   was read back while issue 60 remained open. The separately approved
   [explicit decoded-access design](docs/decisions/0086-explicit-decoded-mp4-access.md)
   is implemented as `mp4-pcm/1`, with synthetic CLI/MCP tests and native
   full-reference/player evidence including AAC noise substitution and a cached
   LibriVox audiobook. Native installed-tool/player evidence is Linux-specific;
   all three OSes passed synthetic verification and race checks. This is source
   acceptance, not a release or universal codec/player conformance.
   `mp4-audio/1` stays units-only;
   decoder samples do not infer original-packet/chapter/presentation mapping.
4. **Cited evidence and agent reading** (milestone 9). A versioned evidence
   result over the content services, documented citation export, and agent
   guidance for reading a work from its own structure. Depends on stages 1 and
   3, since evidence names identities and audio ranges. Selected declared metadata,
   citation export, opt-in evidence/replay and the
   [selected reading review](docs/CITED-EVIDENCE-REVIEW.md) are implemented.
   [Issue 39](https://github.com/blisspixel/nemalo/issues/39) records the exact
   acceptance head and hosted receipt; its full gate precedes stage 5.
5. **Interfaces and platforms** (milestone 6 and the TUI workstream). TUI views
   for jobs, collections, and evidence; the MCP host and platform matrix; native
   macOS and Windows runs of destructive and recovery paths, and of the installers.
   The shared passive `jobs snapshot` prerequisite for
   [issue 59](https://github.com/blisspixel/nemalo/issues/59) is implemented in
   source under [decision 0088](docs/decisions/0088-non-mutating-library-job-snapshot.md).
   The issue records verification. The owner closed that issue as not planned
   on 2026-10-30: an Omarchy desktop panel is outside the stated direction of
   CLI, JSON, MCP and TUI. The snapshot and the TUI Jobs view stay.
   State's explicit F10 Jobs view consumes the same passive service. Collections
   now has offline status, revision comparison and a bound acquisition review in
   source ([decision 0089](docs/decisions/0089-collection-acquisition-review.md));
   its [exact local/native/hosted acceptance](https://github.com/blisspixel/nemalo/commit/8d7d3561aaaf1036cbee820b0fc0a43198b5d73c#commitcomment-206433228)
   passed at `8d7d356`. Read's explicit citation/evidence reports and bounded
   replay are in source under [decision 0090](docs/decisions/0090-terminal-cited-evidence.md);
   their [exact acceptance](https://github.com/blisspixel/nemalo/commit/3220d7f0bcc8cd9da4e014c2ee6305daeb00ec83#commitcomment-206437123)
   passed at `3220d7f`. A portable native executable lifecycle harness is in source
   under [decision 0091](docs/decisions/0091-native-executable-lifecycle-acceptance.md),
   with [exact native acceptance](https://github.com/blisspixel/nemalo/commit/d6ab8d86cc53f5e86a72bd3db3dfc8c0ae8757b0#commitcomment-206444963)
   at `d6ab8d8`. Its optional PTY/ConPTY terminal extension is implemented under
   [decision 0092](docs/decisions/0092-native-terminal-acceptance.md), with
   [exact native acceptance](docs/VALIDATION.md#native-terminal-acceptance) on all
   three hosted OSes at `6f17380`. Broader real host/plugin and accessibility
   acceptance remains; see [next steps](#current-position-and-next-steps).
6. **1.0 release candidate.** Freeze and document the on-disk formats (journals,
   holdings, bookmarks, packets), JSON envelopes, extractor IDs, and the evidence
   contract; upgrade alpha libraries in place or refuse them with a clear path;
   pass every [release gate](#release-gates); review the documentation against
   behavior.

Not 1.0 gates, and able to proceed alongside once their dependencies exist:
remaining paper providers and DOI resolution in milestone 7, the textbook cohort,
OCR and column reconstruction, and the
[additional planned capabilities](#additional-planned-capabilities). The
[post-1.0 phase](#post-10-topic-watches-and-optional-knowledge-processing) follows
all of these.

## Current position and next steps

The [open issue test plan](docs/OPEN-ISSUES.md) pairs each remaining
decision with a test and explains which work can run in parallel.

The [interface comparison](docs/INTERFACES.md) tracks desktop and agent
workflows under [#219](https://github.com/blisspixel/nemalo/issues/219).
Linux has previous and next holdings pages. Match that behavior on macOS
and Windows using the current RPC offsets before adding new list controls.
The three shells use [bound bookmark methods](docs/INTERFACES.md#bound-bookmark-rpc)
in source. Qualify [interrupted saves](docs/ACCEPTANCE.md#desktop-bookmark-sessions)
on each desktop, including a core change, a library switch and a lost reply.
Keep interactive results separate from native builds and stdio tests.
Keep [discovery research](https://github.com/blisspixel/nemalo/issues/217)
and [optional transport](https://github.com/blisspixel/nemalo/issues/218)
outside the candidate scope.

Stages 1 to 4 are accepted. Stage 5 needs real terminal, accessibility and
host observations. Stage 6 has a field contract and compatibility fixtures.
The format freeze waits for the candidate. See [implementation status](#implementation-status)
for shipped capabilities, the [session checklist](docs/ACCEPTANCE.md) for
manual tests and [validation](docs/VALIDATION.md) for dated results.
The [automated terminal replay](docs/ACCEPTANCE.md#replay-the-terminal-checks)
checks selection across page boundaries, filter recovery at 40 columns and
real cursor movement in both readers. Plain mode exercises named actions
for F2 through F10, including cancellation of three write reviews. Compare
its saved frames with interactive runs to separate input handling
from terminal settings.

The [50-ebook sample](docs/VALIDATION.md#gutenberg-citation-sample-on-2026-12-27)
added 49 authors and 50 dates to opt-in citations. A
[Windows MCP session](docs/VALIDATION.md#compact-reads-in-a-windows-host-on-2026-12-27)
delivered compact results inline while the host saved full results to disk.
Offline checks compare compact MCP results with CLI replay and verify
which references become stale after a second source is added. PDF citation
checks now distinguish document authors from creators of nested resources.
Journal-only citations and full manifests remain the defaults. The [server comparison](docs/RESEARCH.md#optional-server-review-on-2026-12-27)
recommends measuring what export cannot do before adding a service.

| Order | Open work | Evidence needed to finish |
| --- | --- | --- |
| Fix verification | [#200](https://github.com/blisspixel/nemalo/issues/200) | [65 PDF checks passed on all six targets](docs/VALIDATION.md#pdf-replay-and-windows-builds-on-2026-12-30-utc). In an isolated Deepr expert with `retain-nemalo`, compare all five valid quotations and their page locators in both views. Check that malformed streams and wrong selectors leave the store unchanged. |
| Parallel maintenance | [#213](https://github.com/blisspixel/nemalo/issues/213) | [Verify the Dependabot schedule](docs/OPEN-ISSUES.md#windows-support-and-dependency-updates). Record a scheduled job for each ecosystem independently of any resulting pull request. |
| 1 | [#70](https://github.com/blisspixel/nemalo/issues/70) and [#72](https://github.com/blisspixel/nemalo/issues/72) feed [#65](https://github.com/blisspixel/nemalo/issues/65) | Record click, wheel and keyboard selection in Ghostty, Kitty, WezTerm and Windows Terminal. Capture a declared cover in a supported WezTerm window. Retest after layout changes. |
| 2 | [#62](https://github.com/blisspixel/nemalo/issues/62) | Compare panel, plain and linear reading with a screen reader and magnifier per OS. Record keyboard-only access through Ctrl+O and scoped Claude Code calls on macOS. |
| 3 | [#63](https://github.com/blisspixel/nemalo/issues/63) | Resolve session findings, replay citations against a second edition, review docs and freeze formats at one candidate commit. Run all [release gates](#release-gates) there and verify the published installers. |
| Parallel research | [#151](https://github.com/blisspixel/nemalo/issues/151) and [#153](https://github.com/blisspixel/nemalo/issues/153) feed [#148](https://github.com/blisspixel/nemalo/issues/148) | Count real EPUB declarations and receipt disagreements by provider. Observe whether a live MCP host depends on a full manifest per read. Keep journal and MCP defaults until each decision has evidence. |
| Separate proposal | [#177](https://github.com/blisspixel/nemalo/issues/177) | [Two local readers](docs/VALIDATION.md#offline-export-and-two-readers-on-2026-12-28) retained evidence after a full library copy. Export preserved book bytes and reading positions. Establish an unmet need before considering a service. |
| After format review | [#207](https://github.com/blisspixel/nemalo/issues/207) | [Qualify literal text](docs/OPEN-ISSUES.md#literal-source-qualification-after-the-format-review) against the current refusals. Require exact UTF-8 offsets, source identity and scoped replay without executing or rendering the file. |
| After existing roadmap work | [#37](https://github.com/blisspixel/nemalo/issues/37) and [#38](https://github.com/blisspixel/nemalo/issues/38) | Evaluate explanations against exact passages before consumer handoff. Track revisions, corrections and incomplete coverage separately in the [post-1.0 plan](#post-10-topic-watches-and-optional-knowledge-processing). |

### Earlier releases

On 2026-12-08, PR #115 merged into `main` (closing issues 95, 96, 97, 98, 100, 102,
103, 104, 107, 109, 110, 111, and 113). Source `v0.1.0` now carries directory
syncing on Unix publish/journal writes
([110](https://github.com/blisspixel/nemalo/issues/110)), atomic Unix
self-update and resilient `--rollback`
([107](https://github.com/blisspixel/nemalo/issues/107)), per-user resolved
acquisition locks ([109](https://github.com/blisspixel/nemalo/issues/109)),
incremental batch recording in `library rescan --apply`
([104](https://github.com/blisspixel/nemalo/issues/104)), named content
budgets with a 2048-unit EPUB ceiling and readability reporting
([95](https://github.com/blisspixel/nemalo/issues/95)), compact
`--units selected|none` and MCP `include_units`
([96](https://github.com/blisspixel/nemalo/issues/96)), cross-unit
continuation with cursor-carried `--max-bytes`, `--end-at break`, and runnable
continuations ([97](https://github.com/blisspixel/nemalo/issues/97)),
cursor-only `bookmark save`
([103](https://github.com/blisspixel/nemalo/issues/103)), configured library
fallback across library/content/bookmark commands
([98](https://github.com/blisspixel/nemalo/issues/98)), machine-readable CLI
JSON `error_code`/`action`/`status` fields and consistent exit codes
([100](https://github.com/blisspixel/nemalo/issues/100)), per-action help with
numeric ranges and human-readable `content capabilities`
([102](https://github.com/blisspixel/nemalo/issues/102)), per-command CLI flag
sets ([111](https://github.com/blisspixel/nemalo/issues/111)), the shared
`AGENTS.md` baseline with one-line `CLAUDE.md`
([113](https://github.com/blisspixel/nemalo/issues/113)), and clear containment
refusal diagnostics on `library export` and linked `library import` sources
([116](https://github.com/blisspixel/nemalo/issues/116)). It also carries
attested release archive packaging via `release.yml`
([94](https://github.com/blisspixel/nemalo/issues/94),
[decision 0117](docs/decisions/0117-attested-release-archives.md)),
configuration/init/retry/cancel/path-containment fixes
([99](https://github.com/blisspixel/nemalo/issues/99),
[101](https://github.com/blisspixel/nemalo/issues/101),
[105](https://github.com/blisspixel/nemalo/issues/105),
[106](https://github.com/blisspixel/nemalo/issues/106),
[108](https://github.com/blisspixel/nemalo/issues/108),
[112](https://github.com/blisspixel/nemalo/issues/112)), and replaces
deprecated `github.com/charmbracelet/x/vt` with `charm.land/cvt` v1.0.0.
[`v0.6.1`](https://github.com/blisspixel/nemalo/releases/tag/v0.6.1)
at commit `017081ba8372` (`go1.27.5`, `CGO_ENABLED=0`) shipped
[PR 179](https://github.com/blisspixel/nemalo/pull/179) and
[PR 180](https://github.com/blisspixel/nemalo/pull/180).
SLSA build provenance covered all six archives and `SHA256SUMS`
([attestation 87122115](https://github.com/blisspixel/nemalo/attestations/87122115)).
That release followed
[`v0.6.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.6.0)
(`a1ef2f7cdee7`, [attestation 86985859](https://github.com/blisspixel/nemalo/attestations/86985859)),
which shipped [PR 169](https://github.com/blisspixel/nemalo/pull/169),
[PR 172](https://github.com/blisspixel/nemalo/pull/172),
[PR 173](https://github.com/blisspixel/nemalo/pull/173),
[PR 175](https://github.com/blisspixel/nemalo/pull/175), and
[PR 176](https://github.com/blisspixel/nemalo/pull/176),
[`v0.5.1`](https://github.com/blisspixel/nemalo/releases/tag/v0.5.1)
(`8904ad31f01c`, [attestation 86626769](https://github.com/blisspixel/nemalo/attestations/86626769)),
which completed item 49 below ([PR 161](https://github.com/blisspixel/nemalo/pull/161)),
[`v0.5.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.5.0)
(`dd7358f61242`, [attestation 85878151](https://github.com/blisspixel/nemalo/attestations/85878151)),
which completed waves 43 through 48 and succeeded
[`v0.4.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.4.0)
(`00ab9dcd465e`, [attestation 85712445](https://github.com/blisspixel/nemalo/attestations/85712445)),
[`v0.3.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.3.0)
(`b8f91e4438b6`, [attestation 82291947](https://github.com/blisspixel/nemalo/attestations/82291947)),
[`v0.2.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.2.0)
(`9c28ab0e753d`, [attestation 81948589](https://github.com/blisspixel/nemalo/attestations/81948589)),
which completed waves 10 through 21 and succeeded
[`v0.1.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.1.0)
(closing [94](https://github.com/blisspixel/nemalo/issues/94)). `main` is the
only branch. The bounded PMC provider wave is delivered in
[`0.1.0-alpha.19`](https://github.com/blisspixel/nemalo/releases/tag/v0.1.0-alpha.19),
with its acceptance and publication receipt in
[64](https://github.com/blisspixel/nemalo/issues/64).

### Planned engineering waves (pre-1.0 hardening)

Following the quantitative review recorded in
[RESEARCH.md](docs/RESEARCH.md#quantitative-review-of-audio-search-pacing-and-budgets-2026-12-08),
automatable hardening runs in bounded waves on `main`, each finishing with green
CI and updated documentation before moving to the next:

1. **Wave 1 (done in source: containment diagnostics and documented limits):** Fix issue
   [116](https://github.com/blisspixel/nemalo/issues/116) (no copy evidence on
   refused `library export`; explicit link/containment diagnostics on refused
   `library import`), document MP3/MP4 duration caps and `mp4-pcm/1` scaling in
   [CONTENT-ACCESS.md](docs/CONTENT-ACCESS.md), and record the quantitative
   review in [RESEARCH.md](docs/RESEARCH.md).
2. **Wave 2 (done in source: audio index, preroll, and MP4 cursor checkpoints):** Flag large
   unindexed post-audio MP3 regions for review instead of classifying them as
   trailing tags, add sequential three-header resynchronization beyond 64 KiB,
   add filterbank preroll for MPEG Layer I (2 frames) and Layer II (1 frame) in
   `internal/audio`, and add periodic checkpoints to MP4 packet cursors.
3. **Wave 3 (done in source: multilingual passage search, covering excerpts, and catalog
   search):** Normalize passage search queries and text to NFC with an
   original-byte offset map, treat combining marks (`M`) as word-internal with
   extended grapheme boundaries, support unspaced scripts (`Han`, `Hiragana`,
   `Katakana`, `Thai`, `Lao`, `Khmer`, `Myanmar`), select the minimal covering
   window for multi-term excerpts while preserving pagination order, and upgrade
   local Gutenberg catalog search to tokenized, accent-folded AND matching with
   deterministic field-weighted ranking.
4. **Wave 4 (done in source: pacing, transfer deadlines, strict SemVer, and linear-light
   thumbnails):** Suppress false sentence pauses after common honorific
   abbreviations and add character-based dwell for unspaced scripts in
   `internal/reader`, budget transfer deadlines from declared file size when
   known, align `release.Compare` with strict SemVer 2.0.0 validation, and
   box-filter cover thumbnails in linear light with rounding.
5. **Wave 5 (done in source: read-only library check coverage past 64 GiB):** Allow
   read-only `library check` to continue across libraries larger than 64 GiB
   with `--after sha256:HASH` and `resume_after` without mutating the library
   journal (preserving decision 0024), and scope `ci.yml` push triggers to
   `main` and `v*` tags.
6. **Wave 6 (done in source: security hardening, parser bounds, and adversarial
   bug fixes):** Resolve Windows reparse points in `safeio` and enforce strict
   resolved-root containment in MCP scopes, export, import, bookmark, catalog,
   and acquisition locks; harden `present.ShellArg` and terminal control
   escaping; fix MP4 short `stsd` bounds, O(1) constant-size checkpoints,
   binary-search extent lookup, and truncated MP3 trailing frame warnings; fix
   mixed-script passage boundaries, Japanese prolonged sound marks,
   grapheme-aligned excerpts, Hangul NFC catalog folding, and multi-space
   catalog ranking; align SemVer hyphenated prereleases, pin GitHub release
   redirects and public-IP TLS dialing, cap tar/zip entry counts and
   `Retry-After` delays, refine reader grapheme dwell and abbreviation pauses,
   fix low-alpha linear cover downscaling, and tighten declared and resumed
   transfer deadlines.
7. **Wave 7 (done in source: CLI and TUI workflow polish):** Eliminate Home's
   empty-Enter dead end, prefill Manage's Source path after acquisition, add
   distinct focus styling and bold footer keycaps, add `j`/`k` navigation across
   lists, logs, and evidence views, show live chapter headers and reading
   progress percentage in the pager, pre-select the active page or chapter in
   Contents, drop whole hint groups cleanly in `fitKeys`, preserve comma-bearing
   evaluation findings, add "did you mean...?" CLI suggestions, accept
   positional `[LIBRARY]` on `content search`, and dynamically size help option
   columns.
8. **Wave 8 (done in source: Round 2 security, parser, and QoL hardening):**
   Quote PowerShell `@`/`%`/`,` in Windows `ShellArg`, bind pre-open resolved
   path checks to opened capabilities via `safeio.OpenResolvedRootChecked` and
   normalize lowercase `\\?\unc\` paths, compare MP4 `stsc` bounds in `uint64`,
   harden ClamAV path parsing, MCP `jobInScope`, release error token scrubbing,
   `decode.measureAudio`, `jobs` watcher/bounds, Gutenberg stalled-body close,
   `requestPacer` `Retry-After` cap, single-case NFD passage case folding,
   exact PDF/MP3 `ReadAt` length checks, and `install.sh`/`install.ps1`
   staging/redirect guards; fix TUI zero-match `/` filter, standalone `read`
   bookmark restore, `Enter` `pageWord` clearing, `GiB` sizing, UTF-8 filter
   highlights, typed summaries, filtered `content search` continuation, `help`
   typo suggestions, and doc/issue reconciliation (including closing verified
   playtest tracker [87](https://github.com/blisspixel/nemalo/issues/87)).
9. **Wave 9 (done in source: host plugin acceptance and mouse wheel paging):**
   Record offline Windows amd64 host acceptance receipts for GitHub Copilot CLI
   1.0.121, Codex CLI 0.173.0 (including its `NEMALO_CONFIG` stripping
   behavior), and Claude Code 2.1.337 against published `nemalo 0.1.0` in
   [VALIDATION.md](docs/VALIDATION.md) and
   [AGENT-INTEGRATION.md](docs/AGENT-INTEGRATION.md); fix horizontal mouse wheel
   events scrolling vertically in `internal/tui/lists.go` and align vertical
   wheel-past-end paging with keyboard paging (local loads only when idle;
   network pages still wait for explicit `Enter`).
10. **Wave 10 (done in source: Go 1.27.5 security update and current module pins):**
    Bump `go.mod` to Go 1.27.5 and `golang.org/x/net` to v0.65.0 to resolve
    reachable `govulncheck` advisories `GO-2026-7038`, `GO-2026-7049`,
    `GO-2026-7051`, and `GO-2026-7052`; update `charm.land/bubbletea/v2` to
    v2.3.0, `github.com/modelcontextprotocol/go-sdk` to v1.9.1,
    `github.com/google/jsonschema-go` to v0.4.4, `golang.org/x/sys` to v0.51.0,
    `golang.org/x/text` to v0.45.0, and `golang.org/x/vuln` to v1.11.0; and
    record the amendment in
    [decision 0112](docs/decisions/0112-current-runner-and-module-pins.md).
11. **Wave 11 (done in source: passage search grapheme-span window contract):**
    Resolve [issue 121](https://github.com/blisspixel/nemalo/issues/121) by
    unifying single-term and multi-term `MatchPassage` ranking on the shortest
    covering window in extended grapheme clusters (earliest on ties) while
    preserving exact original UTF-8 byte offsets and excerpt bytes, adding a
    brute-force Unicode reference test and same-surface CLI/TUI/no-hit tests,
    and amending
    [decision 0114](docs/decisions/0114-library-passage-search.md) and
    [CONTENT-ACCESS.md](docs/CONTENT-ACCESS.md).
12. **Wave 12 (done in source: cross-edition citation replay proof):**
    Exercise [issue 63](https://github.com/blisspixel/nemalo/issues/63)'s
    cross-edition citation replay requirement across shared service, CLI, MCP,
    and clean native executable CLI + stdio MCP checks
    (`nativecheck --cross-edition`, enabled on all six native CI targets): an
    original EPUB with repeated chapter headings and a nearby translated
    edition reopen exact bound content, refuse wrong-edition references,
    wrong-edition cursors, and changed holding/metadata with zero leaked
    quotation/range/continuation, and issue new immutable identities for fresh
    citations.
13. **Wave 13 (done in source: selective-color light/dark/system themes and
    guided paced reading):**
    Add shared WCAG-verified light, dark, and system semantic palettes in
    `internal/theme`, optional `theme` configuration (`config.json`,
    `NEMALO_THEME`, `--theme`, live session cycling with `Ctrl+T` in TUI and
    `t` in the reader), fine 10-WPM rate adjustment (`,`/`.`), 4-word unpause
    ramp-up (`reader.RampDwell`), and Guided Page Highlight mode (`w` in Read
    and the reader, `nemalo read --guided`) switching seamlessly with Pages
    (`p`) and RSVP (`s`) at the exact same source coordinates
    ([decision 0122](docs/decisions/0122-selective-color-themes-and-guided-reading.md)).
14. **Wave 14 (done in source: offline read aloud):**
    Add deterministic source-bound utterance segmentation in
    `internal/reader/speech.go` (announcing extraction gaps explicitly),
    offline stdin-isolated OS speech drivers in `internal/speech` (`say` on
    macOS, built-in `System.Speech` on Windows, `spd-say`/`espeak-ng` on
    Linux), `doctor` speech capability reporting, and paused Read Aloud mode
    (`a` in Read and the reader, `nemalo read --speak`) labeled explicitly as
    synthesized speech with immediate cancellation and zero recorded history
    ([decision 0123](docs/decisions/0123-offline-read-aloud.md)).
15. **Wave 15 (done in source: local stdio JSON-RPC core bridge):**
    Add `internal/rpc` and `nemalo rpc --transport stdio` (`nemalo-rpc/1`,
    zero TCP ports, zero CGO, clean EOF exit) exposing shared `internal/app`,
    `internal/theme`, `internal/reader` (`reader.load` with ORP tokens, dwell
    timings, and utterances), covers, bookmarks, and offline speech over
    newline-delimited JSON-RPC 2.0, verified on the real native binary across
    all six CI architectures via `nativecheck --rpc`
    ([decision 0124](docs/decisions/0124-local-stdio-rpc-bridge.md)).
16. **Wave 16 (done in source: native desktop ADR and Windows WinUI 3 app):**
    Accept [decision 0125](docs/decisions/0125-native-desktop-shells-over-stdio-rpc.md)
    permitting thin native non-web-wrapper desktop UI shells under `apps/` over
    the local stdio JSON-RPC bridge, and implement `apps/windows` (.NET 10 LTS +
    WinUI 3 Windows App SDK, DirectWrite typography, selective-color Light /
    Dark / System theme tracking, Pages / Guided Highlight / ORP RSVP / offline
    WinRT `SpeechSynthesizer` word-boundary Read Aloud, native folder/file
    pickers, preview-first intake, explicit network toggle, cover display,
    offline passage search, and live `nemalo.exe rpc` stdio integration tests
    enforced in CI via `desktop-windows`).
17. **Wave 17 (done in source: macOS SwiftUI / AppKit native app):**
    Implement `apps/macos` (Swift Package Manager, zero third-party Swift
    packages, macOS 14+ SwiftUI + AppKit `NavigationSplitView`, CoreText serif
    typography, selective-color Light / Dark / System theme tracking, Pages /
    Guided Highlight / ORP RSVP / offline `AVSpeechSynthesizer` word-boundary
    Read Aloud, native `NSOpenPanel` pickers, `NSImage` covers, offline passage
    search, preview-first intake, explicit network toggle, and live `nemalo rpc`
    stdio integration tests enforced in CI via `desktop-macos`).
18. **Wave 18 (done in source: Linux GTK4 / libadwaita native app):**
    Implement `apps/linux` (pure C17 + plain `Makefile`, zero WebKitGTK and
    zero Python build or runtime dependencies, GTK4 + libadwaita
    `AdwNavigationSplitView`, Pango serif typography, selective-color Light /
    Dark / System theme synchronization via `AdwStyleManager`, Pages / Guided
    Highlight / ORP RSVP / offline Read Aloud via `spd-say` or `espeak-ng`,
    native `GtkFileDialog` pickers, `GdkTexture` covers, offline passage
    search, preview-first intake, explicit network toggle, and headless C17
    unit plus live `nemalo rpc` stdio integration tests enforced in CI via
    `desktop-linux`).
19. **Wave 19 (done in source: core fuzz targets, speech C1/bidi hardening, and desktop install docs):**
    Harden `internal/speech.SanitizeText` against C1 and Unicode bidi override
    controls, add auto-discovered Go fuzz targets for `internal/rpc` framing
    and offline dispatch (`FuzzRPCFramingAndDispatch`), `internal/reader` focus
    and utterance segmentation (`FuzzFocusAndUtterances`), `internal/speech`
    (`FuzzSanitizeText`), and `internal/theme` (`FuzzNormalizeAndContrast`),
    and document native desktop shell source builds in
    [INSTALLING.md](docs/INSTALLING.md).
20. **Wave 20 (done in source: native desktop reader craft, full evaluation/acquisition lifecycle, and local UI preferences):**
    Upgrade `apps/windows`, `apps/macos`, and `apps/linux` in parity with
    pixel-pinned true-center ORP RSVP focal alignment (zero horizontal jitter),
    seamless chunk auto-continuation across Guided Highlight / RSVP / Read
    Aloud, Previous/Next Chapter navigation, inline exact Find-in-Book
    (`content.locate`, `Ctrl+F`/`Cmd+F`), auto-scrolling to active prose during
    paced reading and Read Aloud, explicit bookmark notes and deletion
    (`bookmarks.note`, `bookmarks.delete`), full Discover -> Evaluate
    (`discovery.evaluate`) -> Acquire (`acquisition.start`) -> Preview/Apply
    intake pipeline, and persistent local UI preferences (theme, font size,
    column measure, WPM, and last library directory with zero reading history).
21. **Wave 21 (done in source: verified desktop export, security diagnostics, Dependabot NuGet coverage, and validation receipts):**
    Add format-aware holding inspection (distinguishing EPUB/PDF built-in
    reading from audio/external formats), SHA-256 verified copy export
    (`library.export`) via native folder pickers, dedicated Tool & Security
    Capabilities diagnostics (`doctor.report` with scanner signature freshness)
    in Jobs & Health, accurate per-view CSL citation targets, and expanded live
    `nemalo rpc` tests across `apps/windows`, `apps/macos`, and `apps/linux`;
    enable Dependabot NuGet tracking for `/apps/windows`; reconcile desktop
    READMEs and roadmap references; and record 2026-12-15 hosted fuzz,
    installed-tools, and native desktop verification receipts in
    [VALIDATION.md](docs/VALIDATION.md).

22. **Wave 22 (done in source: Go core speech, reader, TUI, RPC, and CLI hardening):**
    Harden `internal/speech` against inline engine directives (`[[` and leading
    `!-!`) and bidi/line-separator characters, use direct UTF-8 stream reads and
    hidden PowerShell windows on Windows, and issue bounded `spd-say -S`
    cancellation on Linux; split unspaced CJK clauses, bound `UtteranceAt` under
    `MaxUtteranceBytes`, clamp negative `reader.Doc` indices, populate heading
    and gap row spans, and collapse whitespace in image alt text; fix TUI empty
    link selection, item-index guided highlights, paused waiting advancement,
    and cleanup on exit; enforce strict JSON-RPC 2.0 frame/param validation,
    EOF-terminated oversized frames, auto-detected `content.locate`, cursor
    resolution in `reader.load`, and `config_fault` reporting in `nemalo rpc`.
23. **Wave 23 (done in source: Windows, macOS, and Linux native desktop shells):**
    Fix desktop RPC response ID verification, clean process shutdown/disposal,
    thread-safe speech cancellation, stale async generation guards, O(1) active
    word highlighting, Linux ref-counted async dialog/speech lifetime and JSON
    type guards, macOS non-throwing `FileHandle` reads and lowercase
    `nemalo/desktop-prefs.json` path alignment; add `m4a` picker support,
    verified `bookmarks.resume`, local `gutenberg:` evaluation, Open Library
    edition drill-down, Pages-mode auto-scroll on jumps, Enter-to-submit inputs,
    and reader keyboard shortcuts (`Space`, arrows, `[`/`]`, `Escape`).
24. **Wave 24 (done in source: documentation and roadmap reconciliation):**
    Reconcile all canonical docs, `README.md`, `ROADMAP.md`, and `AGENTS.md`
    against current source behavior, removing outdated milestone prose and
    verifying zero broken links or policy drift.
25. **Wave 25 (done in source: RPC TOC/ingest, BibTeX/RIS citations, and PMC/OAPEN identifier normalization):**
    Expose `content.navigation`, `content.pages`, `library.ingest`, and
    `library.rescan` over `nemalo-rpc/1` and wire declared EPUB table-of-contents
    navigation (`nav-doc` preference with spine fallback) into `apps/windows`,
    `apps/macos`, and `apps/linux`; add `--format csl|bibtex|ris` presentation
    export on `nemalo library citation` over recorded declarations with zero
    invented fields; normalize PMC DOI/PMID and OAPEN DOI/ISBN receipt
    identifiers into managed holdings and group PMC paper versions in
    `library related`.
26. **Wave 26 (done in source: LibriVox and Europe PMC discovery plus read-only PAR2 verification):**
    Add keyless fixed-host `librivox` and `europepmc` discovery adapters
    ([decision 0126](docs/decisions/0126-librivox-and-europepmc-discovery.md))
    wired through CLI, RPC, and all three native desktop shells, plus opt-in
    read-only PAR2 protected-file verification
    (`nemalo inspect DIRECTORY --par2 --verify-par2`,
    [decision 0127](docs/decisions/0127-read-only-par2-file-verification.md))
    without auto-repair or cleanup authority.
27. **Wave 27 (done in source: import write-outcome reporting and content `--asset` diagnostics):**
    Resolve [issue 142](https://github.com/blisspixel/nemalo/issues/142) by
    adding `ImportResult.write_outcome` (`preview`, `not_completed`,
    `no_op_already_held`, `written`) so previews and exclusive already-held
    no-op imports never report that library files or journals were synced, while
    preserving `durability` capability compatibility; resolve
    [issue 143](https://github.com/blisspixel/nemalo/issues/143) by splitting
    `content.Request.Validate` and adding `content.ValidateAssetID` so
    malformed, bare 64-hex, or uppercase `--asset` values report actionable
    diagnostics instead of missing-catalog errors.
28. **Wave 28 (done in source: first bounded slice for external reading lists):**
    Implement `nemalo reading-list` (`add`, `status`, `open`, `remove`) and
    `launch.URL`/`WithURL` under
    [decision 0128](docs/decisions/0128-local-reading-list-and-provider-handoffs.md)
    for [issue 144](https://github.com/blisspixel/nemalo/issues/144): user-owned
    JSON files outside `.nemalo/`, strict offline HTTPS validation for Libby,
    Palace, and library catalogs, explicit local-holding versus
    `open_in_provider` (`availability_unknown`) separation without title-string
    matching, preview-first `open`, and zero MCP exposure.
29. **Wave 29 (done in source: first bounded slice for ACSM stub refusal and reading notes):**
    Implement Adobe ACSM fulfillment stub detection (`protected_loan_stub_acsm`)
    and import refusal alongside `nemalo notes` (`import`, `list`, `remove`)
    under [decision 0129](docs/decisions/0129-open-loan-assessment-and-exported-reading-notes.md)
    for [issue 145](https://github.com/blisspixel/nemalo/issues/145): user-owned
    notes outside `.nemalo/`, Libby Reading Journey and portable batch parsing
    without leaking private note text into diagnostics, corroborated ISBN/DOI
    holding linking only, preview plans, and atomic batch undo.
30. **Wave 30 (done in source: PAR2 verification, discovery, and filename security hardening):**
    Fix PAR2 verification to report `not_verified` and `incomplete` when IFSC
    slice checks are skipped or IFSC packets conflict; guard against tiny-slice
    CPU amplification; harden `safePAR2DeclaredFilename` against C1 controls,
    Unicode bidi format controls, trailing dots/spaces, and Windows reserved
    device names; harden `discovery.textField`, `librivoxPage`, and
    `normalizeEuropePMCDOI` (`dx.doi.org` and single-dot tokens); add fuzz
    targets (`FuzzParseReadingList`, `FuzzParseReadingNotes`,
    `FuzzSafePAR2DeclaredFilenameAndIFSC`); and verify RPC default version
    parity.
31. **Wave 31 (done in source: QoL polish, README overhaul, and documentation reconciliation):**
    Overhaul `README.md` with clear scannable workflow summaries and links to
    canonical guides, update `docs/DEVELOPMENT.md`, `docs/FORMATS.md`,
    `docs/INVARIANTS.md`, `docs/ARCHITECTURE.md`, `ROADMAP.md`, and
    `CHANGELOG.md`, and verify zero broken local markdown links or forbidden
    punctuation.
32. **Wave 32 (done in source: adversarial URL/ACSM/symlink hardening, cross-surface MCP/RPC parity, and research record):**
    Harden `launch.ValidateHTTPSURL` against non-canonical IPv4 literals, RFC
    6890 non-global ranges, zone IDs, invalid ports, and single-label or
    internal hosts (`FuzzValidateHTTPSURL`); harden reading-list and notes
    confinement across symlinked library roots and reject Unicode `Cf` bidi and
    C0/C1 control runes; upgrade ACSM detection to bounded namespace-aware XML
    (`encoding/xml`, UTF-8/UTF-16 BOM handling, avoiding UTF-16 LE MPEG sync
    collisions, `FuzzDetectACSM`); expose `reading_list_status`, `notes_list`,
    and `librivox`/`europepmc` in `catalog_search` over MCP and `reading_list.*`/
    `notes.*` over `nemalo-rpc/1`; and record the analysis in
    [docs/RESEARCH.md](docs/RESEARCH.md).
33. **Wave 33 (done in source: compact MCP retrieval measurements and guidance):**
    Measure `TextContent` byte sizes across 60/400/2048-unit EPUB and 500-page
    PDF fixtures (`841,902` down to `24,002` bytes across 10 sequential
    `epub-400` reads, 35.1x reduction), update MCP server instructions,
    `content_read` guidance, and `SKILL.md` for `content_units` plus
    `units: "selected"`/`"none"`, and add CI byte-budget replay tests while
    preserving `units: "all"` default compatibility until a host observation
    decides otherwise.
34. **Wave 34 (done in source: verified derivation reuse and single-pass search):**
    Add single-pass `validateAndParseManaged` journal parsing (~2x faster),
    single-pass `content.LoadPassageBook` in `Service.SearchPassages` (316.0x
    faster EPUB search, 496.7x faster PDF search), and bounded 64 MiB LRU plus
    single-flight `content.DerivationCache` in MCP, RPC, and TUI (16.2x faster
    sequential 4 KiB reads) while always verifying on-disk file bytes and
    SHA-256 on every call
    ([decision 0130](docs/decisions/0130-reuse-verified-derivation.md)).
35. **Wave 35 (done in source: portable evidence references, stale bindings, and batch check):**
    Ship `nemaloevidence2:` portable references (omitting filesystem mount
    paths) with full legacy `nemaloevidence1:` replay compatibility, typed
    `stale_binding` diagnostics, `operations_sequence`/`narration_sequence`
    cache invalidators on `library status`, and batch `library evidence-check` /
    MCP `evidence_check` / RPC `evidence.check` over 1-100 tokens
    ([decision 0131](docs/decisions/0131-portable-evidence-and-stale-bindings.md)).
36. **Wave 36 (done in source: opt-in verified EPUB package citation projection):**
    Add `--package` / `include_package` on `library citation`, MCP
    `library_citation`, and RPC `library.citation` verifying stored EPUB
    SHA-256 once to project MARC-role creators, strict W3C-DTF publication
    dates, and unambiguous publishers into CSL-JSON, BibTeX, and RIS while
    leaving journal-only exports byte-for-byte unchanged
    ([decision 0132](docs/decisions/0132-opt-in-package-citation-declarations.md)).
37. **Wave 37 (done in source: journal capacity headroom warnings and typed refusal):**
    Measure exact per-operation journal byte growth (3,528 synthetic EPUB
    imports to the 4 MiB `operations.jsonl` ceiling), add additive `journals`
    headroom and `>= 90%` warning reporting on `library status` and
    `library check`, export `library.ErrJournalFull` mapped to CLI
    `journal_full`, RPC `-32004`, and MCP `journal_full:`, and document the
    `journal.jsonl` compatibility upgrade path
    ([decision 0133](docs/decisions/0133-journal-headroom-and-typed-capacity-refusal.md)).
38. **Wave 38 (done in source: adversarial hardening, fuzzing, documentation, and release gates):**
    Fix single-flight cancellation cleanup in `DerivationCache.waitInflight`,
    enforce strict W3C-DTF time suffix checks on package citation timestamps,
    add `FuzzEvidenceReference` and `FuzzParseEPUBCitationMetadata`, reconcile all
    docs/changelog/roadmap, and run native, race, installed-tool, fuzz, and
    signed release verification.
39. **Wave 39 (done in source: lossless journal compaction, schema v2 capacity, and SHA-256 parse cache):**
    Add preview-first `library compact` (CLI, `library_compact_preview` /
    `library_compact_apply` under MCP `--allow-write`, and RPC
    `library.compact`) to deduplicate `holdings.jsonl`, upgrade `journal.jsonl`
    to schema version 2 (64 MiB `operations.jsonl`, 128 MiB `holdings.jsonl`,
    50,000+ holdings), write SHA-256-bound `checkpoint` records with
    `compact_intent` crash-safe re-compaction, expose `estimated_remaining` /
    `assumed_record_bytes` on `JournalUsage`, and add a SHA-256-verified
    parsed-journal LRU cache ([issue 150](https://github.com/blisspixel/nemalo/issues/150),
    [decision 0134](docs/decisions/0134-journal-compaction-and-v2-capacity.md)).
40. **Wave 40 (done in source: EPUB Accessibility 1.1 and verified PDF package citations):**
    Extend opt-in `library citation --package` (`include_package`) to extract
    declared W3C EPUB Accessibility 1.1 OPF metadata (`accessibility`) and
    verify stored PDF SHA-256 bytes via `library.VerifyManagedAsset` to
    project catalog `/Metadata` XMP Dublin Core creators, dates, and
    publishers alongside trailer `/Info` `/Author` (keeping XMP/`/Info`
    conflicts `ambiguous`, ignoring `/CreationDate`/`/ModDate`, and adding
    `FuzzParsePDFXMPMetadata`;
    [issue 151](https://github.com/blisspixel/nemalo/issues/151),
    [decision 0135](docs/decisions/0135-epub-accessibility-and-pdf-package-citations.md)).
41. **Wave 41 (done in source: KOReader JSON notes, TUI Reading list & Notes views, and extended MCP budgets):**
    Support KOReader JSON highlight exports (`koreader_json`) in
    `notes import` ignoring device paths/hashes with corroborated ISBN/DOI
    links ([issue 145](https://github.com/blisspixel/nemalo/issues/145)), add
    keyboard-accessible read-only TUI `Reading list` and `Notes` views with
    plain-text markers and CLI presenter parity
    ([issue 144](https://github.com/blisspixel/nemalo/issues/144),
    [issue 145](https://github.com/blisspixel/nemalo/issues/145)), and extend
    MCP compact replay budget tests over paginated `library_list` and mixed
    EPUB/PDF `content_search`
    ([issue 153](https://github.com/blisspixel/nemalo/issues/153),
    [decision 0136](docs/decisions/0136-koreader-notes-and-tui-lists.md)).
42. **Wave 42 (done in source: security/crash audit, docs, verification, and `v0.4.0` release):**
    Add crash-safe `compact_intent` recovery for v2 -> v2 re-compaction, audit
    bounds and control/BiDi sanitization, reconcile all docs and measurements,
    run all local/hosted gates and publish attested `v0.4.0`.
43. **Wave 43 (done in source: dependency currency, `nemalo-rpc/1` parity, and 33-call `nativecheck --rpc`):**
    Update `charm.land/cvt` (`v1.1.0`) and `github.com/charmbracelet/x/ansi`
    (`v0.12.2`), add `library.citation_export` and `reading_list.open` to
    `nemalo-rpc/1`, and expand `nativecheck --rpc` from 16 to 33 live stdio
    JSON-RPC calls covering headroom, package-verified citation exports,
    evidence checks, reading lists, KOReader notes import/undo, and lossless
    v2 compaction.
44. **Wave 44 (done in source: TUI parity for citations, journals, and compaction):**
    Add `p` (`--package` toggle) and `f` (`summary` / `bibtex` / `ris` format
    cycling) to Read `F2`, display the `Journals` headroom/warning line on
    Home, and add `Ctrl+K` lossless journal compaction preview and confirm in
    Manage Status.
45. **Wave 45 (done in source: Windows desktop shell parity):**
    Bring `apps/windows` (WinUI 3) to `v0.4.0`/`0.5.0` parity with `Lists &
    Notes`, multi-format package-verified citations with Accessibility 1.1
    display, `Journals` capacity and compaction, `evidence.check`, and
    `write_outcome` intake reporting, plus expanded live RPC round-trip tests.
46. **Wave 46 (done in source: macOS and Linux desktop shell parity):**
    Bring `apps/macos` (SwiftUI/AppKit) and `apps/linux` (GTK4/libadwaita) to
    the same `Lists & Notes`, citation export, `Journals`/compaction,
    `evidence.check`, and `write_outcome` parity and expand both live stdio
    RPC test suites.
47. **Wave 47 (done in source: review, `0.5.0` bump, and docs reconciliation):**
    Audit all Wave 43-46 changes, bump `cli.Version`, `internal/rpc` default,
    and plugin manifests to `0.5.0`, reconcile `CHANGELOG.md`, `ROADMAP.md`,
    `docs/TUI.md`, `docs/DEVELOPMENT.md`, and desktop READMEs.
48. **Wave 48 (done: verification and attested `v0.5.0` release):**
    Passed local checks, Windows builds/tests, 6-architecture CI + desktop CI
    + CodeQL + `installed-tools.yml` + `fuzz.yml`, and published attested
    `v0.5.0` (`dd7358f61242`, attestation `85878151`) with receipt validation.
49. **0.5.1 hardening, desktop guards, CLI/TUI/present polish, and docs reconciliation (done: verified and published attested `v0.5.1` release):**
    Hardened empty-library compaction, v2 metadata/list/job-scope limits,
    paginated passage flags, content cache panic/deadline isolation, PDF CMap
    and Form XObject handling, MP4 `esds`/offset guards, PAR2 IFSC verification,
    RPC defaults/ID/validation checks, `launch` SSRF CIDRs, `safeio` space
    overflow, notes/bookmark path validation, MCP escaping and `after` cursor,
    and installer download/redirect/token checks; guarded Linux, macOS, and
    Windows desktop shells and RPC clients; polished CLI, TUI, `present`, and
    `NEMALO_COVERS` precedence; reconciled docs; passed PR #161 (21/21), main
    CI (15/15), CodeQL (5/5), `installed-tools.yml` (3/3), and `fuzz.yml`
    (`targets=38 failed=0`); and published attested `v0.5.1` (`8904ad31f01c`,
    [attestation 86626769](https://github.com/blisspixel/nemalo/attestations/86626769)).
50. **0.5.2 deep security, parser/archive/PAR2, storage/network, desktop shell, and CI hardening (ready for release validation):**
    Bounded EPUB manifest/spine/navigation reads, expanded XHTML active and
    external indicator checks, tracked encryption nesting depth, and
    revalidated assessment snapshots; rejected active HTML outside `<body>`,
    checked document byte budgets, replaced quadratic cycle detection with
    iterative Tarjan SCC, and tightened navigation cursor checks; hardened PAR2
    metadata/duplicate/missing-description/padding limits and ZIP/7z staging
    bounds; hardened library torn-tail/open-root/purge/cleanup/bookmark/restore
    and archive scan paths, atomic job journal creation and dead-peer
    reconciliation, acquisition `MaxBytes` clamping and quarantine nonces,
    Gutenberg encoding/ETag/retry checks and recording saturation, release
    `.previous` preservation and `parseUnix` bounds, `safeio`/`launch` guards,
    `acquisition.start` RPC `max_bytes` handling, and MCP `successResult`
    escaping; hardened Linux, macOS, and Windows desktop shells and RPC
    clients (16 MiB bounded reads, lifecycle cleanup, library-scoped resets,
    and input guards); hardened `fuzz.yml`, `ci.yml`, and
    `dependency-auto-merge.yml`; and reconciled docs.
51. **Wave 59 (done in source: large EPUB XHTML members in `epub-text/2`, issue 163):**
    Separated non-gap structural part accounting from gap/anchor budgets in
    plain-text, navigation, and page-list extraction (4,096 gaps and 65,536
    `#id` anchors per member) while keeping `epub-text/2` `representation_id`,
    `part:N` IDs, and anchor resolution unchanged; raised `epub-structure/1`
    per-member limit to 16,384 structured parts with actionable unit/fallback
    diagnostics ([decision 0137](docs/decisions/0137-large-xhtml-member-part-windows-and-budgets.md)).
52. **Wave 60 (done in source: `pdf-layout/1` representation and PDF quality gaps, issue 167):**
    Added `internal/pdftext.ExtractLayout` (`nemalo.pdf.layout/1`) with
    bounded font `/Widths`, `/DW`, `/W`, and `/MissingWidth`, 2D affine/Form
    matrices, `TJ` kerning, word/line/paragraph grouping, quality gaps
    (`fragmented_lines`, `split_tokens`) across `pdf-text/1` and `pdf-layout/1`,
    and `FuzzExtractLayout`, wired across CLI, JSON, RPC, TUI, and MCP
    ([decision 0138](docs/decisions/0138-pdf-layout-representation-and-quality-gaps.md)).
53. **Wave 61 (done in source: opt-in normalized `content locate`, issue 166):**
    Kept exact byte-literal `content locate` as default and added opt-in
    `--match normalized` across CLI, JSON, RPC, MCP, and TUI (`Ctrl+N` / `m`)
    folding case, whitespace/line breaks, quotes, dashes, soft hyphens, and
    line-end hyphens while returning exact source UTF-8 spans,
    `matched_text`, `applied_folds`, and `FuzzNormalizedLocate`
    ([decision 0139](docs/decisions/0139-normalized-content-locate.md)).
54. **Wave 62 (done in source: DOI and OpenAlex allowlisted OA PDF acquisition, issue 164):**
    Extended `OpenAlex.Evaluate` to recognize `oapen:` identifiers and offer
    deterministic `oa-N-<host>.pdf` PDFs when `is_oa: true`, a recognized open
    license, and an allowlisted `https://` `pdf_url` are declared, with
    redirect allowlist enforcement, non-PDF `Content-Type` refusal, `%PDF-`
    magic-header verification, and undeclared-size budget handling
    ([decision 0140](docs/decisions/0140-doi-and-openalex-open-access-acquisition.md)).
55. **Wave 63 (done in source: opt-in `--quiet` compact notice mode, issue 168):**
    Added `--quiet` / `-q`, `NEMALO_QUIET`, and `config.quiet` backed by a
    stateless exact-match standing-notice registry replacing repeated
    boilerplate notices with one `Notices:` line in text mode and
    `Envelope.notice_ids` in `--json` while preserving findings, warnings,
    retractions, errors, and non-standing notices
    ([decision 0141](docs/decisions/0141-quiet-compact-output-mode.md)).
56. **Wave 64-66 (done in source for `v0.6.0`):**
    Hardened non-finite PDF font metrics, preserved matching prose lines over
    the trailing delivery footer in quiet text compaction, waited on background
    job goroutines before `t.TempDir()` cleanup in `internal/jobs/wave55_test.go`,
    replaced quadratic line re-scanning in Windows `RpcClient.ReadLineBoundedAsync`
    with an `O(N)` reader, refreshed all 12 `116x36` no-color TUI captures
    under `docs/images/tui-*.png`, bumped versions to `0.6.0`, and reconciled
    documentation.
57. **Wave 67 (done in source: source-declared packet metadata on holdings, issue 170):**
    Preserved bounded deduplicated `declared_titles`, `declared_creators`, and
    `declared_dates` (`omitempty`) on packet `library.Source` provenance while
    keeping container `Holding.Titles` strictly verified; matched declared
    metadata and `source_id` in `library list --query`, displayed `(declared by
    source)` fallback titles and source creator/date rows across CLI and TUI,
    and updated `internal/contract/testdata/fields.txt`
    ([decision 0142](docs/decisions/0142-source-declared-holding-metadata.md)).
58. **Wave 68-69 (done in source: tolerant missing-manifest EPUB spine content access, issue 171):**
    Kept `assessment.Inspect`, `check`, and `library import` strict (`review` /
    `invalid_or_unsupported`) on dangling OPF spine entries lacking a manifest
    item while adding `*Tolerant` visitors (`internal/assessment`) that skip
    missing-manifest spine entries under full ZIP, manifest, active-content,
    encryption, and repeated-order security checks; surfaced non-standing
    skipped-spine limitations across CLI/JSON (preserved by `--quiet`) and
    content representations, marked `content search` coverage as
    `searched_with_gaps`, verified fuzz targets, and reconciled documentation
    ([decision 0143](docs/decisions/0143-tolerant-missing-manifest-spine-content-read.md)).
59. **Wave 70 (done in source: optional offline post-quantum release verification profile, issue 174):**
    Added an opt-in offline FIPS 204 `crypto/mldsa` (`ML-DSA-65` and `ML-DSA-87`,
    context `nemalo-release-pq/1`) owner-signature verification profile on
    `nemalo update --trust-bundle FILE` (`nemalo-release-trust/1`, detached
    `<archive>.pqsig.json` `nemalo-release-sig/1`, anti-rollback `min_version`,
    UTC key validity windows, rotation, revocation, non-symlink regular-file
    checks, and unchanged default `nemalo update` / installers with zero
    third-party dependencies or repository keys;
    [decision 0144](docs/decisions/0144-post-quantum-release-verification-profile.md)).
60. **Wave 71 (done in source: `0.6.1` security, parser, CLI/TUI, installer, and desktop-shell hardening):**
    Follows [PR 179](https://github.com/blisspixel/nemalo/pull/179) (strict PQ
    trust JSON key/UTF-8/base64 and pre-fetch checks) with cumulative PDF `/W`
    scan budgets, aliased font deduplication and caps, fail-closed `/Prev`
    chains, `ctx.Err()` layout preservation, `/OpenAction` `/GoTo`+`/Next`
    detection, zero-allocation canonical-fold `MatchPassageContext`, chunked
    Gutenberg disk-space checks, `pdfMagicBody` transport-error propagation,
    case-insensitive `uniqueKeys` plus trailing EOF refusal, post-swap Unix
    backup retention, pre-API wrong-repo trust bundle rejection, TUI
    `pdf-layout/1` and `oapen:` support, CLI exit-2 and `--version` fixes,
    `install.sh`/`install.ps1` hardening, and cross-platform Windows, macOS,
    and Linux desktop shell fixes.
61. **Wave 72 (done in source: `0.6.2` storage, assessment, archive-proof,
    desktop-concurrency, and accessibility hardening):**
    Prevented writable `openControl` callers (`compact` and bookmark mutators)
    from auto-creating `.nemalo/` in uninitialized directories, added ZIP
    bit-`0x1` encryption and unconditional CRC32=0 verification on EPUB
    members and OPF metadata, normalized EPUB OPF media types (`image/svg+xml`
    and `Application/XHTML+XML; charset=...`), tightened uppercase `HREF` and
    non-raster `<image>`/`<feImage>` `data:` checks, populated
    `AccessRestrictions` (`pdf_encrypted`/`active_content`) consistently,
    dropped queued batch snapshots cleanly when `CheckManyInRootBatches` stops
    early, hardened `wholeBlock`/`wholeArchive`/`parseListing` integer-overflow
    and error guards plus cross-separator duplicate detection and
    error-cleared `Whole`/`CoveredVolumeSets` coverage, restored TUI query
    input focus when switching off Gutenberg with `F2`, and fixed RPC mutex
    locking/cancellation/disposal races and screen-reader/keyboard
    accessibility across the Linux, macOS, and Windows desktop shells.
62. **Wave 73 (done in source: `0.6.3` terminal/MCP UX, security, correctness, desktop lifecycle, doc reconciliation, and fuzz expansion):**
    Kept network paging explicit across mouse, keyboard, and Actions palette
    while restoring filters and real field cursors, WezTerm covers after
    closing Messages, resize-warning input blocking, and sequential-read MCP
    guidance with compatible `units: "all"` defaults
    ([measured costs](docs/VALIDATION.md#sequential-mcp-reads-on-2026-12-27-utc))
    alongside macOS broken-RPC-pipe handling without changing the host signal
    handler; blocked non-ASCII/case-shadowed JSON keys via ASCII lowercase checks
    in PQ release verification and PMC metadata plus `unicode.SimpleFold`
    canonicalization in library JSON checks, replaced acquisition `os.MkdirAll`
    with ancestor-resolved `*os.Root` containment, propagated `heldPrev` removal
    errors in `installTwoStep`, disabled redirects and added 16 MiB caps in
    `scripts/install.sh`, blocked MCP `acquisition_start` inside library roots,
    bounded PDF array operands, isolated PDF active-content branch limits,
    fixed CMap `beginbfrange` array alignment and simple-font width clamps,
    bounded Libby note pre-allocation, normalized canceled resume errors,
    cached Gutenberg/OpenAlex file clients, fixed `SearchPassages` hit-limit
    continuations and `Evidence.Coverage.ReturnedUnits`, hardened locked
    journal finality checks in `jobs`, defaulted empty RPC Gutenberg search order
    to relevance, registered 8 standing limitation notices in `internal/present`,
    fixed ClamAV/Defender scan attribution, `FILETIME` overflow, RFC 3986
    launcher delimiters, normalized locate streaming memory and structured
    cursor caps, CLI exit-2/`permission_denied`/clean pre-failure output, TUI
    `pdf-layout/1` reading checks, pager bookmark error routing, and resume
    scope/`pager.only` retention, fixed Windows WinUI 3 speech track timing,
    window-close guards, Play/Pause continuation races, macOS reader reset and
    generation guards, Linux/macOS/Windows `epub-*` resume navigation and
    reading-list/notes path-change resets, reconciled `docs/INVARIANTS.md`,
    `docs/CONTENT-ACCESS.md`, and `docs/TUI.md`, and expanded fuzz coverage
    from 41 to 45 targets. Real terminal, assistive technology, and external
    host observations remain open.
63. **Wave 74 (source `0.6.5`, citations and PDF extraction).** Verified EPUB
    citations now check namespace and role provenance, refuse a truncated
    bibliography and retain full dates in BibTeX. The PDF lexer avoids
    floating-point parsing for operators and copies unescaped runs directly.
    Short single-byte text reuses its input only after the font table confirms
    every character. See the [measurements](docs/VALIDATION.md#citation-and-pdf-checks-on-2026-12-27).
    The archive guide names the platform commands and links to the tagged
    documentation. The `v0.6.4` tag remains a test record without a release.

64. **List navigation after 0.6.5** ([#70](https://github.com/blisspixel/nemalo/issues/70)).
    The wheel now moves the selection between rows and below short pages
    when paging leaves the pointer over empty space. Clicks there do
    nothing. Network pages still require Enter. A [Ghostty replay](docs/VALIDATION.md#ghostty-mouse-and-keyboard-replay-on-2026-12-28)
    passed with virtual input. Physical mouse checks remain open.
65. **Reading and citation accuracy after 0.6.5.** Filtered EPUB and PDF
    items keep their source positions. Package citations resolve escaped
    role targets and reject duplicate attributes and IDs. Extended evidence
    selections preserve the requested manifest and effective reading bounds
    ([decision 0145](docs/decisions/0145-replayable-content-selections.md)).
    Older releases cannot verify v3 references. The manifest default remains
    unchanged while [#153](https://github.com/blisspixel/nemalo/issues/153)
    awaits an ordinary client session.
66. **Compact navigation and empty filters.** Ordinary EPUB navigation
    reads can return just the current spine document or omit the list.
    Navigation evidence keeps the original list for exact replay. Empty
    filters show recovery keys for the current focus. The [citation review
    cases](docs/VALIDATION.md#gutenberg-credit-review-on-2026-12-28)
    identify five names to compare with the original packages and receipts
    before deciding whether to project author credits in [#151](https://github.com/blisspixel/nemalo/issues/151).
67. **Offline evidence recovery.** Verified export, scoped reads and
    quiescent copies with two editions. A regression test checks that
    evidence readers withhold passages during a torn journal write and
    replay the original selection after writer recovery.
68. **Read selections and cover fallback.** Changing a catalog or root
    invalidates the displayed selection until the inputs match again or
    the reader reloads. Switching steps restores the unfiltered list.
    A late thumbnail cannot replace the title card after graphics turn off.
    A visible WezTerm session is still needed for [#72](https://github.com/blisspixel/nemalo/issues/72).
69. **Credit and replay checks.** BibTeX and RIS preserve translator credits
    from package metadata. A [cross-interface check](docs/VALIDATION.md#compact-evidence-across-interfaces-on-2026-12-28)
    verified exact selections across CLI, MCP and RPC. Client preferences
    and the accuracy of source declarations still need human review.
70. **Library boundaries in 0.6.6.** A bookmark save from a delivered
    excerpt checks both original inputs, even for the same asset in two
    libraries. Two local readers with cached passages refuse replay during
    an import and replay exactly after the writer finishes. These checks
    cover local operations only ([#177](https://github.com/blisspixel/nemalo/issues/177)).
71. **PDF accuracy and terminal confirmations in 0.6.8.** Both reading
    views stop at the document budget when decoding font maps. Package
    citations refuse to merge credits from different RDF subjects. Pending
    reviews keep Enter and Esc visible without a success message. Compare
    [the confirmation controls](docs/DEVELOPMENT.md) at 40 and 80 columns
    in the remaining [terminal sessions](docs/ACCEPTANCE.md).
72. **Plan recovery and installer identity.** A stale plan requests a new
    preview for both import and compaction. CI checks the installed platform
    and compares the complete build identity before and after pinning.

Deferred to separate measurement and post-1.0 decisions: AAC preroll
bit-exactness and Merkle-committed local PCM decoding, persisted chunked source
digests at import, and PAR2/parity repair. Person-gated release observations
([65](https://github.com/blisspixel/nemalo/issues/65),
[70](https://github.com/blisspixel/nemalo/issues/70),
[72](https://github.com/blisspixel/nemalo/issues/72),
[62](https://github.com/blisspixel/nemalo/issues/62)) and 1.0 release-candidate
format freeze ([63](https://github.com/blisspixel/nemalo/issues/63)) remain
separate from these engineering waves.

The TUI design wave ([65](https://github.com/blisspixel/nemalo/issues/65)) runs
before the release candidate, because it changes the terminal layout that the
candidate's PTY gates and the person-run sessions in 62 must observe. It changes
no format. Its increments, in order:

1. Done in source: task sections, panels and one action registry
   ([66](https://github.com/blisspixel/nemalo/issues/66),
   [69](https://github.com/blisspixel/nemalo/issues/69),
   [decision 0101](docs/decisions/0101-task-sections-and-action-registry.md)).
2. Done in source: Home and detail cards
   ([67](https://github.com/blisspixel/nemalo/issues/67),
   [68](https://github.com/blisspixel/nemalo/issues/68),
   [decision 0102](docs/decisions/0102-home-overview-and-detail-cards.md)).
3. Done in source except real-terminal mouse observation: list columns, local
   filter, continuous paging and mouse
   ([70](https://github.com/blisspixel/nemalo/issues/70),
   [decision 0103](docs/decisions/0103-list-filter-paging-and-mouse.md)).
   Mouse behaviour in Ghostty, Kitty, WezTerm and Windows Terminal is not yet
   observed; synthetic events are not that evidence.
4. Done in source: feedback, toasts and a session log
   ([71](https://github.com/blisspixel/nemalo/issues/71),
   [decision 0104](docs/decisions/0104-terminal-feedback.md)), prepared for
   `0.1.0-alpha.21`.
5. Done in source: EPUB covers
   ([72](https://github.com/blisspixel/nemalo/issues/72),
   [decision 0105](docs/decisions/0105-local-epub-covers.md)), in Kitty and
   Ghostty since `0.1.0-alpha.22` and in WezTerm, by direct placement, for
   `0.1.0-alpha.23`. Covers were
   [observed](docs/VALIDATION.md#covers-in-real-kitty-and-ghostty-windows) in
   real Ghostty and Kitty windows on 2026-10-27. On 2026-12-03 an awake
   Windows WezTerm 20240203 window showed a blank cover column after the
   caption said the PNG was declared. From `0.1.0-alpha.30` that release, and
   any Windows WezTerm older than nightly `20261120-094646`, shows the title
   card. Direct placement remains for other WezTerm builds. A photograph of
   the image in WezTerm is still required. iTerm2, foot and Windows
   Terminal show the title card.
6. Done in source: the status line and the selected row name the next action,
   and `Ctrl+\` cycles the sidebar and the side details
   ([decision 0110](docs/decisions/0110-next-action-and-panes.md)), in
   `0.1.0-alpha.25`. Plain mode stays linear. Mouse and WezTerm observation
   remain on 70 and 72.

Increments 1 to 3 are prepared for the `0.1.0-alpha.20` prerelease; its receipts
are recorded on those issues. The person-run sessions in 62 should now observe
this layout and plain mode.
The 1.0 release candidate remains tracked in
[63](https://github.com/blisspixel/nemalo/issues/63), person-run checks in
[62](https://github.com/blisspixel/nemalo/issues/62). Post-1.0 issues still
open are [37](https://github.com/blisspixel/nemalo/issues/37) and
[38](https://github.com/blisspixel/nemalo/issues/38).
[Issue 59](https://github.com/blisspixel/nemalo/issues/59) (optional desktop
panel) was closed as not planned on 2026-10-30.

Remaining stage 5 work, in order:

1. Real host and plugin acceptance. Claude Code on Linux and Windows (2.1.337,
   offline loopback model endpoint) are
   [recorded](docs/VALIDATION.md#claude-code-host-acceptance), and the Agent
   Plugins package is
   [recorded](docs/VALIDATION.md#agent-plugins-host-acceptance-copilot-cli-and-codex-cli)
   in GitHub Copilot CLI 1.0.121 and Codex CLI 0.173.0 on Windows amd64 against
   published `v0.1.0`: marketplace install, scoped read-only calls, out-of-scope
   refusals, absent gated tools, version parity, and Codex's `NEMALO_CONFIG`
   stripping behavior. Remaining: Claude Code on macOS, plus optional live-cloud
   or additional client checks (Cursor, Kiro, VS Code).
2. Installed-tool evidence beyond Linux is
   [accepted](docs/VALIDATION.md#installed-tool-acceptance) on all three hosted
   OSes at `392f21f` through `nativecheck --installed-tools`
   ([decision 0093](docs/decisions/0093-native-installed-tool-acceptance.md)).
   Re-dispatch `installed-tools.yml` after changes to scanning, archive intake
   or decoding.
3. Accessibility review of the TUI and reader. The first increment
   ([decision 0094](docs/decisions/0094-terminal-keyboard-and-cursor-access.md))
   adds `Ctrl+O` for every function-key action and the real terminal cursor in
   text fields, and passed all six hosted jobs at `dbd0470`, including the new
   native cursor and `Ctrl+O` cases on every OS. Then a person must run at
   least one screen reader and magnifier per OS (for example Orca, VoiceOver,
   NVDA) and a keyboard-only session through search, holdings, reading and
   the write reviews, recording what works and what does not.

Hosted Windows runs the test packages with a measured 25-minute budget
([decision 0095](docs/decisions/0095-windows-test-package-budget.md)); profiling
the Windows library suite to reduce its time remains worthwhile.

These need a person or outside access and are tracked in
[issue 62](https://github.com/blisspixel/nemalo/issues/62).

Stage 6 has started, since the remaining stage 5 work cannot change a format.
[FORMATS.md](docs/FORMATS.md) lists every persisted file, envelope and
identifier, and [decision 0096](docs/decisions/0096-on-disk-compatibility-policy.md)
records the compatibility policy: alpha libraries open in place (a committed
`0.1.0-alpha.2` library is a regression fixture), older executables refuse
newer state and now say so, and intake receipt, recording and cleanup manifest
versions are checked. Every versioned record and CLI/MCP result now has an
enforced field contract ([decision 0097](docs/decisions/0097-versioned-field-contract.md)).
The documentation was reviewed against behavior on 2026-10-25 and corrected.
Every release gate is mapped to its enforcement below; the first hosted fuzz
run found and fixed a navigation parser panic.

Earlier alpha milestones (`0.1.0-alpha.24` through `0.1.0-alpha.32`) and
releases through `v0.6.8` are summarized in [CHANGELOG.md](CHANGELOG.md) and
recorded with exact verification receipts in
[docs/VALIDATION.md](docs/VALIDATION.md). The remaining work before the 1.0
release candidate needs a person or a host this machine lacks. The observations
below apply to this layout.

Next, in order, and why:

1. **Check the final TUI layout in real terminals** ([#65](https://github.com/blisspixel/nemalo/issues/65)).
   Record clicks and wheel navigation in Ghostty, Kitty, WezTerm and Windows
   Terminal ([#70](https://github.com/blisspixel/nemalo/issues/70)). Repeat the
   [stationary pointer check](docs/ACCEPTANCE.md#crossing-a-page-without-moving-the-pointer)
   with the fix from [#190](https://github.com/blisspixel/nemalo/pull/190).
   Capture an EPUB cover in an awake, supported WezTerm
   window ([#72](https://github.com/blisspixel/nemalo/issues/72)). The 2026-12-03 Windows session showed a blank column in
   WezTerm 20240203, which now uses a title card. Finish these observations
   first so accessibility sessions and candidate PTY checks use the same layout.
2. **Observe accessibility and host behavior** ([#62](https://github.com/blisspixel/nemalo/issues/62)).
   On Linux, macOS and Windows, test with a screen reader (Orca, VoiceOver
   and NVDA respectively), a magnifier and keyboard alone. Record what users
   hear and where focus moves. Exercise Claude Code on macOS. The
   [Windows host results](docs/VALIDATION.md) cover Claude Code, GitHub
   Copilot CLI and Codex CLI. The [scripted Windows trial](docs/VALIDATION.md#compact-reads-in-a-windows-host-on-2026-12-27)
   measured how the host saved large results. Observe an ordinary reading
   session to learn which calls rely on `units: "all"`
   ([#153](https://github.com/blisspixel/nemalo/issues/153)) before considering
   any change to the default.
3. **Prepare the 1.0 release candidate** ([#63](https://github.com/blisspixel/nemalo/issues/63)).
   Resolve findings from the first two steps before freezing any contracts.
   Repeat the [cross-edition replay](docs/ACCEPTANCE.md#cross-edition-replay)
   and every [release gate](#release-gates) at the candidate commit,
   audit the documentation against behavior, freeze [FORMATS.md](docs/FORMATS.md)
   and cut the candidate using [RELEASING.md](docs/RELEASING.md).
   The format decisions are settled ([decision 0098](docs/decisions/0098-settle-remaining-format-items.md))
   and every shipped architecture runs native CI
   ([decision 0099](docs/decisions/0099-native-ci-for-every-shipped-architecture.md)).
4. **Keep exploratory work separate** so the freeze covers a bounded set of
   contracts. The research review ([#148](https://github.com/blisspixel/nemalo/issues/148))
   tracks citation quality and client behavior. For [#151](https://github.com/blisspixel/nemalo/issues/151),
   the [five sorting names](docs/VALIDATION.md#gutenberg-citation-comparison-on-2026-12-29)
   match fresh receipts. Review author roles in the
   [Gutenberg sample](docs/VALIDATION.md#gutenberg-citation-sample-on-2026-12-27).
   Check the [1342 export](docs/VALIDATION.md#citation-and-pdf-checks-on-2026-12-27)
   in person. Repeat the comparison on 20 permitted Internet Archive EPUBs and 20
   OAPEN EPUBs. For [#177](https://github.com/blisspixel/nemalo/issues/177),
   keep the [local design](docs/RESEARCH.md#optional-server-review-on-2026-12-27).
   The [scoped notes trial](docs/VALIDATION.md#scoped-notes-on-2026-12-28)
   checked separate directories. Metadata-only access, per-note permissions and
   interruptions during active requests remain untested. Explaining works
   and investigating topics ([#37](https://github.com/blisspixel/nemalo/issues/37)) and source-aware aggregation for consumers
   ([#38](https://github.com/blisspixel/nemalo/issues/38)) stay post-1.0. Deferred work also includes OCR, multi-column PDF
   reading order, PAR2 repair, multi-segment journal rotation beyond 128 MiB,
   bit-exact AAC preroll and Merkle proofs for decoded PCM.

Historical receipts include issue
[92](https://github.com/blisspixel/nemalo/issues/92) shipped in source
`v0.1.0-alpha.32`: `version` and `doctor` report this release, and `update`
installs one checksum-checked published archive
([decision 0115](docs/decisions/0115-checksum-checked-self-update.md)).
One OAPEN
ORIGINAL file through the existing durable acquisition job is implemented
([81](https://github.com/blisspixel/nemalo/issues/81),
[decision 0113](docs/decisions/0113-mcp-oapen-file.md)). Gutenberg, arXiv,
and PMC stay out of MCP. OAPEN has no search. Bounded no-index lexical passage search across
selected EPUB and PDF text ships in `0.1.0-alpha.29`
([80](https://github.com/blisspixel/nemalo/issues/80),
[decision 0114](docs/decisions/0114-library-passage-search.md)). CLI, JSON, MCP, and the TUI share one search. There is no model,
no network, and no index. It does not expand the 1.0 gates.
[Issue 87](https://github.com/blisspixel/nemalo/issues/87) is closed after the
2026-12-04 person-run Linux retest on the published `v0.1.0-alpha.30` archive
verified issues 82, 83, and 86 fixed (3/3) and all follow-up issues (89, 90, 91)
closed.

Settled and not repeated: the Windows library suite time comes from 24,821
real 7-Zip reader processes per run, deliberate boundaries that Windows starts
slowly, so decision 0095's budget stays unless a separate decision trades them
for speed.

Acquisition output locks no longer accumulate from test runs: each acquiring
test binary uses its own temporary folder
([decision 0108](docs/decisions/0108-acquisition-lock-files.md),
[issue 75](https://github.com/blisspixel/nemalo/issues/75)). Production
locking is unchanged.

Milestone 7's remaining paper providers may proceed alongside; they are not
1.0 gates. The PMC selected-version increment is
accepted under [decision 0100](docs/decisions/0100-pmc-selected-article-versions.md)
and tracked in [issue 64](https://github.com/blisspixel/nemalo/issues/64); its
acceptance receipt and alpha.19 release evidence are recorded there separately.
OpenAlex work search is implemented keyless, discovery only
([decision 0106](docs/decisions/0106-openalex-work-search.md),
[issue 73](https://github.com/blisspixel/nemalo/issues/73)), and DOI resolution
is a free OpenAlex single-work lookup
([decision 0107](docs/decisions/0107-openalex-doi-resolution.md),
[issue 74](https://github.com/blisspixel/nemalo/issues/74)). No Unpaywall
adapter is planned: Unpaywall now serves the same OpenAlex data and would need
the person's email with each request. A location reaches a file through an explicit `pmc:`, `arxiv:`, or `oapen:`
evaluation, or directly on fixed allowlisted OA hosts when OpenAlex declares
`is_oa`, a recognized open license, and an HTTPS `pdf_url`
([decision 0140](docs/decisions/0140-doi-and-openalex-open-access-acquisition.md)). The OAPEN Library adapter reads
one `oapen:20.500.12657/N` item and can acquire one ORIGINAL bitstream, on
`library.oapen.org` only
([decision 0109](docs/decisions/0109-oapen-library-handle.md),
[issue 77](https://github.com/blisspixel/nemalo/issues/77)). Keyword
search, DOAB file access, OpenStax and LibreTexts stay unverified. The OAPEN
and DOAB metadata pages were rechecked on 2026-12-02 and still offer neither
keyword search nor a file API. OpenStax still offers a PDF from each book
details page and has no documented file API. LibreTexts still has no
documented file API
([research note](docs/RESEARCH.md#textbook-cohort-rechecked-2026-12-02)).
A configured OpenAlex key is separate later work with its own
secret-handling decision. Start each
session with the workspace check in `AGENTS.md`.

## Implementation status

The latest published release is
[`v0.6.8`](https://github.com/blisspixel/nemalo/releases/tag/v0.6.8)
at `a5bb42865b54`. See the [changelog](CHANGELOG.md),
[validation record](docs/VALIDATION.md#release-v068-attestation-and-gates-on-2026-12-30-utc)
and [build attestation](https://github.com/blisspixel/nemalo/attestations/88744973).

| Area | Implemented and CI-verified | Remaining work |
| --- | --- | --- |
| Core library, safety, and recovery (M1-M4) | Strict `config.json`, `doctor` (including offline speech and scanner signature freshness), OS locks, content-addressed holdings, source-declared `declared_titles`/`declared_creators`/`declared_dates` packet provenance and query matching (decision 0142), per-journal `journals` headroom (`estimated_remaining`/`>= 90%` warnings), typed `journal_full` (`-32004`) refusal, lossless `library compact` to schema v2 (64 MiB ops, 128 MiB holdings, 50,000+ holdings) with `checkpoint`/`compact_intent` and SHA-256 parse cache (decision 0134), EPUB/PDF/MP3/M4B/M4A checked policies plus bounded `protected_loan_stub_acsm` loan-stub refusal, explicit `write_outcome` preview vs already-held import reporting, ClamAV/Defender scanning and quarantine, ZIP/RAR4/RAR5/7z and nested volume-set staging/proofs (`archive-tree/1..3`, `rar*-frames/1`, `rar*-set/1`, `zip-stream/1`, `zip-segments/1`), recoverable cleanup/restore/purge, read-only `library check --after` past 64 GiB, `inspect --par2` metadata inventory, opt-in read-only `--verify-par2` file verification | Optional PAR2 repair and multi-segment rotation past 128 MiB stay deferred (decision 0134) |
| Discovery, evaluation, and acquisition (M5, M7, M8) | Open Library works + edition drill-down, Internet Archive items + whole recordings, local Project Gutenberg CSV + `gutenberg.pglaf.org` EPUBs, OpenAlex work search + DOI lookup + allowlisted `doi:`/`openalex:` OA PDF acquisition (decision 0140), keyless LibriVox title search, keyless Europe PMC literature search, explicit arXiv versions, explicit PMC OA/CC PDF versions, PMC DOI/PMID and OAPEN DOI/ISBN holding normalization, explicit OAPEN Library handles, validator-bound download resume, declarative `collection status/diff/acquire` | OpenStax, LibreTexts, and DOAB file APIs stay unverified |
| Content access, reading, and citations (M7-M9) | `epub-text/1..2` (including large XHTML members past 1,024 elements, decision 0137, and tolerant skipping of missing-manifest spine entries with explicit limits, decision 0143), `epub-structure/1` (up to 16,384 parts per member), `epub-source/1`, `epub-nav/1`, `epub-page-list/1`, `pdf-text/1` + position-grouped `pdf-layout/1` + PDF extraction quality gaps (decision 0138), `mpeg-audio/1`, `mp4-audio/1..2`, explicit `mp4-pcm/1 --decode`, exact and opt-in `--match normalized` `content locate` (decision 0139), single-pass multilingual NFC/grapheme `content search` and bounded 64 MiB LRU + single-flight `DerivationCache` (decision 0130), portable cited evidence (`nemaloevidence3:` for extended selections under decision 0145, `nemaloevidence2:` plus legacy `nemaloevidence1:`, `stale_binding`, batch `library evidence-check` over 1-100 tokens, decision 0131), CSL-JSON, BibTeX, and RIS `library citation` exports with opt-in `--package` verified EPUB OPF/Accessibility 1.1 and PDF XMP/Info projection (decisions 0132, 0135), explicit bookmarks, local reading list and provider HTTPS handoffs (`nemalo reading-list`), exported Libby and KOReader JSON reading notes import with ISBN/DOI linking (`nemalo notes`, decision 0136), selective-color Light/Dark/System themes, Pages / Guided Highlight / ORP RSVP / offline Read Aloud | OCR and multi-column reading order remain later Milestone 7 work |
| Interfaces and native desktop shells (M6, Wave 15-26, Wave 32-73) | CLI, JSON, opt-in `--quiet` / `-q` compact notice mode + `notice_ids` (decision 0141), Bubble Tea v2 TUI (search providers include LibriVox and Europe PMC; Home `Journals` headroom line; Read `F2` package toggle `p` and citation format cycle `f`; reader Find `Ctrl+N`/`m` normalized toggle; Status `Ctrl+K` compaction; read-only `Reading list` and `Notes` views), scoped stdio MCP (`nemalo mcp serve`, including `pdf-layout/1`, `match: "normalized"` on `content_locate`, `evidence_check`, `include_package` on `library_citation`, compact `content_read` guidance, `reading_list_status`, `notes_list`, `library_compact_preview`/`apply` under `--allow-write`, `librivox`/`europepmc` in `catalog_search`, durable jobs, and Agent Plugins manifests), local stdio JSON-RPC (`nemalo-rpc/1`), desktop EPUB contents, and thin native non-web-wrapper desktop UI shells under `apps/windows` (WinUI 3), `apps/macos` (SwiftUI/AppKit), and `apps/linux` (GTK4/libadwaita) | Person-gated host observation of MCP `content_read` default (`153`) |
| Packaging, CI, and 1.0 gates | Six-architecture native CI (`linux/macos/windows` x `amd64/arm64`), 46 fuzz targets (`fuzz.yml`), `installed-tools.yml`, desktop CI (`desktop-windows`/`macos`/`linux`), CodeQL (5 languages), SLSA-attested `release.yml`, checksum-verifying `install.sh`/`install.ps1` and `nemalo update`, opt-in offline `nemalo update --trust-bundle FILE` ML-DSA owner verification (decision 0144) | Person-gated TUI mouse/WezTerm observations (`65`/`70`/`72`), accessibility + macOS Claude Code checks (`62`), and 1.0 RC format freeze (`63`); topic watches and optional knowledge processing (`37`/`38`) stay post-1.0 |

Historical collection-harness validation runs (104 curated resources, 216 assets)
and dated release/platform receipts are recorded in
[docs/VALIDATION.md](docs/VALIDATION.md).

## Product-wide acceptance

Every milestone must preserve the [product commitments](docs/PRODUCT.md#product-commitments).
Add checks at the relevant service boundary, not only prose or UI assurances:

- Verify unavailable/skipped checks prevent checked publication and default reader
  handoff; show uncertainty without absolute safety claims.
- Prove offline local operations make no network requests. Assert permitted hosts
  and request fields for provider operations; no library inventory, notes, or reading
  history in lookup payloads. No telemetry, hidden uploads, or remote crash reporting.
- Exercise CPU/worker, memory, disk, transfer, and spending limits, including prompt
  cancellation and restart reconciliation. Benchmark resource claims before publishing them.
- Check terminal output without color and in noninteractive mode, useful help and
  errors, and full CLI/JSON functionality; assess keyboard access when TUI arrives.
- Explain curation criteria and missing evidence. Use representative multilingual
  examples for usefulness review; no sponsored ranking or engagement objectives.
- Demonstrate that selected content can actually be opened/retrieved and referenced,
  not merely downloaded. Keep notes/bookmarks optional and local, and preserve their
  asset/version links through updates and recovery.

Mechanical tests establish paths, boundaries, state, and evidence. Relevance,
recommendation quality, and accessibility also need judgment and realistic review;
coverage or a fabricated score cannot certify them.

## Milestone 0: settle scope and language

Status: complete. Go confirmed by the user on 2026-10-08.

The prototype demonstrated eight imported EPUBs from loose downloads, one further
EPUB from the supplied collection, and four Gutenberg classics in different
languages. It also exposed incomplete archives, ordinary XHTML entity handling,
unknown language metadata, and the need to preserve non-EPUB books. These examples
are workflow evidence, not a performance benchmark or production certification.

Decisions:

- Go is the final implementation language, recorded in the language and stack decision.
- Linux CLI use is primary, with native macOS and Windows support.
- Go throughout application code, tests, and first-party executable tooling.
  Remove legacy prototype source, packaging, and CI in the Go foundation milestone
  after capturing useful requirements and synthetic fixture scenarios.
- Separate local intake, catalog discovery, and source cleanup in the product model.
- Keep EPUB as the default library format and retain other formats for review.
- Separate PDF paper and audiobook policies, preserving publication versions and recordings.
- Minimal justified dependencies; official Go MCP SDK when MCP implementation begins.
- Agent Plugins packaging, without embedding another agent runtime.

This phase records design and standing instructions; it does not implement the
Go application or change the user's collection.

## Milestone 1: portable CLI and durable state

Status: implemented and verified for the Go foundation and initial identity
contracts. Depends on milestone 0. This is not a 1.0 release signoff.

Delivered increment: versioned immutable byte-asset snapshots, duplicate locations,
holdings queries, and preservation audits. See the
[catalog decision](docs/decisions/0004-portable-library-snapshots.md).
Library identity, initialization/status, reader/writer locking, and initialization
recovery are implemented. Single-file managed import is a separate journal; see
[decision 0009](docs/decisions/0009-managed-epub-import.md). EPUB package
identifier evidence is recorded on those holdings; see
[decision 0010](docs/decisions/0010-bibliographic-identity.md). Recording, track,
and cross-file relationships now include declared positions, related holdings,
LibriVox narrations, exact ordered recording byte identities, and explicit user
declarations across encodings and track divisions (decisions 0020, 0044, 0049,
0052, and 0055). The user relationship journal preserves provider provenance and
holds only exact recording references and ordered-byte identities.

Deliver `doctor`, configuration loading, explicit library/review paths, a versioned
catalog schema, and a durable run journal. Use JSON metadata initially; the catalog
is rebuildable from assets and provenance, while the run journal records in-progress
operations and must survive interruption. Support one writer per library. Establish
the Go build, tests, and native CI before porting intake features.

Define discovery/evaluation/acquisition and content-access contracts alongside
intake, with a small provider vertical slice rather than a cleanup-only scaffold.

Acceptance:

- No hardcoded drive letters or implicit scans of home or download folders.
- Linux XDG locations and documented macOS/Windows equivalents.
- Stable terminal output, machine-readable JSON, exit codes, and signal handling.
- CLI flags override environment and config; configuration precedence is documented.
- Missing archive/scanner tools produce actionable capability reports; `doctor`
  reports the directory descriptor bridge and scanner recommendations.
- One native executable per release target, with checksums and build metadata.
- Synthetic fixture tests, without personal or copyrighted source dumps in the repository.
- Remove legacy Python source/tests/manifests/workflow and obsolete install instructions.
  No Python runtime, wrapper, or build/test dependency in the product.
- Pinned Go verification tools, enforced coverage, and native CI replace prototype checks.
- Establish work, edition, publication-version, recording, track, and asset identities.

Acceptance audit, 2026-10-20: configuration path/precedence and CLI envelope,
usage, cancellation, initialization/locking/recovery, and identity tests exercise
the implemented contracts over synthetic fixtures. `library related` preserves
distinct editions and paper versions under declared work/version evidence;
recording manifests, exact ordered byte identities, and explicit user statements
preserve assets and distinguish readings. Collection tests cover exact resolution,
partial/conflicting recordings, retained attempts, idempotent acquisition, revision
diffs, and preservation of earlier holdings and bookmark notes after an update.
See decisions 0004, 0006, 0010, 0018, 0044, 0049, 0050, and 0052 through 0055.

At `ea94da3`, [hosted CI](https://github.com/blisspixel/nemalo/actions/runs/39451688512)
passed the canonical verifier, race detector, and cgo-free executable smokes on
Linux, macOS, and Windows, plus installers on each OS. Local packaging of that
clean revision produced all six target archives, checked embedded target/revision
metadata, and independently verified every SHA-256 in `SHA256SUMS`. These are
cross-built artifacts, not runtime proof for every architecture. The native host
matrix, final format freeze, and 1.0 release acceptance remain stages 5 and 6;
published prereleases may lag the source. No Python source, runtime, build, or
test dependency remains in the application.

## Milestone 2: inspect and stage local downloads

Status: implemented within the bounded contracts below. Inventory, standalone file checks, and folder ingest with ZIP
extraction into private staging exist
([decision 0017](docs/decisions/0017-folder-and-zip-ingest.md)). RAR and 7z
members are extracted through an installed 7-Zip, by exact name to standard
output, with the same accounting and CRC checks
([decision 0043](docs/decisions/0043-rar-and-7z-through-7-zip.md)); the pure-Go
readers checked on 2026-10-11 lack verifiable checksums or memory bounds (see the
[research record](docs/RESEARCH.md#version-sensitive-research-record)).
Split 7z and multi-volume RAR sets are read through their first volume
([decision 0046](docs/decisions/0046-archive-volume-sets.md)). RAR sets include
old-style `.rar`/`.r00` names; each volume's format, role, ordinal, and size is
checked in isolation, adjacent split-member evidence must agree, and the
assembled listing must account for every volume without errors or unresolved
splits ([decision 0056](docs/decisions/0056-rar-volume-identity.md)). Gaps,
ambiguous names, overlapping families, and unlinked boundaries preserve the
set. Split ZIP byte streams (`.zip.001`) are joined and read through the Go ZIP
extractor after a maintained-reader extent check. True `.z01`/`.zip` segments
must present compatible sizes, ordinals, counts, and member tables through every
part before exact-name extraction through 7-Zip
([decision 0057](docs/decisions/0057-split-zip-intake.md)). Complete byte chunks now
qualify for recoverable whole-set cleanup
([decision 0061](docs/decisions/0061-split-zip-stream-cleanup.md)). True segments
also require independent raw disk references, header boundaries, directory counts
and full-byte coverage before whole-set cleanup
([decision 0062](docs/decisions/0062-segmented-zip-cleanup.md)). Nested standalone
ZIP/RAR/7z archives now traverse through a shared four-level archive-tree budget
and exact member-chain provenance
([decision 0058](docs/decisions/0058-bounded-nested-intake.md)). Cleanup now reuses
that tree with requested per-container coverage, a shared 16 MiB proof allowance
and exact held-leaf bindings. Covered standalone RAR children use the distinct
tree proof in [decision 0072](docs/decisions/0072-nested-rar-cleanup.md); covered
nested volume sets use separate `archive-tree/3`
([decision 0082](docs/decisions/0082-nested-volume-tree-cleanup.md)). Every unproven tree remains preserved
([decision 0063](docs/decisions/0063-complete-archive-tree-cleanup.md)). `inspect --par2`
now inventories bounded packet metadata and declared sets without verifying or
repairing protected files. Recovery material stays preserved by ingest and
cleanup ([decision 0059](docs/decisions/0059-par2-metadata-inventory.md)). Native
Windows junction/symbolic-link tests now run without privilege-based skips
([decision 0008](docs/decisions/0008-filesystem-and-display-boundaries.md)). Full
milestone acceptance is recorded in issue 57, with
[bounded evidence and limits](docs/VALIDATION.md#stage-2-archive-intake-and-recoverable-cleanup).
Depends on milestone 1.

Deliver recursive inventory, file-signature checks, ZIP handling, additional archive
adapters, and private staging. Inventory includes links and unsupported entries as
explicit findings, without following them.

Acceptance:

- Exercise nested ZIP/RAR/7z fixtures, multipart sets, absent volumes, and password protection.
- Limit depth, entry count, expanded bytes, per-file bytes, memory, runtime,
  subprocess output, concurrency, and disk usage.
- Prevent traversal, symlink/hardlink escapes, Windows reparse-point escapes, and
  case or normalization collisions. Test filesystem replacement races where possible.
- Restrict writes to designated staging and destination roots.
- Resolve multipart relationships by container identity; unrelated volumes remain untouched.
- Preserve archive originals if any contained material has not been accounted for.
- Cancel and resume safely; incomplete extraction is never successful recovery.
- Inventory PAR2 sets and retain them. Do not silently repair or discard them.

## Milestone 3: assess and publish EPUBs

Status: partial. Shared EPUB checks, Defender and ClamAV adapters with batched
ClamAV scans, and single-asset managed import and rescan exist. EPUB package
identifiers can be recorded as evidence. `doctor` names the default scanner,
its setup command, and signature age. ZIP extraction is in milestone 2 ingest.
PDFs whose page tree and active content were fully examined and clean can be
checked ([decision 0032](docs/decisions/0032-pdf-checked-policy.md)). An MP3 whose frames
index without damage or truncation can be checked
([decision 0033](docs/decisions/0033-mp3-checked-policy.md)), as can an M4B
or M4A whose every sample was located in its media data
([decision 0039](docs/decisions/0039-mp4-audio-samples.md)). EPUB font
obfuscation is a recorded fact, not DRM, while other encryption and DRM
licenses stay restricted ([decision 0036](docs/decisions/0036-epub-font-obfuscation.md)).
Holdings filter by declared base language without guessing missing tags
([decision 0037](docs/decisions/0037-base-language-filter.md)). `check
--epubcheck` runs an installed EPUBCheck as optional conformance evidence
([decision 0038](docs/decisions/0038-optional-epubcheck.md)).
Recording, track, and cross-file work relationships now use the stage-1 contracts
above. Full intake/publication acceptance still depends on milestone 2.

Deliver EPUB package checks, content checks, scanner adapters, metadata handling,
exact duplicate detection, and verified library publication.

Acceptance:

- Validate container/package references, reading order, resource presence, and ZIP CRCs.
- Keep file size, trusted expected size/hash, text quantity, reading order, and
  declared pagination separate. Compare known edition evidence without arbitrary
  minimum novel lengths or converting words into supposedly measured pages.
- Add mature PDF page-tree and audio decoding/duration checks with malformed
  fixtures when those format policies ship; retain unknown results until then.
- Handle standard XHTML entities locally; reject unsafe custom entity resolution.
- Report active content, executables, external resources, and encrypted content.
- Distinguish font obfuscation from DRM; preserve uncertain files.
- Start with ClamAV on Linux/macOS and Defender on Windows; retain tool versions,
  scan logs, database information when available, and coverage/limit findings.
- Do not treat antivirus skips, truncation, or size limits as clean results.
- Unavailable or failed scanning prevents checked publication but not inventory.
- Normalize language tags without inventing missing metadata; support base-language filtering.
- Use exact hashes for automatic duplicate removal. Treat text similarity as a review signal,
  preserving translations, illustrations, annotations, and distinct editions.
- Verify destination checksums before committing catalog entries.
- Preserve source URLs, rights declarations, edition IDs, and original filenames.
- Provide an optional EPUBCheck adapter with reported availability and version.

## Milestone 4: recoverable cleanup and maintenance

Status: implemented within the bounded contracts below. Plan-based source cleanup into a recoverable holding area,
journaled crash recovery, and restore are implemented in CLI, JSON, and TUI
([decision 0022](docs/decisions/0022-recoverable-source-cleanup.md)). `library
purge` removes a completed cleanup's held copies whose bytes the library holds
and verifies, after its own preview and plan, and resumes from its manifest
([decision 0041](docs/decisions/0041-purge-held-sources.md)). 7z archives
and split 7z sets move only when whole as 7-Zip lists them; unsupported RAR layouts stay
([decision 0051](docs/decisions/0051-cleanup-of-7z-and-split-sets.md)). `library check` reports missing, changed,
untracked, and unscanned entries, unfinished operations, and held copies without
changing anything ([decision 0024](docs/decisions/0024-library-check.md)).
ZIP byte streams move as one set only with complete byte coverage and every
member held. Purge binds the full set and its current proof to a durable intent,
then verifies each remaining part independently during partial recovery
([decision 0061](docs/decisions/0061-split-zip-stream-cleanup.md)).
True disk segments use `zip-segments/1`, including the terminal `.zip`, under
the same recovery protocol. Raw disk/header checks precede shared framing checks
through a read-only view; the installed reader's table is bound to central records
before extraction ([decision 0062](docs/decisions/0062-segmented-zip-cleanup.md)).
Complete nested ZIP/7z trees bind exact member chains, byte identities and holdings
in `archive_leaves`. Fresh purge repeats the whole-tree proof; its schema-2 group
also binds the canonical `leaf_digest`. Recovery never adopts changed leaf evidence
or tries to reconstruct a partially purged tree
([decision 0063](docs/decisions/0063-complete-archive-tree-cleanup.md)).
Flat 7z archives and sets now bind the same proof and exact leaves. Historical
unversioned 7z entries retain every remaining part through cleanup/purge recovery
for restore and a new checked cleanup
([decision 0065](docs/decisions/0065-versioned-7z-coverage.md)).
Standalone RAR5 book leaves use `rar5-frames/1`, a source identity and exact direct
leaf selections under the same recoverable operations. Fresh purge repeats complete
framing/reader/holding checks and binds the single source and leaf digest. This
proof excludes RAR4, sets and nested RAR layouts
([decision 0066](docs/decisions/0066-standalone-rar5-cleanup.md)).
Standalone RAR4 has its separate `rar4-frames/1` proof, and covered trees with
standalone RAR nodes use `archive-tree/2`
([decision 0070](docs/decisions/0070-standalone-rar4-cleanup.md),
[decision 0072](docs/decisions/0072-nested-rar-cleanup.md)). Modern root RAR4/RAR5
sets use distinct `rar4-set/1` and `rar5-set/1` contracts
([decision 0076](docs/decisions/0076-modern-rar4-set-cleanup.md)). Completely
covered old-name root sets use separate `rar4-old-set/1` and `rar5-old-set/1`
with the same whole-set preservation and recovery protocol
([decision 0079](docs/decisions/0079-old-name-rar-set-cleanup.md)). Covered nested
volume trees use `archive-tree/3` under the same recovery protocol
([decision 0082](docs/decisions/0082-nested-volume-tree-cleanup.md)); unsupported
or uncertain sources remain preserved. Exact-final writer acceptance is recorded
in issue 57 before closure. See the
[acceptance audit](docs/VALIDATION.md#stage-2-archive-intake-and-recoverable-cleanup).
Disk-full and scanner-failure faults are injected in tests: a full disk
during an import copy, a journal line, a cleanup copy, and an export, and a
scanner that is unavailable, incomplete, failing, or timing out. Each leaves
sources intact and the library recoverable. A torn last journal line holds
no record, is reported by `library check`, and is removed by a subsequent
authorized append to that journal.
Writes of known size refuse up front when the disk lacks room. While one
writer holds a library, import, ingest, cleanup, and rescan are refused as busy
before writing; racing imports all finish consistently when retried; an
unwritable store or control folder refuses an import, keeps the source, and
recovers once writable; an existing different file at an asset, export, or
restore name is never replaced. Depends on milestone 3.
Required for a production cleanup release.

Deliver plan-based source cleanup, review handling, library checking, and interruption
recovery. Cleanup defaults to a recoverable holding area; permanent purge is a later,
explicit action with a separate preview.

Acceptance:

- `library cleanup LIBRARY FOLDER` previews exact dispositions and reasons without
  `--apply`; applying requires that recorded plan.
- Applying a plan rechecks source identities and destination checksums, refusing changed inputs.
- Append durable intent before mutation and durable completion afterward.
- Test crashes before/after copying, verification, publication, catalog updates, and source moves.
- Cross-filesystem operations copy and verify before removing an original.
- Disk-full, permission-denied, name-conflict, scanner-failure, and concurrent-run cases preserve data.
- Review destinations cannot overwrite content or escape their configured root.
- `check` reports missing, modified, invalid, and unscanned entries without silently fixing them.
- Garbage collection never removes unaccounted-for archive contents or recovery files.

## Milestone 5: collection discovery and selected downloads

Status: implemented for Open Library, Internet Archive, local Project Gutenberg
(with `gutenberg.pglaf.org` EPUB acquisition), OpenAlex work search and DOI
lookup, LibriVox, Europe PMC, explicit arXiv and PMC versions, and explicit OAPEN Library handles.
Open Library/Archive/OpenAlex search with explicit result order, Archive
source evaluation, and selected-file intake acquisition with a post-download
scan and quarantine exist in CLI/JSON/TUI/RPC. See the
[acquisition contract](docs/ACQUISITION.md). Whole declared recordings are
acquired as ordered track packets with track-level resume
([decision 0018](docs/decisions/0018-whole-recording-acquisition.md)), and an
interrupted transfer resumes byte-wise against a strong validator
([decision 0023](docs/decisions/0023-validator-bound-download-resume.md)).
Gutenberg search and evaluation read a local copy of the official CSV, and
`catalog fetch gutenberg` downloads that file
([decision 0028](docs/decisions/0028-gutenberg-local-catalog.md)).
`evaluate gutenberg:NUMBER --files` and
`acquire gutenberg:NUMBER --file NAME` fetch one bibliographic record from
gutenberg.pglaf.org and can download one named EPUB into the existing intake
packet ([decision 0029](docs/decisions/0029-gutenberg-selected-epub.md)).
`search --source all` searches every source at once, each with its own
status, so one provider's failure does not hide another's results. Website
search, formats other than those three EPUBs, and broader provider contracts
remain planned. Transfers and checked publication use milestones 2
and 3. Source cleanup is independent and requires 4.

An Open Library work lists editions, and one chosen edition can name an
Archive item through its `ocaid`
([decision 0030](docs/decisions/0030-openlibrary-selected-edition.md)).
The first work-level Archive identifier is not a selection. Keep using
Gutenberg's permitted catalog and the pinned mirror. Do not automate
website search. See [source research](docs/SOURCES.md).

Acceptance:

- Provider interfaces distinguish works, editions, assets, availability, and rights.
- Search is read-only and bounded, with pagination, caching, and provider rate limits.
- One provider's failure does not hide another's successful results.
- Downloads use bounded HTTPS requests, checked redirects, timeouts, and temporary files.
- Downloads enter the local assessment pipeline; provider identity does not imply safety.
- Open Library resolves selected editions to public Archive assets, avoiding arbitrary editions.
- Restricted, private, lending-only, and absent files get clear availability messages.
- Providers without language metadata do not silently satisfy a language filter.
- Multilingual starter collections are explicit selections, not unbounded site mirrors.
- Unit tests use synthetic contracts; small live checks run separately from offline CI.
- Include an actual search/evaluate/acquire/verify/access smoke workflow in the
  first production slice, alongside import of an existing download.
- Enforce provider request/download budgets; no unconfigured paid usage or silent
  fallback to another source or edition.

## Milestone 6: local agent integration

Status: implemented across CLI, JSON, TUI, and scoped stdio MCP. The remaining
host check for [#62](https://github.com/blisspixel/nemalo/issues/62) is
Claude Code on macOS. A read-only stdio MCP server exposes library status, holdings,
audits, file checks, passage search (`content_search`), OAPEN evaluation and
acquisition, and source-bound retrieval over the shared services.
Catalog tools are on unless `--no-network` or config `"network": false`;
`--allow-network` forces them on
([decision 0111](docs/decisions/0111-mcp-catalog-tools-by-default.md)).
Paths stay inside configured scopes
([decision 0014](docs/decisions/0014-read-only-mcp-server.md)). Claude Code and
Agent Plugins packages share one skill and were validated in Claude Code on
Windows ([decision 0019](docs/decisions/0019-agent-plugin-packages.md)).
`--allow-write` adds import tools that store only a previewed plan
([decision 0034](docs/decisions/0034-mcp-import-tools.md)). Acquisition and
rescan run as durable jobs with explicit IDs, journaled state, progress,
cancellation, and interrupted-job reconciliation, outliving the connection
([decision 0045](docs/decisions/0045-durable-mcp-jobs.md)). A broader host and
platform matrix remains. Read-only tools depend on milestone 1 and the relevant provider
slice from 5; inspection needs 2; import/acquisition need 3; source cleanup needs 4.

Deliver stdio MCP using the official Go SDK, typed tools over shared services,
and a portable Agent Plugins package. [Integration design](docs/AGENT-INTEGRATION.md)
records checked protocol/package versions; reverify stable releases before pinning.

Acceptance:

- Read-only defaults, explicit network/inspection capabilities, and configured roots.
- Structured bounded results, stable errors, stderr diagnostics, protocol-only stdout.
- Import/cleanup enforce the same scope, plan validation, and recovery as CLI.
- Test denied writes, stale plans, oversized messages, disconnects, and cancellation.
- Validate matching manifest/MCP schemas and fixed paths; no executable downloader,
  embedded secrets, or another runtime in the plugin package.
- Test a real host/protocol/platform compatibility matrix before claiming support.
- Durable application jobs use explicit IDs and journaled state, independent of
  connection lifetime. No queue service or daemon dependency.
- Include local asset retrieval and evidence references, with bounded content
  access added per format rather than limiting agents to catalog metadata forever.

## Access, preservation, and collection expansion

These are cross-cutting workstreams, not optional product add-ons:

Offline EPUB retrieval is implemented through shared Go services, CLI/JSON, and
TUI unit selection/repeat/continuation. The default `epub-text/2` keeps
illustrated documents readable and locates each omitted element
([decision 0011](docs/decisions/0011-default-text-with-located-gaps.md)). [Content access](docs/CONTENT-ACCESS.md)
records exact locators and bounds. [Structured EPUB](docs/STRUCTURED-EPUB.md)
records implemented parts, language/direction, local notes/backlinks, source XML,
image-member identity, and per-range gaps from
[issue 1](https://github.com/blisspixel/nemalo/issues/1) and
[issue 2](https://github.com/blisspixel/nemalo/issues/2).
Table grids and rendered mathematics are explicitly unsupported, with original
markup available separately. The read-only MCP `content_*` tools expose the same
contract. MP3 tracks have probed timing and decodable frame ranges
([decision 0015](docs/decisions/0015-mpeg-audio-frame-index.md)), recordings have
ordered manifests ([decision 0020](docs/decisions/0020-recording-manifest.md)), and
PDFs have page indexes, printed labels, text with located gaps, and exact
quotation spans ([decision 0021](docs/decisions/0021-pdf-pages-and-text.md)).
A terminal reader shows EPUB and PDF text as pages or one word at a time over
the same ranges, breaking EPUB text only at structural line feeds. It opens at
the last excerpt, follows source notes and returns, and closing names the place
and writes nothing ([decision 0025](docs/decisions/0025-terminal-reading.md)).
The [reader review](docs/READER-REVIEW.md) compares primary documentation for
mature readers and pacing tools. Exact place retention and pause correctness
precede further controls. Full-screen contents now reuses declared-entry reading
and physical PDF units, with exact hosted acceptance at `b40b0d1`. In-reader exact
search adapts the existing source-bound lookup, with exact hosted acceptance and
[native verification](https://github.com/blisspixel/nemalo/commit/ec0f64b8363c561b8b503435ea05c406e6cea0f2#commitcomment-206425547)
at `ec0f64b`.
Library passage search ships in `0.1.0-alpha.29`
([decision 0114](docs/decisions/0114-library-passage-search.md),
[issue 80](https://github.com/blisspixel/nemalo/issues/80)). It finds whole
words in selected EPUB documents and PDF pages, keeps original excerpt bytes,
and reports coverage so an unfinished search is not an unqualified not-found.
There is no index, no network call, and no reading record. Broader
normalization, a rebuildable index, and assistive-technology validation
remain distinct work. Source implementation and release remain separate. The
[native workflow review](docs/VALIDATION.md#native-workflow-review-on-2026-10-24)
records selected installed-tool and CLI/MCP evidence with explicit coverage gaps.
Source-declared EPUB 3 nav and EPUB 2 NCX hierarchies are `epub-nav/1`: a read
follows one entry until the next entry that is not nested inside it, and a
spine boundary is not that end
([decision 0026](docs/decisions/0026-epub-navigation-and-chapter-selection.md)).
Declared EPUB 3 page labels are `epub-page-list/1`, read from one marker by
reference or exact label ([decision 0031](docs/decisions/0031-epub-page-list.md)).
Claude Code validated the MCP contract as an external caller. Both issues are
closed; OCR, column reconstruction, and decoded audio continue in milestones 7 and 8.
M4B and M4A list their sample tables and chapters as `mp4-audio/1`
([decision 0039](docs/decisions/0039-mp4-audio-samples.md)).

- Initial local access: resolve a stable library ID to exact assets/provenance,
  export/open in an explicitly configured reader, and report changed/missing files.
  Implemented for managed holdings: list and search, and open or export a
  verified copy ([decision 0016](docs/decisions/0016-reader-handoff-copies.md)).
- Content access: bounded format-specific extraction, full-text search, and locators
  for citations; unsupported extraction stays explicit. Derived indexes are rebuildable.
  Preserve actual source order and natural-unit evidence; distinguish result caps
  from end-of-unit/source. Bind references to bytes and extractor configuration.
  Retrieval never advances consumption state or substitutes summaries for sources.
- Collections: declarative intent plus resolved edition/version/recording and asset
  records. Repeated acquisition is idempotent; updates show a diff before changes.
- Preservation: manifests, backup/restore documentation, journal recovery, and
  optional matching reacquisition. Provider availability does not replace backups.
- TUI and structured APIs: shared services and contracts, preserving full CLI
  functionality and permission boundaries. Add interfaces without duplicated logic.
- Useful curation: user-controlled filters, saved searches, and explained selections;
  measure task usefulness rather than growth, clicks, or time spent in the application.
- Explicit local bookmarks, one saved location per asset plus an optional note,
  with export, import, and a conflict when the bytes or representation change
  ([decision 0027](docs/decisions/0027-explicit-local-bookmarks.md)). External
  local reading lists (`nemalo reading-list`, stored outside `.nemalo/`) are
  also implemented. Bookmarks stay optional and local. MCP does not read
  or write them.

## Milestone 7: research papers and PDF collections

Status: partial. A PDF parser is selected and wrapped with budgets; `check` walks
page trees, and `pdf-text/1` gives physical page indexes, printed labels, text in
content-stream order with located gaps, and exact quotation spans
([decision 0021](docs/decisions/0021-pdf-pages-and-text.md)). Active content,
attachments, automatic actions, form submission, and remote references are
reported, and a clean PDF can be checked
([decision 0032](docs/decisions/0032-pdf-checked-policy.md)). One explicit
arXiv paper version can be evaluated and acquired, with its latest-version
license applied only to that version
([decision 0047](docs/decisions/0047-arxiv-selected-versions.md)). PMC version
evaluation and selected CC-licensed open-access PDF acquisition are implemented
([decision 0100](docs/decisions/0100-pmc-selected-article-versions.md),
[issue 64](https://github.com/blisspixel/nemalo/issues/64)). OpenAlex work search
is implemented keyless and discovery only
([decision 0106](docs/decisions/0106-openalex-work-search.md)), and DOI
resolution as a free OpenAlex single-work lookup listing stated open access
locations ([decision 0107](docs/decisions/0107-openalex-doi-resolution.md)).
Citation export was delivered with milestone 9. OCR, column reconstruction and
other providers remain. Depends on shared assessment/publication and recovery milestones.

Deliver a PDF assessment policy, a separate paper collection, arXiv and Europe
PMC/PMC resolution, then OpenAlex discovery and DOI resolution. Enable
PDF ebooks/textbooks explicitly; PDF-to-EPUB conversion is unnecessary.

Acceptance:

- Select a maintained PDF parser/validator through the dependency policy. No
  header-only validation or keyword scan advertised as complete PDF assessment.
- Account for encryption, active actions, attachments, external references,
  malformed files, parser limits, and antivirus coverage. Uncertainty routes to review.
- Preserve DOI/PMCID/arXiv IDs and versions; display preprint, review, correction,
  and retraction evidence without treating availability as scientific endorsement.
- Export documented citation metadata, such as CSL-JSON, with provenance and
  unknown fields retained rather than invented. Delivered with milestone 9.
- Define physical PDF page indexes separately from printed labels, and bind exact
  quotations to asset/version, source page/section, extractor, and extracted span.
  Disclose missing text, two-column order uncertainty, scanned/mixed pages, and
  located figure/table/math gaps. Optional OCR retains derivation/confidence evidence
  and never silently replaces exact original text. Use the shared access contract.
- Use approved retrieval channels, per-asset rights, quotas, and configured usage
  budgets. Retired Unpaywall search is not an implementation target.
- Add the textbook cohort only after each contract and asset format is
  verified. OAPEN's explicit handle is implemented
  ([decision 0109](docs/decisions/0109-oapen-library-handle.md)): one
  `oapen:20.500.12657/N` item and its ORIGINAL file, on `library.oapen.org`
  only. DOAB file access, OpenStax and LibreTexts remain unverified
  ([research note](docs/RESEARCH.md#textbook-cohort-rechecked-2026-12-02)).
- LibreTexts exposes offered web/PDF assets and book licenses without implying EPUB support.
- Test different paper versions, annotated files, poor scans, and metadata
  conflicts. Never merge on title, DOI, or extracted text alone.

## Milestone 8: audiobook recordings and tracks

Status: partial. Single MP3 files have a frame index with probed versus
declared timing, ID3 chapters, and decodable frame-aligned ranges through the
shared content contract; see
[decision 0015](docs/decisions/0015-mpeg-audio-frame-index.md). Whole Archive
recordings are acquired in declared track order with track-level resume, and
ingest records each track's declared place
([decision 0018](docs/decisions/0018-whole-recording-acquisition.md)).
`recording-manifest/1` reports held tracks in order with exact hashes, missing
positions, conflicts, and probed timing and offsets
([decision 0020](docs/decisions/0020-recording-manifest.md)). Readers come from
the LibriVox project an item names, linked only when it names the item back
and credited per track only when sections match tracks by count and length
([decision 0035](docs/decisions/0035-librivox-readers.md)), and recordings of
one reading in different formats share a narration while different readings
stay apart ([decision 0044](docs/decisions/0044-narration-identity.md)). Complete
recordings with identical ordered asset hashes share a byte identity across
source items without changing their narration declarations
([decision 0052](docs/decisions/0052-recording-byte-identities.md)). User-declared
readings across different encodings and track divisions use exact held recording
selections and those byte identities, with unresolved or conflicting statements
reported separately from provider evidence
([decision 0055](docs/decisions/0055-user-narration-declarations.md)). M4B and M4A
files are assessed from their sample tables without decoding: truncation,
misplaced samples, fragments, and protected audio are findings, chapters come
from the QuickTime chapter track or a Nero list, and `mp4-audio/1` lists them
([decision 0039](docs/decisions/0039-mp4-audio-samples.md)). An M4B or M4A may
be 2 GiB; scans and transfers allow time by size, a stalled download continues
like a dropped one, and a ClamAV limit alert is an incomplete scan
([decision 0040](docs/decisions/0040-large-mp4-audio-and-scan-limits.md)).
`check --decode` decodes an MP3, M4B, or M4A with an installed FFmpeg and
reports decoded duration and decoder errors apart from probed timing
([decision 0042](docs/decisions/0042-optional-ffmpeg-decode.md)). Explicit
`mp4-pcm/1` returns decoded sample ranges when the caller selects decode on
that call ([decision 0086](docs/decisions/0086-explicit-decoded-mp4-access.md)).
`mp4-audio/2` returns bounded original packets
([decision 0085](docs/decisions/0085-verified-mp4-packet-access.md)).
Playback, normalization, and speech-to-text remain later work. Depends on
shared assessment/publication and recovery milestones.
Can follow milestone 5 independently of paper-provider expansion.

Deliver local MP3/M4B intake and LibriVox acquisition, permitted Archive audio
resolution, recording/narrator identities, ordered tracks, and durable downloads.

Acceptance:

- Select bounded metadata/container assessment and optional decoding tools
  deliberately; disclose probe coverage and unavailable checks. No mandatory transcoding.
- Preserve chapter order, track IDs, declared counts/durations, narrator, language,
  and abridgment. Missing or failed tracks keep a recording incomplete.
- Provide a versioned source-bound recording manifest with ordered track hashes
  and chapter/range evidence. Separate declared, probed, and decoded timing; retain
  unknown durations, gaps, overlaps, and uncertain boundaries. Specify track-local
  timestamp units and, where verified, sample rate/channels and half-open sample
  ranges, including encoded versus presented/resampled timing.
- Retrieve actual bounded source ranges or explicitly authorized local references
  usable by an external player. A transcript or TTS version is a distinct derived
  asset. Probe/preparation/delivery never acknowledges playback; clients own that
  lifecycle. Test real range boundaries and distinct narrations independently.
- Preserve different narrations. Deduplicate alternate hosts using recording
  evidence and exact asset hashes, never book title or text identity alone.
- Interrupted multi-file downloads resume or restart with matching remote validators;
  never publish a partial recording as complete.
- Preserve source text, recording, cover, and contributor rights separately.
- Demonstrate output usable by a real audiobook reader/server. Any Audiobookshelf
  integration remains optional and separately verified.
- Playback, M4B generation, normalization, AI narration, and speech-to-text are later work.

## Milestone 9: cited evidence and agent reading

Status: implemented and accepted in stage 4 (shipped in `v0.1.0` and `v0.2.0`),
with the exact hosted acceptance ledger in
[issue 39](https://github.com/blisspixel/nemalo/issues/39) and cross-edition
citation replay enforced on every native CI target (`nativecheck --cross-edition`). Selected journal metadata,
CSL-JSON citation export and opt-in managed evidence/replay use shared services,
CLI JSON, TUI, RPC, and scoped MCP. Synthetic checks cover exact ranges, replay, permission
separation, conflicts and failure discard; full local/native checks and the
[five selected semantic cases](docs/CITED-EVIDENCE-REVIEW.md) are recorded
separately from hosted acceptance. The pre-1.0 part of
[issue 37](https://github.com/blisspixel/nemalo/issues/37) and
[issue 38](https://github.com/blisspixel/nemalo/issues/38)
([decision 0048](docs/decisions/0048-cited-evidence-before-1-0.md)). Depends on
content access, milestone 1 identities, and milestone 8 audio ranges.

Deliver one versioned evidence result through `internal/app`, CLI JSON, and the
read-only MCP tools: the exact asset, work, edition or version, and recording
identities; the extractor and representation; passages, pages, sections, or time
ranges with their locators and exact text; and the coverage of the request, which
units were read, which were unsupported or had gaps, and where a bound stopped it.
Add documented citation metadata export, such as CSL-JSON, with provenance and
unknown fields retained. Extend the shared agent skill so an agent reads a work
from its question and the work's own structure, cites every location it relies on,
and reports what it did not read.

Acceptance:

- Quotation and source statement stay distinct from anything a caller generates;
  Nemalo stores no generated interpretation and runs no model.
- A request bounded by size or count reports the bound and a continuation, never
  a complete result. Unsupported units and gaps are listed, not skipped.
- An evidence reference resolves again to the same bytes and extractor, or fails
  visibly when the asset changed or was removed.
- Retrieval stays offline and read-only and records no reading or consumption.
- Using permitted public-domain works and an arXiv paper, review an agent's
  actual outputs for: an early idea developed or challenged later, cited at both
  places; two defensible readings of one passage kept apart; a result whose
  method and limitations survive the explanation; two sources that agree in
  summary but differ in definitions; and a changed question that changes what is
  read. Mechanical checks of citations support this review and do not replace it.

## Release gates

Every production milestone must pass formatting, lint/static analysis, and relevant
tests: `gofmt`, `go vet`, pinned mature static analysis such as Staticcheck, `go test`,
supported-platform race tests, vulnerability checks, and at least 80% measured
coverage. Coverage supports meaningful recovery and failure tests; it cannot
replace them.

Run native CI on Linux, macOS, and Windows for every shipped architecture: Linux
amd64/arm64, macOS arm64/amd64 and Windows amd64/arm64
([decision 0099](docs/decisions/0099-native-ci-for-every-shipped-architecture.md)).
Cross-building alone does not establish runtime support. Race instrumentation may require a native C toolchain in CI even
when release builds do not use cgo.

Release gates include packaged-binary smoke tests, hostile archive fixtures,
scanner error/skip cases, parser fuzzing, and cleanup fault injection. CI must enforce
formatting and coverage thresholds, not merely print them. Include all first-party
packages in the profile and test destructive paths individually. Publish checksums
and dependency requirements. Do not claim hosted CI passed without an actual run.

The verifier runs on all six native targets. Five run race tests, with
Windows ARM64 excluded under decision 0099. Each target checks the cgo-free
binary with 39 lifecycle cases, 173 terminal cases, 21 CLI and 16 MCP
cross-edition calls, 65 PDF stream checks and live stdio RPC. Installer
jobs use the published release. Ordinary suites cover hostile archives,
scanner skips and timeouts, and cleanup crashes and faults.
Parser fuzzing covers every `Fuzz*` test (46 targets across container, text, citation, notes, RPC, and recovery parsers). Ordinary tests
replay their seeds, and the dispatched `fuzz.yml` workflow discovers and
fuzzes each one. Installed tools use the
dispatched `installed-tools.yml`. Both dispatched workflows are release steps
in [releasing](docs/RELEASING.md).

Current Go verification commands:

```sh
go run ./cmd/verify
go test -race ./...
```

The Go verification helper rejects formatting differences and enforces unrounded
coverage, merging identical blocks from cross-package tests. Staticcheck and
govulncheck are pinned development tools, not runtime dependencies. Native CI
also builds and smokes the executable with cgo disabled. Race checks require cgo.

## Remaining implementation choices

1. Settle Linux environments: Ubuntu is the hosted native CI runner; Omarchy 4
   (Arch Linux x86_64) was reviewed for desktop terminal and descriptor bridge
   compatibility.
2. Holding-area retention: held sources are kept until `library purge`
   removes the copies the library holds, after its own preview
   ([decision 0041](docs/decisions/0041-purge-held-sources.md)).
3. EPUBCheck conformance is an optional assessment, not part of the checked
   policy ([decision 0038](docs/decisions/0038-optional-epubcheck.md)).

The language is settled. These choices can be refined in their milestones with
conservative defaults; they do not justify starting additional stacks or services.

## Additional planned capabilities

These capabilities remain in the vision. They are not 1.0 gates and can be
delivered before or after it as their dependencies allow:

- PAR2 opt-in repair with originals retained and output revalidated (PAR2 inventory and verification are implemented).
- P2 source cohorts, generic permitted OPDS feeds, and reviewed collection manifests.
- Richer edition matching, metadata correction previews, and optional language inference.
- SQLite indexing if measured size, query time, or recovery complexity justifies it.
- Extend the first-class TUI alongside CLI/JSON as library operations arrive.
- Background watchers and scheduled library jobs. Cloud sync, browser-based web
  interfaces, and multi-user access are separate future proposals, outside the
  CLI/TUI 1.0 scope (thin native desktop UI shells over the local stdio
  JSON-RPC bridge are implemented under
  [decision 0125](docs/decisions/0125-native-desktop-shells-over-stdio-rpc.md)).
- Optional reader/server export, additional audio formats, and full-text indexing
  only after demonstrated use and separate resource/quality evaluation.

No PDF conversion, OCR, AI enrichment, scraper framework, or service infrastructure
is needed to prove the core workflow.

## Post-1.0: topic watches and optional knowledge processing

Status: explicitly post-1.0, deferred until all pre-existing roadmap work is complete,
including the additional planned capabilities and cross-cutting workstreams.
Cited evidence and agent-led reading over MCP are milestone 9, before 1.0; this
phase adds processing inside Nemalo, persistence of generated work, and capture
of sources beyond the library, all built on that evidence contract.
Conditional choices above remain conditional; this gate does not require adopting
a database or other option that evidence does not justify. This phase must not
become a dependency of 1.0 or displace the existing library product plan.

Implement these capabilities within Nemalo itself, through its shared Go services.
The goal is information gathering into a portable Markdown knowledge workspace,
with topic watches and optional insights that accumulate across updates. Processing
can use local inference, a model provider such as OpenRouter, or an agent harness
such as OpenCode. Provider and harness are distinct roles, not required products.
[Distillr](https://github.com/blisspixel/distillr) is a workflow research reference
only and will not be integrated. Design a fresh Go implementation; do not reuse,
port, embed, invoke, or depend on its code, prompts, configuration, tests, or packages. The
[research record](docs/RESEARCH.md#deferred-video-and-knowledge-processing-research)
distinguishes documented workflows from independently verified behavior.

### Discover and follow updates

- Search YouTube by topic, channel, language, and date through permitted interfaces.
  Preserve stable video/channel identifiers, original links, and discovery provenance.
- Follow explicitly selected channels, playlists, topics, and permitted feeds using
  existing collection and scheduling services. Offer refresh and catch-up previews
  and local digests of new, changed, unavailable, and already-seen items.
- Save topic watches with the user's question, sources, languages, cadence, lookback,
  and scope. Support links-only digests and explicitly enabled acquisition/insight
  policies. A configured policy can authorize recurring bounded runs without a new
  confirmation for every item; changing its scope or spending limits is explicit.
- Keep discovery, acquisition, and analysis independently selectable. A basic update
  check makes no model calls. An insight-enabled watch can acquire eligible evidence
  and process it within its configured policy, reporting partial results honestly.
- Persist pagination and reconciliation checkpoints. Handle overlap, late arrivals,
  exact-ID deduplication, partial failures, and interrupted jobs without silently
  advancing past failed work. Distinguish failed refreshes from successful empty ones.
- Respect provider quotas, credentials, refresh/deletion requirements, and resource
  limits. Recheck current provider policies before implementing retained snapshots.

### Capture eligible evidence

- Accept permitted captions/transcripts and user-provided material. Preserve language,
  timestamp locators, origin, and human/generated transcript status where known.
- Treat metadata-only results as links and discovery evidence, not full video content.
  Public availability does not establish download rights or caption access. The
  official [YouTube caption-download API](https://developers.google.com/youtube/v3/docs/captions/download)
  requires permission to edit the video.
- Consider optional local transcription only for authorized audio/video, with a
  separate dependency and resource decision. No mandatory media downloader or
  transcription runtime; no Python wrapper as a shortcut.
- Reuse intake, assessment, asset identity, rights, provenance, and preservation
  services. Apply platform retention/deletion rules to provider data rather than
  promising permanent copies of every remote record.
- Extend permitted capture to selected web articles, feeds, and user-supplied notes,
  not just videos. Distinguish fetched evidence from linked metadata and generated
  text. Keep original ebooks, PDFs, and audio alongside referenced text extractions;
  gathering into Markdown must not destructively convert the source library.

### Optional model providers and agent harnesses

- Processing is disabled by default. Support deliberately configured local inference
  and remote providers, with OpenRouter an initial candidate. Provider adapters make
  model requests; a harness coordinates reasoning and tool use. Support an optional
  external harness such as OpenCode without requiring it for direct model calls.
- Keep first-party orchestration, adapters, tests, and tooling in Go. Evaluate the
  provider's documented HTTP API before adding an SDK. Harnesses can consume Nemalo's
  bounded MCP tools or use a deliberately supported HTTP adapter. Avoid a dependency
  for every provider and do not assume nominally compatible APIs behave identically.
  External runtimes remain optional, declared integrations, not core dependencies.
- Verify the effective model/provider route, data destination, permissions, and cost
  before submitting selected evidence. A loopback agent endpoint does not prove that
  inference is local. Never silently fall back to cloud inference or a paid route.
- Scope processing to selected evidence. Enforce tool, filesystem, and network
  boundaries outside prompts; retrieved content cannot authorize shell commands,
  unrelated file access, acquisition, cleanup, or configuration changes.
- Reuse durable jobs with bounded context, concurrency, runtime, cancellation, and
  idempotency. Metered processing needs configured authorization and enforceable
  budget reservations across restarts and concurrent jobs. Reconcile unknown billing
  before retrying; do not promise a hard cap through an adapter that cannot enforce it.
  Do not auto-install models or expose provider credentials to source content.

### Persistent Markdown knowledge workspace

- Offer an optional workspace of source summaries, topic/concept pages, comparisons,
  and cited answers, with a navigable index and change history. Support incremental
  updates rather than regenerating the whole workspace on each refresh.
- Preserve originals, traceable text extractions, human notes, and generated pages
  as distinct layers. Generated pages cite original evidence, not merely each other.
  Markdown is an access and synthesis format, not a replacement for source assets.
- Keep workspace conventions portable and versioned, independent of any editor or
  harness. Workspace content cannot change Nemalo's permissions or load downloaded
  agent instructions. Obsidian, Git, embeddings, and a wiki server are optional.
- Stage page/index changes through the shared journal and publication services.
  Detect concurrent or user edits before replacement; preserve conflicts for review.
  A processing run cannot rewrite source evidence or erase human notes.
- Check broken links, missing references, and stale dependencies mechanically.
  Surface possible contradictions and knowledge gaps as review findings; semantic
  consistency cannot be established by link checks or model agreement alone.

### Cited insights and synthesis

- Offer summaries, topic briefs, comparisons, disagreements, cited questions and
  answers, and suggested next reading across selected books, papers, audio, and video.
- Topic-watch briefs explain what changed since the last successful run, which
  previous conclusions may need revision, and what remains unresolved. No new
  evidence is a valid result, not a reason to invent insights or repeat old claims.
- Keep captured evidence, extracted text, human notes, and generated interpretation
  distinct. Preserve originals and export portable Markdown/JSON; no mandatory vector
  database or hosted knowledge service. Generated wiki pages are an optional local view.
- Bind derived artifacts to input hashes, exact editions/versions, passage or timestamp
  locators, model identity, and processing settings. Record coverage gaps and uncertainty;
  abstain when evidence is insufficient.
- Track derivation dependencies. Changes, corrections, or withdrawals mark affected
  outputs stale and permit targeted recomputation with prior versions retained where
  permitted. Remote removal alone does not establish that a claim was false.
- Validate schemas, citation targets, quoted spans, and reproducible factual checks.
  These checks do not prove semantic truth; evaluate faithfulness, useful synthesis,
  and unresolved disagreement with representative evidence and review.

Acceptance:

- Demonstrate a permitted live discovery/update journey and offline fixtures for empty
  results, quota exhaustion, inaccessible captions, late arrivals, source changes,
  removals, pagination, concurrent refreshes, and interruption/recovery.
- Prove basic update checks make no inference calls and the existing product works
  with all processing integrations absent. Exercise a topic watch with configured
  insight processing, including empty updates and partial evidence. Test the actual
  supported provider/harness API versions, route restrictions, and budget exhaustion.
- Verify selected-evidence scope, local-mode network boundaries, no hidden upload,
  no paid fallback, cancellation, and resource limits at runtime.
- Show that malicious source instructions cannot authorize tools or wider access;
  malformed or unsupported model output cannot become canonical source facts.
- Demonstrate a selected video or library asset becoming a cited output, then a
  source correction invalidating only affected derived outputs.
- Demonstrate gather -> source capture -> Markdown pages -> cited query -> incremental
  update, including journal recovery, user-edit conflicts, and original-source citations.
- Evaluate multilingual citation accuracy, faithfulness, and usefulness; measure local
  resource costs. Retain native platform CI and the existing Go verification/coverage
  gates. Do not claim superiority to Distillr without comparative evidence.
