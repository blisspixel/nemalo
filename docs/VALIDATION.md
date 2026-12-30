# Real-resource validation collection

The [foundations manifest](../collections/foundations.json) selects 100 resources:
80 EPUB editions, 10 LibriVox recordings, and 10 versioned arXiv papers. It covers
13 languages. The recordings contain 118 exposed tracks, not 10 sample chapters.
Books and their audio versions remain distinct resources, linked by their sources.

The collection supports broad study of literature, perspective, inquiry, ethics,
freedom, society, mathematics, science, and listening. It is an editorial starting
point, not a universal curriculum, a consciousness test, or an endorsement of each
author's claims. English and European traditions remain overrepresented. Historical
prejudice and obsolete science need context; prominence is not evidence of truth.
Each selection records its rationale, language, source identity, and rights caveat.
The [Gutenberg catalog subset](../collections/gutenberg-catalog.csv) records the
selected IDs and catalog types from the official weekly CSV, retrieved 2026-10-08.
Its line endings and dash typography are normalized. An offline test requires all
80 ebook selections to be cataloged `Text`: an audio catalog page can itself have
an EPUB wrapper, so file extension and container validity are insufficient evidence
that the selected resource is a full text edition.

## Native workflow review on 2026-10-24

The Linux review used a clean binary of commit `3a6c793` (SHA-256
`f95b9abb8310794dac6f2076fe7cd0d8bd67d1d7b4c8ab5a4865643bae61af09`),
owned synthetic fixtures outside the checkout, explicit roots and bounded CLI
commands. Full local JSON responses, argument arrays and receipts stay beside
the fixtures. These observations establish the selected workflows on this host,
not every format, platform, accessibility configuration or release.

| Workflow | Observed outcome |
| --- | --- |
| Library lifecycle, 40 actual CLI calls | Initialization/status, import preview/apply, installed ClamAV rescan preview/apply, list, audit, whole-library check, export, cleanup preview/apply, raw restore and fresh purge passed. An unscanned PDF stayed in review and made audit return nonzero. Integrity health and checked status remained separate. |
| Source preservation and refusals | Read-only calls preserved library modes and bytes. Original EPUB/PDF sources stayed unchanged. Restore reproduced the owned source tree. An unsupported neighbor stayed through cleanup and purge. Disabled bookmark save failed without changing state. |
| Content and explicit bookmarks | EPUB text, declared contents/page lists, exact quotation lookup and its cursor, original markup, structured text, PDF text, evidence and citation export returned results. Bookmark enable/save/note/resume/export/delete/import/disable passed. These explicit actions were separate from ordinary reading. |
| Installed archive reader | 7-Zip 26.04 created and ingested an owned single-book 7z archive. Extraction and ClamAV assessment returned a checked EPUB while preserving the original archive hash. This does not replace the separate nested-volume and recovery matrix. |
| Audio, 18 commands including fixture generation and reference decoding | Installed FFmpeg/FFprobe checked synthetic MP3/M4B files; MP3 frame ranges, MP4 units and original packets returned. Opt-in PCM matched an independent full sequential FFmpeg reference over all 88,200 mono samples at 44,100 Hz. Returned and continued samples matched their exact intervals. A WAV was saved explicitly; audible playback was not exercised. |
| MCP, two actual stdio processes and 12 calls | Scope violations and unavailable write tools were refused. Decoder tools appeared only with the independent opt-in; ordinary content tools still refused decoding. The native decoded resource matched CLI data. Library modes and bytes stayed unchanged. |
| Verified-copy handoff | Two actual `library open --app` launches passed an owned Go probe a read-only copy with the exact holding hash, reused that verified copy and preserved library modes and bytes. This validates launch arguments and copy behavior, not graphical reader operation or consumption. |
| Inventory, catalogs and collections, 11 CLI calls | Default/hash/PAR2-requested inventories, an outside-root snapshot, snapshot audit/list and managed relationships passed on owned fixtures. A one-item collection resolved the exact acquired selection as held; diff, acquisition preview and apply skipped a new transfer. Preview left missing intake missing, and source/library modes and hashes stayed unchanged. No protected-file verification or repair was inferred from the PAR2 request. |
| Bounded discovery checks | One-result Open Library and Archive searches passed. Gutenberg search and row evaluation used the local catalog subset. Explicit `arxiv:1706.03762v7` evaluation passed. These metadata checks did not acquire bodies or establish rights, completeness or checked publication. |
| Selected live acquisition, seven CLI calls | Explicit `gutenberg:1342`, file `1342.epub.noimages`, was evaluated and acquired from `gutenberg.pglaf.org` only. The transfer and installed scan completed as untrusted intake. Preview/apply imported its bound scan as checked; a source-bound evidence read and whole-library check passed. The original intake hash stayed unchanged. This selected result does not establish every provider, interruption/resume path or semantic completeness. |

