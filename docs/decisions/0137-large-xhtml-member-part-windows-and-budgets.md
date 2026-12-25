# 0137: Large XHTML member handling in epub-text/2 and aligned structured part budgets

Date: 2026-12-25
Status: Accepted

## Context

`internal/content/structure.go` previously capped every single XHTML member at
1024 structural `Part` elements even though `maxStructuredParts` had already been
raised to 16384 for whole books (`internal/content/options.go`) and `epub-text/2`
only needs plain text, structural breaks, located gaps, and element anchor
offsets for navigation/page-list target resolution. Long public-domain books
delivered as a single large XHTML member with dense footnote links or page
markers (for example Project Gutenberg 47001, Cicero *De Officiis*) hit the
1024-part ceiling on the first `content read` call even though `library import`
succeeded (issue 163).

## Decision

1. **Text-only member extraction for `epub-text/2` (and dependent navigation/page-list views):**
   - `extractDocumentWithMode(..., textOnly bool)` runs with `textOnly = true`
     when `loadDocuments` serves tolerant `epub-text/2`, `epub-nav/1`, or
     `epub-page-list/1`.
   - In `textOnly` mode, the parser tracks a deterministic `partCount` counter
     for unnamed `part:N` gap IDs and parent IDs, stores `Part` records only for
     omitted-content gap elements (`maxGapsPerMember = 4096`), and records
     `id:*` element text offsets in a bounded `anchors` map (`maxAnchorsPerMember = 65536`)
     for `epub-nav/1` and `epub-page-list/1` fragment resolution without failing
     on non-gap `<p>`/`<a>` part counts.
   - `epub-text/2` remains bounded by `maxText` (8 MiB per document and across
     the book), XML stack depth 256, attribute length limits, `maxGapsPerMember`,
     `maxAnchorsPerMember`, and the 32 MiB encoded representation limit.
   - All existing fixtures with at most 1024 parts keep byte-for-byte identical
     `text`, `gaps`, gap `part:N` identifiers, and `representation_id` hashes.

2. **Aligned per-member and whole-book ceiling for `epub-structure/1`:**
   - Raise the per-member limit in structured mode (`!textOnly`) from 1024 to
     `maxStructuredParts` (16384), aligning with `Capabilities.Budgets.MaxStructuredParts`.
   - When `epub-structure/1` or `epub-source/1` exceeds `16384` parts, report a
     `budget_exceeded` error naming the zero-based unit index, member path, exact
     limit (`16384`), and advising `--representation epub-text/2` for text access.

## Consequences

- Long single-member EPUBs with dense paragraphs, footnotes, and anchors read,
  navigate, locate, and search normally under default `epub-text/2`.
- `epub-structure/1` retains strict bounded part graphs up to `16384` parts
  with actionable diagnostics when an application requests full structural parts
  beyond that ceiling.
