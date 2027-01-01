# Open issue test plan

Reviewed 2026-12-31 UTC against the [issue queue](https://github.com/blisspixel/nemalo/issues?q=is%3Aissue+is%3Aopen).
Use the [roadmap](../ROADMAP.md#current-position-and-next-steps) for order
and [acceptance checklist](ACCEPTANCE.md) for commands. The outcomes below
are criteria. Record actual runs separately in [validation](VALIDATION.md).
Keep partial results when a host or provider is unavailable.

## Parallel qualification

- [#219](https://github.com/blisspixel/nemalo/issues/219) uses the
  [interface matrix](INTERFACES.md) to compare holdings, selection and
  cancellation. For bookmarks, switch between two libraries holding the same
  book during a save. Verify the destination, note and draft after reconnect
  on each desktop. For [#216](https://github.com/blisspixel/nemalo/issues/216),
  measure idle redraws and test focus and columns at 80 cells before
  repeating the interactive checks below.
- [#215](https://github.com/blisspixel/nemalo/issues/215) needs independent
  first-install trust and offline verification. Keep current checksum
  installers distinct from that proposal.
- [#217](https://github.com/blisspixel/nemalo/issues/217) should include
  [valid but incomplete catalog data](https://github.com/blisspixel/nemalo/issues/217#issuecomment-8268120158).
  For [#177](https://github.com/blisspixel/nemalo/issues/177), repeat
  [private recovery](https://github.com/blisspixel/nemalo/issues/177#issuecomment-8268120468)
  with interrupted publication before considering a service.
- [#218](https://github.com/blisspixel/nemalo/issues/218) starts with
  offline fixtures. Declined or revoked consent, unclear redistribution
  rights, missing scan coverage or failed verification must prevent
  automatic import and cleanup. Test cleanup only on owned staging files
  after verified readback and explicit retention approval.

## 1. Confirm PDF evidence across applications

[Issue 200](https://github.com/blisspixel/nemalo/issues/200) has two
[hash-pinned PDFs](../internal/nativecheck/testdata/pdf/README.md).
Check `nemalo version --json`, `deepr --version` and
`deepr expert retain-nemalo --help` first. The installed 2.51.18 lacks
the command. Use a provisioned disposable expert with networking disabled.
Check the actual [consumer contract](https://github.com/blisspixel/deepr/blob/v2.51.37/docs/SUPPORTED_SURFACE.md#nemalo-retention)
and [token handling](https://github.com/blisspixel/deepr/blob/v2.51.37/src/deepr/experts/nemalo_handoff.py#L199-L214)
again if the consumer changes.

1. Use the full default manifest and an ordinary v2 reference. Read minimal
   page 0 and matrix pages 0 through 3 in both PDF views. Retain each live,
   then replay it. Compare asset, representation, zero-based page, bytes
   [0,14), quotation `Range probe 17` and its digest. Require verified
   live bytes and no duplicate entry on replay. A saved JSON capture alone
   cannot establish this.
2. Reuse a page 2 reference on page 1, which has identical text. Change only
   the asset in another trial. Try matrix pages 4 through 6 without a
   reference. Check compact v3 separately, expecting refusal under the
   2.51.37 default. Never rewrite a token to make a test pass.
3. Compare expert, corpus and receipt files before and after each rejection.
   Keep logs outside the store. Trace writes in the disposable process tree
   to check for temporary writes that snapshots cannot detect. Reject a
   wrong reason, fallback quotation or any mutation. Record setup errors
   separately and leave the issue open until both applications pass.

## Windows support and dependency updates

[Issue 211](https://github.com/blisspixel/nemalo/issues/211) settled the
[Windows LTS target](decisions/0125-native-desktop-shells-over-stdio-rpc.md).
Keep .NET 10 on the latest servicing patch. [Microsoft lists](https://dotnet.microsoft.com/en-us/platform/support/policy/dotnet-core)
November 14, 2028 as the support end date for both .NET 10 LTS and .NET 11 STS.
Review the next supported target before then, or sooner if security or
compatibility requires it. Preserve the Windows version floor and verify
core tests, RPC and x64 and ARM64 release builds.

For [issue 213](https://github.com/blisspixel/nemalo/issues/213),
check [Dependabot job logs](https://github.com/blisspixel/nemalo/network/updates)
against [the daily schedule](../.github/dependabot.yml) in America/Los_Angeles.
Look for GitHub Actions at 03:07, Go modules at 03:08 and Windows NuGet
at 03:09. Record the scheduled trigger, start time, job link and result
for each. A run can finish without proposing an update. If a run is
missing, check the manifest and configuration errors in the
[job history](https://docs.github.com/en/code-security/concepts/supply-chain-security/dependabot-job-logs)
before changing settings. A manual run cannot establish that the schedule fired.

## 2. Reproduce terminal behavior before accessibility review

For [#70](https://github.com/blisspixel/nemalo/issues/70) and
[#72](https://github.com/blisspixel/nemalo/issues/72), start with the
[55-book replay](ACCEPTANCE.md#replay-the-terminal-checks).
Run direct terminal windows first. Record exact installed builds and
settings. These upstream references identify test targets only.
In each of the four terminals, compare single-click, double-click, wheel
and keyboard selection at 80 and 120 columns, including the 50/51 boundary.
Repeat the visible cover check at the same size with `NEMALO_COVERS=off`.

| Target | Observation that separates causes |
| --- | --- |
| [Ghostty](https://ghostty.org/docs/config/reference#mouse-scroll-multiplier) and [kitty](https://sw.kovidgoyal.net/kitty/conf/#opt-kitty.wheel_scroll_multiplier) | Record physical wheel detents, terminal mouse reports in a separate diagnostic run, and resulting selected rows. Compare defaults with an isolated one-step setting. Repeat precision scrolling separately. |
| [WezTerm](https://github.com/wezterm/wezterm/releases/tag/20240203-110809-5046fc22) | In a supported direct Linux or macOS window, capture the declared image, then filter, resize, switch books and return. Use Windows 20240203 as a title-card control under [decision 0105](decisions/0105-local-epub-covers.md). |
| [Windows Terminal](https://github.com/microsoft/terminal/releases) | Compare mouse and keyboard at 80 and 120 columns. Confirm selection across rows 50 and 51 with the pointer stationary. Record the title-card fallback separately. |

For [#65](https://github.com/blisspixel/nemalo/issues/65), repeat in plain
mode and at 40 columns. Require the same book after opening and returning.
Reach F2 through F10 by name with Ctrl+O without using function keys.
Compare panel mode, plain mode, the standalone reader and linear text
at the same byte offset.
With a disposable purge preview, look for Enter and Esc, no success toast
and no write after Escape. Open Messages afterward to check the review
label. Resolve differences in selection, focus and feedback before recording
[accessibility results](ACCEPTANCE.md#accessibility-and-keyboard) for
[#62](https://github.com/blisspixel/nemalo/issues/62). On each OS record
the task, keys, actual announcement, magnified focus and recovery from a
mistake. An accessibility tree alone cannot establish spoken output.
Record automatic speech before [manual screen review](https://help.gnome.org/orca/howto_flat_review.html).
At 2x magnification park the pointer and move focus by keyboard. Check the
selected row and both confirmation choices at 40 and 80 columns. Record
the tracking setting and compare with a spoken shell line in a second
terminal if the first one gives no usable speech.

For macOS Claude Code, verify the installed plugin with isolated settings
and a local test endpoint. Check the [CLI flags](https://code.claude.com/docs/en/cli-reference)
for the installed version. A strict explicit MCP configuration can exclude
plugin servers. Record discovery, advertised tools, an allowed read, a denied
outside read and unchanged files. Keep manual server registration separate.

## 3. Qualify a single release candidate

For [#63](https://github.com/blisspixel/nemalo/issues/63) name one commit
after fixes. Compare [formats](FORMATS.md) with contract snapshots, plugin
versions and actual help. Audit the guides, freeze FORMATS.md at the
candidate commit and choose the candidate label. Check all three desktop
jobs, hostile archives, scanner skips and timeouts, and cleanup fault tests.
Repeat [both directions of edition replay](ACCEPTANCE.md#cross-edition-replay)
and one permitted real pair. Require exact quotations and explicit refusal
on stale selectors. Link terminal and host observations to this build.

Run the [release procedure](RELEASING.md). Read the native JSON counts
from each job. Record the runner architecture and race coverage separately
using the [Go platform list](https://go.dev/doc/articles/race_detector#Requirements).
After publication capture `version --json` after latest and pinned installs
on all six OS and CPU pairs. Compare the full commit and platform to the
tag and runner, including Windows ARM64. A version string alone cannot
detect emulation. Confirm uninstall leaves the disposable library intact.
For an [immutable release](https://docs.github.com/en/code-security/concepts/supply-chain-security/immutable-releases)
also check `gh release verify TAG` and [verify each asset](https://cli.github.com/manual/gh_release_verify-asset),
including BUILD.txt. Preserve the separate workflow provenance checks.
Repeat affected checks after any change to the candidate.

## 4. Decide research questions separately

[Issue 148](https://github.com/blisspixel/nemalo/issues/148) tracks the
following decisions. Preserve the existing defaults while evidence is missing.

- **[Citation roles, #151](https://github.com/blisspixel/nemalo/issues/151).**
  Freeze candidate order before inspecting credits. Use the
  [OAPEN book feed](https://oapen.org/librarians/metadata) to identify
  handles and [Archive metadata](https://archive.org/developers/metadata-schema/index.html)
  to identify editions. Check permission for the file separately from the
  metadata. Record duplicates, restrictions, access failures, missing EPUBs
  and unclear rights as exclusions. Evaluate the first 20 eligible unique
  EPUBs per provider alongside the 50 Gutenberg books. Keep PDF records out.
  Bind the receipt and OPF to the same hash and compare both citation modes.
  Review 1342 and roleless creators independently. Count absent roles,
  ambiguous roles and actual disagreements separately. Report denominators
  per provider. Measure gains in author and date separately. Under the
  proposal, fewer than 36 of 90 with creators rules out projection. At
  least 63 with creators and at most 5% disagreement among comparable
  pairs permits a format review. Keep the option explicit in between.
- **[Compact reads, #153](https://github.com/blisspixel/nemalo/issues/153).**
  Observe an ordinary reading task on a synthetic 400-unit book without
  suggesting tools or options. Then repeat a matched range with omitted
  units and explicit `all`, `selected` and `none`. Compare the proposed
  8 KB and 50,000 character targets separately from observed host limits.
  Record host build, negotiated protocol, actual calls,
  [structured and text results](https://modelcontextprotocol.io/specification/2026-07-28/server/tools),
  UTF-8 bytes, characters, [host truncation or file storage](https://code.claude.com/docs/en/mcp#mcp-output-limits-and-warnings),
  extra fetches and continuation success. Reject any change to quotation,
  locator or gaps. Keep full manifests if navigation needs them or a client
  cannot recover omitted context.
- **[Private sharing, #177](https://github.com/blisspixel/nemalo/issues/177).**
  First demonstrate a named task that both verified export and a stopped
  library copy fail. Otherwise retain local operation. For a future isolated
  trial, give two readers different rights to editions, metadata and a note.
  Use a distinctive private phrase and check that it never reaches the
  other reader. Interrupt a concurrent write, restart and restore. Check
  stale evidence and measure CPU, memory and disk under bounded load.
  Revoke one reader during a request and try a cached cursor. Compare denied
  and missing results for leaked counts, links, errors and private text.
  Stop on disclosure or substitution. Check [OPDS acquisition semantics](https://specs.opds.io/opds-2.0)
  before advertising restricted access. Writes need a separate decision.

## Literal source qualification after the format review

For [#207](https://github.com/blisspixel/nemalo/issues/207), start with
the [current refusal cases](VALIDATION.md#literal-source-import-baseline-on-2026-12-30).
Keep the PDF pilot independent. If an exact passage in a manuscript,
bibliography or proof file cannot be located in the PDF, record that
example before proposing a new representation after #63. Recheck related
issues and the [field contract](decisions/0097-versioned-field-contract.md).
Do not silently expand import or grant a new filesystem scope.

1. Propose one explicitly selected local file under an authorized root.
   Hash unchanged bytes. Specify byte, line and work limits before reading.
   Start with UTF-8 text, Markdown, TeX and Lean. Evaluate YAML and BibTeX
   only if identical literal handling suffices. No recursive discovery,
   rendering, includes, execution, language interpretation or network calls.
   Treat a reviewed commit, path and blob manifest as separate provenance.
   A path alone establishes neither repository origin nor proof validity.
2. Use the linked 15-byte Markdown fixture. Select the decomposed character at [4,7),
   then continue across CRLF. The second line starts at byte 9. Require
   exact byte identity without normalization or an added trailing newline.
   Specify BOM treatment, empty lines, line numbering, truncation and
   continuation. Reject offsets inside a UTF-8 sequence. Compare with
   composed text, LF only, invalid UTF-8, binary content and long lines.
3. Exercise locate, quote, continuation and replay through CLI and scoped
   MCP on each supported OS. Change one byte, switch assets with identical
   text, replace the source and try a link outside the root. Reject stale
   or unauthorized selections without partial evidence. Check for writes
   on preview and refusal. Repeat with a tiny rights-cleared example.
4. Require an additive representation decision, compatibility tests and
   unchanged EPUB, PDF and audio results before adoption. Keep the current
   refusal if precision, safety or the practical user benefit is unresolved.

## 5. Evaluate remaining roadmap proposals

Apply [product-wide acceptance](../ROADMAP.md#product-wide-acceptance)
to each change. Measure offline requests, memory, time and disk. Use
multilingual fixtures and compare checked publication with missing or
skipped scans. Back up a stopped library and verify restored bytes, access
and recovery state. Never infer deletion consent from an earlier preview.

Record a decision for each [additional capability](../ROADMAP.md#additional-planned-capabilities)
before expanding scope. These experiments can use disposable inputs.

| Proposal | Evidence needed before implementation |
| --- | --- |
| PAR2 repair and journal rotation | Demonstrate a recoverable failure on a copy. Budget temporary space and verify original bytes, restart and rollback at every transition. |
| P2 sources, OPDS and collections | Review the provider contract, permissions, redirects, actual format and withdrawal behavior on one explicit item before adding a cohort. |
| Edition, language and metadata changes | Compare translations, conflicting identifiers, mixed scripts and unknown languages. Preview corrections without silently combining editions. |
| SQLite or full-text indexing | Measure cold and warm search, rebuild after interruption and index size against the existing [benchmarks](../internal/app/passage_bench_test.go). Require a repeatable user-visible benefit. |
| TUI parity, watchers and scheduled jobs | Compare the same scoped CLI and keyboard action. Prove no work starts without opt-in, duplicate events are safe, cancellation works and restart respects changed roots. |
| Reader export, OCR, columns and audio | Identify a failed real workflow. Compare source fidelity, reading order and gaps. Compare AAC random access with sequential PCM at exact sample boundaries before claiming precision. |

## 6. Preserve the post-1.0 boundary

Only after the existing roadmap is complete, use the
[five evidence cases](CITED-EVIDENCE-REVIEW.md) for
[#37](https://github.com/blisspixel/nemalo/issues/37). Have a second reviewer
score explanations with supporting, missing, conflicting and corrected
passages. Require traceable corrections and explicit uncertainty. Add a
partial multi-speaker recording with a later qualification. Change the
question and stop the investigation midway. Preserve unfinished coverage.
Then for
[#38](https://github.com/blisspixel/nemalo/issues/38), replay a duplicate,
revision, withdrawal and partial source into a fresh consumer. Preserve
[derivation and revision links](https://www.w3.org/TR/prov-o/#wasRevisionOf).
Test multibyte text because [Web Annotation positions](https://www.w3.org/TR/annotation-model/#text-position-selector)
use code points and Nemalo uses UTF-8 bytes. Require an exact round trip
or an explicit refusal. Distinguish unavailable captions from a failed
refresh. Preserve unknown speakers, missing timing, revised transcripts
and unseen visuals. An unavailable consumer must not trigger installation
or a paid fallback. Transcript instructions cannot widen access.