Doctor found installed ClamAV with signatures updated on 2026-10-23, 7-Zip,
FFmpeg and FFprobe. EpubCheck was unavailable; no EpubCheck validation is claimed.
Defender was unavailable on Linux. The scanner reported no detections for the
selected synthetic EPUB, which is coverage evidence rather than a safety guarantee.
A separate positive check of the harmless standard
[EICAR fixture](https://www.eicar.org/download-anti-malware-testfile/) returned
scanner findings and an unsuccessful CLI result, preserving its exact 68 bytes.
The fixture was never executed; no remediation, quarantine or scanner allowlist
change was requested. This checks detection reporting, not detection of every threat.
Installed FFplay n9.0.2 also accepted the returned mono 44,100 Hz WAV through
SDL dummy audio/video backends, using documented
[headless and exit controls](https://ffmpeg.org/ffplay.html) and the
[audio-driver selection](https://wiki.libsdl.org/SDL2/SDL_HINT_AUDIODRIVER).
It exited successfully and left the WAV hash unchanged. This checks a player
accepting the range; physical audio hardware and audible playback remain untested.
Four additional CLI checks at `78efce2` exercised missing-tool behavior.
The actual absent EPUBCheck, and scanner/decoder hidden only from each child
process's PATH, returned explicit unavailable errors. Missing decoding returned
no resource or continuation. With 7-Zip hidden the folder inventory completed,
but its archive was explicitly `not_imported`, with zero imported/checked items
and a preserved-source explanation. Inventory completion is not archive coverage.
Fixture modes and hashes stayed unchanged; installed tools and global settings
were not changed.
Native Windows/macOS tool installations, actual graphical reader/player interaction,
assistive-technology compatibility, power-loss recovery and all provider/download
combinations were not exercised by this review. Existing offline tests retain
their injected scanners/providers and adversarial recovery fixtures.

Candidate reader checks in an actual Linux tmux 3.8 terminal reproduced and
repaired hidden advancement behind help and loss of the exact word after viewing
page context. Both fixes passed focused native-cgo race tests. The terminal check
held byte 11 through help and returned to the same paused word after pages, with
disabled bookmarks and stored bytes unchanged. Exact committed hosted acceptance
remains separate. See the [reader comparison and next gaps](READER-REVIEW.md).

The next contents increment passed focused native-cgo race tests and actual
Linux tmux 3.8 interaction on synthetic EPUB/PDF holdings. The CLI reader chose
a physical PDF page, selected NAV and NCX entries independently, refused an
unresolved anchor, returned to the unchanged passage and exited on q. A selected
entry did not include the following entry's text. Complete library modes and
bytes, including disabled bookmarks, stayed unchanged. Full local canonical
verification then passed at 87.1% aggregate coverage with no reported dependency
vulnerabilities, followed by full native-cgo race, Windows cross-vet and documentation
checks. Exact committed native and hosted acceptance remain separate gates.

The contents increment subsequently passed exact committed native checks and
hosted acceptance at `b40b0d1`: [all six CI jobs](https://github.com/blisspixel/nemalo/actions/runs/40050021868)
and [Go/Actions CodeQL](https://github.com/blisspixel/nemalo/actions/runs/40050021573).
The successful Windows log matched all 32 required native boundary case identities,
with no skips or failures and the actual sharing-violation branch observed.
Its library covered/race suites took 591.023/587.120 seconds, close to the unchanged
600-second package deadline. This pass establishes that run, not a broad performance
margin or a release. No case, assertion, instrumentation, worker or deadline was reduced.

A later exact-search candidate passed focused native-cgo race tests and actual
Linux terminal interaction over the same owned synthetic holdings. It found text
outside the active declared-entry boundary, opened the exact returned match,
kept a cancelled query at its original passage, treated q as query text, and
preserved a pasted Unicode format character while displaying its escape.
Multiline paste was explicitly refused. Library modes and bytes, including disabled
bookmarks, stayed unchanged. Full canonical verification then passed at 87.1%
aggregate coverage with no reported dependency vulnerabilities, followed by full
native-cgo race tests, Windows cross-vet and documentation checks. Exact committed
native and hosted acceptance of that search increment remain separate gates.

Exact search subsequently passed clean committed native terminal checks and
first-attempt [all-six CI](https://github.com/blisspixel/nemalo/actions/runs/40054015318)
and [Go/Actions CodeQL](https://github.com/blisspixel/nemalo/actions/runs/40054014812)
at `ec0f64b`. The Windows log matched all 32 boundary identities, with no skips or
failures and the actual sharing-violation branch observed. Its library covered/race
suites took 489.448/523.698 seconds; the deadline stayed 600 seconds. Ten existing
fuzz targets also passed 20-second, two-worker runs totaling 5,772,663 executions,
covering cursor decoding, EPUB navigation/plain/structured extraction, PDF parsing,
MP3/MP4 indexes, ZIP cleanup accounting and standalone RAR4/RAR5 accounting.
The [exact receipt](https://github.com/blisspixel/nemalo/commit/ec0f64b8363c561b8b503435ea05c406e6cea0f2#commitcomment-206425547)
separates this bounded evidence from universal conformance or release.

A later collection-interface candidate passed actual Linux tmux interaction over
an owned library with disabled bookmarks. It browsed offline status and selected
details, showed the full revision hash, scrolled acquisition review, cancelled
without creating intake, and refused apply after the collection bytes changed.
A fresh deliberate confirmation acquired only `gutenberg:1342`,
`1342.epub.noimages`, through the established `gutenberg.pglaf.org` service.
The 561,102-byte result had SHA-256
`e59e587472723023b21bf380b8327858e7540b25e57affa3a68935b291e370dc`, with the
installed scanner reporting no detections. It remained untrusted intake and was
not implicitly imported. A later preview showed awaiting ingest, preserving all
packet modes and bytes. Revision comparison, a 40-column frame, restored drafts,
Alt+0 and actual Ctrl+C exit passed. Library modes and bytes, disabled bookmarks
and missing isolated configuration/state/cache folders stayed unchanged.
This candidate evidence is separate from full canonical checks and exact clean
committed native/hosted acceptance. No new provider contract, rights conclusion,
semantic completeness or release is inferred.

The collection source then passed full canonical verification at 87.4% aggregate
coverage, pinned static analysis and govulncheck with no reported vulnerabilities,
full native-cgo repository race tests, Windows cross-vet and documentation checks.
Self-review first reproduced a collision between distinct raw non-UTF-8 intake
paths in JSON-based preview intent; lossless path-byte binding fixed it with an
application regression. Exact clean committed native and hosted acceptance remain
separate from these candidate checks.

The first clean committed collection candidate later exposed a native rendering
failure during rapid narrow/wide mode changes, so it was not accepted for
publication. A passive probe reproduced it immediately without acquisition or
scanning. Terminal-stream analysis identified an old 24-row scrolling region
before a 36-row repaint; clearing alone did not repair it. Resetting the physical
region before repaint passed 20 rapid cycles. Model geometry tests preserve frame
bounds for several message orders. The [research record](RESEARCH.md#native-terminal-resize-and-scrolling-regions)
separates this native finding from general terminal support. This repair needs its
own complete final local, clean committed native and hosted checks.

The corrected source passed canonical verification again at 87.4% aggregate
coverage, with no reported dependency vulnerabilities, full native-cgo repository
race, Windows cross-vet and documentation checks. Exact committed native and
hosted acceptance remain the next gates.

Commit `6c05115` then passed [all six hosted CI jobs](https://github.com/blisspixel/nemalo/actions/runs/40059525502)
and [Go/Actions CodeQL](https://github.com/blisspixel/nemalo/actions/runs/40059525422).
All 32 Windows boundary cases passed without skips or failures, with the actual
sharing-violation branch observed. Windows library covered/race suites took
383.892/400.211 seconds; bounds and production durability were unchanged.
An additional adversarial input check subsequently found that a text commit
spelling `enter` could be mistaken for confirmation. Synthetic cases reproduced
it across collection, file/recording acquisition and library write reviews. An
enhanced keyboard-protocol event also reproduced unintended intake creation in
an owned native fixture before physical Enter. Review handlers now match physical
keystrokes through the pinned library API, preserving ordinary key controls.
This correction has its own final-source verification gate; the earlier hosted
pass does not establish it.

The confirmation correction then passed the complete verifier again at 87.4%
aggregate coverage, no reported dependency vulnerabilities, full native-cgo race,
Windows cross-vet and documentation checks. The native associated-text event now
preserved missing intake and the active review; a later physical Enter performed
the same selected acquisition and installed scan. Source acceptance still requires
its own clean committed native and hosted checks.

### Accepted collections and expanded Linux review

The collection, resize and physical-confirmation increment was subsequently
accepted at `8d7d356`: [all six CI jobs](https://github.com/blisspixel/nemalo/actions/runs/40061329811)
and [Go/Actions CodeQL](https://github.com/blisspixel/nemalo/actions/runs/40061329271)
passed on their first attempts. All 32 Windows boundary identities passed without
skips or failures, including the actual sharing-violation branch. The
[read-back verification receipt](https://github.com/blisspixel/nemalo/commit/8d7d3561aaaf1036cbee820b0fc0a43198b5d73c#commitcomment-206433228)
records exact native terminal checks, selected acquisition and source preservation.
Windows library covered/race durations were 592.904/572.579 seconds against the
unchanged 600-second package deadline. The earlier 383.892/400.211-second run
shows substantial variance; the pass does not establish a comfortable performance
margin. No case, assertion, instrumentation, worker, deadline or production
durability was reduced.

A fresh expanded review on the same date used the exact clean `8d7d356` binary
(SHA-256 `a3a73f1d91023223e636db04dc9818bd7040cef0020b6c6228120617f77269ca`),
with new synthetic fixture roots outside the checkout and isolated configuration,
state and cache. It performed 70 CLI invocations, three additional FFmpeg fixture
and reference commands, two MCP server processes and 12 real MCP calls:

| Feature family | Fresh observation |
| --- | --- |
| Library/content/bookmark lifecycle, 40 CLI calls | Import preview/apply, installed rescan, source-bound EPUB/PDF reads, navigation, exact finding, citation, explicit bookmark lifecycle, export, cleanup, raw restore, fresh purge and installed 7z ingest passed. Unsupported neighbors and all original sources stayed preserved. An unscanned PDF remained in review. |
| Audio, 15 CLI calls plus three FFmpeg commands | MP3 frames, MP4 units/original packets and explicit decoded ranges passed. Full PCM and selected/continued samples matched a separate sequential FFmpeg reference: 88,200 mono samples at 44,100 Hz. Ordinary calls required explicit decode permission and source bytes stayed unchanged. |
| Two actual stdio MCP sessions, 12 calls | Default and separately enabled decode tool sets, scope denials, absent write/network/bookmark tools and exact CLI/MCP PCM equality passed. Library modes and bytes stayed unchanged. |
| Missing tools, four CLI calls | Actual missing EPUBCheck and isolated child-PATH scanner, decoder and archive-reader refusals remained explicit, without derived payloads, continuations or changed fixture bytes/modes. No global environment or installation changed. |
| Verified-copy handoff, two CLI launches | A controlled Go child observed exact read-only bytes outside the managed store; repeat handoff reused the copy. Library modes and bytes stayed unchanged. This establishes process handoff, not graphical rendering or consumption. |
| Evidence, citations and detections, nine CLI calls | Exact bounded replay matched its original response; changed selection and malformed token returned no payload or continuation. Citation and evidence metadata digests agreed. Installed ClamAV detected a locally generated harmless EICAR marker both directly and embedded in a valid EPUB. Import preserved the EPUB source and held it only in review with `scan_findings`; integrity checking reported zero checked assets. Acquisition quarantine was not exercised by this probe. |
| Actual Linux terminal reader | Contents and physical PDF page choice, NAV/NCX boundaries, exact whole-book finding, Unicode input, paste refusal, help/pause, word/page context, resizing, disabled bookmarks and actual exit passed. Modes and stored bytes stayed unchanged. |
| Recovery under native cgo race instrumentation | Actual child-process termination released the writer lock and initialization resumed. Import crash recovery and every selected cleanup/purge interruption passed, with 15 passing root/subtest observations. These are synthetic filesystem/process tests, separate from CLI workflow counts or a power-loss test. |

Installed tools were ClamAV 1.5.4 with local daily signatures 28162, 7-Zip 26.04,
FFmpeg/FFprobe n9.0.2 and tmux 3.8. The plain EICAR text remained an unsupported
assessment format while its antivirus result separately reported `findings`.
Full canonical verification, native-cgo repository race and Windows cross-vet
passed again. This review made no live provider requests and is not a new security
audit. Native macOS/Windows installed-tool workflows, graphical readers, audible
playback, assistive technologies, power-loss recovery, every hostile format and
all provider/download combinations remain outside this fresh Linux observation.

### Terminal citation and evidence

Stage 5's adapter is implemented under
[decision 0090](decisions/0090-terminal-cited-evidence.md). Synthetic native-cgo
race checks cover EPUB, PDF, declared entries and MP3 ranges, exact replay,
malformed/changed references, torn metadata, snapshot refusal, citation without
stored content, units/failed-read/scope refusals, cancellation and late replies.
Complete library modes and bytes, including disabled bookmarks, stay unchanged;
an injected scanner and decoder fail the test if invoked. MP4 stays units-only.
Shared presentation retains the complete portable sidecar and inert untrusted
text, with the actual quotation before the long token and metadata.

Actual Linux tmux 3.8 interaction passed F2 citation and its sidecar, F4 evidence,
physical F3 replay, inert associated-text controls, rapid 40/80/116-column
resizing, return to the unchanged excerpt, exact continuation from bytes 4096 to
8192, cancellation/close and actual Ctrl+C exit. It made no network or scanner
request and preserved owned source/library bytes and modes. The broader existing
terminal reader probe also passed on that candidate binary. Two new application
view captures use a public-domain validation copy, with no private paths.

Canonical verification passed at 87.5% aggregate coverage with no reported
dependency vulnerabilities, followed by full native-cgo repository race,
Windows cross-vet and local link/anchor checks. Exact clean committed native
and hosted acceptance are separate from these candidate observations, native
macOS/Windows installed-tool workflows and the broader host/accessibility matrix.

### Native executable lifecycle acceptance

The Go harness in [decision 0091](decisions/0091-native-executable-lifecycle-acceptance.md)
adds 39 cases against an explicitly selected clean cgo-free executable. It checks
native target/build identity and a verified private executable copy, creates only
fresh outside-checkout fixtures, bounds command time and output, and retains a
versioned receipt, fixture hashes and diagnostics. Existing output and checkout
aliases are refused. Module-root discovery also protects invocation from a source
subdirectory. A directory capability is kept separate from the public path used
by child processes, with a workspace identity check before each launch.

The candidate harness passed all 39 real CLI commands on Linux against a clean
`3220d7f` baseline binary: import preview and changed-plan refusal, idempotence,
text/navigation/evidence/replay/citation, explicit and disabled bookmarks,
verified export, ordinary ZIP ingest, integrity, cleanup preview and changed-plan
refusal, conflict-preserving raw restore, fresh purge and wrong-plan refusal.
Restore reported purged copies instead of reconstructing them. Both holdings
stayed unscanned and in review; integrity verified their bytes without claiming
checked publication. Original intake, uncertain neighbors and disabled bookmarks
remained intact. External tool discovery was disabled, and a requested scan
reported unavailable. No simulated scanner was used by the executable harness.

Offline tests drive the same scenario through real CLI/application services with
injected external adapters and verify failure stops later commands and mutation.
Other tests cover build identity, workspace aliases, malformed envelopes, fresh
result decoding, output limits, cancellation and retained failure reports. The
focused native-cgo race checks and Windows cross-vet passed. Full canonical
verification then passed with 87.3% aggregate coverage and no reported dependency
vulnerabilities, followed by native repository race, Windows cross-vet, local
links/anchors and whitespace checks. Actual execution of the new step on all three
native hosted OSes and exact committed acceptance remain separate gates. Existing recovery/boundary
tests, actual installed-tool evidence, host/plugin calls, interactive terminals
and release installation are not replaced by this harness.

The first hosted execution at `74ab937` passed the new 39 cases on Linux and
macOS, but Windows's missing-scanner case returned success rather than the
required refusal. Windows canonical verification, race, smoke and all 32 boundary
cases passed. This is a failed whole-wave gate, not native lifecycle acceptance.
The [isolation correction](decisions/0091-native-executable-lifecycle-acceptance.md#hosted-isolation-correction)
keeps every case and assertion and requires separate final verification.
Its final local canonical verifier passed with 87.3% aggregate coverage and no
reported dependency vulnerabilities, followed by full native-cgo race, Windows
cross-vet and link/anchor checks. The candidate harness also passed all 39 actual
commands against the clean `74ab937` Linux executable. A new committed executable
and the complete exact hosted gate remain separate from those observations.

The exact clean `74ab937` Linux binary also passed a new machine review in fresh
synthetic roots: 70 CLI calls, three FFmpeg fixture/reference commands, two stdio
servers with 12 MCP calls and two actual tmux terminal probes. Networking was
disabled and only owned output writable. Installed ClamAV 1.5.4, signatures 28162,
7-Zip 26.04 and FFmpeg/FFprobe n9.0.2 exercised rescan, archive intake, all 88,200
reference samples, exact returned/continued intervals, evidence replay, missing
tools and verified-copy handoff. Harmless direct/embedded EICAR detections stayed
findings; the detected EPUB remained in review with zero checked assets and an
unchanged source. Reader help and page/word return preserved unit 0, byte 11;
citation/evidence controls, resize, continuation, actual exit and unchanged stored
bytes/disabled bookmarks passed under tmux 3.8. These local observations do not
substitute for the failed Windows gate, installed tools on other platforms,
graphical readers, audible playback, assistive technologies or real host calls.

### Native terminal acceptance

The optional `--terminal` extension to the executable harness is implemented
under [decision 0092](decisions/0092-native-terminal-acceptance.md). It retains
the original 39 CLI cases and adds three separate PDF setup commands and 49
current-screen observations across EPUB, PDF and TUI sessions. Real native
transport tests cover terminal handles, query responses, resize, normal and
unsuccessful exit, cancellation, worker joins and exhausted input/output limits.
The oracle reads current cells rather than historical terminal output.

The first Linux probe against the accepted `d6ab8d8` executable passed all 39
CLI cases, PDF setup and the first 13 EPUB terminal cases, then exposed clipped
source coordinates at 40 columns in speedreader mode. A regression test failed
before the presentation fix: narrow word mode now reserves a separate row for
pacing status, leaving exact source coordinates and notices visible. Focused
native-cgo race tests passed after that correction. Exact committed terminal
execution and the complete local and hosted gate remain required; this candidate
does not establish macOS/Windows terminal acceptance or a release.

The exact clean `97ab04a` Linux executable then exposed a harness defect, not an
application defect: the TUI reference probe pressed Tab, which changes modes,
where Ctrl+N changes the field. The corrected harness passed all 39 CLI cases,
three PDF setup commands and 49 terminal observations against that executable.
At `6f17380`, full canonical verification (including the enforced coverage floor,
pinned Staticcheck and govulncheck with no reported vulnerabilities) and full
native-cgo race passed locally. Hosted
[CI 40099532896](https://github.com/blisspixel/nemalo/actions/runs/40099532896)
passed all six jobs. Each native job ran the 39 cases and all 49 terminal frames,
through `unix-pty` on Linux and macOS and `windows-conpty` on Windows, with no
failed or skipped test; the Windows job also passed all 32 boundary tests. The
PTY/ConPTY and emulator modules are absent from the `nemalo` executable's build
metadata. This accepts the fixed terminal profile on the three hosted OSes. It is
not graphical terminal, assistive technology, real host/plugin or release
acceptance.

### Claude Code host acceptance

On 2026-10-24, Claude Code 2.1.310 on Linux ran the `plugins/nemalo/` package
against a clean `1ee0051` executable (SHA-256
`01dd1806579f42358a259ced5830ce446ef1c32d4bffb3e6186bc28b0a708bcd`) and a fresh
synthetic library from the native harness, whose 39 cases passed. The child PATH
put that executable first and excluded an older installed release. Each session
had every built-in host tool disabled and allowed only the plugin's MCP tools.

- The host's `claude plugin validate` passed for the plugin and marketplace, with
  advisory notes only (no icon, no README install line).
- With `--plugin-dir` alone in print mode, the plugin loaded at version
  `0.1.0-alpha.17` but its server did not start, and the debug log gave no reason:
  the required `scope` option was unset. Supplying `pluginConfigs` for
  `nemalo@inline` through `--settings` started `plugin:nemalo:nemalo` and loaded
  the shared skill. That route works but is not documented by the host.
- The host exposed exactly the 19 default read-only tools. Import, rescan and job
  tools (`--allow-write`), catalog and acquisition tools (`--allow-network`) and
  decode tools (`--allow-decode`) were absent.
- Two identical sessions made six actual calls each: capabilities reported
  `0.1.0-alpha.17`; status, list and `content_read` returned the fixture holding
  and a bounded `epub-text/2` range with a continuation; `file_check` on an
  unscoped fixture folder and on `/etc/hostname` returned tool errors stating the
  path is not inside the configured scopes. Results were read from the recorded
  tool payloads, not the model's summary.
- A complete before/after listing of fixture modes, sizes and hashes was
  unchanged. A first session showed host MCP logs inside the fixture because
  `XDG_CACHE_HOME` pointed there; the repeated session kept host cache outside.
- In an isolated `CLAUDE_CONFIG_DIR`, the documented
  `claude plugin marketplace add blisspixel/nemalo` cloned `1ee0051`, and
  `claude plugin install nemalo@nemalo --config scope=...` installed version
  `0.1.0-alpha.17`, stored the folder under `pluginConfigs` and produced files
  identical to the repository package apart from a host marker. The user's own
  host configuration was not changed.

This is one host on one OS with a synthetic library. The Agent Plugins package,
other hosts, macOS, and interactive install prompts remain unverified.

On 2026-12-03, Claude Code 2.1.334 on Windows loaded `plugins/nemalo/` from
this checkout against a local windows/amd64 build of `008188c`, SHA-256
`3f262d71b323ee164e5abb3587ea378ae2db6322656e8732fa7bed9d80dab137`.
`nemalo version` printed `nemalo 0.1.0-alpha.29 (008188c9f978)`. The child
PATH put that executable first. The session used an isolated
`CLAUDE_CONFIG_DIR` and did not change the user's host configuration. `claude plugin validate` passed for the plugin and the
marketplace, with the same advisory notes (no icon, no README install line).
`--plugin-dir` loaded the shared skill. Settings that placed the library
folder directly under `pluginConfigs` `nemalo@inline` left the scope unset,
and the server did not start. Nesting that folder at
`nemalo@inline.options.scope` started `plugin:nemalo:nemalo` in 102 ms. The
server identified itself as nemalo `0.1.0-alpha.29` and negotiated protocol
`2026-07-28`. The session then stopped with `authentication_error` HTTP 401
before any tool call, so the tool list, a holding read, and an out-of-scope
refusal were not observed. The synthetic library's file hashes were
unchanged. The Windows host stays open.

On 2026-12-08, Claude Code 2.1.337 on Windows amd64 exercised `plugins/nemalo/`
against the published `nemalo 0.1.0` (`08367985956c`) Windows amd64 executable
(SHA-256 `a63f84a4482302078e64a46a9609d78a4554312cbd3a86a048309f9e2751d956`)
and a fresh synthetic library holding one EPUB (`Cover Book`). The session used
an isolated `CLAUDE_CONFIG_DIR`, an isolated `NEMALO_CONFIG` with
`"network": false`, `--tools ""`, `--allowedTools "mcp__plugin_nemalo_nemalo__*"`,
and a local loopback `127.0.0.1` Messages mock endpoint (`ANTHROPIC_BASE_URL`)
so no cloud API call or spend occurred and the user's host configuration was not
changed.

- `claude plugin validate .` and `claude plugin validate ./plugins/nemalo` both
  passed with the same advisory notes (no icon, no README marketplace install
  line).
- In the isolated `CLAUDE_CONFIG_DIR`, `claude plugin marketplace add` and
  `claude plugin install nemalo@nemalo --config scope=...` installed and enabled
  `nemalo@nemalo` at version `0.1.0`.
- With `--plugin-dir` and `--settings` setting
  `pluginConfigs.nemalo@inline.options.scope`, the host started
  `plugin:nemalo:nemalo` and exposed exactly the 20 read-only local tools
  (`mcp__plugin_nemalo_nemalo__*`), with no write, network, or decode tools.
- Five actual MCP tool calls ran through the host: `nemalo_capabilities`
  returned `version: "0.1.0"`, `read_only: true`, `network: false`, and 20
  tools; `library_status` and `library_list` returned the synthetic library and
  holding; `content_read` returned a 120-byte bounded `epub-text/2` range with a
  continuation cursor; and `file_check` on an outside file returned a tool error
  (`is_error: true`) stating the path is not inside the configured scopes.
- A before/after SHA-256 listing of every file in the synthetic library was
  unchanged.

This establishes Windows Claude Code 2.1.337 plugin loading, stdio MCP
execution, scope refusals, and version parity under an offline loopback model
endpoint. macOS Claude Code remains unverified.

### Agent Plugins host acceptance (Copilot CLI and Codex CLI)

On 2026-12-08, two named Agent Plugins hosts on Windows amd64 exercised
`plugins/nemalo/` against the published `nemalo 0.1.0` (`08367985956c`) Windows
amd64 executable (SHA-256
`a63f84a4482302078e64a46a9609d78a4554312cbd3a86a048309f9e2751d956`) and the same
fresh synthetic EPUB library. Both sessions used isolated host config
directories, left user host configuration unchanged, and drove tool calls
offline through a local `127.0.0.1` OpenAI-compatible loopback mock endpoint
with zero network spend while running the real host binaries, plugin loaders,
and stdio MCP clients unmodified.

- **GitHub Copilot CLI 1.0.121** (isolated `COPILOT_HOME` and
  `COPILOT_CACHE_HOME`, `COPILOT_OFFLINE=true`, isolated `NEMALO_CONFIG` with
  `"network": false`): `copilot plugin marketplace add` and
  `copilot plugin install nemalo@nemalo` installed `nemalo@nemalo` (`0.1.0`)
  with one skill and registered `nemalo mcp serve --transport stdio` from
  `plugins/nemalo/mcp.json`. The session exposed exactly the 20 read-only local
  tools (`nemalo-*`) with no write, network, or decode tools. Six actual MCP
  calls succeeded through the host: `nemalo_capabilities` (`version: "0.1.0"`,
  `read_only: true`, `network: false`), `library_status`, `library_list`,
  `content_read` (`epub-text/2` partial range with continuation cursor),
  `content_search` (`matches_found` with hit cursor), and `file_check` on an
  outside file, which returned the out-of-scope refusal error. Before/after
  synthetic library file hashes were unchanged.
- **Codex CLI 0.173.0** (isolated `CODEX_HOME`): `codex plugin marketplace add`
  and `codex plugin add nemalo@nemalo` installed `nemalo@nemalo` (`0.1.0`) into
  `plugins/cache/nemalo/nemalo/0.1.0` and registered
  `nemalo mcp serve --transport stdio`.
  - Observation with `NEMALO_CONFIG` alone: Codex CLI 0.173.0 strips
    `NEMALO_CONFIG` from plugin MCP child environments. With no platform
    `config.json` configured, `nemalo` started with default read-only network
    catalog tools (22 tools) and empty `scopes: []`, refusing every local path
    call (`library_status`, `library_list`, `content_read`, `content_search`,
    `file_check`) as outside configured scopes.
  - Observation with an isolated platform `%APPDATA%\nemalo\config.json` setting
    `"library"` and `"network": false`: Codex CLI exposed exactly the 20
    read-only local tools under namespace `mcp__nemalo` (no write, network, or
    decode tools), ran all six calls (`nemalo_capabilities` reporting
    `version: "0.1.0"` and `read_only: true`, `library_status`, `library_list`,
    `content_read`, `content_search`, and `file_check` returning the
    out-of-scope refusal), and left synthetic library file hashes unchanged.

These receipts cover GitHub Copilot CLI 1.0.121 and Codex CLI 0.173.0 on
Windows amd64 with a loopback model provider. Interactive cloud sessions,
Linux/macOS Agent Plugins hosts, and other launch clients (Cursor, Kiro, VS
Code) remain separate observations.

### Release v0.1.0 attestation and gates on 2026-12-08

Release [`v0.1.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.1.0)
targets commit `08367985956c120177cf787a783f674e9bd4b41f` (`go1.27.4`,
`CGO_ENABLED=0`).

- Main gates at `08367985956c`:
  [CI 48103643308](https://github.com/blisspixel/nemalo/actions/runs/48103643308)
  (12/12 passed across Linux, macOS, and Windows on amd64 and arm64),
  [CodeQL 48103644487](https://github.com/blisspixel/nemalo/actions/runs/48103644487),
  [Installed tools 48103654622](https://github.com/blisspixel/nemalo/actions/runs/48103654622)
  (3/3 passed with Defender/ClamAV, 7-Zip, and FFmpeg; logs inspected), and
  [Fuzz 48103660937](https://github.com/blisspixel/nemalo/actions/runs/48103660937)
  (26/26 targets passed at 2 minutes each, `failed=0`; logs inspected).
- Tag-triggered
  [Release package 48122743505](https://github.com/blisspixel/nemalo/actions/runs/48122743505)
  built all six archives and recorded SLSA build provenance
  [attestation 78215055](https://github.com/blisspixel/nemalo/attestations/78215055)
  (7 subjects: six archives and `SHA256SUMS`). All six archive SHA-256 digests
  and `BUILD.txt` matched a local clean tagged Windows amd64 `go run ./cmd/package`
  build bit-for-bit before publication.
- After publication, all seven attested assets downloaded from `v0.1.0` passed
  `gh attestation verify <file> --repo blisspixel/nemalo`
  (`https://slsa.dev/provenance/v1`, signer workflow
  `release.yml@refs/tags/v0.1.0`, source digest `08367985956c120177cf787a783f674e9bd4b41f`).
  Local `scripts/install.ps1` smokes passed against live `v0.1.0` unpinned
  (PowerShell 7), pinned `-Version 0.1.0` (Windows PowerShell 5.1), and
  `-Uninstall` on both. Issue 94 closed with that receipt.

### Hosted fuzz, installed-tools, RPC, and native desktop gates on 2026-12-15

Following waves 10 through 19 (Go `1.27.5` security update, grapheme-span
passage ranking, cross-edition citation replay proof, selective-color themes
and Guided Page Highlight, offline Read Aloud, `nemalo-rpc/1` stdio JSON-RPC
bridge, native Windows WinUI 3 / macOS SwiftUI / Linux GTK4 desktop shells, and
four new Go fuzz targets), hosted gates ran cleanly on `main` at `b613adf`:

- **CI and 5-language CodeQL at `b613adf`:**
  [CI 49579527297](https://github.com/blisspixel/nemalo/actions/runs/49579527297)
  (15/15 jobs passed: six native Go targets running `cmd/verify`, `-race`,
  Windows reparse/snapshot checks, `nativecheck --terminal --cross-edition --rpc`;
  six installer targets; plus `desktop-windows`, `desktop-macos`, and
  `desktop-linux` running unit tests, live stdio JSON-RPC integration tests
  against the freshly compiled cgo-free Go binary, and native release builds)
  and
  [CodeQL 49579517365](https://github.com/blisspixel/nemalo/actions/runs/49579517365)
  (5/5 languages passed: `actions`, `c-cpp`, `csharp`, `go`, and `swift`, with
  zero open code-scanning alerts).
- **Hosted fuzz suite at `b613adf`:**
  [Fuzz 49586521941](https://github.com/blisspixel/nemalo/actions/runs/49586521941)
  (`fuzztime=30s`) discovered and ran all 30 `Fuzz*` targets with `failed=0`
  and approximately 33.8 million executions, including the four new Wave 19
  targets: `FuzzFocusAndUtterances` (124,205 execs),
  `FuzzRPCFramingAndDispatch` (336,745 execs), `FuzzSanitizeText` (548,789
  execs), and `FuzzNormalizeAndContrast` (2,534,910 execs).
- **Hosted installed-tools suite at `b613adf`:**
  [Installed tools 49586529682](https://github.com/blisspixel/nemalo/actions/runs/49586529682)
  passed 3/3 OS targets (`ubuntu-latest` ClamAV/7-Zip/FFmpeg, `macos-latest`
  ClamAV/7-Zip/FFmpeg, and `windows-latest` Windows Defender/7-Zip/FFmpeg).

These automated hosted runs verify the Go core, stdio JSON-RPC bridge, native
desktop shell core libraries, live stdio round trips, and native compilation on
all three desktop OSes. Person-run interactive GUI, screen-reader, magnifier,
audible speech playback, and terminal mouse/WezTerm cover checks remain
separate observations tracked on open issues 62, 65, 70, and 72.

### Release v0.2.0 attestation and gates on 2026-12-15

Release [`v0.2.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.2.0)
targets commit `9c28ab0e753d26cde5b1f45030e07253b4da3ca4` (`go1.27.5`,
`CGO_ENABLED=0`).

- Main gates at `9c28ab0e753d`:
  [CI 49671333227](https://github.com/blisspixel/nemalo/actions/runs/49671333227)
  (15/15 passed across Linux, macOS, and Windows on amd64 and arm64, including
  `nativecheck --terminal --cross-edition --rpc`, installers, and
  `desktop-windows`, `desktop-macos`, and `desktop-linux`),
  [CodeQL 49671331408](https://github.com/blisspixel/nemalo/actions/runs/49671331408)
  (5/5 languages passed: `actions`, `c-cpp`, `csharp`, `go`, `swift`, with zero
  open alerts),
  [Installed tools 49671341575](https://github.com/blisspixel/nemalo/actions/runs/49671341575)
  (3/3 passed with Defender/ClamAV reporting current signatures, 7-Zip, and
  FFmpeg; logs inspected), and
  [Fuzz 49671346101](https://github.com/blisspixel/nemalo/actions/runs/49671346101)
  (30/30 targets passed at 2 minutes each, `failed=0`; logs inspected).
- Tag-triggered
  [Release package 49682117943](https://github.com/blisspixel/nemalo/actions/runs/49682117943)
  built all six cgo-free archives with `go1.27.5` and recorded SLSA build
  provenance
  [attestation 81948589](https://github.com/blisspixel/nemalo/attestations/81948589)
  (7 subjects: six archives and `SHA256SUMS`). Before publication, all six
  archive SHA-256 digests matched `SHA256SUMS`, `BUILD.txt` matched
  `9c28ab0e753d26cde5b1f45030e07253b4da3ca4`, all seven subjects passed
  `gh attestation verify`, and the extracted Windows amd64 executable passed
  local `version --json` and `doctor --json` smokes. (A separate local
  `go run ./cmd/package` comparison was not run on this Windows host because its
  local Go installation is `go1.27.4` while `go.mod` requires `go1.27.5`.)
- After publication, all seven attested assets downloaded directly from
  `v0.2.0` passed
  `gh attestation verify <file> --repo blisspixel/nemalo --signer-workflow blisspixel/nemalo/.github/workflows/release.yml`.
  Local `scripts/install.ps1` smokes passed against live `v0.2.0` unpinned,
  pinned `-Version 0.2.0`, and `-Uninstall` on both PowerShell 7 and Windows
  PowerShell 5.1. The Windows desktop `Nemalo.Core.Tests` suite also passed 7/7
  locally against the live-installed `v0.2.0` `nemalo.exe` over stdio JSON-RPC.

### Release v0.3.0 attestation and gates on 2026-12-16

Release [`v0.3.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.3.0)
targets commit `b8f91e4438b64c9de4455eb2761906b2567cf40d` (`go1.27.5`,
`CGO_ENABLED=0`).

- Main gates at `b8f91e4438b6`:
  [CI 49796194663](https://github.com/blisspixel/nemalo/actions/runs/49796194663)
  (15/15 passed across Linux, macOS, and Windows on amd64 and arm64, including
  native verification, installers, and `desktop-windows`, `desktop-macos`, and
  `desktop-linux`),
  [CodeQL 49796192842](https://github.com/blisspixel/nemalo/actions/runs/49796192842)
  (5/5 languages passed: `actions`, `c-cpp`, `csharp`, `go`, `swift`),
  [Installed tools 49811494262](https://github.com/blisspixel/nemalo/actions/runs/49811494262)
  (3/3 passed; logs inspected; Windows used Defender signatures 1.467.24.0,
  7-Zip 26.06, and FFmpeg 9.1; macOS used ClamAV 1.5.5/28213, 7-Zip 26.06, and
  FFmpeg 9.1; Ubuntu used ClamAV 1.5.5/28213, 7-Zip 26.00, and FFmpeg 8.0.1),
  and
  [Fuzz 49811488128](https://github.com/blisspixel/nemalo/actions/runs/49811488128)
  (30/30 targets passed at 2 minutes each, `failed=0`; logs inspected).
- [Release package 49824697673](https://github.com/blisspixel/nemalo/actions/runs/49824697673),
  dispatched on `main`, built all six cgo-free archives with `go1.27.5` and
  recorded SLSA build provenance
  [attestation 82291947](https://github.com/blisspixel/nemalo/attestations/82291947)
  (7 subjects: six archives and `SHA256SUMS`). Before publication, `BUILD.txt`
  recorded `b8f91e4438b64c9de4455eb2761906b2567cf40d`, every archive digest
  matched `SHA256SUMS`, all seven subjects passed `gh attestation verify`, and
  the extracted Windows amd64 executable passed `version --json` and
  `doctor --json`.
- A local `go run ./cmd/package` with `GOTOOLCHAIN=go1.27.5` wrote the same
  `BUILD.txt`. Its archive digests differed. The local git history includes
  tag `v0.2.0`, so that binary's main module version is
  `v0.2.1-0.20261216122558-b8f91e4438b6`. The attested checkout is shallow and
  has no tags, so its main module version is
  `v0.0.0-20261216122558-b8f91e4438b6`. Both record the same `vcs.revision`,
  `vcs.time`, and `vcs.modified=false`. The published assets are the attested
  archives. The tag push starts another `release.yml` run, and that run does
  not replace the published assets.
- After publication, the eight release assets downloaded from `v0.3.0` matched
  the attested bytes. Local `scripts/install.ps1` smokes passed against live
  `v0.3.0` unpinned, pinned `-Version 0.3.0`, and `-Uninstall` on both
  PowerShell 7 and Windows PowerShell 5.1. The machine was left with the
  published Windows amd64 executable installed.

### Release v0.4.0 attestation and gates on 2026-12-23

Release [`v0.4.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.4.0)
targets commit `00ab9dcd465e8a05083e20902850ff8247f95a81` (`go1.27.5`,
`CGO_ENABLED=0`).

- Main gates at `00ab9dcd465e8a05083e20902850ff8247f95a81`:
  [CI 51280448185](https://github.com/blisspixel/nemalo/actions/runs/51280448185)
  (15/15 passed across Linux, macOS, and Windows on amd64 and arm64, including
  native verification, installers, and `desktop-windows`, `desktop-macos`, and
  `desktop-linux`),
  [CodeQL 51280447485](https://github.com/blisspixel/nemalo/actions/runs/51280447485)
  (5/5 languages passed: `actions`, `c-cpp`, `csharp`, `go`, `swift`),
  [Installed tools 51280471248](https://github.com/blisspixel/nemalo/actions/runs/51280471248)
  (3/3 passed; logs inspected; Windows used Defender platform `4.18.26100.4-0`
  and signatures `1.467.133.0`, 7-Zip `26.06`, and FFmpeg `9.1`; macOS used
  ClamAV `1.5.5/28220`, 7-Zip `26.06`, and FFmpeg `9.1`; Ubuntu used ClamAV
  `1.5.5/28220`, 7-Zip `26.00`, and FFmpeg `8.0.1-3ubuntu2`),
  and
  [Fuzz 51280475621](https://github.com/blisspixel/nemalo/actions/runs/51280475621)
  (38/38 targets passed at 2 minutes each, `failed=0`; logs inspected).
- [Release package 51297559671](https://github.com/blisspixel/nemalo/actions/runs/51297559671),
  dispatched on `main`, built all six cgo-free archives with `go1.27.5` and
  recorded SLSA build provenance
  [attestation 85712445](https://github.com/blisspixel/nemalo/attestations/85712445)
  (7 subjects: six archives and `SHA256SUMS`). Before publication, `BUILD.txt`
  recorded `00ab9dcd465e8a05083e20902850ff8247f95a81`, every archive digest
  matched `SHA256SUMS`, all seven subjects passed `gh attestation verify`, and
  the extracted Windows amd64 executable passed `version --json`,
  `doctor --json`, and `go version -m` (`v0.0.0-20261223075306-00ab9dcd465e`,
  `vcs.revision=00ab9dcd465e8a05083e20902850ff8247f95a81`,
  `vcs.modified=false`).
- Local `go run ./cmd/package` wrote matching `BUILD.txt`, while local
  Windows archive digests differed from the CI Linux build. The published
  assets are the attested CI archives. The `v0.4.0` tag push completed
  [CI 51301165937](https://github.com/blisspixel/nemalo/actions/runs/51301165937)
  (15/15 passed, including 6/6 installer smokes after release visibility) and
  [Release package 51301165773](https://github.com/blisspixel/nemalo/actions/runs/51301165773)
  without replacing the published assets.
- After publication, all eight assets downloaded from `v0.4.0` matched the
  attested SHA-256 digests, and `gh attestation verify --repo blisspixel/nemalo`
  passed on the published Windows amd64 archive and `SHA256SUMS`. Isolated
  `scripts/install.ps1` checks passed against live `v0.4.0` unpinned, pinned
  `-Version 0.4.0`, `version --json`, and `-Uninstall` on PowerShell 7, and
  unpinned, `version --json`, and `-Uninstall` on Windows PowerShell 5.1.

### Release v0.5.0 attestation and gates on 2026-12-23

Release [`v0.5.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.5.0)
targets commit `dd7358f61242722d28fd339ed0fe7f5513954a65` (`go1.27.5`,
`CGO_ENABLED=0`).

- Main gates at `dd7358f61242722d28fd339ed0fe7f5513954a65`:
  [CI 51367801742](https://github.com/blisspixel/nemalo/actions/runs/51367801742)
  (15/15 passed across Linux, macOS, and Windows on amd64 and arm64, including
  native verification, installers, and `desktop-windows`, `desktop-macos`, and
  `desktop-linux`),
  [CodeQL 51367801680](https://github.com/blisspixel/nemalo/actions/runs/51367801680)
  (5/5 languages passed: `actions`, `c-cpp`, `csharp`, `go`, `swift`),
  [Installed tools 51367812555](https://github.com/blisspixel/nemalo/actions/runs/51367812555)
  (3/3 passed; logs inspected; Windows used Defender platform `4.18.26100.4-0`
  and signatures `1.467.136.0`, 7-Zip `26.06`, and FFmpeg `9.1`; macOS used
  ClamAV `1.5.5/28220`, 7-Zip `26.06`, and FFmpeg `9.1`; Ubuntu used ClamAV
  `1.5.5/28220`, 7-Zip `26.00`, and FFmpeg `8.0.1-3ubuntu2`),
  and
  [Fuzz 51367817526](https://github.com/blisspixel/nemalo/actions/runs/51367817526)
  (38/38 targets passed at 2 minutes each, `targets=38 failed=0`; logs
  inspected).
- [Release package 51367822054](https://github.com/blisspixel/nemalo/actions/runs/51367822054),
  dispatched on `main`, built all six cgo-free archives with `go1.27.5` and
  recorded SLSA build provenance
  [attestation 85878151](https://github.com/blisspixel/nemalo/attestations/85878151)
  (7 subjects: six archives and `SHA256SUMS`). Before publication, `BUILD.txt`
  recorded `dd7358f61242722d28fd339ed0fe7f5513954a65`, every archive digest
  matched `SHA256SUMS`, all seven subjects passed `gh attestation verify`, and
  the extracted Windows amd64 executable passed `version --json`,
  `doctor --json`, and `go version -m` (`go1.27.5`, `CGO_ENABLED=0`,
  `vcs.revision=dd7358f61242722d28fd339ed0fe7f5513954a65`,
  `vcs.modified=false`).
- Local `go run ./cmd/package` succeeded cleanly across all six platform
  archives; the published assets are the attested CI archives. The `v0.5.0` tag
  push completed
  [CI 51385533109](https://github.com/blisspixel/nemalo/actions/runs/51385533109)
  (15/15 passed) and
  [Release package 51385532860](https://github.com/blisspixel/nemalo/actions/runs/51385532860)
  without replacing the eight published assets.
- After publication, all eight assets downloaded from `v0.5.0` matched the
  attested SHA-256 digests, and `gh attestation verify --repo blisspixel/nemalo`
  passed on all six published archives and `SHA256SUMS`. Isolated
  `scripts/install.ps1` checks (`-Dir ... -NoPath`) passed against live
  `v0.5.0` unpinned, pinned `-Version 0.5.0`, `version --json`, and
  `-Uninstall` on PowerShell 7, and unpinned, `version --json`, and
  `-Uninstall` on Windows PowerShell 5.1.

### Release v0.5.1 attestation and gates on 2026-12-25

Release [`v0.5.1`](https://github.com/blisspixel/nemalo/releases/tag/v0.5.1)
targets commit `8904ad31f01cde22808c1cc3c23b20dc2c825cef` (`go1.27.5`,
`CGO_ENABLED=0`), squash-merged from
[PR 161](https://github.com/blisspixel/nemalo/pull/161) (21/21 checks passed).

- Main gates at `8904ad31f01cde22808c1cc3c23b20dc2c825cef`:
  [CI 51716246542](https://github.com/blisspixel/nemalo/actions/runs/51716246542)
  (15/15 passed across Linux, macOS, and Windows on amd64 and arm64, including
  native verification, installers, and `desktop-windows`, `desktop-macos`, and
  `desktop-linux`),
  [CodeQL 51716246116](https://github.com/blisspixel/nemalo/actions/runs/51716246116)
  (5/5 languages passed: `actions`, `c-cpp`, `csharp`, `go`, `swift`),
  [Installed tools 51716253798](https://github.com/blisspixel/nemalo/actions/runs/51716253798)
  (3/3 platforms passed: `ubuntu-latest`, `windows-latest`, `macos-latest`;
  logs inspected, `status: passed`),
  and
  [Fuzz 51716256965](https://github.com/blisspixel/nemalo/actions/runs/51716256965)
  (38/38 targets passed at 2 minutes each, `targets=38 failed=0`; logs
  inspected).
- [Release package 51726456654](https://github.com/blisspixel/nemalo/actions/runs/51726456654),
  triggered by tag `v0.5.1`, built all six cgo-free archives with `go1.27.5`
  and recorded SLSA build provenance
  [attestation 86626769](https://github.com/blisspixel/nemalo/attestations/86626769)
  (7 subjects: six archives and `SHA256SUMS`; Rekor tlog index `4581106814`).
  Before publication, `BUILD.txt` recorded
  `8904ad31f01cde22808c1cc3c23b20dc2c825cef`, `SHA256SUMS` matched the local
  `go run ./cmd/package` build identically across all six archives,
  `sha256sum -c SHA256SUMS` passed 6/6, and the extracted Linux amd64 binary
  passed `version --json`, `doctor --json`, and `go version -m` (`go1.27.5`,
  `CGO_ENABLED=0`, `vcs.revision=8904ad31f01cde22808c1cc3c23b20dc2c825cef`,
  `vcs.modified=false`). Tag `v0.5.1` push also queued
  [CI 51726456782](https://github.com/blisspixel/nemalo/actions/runs/51726456782).
- After publication, all eight assets downloaded from `v0.5.1` passed
  `sha256sum -c SHA256SUMS` (6/6 archives), all seven attested subjects
  (`SHA256SUMS` and six archives) passed `gh attestation verify --repo
  blisspixel/nemalo --signer-workflow
  blisspixel/nemalo/.github/workflows/release.yml`, and
  `https://github.com/blisspixel/nemalo/attestations/86626769` returned HTTP
  200. Isolated local `scripts/install.sh` checks passed against live `v0.5.1`
  unpinned (`0.5.1`, `8904ad31f01cde22808c1cc3c23b20dc2c825cef`), pinned
  `--version 0.5.1`, and `--uninstall`.

### Release v0.6.0 attestation and gates on 2026-12-26

Release [`v0.6.0`](https://github.com/blisspixel/nemalo/releases/tag/v0.6.0)
targets commit `a1ef2f7cdee7ee10b0b8b989694817a2d67ec914` (`go1.27.5`,
`CGO_ENABLED=0`), incorporating
[PR 169](https://github.com/blisspixel/nemalo/pull/169),
[PR 172](https://github.com/blisspixel/nemalo/pull/172),
[PR 173](https://github.com/blisspixel/nemalo/pull/173),
[PR 175](https://github.com/blisspixel/nemalo/pull/175), and
[PR 176](https://github.com/blisspixel/nemalo/pull/176) (21/21 checks passed).

- Main gates at `a1ef2f7cdee7ee10b0b8b989694817a2d67ec914`:
  [CI 51884974368](https://github.com/blisspixel/nemalo/actions/runs/51884974368)
  (15/15 passed across Linux, macOS, and Windows on amd64 and arm64, including
  native verification, installers, and `desktop-windows`, `desktop-macos`, and
  `desktop-linux`),
  [CodeQL 51884973801](https://github.com/blisspixel/nemalo/actions/runs/51884973801)
  (5/5 languages passed: `actions`, `c-cpp`, `csharp`, `go`, `swift`; zero open
  code-scanning alerts),
  [Installed tools 51885003472](https://github.com/blisspixel/nemalo/actions/runs/51885003472)
  (3/3 platforms passed: `ubuntu-latest`, `windows-latest`, `macos-latest`;
  logs inspected, `nemalo-native-check/1` and `status: passed`),
  and
  [Fuzz 51885007899](https://github.com/blisspixel/nemalo/actions/runs/51885007899)
  (41/41 targets passed at 2 minutes each, `targets=41 failed=0`; logs
  inspected, including `FuzzNormalizedLocate` 540,083 execs,
  `FuzzExtractLayout` 8,068,650 execs,
  `FuzzParseTrustBundleAndOwnerSignature` 870,375 execs, and
  `FuzzNormalizeAndContrast` 11,868,680 execs).
- [Release package 51894465474](https://github.com/blisspixel/nemalo/actions/runs/51894465474)
  (job `160443263530`), triggered by tag `v0.6.0`, built all six cgo-free
  archives with `go1.27.5` and recorded SLSA build provenance
  [attestation 86985859](https://github.com/blisspixel/nemalo/attestations/86985859)
  (7 subjects: six archives and `SHA256SUMS`; Rekor tlog index `4591214445`).
  Before publication, `BUILD.txt` recorded
  `a1ef2f7cdee7ee10b0b8b989694817a2d67ec914`, `SHA256SUMS` matched the local
  `go run ./cmd/package` build identically across all six archives,
  `sha256sum -c SHA256SUMS` passed 6/6, and the extracted Linux amd64 binary
  passed `version --json`, `doctor --json`, and `go version -m` (`go1.27.5`,
  `CGO_ENABLED=0`, `vcs.revision=a1ef2f7cdee7ee10b0b8b989694817a2d67ec914`,
  `vcs.modified=false`). Tag `v0.6.0` push also queued
  [CI 51894465445](https://github.com/blisspixel/nemalo/actions/runs/51894465445).
- After publication, all eight assets downloaded from `v0.6.0` passed
  `sha256sum -c SHA256SUMS` (6/6 archives), all seven attested subjects
  (`SHA256SUMS` and six archives) passed `gh attestation verify --repo
  blisspixel/nemalo --signer-workflow
  blisspixel/nemalo/.github/workflows/release.yml`, and
  `https://github.com/blisspixel/nemalo/attestations/86985859` returned HTTP
  200. Isolated local `scripts/install.sh` checks passed against live `v0.6.0`
  unpinned (`0.6.0`, `a1ef2f7cdee7ee10b0b8b989694817a2d67ec914`), pinned
  `--version 0.6.0`, and `--uninstall`.

### Release v0.6.1 attestation and gates on 2026-12-26

Release [`v0.6.1`](https://github.com/blisspixel/nemalo/releases/tag/v0.6.1)
targets commit `017081ba8372fdd22c51473c69ade45a39d49189` (`go1.27.5`,
`CGO_ENABLED=0`), incorporating
[PR 179](https://github.com/blisspixel/nemalo/pull/179) and
[PR 180](https://github.com/blisspixel/nemalo/pull/180) (21/21 checks passed).

- Main gates at `017081ba8372fdd22c51473c69ade45a39d49189`:
  [CI 51948211167](https://github.com/blisspixel/nemalo/actions/runs/51948211167)
  (15/15 passed across Linux, macOS, and Windows on amd64 and arm64, including
  native verification, installers, and `desktop-windows`, `desktop-macos`, and
  `desktop-linux`),
  [CodeQL 51948211106](https://github.com/blisspixel/nemalo/actions/runs/51948211106)
  (5/5 languages passed: `actions`, `c-cpp`, `csharp`, `go`, `swift`; zero open
  code-scanning alerts),
  [Installed tools 51948216256](https://github.com/blisspixel/nemalo/actions/runs/51948216256)
  (3/3 platforms passed: `ubuntu-latest`, `windows-latest`, `macos-latest`;
  logs inspected, `nemalo-native-check/1` and `status: passed`),
  and
  [Fuzz 51948219352](https://github.com/blisspixel/nemalo/actions/runs/51948219352)
  (41/41 targets passed at 2 minutes each, `targets=41 failed=0`; logs
  inspected).
- [Release package 51958190574](https://github.com/blisspixel/nemalo/actions/runs/51958190574)
  (job `160645191972`), triggered by tag `v0.6.1`, built all six cgo-free
  archives with `go1.27.5` and recorded SLSA build provenance
  [attestation 87122115](https://github.com/blisspixel/nemalo/attestations/87122115)
  (7 subjects: six archives and `SHA256SUMS`; Rekor tlog index `4594134308`).
  Before publication, `BUILD.txt` recorded
  `017081ba8372fdd22c51473c69ade45a39d49189`, `SHA256SUMS` matched the local
  `go run ./cmd/package` build identically across all six archives,
  `sha256sum -c SHA256SUMS` passed 6/6, and the extracted Linux amd64 binary
  passed `version --json`, `--version --json`, `doctor --json`, and
  `go version -m` (`mod github.com/blisspixel/nemalo v0.6.1`, `go1.27.5`,
  `CGO_ENABLED=0`, `vcs.revision=017081ba8372fdd22c51473c69ade45a39d49189`,
  `vcs.modified=false`). Tag `v0.6.1` push also queued
  [CI 51958190566](https://github.com/blisspixel/nemalo/actions/runs/51958190566).
- After publication, all eight assets downloaded from `v0.6.1` passed
  `sha256sum -c SHA256SUMS` (6/6 archives), all seven attested subjects
  (`SHA256SUMS` and six archives) passed `gh attestation verify --repo
  blisspixel/nemalo --signer-workflow
  blisspixel/nemalo/.github/workflows/release.yml`, and
  `https://github.com/blisspixel/nemalo/attestations/87122115` returned HTTP
  200. Isolated local `scripts/install.sh` checks passed against live `v0.6.1`
  unpinned (`0.6.1`, `017081ba8372fdd22c51473c69ade45a39d49189`), pinned
  `--version 0.6.1`, and `--uninstall`.

### Compact evidence across interfaces on 2026-12-28

On Linux amd64 at [f1f0ea7](https://github.com/blisspixel/nemalo/commit/f1f0ea787c758dd74e3448a06ae1cc2179dbe843),
the JSON CLI handler, in-memory MCP Go SDK and newline-delimited RPC
server each minted 21 v3 results from a synthetic single-document EPUB.
Each interface replayed all 63 serialized selections, including those
produced by the other two. The client translated parameter names as
specified in [decision 0145](decisions/0145-replayable-content-selections.md).

| Operation | CLI | MCP | RPC |
| --- | ---: | ---: | ---: |
| Obtain a page marker cursor | 0 | 1 | 0 |
| Mint a reference | 21 | 21 | 21 |
| Replay with identical decoded result data | 63 | 63 | 63 |
| Reject a byte limit changed by one | 63 | 63 | 63 |
| Reject a cursor combined with a unit, offset or label | 135 | 135 | 135 |

The seven starts requested five bytes and selected units. They used the
default EPUB representation, text v1, text v2 at offset 2 with cross-unit
and break-aware reading, structured text, a `nav-doc` entry, the page
label `ⅳ & 前言` and its marker cursor. For each start, two calls reused
its continuation without a representation. One omitted the byte limit and
unit list. The other requested seven bytes and selected units.

Across 847 calls, all 189 exact replays matched. CLI and MCP refusals
returned no text, locator, continuation or evidence. RPC errors carried
no result. These checks cover adapter agreement. They do not exercise
native clients, actual transitions between documents, legacy references,
PDF or audio, or establish a preferred manifest default for [#153](https://github.com/blisspixel/nemalo/issues/153).

### Offline export and two readers on 2026-12-28

On Linux amd64 at [0d9917c](https://github.com/blisspixel/nemalo/commit/0d9917cf96662d1c21a77eaacb537550033686c7),
two synthetic Harbor Notes EPUBs shared the heading Beacon 017. In unit 17
the bell rang twice in the original and thrice in the revision. Unit 18
had identical text. The comparison used local processes, no network and
`GOMAXPROCS=2`. Both books stayed unscanned and in review.

**Verified export.** Five rounds each exported the original then the
revision with `library export LIB --asset ID --output DEST --json`.
Each round used a new directory. All ten copies matched the source bytes.
The table includes CLI startup, with wall and child CPU medians and
maximum resident memory across the five processes per edition.

| Edition (SHA-256 prefix) | Bytes | Wall ms (range) | CPU ms | Peak KiB |
| --- | ---: | ---: | ---: | ---: |
| Original `cb1eace9` | 133,071 | 170 (53 to 450) | 30.7 | 14,792 |
| Revision `2e423ffa` | 133,180 | 108 (58 to 842) | 28.0 | 15,048 |

After moving the source paths away, a new library ingested the exported
pair. With the export directory also disconnected, both libraries verified
both files. In the new library each original cursor resumed unit 17 at
bytes 128 to 256 (exclusive end), preserving the text and locator. Swapping
assets failed. Both original evidence references returned `stale_reference`
with binding `library` and no passage. Fresh references replayed exactly.
Moving the original library preserved its references.

**Scoped reads.** Two Go SDK clients each started a separate
`nemalo mcp serve --scope LIB --no-network` over stdio. Each read one
edition with `epub-text/2`, selected units, 128-byte passages and evidence.
The first pair made 19 calls each. One process exited normally and the
other was stopped between calls. Two new processes made five calls each.
In each of three trials:

- Four passages distinguished both editions by reference, even where text
  matched. Twelve wrong-edition or wrong-position checks rejected a
  reference or cursor. After restart all four passages and four continuations
  replayed.
- All four listings showed only the pair. Requests for a private sibling
  library and an absent path gave equivalent denials after accounting for
  the supplied path. A private asset and an absent ID both returned
  `unavailable` with the requested ID. Private cursors and references failed.
  No private title, body or URL appeared.
- The restart used the unchanged library, a complete stopped copy restored
  at the same path, then a complete stopped copy at a new path in successive
  trials. The relocated result changed only `data.library`.

The first trial on a busy machine measured the following. CPU sums both
child processes and excludes the clients. Each text result had an equally
large re-encoded structured result. Byte totals exclude protocol framing.
The workloads differ from export and do not support a speed ranking.

| Phase | Calls | Wall s | CPU s | Peak KiB per process | Text bytes |
| --- | ---: | ---: | ---: | --- | ---: |
| Initial pair | 38 | 3.358 | 1.203 | 40,144 and 40,376 | 63,436 |
| Restart | 10 | 1.622 | 1.088 | 42,288 and 40,424 | 52,936 |

**Interrupted append.** A separate stopped copy contained only the original.
An unterminated final line in its operations journal produced
`interrupted_journal_write` in `library check`. Two concurrent CLI evidence
reads reported `needs_review` with no payload. Control file hashes stayed
unchanged. A preview followed by an applied ingest of the revision recovered
the tail. The check then verified two holdings with zero journal issues.
Both readers replayed the original v3 result apart from the library path.

For [#177](https://github.com/blisspixel/nemalo/issues/177), use verified
export for independent copies and retain the complete library when evidence
identity matters. This comparison gives no reason to deploy a service.
It did not test live backups, overlapping reads and writes, process death
during a request, private notes, metadata-only records, independent devices,
remote identity or network permissions.

### Filtered reading and compact navigation on 2026-12-28

In a private Linux tmux session on [9700229](https://github.com/blisspixel/nemalo/commit/970022976d86cd62ebcc818e4f39f799c09e4988),
the panel layout at 120 by 34 filtered the synthetic Harbor Notes EPUB
to `p017.xhtml`. Browse, Enter and `p` reached Beacon 017, document 18 of
400. Retrieve returned unit 17, bytes 0 to 607. In the plain layout at
80 by 34 the PDF filter `Page 1,` opened Second pier, page 2 of 2.
Retrieve returned unit 1, bytes 0 to 41. An unmatched filter blocked
`p` and Escape restored the list. All 60 library file hashes were unchanged.
These scripted keystrokes do not measure assistive technology or usability.

With the compact navigation change, the Go MCP SDK called `content_read`
over stdio in a scoped offline library. The first call used `epub-nav/1`,
unit 0 and `max_bytes: 400` on the 400-document EPUB. The second used its
cursor. Counts below are bytes in **one** MCP text result. The re-encoded
structured result matched it on each of the eight calls.

| Text bytes, end exclusive | all | selected | none | include_units=false |
| --- | ---: | ---: | ---: | ---: |
| 0 to 400 | 83,083 | 3,391 | 3,183 | 3,183 |
| 400 to 607 | 82,439 | 2,747 | 2,539 | 2,539 |

The calls returned 400, 1, 0 and 0 units respectively. Everything outside
`data.units` matched across each row, including the cursor. The second
read finished the entry. Separately, four CLI navigation evidence results
from `9700229` replayed byte for byte (v2 full, v3 selected, v3 none and
v3 continuation). An ordinary client session is still needed to learn
when readers use the full manifest ([#153](https://github.com/blisspixel/nemalo/issues/153)).

### PDF stream reproduction on 2026-12-29

The native Linux amd64 build from the v0.6.6 tag had the same executable
SHA-256 as the published Linux amd64 archive member,
`1d04662b30cdb82b9be4f11c8a733df79eadc598aea1effe2b23ccaf2f39b52e`.
The [two fixtures](../internal/nativecheck/testdata/pdf/README.md) matched
the original SHA-256 values in [#200](https://github.com/blisspixel/nemalo/issues/200).
The old CLI returned 14 bytes for matrix pages 0 and 5. It reported
`unreadable_content` on minimal page 0 and matrix pages 1 through 4 and 6.
Matrix page 5 lacks a mandatory end marker. Its previous text was an error.

The corrected Linux development build returned `Range probe 17` at bytes
0 through 13 on minimal page 0 and matrix pages 0 through 3 in both PDF
views. Matrix pages 4 through 6 had a zero-length range and an explicit gap.
The offline comparison checked 16 exact replays, 12 continuations and
refusals for changed selections and assets. Library and source snapshots
stayed unchanged. The installed downstream client lacked the Nemalo command.
A downstream retention test still needs a client with that integration.

### Gutenberg citation comparison on 2026-12-29

The catalog descriptions for [2600](https://www.gutenberg.org/ebooks/2600),
[64317](https://www.gutenberg.org/ebooks/64317), [35](https://www.gutenberg.org/ebooks/35),
[408](https://www.gutenberg.org/ebooks/408) and [11030](https://www.gutenberg.org/ebooks/11030)
support the author identities in the [five comparisons](#gutenberg-citation-sample-on-2026-12-27).
The differences concern title placement or initials and expanded names.
On Linux amd64, v0.6.6 acquired five fresh `N.epub.noimages` packets
with a 5 MiB limit per file. For each file, the SHA-256 matched its transfer
receipt and the receipt creator matched the package's `opf:file-as` exactly.
The publication date matched the receipt and the exported date. On the same
imported files, v0.6.6 and the v0.6.7 release commit returned identical
`library citation --package --json` results. Journal-only citations on the
release commit supplied neither author nor date.

| ID | Receipt and sorting name | Exported name | EPUB SHA-256 |
| --- | --- | --- | --- |
| 2600 | Tolstoy, Leo, graf | graf Leo Tolstoy | `5d361cf994b5846958aed0f0ee3edcaa732dfc26670a483545b8129aceadc19e` |
| 64317 | Fitzgerald, F. Scott (Francis Scott) | F. Scott Fitzgerald | `94e5cdf31a8f4e85c72ddf9dd8c7132f9137d307a9a24dcc164a179875bf62da` |
| 35 | Wells, H. G. (Herbert George) | H. G. Wells | `9b453c2a14fe9490b866105dd9ef8a1e475911c4e83218cbe62ec648c9ef82de` |
| 408 | Du Bois, W. E. B. (William Edward Burghardt) | W. E. B. Du Bois | `3a4520ec133954543b9d9ccf6d837f6cf03d2a77216e2f3c9742b4488ec00858` |
| 11030 | Jacobs, Harriet A. (Harriet Ann) | Harriet A. Jacobs | `d67b70a3a42a1cd32229c81e2f719688110d2f309914be1dff2b0e0ede57cf77` |

All five creators lack an explicit role. The OPF separately credits both
Maudes as translators and Lydia Maria Child as editor. These fresh files
explain the name differences without establishing the hashes of the earlier
Windows sample or justifying automatic author projection in [#151](https://github.com/blisspixel/nemalo/issues/151).

For four available no-images controls, each EPUB hash matched its transfer
receipt. The author in the receipt matched `opf:file-as` exactly and the
publication dates agreed. The 1342 file here is an older edition of the
packet. These checks do not increase the 50-book sample.

| Gutenberg ID | Receipt author | OPF display name | Publication date | SHA-256 prefix |
| --- | --- | --- | --- | --- |
| 1342 | Austen, Jane | Jane Austen | 1998-06-01 | `e59e58747272` |
| 3420 | Wollstonecraft, Mary | Mary Wollstonecraft | 2002-09-01 | `6c11e12aa246` |
| 3600 | Montaigne, Michel de | Michel de Montaigne | 2004-10-26 | `627526d9cfa7` |
| 84 | Shelley, Mary Wollstonecraft | Mary Wollstonecraft Shelley | 1993-10-01 | `a00288a3ae76` |

### Linux terminal accessibility tree on 2026-12-28

On Linux amd64, the [clean UI build](https://github.com/blisspixel/nemalo/commit/c5429b40f0b42a669809c882610888008b026ba1)
ran in Ghostty 1.4.0+omarchy.2 with GTK 4.24.2 and AT-SPI2 2.62.2.
Each 1200 by 820 headless Sway 1.12 session had a new home directory,
a private D-Bus session and accessibility bus, and `GTK_A11Y=atspi`.
Screenshots confirmed that Home was visible in panel and plain layouts.

In both layouts, walking `GetChildren` from the Ghostty application root
found 35 objects including the root. None advertised the terminal role or
[AT-SPI Text](https://gnome.pages.gitlab.gnome.org/at-spi2-core/devel-docs/doc-org.a11y.atspi.Text.html).
A terminal showing a line echoed by `cat` gave the same result. As a
positive control, opening Ghostty's own search field with Ctrl+Shift+F
exposed an editable text object. `GetText(0,6)` returned `nemalo` in both
layouts after typing it. The search labels read `0/6` and `0/3` respectively.

This observation concerns the installed terminal build. See the
[upstream discussion](https://github.com/ghostty-org/ghostty/discussions/13746).
For the next Linux session, confirm that the terminal exposes a known line
and caret before comparing Orca output for a passage in the CLI and the
two layouts. Speech and magnifier tracking remain unmeasured.

### Ghostty mouse and keyboard replay on 2026-12-28

On Linux amd64, Ghostty 1.4.0+omarchy.2 ran a build from the
[4fbba02 source tree](https://github.com/blisspixel/nemalo/commit/4fbba02a43894e0364360ff2bb51b42382368f0c)
in a private headless Sway session. A local library contained 55 synthetic
EPUBs and one PDF. Holdings listed the 55 EPUBs. A Wayland virtual pointer
and keyboard delivered events to Ghostty. The terminal generated the mouse
reports. A PTY recorder captured the input, and screenshots captured the
position indicator after each step.

| Window | Click item 2, wheel down, Up, wheel up, Down | Stationary pointer after End | Wheel down five times, then up five times |
| --- | --- | --- | --- |
| 80 by 34 | 2, 3, 2, 1, 2 | Column 18, row 15 | 51, 52, 53, 54, 55, 54, 53, 52, 51, 50 |
| 120 by 34 | 2, 3, 2, 1, 2 | Column 40, row 16 | 51, 52, 53, 54, 55, 54, 53, 52, 51, 50 |

The first probe with the default discrete scroll multiplier moved from
1 to 4 in one step. The table uses `mouse-scroll-multiplier=discrete:1`.
Both virtual devices stayed present during the recorded click sequence.
Without a keyboard on the virtual seat, the initial clicks did not reach
the PTY. This exercise covers one graphical terminal with scripted input.
The [physical mouse and cover checks](ACCEPTANCE.md#mouse-and-cover-checks)
remain open.

### Stationary pointer replay on 2026-12-28

On Linux amd64 a private tmux session listed 55 synthetic EPUBs. At 80
columns and 34 rows, the locally packaged v0.6.5 binary stayed at item 50
through five downward wheel events at column 18, row 15. This was the
spacer just above item 50. One row lower, the wheel loaded item 51.

With [766c956](https://github.com/blisspixel/nemalo/commit/766c956a8f00e2222c09cdbb4ad410a14cc43e4c)
from [#190](https://github.com/blisspixel/nemalo/pull/190), the same
sequence and its reverse produced the following positions. Coordinates
are one-based. The pointer stayed still throughout each sequence.

| Window | Column, row | Five wheel events down | Five wheel events up |
| --- | --- | --- | --- |
| 80 by 34 | 18, 15 | 51, 52, 53, 54, 55 | 54, 53, 52, 51, 50 |
| 120 by 34 | 40, 16 | 51, 52, 53, 54, 55 | 54, 53, 52, 51, 50 |

The [model tests](../internal/tui/lists_test.go) also cover empty space
below a short page, clicks, the field above the list and a network prompt
that still requires Enter. [CI](https://github.com/blisspixel/nemalo/actions/runs/52210997066)
passed all 15 jobs after a test-only change to the download stall fixture.
The terminal replay injected mouse reports into a pseudoterminal.
Keep [#70](https://github.com/blisspixel/nemalo/issues/70) open for
[physical mouse checks](ACCEPTANCE.md#crossing-a-page-without-moving-the-pointer)
in all four terminals.

### Citation and PDF checks on 2026-12-27

On Windows amd64, the README acquisition of `gutenberg:1342`, file
`1342.epub.noimages`, produced 611,793 bytes with SHA-256
`4e071b337675219acf156126b0676b26d4f6332c523c1c0edb2f0678001eea3d`.
The provider declared 609,138 bytes without a checksum. The acquisition
recorded the difference and checked the response length. Import preserved
the file. The packet listed `Austen, Jane`. Verified package export found
`Jane Austen` without a role, `1998-06-01` and no publisher. On 0.6.3 the
CSL-JSON and RIS dates included the day while BibTeX kept only year and month.
The 0.6.4 source build exported `date = {1998-06-01}` alongside both fields.
This automated check of one edition leaves the person-run provider sample
in [#151](https://github.com/blisspixel/nemalo/issues/151) open.

The 80,000-line PDF regression previously hit its five-second limit on
[macOS Intel under race instrumentation](https://github.com/blisspixel/nemalo/actions/runs/52114459183/job/161144734576).
On Windows amd64 (Ryzen 9 5950X, Go 1.27.5), running
`go test -run '^$' -bench '^BenchmarkShortTextRuns$' -benchtime=5x -count=3 ./internal/pdftext`
before and after the lexer and font changes gave median values of 63.90 and
14.18 ms per page, 880,202 and 240,179 allocations, and 24.01 and 11.21 MB
allocated respectively. These are local results for a synthetic page with
many short runs. The race test keeps its deadline and exact 879,999-byte
assertion. Three local race runs of `TestReviewRegressions` passed.

### Gutenberg citation sample on 2026-12-27

On Windows amd64 at [4fa22e1](https://github.com/blisspixel/nemalo/commit/4fa22e1ffb4218105c005893f6553fc13c01ccb2),
the automated sample used the first 50 ebook records in
[Foundations](../collections/foundations.json) in manifest order, ending
at `pg-5001`. For each ID `N` the selected file was `N.epub.noimages` from
the Gutenberg mirror, limited to 5 MiB per file. The run reused the 1342
packet above. All 50 receipt records said public domain in the USA. Together
the files contained 21,531,812 bytes. No book or personal library was added
to the repository.

After importing each packet into an isolated library, the check compared
`library citation --json` with `library citation --package --json` on the
same asset. It also counted OPF declarations with
`assessment.InspectEPUBMetadata` and compared the provider receipt.

| Observation | Holdings out of 50 |
| --- | ---: |
| Verified package and unchanged journal metadata digest | 50 |
| Exactly one creator, exported as a roleless author | 49 |
| Explicit creator role | 0 |
| One publication event, matching the exported and receipt dates | 50 |
| Publisher declared in the package | 0 |
| Author or date projected by the journal-only export | 0 |

Record 3283 supplied no creator in either source. Of 49 nonempty names, five
matched exactly and 39 matched after reversing the two comma-separated
parts of the receipt for this comparison only. Five required review. Record
2600 moves a title, and 35, 408, 11030 and 64317 have parenthetical name
expansions in the receipt. A string mismatch cannot establish that two names
refer to different people. The application keeps both sources separate.

This is a curated, single-provider sample. It measures availability, not the
accuracy of treating a roleless creator as an author. Keep the package option
and the journal default. For [#151](https://github.com/blisspixel/nemalo/issues/151),
a person still needs to review roles and differences, verify the example and
record comparable results on 20 permitted Archive and 20 OAPEN EPUBs.
Evaluate the proposed 70% creator and 5% disagreement thresholds only after
that review. [Decision 0142](decisions/0142-source-declared-holding-metadata.md)
already retains packet declarations for display and search. The sample
does not justify a new holding version or automatic provider projection.

### Gutenberg credit review on 2026-12-28

`TestCuratedManifest` compares all 80 ebook credit lists, in order and
including bracketed roles, with the [catalog subset](../collections/gutenberg-catalog.csv).
Both files share a source. Agreement checks transcription only.
The first 50 ebooks above have 75 catalog credits. Across 23 books, 26
credits specify roles (18 translators, four illustrators, three editors
and one introduction author). Record 3283 credits only a translator.
Treating its first credit as an author would introduce a false attribution.

For the five unresolved comparisons in [#151](https://github.com/blisspixel/nemalo/issues/151),
match the receipt and OPF to the same `N.epub.noimages` asset hash.
Record identity and role separately. Positions count ebooks from one.
The catalog issue date helps identify the record and does not establish
the work's original publication date.

| Position | Gutenberg ID | Issued | What to check |
| ---: | ---: | --- | --- |
| 11 | 2600 | 2001-04-01 | Check the placement of `graf` in Tolstoy's name. Keep Aylmer and Louise Maude as translators. |
| 18 | 64317 | 2021-01-17 | Compare F. Scott Fitzgerald with the expansion Francis Scott. |
| 22 | 35 | 2004-10-02 | Check both initials in H. G. Wells against Herbert George. |
| 46 | 408 | 1996-01-01 | Preserve the compound surname Du Bois when comparing W. E. B. with William Edward Burghardt. |
| 47 | 11030 | 2004-02-01 | Compare Harriet A. Jacobs with Harriet Ann Jacobs. Keep Lydia Maria Child as editor. |

As a control, position 2 (1342) has `Austen, Jane, 1775-1817` in the
catalog, `Austen, Jane` in the packet and `Jane Austen` in the package.
Keep those source strings intact when recording the comparison.

### Same passage in two real EPUB files on 2026-12-27

At the same revision, the CLI located the same 24-byte phrase in unit 1 at
UTF-8 byte offsets 27231 through 27254 of both Gutenberg 1342 EPUBs under
`epub-text/2`. The files shared a member path and differed in asset identity.

| File | SHA-256 |
| --- | --- |
| `1342.epub.noimages` | `4e071b337675219acf156126b0676b26d4f6332c523c1c0edb2f0678001eea3d` |
| `1342.epub.images` | `046872ab6d1ca5b8fb78d8e93fa748d58f2e2cc4a098d7f5b9bca005d625d473` |

Eight CLI calls and eight scoped stdio MCP calls passed. In each direction a
48-byte read with selected units produced a fresh evidence reference. Exact
replay matched the original result. Using either the reference or continuation
on the other file returned `stale_reference` with no text, locator, evidence
or continuation. This tests two variants of one work. The native harness
separately covers a translated edition and changed metadata. Repeat on the
candidate before checking off [#63](https://github.com/blisspixel/nemalo/issues/63).

### Compact reads in a Windows host on 2026-12-27

Claude Code 2.1.358 opened the 0.6.4 build from `4fa22e1` over scoped stdio
MCP. A fresh temporary library held one synthetic 400-unit EPUB. A loopback
Messages endpoint prescribed five calls with built-in tools disabled, an
isolated host configuration, no session persistence and no cloud model.
The first four calls used unit 0 and `max_bytes: 400`. The fifth supplied
the first continuation and repeated the compact option.

| Mode | Complete result bytes | Inline bytes | Units in complete result |
| --- | ---: | ---: | ---: |
| `selected` | 2,531 | 2,531 | 1 |
| `none` | 2,320 | 2,320 | 0 |
| Default | 84,110 | 2,310 preview and file notice | 400 |
| `all` | 84,110 | 2,310 preview and file notice | 400 |
| `selected` with cursor | 2,531 | 2,531 | 1 |

Both saved results were reopened and parsed. All four initial results had
the same 199 bytes of text and the same continuation. The fifth returned unit
1 with a new cursor. Counts are UTF-8 bytes of the tool result text delivered
to the endpoint or saved by the host, excluding protocol framing. Temporary
path lengths can change these counts.

Use [compact reads](AGENT-INTEGRATION.md#shared-tool-contract) on every
continuation. This trial establishes the host's file and preview behavior.
It cannot tell whether an existing person or workflow depends on the full
manifest. Keep the default until [#153](https://github.com/blisspixel/nemalo/issues/153)
has that evidence.

### PDF replay and Windows builds on 2026-12-30 UTC

After [#210](https://github.com/blisspixel/nemalo/pull/210), main at
[`3f5c3ec`](https://github.com/blisspixel/nemalo/commit/3f5c3ec0675ad64a38d37f6b41dafd1476de1138)
passed [15 CI jobs](https://github.com/blisspixel/nemalo/actions/runs/52802548439)
and [five CodeQL jobs](https://github.com/blisspixel/nemalo/actions/runs/52802548389).
All six native targets passed the [expanded PDF checks](../internal/nativecheck/testdata/pdf/README.md).
Five setup commands, 29 checks per view and two cross-view refusals bring
the total from 34 at v0.6.8 to 65. Replaying a reference from the other
view failed in both directions even with identical page text. These runs
checked Nemalo only. [Downstream retention](OPEN-ISSUES.md#1-confirm-pdf-evidence-across-applications)
still needs a disposable Deepr expert with the retention command.

The [Windows desktop job](https://github.com/blisspixel/nemalo/actions/runs/52802548439/job/163443484999)
confirmed runtime 10.0.16 and SDK 10.0.405 were installed.
All 15 tests passed and the x64 and ARM64 builds each
reported zero warnings and zero errors. Interactive ARM64 use was outside
this check. The dependency graph recognized all three Windows project files.
The Actions history reviewed since December 28 did not establish that
[scheduled version checks](OPEN-ISSUES.md#windows-support-and-dependency-updates)
started. The open Dependabot alert count was zero, a separate observation.

### Release v0.6.8 attestation and gates on 2026-12-30 UTC

Published [v0.6.8](https://github.com/blisspixel/nemalo/releases/tag/v0.6.8)
at 06:33 UTC from [a5bb428](https://github.com/blisspixel/nemalo/commit/a5bb42865b543fd51f98bb4070a60246e2b7ad9b).
[PR #203](https://github.com/blisspixel/nemalo/pull/203) fixed font map
budget handling, mixed citation subjects and pending review messages.
[#205](https://github.com/blisspixel/nemalo/pull/205) corrected stale plan
guidance and added installer identity checks. The later PDF timing test
in [#204](https://github.com/blisspixel/nemalo/pull/204) changed no shipped code.

| Gate on a5bb428 | Result |
| --- | --- |
| [Main CI](https://github.com/blisspixel/nemalo/actions/runs/52667237283) and [CodeQL](https://github.com/blisspixel/nemalo/actions/runs/52667236320) | 15/15 CI jobs and 5/5 analyses passed. No open alerts. Linux amd64 verification and race tests passed. Coverage was 34,502 of 40,402 statements (85.40%). |
| [Installed tools](https://github.com/blisspixel/nemalo/actions/runs/52667310205) | 13 cases per OS passed, including detection, missing tools, archive ingest and PCM continuation. Linux and macOS ClamAV signatures were current. The first Windows runner reported 16-day-old Defender signatures. [Attempt 2](https://github.com/blisspixel/nemalo/actions/runs/52667310205/attempts/2) passed all 13 Windows cases with current definitions 1.469.20.0. |
| [Fuzz](https://github.com/blisspixel/nemalo/actions/runs/52667318521) | Two minutes per target, `targets=46 failed=0`. FuzzPDFASCII85 ran 3,322,131 executions. |
| [Tag CI](https://github.com/blisspixel/nemalo/actions/runs/52684749183) and [package](https://github.com/blisspixel/nemalo/actions/runs/52684749177) | 15/15 tag jobs passed before publication. [Attestation 88744973](https://github.com/blisspixel/nemalo/attestations/88744973) covers six archives and SHA256SUMS. |

The local package built after the tag push matched the hosted artifact,
uploaded digests and public downloads byte for byte. All six binaries
recorded the expected OS and CPU, clean revision and disabled cgo. Each
archive contained the license, notices and guide linked to the tag.
Both downloads passed six checksum and seven workflow attestation checks
against the repository, tag and revision. For v0.6.7 and v0.6.8,
`gh release verify` and `gh release verify-asset` also confirmed the
immutable releases and all eight assets each, including BUILD.txt.

The extracted Linux amd64 executable passed help, version and doctor.
The combined native run passed 39 lifecycle, 173 terminal, 34 PDF and
13 installed-tool cases plus 21 CLI and 16 MCP cross-edition cases and
the RPC checks. The [PDF comparison](#pdf-stream-reproduction-on-2026-12-29)
passed 16 reads, 16 replays, 12 continuations and five refusals without
changing private files. The [consumer trial](OPEN-ISSUES.md#1-confirm-pdf-evidence-across-applications)
remains separate.

Private Linux installs selected 0.6.8 by default and with an explicit pin.
Both matched the extracted executable and uninstalled successfully.
Updating 0.6.7 produced identical bytes. Doctor passed, the update check
found no newer version and rollback restored the exact 0.6.7 executable.

After publication, the [receipt PR installer jobs](https://github.com/blisspixel/nemalo/actions/runs/52695974646)
reported the full a5bb428 release revision for default and pinned installs
on Linux, macOS and Windows, each on amd64 and arm64. The Windows jobs
checked both PowerShell hosts. The native platforms matched all 16 records.

### Literal source import baseline on 2026-12-30

On [22525cc](https://github.com/blisspixel/nemalo/commit/22525cca212c859e36bacd72acfd808cc55b1dbd)
the Linux amd64 CLI refused both preview and apply for nine disposable
inputs. They included Markdown with a combining mark and CRLF, UTF-8 text
with a BOM, TeX, Lean, YAML, BibTeX, binary bytes in a text file, a
70,000-byte line and a symbolic link. All 18 requests exited 1 with
`operation_failed`. Source, library and isolated home snapshots retained
paths, link targets, sizes, modes, modification times and file digests.
The final library check was healthy with zero verified holdings.

The Markdown fixture was exactly `e2 88 91 20 65 cc 81 0d 0a 23 20 54 65 78 74`
in hexadecimal. Its SHA-256 was
`86a4afa2138e36de03360914c281a76cce4a5aba444b056ddc5cc032559b4bf4`.
This checks the current [import boundary](../internal/library/import.go).
No literal decoder or downstream reading support was exercised.

### Reading, recovery and audio trials on 2026-12-30 UTC

- **Provider access.** On cd73193 the Archive search for Pride and
  Prejudice returned five discovery records with a limit of five. The
  [OAPEN control](decisions/0109-oapen-library-handle.md) returned HTTP
  403 on this network for `evaluate oapen:20.500.12657/25287`. Neither
  observation counts as a permitted EPUB sample.
- **Five books.** On the five [Gutenberg packets](#gutenberg-citation-comparison-on-2026-12-29),
  v0.6.7 compacted a disposable library. Reordering invalidated the old
  search selection. A fresh search found a passage in Gutenberg 408 at
  unit 3, byte 2574. Bookmark export, deletion and import preserved its
  note and cursor with a new ID. Reading-list preview worked and a second
  export refused to overwrite the verified book. The v0.6.8 archive
  executable reproduced the saved resume result and all five package
  citations byte for byte. All five holdings verified.
- **Reader state.** On f31d424, 34 network-disabled CLI cases included
  four expected refusals. Wrong-asset bookmarks, stale note plans,
  multi-book note input and an HTTP handoff left no unintended records.
  Unicode notes and the saved PDF offset survived export and import.
- **Recovery.** A stale compaction request preserved library bytes on
  f31d424 and 9a61aba. The latter corrected its misleading import message.
  On f31d424 cleanup refused a changed source and purge refused a one-byte
  holding change. Restore preserved an occupied path and recovered both
  original files after the conflict cleared. A filtered recovery run timed
  out at 25 minutes. The active case then passed alone. The full shuffled
  race run on 9a61aba across library, app and staging passed 596 top-level
  tests in 671 seconds. One Windows-only attribute case skipped on Linux.
- **Audio.** On a5bb428, four decoded ranges of a synthetic stereo AAC
  M4B reproduced all 99,360 mono samples at 48 kHz from an independent
  sequential FFmpeg decode. A 2,478-sample overlap starting at sample
  32,743 and its evidence replay matched exactly. Five invalid selections
  returned no audio or evidence. No speaker or chapter alignment test ran.
- **Jobs.** On a5bb428, 37 shuffled jobs and RPC tests passed under race
  detection. Eight offline CLI processes exercised a torn journal tail
  and simulated owner loss. One interruption record survived. Repeated
  reads agreed and two late cancel attempts preserved journal bytes. No
  actual network transfer was interrupted.

The 0.6.8 Linux pre-release benchmarks on f31d424 used three runs of
three iterations each with GOMAXPROCS=3. Passage search took 156 to
241 ms per operation for the synthetic 400-unit EPUB and 68 to 84 ms for
the 500-page PDF. The warm 50,000-holding journal benchmark took 182 to
245 ms per operation and allocated about 66.6 MB per operation. These are
local measurements under shared load. Compare cold start and recovery
before deciding whether to change storage.

### Release v0.6.7 attestation and gates on 2026-12-29 UTC

Published [v0.6.7](https://github.com/blisspixel/nemalo/releases/tag/v0.6.7)
at 22:08 UTC from [4b46b88](https://github.com/blisspixel/nemalo/commit/4b46b88796fcd0fb807f14eb4fb96e3386d1eeb3).
[PR #201](https://github.com/blisspixel/nemalo/pull/201) corrected PDF streams
after the terminal and citation changes in [#198](https://github.com/blisspixel/nemalo/pull/198)
and [#199](https://github.com/blisspixel/nemalo/pull/199).

| Release check | Observed result |
| --- | --- |
| [Main CI](https://github.com/blisspixel/nemalo/actions/runs/52572301537) and [CodeQL](https://github.com/blisspixel/nemalo/actions/runs/52572298682) | 15/15 jobs and 5/5 analyses passed. No open code scanning alerts. Local Linux amd64 verification passed with 85.36% aggregate coverage, race detection, 173 terminal cases, cross-edition, RPC and 34 PDF cases. |
| [Installed tools](https://github.com/blisspixel/nemalo/actions/runs/52572338053) | 13 cases per OS passed, including detection, archive ingest, missing tools and PCM continuation. ClamAV signatures on Linux and macOS and Defender signatures on Windows were current. |
| [Fuzz](https://github.com/blisspixel/nemalo/actions/runs/52572333722) | Two minutes per target, `targets=46 failed=0`. FuzzPDFASCII85 ran 2,708,310 executions. |
| [Tag CI](https://github.com/blisspixel/nemalo/actions/runs/52598045469) and [package](https://github.com/blisspixel/nemalo/actions/runs/52598045501) | All 15 tag jobs passed before publication. [Attestation 88548863](https://github.com/blisspixel/nemalo/attestations/88548863) covers six archives and SHA256SUMS. |

After pushing the tag, the local package matched all eight workflow files,
uploaded digests and public downloads, including BUILD.txt. Both downloads
passed all six checksums and seven attestation checks against the release
workflow, repository, tag and revision. All executables recorded the expected
OS, CPU, clean commit and disabled cgo. Each archive included the license,
notices and a guide linked to the tag.

The extracted Linux amd64 executable passed help, version, doctor and the
[offline PDF comparison](#pdf-stream-reproduction-on-2026-12-29). Both views
passed 16 reads, 16 replays, 12 continuations and five refusals in total.
Private state stayed unchanged. Deepr 2.51.18 lacks `expert retain-nemalo`.
Verify downstream quotations, page locators and zero writes for rejected
inputs on a compatible client before closing #200.

In a private directory, scripts/install.sh selected 0.6.7 both unpinned
and with `--version 0.6.7`. Each executable matched the extracted binary
and uninstall removed it. Updating from 0.6.6 produced the same bytes.
Doctor passed, `update --check` found no newer release and rollback restored
the original 0.6.6 bytes.

### Release v0.6.6 attestation and gates on 2026-12-28 UTC

Published [v0.6.6](https://github.com/blisspixel/nemalo/releases/tag/v0.6.6)
at 23:53 UTC from [c9e671c](https://github.com/blisspixel/nemalo/commit/c9e671c361d357c70e04ea4230f1037c4be4226c).
[PR #190](https://github.com/blisspixel/nemalo/pull/190) fixed wheel handling,
[#193](https://github.com/blisspixel/nemalo/pull/193) preserved filtered
positions and evidence selections, [#194](https://github.com/blisspixel/nemalo/pull/194)
added compact navigation and [#196](https://github.com/blisspixel/nemalo/pull/196)
kept bookmarks and covers within their library and retained translator credits.
[Recovery tests](https://github.com/blisspixel/nemalo/pull/195) also exercise
replay after restoring a stopped copy.

| Gate on the release commit | Result |
| --- | --- |
| [Main CI](https://github.com/blisspixel/nemalo/actions/runs/52389967005) and [CodeQL](https://github.com/blisspixel/nemalo/actions/runs/52389966061) | 15/15 CI jobs and 5/5 analyses passed. No open code scanning alerts. Linux amd64 local verification measured 85.74% aggregate statement coverage. Race, executable, terminal, cross-edition and RPC checks passed. |
| [Installed tools](https://github.com/blisspixel/nemalo/actions/runs/52390012389) | 13 cases passed per OS. ClamAV signatures on Linux and macOS and Defender signatures on Windows were current. Detection, archive ingest, missing tools, decoding and PCM continuation passed. |
| [Fuzz](https://github.com/blisspixel/nemalo/actions/runs/52390006936) | Two minutes per target, `targets=45 failed=0`. |
| [Tag CI](https://github.com/blisspixel/nemalo/actions/runs/52405110767) and [package](https://github.com/blisspixel/nemalo/actions/runs/52405110766/job/162103008239) | 15/15 tag jobs passed before publication. [Attestation 88096259](https://github.com/blisspixel/nemalo/attestations/88096259) covers the six archives and `SHA256SUMS`. |

After pushing the tag, `go run ./cmd/package` produced eight files that
matched the workflow download, uploaded digests and public download byte
for byte. For each download all six checksums passed. All seven attested
subjects verified against the repository, release workflow, tag and full
revision. The separate `BUILD.txt` matched. Each archive contained the
license, notices and platform commands linked to the tagged guide.
All six binaries recorded v0.6.6, Go 1.27.5, the expected OS and CPU,
`CGO_ENABLED=0` and the clean release revision. The extracted Linux amd64
build passed help, version and doctor. The eight public assets, release,
attestation and both linked guides returned HTTP 200.

In a private Linux amd64 directory, `scripts/install.sh` selected 0.6.6
unpinned and with `--version 0.6.6`. The binaries matched the extracted
archive and uninstall removed the executable. A separate update from
0.6.5 produced the same binary, doctor passed and `update --check` found
no newer release. Rollback restored the exact prior bytes.

**Cross-edition and citation checks.** A clean Linux amd64 build made
46 CLI and 46 scoped stdio MCP content calls across two synthetic editions.
The initial 80 calls included 16 cross-interface v3 replays and 40 expected
refusals without content. Twelve more calls tested a second source path
for identical bytes. Only the affected holding's old references failed
with binding `holding`. Fresh evidence replayed exactly. Both unscanned
editions remained in review.

Sixteen offline citation calls compared CSL, BibTeX, RIS and JSON twice
each with and without package declarations. The synthetic EPUB supplied
an explicit author, editor, translator, publisher and leap date 2024-02-29.
The roleless creator did not displace the explicit author. Repeat outputs
matched and file hashes stayed unchanged. These checks do not establish
the accuracy of credits in a provider's catalog.

### Keyboard walkthrough on 2026-12-28

On the v0.6.6 Linux amd64 release commit, private tmux 3.8 sessions used
scripted input at 120 by 34 in panels and 80 by 34 in plain mode. Colour,
covers and motion were off. Without function keys, Ctrl+O reached local
Gutenberg search, identifier order, the full report for `gutenberg:11`,
format changes, results focus, citation, evidence, Jobs and budget changes.
In the evidence report `r` replayed the passage. Escape canceled initialization,
import, cleanup and collection acquisition reviews. All eight source and
library file hashes stayed unchanged. Initialization and intake folders
remained empty.

Both layouts and standalone Read found Beacon 017 at unit 17, bytes 0 to
10 exclusive. The CLI returned the same passage at offset zero. In a
separate resize check down to 40 by 20, changing either input's spelling
blocked Enter, `p`, `w`, `s` and `a` on the old selection. Restoring the
path or reloading with `u` and selecting the match again reached document
18 of 400. Returning from filtered details restored the original row.
Physical input, screen readers and magnifiers still need [separate sessions](ACCEPTANCE.md).

### Scoped notes on 2026-12-28

At the same release commit, two rounds of three Linux amd64 stdio clients
ran `notes_list` on isolated synthetic Libby-style notes. Two readers shared
the public directory scope. A third had only the private directory.
All 18 allowed calls and 52 refusals behaved as expected. Paths outside
scope, file and directory links and parent traversal returned no entries
or batch counts. Private and missing controls matched after normalizing
the supplied path. No private title, quote, annotation, URL, library ID,
batch ID or source digest appeared in public results. Text and structured
results agreed across all 70 calls. Six file hashes were unchanged.
The notes were unmatched. This checks separate directory scopes only.
Per-note permissions, device access and revocation remain outside this
trial for [#177](https://github.com/blisspixel/nemalo/issues/177).

### Release v0.6.5 attestation and gates on 2026-12-28 UTC

Published [v0.6.5](https://github.com/blisspixel/nemalo/releases/tag/v0.6.5)
at 02:09 UTC from [bd8357b](https://github.com/blisspixel/nemalo/commit/bd8357bb5a9e4de80c652c23d633ae7335b7246e).
[PR #188](https://github.com/blisspixel/nemalo/pull/188) changed EPUB
citations and PDF extraction. The Gutenberg sample, two-file replay and
compact host reads above were repeated on its merged commit `86985fe`.
Inspection of the package found that its usage guide still described every
build as a prerelease and linked to `main`. The
[v0.6.4 tag](https://github.com/blisspixel/nemalo/tree/v0.6.4)
remains a test record. [PR #189](https://github.com/blisspixel/nemalo/pull/189)
corrected the guide before publication.

- [Main CI](https://github.com/blisspixel/nemalo/actions/runs/52181153490)
  passed 15/15 across six native targets, six installers and three desktop
  shells. [CodeQL](https://github.com/blisspixel/nemalo/actions/runs/52181153357)
  passed 5/5 with zero open alerts. On Windows amd64, `go run ./cmd/verify`
  passed with 85.68% aggregate statement coverage. Race, reparse-point,
  private decoder and native executable checks passed on the same commit.
- [Installed tools](https://github.com/blisspixel/nemalo/actions/runs/52181157657)
  passed 13 cases on each of Linux, macOS and Windows. Scanner signatures
  were current. ClamAV and Defender detected the test file. The cases also
  covered 7-Zip, FFmpeg, missing tools and PCM continuation.
  [Fuzz](https://github.com/blisspixel/nemalo/actions/runs/52181160855)
  logged `targets=45 failed=0`.
- [Tag CI](https://github.com/blisspixel/nemalo/actions/runs/52195955007)
  passed 15/15 before publication. The [packaging job](https://github.com/blisspixel/nemalo/actions/runs/52195954915/job/161406349624)
  produced [SLSA attestation 87626139](https://github.com/blisspixel/nemalo/attestations/87626139)
  for the six archives and `SHA256SUMS` (Rekor log index `4606249047`).
  Both the workflow download and the published download matched all eight
  local `go run ./cmd/package` files, including `BUILD.txt`. All six
  checksums and seven attestations verified in both downloads against the
  expected files, repository, workflow, tag and source revision.
- Each archive had the correct platform commands and tagged guide URL.
  The extracted Windows amd64 executable passed `help`, `doctor --json`
  and `version --json`. Embedded metadata matched `v0.6.5`, `go1.27.5`,
  `CGO_ENABLED=0`, the full commit above and `vcs.modified=false`.
  The guide, release, attestation and eight asset URLs returned HTTP 200.
- After publication, `scripts/install.ps1` in an isolated directory with
  `-NoPath` selected 0.6.5 unpinned and with `-Version 0.6.5`. Both checked
  archive SHA-256 `e2a0bcab2e99b5e851f8c3c816aea4506be93c1a35f66bdea5ccf694b2cd0f04`.
  Uninstall removed the executable. A separate `nemalo update` from 0.6.3
  installed the same binary and kept the rollback copy. Doctor passed and
  the update check reported no newer release.

### Release v0.6.3 attestation and gates on 2026-12-27 UTC

Published [v0.6.3](https://github.com/blisspixel/nemalo/releases/tag/v0.6.3)
at 12:37 UTC from `cbca80a228e31dd086ca8fdbb366a7180234cf56`
([PR #185](https://github.com/blisspixel/nemalo/pull/185) and
[Wave 73 / PR #186](https://github.com/blisspixel/nemalo/pull/186)).

- [Main CI 52094464253](https://github.com/blisspixel/nemalo/actions/runs/52094464253)
  passed all 15 jobs across Linux, macOS and Windows after rerunning the
  throttled `native (windows-latest)` job.
  [CodeQL 52094464144](https://github.com/blisspixel/nemalo/actions/runs/52094464144)
  passed all five analyses (`Analyze (actions)`, `Analyze (c-cpp)`,
  `Analyze (csharp)`, `Analyze (go)`, `Analyze (swift)`), and the repository
  reported zero open alerts.
- [Installed tools 52094471366](https://github.com/blisspixel/nemalo/actions/runs/52094471366)
  passed 3/3 across Linux, macOS and Windows.
  [Fuzz 52094474590](https://github.com/blisspixel/nemalo/actions/runs/52094474590)
  logged `targets=45 failed=0`.
- [Tag CI 52106077040](https://github.com/blisspixel/nemalo/actions/runs/52106077040)
  passed 15/15 before publication.
  [Release package 52106077041](https://github.com/blisspixel/nemalo/actions/runs/52106077041)
  ([job 161118022092](https://github.com/blisspixel/nemalo/actions/runs/52106077041/job/161118022092))
  produced [SLSA attestation 87439456](https://github.com/blisspixel/nemalo/attestations/87439456)
  for six archives and `SHA256SUMS` (Rekor log index `4596149452`).
- All six archives, `SHA256SUMS` and `BUILD.txt` from the workflow artifact
  matched the local `go run ./cmd/package` output byte for byte after tagging.
  All six archive checksums matched `SHA256SUMS`. The extracted Windows amd64
  binary passed `version --json` and `doctor --json`; `go version -m` confirmed
  `v0.6.3`, `go1.27.5`, `CGO_ENABLED=0`, revision
  `cbca80a228e31dd086ca8fdbb366a7180234cf56` and `vcs.modified=false`.
- After publication, all eight downloaded release assets matched the local
  packaged bytes byte for byte, all six archive checksums matched `SHA256SUMS`,
  and all seven subjects passed `gh attestation verify` against
  `blisspixel/nemalo`, `release.yml`, tag `v0.6.3` and commit `cbca80a228e3`.
  The release page, attestation page and all eight asset download URLs
  returned HTTP 200. With an isolated `-Dir` and `-NoPath` on Windows amd64,
  `scripts/install.ps1` selected `0.6.3` (`cbca80a228e31dd086ca8fdbb366a7180234cf56`)
  both unpinned and with `-Version 0.6.3` (verifying `87c687a9d07f43df1154fe9751d0216063465ea1bf678b5e86927c12827ac7ef`),
  and `-Uninstall` removed `nemalo.exe`.

### Release v0.6.2 attestation and gates on 2026-12-27 UTC

Published [v0.6.2](https://github.com/blisspixel/nemalo/releases/tag/v0.6.2)
at 01:02 UTC from `361b48a4601175d6101eb4b915d1a69c0abd415e`
([Wave 72](https://github.com/blisspixel/nemalo/pull/182)).

- [Main CI 52019403051](https://github.com/blisspixel/nemalo/actions/runs/52019403051)
  passed all 15 jobs across Linux, macOS and Windows.
  [CodeQL 52019401870](https://github.com/blisspixel/nemalo/actions/runs/52019401870)
  passed all five analyses. The repository reported zero open alerts.
- [Installed tools 52019414087](https://github.com/blisspixel/nemalo/actions/runs/52019414087)
  passed 3/3. The logs confirmed ClamAV on Linux and macOS, Defender on
  Windows, and 7-Zip and FFmpeg on all three.
  [Fuzz 52019417112](https://github.com/blisspixel/nemalo/actions/runs/52019417112)
  logged `targets=41 failed=0` at two minutes per target.
- [Tag CI 52029429771](https://github.com/blisspixel/nemalo/actions/runs/52029429771)
  passed 15/15 before publication.
  [Release package 52029429830](https://github.com/blisspixel/nemalo/actions/runs/52029429830)
  ([job 160872052374](https://github.com/blisspixel/nemalo/actions/runs/52029429830/job/160872052374))
  produced [SLSA attestation 87270293](https://github.com/blisspixel/nemalo/attestations/87270293)
  for six archives and `SHA256SUMS` (Rekor log index `4595014574`).
- All six archives, `SHA256SUMS` and `BUILD.txt` matched the local
  `go run ./cmd/package` output byte for byte after tagging. All six
  checksums passed. The extracted Linux amd64 binary passed `version --json`
  and `doctor --json`. Through `go version -m` we confirmed `v0.6.2`,
  `go1.27.5`, `CGO_ENABLED=0`, the release revision and `vcs.modified=false`.
- After publication, all eight downloaded assets matched the workflow files.
  `sha256sum -c SHA256SUMS` passed 6/6. All seven subjects passed
  `gh attestation verify` against `blisspixel/nemalo`, the `release.yml`
  workflow, tag and commit. The attestation page returned HTTP 200.
  With isolated `HOME` and `NEMALO_INSTALL_DIR` on Linux amd64,
  `scripts/install.sh` selected the release commit both unpinned and with
  `--version 0.6.2`. Each printed one complete `Installed` line.
  `--uninstall` removed the executable.

### Sequential MCP reads on 2026-12-27 UTC

On Linux amd64, `TestMCPCompactReplayJourneysUnderByteBudgets` read a
synthetic 400-unit EPUB in process. A separate `content_units` call cost
82,946 bytes of MCP `TextContent` before reading any text. To measure a
sequential read without that cost, the test starts at unit zero and follows
the returned cursor for nine more reads with `max_bytes: 400`.

| Units requested on every call | Total response bytes for ten reads |
| --- | ---: |
| Default (`all`) | 841,682 |
| `selected` | 25,892 |
| `none` | 23,782 |

The test compares the decoded results after removing the units list,
including text, locators, gaps and continuations. Both compact paths must
stay under 8 KiB per response and 50,000 bytes total on this fixture.
Path lengths affect the measurements. These are payload bytes, excluding
transport overhead. A person still needs to observe whether a consuming
host relies on the full list before changing the default
([issue 153](https://github.com/blisspixel/nemalo/issues/153)).

### Compact MCP response measurements on 2026-12-22

In-process `internal/mcpserver` (`TestMCPCompactReadSizesAndBudgets` and
`TestMCPCompactReplayJourneysUnderByteBudgets`) measured exact `TextContent`
payload sizes across synthetic fixtures using `max_bytes: 4096` (keeping the
default `units: "all"` for compatibility while updating MCP instructions,
`content_read` tool description, and `SKILL.md` to guide callers to `content_units`
once plus `units: "selected"` / `"none"`):

| Synthetic fixture | `units: "all"` (bytes) | `units: "selected"` (bytes) | `units: "none"` / `include_units: false` (bytes) |
| --- | --- | --- | --- |
| 60-unit EPUB (`epub-text/2`) | 14,540 | 2,581 | 2,370 |
| 400-unit EPUB (`epub-text/2`) | 84,160 | 2,581 | 2,370 |
| 2,048-unit EPUB (`epub-text/2`) | 421,950 | 2,481 | 2,270 |
| 500-page PDF (`pdf-text/1`) | 70,456 | 2,307 | 2,164 |

Scripted replay budgets on the 400-unit EPUB measured `841,902` bytes across 10
sequential `400`-byte `units: "all"` reads versus `24,002` bytes with
`units: "none"` (35.1x smaller), `6,817` bytes for `content_locate` plus
evidence-backed `content_read` (`units: "selected"`), and `2,872` bytes for a
`content_search` hit read (`units: "selected"`). Extended mixed-library checks
in `TestMCPExtendedCompactListAndSearchBudgets` across 14 distinct holdings
(including 400-unit EPUB and 500-page PDF) measured `6,634` bytes for
paginated `library_list` (`limit: 10, offset: 0`), `2,873` bytes for page 2
(`offset: 10`, 4 holdings), `9,761` bytes for `content_search`, and `2,308`
bytes for follow-up `content_read` (`units: "selected"`). Deciding whether to
change the MCP server default from `"all"` to `"selected"` stays gated on a
person-run host session in issue 153.

### Verified derivation reuse benchmarks on 2026-12-22

Measured on `go1.27.5 windows/amd64` (AMD Ryzen 9 5950X 16-Core Processor) on
synthetic fixtures before and after Wave 34 (`validateAndParseManaged` single-pass
journal parsing, request-scoped `content.LoadPassageBook`, and 64 MiB
`content.DerivationCache` under [decision 0130](decisions/0130-reuse-verified-derivation.md)):

| Benchmark | Baseline | After Wave 34 | Ratio |
| --- | --- | --- | --- |
| `BenchmarkStageReadAssetEPUB400` (bytes + SHA-256) | 816,602 ns/op | - | stage baseline |
| `BenchmarkStageLoadEPUBText400` (extract 400 units) | 15,822,376 ns/op | - | 19.4x vs read |
| `BenchmarkStagePDFExtract500` (extract 500 pages) | 4,492,827 ns/op | - | stage baseline |
| `BenchmarkLockedManaged_100KiB` | 9,427,279 ns/op (3.02 MB/op) | 4,488,727 ns/op (1.59 MB/op) | 2.1x faster |
| `BenchmarkLockedManaged_1MiB` | 67,365,288 ns/op (30.31 MB/op) | 36,103,893 ns/op (15.93 MB/op) | 1.9x faster |
| `BenchmarkLockedManaged_3500KiB` | 218,894,433 ns/op (102.68 MB/op) | 112,785,220 ns/op (54.03 MB/op) | 1.9x faster |
| `BenchmarkPassageSearch400Units` (400-unit EPUB) | 9,407.73 ms/op (4,634.1 MB/op, 25,695,446 allocs) | 29.77 ms/op (15.68 MB/op, 64,398 allocs) | 316.0x faster |
| `BenchmarkPassageSearch500PagesPDF` (500-page PDF) | 5,466.50 ms/op (2,442.6 MB/op, 15,107,573 allocs) | 11.01 ms/op (5.91 MB/op, 30,630 allocs) | 496.7x faster |
| `BenchmarkSequential4KiBReads1MiB` vs `Cached` (~256 reads) | 14,712.19 ms/op (8,436.4 MB/op, 6,404,115 allocs) | 909.22 ms/op (61.05 MB/op, 186,180 allocs) | 16.2x faster |

`TestPassage400UnitsCallCountsAndCacheReuse` verified that one `SearchPassages`
call over a 400-unit EPUB performs 1 journal parse, 1 asset verification read,
and 1 EPUB extraction pass (down from 401+), and 20 sequential cached reads
perform 20 fresh byte/SHA-256 verifications with 1 EPUB extraction pass.
`TestMCPCompactReplayJourneysUnderByteBudgets` wall time dropped from 9.86 s to
0.53 s.

### Journal capacity measurements on 2026-12-22

Measured on `go1.27.5 windows/amd64` (AMD Ryzen 9 5950X 16-Core Processor) on
synthetic fixtures via `TestJournalCapacityMeasurements` and
`BenchmarkLockedManaged` ([decision 0133](decisions/0133-journal-headroom-and-typed-capacity-refusal.md)):

| Operation or fixture | `operations.jsonl` bytes | `holdings.jsonl` bytes | Note |
| --- | --- | --- | --- |
| Single EPUB import (`Apply: true`) | 1,302 B | 592 B | `import_intent` + `holding` + `import_completed` |
| Single EPUB rescan promotion (`Apply: true`) | 952 B | 608 B | `rescan_intent` + `holding` + `rescan_completed` |
| Single MP3 track import (`Apply: true`) | 1,303 B | 554 B | `import_intent` + `holding` + `import_completed` |
| Synthetic ceiling to 4 MiB / 8 MiB caps | 4,193,685 / 4,194,304 B | 1,861,674 / 8,388,608 B | 3,528 holdings hit `operations.jsonl` limit first (~22.2% holdings usage) |
| `BenchmarkLockedManaged_100KiB` | - | - | 4,559,253 ns/op |
| `BenchmarkLockedManaged_1MiB` | - | - | 35,803,339 ns/op |
| `BenchmarkLockedManaged_3500KiB` | - | - | 112,076,780 ns/op |

### Journal compaction, 50k warm cache, PDF/Accessibility citations, and KOReader/TUI checks on 2026-12-22

Measured on `go1.27.5 windows/amd64` (AMD Ryzen 9 5950X 16-Core Processor) for
Waves 39 through 41 ([decisions 0134](decisions/0134-journal-compaction-and-v2-capacity.md),
[0135](decisions/0135-epub-accessibility-and-pdf-package-citations.md), and
[0136](decisions/0136-koreader-notes-and-tui-lists.md)):

- **Schema v2 capacity and warm SHA-256 parse cache (`internal/library/wave39_test.go`):**
  `TestWave39V2CapacityOver50000HoldingsAndV1Refusal` opened and verified 50,001
  holdings under schema version 2 (`operations_sequence=100002`, warm cached
  `lockedManaged` `28.14 ms`), confirming immediate `journal.jsonl has schema_version 2`
  refusal by schema-1-only parsers. `BenchmarkLockedManaged_50kCached-32`
  measured `25,007,848 ns/op` (`25.01 ms/op`, `213 allocs/op`).
  `TestWave39ReCompactionCrashSafeAtEveryStage` and
  `TestWave39CompactCrashRecoveryAtEveryStage` verified lossless recovery across
  simulated crashes at `compact_intent`, `holdings`, and `journal`.
- **10-second local parser fuzzing smokes (`internal/pdftext`, `internal/assessment`, `internal/app`, `internal/library`):**
  `FuzzParsePDFXMPMetadata` (`928,042` execs),
  `FuzzParseEPUBCitationMetadata` (`198,801` execs),
  `FuzzEvidenceReference` (`599,368` execs), and
  `FuzzParseReadingNotes` (`1,137,256` execs) all passed cleanly.

### Installed-tool acceptance

The `--installed-tools` mode in
[decision 0093](decisions/0093-native-installed-tool-acceptance.md) adds 13 cases
after the original 39, using only explicitly named executables. On 2026-10-24 the
candidate harness passed all 39 and all 13 on Linux against the clean `1ee0051`
executable with ClamAV 1.5.4 (signatures 28163), 7-Zip 26.04 and FFmpeg/FFprobe
n9.0.2. The child PATH was `/usr/bin` alone; there, `7z` is a 37-byte wrapper, so
its recorded hash is the wrapper's. The clean EPUB scan reported no detections
and the 68-byte EICAR file returned findings with unchanged bytes. Without the
tools, the 7z archive was listed as not imported and the decode check reported
FFmpeg unavailable; with them, the member imported as checked and decoding
passed. `mp4-pcm/1` reported 88,200 samples whose full hash equaled the harness's
own reference decode, and both 500-sample ranges matched it exactly. Archive,
source and library bytes stayed unchanged across reads and refusals.

The same review found that doctor reported 7-Zip unavailable when only `7zz`
was installed, as with Homebrew's `sevenzip` formula, although intake used it.
Doctor now uses intake's discovery; the regression test failed before the fix.
Offline tests cover selection refusals, shadowed executables, Defender roots,
case order and failures that stop later work.

Dispatched
[installed-tools run 40131545308](https://github.com/blisspixel/nemalo/actions/runs/40131545308)
passed all 39 and all 13 cases on all three hosted OSes against clean `392f21f`
executables, with ordinary
[CI 40131539453](https://github.com/blisspixel/nemalo/actions/runs/40131539453)
(all six jobs) and
[CodeQL 40131539333](https://github.com/blisspixel/nemalo/actions/runs/40131539333)
passing at the same head:

| OS | Scanner | 7-Zip | FFmpeg | Decoded samples |
| --- | --- | --- | --- | --- |
| Linux amd64 | ClamAV 1.5.4, signatures 28163 | 23.01 | 6.1.1 (Ubuntu) | 89,088 |
| macOS arm64 | ClamAV 1.5.4, signatures 28163 | 26.04 `7zz` (Homebrew) | 9.0.2 | 88,200 |
| Windows amd64 | Defender platform 4.18.26090.9-0, signatures 1.461.186.0 | 26.04 | 9.0.2 (Chocolatey) | 88,200 |

The macOS run is the first with only `7zz`: doctor reported 7-Zip available and
intake used it. On Windows the Defender `Platform` folder held a version folder
and a `CurrentVersion` junction to it. Nemalo's resolution selected the junction,
as Microsoft's documented name-descending folder choice also would, so the same
platform binary ran. Ubuntu's older FFmpeg decoded the same synthetic tone to a
different sample count than 9.0.2; each run matched its own reference decode
exactly. Decoded sample counts therefore describe one installed decoder, not a
portable fact about the file. An earlier dispatch at `b49bdaa` passed Linux and
macOS; its Windows job failed in the workflow's own folder sort, before any
case, because of that junction. Tool versions follow the runner images and are
recorded, not pinned. This is selected installed-tool behavior, not detection
coverage, every archive layout or codec, or a release.

### Terminal keyboard and cursor access

The first accessibility increment
([decision 0094](decisions/0094-terminal-keyboard-and-cursor-access.md)) found
that actions in several views had only a function key (F2 to F10) and that
text fields hid the terminal cursor. `Ctrl+O` now lists each view's function-
and control-key actions and runs one through its normal handler; fields place
the real cursor. New model tests cover per-mode contents, dispatch, refusal
while busy or in a review, physical review confirmation and wide characters.
The first native run also caught the harness's own wrong field label and an
identical-screen replay step, both corrected in the harness. On 2026-10-24 a clean exact Linux executable passed all 55 native
terminal cases, including the real cursor visible at column 84 of the focused
field and `Ctrl+O` reaching the citation report without a function key. Hosted
[CI 40135336281](https://github.com/blisspixel/nemalo/actions/runs/40135336281)
and the `main` push run
[40136786114](https://github.com/blisspixel/nemalo/actions/runs/40136786114)
passed all six jobs at `dbd0470`, so all 55 terminal cases passed under a real
macOS PTY and Windows ConPTY too. A person's screen reader, magnifier and
keyboard-only review remains required.

### Covers in real Kitty and Ghostty windows

On 2026-10-27 the `0.1.0-alpha.22` executable (`8b550bf`) was run in real
terminal windows on Linux 7.2 under Hyprland 0.56.2, against a library holding
one synthetic EPUB whose package declares a 600 by 900 PNG `cover-image`
([decision 0105](decisions/0105-local-epub-covers.md)). This was an agent-run
session, not a person's review. A small PTY relay inside each window passed
Nemalo's output to the terminal unchanged, sized the PTY to the window and sent
scripted keys (Alt+6, Enter, F6, Enter, Escape, Ctrl+C) while ignoring local
input; screenshots were taken after each key.

| Terminal | Details open | After Escape | Exit |
|---|---|---|---|
| Ghostty 1.3.1 | Cover drawn in 13 by 10 cells at the image's aspect ratio, `Cover  declared PNG, 600 x 900` | Image gone, list and side panel redrawn with no residue | Alternate screen left, terminal restored |
| Kitty 0.49.2 (official build) | Same | Same | Same |

The output contained one transmission
(`a=T,f=100,t=d,i=16,U=1,c=13,r=10,q=2`) and one deletion (`a=d,d=I,i=16`)
in each terminal. In the split layout at about 120 columns the side Details
panel is narrower than the 60-column minimum and shows no cover; the cover
appears when Enter opens details at full width, as designed. A window resize
while a cover is shown and mouse input were not observed here.

On 2026-10-28 the same session continued in WezTerm nightly 20261026-082628
(the official Ubuntu 24.04 build; the 20240203 release opens no window under
this Hyprland). A probe showed that a Kitty graphics placement survives text
written into its cells, that iTerm2 inline images are erased cell by cell, and
that re-placing with `a=p` removes the image. A first direct placement in
Nemalo then showed no image when details opened and only a two-cell strip after
the Actions palette closed: the renderer's erase-character writes blanking the
box reached the terminal after the placement. The fix places the image only
after that frame
([decision 0105 amendment](decisions/0105-local-epub-covers.md#amendment-2026-10-28-wezterm)).
A replay checker run on the TUI's real output in a 120 by 41 PTY, with
`TERM_PROGRAM=WezTerm` and the keys Alt+6, Enter, F6, Enter, Ctrl+O, Escape,
PgDn, PgUp, Escape, Ctrl+C, counted writes into placed cells before their
deletion: 20 with the wait disabled, 0 with it, across two placements and two
deletions. The display slept before the fixed build could be photographed in
WezTerm, so that Linux image is still unphotographed.

On 2026-12-03 the published `0.1.0-alpha.29` executable (`008188c`) was run
in an awake WezTerm 20240203-110809-5046fc22 window on Windows. There was no
user WezTerm config. The session config set `enable_kitty_graphics = true`
and a 96 by 40 window at 30,30. `NO_COLOR` was unset. The library held one
synthetic EPUB, title Cover Book, with a declared 600 by 900 PNG. Keys were
Alt+6, Enter, F6, Enter, and they were sent only after the window was in
front. The pane read `Cover  declared PNG, 600 x 900`. The 14 by 10 cover
column was empty black: no gradient and no title card. The copied frame
included the coloured review chip, so a drawn image would have been visible.
That matches WezTerm
[1673](https://github.com/wezterm/wezterm/issues/1673#issuecomment-1054311400):
the 20240203 build's bundled ConPTY drops Kitty APC. From `0.1.0-alpha.30`
that build shows the title card and does not read the cover. A WezTerm
window that draws the image is still required before issue 72 can close.

### Native runs on every shipped architecture

[Decision 0099](decisions/0099-native-ci-for-every-shipped-architecture.md) added
Linux arm64, macOS Intel and Windows arm64 to native CI and the installer jobs.
The first run at `2c0b459` passed all twelve jobs; the new runners' harness
executables reported `linux/arm64`, `darwin/amd64` and `windows/arm64`, each
passed all 55 terminal cases, and race passed except on Windows arm64, which Go
does not support. The installers there installed the published `0.1.0-alpha.18`.

### Parser fuzzing

The 24 fuzz targets cover EPUB inspection and extraction, cursors, navigation
lists, PDF text, MP3 and MP4 probing, catalog, edition and Gutenberg RDF
records, PAR2 metadata, ZIP extraction and cleanup proofs, ZIP segments, and
RAR4/RAR5 headers, extras, time metadata and volume accounting. Ordinary tests
replay only their seed inputs. On 2026-10-24 each target was fuzzed for 60
seconds on a 16-thread Linux machine at `62d7abb`: about 170 million executions
in total, from 0.2 million (ZIP extraction) to 17.9 million (MP4 probing), with
no failing input, crash or hang. The dispatched `fuzz.yml` workflow repeats
this on a hosted runner. Fuzzing finds inputs the targets can reach; it does
not prove the parsers correct or bound every resource.

The first hosted run,
[fuzz 40175568819](https://github.com/blisspixel/nemalo/actions/runs/40175568819)
at `de8cebe` with two minutes per target, passed 23 targets and found a real
defect in `FuzzNavigationLists` after 1.2 million executions: a 92-byte EPUB
navigation document made `parseNavList` panic with a copied non-empty
`strings.Builder`. Its frames stored label text in a Builder by value, and
growing the frame stack after label text copied it. A crafted EPUB could
therefore crash the CLI, TUI or MCP server instead of being refused. The NCX
parser had the same latent pattern without a fuzz target. Both now keep label
text as copyable bytes. The failing input is a committed corpus case, a
deterministic test panicked before the fix and passes after it, and the fuzz
target now also exercises the NCX parser; three further minutes, 8.9 million
executions, found nothing else.

## Cited evidence and citation export

On 2026-10-23, local verification of the
[evidence/citation contract](CONTENT-ACCESS.md#evidence-and-citation-export)
passed formatting, build, vet, pinned Staticcheck, offline tests, 86.9% aggregate
statement coverage and govulncheck with no reported vulnerabilities. Full native
cgo race tests and Windows cross-vet passed. Focused synthetic checks cover exact
EPUB/PDF ranges, gaps, legacy result parity, original audio clocks and payload
hashes, complete decoded-output identity, canonical replay and different requested
bounds, metadata conflicts/withdrawal/limits, shared-reader writer exclusion,
cancellation, failure discard, scopes and independent decoder permission.

The compiled CLI and an actual stdio MCP process returned identical data for
four permitted fixture selections and their exact replays: Pride and Prejudice
declared contents, Attention Is All You Need version 7 PDF page index 7, The Art
of War MP3 bytes, and a cached LibriVox MP4 decoded range. The last explicitly
invoked FFmpeg n9.0.2, returning 500 mono samples at decoder-output positions
10000..10500 in a 1044-byte WAV, with complete sequential output identity. It
does not establish original-packet, chapter or presentation mapping. File
inventories and hashes of the copied validation libraries remained unchanged.
This installed-tool/process evidence is Linux-specific; all native hosted
platform acceptance is still required.

Actual CLI citation item arrays for Pride and Prejudice, Vindication, Montaigne
and arXiv `1706.03762v7`/`v1` passed the official CSL draft-07 input schema pinned in
[decision 0087](decisions/0087-source-bound-evidence-and-citations.md), using the
existing pinned Go JSON Schema validator. Unknown bibliographic fields remained
outside the standard item array. Version 1 retained its unknown-license statement
rather than borrowing version 7's declaration. No provider, scanner or metadata
network request ran during those native calls. This run used fixture copies
outside the checkout and kept full local reports alongside them. The
[actual responses and selected semantic review](CITED-EVIDENCE-REVIEW.md) cover
all five roadmap cases, including two corrected draft presentation mistakes.
All 17 selected native CLI results replayed exactly. This same-session review
and these mechanical checks are distinct from the exact hosted acceptance
receipt on [issue 39](https://github.com/blisspixel/nemalo/issues/39).

The first candidate `66d75fb` failed Linux's hosted race job in
[run 40031395975](https://github.com/blisspixel/nemalo/actions/runs/40031395975),
in the existing nested-volume active-deadline test. Its fake lookup resumed when
the caller's Done channel closed, before the derived tree context necessarily
observed cancellation. The pinned Go 1.27.3 source closes that channel before
walking child contexts; a separate race-instrumented reproducer observed pending
children after Done and none after synchronized cancellation returned. The test
now completes caller cancellation before unblocking its fake lookup, retaining
the ten-second deadline, fixture and every original assertion. Three focused
native race repetitions passed after the change. No production archive policy,
cleanup authority, worker count, instrumentation or timeout was changed. The
repaired candidate still requires its own exact full hosted gate.

## Original MP4 packet access

On 2026-10-23, the actual CLI JSON `mp4-audio/2` path returned 829 original
packets across 22 bounded responses from five independently generated profiles:
AAC 44.1 kHz stereo with fast-start metadata, AAC 22.05 kHz mono, ALAC 48 kHz
stereo, MP3 in MP4 at 44.1 kHz stereo, and Opus in MP4 at 48 kHz mono. Source
spans, original sample-entry bytes, separate initialization/payload hashes,
decimal tick bounds and exact continuations matched the source and FFprobe
9.0.2. Edit lists were disabled for that independent raw-table comparison.
One terminal MP3 packet's codec duration differed from the table interval;
the packet contract preserves table evidence rather than equating those clocks.

For each profile, mpv 0.41.0 consumed the separate canonical read-only
`library export` copy into an owned PCM output, with scripts, saved position,
interactive input and network protocols disabled. Source, exported copy and
every library file remained byte-identical. This demonstrates whole-file player
handoff separately from packet retrieval. It does not establish a playable
packet-range container, edited timing, decoder preroll, audible quality or
whole-file PCM equivalence. Full stage 3 acceptance remains in
[issue 60](https://github.com/blisspixel/nemalo/issues/60); the
[AAC state research](RESEARCH.md#aac-range-boundaries-and-decoder-state) records
why short preroll cannot promise that equivalence.

Normal Go tests use synthetic bytes and no installed decoder, player, scanner or
network. Tests cover changed/reverted original bytes, failed and canceled private
copies, disk refusal, scratch/handle lifetime, initialization bounds, packet and
byte stops, large tick precision, forged continuations and CLI/MCP selector and
scope boundaries ([decision 0085](decisions/0085-verified-mp4-packet-access.md)).
Native fixture evidence is separate from the required exact hosted CI gate.

## Explicit decoded MP4 access

On 2026-10-23, the actual `mp4-pcm/1 --decode` CLI measured units and 48 sample
selections across eight generated AAC/ALAC/MP3/Opus profiles, including AAC noise
substitution enabled/disabled and a tone. Eight additional cursors resumed at
the exact next sample. Whole-output hashes/counts and selected PCM matched a
separate full sequential FFmpeg 9.0.2 reference. Forty nonempty public WAV
responses played through mpv 0.41.0 to identical raw PCM; past-end requests
returned no usable data. All sources and every synthetic library file stayed
unchanged.

The already cached LibriVox `archive:art_of_war_librivox` file
`ArtOfWar-64kb_librivox.m4b` was exercised through the actual CLI/player, without
another download or scanner. Its 18,084,624 source bytes had SHA-256
`8797750c9f8d86f8f013c251bbc9da5570ce5c82a2d3a5abe3da47a2c45c9b01`.
Complete output measured 95,659,008 samples at 22,050 Hz, with PCM hash
`e8a4c381e8174d214a219068177b043a856386ade0ceb4efb0ddcdbace8cd672`.
Four bounded WAV ranges, including exact continuation, a nonaligned middle
selection and the tail, matched a separately streamed full reference and actual
mpv output byte-for-byte. The reference retained only those bounded intervals
while hashing the full stream, without a whole-waveform allocation. Source and
library files stayed unchanged. Existing provenance and unresolved file-level
rights/safety caveats remain; this is not a new rights determination.

These tests establish native Linux output for the installed tools and exercised
profiles. They do not establish universal codec/player conformance, another tool
version's output, exact original-packet/chapter/edit mapping, semantic/audible
completeness or a release. Actual complete output binds
the representation so changed measurements refuse stale cursors.

Normal tests use synthetic bytes and injected adapters or test-binary children,
never installed decoders, players, scanners or a network. Tests cover whole-stream
and range hashes, WAV/sample boundaries, raw 64-bit declarations, late failures,
odd/partial output, quotas/cancellation, missing tools, stale references, copied
source binding and explicit CLI/MCP permission/scope boundaries. The canonical
verifier passed with 86.8% aggregate coverage and no reported Go vulnerabilities;
the complete native-cgo race suite and Windows cross-vet passed. Link/anchor and
whitespace checks passed. Native public CLI/reference/player checks were repeated
on the final implementation.

The accepted head `5091ce7` passed
[all six hosted jobs](https://github.com/blisspixel/nemalo/actions/runs/40017090664)
and [Go/Actions CodeQL](https://github.com/blisspixel/nemalo/actions/runs/40017090072).
Native canonical verification, race and cgo-free binary smokes passed on Linux,
macOS and Windows, as did all three installers against the published prerelease.
The full Windows log passed exact RUN/PASS checks for 32 boundary cases: all
11 reparse roots and descendants, both private-snapshot roots and seven failure
cases, without skips. Windows explicitly denied replacing the open private file;
the adapter's proposed payload was discarded and private bytes remained unchanged.
A separate same-bytes/different-file fixture exercised named/retained identity
refusal on every platform. The earlier Windows fixture-assumption failure remains
recorded in [decision 0086](decisions/0086-explicit-decoded-mp4-access.md#native-verification-correction).
The [stage receipt](https://github.com/blisspixel/nemalo/issues/60#issuecomment-6374231710)
was read back exactly while issue 60 was open, before closure. This accepts the
bounded stage 3 source contracts, separately from release/platform-player gates.

## Acquisition harness

`cmd/collection` is Go validation tooling over `internal/collection`, not the
production acquisition manager. Keep the actual collection outside the Git checkout.
Only the manifest, code, tests, and documentation belong in Git. No public provider
is contacted by unit tests or CI.

For an explicitly chosen external directory, with its report parent already present:

```sh
go run ./cmd/collection --manifest collections/foundations.json \
  --destination /srv/nemalo-validation/intake \
  --report /srv/nemalo-validation/acquisition-001.json \
  --index /srv/nemalo-validation/reading-list-001.md
```

Choose a new report filename for each run. The harness never overwrites reports.
The optional reading list links acquired assets and records selection context;
generating it does not open a reader or promote intake to checked library status.
The run has one transfer at a time, a 5 GiB transfer budget, a 256 MiB per-file cap,
five-minute HTTP deadlines, identified requests, a three-second interval between
asset requests, fixed provider hosts, and checked HTTPS redirects. It uses an official
Gutenberg mirror rather than automating ordinary search pages. Most selected EPUBs
omit optional illustrations to reduce transfer and image processing. Image-dependent
editions need a separate selection. Existing completed assets are rehashed and
reinspected without downloading them again. Changed or unreceipted files are
preserved and rejected, not overwritten.
Archive delivery redirects admit only the observed numbered `ia`/`dn` host patterns
under its US/Canadian domains. Other hosts fail closed pending source verification.

Each asset gets a SHA-256 receipt with the selected and final URLs, measured size,
acquisition time, and separate assessment fields. This hash identifies the acquired
bytes; it is not a provider signature or proof that the source was uncompromised.
The selected source metadata is preserved beside the local collection when running
the real validation exercise. It is not a second production catalog.

## What the checks establish

- EPUB: ZIP signature, bounded member names/count/expanded size, CRC and lengths,
  required mimetype placement, container/package XML, manifest member existence,
  and spine references. Remote manifest resources are flagged and never fetched.
- PDF: header and end marker only. No complete PDF parser or active-content audit.
- MP3: candidate signature only. No complete frame decoding, playback, or audio
  quality review. All tracks exposed by each selected recording record are required.
- All types: measured SHA-256, transfer accounting, and recheck of existing bytes.

EPUB limits are 10,000 members, 32 MiB per expanded member, 128 MiB total expansion,
1 MiB container XML, and 2 MiB package XML. CRC passes do not imply malware safety.
EPUB conformance, content quality, antivirus, paper peer review, and semantic/audio
completeness remain separate evidence. The acquisition report says `not_scanned`.
Any later external antivirus run gets its own dated report; it does not rewrite
historical acquisition receipts or guarantee safety. Scanner privacy follows its
own configuration and must be disclosed separately from Nemalo's network behavior.

One LibriVox record declares 13 sections but exposes 14 tracks. The manifest retains
all 14 and the discrepancy. Papers are repository versions; metadata does not prove
peer review. Eight current OAI records expose license URIs, retained as evidence;
two older records expose no license. A current-record declaration is not proof of
rights for every pinned version. Local reading is not permission to redistribute.
Gutenberg and LibriVox declarations use US copyright boundaries,
not a global public-domain assertion. Embedded notices and attribution remain intact.

## Recovery and production boundary

The harness uses root-scoped files and an exclusive writer lock. Per-file writes
are synced before rename, followed by a synced receipt. A process or power failure
between these steps can leave an unreceipted asset or partial file. A stale lock
requires inspection after confirming the writer is gone. Preserve ambiguous files
for review; do not remove them or manufacture a receipt to make a retry pass.
The immutable report is finalized on normal completion, including failed assets;
a forced termination may leave an empty report. Receipts remain the per-asset facts.

No HTTP range resume, durable production journal, automatic retry, metadata refresh,
archive extraction, checked publication, reader handoff, or source deletion is
implemented here. These remain roadmap work through the shared application core
and CLI/TUI. Synthetic tests exercise failure boundaries; real provider runs prove
only the particular bytes and checks recorded at that time. Public CI success
does not validate live provider availability or certify this collection.

## Recorded exercise: 2026-10-08

The Windows/amd64 run acquired all 100 selected resources: 80 EPUBs, 118 MP3
tracks across 10 recordings, and 10 PDFs. The 208 content assets total
1,046,965,564 bytes. All passed the limited checks above; completed assets were
rehashed on retry. Three Archive HTTP 500 failures succeeded in a subsequent run
without redownloading completed files. No partial files or writer lock remained.

An external Windows Defender custom scan of the intake completed with exit code 0
and output reporting no threats. Remediation was disabled, and existing machine
cloud/sample-consent settings were unchanged. This is scanner evidence for that
local run, not evidence that Nemalo performed that initial scan or a safety certification.
The later shared `check FILE --scan` adapter was separately smoke-tested against
one EPUB with Defender and reported `no_detections_reported`. Historical
acquisition receipts remain unchanged.
EPUB conformance, full PDF validation, MP3 decoding, and editorial review remain
unperformed. No downloaded content, personal paths, or local scanner logs are in Git.

The local reading list, selected source snapshots, asset receipts, failed-attempt
reports, successful acquisition report, and scanner report live with the external
collection. Gutenberg files can be regenerated; a URL-based manifest selects
resources but cannot reproduce historical bytes without preserved assets/receipts.
Manifest SHA-256 for this exercise:
`623c8101bacb698cb6864e336852244a7a2c562ab9b7eddeb649a316e2ea01cc`.

A subsequent CLI file-health pass checked all 208 content assets using the shared
assessment service. Every result was `limited_checks_passed`, with no active-content
indicators reported by these limited checks. The 80 EPUBs contained measured HTML
body text, from 22,162 to 2,657,494 non-whitespace characters per EPUB, totaling
40,824,129. These are measurements, not expected-length or completeness verdicts.
EPUB pages, PDF page trees, media decoding, and semantic completeness remain unknown.
The health report is local to the collection and does not overwrite scan evidence.

The shared library snapshot command subsequently cataloged the external intake:
416 unique byte assets/locations, comprising 208 content files and 208 acquisition
receipts. Optional assessment recorded health for all 208 content assets, including
titles/languages for all 80 EPUBs. Snapshot source reads totaled 2,094,080,564 bytes
across inventory hashing and assessment copies. A fresh explicit-root preservation
audit found all 416 file locations unchanged with no findings. A literal title
query retrieved the Italian edition of Dante's *Divina Commedia*. Catalog/audit
reports remain outside Git. No new antivirus scan, reader handoff, content mutation,
or checked publication was performed by these operations.

## Repeat validation and discovery expansion: 2026-10-08

The original 100-resource selection was rechecked against its receipts with zero
transferred bytes. The previous 416-location catalog audit was complete and found
no changes before expansion. No original asset or receipt was replaced.

The [discovery validation selection](../collections/discovery-validation.json)
then added four distinct resources: *Little Women*, the Danish novel *Tine*,
*The Happy Prince and Other Tales, Version 2*, and the versioned preprint
*Coded MapReduce*. Its eight assets comprise two EPUBs, five MP3 tracks, and one
PDF, totaling 51,625,325 bytes. The external collection now contains 104 resources:
82 EPUBs, 11 recordings with 123 tracks, and 11 papers, across 14 declared languages.
The 216 content assets total 1,098,590,889 bytes. Downloads remain outside Git.

The exercise used the following distinct source boundaries:

| Source | Exercised behavior | Product boundary |
| --- | --- | --- |
| Open Library | Native CLI search for Alcott and book metadata | Discovery only |
| Internet Archive | Native search, item evaluation, distinct-page checks, offered audio files | Expansion used the harness; selected-file CLI/TUI acquisition is now implemented |
| Project Gutenberg | Official offline CSV selection, per-book RDF, mirror EPUB acquisition | Native provider search remains planned |
| arXiv | Official API title search and pinned-version PDF acquisition | Native provider search remains planned |
| LibriVox | Three title-search probes returned not-found errors | Not a successful search integration; new audio selected from Archive's exposed LibriVox item |

Real pagination testing found and fixed an Archive adapter defect: `start` echoed
the requested offset while repeating the first documents. Document-ID comparison
now proves disjoint aligned pages and correct unaligned offsets using `page`/`rows`.
Offline tests cover adjacent-page consistency, duplicate IDs, and changing totals.
Failed probes and the pre-fix response remain local evidence, not successful checks.

Every content asset was checked through the actual CLI with its receipt's expected
bytes and SHA-256. All 216 reports were `limited_checks_passed`, with no findings.
All five new audio files also matched Archive's declared size and SHA-1. These
source checksums are integrity declarations, not cryptographic authentication.
Explicit Nemalo `--scan` checks of one EPUB, one MP3, and one PDF returned
`no_detections_reported`, bound to their private snapshots. A separate fresh Defender
directory scan completed with exit code 0 and no threats reported, with remediation
disabled and host cloud/sample policy unchanged. Receipts were not rewritten.

An already-installed FFmpeg/ffprobe diagnostic independently probed and decoded
all 123 audio tracks to a null output, sequentially with bounded processes. All
decoded without reported errors; probed durations sum to 36.56 hours. This is
additional local validation evidence, not a Nemalo decoder feature, a dependency,
listening review, or proof that every recording is semantically complete. PDF
parsing and EPUB conformance remain unperformed. No content was executed or
handed to a reader/player.

A fresh assessed catalog and audit accounted for 432 unchanged file locations:
216 content files and 216 receipts. The expanded collection exceeds the default
1 GiB inventory budget, so the explicit 5 GiB option was exercised. Local holdings
retrieved *Tine* with language `da`; exact format filtering returned 82 EPUB assets,
and MP3 pagination exposed all 123 tracks, including the final 23 after offset 100.
A receipt containing `.epub` in its name is no longer included by the EPUB format
filter. The filename filter remains separate from health evidence.
Negative CLI exercises rejected a wrong expected hash, insufficient hash budget,
and an attempt to overwrite the saved catalog. Auditing the old baseline after
expansion reported exactly 16 added locations and no changed or missing originals.

The Windows native TUI smoke exercised direct mode shortcuts, real catalog queries,
source evaluation, result scrolling, restored inputs/results, and clean quit.
Responsive light/dark/no-color and pagination behavior have synthetic tests.
The browsing refinement additionally exercised the real 82-EPUB holdings view,
live Archive results, native Windows focus/selection/detail/report scrolling, and
quit. Synthetic tests cover odd/even widths and long Japanese text; wrapped reports
retain their original evidence and allow scrolling to its end. No new assets
were acquired or rescanned for this presentation change.
The README and [terminal guide](TUI.md) images are rendered application-view frames from the real catalog and
live source results, not operating-system screenshots. Only public metadata
and relative asset paths appear. Raw reports, scanner details, copied catalogs,
and content remain outside tracked project state.

## Library control-state validation on 2026-10-08

Native Windows CLI and TUI exercises initialized a separate
`G:\Nemalo Library\Validation\managed-state-smoke` directory, outside the intake
collection and Git. Repeated initialization preserved the library ID and two
journal records. Status, the TUI's exact-root write review, cancellation, and
confirmed initialization were exercised. These checks wrote control metadata
only; they did not import, assess, open, or delete library content.

Synthetic tests cover shared readers, exclusive writers, process termination,
resuming a synced initialization intent, corrupt journals, and unsafe control
entries. This is evidence for initialization recovery only. Content publication,
import recovery, cleanup recovery, and power-loss durability remain unvalidated.

## Source-bound EPUB retrieval on 2026-10-08

Native Windows CLI/JSON listed reading-order units for five existing Gutenberg
EPUBs: *西遊記*, *The Upanishads*, *Alice's Adventures in Wonderland*, *Thus Spake
Zarathustra*, and *Introduction to Mathematical Philosophy*. Each exposed supported
text plus one or two explicitly unsupported cover/layout units. The first supported
unit was selected explicitly. Each book returned a 256-byte-bounded excerpt,
byte-identical retry, and adjacent continuation with the same source-bound identity.
Before/after SHA-256 checks confirmed unchanged originals. Reports and excerpt text
remain outside Git in the validation report directory.

The synthetic suite executes 1,365 actual retrieval calls across three fixture works
with retries, interleaved work selection, serialized/restored references, Unicode,
stanza breaks, and exact source-order assertions. Separate cases cover unsupported
gaps without silent skipping, malformed content, changed/missing sources, stale
references, budgets, and cancellation. A short local extraction fuzz run completed
12,650 inputs without a reported failure. This is bounded evidence, not exhaustive
fuzzing, conformance, safe rendering, or proof that content was read. Paper/audio
retrieval, caller-owned acknowledgement/crash handling, MCP, and the
actual external Kilo tool path remain unimplemented and unvalidated here.

## Structured EPUB access on 2026-10-08

The new representation was exercised against the same five real Gutenberg EPUBs.
All listed their complete declared spine manifests (31, 4, 14, 152, and 27 units,
respectively). Native CLI probes selected a text-bearing unit explicitly, verified
byte-identical retries and adjacent bounded continuation, retrieved original XML
through a returned part reference, and read 64 cover-image bytes through a returned
local-resource reference. Before/after source SHA-256 checks matched. Reports and
source excerpts remain outside Git; no source file or catalog was overwritten.

The initial 4096-part whole-book budget rejected Nietzsche and Russell explicitly.
The bounded implementation now permits 16384 parts, retaining the 1024-part
per-unit, 32 MiB representation-input, 1 MiB response, and time limits. All five
passed after this adjustment. This does not establish coverage for every EPUB.

The structured synthetic suite adds 758 actual retrieval/retry calls across two
works with exact concatenated text and unchanged originals. Fixtures cover linked
notes/return, whole-document and nested-anchor cycles, language/direction, poetry,
source captions/alt versus absent alt, remote unfetched images, oversized/missing
resources, resource reassembly/hash identity, table spans and MathML source markup,
known zero-width/end-of-document gaps, and partially delivered reference targets.
TUI tests exercise explicit-root staging, unit selection, repeat, switching modes,
missing-file recovery, and preventing a failed request from rebinding an old
continuation to an edited root. Terminal-control bytes remain escaped.

A short structured-parser fuzz run executed 122202 inputs without a reported
failure. This is bounded evidence, not exhaustive parser validation or safe
rendering. The terminal guide includes a real application-view read capture.
PDF/OCR, decoded audio ranges, MCP, and external caller acknowledgement/transport
integration still require their planned format/client validation.

## Selected acquisition and boundary revalidation on 2026-10-08

The current Windows CLI rechecked all 216 existing content assets against their
receipts' sizes and SHA-256 values. All returned `limited_checks_passed`. A fresh
preservation audit found all 432 locations unchanged, with no findings. These
operations were offline and did not request another antivirus scan.

Live Archive search and fresh evaluation then selected two additional files into
separate external intake packets: a Chinese *Art of War* LibriVox track (2,316,800
bytes) and the illustrated Gutenberg EPUB *Songs From Alice in Wonderland and
Through the Looking-Glass* (4,101,787 bytes). Both matched source-declared checksums,
passed the current limited format checks and read-back SHA-256 verification, and
received provenance receipts with `untrusted_intake` and `not_scanned` status.
The audio is one track, not another complete audiobook recording. The original
104-resource collection and its historical receipts were preserved.

The acquired EPUB was checked, cataloged, listed, retrieved through structured
EPUB access, and audited through the actual CLI. Its three declared reading-order
documents were exposed. These smokes establish the exercised workflow for these
particular files, not universal source availability, content completeness, rights,
safe rendering, or managed-library publication. Reports and content remain outside
Git. Synthetic regression tests separately cover directory/file replacement,
nonblocking special-file acquisition on Unix, overlapping compressed members,
lifetime parser work budgets, and parse-equivalent terminal-control escaping.

## Stage 2 archive intake and recoverable cleanup

This audit covers the bounded stage 2 contracts, including
[nested volume trees](decisions/0082-nested-volume-tree-cleanup.md). It does not
establish broad archive conformance, safety, a release, or native installed-reader
behavior on every platform. Exact-final hosted results and issue closure are
recorded in [issue 57](https://github.com/blisspixel/nemalo/issues/57).

| Acceptance item | Evidence and boundary |
| --- | --- |
| Old-style and modern RAR, split ZIP/7z, nested archives | Shared canonical grouping and checked adapters; isolated roles/ordinals, split continuity, raw supported framing and exact reader/output binding. Missing, encrypted, ambiguous and unsupported material stays preserved. See staging's [nested-set tests](../internal/staging/nested_volume_test.go) and [physical/reader failures](../internal/staging/nested_volume_binding_test.go). |
| Depth, work, output and cancellation | Shared four-level, member, expanded-byte, per-part, read/proof, process, diagnostic and deadline allowances, including failed work. [Budget tests](../internal/staging/nested_volume_budget_test.go) cover charged failures and active cancellation; sources remain unchanged. External decoder memory is not an OS sandbox guarantee. |
| Paths and filesystem confinement | Flat generated staging names and capability-bound opens; exact original names remain provenance. Existing replacement, alias and native Windows junction/symbolic-link tests exercise boundaries. Hosted reparse cases must pass without skips. |
| Complete member accounting and source preservation | Intake handles all seven child layouts, preview/apply/repeat and exact pending-leaf recovery. Incomplete groups retain their parts while independently verified leaves may import. [Intake tests](../internal/library/nested_volume_ingest_test.go) also require changed pending bytes to stop before other imports. |
| Recoverable cleanup and purge | Distinct proofs bind current holdings and original byte identities. [Layout tests](../internal/library/nested_volume_cleanup_test.go) cover every outer layout and child selection syntax. [Recovery tests](../internal/library/nested_volume_recovery_test.go) reuse per-part interruption, current-holding, replacement and immutable binding checks under the same three-worker and timeout gates. Fresh purge repeats the complete tree; partial recovery never reconstructs it. |
| Multiple groups and metadata-only children | [Interleaved group tests](../internal/library/nested_volume_groups_test.go) require every leaf held and bind repeated holdings to distinct selections. A [covered empty directory child](../internal/library/nested_volume_empty_test.go) beside a direct leaf still needs the new measured authority. A zero-entry ZIP remains outside the existing ZIP proof. |
| PAR2 inventory and retention | [Metadata tests](../internal/inventory/par2_test.go) and [library retention tests](../internal/library/par2_test.go) keep packet checksums, declarations and protected-file verification separate. No repair or protected-file opens are inferred from names. |

Generated native Linux fixtures outside the checkout passed 39 cleanup,
byte-exact raw-restore and fresh-purge lifecycles through installed 7-Zip 26.04,
covering all eleven outer layouts and seven child layouts compositionally, plus
a child with no file leaves. Eight hidden-service, missing-part, corrupt-header
or unheld-leaf cases retained sources. The actual accepted preceding executable
retained unfamiliar cleanup/purge plans and restored exact original bytes with
no archive reader available.

Sixteen independent constructed durable snapshots cover preceding/current
consumers, whole/partial purges, ZIP-chunk/old-RAR outer sets and RAR/chunk child
chains. The preceding executable completed with zero purged for unfamiliar
RAR-named chains and refused unfamiliar chunk syntax. Refused intents were
closed through canonical stop before raw restore; missing parts were reported
honestly. Separate current snapshots completed using immutable original evidence
without a reader or reconstruction. These constructed snapshots are distinct
from the unit tests' observed interruption hooks, and neither simulates power loss.

All normal tests use synthetic Go fixtures and injected readers/scanners. Real
user libraries, personal downloads, installed scanners and public providers were
not used for this archive validation. Installed-reader native evidence here is
Linux-specific. Native Go CI covers Linux/macOS/Windows, including race and
cgo-free smokes, with exact-final writer acceptance required in issue 57. Broader
host/reader validation and production release gates remain separate roadmap work.

## Source contracts reviewed on 2026-10-08

- Gutenberg [robot policy](https://www.gutenberg.org/policy/robot_access.html),
  [catalogs](https://www.gutenberg.org/ebooks/offline_catalogs.html), and
  [official mirrors](https://www.gutenberg.org/dirs/MIRRORS.ALL).
- LibriVox [API fields and limits](https://librivox.org/api/info) and
  [US public-domain declaration](https://librivox.org/pages/public-domain/).
- arXiv [programmatic retrieval](https://info.arxiv.org/help/bulk_data.html),
  [API terms](https://info.arxiv.org/help/api/tou.html), and
  [licenses](https://info.arxiv.org/help/license/index.html).
