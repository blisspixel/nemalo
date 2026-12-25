# 0138: Position-grouped pdf-layout/1 representation and PDF extraction quality gaps

Date: 2026-12-25
Status: Accepted

## Context

`pdf-text/1` (`nemalo.pdf.text/1`) intentionally emits text in raw PDF content
stream order. On real-world journal articles, author manuscripts, and older
OCR-layered or typeset PDFs (issue 167), content streams frequently emit one
word per `BT..ET` or `Td`/`Tm` call, split words across slightly offset
fragments (`ethic\nal\ntheor\ny`), or place glyphs letter-by-letter (`t h e`).
Returning `pdf-text/1` alone gives callers no explicit signal when extracted
prose is severely fragmented and no built-in representation that groups
positioned glyphs into lines and paragraphs.

## Decision

1. **Preserve `pdf-text/1` text order and add explicit page quality gaps (`internal/pdftext/quality.go`):**
   - Leave `pdf-text/1` extracted text completely unchanged.
   - Run bounded per-page quality heuristics on both `pdf-text/1` and
     `pdf-layout/1`:
     - `fragmented_lines`: reported when a page has at least 8 non-empty lines
       and at least 45% contain a single whitespace-delimited token (advising
       `--representation pdf-layout/1` on `pdf-text/1`).
     - `split_tokens`: reported when a page has at least 20 tokens and at
       least 40% are single-letter tokens (excluding isolated `a`/`A`/`I`
       unless part of a run of 3 or more consecutive single-letter tokens).

2. **Add opt-in `pdf-layout/1` (`nemalo.pdf.layout/1`, `internal/pdftext/layout.go`):**
   - Track bounded 2D affine graphics/text matrices (`q`/`Q`/`cm`, Form XObject
     `/Matrix`, `Tm`/`Tlm`/`Td`/`TD`/`T*`/`TL`, `Tf`, `Tc`, `Tw`, `Tz`, `Ts`,
     `TJ` numeric kerning) and bounded glyph widths (`/Widths`, `/FirstChar`,
     `/LastChar`, `/MissingWidth`, CID `/DW`, `/W` with `0.5` em fallback).
   - Group positioned spans into lines by vertical baseline proximity
     (`|y_a - y_b| <= 0.45 * minFontSize`), sort lines top-to-bottom and spans
     left-to-right within each line, join spans within `0.40 * effectiveSpaceWidth`
     without inserting whitespace, collapse redundant span-boundary spaces,
     insert `\n\n` when vertical line spacing exceeds `1.55` times the median
     line drop, and remap non-text gaps onto valid UTF-8 byte offsets.

3. **Expose `pdf-layout/1` across shared interfaces:**
   - Wire `pdf-layout/1` through `internal/content`, `internal/present`, CLI
     `content units|read|locate`, `content capabilities`, MCP (`content_units`,
     `content_read`, `content_locate`), and `nemalo-rpc/1` while keeping
     `pdf-text/1` as the default PDF text representation.

## Consequences

- Callers immediately see `fragmented_lines` or `split_tokens` gaps in `pdf-text/1`
  output instead of silent degeneration.
- Opting into `--representation pdf-layout/1` repairs single-word lines,
  intra-word splits, and letter-by-letter spacing while preserving all
  extraction budgets and non-text gap reporting.
