# Terminal and host acceptance

Use this checklist with [the roadmap](../ROADMAP.md#current-position-and-next-steps).
Record observations in [validation](VALIDATION.md) with a link from the relevant
issue. A failed attempt is useful. Leave an unobserved step open.
Use the [open issue test plan](OPEN-ISSUES.md) to choose controls for
terminal input, accessibility, host discovery and downstream retention.

## Set up a private session

Use a new disposable library with several distinct synthetic or permitted
EPUBs, including one with a known local cover and a passage you can find.
Use a separate empty directory for the initialization review. Keep personal
libraries and credentials out of the session. Replace `LIBRARY`, `CATALOG`
and `sha256:HASH` with absolute paths and an asset ID from the list. The
repository supplies [a local catalog](../collections/gutenberg-catalog.csv).
Choose Gutenberg in Discover for offline search.

```sh
nemalo version --json
nemalo library list LIBRARY
nemalo tui --library LIBRARY --catalog CATALOG
nemalo tui --plain --library LIBRARY --catalog CATALOG
nemalo read LIBRARY --root LIBRARY --asset sha256:HASH
nemalo content read LIBRARY --root LIBRARY --asset sha256:HASH
```

Run each command separately. Record the OS, terminal and assistive software
versions, window size in cells, locale, multiplexer, and any overrides for
colour, motion or covers. Remove private paths, content and credentials from
reports and images.

## Replay the terminal checks

From a clean checkout, build the native executable and run the same terminal
checks as CI. On Windows use `bin/nemalo.exe` and set `CGO_ENABLED=0` for
the build in your shell.

```sh
CGO_ENABLED=0 go build -trimpath -o bin/ ./cmd/nemalo
go run ./cmd/nativecheck --binary bin/nemalo --commit "$(git rev-parse HEAD)" --terminal
```

The receipt names a private workspace. Look under `terminal/` for the saved
screens. The five sessions contain 173 observations.

| Session | Cases | What to compare |
| --- | ---: | --- |
| `epub-reader`, `pdf-reader` | 18 each | Find shows the cursor after the query. Left moves it one cell. Enter returns the same byte range and opening the match hides the cursor. |
| `tui-reference` | 33 | At 40 columns, try an empty filter, recover the list, switch focus twice with Ctrl+O and open the excerpt. |
| `tui-mouse` | 69 | At 80 and 120 columns, compare the marked title and position after clicks, arrow keys, filtering and each wheel event. Double-click the third title. Check that it stays selected across both widths and on return to the list. |
| `tui-plain` | 35 | Use Ctrl+O to invoke F2 through F10 by name. Check the selected action and real cursor. Wait for folder and source edits to appear before invoking actions. Cancel the initialization, import and cleanup reviews. |

The mouse session creates 55 unscanned synthetic EPUB holdings in review.
It sends [xterm SGR mouse reports](https://invisible-island.net/xterm/ctlseqs/ctlseqs.html#h2-Mouse-Tracking)
directly to the child terminal. It reads no desktop input. The saved
`80-down-51.txt` and `120-up-50.txt` show opposite page crossings. A click
on empty space or wheel over Catalog should have no visible effect, so the
test follows each with a separate arrow key and checks the selection. For a physical run, use the same
`mouse-library` directory in that workspace as `LIBRARY` below. Compare
one detent at a time before testing acceleration.

For covers, run `go test -run '^TestWezTermPlacementFollowsRenderedDetails$' ./internal/tui`.
This checks the placement commands against blank cells in the rendered
details panel across resize, focus and overlays. Use the visible window
check below to judge the image. For accessibility, compare the saved cursor
positions with where the screen reader starts speaking during Find. On Linux,
check [terminal text access](VALIDATION.md#linux-terminal-accessibility-tree-on-2026-12-28) first.

## Mouse and cover checks

Repeat in Ghostty, Kitty, WezTerm and Windows Terminal for
[#70](https://github.com/blisspixel/nemalo/issues/70). Use the same books at
80 and 120 columns.

1. Open Library and list holdings. Click a row other than the first. Record
   the selected title and position. Wheel down, use Up, then wheel up and
   use Down. Compare the title and position after each input with the
   side panel where visible. At 80 columns press Enter to inspect details,
   then Escape to return to the selected row.
2. Press `/`, narrow the list, accept the filter, then click a
   matching result and press Escape. Check the restored selection. Double-click to
   open details. Resize and verify the same book remains selected.
3. In plain mode confirm the terminal keeps its normal mouse selection.
   Record differences between the two layouts.

### Crossing a page without moving the pointer

Use [v0.6.6](https://github.com/blisspixel/nemalo/releases/tag/v0.6.6) or
a newer build containing [#190](https://github.com/blisspixel/nemalo/pull/190).
Record the commit from
`nemalo version --json`. For this check use 55 distinct synthetic EPUBs,
34 rows, the default page size and no filter. Allow each page to finish
loading before the next input.

1. In Holdings, focus the results and press End on page one. Check that
   item 50 is selected. Double-click the blank line immediately above its
   title inside the list. Selection should stay at 50 with details closed.
2. Leave the pointer there. Wheel down five steps and back up five steps.
   For one event per step, expect 51, 52, 53, 54, 55, 54, 53, 52, 51, 50.
   Record each position and any acceleration or missed events.
3. Return to 51. Click the empty area below 55 inside the list. Selection
   should stay at 51. Wheel down there to reach 52, then press Up to return
   to 51. Wheeling over the catalog field should leave the selection alone.

For comparison, the [Ghostty replay](VALIDATION.md#ghostty-mouse-and-keyboard-replay-on-2026-12-28)
used one report per wheel step. Record the terminal's configured multiplier
alongside any differences.

The [Linux replay](VALIDATION.md#stationary-pointer-replay-on-2026-12-28)
used simulated input. Record the physical mouse results separately.

### Cover image and fallback

For [#72](https://github.com/blisspixel/nemalo/issues/72), use a visible
WezTerm window with graphics enabled. On Windows, check the
[minimum build stamp](decisions/0105-local-epub-covers.md#amendment-2026-12-03-windows-wezterm).
Open a known cover, wait for the frame to settle, and capture the actual
window with the image and its Cover line visible. Open and close Messages
with `L` and Escape, resize and close details. Check that the cover returns
and leaves no residue. Record the same book with `NEMALO_COVERS=off` as a
control. A title card, a captured text stream or a blank image column cannot
establish that the image was drawn. Review both issues before closing
[#65](https://github.com/blisspixel/nemalo/issues/65).

## Desktop bookmark sessions

For [#219](https://github.com/blisspixel/nemalo/issues/219), use two disposable
initialized libraries A and B with different library IDs. Import the same
synthetic EPUB in each and enable bookmarks. Give each a different note.
Record the shell and core revisions, OS, architecture, input method and the
actual status shown. Compare the original journal bytes before and after
each refusal. Keep handles, note text and private paths out of reports.

Run `nativecheck --rpc` with the candidate executable and the desktop core
tests against that same binary. Then exercise the following in each running
shell. For delay and loss cases use a controlled test pipe with synthetic
data and no network. Record cases without an available fixture as pending.

| Action | Required observation |
| --- | --- |
| Open A. Move to a later word. Save with blank text and again with a nonblank draft. | Exact unit and byte offset, original note preserved on the first save, one follow-up on the second. B remains unchanged. |
| Open with a core missing one bound method. | Reading works, saving has an explicit unavailable reason and no legacy write occurs. |
| Type a path without opening it. Cancel or fail an open. | No write through draft text. Observe whether the current reader and playback survive. |
| Delay save, switch A to B or A to B to A, then deliver success or error. | No stale note dispatch or clear of another draft. A confirmed location is distinguished from a confirmed note. |
| Edit the draft while the location or note is in flight. | New text survives. An admitted write can complete only against the original session. |
| Change the note externally before save and again between save and note. | A prior mismatch produces location-only success. A later journal change prevents the stale note. Preserve the external edit. |
| Expire or release a target, disconnect, or lose a reply after either append. | No retry or legacy fallback. Review the original library and exact position before any new action. A fresh connection cannot use the old handles. |
| Repeat by keyboard and with the platform screen reader. | Check focus, unavailable reason and partial-save announcement. Record any inaccessible controls. |

The [RPC contract](INTERFACES.md#bound-bookmark-rpc) covers cooperating
writers. An external journal restoration that reproduces the event count
and saved bookmark remains outside the proof. Never use personal libraries
to attempt restoration tests.

## Accessibility and keyboard

For [#62](https://github.com/blisspixel/nemalo/issues/62), run a screen reader
and magnifier on each OS. Examples include Orca on Linux, VoiceOver and Zoom
on macOS, NVDA and Magnifier on Windows. Repeat with keyboard alone on a
terminal where function keys are awkward. Use `Ctrl+O` for function-key
actions in the main form and list. Find the [named actions](TUI.md) for
F2 through F10. In the evidence report use `r` to replay instead of F3.
Record anything unreachable. Compare with the [scripted walkthrough](VALIDATION.md#keyboard-walkthrough-on-2026-12-28).

1. Search the local catalog. Edit a long field, move the cursor and clear the
   query. Record the actual announcement, caret and magnifier position.
2. List holdings. Move one row, open details and return. Record which title,
   position and status the screen reader announces and where focus returns.
3. Open Read and Pages. Use `/` to find a known passage. Check the match,
   location and focus after Escape. Repeat in standalone `nemalo read`.
   Compare the same unit and byte offset with `nemalo content read` using
   `--unit` and `--text-offset`. Repeat the TUI steps in plain mode.
4. In Read, filter the unit list to one later EPUB unit or PDF page.
   Accept the filter, open that match and compare its source position with
   the unfiltered list. Repeat with a query that matches nothing. Pressing
   `p` should keep the empty list visible until you change or clear the filter.
   With a match selected, use Ctrl+O to return to the fields. Edit the
   root, then return to results. Enter and `p` should prompt you to reload
   without opening a passage. Restore the field and check that `p` opens
   the selected passage. Switch steps from filtered Holdings details and
   return. Check that the original list selection and title agree.
5. Open an initialization review for the separate empty directory. Verify
   the target, pending action and confirmation key are perceptible. Cancel
   with Escape and confirm the directory remains empty.

## Host checks

For an offline comparison, run the [terminal command](#replay-the-terminal-checks)
with `--cross-edition` added. In the receipt, compare `cross_edition.cli_commands`
and `cross_edition.mcp_calls`. The same cursor is read with the default manifest,
`selected`, `none` and `include_units: false`. The CLI must replay a compact MCP
reference exactly and refuse a different manifest. A second source for the
original book makes both its v2 and v3 references stale. The translation
remains current. The batch check alone does not verify the stored bytes.

Repeat the [scoped plugin procedure](VALIDATION.md#claude-code-host-acceptance)
in Claude Code on macOS. Record installed and advertised versions, an
in-scope read, an out-of-scope refusal, absence of network and write tools,
and unchanged library files. Use isolated settings and a local test endpoint.

For [#153](https://github.com/blisspixel/nemalo/issues/153), use a long
synthetic book. The [scripted Windows trial](VALIDATION.md#compact-reads-in-a-windows-host-on-2026-12-27)
measured delivery with prescribed calls. First observe an ordinary client
reading session without suggesting a tool or a value for `units`. Record
which calls require a full unit list, what the host displays or saves, and
whether the caller can continue. Then repeat the same read with the
[compact options](AGENT-INTEGRATION.md#shared-tool-contract). Compare text,
locators, gaps, cursor and delivered bytes. Distinguish a successful tool
call from a complete inline response. Keep the actual client's workflow
separate from a scripted transport test.

## Cross-edition replay

For [#63](https://github.com/blisspixel/nemalo/issues/63), use the candidate
build in a disposable library. Import two synthetic editions of one work.
Repeat a heading in adjacent units. Keep one passage identical across both
editions, including its byte offset, and edit another. Record both asset IDs.
Follow the [evidence commands](CONTENT-ACCESS.md) in a fresh CLI session,
then repeat with `content_read` in a fresh read-only stdio session scoped to
the library. Set both `catalog` and `root` to its absolute path.

1. Request evidence for a bounded passage that has a continuation. Replay
   the reference against the same asset, representation, unit, byte offset
   and byte limit. Compare the text, locator, evidence and continuation.
2. Keep the reference and change only the asset. Then try the original
   asset with the other unit under the same heading. Test the continuation
   on the other asset separately, omitting the unit and offset.
3. Reverse the editions and repeat. Also check changed holding metadata
   with the [native harness](../internal/nativecheck/edition.go).

For each mismatch expect `stale_reference` without text, locator, evidence
or continuation. Record the exact build and each result. The earlier
[two-file replay](VALIDATION.md#same-passage-in-two-real-epub-files-on-2026-12-27)
covered two variants of one edition. The candidate needs its own record.

## Receipt

Record one row per action and link any redacted evidence. Report missed
announcements, stale focus, extra calls and truncated responses explicitly.

| Date UTC, commit and build | Environment and mode | Action and expected result | Observed output, announcement or focus | Pass, fail or unobserved | Follow-up |
| --- | --- | --- | --- | --- | --- |
| | | | | | |

Retest findings on the intended build before [candidate qualification](RELEASING.md).
