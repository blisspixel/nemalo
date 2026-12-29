# Related-project research and design conclusions

Reviewed 2026-10-08. Observations come from primary project documentation, not
installed-app tests, security audits, or benchmarks. Nemalo choices are engineering
judgments. No competitor code or implementation is copied.

Later dated sections distinguish additional source review from native diagnostic
evidence for Nemalo.

## Optional server review on 2026-12-27

[#177](https://github.com/blisspixel/nemalo/issues/177) asks whether a
private library server would help readers and agents share an exact edition.
The initial recommendation was to keep 1.0 local and compare export with an
offline two-client prototype first. No server, credentials, remote storage
or deployment are part of this review.

| Need | Existing approach | What a Nemalo experiment must show |
| --- | --- | --- |
| Read on a second device | [calibre Content server](https://manual.calibre-ebook.com/server.html) supports browser reading and offline access. Nemalo can export a verified copy to an existing reader. | A repeatable advantage over export that justifies running and maintaining another service. |
| Browse and acquire | [OPDS 1.2](https://specs.opds.io/opds-1.2.html) uses Atom feeds. [OPDS 2.0](https://specs.opds.io/opds-2.0) uses the Readium publication model. | An independent reader can choose the right edition without seeing private records or links. Keep exact evidence replay in the application service. |
| Resolve concurrent changes | [Zotero's syncing protocol](https://www.zotero.org/support/dev/web_api/v3/syncing) checks write preconditions against versions. | A stale writer cannot replace newer state. A restart or restore preserves asset identity and detects stale references. |
| Delegate reads | [MCP authorization](https://modelcontextprotocol.io/specification/2025-11-25/basic/authorization) requires audience validation. Existing Nemalo stdio scopes identify local directories. | The service must establish identity and check access on each request, including cursor reuse. Directory paths alone cannot establish remote authority. |

Start with one writer, two readers, two editions with identical passages,
a metadata-only record and a private canary. Compare local export and scoped
reads after disconnect, interruption and restore. Record CPU, peak memory,
bytes and latency. Check that restricted titles, counts, notes, URLs, cursors
and even error details cannot reveal the canary. Stop on leakage, a silent
edition change or loss of local access. Defer networking, writes and identity
infrastructure until there is a demonstrated use case and a separate design
review.

The [offline comparison](VALIDATION.md#offline-export-and-two-readers-on-2026-12-28)
on 2026-12-28 found that export and reimport preserved both editions and
their cursors. To replay the original evidence, both readers needed the
original library identity, which survived copying the stopped library.
The scoped clients could not retrieve a private sibling book. Keep the
local design. Before reconsidering a service, demonstrate a concrete
unmet need and test metadata-only records, permissions within one library
and interruption during a request. The [notes trial](VALIDATION.md#scoped-notes-on-2026-12-28)
covered separate local scopes. A [local import test](../internal/app/evidence_writer_test.go)
now checks that two readers with cached evidence receive a busy error
under the writer lock and can retry afterwards. Local directory scopes provide no evidence
of remote authentication or revocation.

## Native terminal resize and scrolling regions

Reviewed 2026-10-24 against the pinned Bubble Tea 2.0.10 and Ultraviolet sources,
the [renderer](https://github.com/charmbracelet/bubbletea/blob/v2.0.10/cursed_renderer.go)
and [DECSTBM documentation](https://vt100.net/docs/vt510-rm/DECSTBM.html).
The protocol's omitted margins select the current page bounds.

A native Linux tmux 3.8 validation reproduced a corrupted restored collection
view after growing a 40-by-24 terminal to 116-by-36 and switching modes rapidly.
Model checks found no frame overflow for the tested message orders. The captured
terminal stream instead showed a scrolling optimization leaving a 24-row region
active before a new 36-row full repaint. Its lower rows scrolled its header away.
An ordinary clear does not change that region.

On size events, Nemalo now resets the physical scrolling region to the current
page, then requests the maintained renderer's full repaint in that order. Reader
fetch/layout and operation drafts keep their existing behavior. This adds no
dependency or terminal configuration file. The same passive synthetic native
probe failed on its first cycle before the repair and passed 20 rapid cycles
after it, without provider or scanner execution. This is evidence for that host
and sequence, not universal terminal or accessibility conformance. Full local
checks and exact committed native/hosted acceptance remain separate.

## Requested comparisons

| Project and primary source | Documented pattern | Nemalo implication |
| --- | --- | --- |
| [Shelfwright](https://github.com/Shelfwright/shelfwright) | Windows acquisition/organization app, format/language filters, persistent queue, existing-download indicators, series and device/cloud organization | Study selection and queue UX; its sources and browser workflow do not define Nemalo's policy or stack |
| [shelfctl](https://github.com/blackwell-systems/shelfctl) | Go CLI/TUI, JSON commands, metadata catalog, on-demand transfers, GitHub Release storage | Useful scriptability and metadata/file separation; remote hosting is not required |
| [FolioPort](https://github.com/0xdps/folioport) | Developer-portfolio generator using structured content and templates | Not a book manager; declarative input/export is the limited relevant pattern |
| [ShelfKin](https://shelfkin.blog/about/) | Reading guides and explained recommendations | Useful collection-selection rationale, not an archive-handling design |
| [SourceLoom AI](https://www.sourceloomai.com/) | Document retrieval, background processing, citations, indexing state, source permissions | Useful evidence/job-state presentation without importing a hosted RAG stack |

FolioPort has multiple namesakes; the repository matches the supplied portfolio
description. ShelfKin and SourceLoom were reviewed through their own websites,
without assuming a matching open-source repository.

## Selection and acquisition

Shelfwright exposes language/format filters and already-held indicators. Nemalo
should show available editions and why a result matches. A persistent queue is a
useful workflow; Nemalo's durable jobs must additionally reconcile interrupted
transfers and verify before publication. Similar titles cannot establish identity:
translations, study guides, boxed sets, adaptations, and abridgments stay distinct.
Popularity is not proof of completeness, safety, or quality.

## One complete application interface

shelfctl documents both CLI and TUI workflows. Nemalo's first-class CLI/TUI and
JSON/MCP interfaces call shared services. None should grow a second import/cleanup engine.
Its [architecture](https://github.com/blackwell-systems/shelfctl/blob/main/docs/reference/architecture.md)
separates metadata and document storage. Nemalo can do that locally with provenance
and ordinary files, without a cloud account. Optional exports must preserve user
annotations and versions rather than replacing originals silently.

## Declarative collections and explained curation

FolioPort illustrates a structured-content boundary. A reviewed Nemalo collection
manifest can select source IDs, languages, and editions without executing scripts.
That does not justify multiple config formats or a template engine.

ShelfKin explains recommendations. Nemalo can describe a multilingual starter
collection's scope and rationale, keeping editorial judgment separate from verified
bibliographic facts. AI personalization is unnecessary to prove collection building.

## Access to content and evidence

SourceLoom describes citations, processing state, and access-scoped retrieval.
Nemalo should expose original sources, exact assessment evidence, and durable job
state. References must resolve to the selected local edition/version and authorized
asset, not a similarly named work.

This supports the knowledge-infrastructure vision without requiring embeddings,
hosted identity, a vector database, or an LLM. Begin with catalog search, local file
access, and supported content references. Full-text indexing and semantic retrieval
need separate resource budgets and quality evaluation.

## Pattern decisions

| Pattern | Decision and reason |
| --- | --- |
| Persistent acquisition queue | Adopt durable jobs for restart/cancellation and chapter sets |
| Existing-library markers | Adopt with evidence; preserve alternate editions |
| Language/format filtering | Adopt; central to evaluation and collection building |
| Series/narrator/version metadata | Adopt; prevent destructive semantic deduplication |
| Portable metadata and files | Adopt; local ownership, access, and recovery |
| Explicit collection manifests | Plan bounded, reviewed multilingual selections |
| Permitted OPDS | Plan standards-based source expansion |
| Reader/server export | Plan access through existing software |
| TUI | First-class interface alongside CLI; Bubble Tea/Bubbles v2 over shared services |
| Cloud/device sync | Later; credentials and conflicts need separate design |
| Browser-driven acquisition | Exclude initially; prefer documented APIs and allowed feeds |
| Hosted RAG or embedded LLM | Not required for core discovery/acquisition/access or MCP |
| Executable plugin loader | Not required to package Nemalo as an Agent Plugin |

## Deferred video and knowledge-processing research

Reviewed 2026-10-08 for the [post-1.0 roadmap phase](../ROADMAP.md#post-10-topic-watches-and-optional-knowledge-processing),
after all pre-existing planned work. Analysis is outside the 1.0 library/discovery
release. These are documentation observations, not
installed integration tests or a claim that Nemalo already supports these workflows.

| Primary reference | Documented workflow | Independent Nemalo design direction |
| --- | --- | --- |
| [Distillr overview](https://github.com/blisspixel/distillr) | Research goals, multi-source capture, cited questions, corpus audits, and recurring topic work | Extend Nemalo's existing resource lifecycle with optional processing, not a second library or mandatory model |
| [Distillr usage](https://github.com/blisspixel/distillr/blob/main/docs/usage.md) | Discovery previews, channel watches, catch-up runs, and refresh profiles | Separate update discovery from acquisition and inference; reuse collections, scheduling, and durable jobs |
| [Distillr outputs](https://github.com/blisspixel/distillr/blob/main/docs/outputs.md) | Source material, derived insights, topic synthesis, reports, and verification evidence | Keep sources and interpretation distinct, cite exact inputs, and preserve portable derived artifacts |

Nemalo will implement these capabilities itself in Go. Distillr will not be connected
through its CLI, MCP server, API, or any other integration.
No Distillr code, prompts, configuration, tests, or packages will be copied, ported,
embedded, invoked, or made dependencies. Its implementation language and provider
stack do not alter Nemalo's Go decision. Do not inherit every feature or quality claim:
editorial publishing, arbitrary relevance scores, and additional model integrations
need their own demonstrated Nemalo requirement. Correction propagation and selective
revision are Nemalo acceptance goals, not independently validated Distillr behavior.

### Integration constraints from primary documentation

- [Karpathy's LLM Wiki idea](https://gist.github.com/karpathy/442a6bf555914893e9891c11519de94f)
  describes retained sources, interlinked Markdown maintained incrementally, query
  results saved as pages, an index/history, and maintenance checks. It is a conceptual
  pattern, not a package to integrate. Nemalo will adapt it as an optional derived
  workspace with source citations, protected human notes, checked writes, and recovery.
  Do not inherit claims that models always maintain consistency or that upkeep is free.
- OpenRouter's [HTTP quickstart](https://openrouter.ai/docs/quickstart) supports direct
  API calls without a language SDK. Evaluate a Go standard-library client first.
  Its [routing controls](https://openrouter.ai/docs/guides/routing/provider-selection)
  and [data-retention controls](https://openrouter.ai/docs/guides/features/zdr) require
  explicit configuration and verification. Record the actual route and usage; do not
  assume compatible endpoints imply identical behavior, privacy, or enforceable costs.
- OpenRouter documents an [OpenCode integration](https://openrouter.ai/docs/cookbook/coding-agents/opencode-integration).
  These are different roles: OpenRouter provides model access; OpenCode is a harness
  that can use it. Neither is required for local Markdown storage or basic topic updates.
- YouTube's [channel resource](https://developers.google.com/youtube/v3/docs/channels)
  exposes an uploads playlist, retrievable with
  [playlistItems.list](https://developers.google.com/youtube/v3/docs/playlistItems/list).
  Evaluate this path for known-channel updates instead of repeatedly searching the
  entire catalog. Quotas, pagination, changes, and removals still require reconciliation.
- [Captions.list](https://developers.google.com/youtube/v3/docs/captions/list) requires
  authorization and returns track information, not caption text.
  [Captions.download](https://developers.google.com/youtube/v3/docs/captions/download)
  requires permission to edit the video. Public videos therefore cannot be assumed
  to provide transcripts through this API. Preserve links when permitted evidence
  is unavailable; do not claim analysis of content that was never captured.
- Review YouTube's [developer policies](https://developers.google.com/youtube/terms/developer-policies)
  for permitted acquisition and provider-data storage, refresh, and deletion rules.
  A permanent local preservation policy cannot override those requirements.
- OpenCode documents a [headless HTTP server and OpenAPI interface](https://opencode.ai/docs/server/).
  This makes a Go HTTP adapter a candidate without adopting its JavaScript SDK.
  Alternatively, an agent host can consume Nemalo's MCP tools. Select and test the
  integration when the deferred phase begins, without installing another runtime now.
- OpenCode's [provider configuration](https://opencode.ai/docs/providers/) includes
  local and remote routes. A local server address does not prove local inference.
  Verify the effective route and data destinations before processing private content.
- OpenCode's [V2 permissions documentation](https://opencode.ai/v2/docs/permissions)
  explicitly differs from V1 field/action names. Pin a supported stable version,
  inspect its schema, and test effective restrictions; do not paste a version-agnostic
  permissions example into Nemalo's standing instructions. Agent settings alone are
  insufficient evidence of filesystem or network isolation.

The improvement target is measurable: reliable refresh/recovery, bounded processing,
accurate citations, visible uncertainty, useful synthesis, and targeted invalidation
after source changes. No superiority or performance claim is established by this
research. Models, transcription tools, and adapters remain undecided until this phase.

## Version-sensitive research record

These are observations, not installation commands or permanent pins. Recheck stable
patches, advisories, compatibility, and contracts when implementation begins.

| Surface | Observation and primary reference |
| --- | --- |
| Go | The toolchain floor is 1.27.5. Local govulncheck on 2026-12-14 reported four reachable vulnerabilities on 1.27.4 and `golang.org/x/net` v0.63.0 (`GO-2026-7038`, `GO-2026-7049`, `GO-2026-7051`, and `GO-2026-7052`), fixed in Go 1.27.5 and `golang.org/x/net` v0.64.0+; see [decision 0112](decisions/0112-current-runner-and-module-pins.md). |
| TUI | Bubble Tea v2.3.0, Bubbles v2.2.2, and Lip Gloss v2.1.1, rechecked 2026-12-14; see the [terminal decision](decisions/0002-terminal-interfaces.md) and [decision 0112](decisions/0112-current-runner-and-module-pins.md) |
| MCP | Current [2026-07-28 specification](https://modelcontextprotocol.io/specification/2026-07-28) |
| Go MCP SDK | Official [v1.9.1 stable release](https://github.com/modelcontextprotocol/go-sdk/releases/tag/v1.9.1), rechecked 2026-12-14, supporting that revision |
| Agent Plugins | [1.0.0 specification](https://agent-plugins.org/specification), distinct from MCP wire behavior |
| Static analysis | [Staticcheck](https://staticcheck.dev/docs/), pinned development tool `honnef.co/go/tools` v0.8.2 |
| Vulnerability checks | Official [govulncheck guidance](https://go.dev/security/vuln/); `golang.org/x/vuln` v1.11.0 pinned as a development tool |
| Providers | [Source directory](SOURCES.md) records current API/access caveats and research limits |
| PDF | `github.com/digitorus/pdf` v0.3.0 selected for object parsing behind Nemalo's own guards; alternatives compared in [decision 0021](decisions/0021-pdf-pages-and-text.md) |
| RAR and 7z | Pure-Go candidates were evaluated on 2026-10-11 and neither was adopted. Ingest now uses installed 7-Zip ([decision 0043](decisions/0043-rar-and-7z-through-7-zip.md)). At that evaluation, [rardecode/v2](https://github.com/nwaples/rardecode) lacked observable checksum coverage and skipped RAR5 BLAKE2 checksums; [sevenzip](https://github.com/bodgit/sevenzip) v1.6.5 needed decoder and header-allocation bounds. A separate 2026-10-20 check of [rardecode/v2 v2.4.5](https://github.com/nwaples/rardecode/blob/v2.4.5/archive50.go) found that its file iteration discards non-file block data, so that API does not establish whole-container coverage. Generated RAR5 service, comment and unknown-extra fixtures also passed installed 7-Zip 26.04 checks without complete listing evidence. A bounded read-only framing accountant and exact reader binding passed local, native and hosted checks ([decision 0064](decisions/0064-bounded-rar-framing-accounting.md)). A separately versioned standalone RAR5 cleanup subset is implemented, with acceptance tracked in issue 57 ([decision 0066](decisions/0066-standalone-rar5-cleanup.md)); RAR4, volume and nested cleanup remain outside it. No candidate module or decoder was added. |

The bounded standalone RAR4 application increment is recorded separately in
[decision 0070](decisions/0070-standalone-rar4-cleanup.md), with its own proof and
signature-bound selection after the read-only framing/reader prerequisites.
Installed-reader experiments with generated stored books and known metadata
verify cleanup, byte-exact restore and purge while retaining hidden records and
unsupported metadata. This does not establish volume or nested RAR coverage.

## OAPEN Library and DOAB, rechecked 2026-11-03

Observations for [decision 0109](decisions/0109-oapen-library-handle.md). They
are not an adapter and not a permanent pin.

The metadata article at `https://oapen.org/article/metadata` is current and
says the feeds are CC0. `https://oapen.org/article/8185269-search-using-a-rest-api`
returns 404. `GET https://library.oapen.org/rest` is a DSpace REST index that
documents bitstream retrieve and does not list search or handle. Identify
reports `deletedRecord` transient and the sample handle prefix `20.500.12657`.
Handle `20.500.12657/25287` returned a book whose `archived` and `withdrawn`
values are the strings `true` and `false`, with one ORIGINAL PDF. Retrieving
that bitstream returned `application/pdf` and a linearized length equal to the
declared 9593943 bytes. `oai_dc` for the same handle carries
`info:eu-repo/semantics/openAccess` and no file URL. One handle-scoped
`/rest/search` call returned `x-total-count`, `x-limit` and `x-offset`. One
`dc.type:chapter` search returned HTTP 503, so no chapter bitstream was
observed.

DOAB handle `20.500.12854/26303` is the directory record of that book. Its
REST search, documented by the August 2026 guide on `s3.cern.ch`, returned
thumbnail and export bitstreams and a download URL on `library.oapen.org`.
The two thumbnail rights URIs named CC BY-NC 4.0 and 3.0. No rate-limit header
was observed. The full JSON catalog was not measured.

## Textbook cohort rechecked 2026-11-09

Observations for [decision 0109](decisions/0109-oapen-library-handle.md).
They are not an adapter. This recheck read the public metadata pages. It did
not repeat the 2026-11-03 handle queries, so bitstream shape is unchanged.

The OAPEN metadata page at `https://oapen.org/article/metadata` still
documents CC0 feeds and OAI-PMH at `https://library.oapen.org/oai/request`.
It does not document REST search.
`https://oapen.org/article/8185269-search-using-a-rest-api` still returns
404.

The DOAB metadata page at `https://doabooks.org/en/librarians/doab-metadata`
still documents CC0 feeds, OAI-PMH at
`https://directory.doabooks.org/oai/request`, selective export, and the PRISM
peer-review API on `widget.doabooks.org`. It does not document REST search or
a file-download API. One KBART feed is described as listing books that have
download URLs; this recheck did not open that feed. Its GetRecord example is
metadata (`identifier=oai:doabooks.org:20.500.12854/26303`,
`metadataPrefix=xoai`). PRISM answers a DOI or ISBN with peer-review
metadata, not a file.

Keyword search and DOAB file access stay unverified. Neither metadata page
names one EPUB or PDF on a fixed host. The OpenStax format article did not
render on this recheck, so its EPUB sentence was not re-read. LibreTexts was
not rechecked.

## Textbook cohort rechecked 2026-12-02

Observations for [decision 0109](decisions/0109-oapen-library-handle.md).
They are not an adapter. This recheck read the public metadata pages and the
OpenStax and LibreTexts descriptions below. It did not repeat the 2026-11-03
handle queries, open a KBART feed, or download a textbook.

The OAPEN metadata page at `https://oapen.org/article/metadata` still
documents CC0 feeds. It now names the OAI-PMH base
`https://library.oapen.org/oai/`. Its examples still use
`https://library.oapen.org/oai/request`. It does not document REST search.
`https://oapen.org/article/8185269-search-using-a-rest-api` still returns
404.

The DOAB metadata page at `https://doabooks.org/en/librarians/doab-metadata`
still documents CC0 feeds. It names OAI-PMH base
`https://directory.doabooks.org/oai/` and request endpoint
`https://directory.doabooks.org/oai/request`. It still names a KBART file of
books that have download URLs. It does not document REST search or a
file-download API. PRISM on `widget.doabooks.org` still answers a DOI or
ISBN with peer-review metadata, not a file.

The OpenStax EPUB help article at
`https://help.openstax.org/s/article/Why-don-t-you-have-epub-versions-of-your-books`
again returned a loading shell, so its EPUB sentence was not re-read.
`https://openstax.org/student-hub`, `https://openstax.org/about`, and
`https://openstax.org/faq` still say each book has a free online view and a
free PDF from its details page. The
[2026-04-22 licensing post](https://openstax.org/blog/openstax-licensing)
says newly released and updated titles move to CC BY-NC-SA, and that
students can still read online and download a PDF. No page documented a
fixed file host or a stable file name.

`https://commons.libretexts.org/` returned no readable catalog on this
recheck. A library guide updated 2026-06-08
(`https://researchguides.mvc.edu/libretexts/searching`) still describes a
PDF download and an LMS cartridge from the book page. The Conductor
repository remains a website implementation. LibreOne is an identity
service. No stable public file API was found.

Keyword search, DOAB file access, OpenStax acquisition, and LibreTexts
acquisition stay unverified. No adapter is added.

## Nearby library tools rechecked 2026-12-04

Observations of Calibre, Audiobookshelf, and Zotero. They are not an adapter
and not a feature to copy.

[Calibre 9.20](https://calibre-ebook.com/whats-new) was released on 04 Dec
2026. The viewer can animate page turns, run a Read aloud sleep timer, open
a percentage of the book, sort bookmarks by position or date, and show
accessibility information declared in an EPUB. PDF input uses the invisible
text of searchable OCR PDFs from ABBYY FineReader and OCRmyPDF, and an
images engine turns every page into an image. The Duplicate found dialog
can update an existing book from the incoming files. Polish books can
rewrite HTML and remove unused images. Release 9.19, on 21 Nov 2026,
describes a local neural network that suggests sentence rewrites. Releases
9.15 and 9.14 add an optional local adventure game and optional generated
covers. Release 9.18 lists DOAB in Get books, syncs reading progress with
KOReader, and serves an OPDS 2.0 feed backed by a full-text index.

Equal hashes share one asset, and different editions stay distinct
([decision 0004](decisions/0004-portable-library-snapshots.md)). Cleanup
moves held, verified bytes into the holding area
([decision 0022](decisions/0022-recoverable-source-cleanup.md)). The
terminal reader stores nothing
([decision 0025](decisions/0025-terminal-reading.md)). Passage search
remains a no-index whole-word scan under Unicode simple fold
([decision 0114](decisions/0114-library-passage-search.md)). Cited evidence
runs no model
([decision 0048](decisions/0048-cited-evidence-before-1-0.md)). OCR and
column reconstruction stay outside the 1.0 gates. The 2026-12-02 textbook
recheck still found no DOAB file API, so that store listing adds no
adapter. The later [package citation work](decisions/0135-epub-accessibility-and-pdf-package-citations.md)
added opt-in access to declared EPUB accessibility metadata.

[Audiobookshelf v2.38.0](https://github.com/advplyr/audiobookshelf/releases/tag/v2.38.0),
published 17 Nov 2026, is still the release marked Latest. Its notes still
name playback sessions and media progress endpoints, and they point testers
at a separate v3 container image. This pass did not review that image.
Export to Audiobookshelf can follow later without making that server a
dependency ([architecture](ARCHITECTURE.md)).

[Zotero 10.0.9](https://www.zotero.org/support/10.0_changelog), dated
10 Nov 2026, is the newest entry on the 10.0 changelog. Beta builds are on
the Zotero 11 line
([beta builds](https://www.zotero.org/support/beta_builds)); this pass did
not review a beta. The
[10.0 announcement](https://www.zotero.org/blog/zotero-10/) of 17 Aug 2026
describes accent-insensitive search over an attachment full-text index,
saved reading position, Read Aloud, a reflowed PDF reading mode, and batch
edits of bibliographic fields. The announcement and changelog do not
describe an MCP server. A repository search of the Zotero GitHub
organization for MCP on 2026-12-04 returned no server repository. That
search does not prove that no such server exists. Zotero's item remains a
bibliographic record beside the file hash Nemalo holds.

## Terminal interaction reviewed on 2026-10-08

The later [reader and paced-reading review](READER-REVIEW.md), checked against
primary documentation on 2026-10-24 UTC, compares seven reading/pacing products
with the actual Go reader and records concrete gaps and local validation work.

The [Charm v2 release](https://charm.land/blog/v2/) and the installed, pinned
Bubble Tea/Bubbles/Lip Gloss APIs informed the terminal increment. Use existing
keyboard/input/viewport primitives, terminal background/color capability messages,
and the [NO_COLOR convention](https://no-color.org/). Lip Gloss and colorprofile
were already transitive modules; direct use changed no module version or checksum.
There is no additional terminal framework, renderer, or application runtime.

Nemalo's concrete choices are visible direct/reverse navigation, session-scoped
forms/results, explicit network and scanner context, result pagination, exact
filename-format filters, bounded local read budgets, and responsive layouts.
Synthetic tests cover 40x20 through 160x45, long errors, no-color/light/dark states,
busy guards, and edited-query paging. A native Windows terminal exercise and
real-data rendered frames supply separate evidence. This does not establish a
screen-reader audit, every terminal emulator, or every user's accessibility needs.

The subsequent browsing refinement also consulted the
[CLI guidelines](https://clig.dev/#saying-just-enough) for concise output and
discoverable help. That guide explicitly excludes full-screen interface design;
the selectable list, detail pane, and indigo palette are Nemalo design choices,
not a claimed terminal standard. No dependency or version changed.
The pinned viewport's soft wrapping can split wide characters and rewrap them
past its height. Nemalo pre-wraps original reports/details with the existing
Lip Gloss grapheme-aware wrapper, retaining complete evidence independently of
layout. Tests cover odd/even widths, long Japanese titles, reports, and focus.

## EPUB URI inspection

Reviewed 2026-10-22. The
[EPUB XHTML contract](https://www.w3.org/TR/epub-33/#sec-xhtml)
uses XML syntax. The
[pinned HTML tokenizer](https://pkg.go.dev/golang.org/x/net@v0.63.0/html#Tokenizer.NextIsNotRawText)
requires caller handling for raw-text transitions; an empty XHTML `textarea`
must not hide a subsequent navigation link. The
[URL parser](https://url.spec.whatwg.org/#concept-basic-url-parser)
removes ASCII tabs and newlines before interpreting a scheme.

Nemalo keeps the existing HTML text measurement and uses Go's existing
namespace-aware XML decoder for bounded XHTML URI inspection. A private XLink
prefix is not a new scheme, and an unrelated metadata namespace is not XLink.
Both formats share the active-URI predicate. Decoding entities and examining
normalized schemes adds review evidence without following a link, rendering a
document, executing content or changing extraction rules. This is a limited
indicator policy, not a sanitizer or complete rendering-security analysis.

## AAC range boundaries and decoder state

Reviewed 2026-10-23 for [roadmap stage 3](../ROADMAP.md#order-of-work-to-10)
and [issue 60](https://github.com/blisspixel/nemalo/issues/60). This is design
evidence, not an implemented range contract. Existing `mp4-audio/1` remains
units-only and decoding remains the explicit `check --decode` operation.

[Apple's AAC timing description](https://developer.apple.com/documentation/quicktime-file-format/background_aac_encoding)
distinguishes encoder priming from decoder preroll. Its
[track-structure contract](https://developer.apple.com/documentation/quicktime-file-format/using_track_structures_to_represent_encode_delay_explictly)
combines edit-list and sample-group evidence; movie duration and media start
can use different timescales. Packet counts or container milliseconds alone
cannot establish a presented PCM sample position.

The maintained [FFmpeg 9.0.2 AAC decoder](https://github.com/FFmpeg/FFmpeg/blob/n9.0.2/libavcodec/aac/aacdec.c)
initializes noise-generator state at decoder creation, and
[perceptual noise substitution](https://github.com/FFmpeg/FFmpeg/blob/n9.0.2/libavcodec/aac/aacdec_proc_template.c)
advances it across packets. This predicts that bounded transform-history preroll
need not reproduce a whole-stream decode byte-for-byte. No decoder code was
copied, ported or added to Nemalo.

A controlled native experiment generated three eight-second, mono 44.1 kHz
AAC-LC streams outside the checkout with installed FFmpeg 9.0.2: a tone and pink
noise with noise substitution disabled, and the same seeded noise with it enabled.
Each had 346 packets and 354,304 decoded samples. Exact source packet interval
`[100,120)` was decoded to signed 16-bit PCM and compared with the same
decoder's whole-stream output after discarding preroll. One, two, four and ten
preceding packets matched exactly in the disabled cases. With substitution
enabled, 20,473 to 20,478 of 20,480 samples differed, with maximum absolute
differences of 6,496 to 7,983. Replaying all 100 preceding packets matched.
This establishes a counterexample to generic bit-exact short preroll, not
invalid audio or a failure of ordinary player seeking.

The range design must keep exact source-byte selection, container initialization,
encoded timing, decoder output and actual playback distinct. It must not infer
PCM equivalence from tones alone, silently add a decoder to content access or
equate a small output with bounded preparation. A playable local reference must
use the existing verified-copy handoff and explicit user selection. Keep current
extractor/representation contracts while evaluating a separate versioned one.
Packet delivery must also bind parser metadata and payload to the same verified
immutable snapshot. A later whole-file hash of a mutable source cannot by itself
authenticate bytes read earlier and subsequently changed back. Reuse checked
opens and copy/hash mechanisms with explicit read, temporary-disk and cancellation
bounds when integrating public packet access.

## Full sequential decoded-range feasibility

Reviewed 2026-10-23 for the user-approved
[explicit decoded-access design](decisions/0086-explicit-decoded-mp4-access.md)
(since implemented as `mp4-pcm/1` and accepted in stage 3; see
[CONTENT-ACCESS.md](CONTENT-ACCESS.md)). The
[sample-count trimming contract](https://ffmpeg.org/ffmpeg-filters.html#atrim)
distinguishes counted samples from timestamps. A full sequential decoder-output
stream permits direct sample-byte selection without relying on packet-count
inference, timestamp seeking or short preroll. A whole-output digest can bind
later continuations to the actual observed transformation, rather than a tool
version string alone. These are design choices, not semantic mapping proofs.

An ignored Go prototype used installed FFmpeg/FFprobe 9.0.2 to count and hash a
full sequential mono signed 16-bit decode while retaining only a bounded interval.
Forty-eight selections across eight synthetic AAC/ALAC/MP3/Opus profiles matched
a separate whole-output reference exactly. The profiles included AAC with
perceptual noise substitution enabled/disabled and a tone. Start, nonaligned,
middle, tail, end-crossing and past-end selections were checked, including odd
stdout chunk boundaries; past-end cases retained no bytes. All originals stayed
unchanged. Source files and generated outputs stayed outside the checkout.

Forty nonempty selected intervals were written by the client as small mono PCM
WAV files and played through mpv 0.41.0 to raw PCM byte-for-byte. The
[RIFF contract](https://learn.microsoft.com/en-us/windows/win32/xaudio2/resource-interchange-file-format--riff-)
defines checked chunk lengths/alignment, and
[mpv PCM output](https://mpv.io/manual/stable/#audio-output-drivers) permits a
separate raw-output comparison. Installed flags were checked; the experiment
disabled user configuration, scripts, saved position, interactive input, network
protocols and speaker output. It created no Nemalo feature, decoder permission,
library publication, playback history or release evidence.

This establishes native Linux feasibility for the tested output transform. It
does not establish other tool versions, platforms, semantic chapter alignment,
general edit-list mapping or application failure recovery. The approved design
requires explicit decoder authority, complete private-snapshot/full-output
binding, streamed-work and response limits, failure/cancellation discard, native
public-client verification and the full exact hosted gate before acceptance.

## Quantitative review of audio, search, pacing, and budgets (2026-12-08)

A quantitative review of the implemented MPEG/MP4 indexing, decoded audio
access, passage search, local Gutenberg search, RSVP pacing, transfer
deadlines, library check coverage, release-version comparison, and cover
thumbnail code established the following engineering decisions:

- **Adopted into pre-1.0 engineering waves (Waves 1 to 8, implemented in source; no schema break):**
  - **MP3 unindexed trailing regions and sequential resynchronization:** a
    damaged block longer than the 64 KiB resync window previously caused the
    remaining frames to be classified as a trailing region (note only). Only
    short or known-tag post-audio regions belong in trailing notes; larger
    unindexed tails must warn for review, and extending resynchronization past
    64 KiB with a three-header same-stream confirmation keeps false-lock
    probability around 1.3e-15 per position while recovering interior damage.
  - **MPEG Layer I and II filterbank preroll:** all three MPEG audio layers
    share the 512-sample polyphase synthesis filterbank, so Layer I requires
    2 preroll frames (384 samples/frame) and Layer II requires 1 preroll frame
    (1,152 samples/frame) rather than 0, exact up to decoder dither (+/-1 LSB).
  - **MP4 packet cursor checkpoints:** periodic in-memory checkpoints (every
    4,096 packets) bound random-access cursor placement in `mp4-audio/2`
    instead of walking from packet 0.
  - **Multilingual passage search and covering excerpts:** normalizing query
    and text to NFC with an original-byte offset map, keeping Unicode combining
    marks (`M`) word-internal, requiring UAX #29 extended grapheme cluster
    boundaries, applying whole-word boundaries only between spaced-script runes
    (so Han, Hiragana, Katakana, Thai, Lao, Khmer, and Myanmar queries do not
    require whole clauses), and selecting the minimal covering window for
    multi-term excerpts while preserving deterministic holding/unit pagination
    order.
  - **Tokenized, accent-folded local Gutenberg catalog search:** splitting the
    query into case-folded, diacritic-folded tokens with AND matching across
    title, author, subjects, and bookshelves and deterministic field-weighted
    ranking (tie-broken by book number), keeping single-pass streaming without
    a sidecar index file.
  - **Reader pacing, deadlines, strict SemVer, and linear-light thumbnails:**
    suppressing false sentence pauses after common honorific abbreviations,
    adding character-based dwell for unspaced scripts, budgeting transfer
    deadlines from declared size when known and within the format cap,
    aligning `release.Compare` with strict SemVer 2.0.0 validation (no leading
    zeros or empty prerelease identifiers), and box-filtering cover thumbnails
    in linear light with rounding.
  - **Read-only library check coverage past 64 GiB:** `library check` remains
    strictly read-only (decision 0024) and does not record verification
    timestamps into the library journal. Covering libraries larger than the
    64 GiB per-run byte budget therefore uses a stateless read-only
    continuation offset/cursor rather than mutating the journal.

- **Documented limits and deferred proposals (not adopted without separate
  measurement and decisions):**
  - **Duration equivalents of frame/packet caps and PCM ceilings:** `maxFrames`
    (2,000,000 MP3 frames, about 14.5 hours at 44.1 kHz, binding before 256 MiB
    below 41.1 kbps), `maxSamples` (8,000,000 MP4 packets, about 51.6 hours at
    44.1 kHz or 47.4 hours at 48 kHz AAC-LC, binding before 2 GiB below
    92.5 kbps), and `mp4-pcm/1` full sequential decoding (O(file) work per
    read, bounded at 8 GiB PCM or about 27.0 hours at 44.1 kHz / 24.9 hours at
    48 kHz) are documented directly in [CONTENT-ACCESS.md](CONTENT-ACCESS.md).
  - **AAC preroll and Merkle-committed local PCM decoding:** deferred. Local
    FFmpeg measurements on 6 s pink noise at 44.1 kHz / 64 kbps (260 packets,
    comparing 10,240 PCM samples starting at packet 100) showed that without
    perceptual noise substitution (`-aac_pns 0`), `preroll=0` differed on 1,019
    samples (`max_abs_diff=20023`) while `preroll=1, 2, 3` were bit-exact (`0`
    differences). With PNS enabled (`-aac_pns 1`, FFmpeg default),
    `preroll=0..3` differed across 10,237..10,239 of 10,240 samples
    (`max_abs_diff=6596..8457`) because PNS advances a stream-global PRNG from
    frame 0. This empirically confirms decision 0086's sequential whole-stream
    decode requirement and shows why mid-stream local decodes cannot match
    whole-file PCM hashes on PNS-bearing AAC streams. Separately, 434,275 bytes
    of stripped 128 kbps LAME MP3 main-data payloads produced 0 false sync locks
    under `audio.Probe`.
  - **Chunked source Merkle digests at import:** deferred because they change
    persisted import/check contracts.
  - **Reed-Solomon parity files:** deferred; PAR2 verification and optional
    repair remain the planned standards-based path on the roadmap.

## URL handoff, ACSM XML parsing, and PAR2 verification boundaries (2026-12-21)

Security and correctness review before the `0.4.0` release identified five
concrete edge boundaries resolved in Wave 32:

- **Non-canonical URL host and RFC 6890 IP filtering (`internal/launch`):**
  `netip.ParseAddr` alone rejects canonical loopback, private, link-local,
  multicast, and unspecified addresses, while host validation must also block
  WHATWG non-canonical IPv4 literals (`2130706433`, `0x7f000001`, `0177.0.0.1`,
  `127.1`), non-global RFC 6890 ranges (`0.0.0.0/8`, `100.64.0.0/10` CGNAT,
  `192.0.0.0/24`, `192.0.2.0/24`, `198.18.0.0/15`, `198.51.100.0/24`,
  `203.0.113.0/24`, `240.0.0.0/4`, `100::/64`, `2001:db8::/32`, `64:ff9b::/96`,
  `64:ff9b:1::/48`), IPv6 zone IDs (`%`), zero/out-of-range ports, opaque URIs,
  single-label hosts, and internal-only suffixes (`.localhost`, `.local`,
  `.localdomain`, `.internal`, `.home.arpa`). Verified by unit cases and
  `FuzzValidateHTTPSURL`.
- **Symlinked-library containment and Unicode Bidi hygiene (`internal/library`):**
  User-owned `reading-list.json` and `reading-notes` paths must be checked
  against both lexical and canonical symlink-resolved `.nemalo/`, `assets/`,
  and `cleanup/` roots so symlinked library roots cannot bypass outside-library
  confinement. Single-line metadata fields reject C0/C1/DEL control runes and
  Unicode `Cf` bidi format overrides; multi-line note/quote fields preserve
  line breaks/tabs while blocking ANSI escapes and `Cf` runes without leaking
  private text into errors; `parseNotesExportBytes` enforces unique JSON keys
  and nesting depth `<= 16` directly as well as via file I/O.
- **Namespace-aware XML ACSM detection and UTF-16 BOM collision (`internal/assessment`):**
  Substring checks for `<fulfillmentToken` and `http://ns.adobe.com/adept` can
  misclassify decoys inside XML comments or element text, while raw MPEG
  frame-sync detection (`0xFF` + `0xE0` mask) collides with a UTF-16 LE BOM
  (`\xFF\xFE`) on UTF-16 Adobe `.acsm` files lacking `ID3`. Bounded
  `encoding/xml.NewDecoder` (`<= 16 KiB`, `Strict = true`, empty `Entity`,
  UTF-8/UTF-16 LE/BE BOM decoding, `<= 32` header tokens) verifies the root
  element local name `fulfillmentToken` and exact namespace
  `http://ns.adobe.com/adept` (`FuzzDetectACSM`).
- **PAR2 slice-verification soundness (`internal/inventory`):** Skipping IFSC
  slice hashes or observing conflicting IFSC packets cannot claim `verified`
  and instead marks `not_verified` with `incomplete = true`; `safePAR2DeclaredFilename`
  rejects C1 controls, Unicode `Cf`, trailing dots/spaces, and Windows reserved
  device names (`FuzzSafePAR2DeclaredFilenameAndIFSC`).
- **Cross-surface parity (`internal/mcpserver`, `internal/rpc`):** Exposed
  read-only scoped `reading_list_status` and `notes_list`, enabled `librivox`
  and `europepmc` in `catalog_search`, and exposed `reading_list.*` and
  `notes.*` over stdio `nemalo-rpc/1` without browser auto-launch or unpinned
  writes.

## Accessibility 1.1, PDF XMP citations, KOReader JSON notes, and journal compaction (2026-12-22)

Primary-specification and format checks ahead of `0.4.0` established four
bounded designs implemented in Waves 39 through 41:

- **W3C EPUB Accessibility 1.1 package declarations (`internal/assessment`, `internal/app`):**
  The [EPUB Accessibility 1.1](https://www.w3.org/TR/epub-a11y-11/) and
  Schema.org accessibility vocabularies record package-level conformance and
  discovery declarations inside OPF `<metadata>` via
  `<meta property="dcterms:conformsTo">` (plus `<link rel="dcterms:conformsTo" href="...">`),
  `schema:accessMode`, `schema:accessModeSufficient`,
  `schema:accessibilityFeature`, `schema:accessibilityHazard`,
  `schema:accessibilitySummary`, and `a11y:certifiedBy`. Opt-in
  `library citation --package` (`include_package: true`) now parses and exposes
  these declared fields under `accessibility` as untrusted publisher assertions
  within strict element, length, UTF-8, and Unicode control/BiDi budgets without
  certifying conformance ([decision 0135](decisions/0135-epub-accessibility-and-pdf-package-citations.md)).
- **PDF 2.0 XMP Dublin Core vs deprecated `/Info` (`internal/pdftext`, `internal/app`):**
  ISO 32000-2 (PDF 2.0) deprecates trailer `/Info` descriptive keys in favor of
  catalog `/Metadata` XMP streams using Dublin Core (`http://purl.org/dc/elements/1.1/`).
  Verified PDF holdings (`package_status: "verified_pdf_package"`) now extract
  bounded catalog XMP `dc:creator`, `dc:publisher`, and `dc:date` plus trailer
  `/Info` `/Author` only; file timestamps (`/CreationDate`, `/ModDate`,
  `xmp:CreateDate`, `xmp:ModifyDate`) remain unprojected, and disagreements
  between XMP `dc:creator` and `/Info` `/Author` stay explicitly `ambiguous` in
  the sidecar (`decision 0135`).
- **KOReader JSON highlight exports (`internal/library/notes.go`):**
  KOReader JSON exports appear both as single-book objects (`entries[]`) and
  single-item `documents[]` wrappers carrying local e-reader paths (`file`) and
  MD5 hashes (`md5sum`). `notes import` normalizes entries into `koreader_json`
  (`highlight`, `note`, `bookmark`), refuses multi-book files cleanly, strips or
  ignores local device paths/hashes, and keeps linking restricted to
  corroborated `ISBN`/`DOI` identifiers
  ([decision 0136](decisions/0136-koreader-notes-and-tui-lists.md)).
- **Journal schema v2 compaction and SHA-256 parse cache (`internal/library/compact.go`, `holdings.go`):**
  Combining preview-first `library compact` (atomic `holdings.jsonl`
  deduplication plus `operations.jsonl` `checkpoint` and v2 `compact_intent`
  recovery) with upgrading `journal.jsonl` to `schema_version: 2` ensures
  schema-1-only executables fail immediately at `journal.jsonl` line 1 rather
  than silently hitting old 4 MiB / 8 MiB file caps, while a bounded
  SHA-256-verified LRU parse cache speeds warm 50,000-holding lookups to
  millisecond latency ([decision 0134](decisions/0134-journal-compaction-and-v2-capacity.md)).

## Evidence still required

No competitor runtime comparison, complete third-party security audit, Go
benchmark suite, or broad non-Claude MCP host matrix has been performed. Current
verification results, hosted CI runs, CodeQL, installed-tool checks, fuzz runs,
desktop shell suites, and release attestations are recorded in
[VALIDATION.md](VALIDATION.md). Native CI configuration covers Linux, macOS, and
Windows; actual run results are separate evidence.
