# 0139: Opt-in normalized matching in content locate

Date: 2026-12-25
Status: Accepted

## Context

`content locate --text` performs exact, case-sensitive UTF-8 byte matching in
extracted text so that quotations resolve to verifiable source coordinates. When
checking citations across EPUB and PDF holdings (issue 166), exact searches fail
on typographic differences that preserve wording: whitespace runs and paragraph
breaks, letter case, curly versus straight quotes, en/em/minus dashes versus
ASCII hyphen-minus, soft hyphens (`U+00AD`), and hyphenated line breaks
(`word-\nbreak`).

## Decision

1. **Preserve exact matching as the default (`Request.MatchMode` = `""` or `"exact"`):**
   - Existing `content locate` behavior, output format, and cursor coordinates
     remain completely unchanged by default.

2. **Add opt-in `--match normalized` (`MatchMode: "normalized"`):**
   - Implemented deterministically in `internal/content/locate.go` across
     `epub-text/2`, `pdf-text/1`, and `pdf-layout/1`.
   - Applies explicit rune-by-rune folds while tracking the exact original UTF-8
     source byte range `[origStart, origEnd]` for every normalized rune:
     - `case`: Unicode lowercase folding (`unicode.ToLower`).
     - `whitespace`: runs of Unicode whitespace (spaces, tabs, `\r`, `\n`,
       non-breaking spaces) folded to a single ASCII space.
     - `quotes`: typographic single and double quotes (`U+2018`..`U+201B`,
       `U+2032`, `U+FF07`, `U+201C`..`U+201F`, `U+2033`, `U+FF02`) folded to
       `'` and `"`.
     - `dashes`: hyphen/dash/minus variants (`U+2010`..`U+2015`, `U+2212`,
       `U+FE58`, `U+FE63`, `U+FF0D`) folded to `-`.
     - `soft_hyphen`: `U+00AD` dropped.
     - `line_end_hyphen`: `<letter>[-|U+2010|U+2011]\r?\n[ \t]*<letter>` joined
       without inserting whitespace (preserving non-breaking punctuation dashes
       such as em-dash before line breaks).

3. **Honest evidence fields on normalized matches (`internal/contract` additive):**
   - `Result.MatchMode` reports `"normalized"`; `Result.Limitations` appends an
     explicit statement that normalized matching was used and is not a
     byte-exact comparison.
   - Each `Match` reports the exact original source byte range `[Start, End)`, a
     bounded preview of the real source slice (`MatchedText`), the sorted list of
     folds actually exercised between source and query (`AppliedFolds`), and a
     continuation `Cursor` pointing at `Start` in the exact source coordinates.

4. **Surface wiring:**
   - Expose `--match exact|normalized` in CLI `content locate`, `match` in MCP
     `content_locate` and RPC `content.locate`, and `Ctrl+N` / `m` mode toggle
     in the TUI Find modal.

## Consequences

- Callers checking quotations across PDF line breaks, hyphenation, curly quotes,
  and dash variants can locate exact verifiable source spans in one command while
  keeping every fold explicitly disclosed.
