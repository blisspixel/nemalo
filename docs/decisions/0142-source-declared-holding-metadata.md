# 0142: Source-declared bibliographic metadata on packet holdings

Date: 2026-12-25
Status: Accepted

## Context

Holdings imported from arXiv, PMC, DOI, and OpenAlex intake packets hold PDF
content whose container check does not extract a verified document title, so
`Holding.Titles` stays empty (`[]`). Although the acquisition receipt already
recorded `intent.selection.titles`, `creators`, and `dates` from the discovery
evaluation, import dropped those fields, forcing users to cross-reference
`source_id` values externally when listing or searching PDF holdings (issue 170).
Separately, Internet Archive EPUB records can carry an edition date that helps
distinguish catalogued metadata from scanned text (issue 171).

## Decision

1. **Keep verified metadata and source declarations strictly separate:**
   - `Holding.Titles` continues to hold only titles measured directly from the
     held container bytes (for example OPF `dc:title` in an EPUB).
   - `library.Source` adds additive `omitempty` provenance fields
     `declared_titles`, `declared_creators`, and `declared_dates` (`[]string`),
     populated only for `"packet"` sources from `receipt.json` selection
     metadata. Existing non-packet and legacy holding records remain
     byte-identical.
   - Journal validation (`validHolding`) validates all three slices against
     `validDeclaredList` (at most 32 non-empty entries, each at most 2,000 bytes
     without NUL or line breaks) and refuses non-packet sources carrying those
     fields. Import bounds each field to 32 deduplicated values and 8 KiB
     cumulative UTF-8 bytes so large multi-author catalogs never overflow the 64
     KiB holding record cap, recording a limitation when values are truncated or
     skipped.

2. **Search and display declared source metadata with clear attribution:**
   - `library list --query` (`holdingMatches`) matches `source.DeclaredTitles`,
     `source.DeclaredCreators`, and `source.DeclaredDates` alongside
     `source.SourceID` and `Holding.Titles`.
   - When `Holding.Titles` is empty, terminal and TUI holding listings display
     the first `DeclaredTitles` entry suffixed with ` (declared by source)` and
     present `Declared title (source)`, `Declared creator (source)`, and
     `Declared date (source)` under source provenance.

## Consequences

- Importing arXiv, PMC, DOI, OpenAlex, and Archive intake packets carries
  declared titles, creators, and dates into the holding provenance where
  `library list --query`, TUI cards, and JSON output can find and display them
  without mistaking source catalog claims for verified container metadata.
