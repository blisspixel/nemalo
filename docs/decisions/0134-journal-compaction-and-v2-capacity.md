# 0134: Lossless journal compaction, schema version 2 capacity, and SHA-256 parse cache

Date: 2026-12-22
Status: Accepted

## Context

In [decision 0133](0133-journal-headroom-and-typed-capacity-refusal.md),
managed journals kept schema version 1 ceilings (4 MiB `operations.jsonl`, 8 MiB
`holdings.jsonl`) while adding headroom warnings and `journal_full` refusals.
Two structural scalability limits remained (issue 150):

1. Every import or rescan appended full historical operations and superseding
   holding lines forever, capping a library around 3,528 imports (or about 100
   multi-track MP3 audiobooks). Raising limits silently would cause released
   v1 executables that check file size before parsing records to return an
   opaque `ErrStateReview` instead of naming a newer Nemalo.
2. Every read-locked library operation reparsed all JSONL lines from scratch,
   making a 50,000-holding journal costly to query even when no journal byte
   changed.

## Decision

1. **SHA-256-verified in-memory parsed-journal cache (`internal/library/holdings.go`):**
   - `validateAndParseManagedLimits` reads the committed `narrations.jsonl`,
     `operations.jsonl`, and `holdings.jsonl` bytes under the OS file lock and
     hashes all bytes with `crypto/sha256` together with `libraryID` and
     configured size bounds.
   - When the exact SHA-256 tuple hits the bounded 8-entry, 96 MiB LRU cache,
     redundant per-line canonical JSON decode/re-encode is skipped while still
     returning fresh top-level slice clones; any byte mutation misses
     immediately and runs a full canonical parse.

2. **Explicit preview-first `library compact` and schema version 2:**
   - Fresh `library init` continues writing `schema_version: 1` (`4 MiB` /
     `8 MiB`) and existing v1 libraries such as `testdata/alpha2-library` open
     in place without migration.
   - `nemalo library compact LIBRARY [--apply] [--plan DIGEST]` (and shared
     service `CompactLibrary`, MCP `library_compact_preview`/`library_compact_apply`
     under `--allow-write`, and RPC `library.compact`) previews and commits
     lossless compaction:
     - Refuses libraries with pending `import_intent`/`rescan_intent` or open
       cleanup manifests; leaves stored assets and receipts untouched.
     - Deduplicates `holdings.jsonl` to the sorted latest canonical line per
       distinct holding, upgrades `journal.jsonl` records to `schema_version: 2`,
       and replaces historical operations with one `checkpoint` record carrying
       `schema_version: 2`, monotonic `sequence`, `checkpoint_holdings_count`,
       and `checkpoint_holdings_sha256` (exact SHA-256 over the committed
       prefix of canonical `holdings.jsonl` lines).
     - Applies changes atomically via temp-file sync + rename in lossless order:
       (1) compacted `holdings.jsonl` (valid under the old `operations.jsonl`),
       (2) upgraded `journal.jsonl` (`schema_version: 2`), and
       (3) `operations.jsonl` `checkpoint`.
   - Libraries at `schema_version: 2` permit 64 MiB `operations.jsonl` and
     128 MiB `holdings.jsonl` (over 50,000 holdings cleanly, plus `> 1,000`
     thirty-track recordings), and `JournalUsage` reports additive
     `estimated_remaining` and `assumed_record_bytes` estimates.

3. **Forward-compatibility boundary (`decision 0096`):**
   - Upgrading `journal.jsonl` to `schema_version: 2` guarantees that earlier
     executables implementing schema version 1 fail immediately at line 1 of
     `journal.jsonl` with `newerFormatError` ("may come from a newer Nemalo")
     before inspecting `operations.jsonl` or `holdings.jsonl` sizes.

## Consequences

- Existing libraries stay untouched on disk until an operator explicitly runs
  `library compact --apply --plan DIGEST`.
- Compacted libraries gain 16x per-journal byte caps plus history pruning while
  retaining cryptographic SHA-256 binding between `checkpoint` and baseline
  holdings and O(SHA-256) warm read performance.
- Multi-segment rotation past 128 MiB remains unnecessary now and can be added
  under `schema_version: 3` later if needed.
