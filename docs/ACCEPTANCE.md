# Terminal and host acceptance

Use this checklist with [the roadmap](../ROADMAP.md#current-position-and-next-steps).
Record observations in [validation](VALIDATION.md) with a link from the relevant
issue. A failed attempt is useful. Leave an unobserved step open.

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

## Mouse and cover checks

Repeat in Ghostty, Kitty, WezTerm and Windows Terminal for
[#70](https://github.com/blisspixel/nemalo/issues/70). Use the same books at
80 and 120 columns.

1. Open Library and list holdings. Click a row other than the first. Record
   the selected title, position and details. Wheel down, use Up, then wheel
   up and use Down. Check all three indicators after each input.
2. Press `/`, narrow the list, accept the filter, then click a
   matching result and press Escape. Check the restored selection. Double-click to
   open details. Resize and verify the same book remains selected.
3. In plain mode confirm the terminal keeps its normal mouse selection.
   Record differences between the two layouts.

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

## Accessibility and keyboard

For [#62](https://github.com/blisspixel/nemalo/issues/62), run a screen reader
and magnifier on each OS. Examples include Orca on Linux, VoiceOver and Zoom
on macOS, NVDA and Magnifier on Windows. Repeat with keyboard alone on a
terminal where function keys are awkward. Use `Ctrl+O` for function-key
actions and record anything unreachable.

1. Search the local catalog. Edit a long field, move the cursor and clear the
   query. Record the actual announcement, caret and magnifier position.
2. List holdings. Move one row, open details and return. Record which title,
   position and status the screen reader announces and where focus returns.
3. Open Read and Pages. Use `/` to find a known passage. Check the match,
   location and focus after Escape. Repeat in standalone `nemalo read`.
   Compare the same unit and byte offset with `nemalo content read` using
   `--unit` and `--text-offset`. Repeat the TUI steps in plain mode.
4. Open an initialization review for the separate empty directory. Verify
   the target, pending action and confirmation key are perceptible. Cancel
   with Escape and confirm the directory remains empty.

## Host checks

Repeat the [scoped plugin procedure](VALIDATION.md#claude-code-host-acceptance)
in Claude Code on macOS. Record installed and advertised versions, an
in-scope read, an out-of-scope refusal, absence of network and write tools,
and unchanged library files. Use isolated settings and a local test endpoint.

For [#153](https://github.com/blisspixel/nemalo/issues/153), use a long
synthetic book. First observe an ordinary client reading session. Record
which calls require a full unit list, what the host displays or saves, and
whether the caller can continue. Then repeat the same read with the
[compact options](AGENT-INTEGRATION.md#shared-tool-contract). Compare text,
locators, gaps, cursor and delivered bytes. Distinguish a successful tool
call from a complete inline response. Keep the actual client's workflow
separate from a scripted transport test.

## Receipt

Record one row per action and link any redacted evidence. Report missed
announcements, stale focus, extra calls and truncated responses explicitly.

| Date UTC, commit and build | Environment and mode | Action and expected result | Observed output, announcement or focus | Pass, fail or unobserved | Follow-up |
| --- | --- | --- | --- | --- | --- |
| | | | | | |

Retest findings on the intended build before [candidate qualification](RELEASING.md).
