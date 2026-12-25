# 0143: Tolerant missing-manifest spine handling during EPUB content reads

Date: 2026-12-25
Status: Accepted

## Context

Machine-generated EPUBs (notably Internet Archive scanned-book EPUBs) can list
a `<spine><itemref idref="..."/></spine>` entry whose `idref` has no matching
`<manifest><item id="..."/>` element. Assessment and library import classify
the package as `review` (`invalid_or_unsupported`, reporting `EPUB spine
references missing manifest item`), which accurately reflects the broken OPF
manifest. However, because content reading (`VisitEPUB`, `VisitEPUBResource`,
`ReadEPUBNavigation`, and `ReadEPUBCover`) used the same strict spine loop, a
single dangling `itemref` blocked reading every valid chapter of the held book
(issue 171).

## Decision

1. **Preserve strict classification at intake and check:**
   - `assessment.Inspect`, `assessment.InspectContext`, `assessment.VisitEPUB`,
     `assessment.VisitEPUBResource`, `assessment.ReadEPUBNavigation`, and
     `assessment.ReadEPUBCover` continue refusing missing-manifest spine entries,
     keeping `check` and `library import` dispositions unchanged (`review` /
     `invalid_or_unsupported`).

2. **Skip dangling `itemref`s tolerantly in content readers without weakening security:**
   - Add `VisitEPUBTolerant`, `VisitEPUBResourceTolerant`,
     `ReadEPUBNavigationTolerant`, and `ReadEPUBCoverTolerant` in
     `internal/assessment`. These perform all ZIP CRC/size/symlink/path-safety,
     manifest member, active-content, external policy indicator, encryption, and
     repeated-reading-order checks identically, while skipping spine `itemref`s
     whose `idref` is absent from `<manifest>` and returning the count of
     skipped entries (`skippedSpine`). Visited document indices stay sequential
     over the readable units.
   - If every spine entry references a missing manifest item (0 readable
     reading-order documents remain), loading still fails closed.

3. **Surface incompleteness explicitly across outputs and passage search:**
   - `epub-text/2`, `epub-structure/1`, `epub-source/1`, `epub-nav/1`,
     `epub-page-list/1`, and `LoadPassageBook` append the non-standing limitation:
     `1 spine entry had no manifest item and was skipped; reading order text may be incomplete.`
     (or plural `<N> spine entries had no manifest item and was skipped; reading order text may be incomplete.`).
   - Representation IDs include `SkippedSpine` only with `omitempty` when `> 0`,
     leaving hashes for valid EPUBs byte-identical.
   - Passage search (`internal/app`) marks holdings with skipped spine entries as
     `searched_with_gaps` (`Complete: false`), and `--quiet` mode preserves the
     skipped-spine limitation verbatim.

## Consequences

- Held EPUBs imported with `invalid_or_unsupported` solely due to dangling OPF
  spine `itemref`s can now be inspected, listed, searched, located, navigated,
  covered, and read chapter-by-chapter while always stating how many spine
  entries were skipped.
