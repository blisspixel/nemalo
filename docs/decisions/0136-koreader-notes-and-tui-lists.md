# 0136: KOReader JSON reading notes, read-only TUI lists, and extended MCP budgets

Date: 2026-12-22
Status: Accepted

## Context

Following the introduction of portable reading lists
([decision 0128](0128-local-reading-list-and-provider-handoffs.md)), imported
reading notes ([decision 0129](0129-open-loan-assessment-and-exported-reading-notes.md)),
and compact MCP delivery measurements
([compact MCP validation](../VALIDATION.md#compact-mcp-response-measurements-on-2026-12-22)),
three related workflow gaps remained (issues 144, 145, 153):

1. `notes import` parsed `nemalo-reading-notes/1` stores and Libby Reading
   Journey exports, while open e-reader highlight exports from KOReader (JSON
   files containing `entries[]` or a single-book `documents[]` wrapper) were
   not supported.
2. Users could inspect reading lists and reading notes via CLI JSON/human output
   and read-only MCP tools, but the TUI did not expose keyboard-accessible
   read-only views for them.
3. Extended MCP compact byte-budget measurements covered `content_read`,
   `content_locate`, and `content_search` on EPUBs, without mixed 400-unit
   EPUB + 500-page PDF `content_search` and paginated `library_list` replays.

## Decision

1. **KOReader JSON highlight imports (`internal/library/notes.go`):**
   - `parseNotesExportBytes` detects KOReader JSON exports (top-level `entries`
     or single-book `documents` without Libby keys) and normalizes them into
     `NoteBatch` with `source_format: "koreader_json"`.
   - Multi-book exports (`len(documents) > 1`) fail cleanly with guidance to
     split by book.
   - Private e-reader device fields (`file`, `md5sum`) are strictly ignored and
     never used for holding attribution or echoed in errors. Notes still link
     only by corroborated edition identifiers (`ISBN` or `DOI`).

2. **Keyboard-accessible read-only TUI views (`internal/tui/`):**
   - `sections.go` adds `"readinglist"` (`Reading list`) and `"notes"` (`Notes`)
     to the `Collections` section, reachable by `Tab`/`Shift+Tab`, `Ctrl+O`
     action palette, and sidebar selection without altering the existing 13
     `Alt+*` shortcuts or terminal reader key sequences.
   - Both views are strictly offline and read-only: pressing `Enter` calls
     `Service.ReadingListStatus` or `Service.ListNotes` cleanly and populates
     browseable items (`F6`), full detail cards (`Enter`), full presenter reports
     (`F5`), and offline filtering (`/`) using plain-text markers (`read offline`,
     `open in provider`, `availability unknown`; `corroborated`, `ambiguous`,
     `unmatched`) rather than colour alone. External links are never opened
     from the TUI.

3. **Extended MCP compact replay tests (`internal/mcpserver/compact_test.go`):**
   - Adds `TestMCPExtendedCompactListAndSearchBudgets` asserting paginated
     `library_list` and mixed 400-unit EPUB + 500-page PDF `content_search`
     stay well under the 50,000-byte TextContent limit and subsequent
     `units: "selected"` `content_read` stays under 16 KiB.

## Consequences

- E-reader users using KOReader JSON highlight exports participate in the exact
  same preview-first, corroborated-identifier `notes import` workflow.
- The TUI surfaces reading lists and imported notes cleanly and accessibly with
  zero mutation surface and full parity with CLI `present` output.
