# 0130: Reuse verified content derivation in memory

Date: 2026-12-22
Status: Accepted

## Context

Every `content` retrieval and `content search` unit chunk previously verified
the full holding bytes, re-parsed the library journals up to three times per
call, and re-extracted the entire EPUB or PDF from scratch. A single whole-word
search across a 400-unit EPUB made at least 401 complete verify and extract
passes, and reading a 1 MiB text book in 4 KiB sequential chunks repeated full
extraction over 250 times. Reusing derived views in memory can eliminate
redundant extraction without persisting an index or skipping per-request byte
verification.

## Decision

1. **Revalidate bytes on every request (amending `CONTENT-ACCESS.md`):**
   - Every content request continues to open the explicit asset safely, read an
     immutable bounded copy, and verify byte length, file identity, and full
     SHA-256 against the holding or catalog record before any derivation is
     returned or reused.

2. **Single-pass journal validation and request-scoped passage loading:**
   - `internal/library` consolidates `validateAndParseManaged` so
     `withManagedHolding`, `FindManagedFiltered`, and `lockedManaged` parse
     library journals once per lock acquisition instead of multiple times.
   - `content.LoadPassageBook` verifies holding bytes once and returns all
     reading-order units or PDF pages in one pass for `Service.SearchPassages`,
     producing byte-identical `PassageResult` output with 1 journal parse and 1
     extraction pass per searched holding.

3. **Optional bounded in-memory derivation cache (`content.DerivationCache`):**
   - `app.Service` gains an optional `DerivationCache *content.DerivationCache`
     field (`nil` by default so one-shot CLI invocations and stateless tests
     keep per-call derivation).
   - Long-lived sessions (`nemalo mcp serve`, `nemalo rpc`, and `nemalo tui`)
     attach a 64 MiB LRU cache with per-key single-flight deduplication.
   - Cache keys include the freshly verified SHA-256, byte count, cache kind,
     extractor ID, and representation ID. Failed, cancelled, or oversized
     derivations are never cached. Nothing is written to disk or `.nemalo/`,
     and no reading history or cache status is recorded or reported.

## Consequences

- Benchmarks on synthetic 400-unit EPUB and 500-page PDF libraries dropped
  passage search from 9.41 s / 5.47 s to 29.8 ms / 11.0 ms (316x and 497x
  faster), and sequential 4 KiB reads across 1 MiB of text dropped from
  14.71 s to 0.91 s (16.2x faster) while still re-verifying asset bytes on
  every request.
- This revision keeps the non-persistent search contract in decision 0114
  unchanged while clarifying that per-request verification covers the source
  bytes and allows reusing in-memory derived views across requests within one
  long-lived process.