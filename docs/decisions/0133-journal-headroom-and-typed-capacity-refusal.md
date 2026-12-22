# 0133: Journal headroom reporting and typed capacity refusal

Date: 2026-12-22
Status: Accepted

## Context

Nemalo stores managed library state in bounded append-only JSONL journals inside
`.nemalo/` so bounded readers and writers never perform unbounded whole-file
rewrites (`operations.jsonl` at 4 MiB, `holdings.jsonl` at 8 MiB,
`narrations.jsonl` at 1 MiB, and `bookmarks.jsonl` at 1 MiB). Measured on
synthetic fixtures in `TestJournalCapacityMeasurements`, a single EPUB import
appends 1,302 bytes to `operations.jsonl` and 592 bytes to `holdings.jsonl`, so
`operations.jsonl` reaches its 4 MiB ceiling around 3,528 imports while
`holdings.jsonl` is still around 22% full. Previously, callers had no advance
headroom visibility in `library status` or `library check`, and hitting a
journal cap returned an untyped error mapped to CLI `operation_failed`.

## Decision

1. **Additive headroom reporting and 90% warning threshold:**
   - `library.State` (`library status`) and `library.LibraryCheck`
     (`library check`) gain additive `journals` (`[]JournalUsage`) entries
     covering `operations.jsonl`, `holdings.jsonl`, `narrations.jsonl`, and
     `bookmarks.jsonl` with `name`, `bytes`, `limit_bytes`, `percent`, and
     `warning` (`true` whenever `bytes * 100 >= limit_bytes * 90`).
   - When any journal has `warning: true`, `library check` appends a `Next`
     advisory directing callers to inspect `nemalo library status` and open a new
     library directory for new acquisitions before writes refuse. Existing
     store integrity semantics (`healthy`) remain strictly bound to stored-byte,
     holding, and journal validation issues rather than utilization warnings.

2. **Typed capacity refusal (`ErrJournalFull` / `journal_full` / `-32004`):**
   - `library.ErrJournalFull` is returned (wrapped with the journal file name
     and an instruction to run `nemalo library status`) by every preflight and
     append byte-limit check across `operations.jsonl`, `holdings.jsonl`,
     `narrations.jsonl`, and `bookmarks.jsonl`.
   - CLI maps `errors.Is(err, library.ErrJournalFull)` to `error_code:
     "journal_full"` (before generic substring checks such as `budget_exceeded`),
     stdio RPC maps it to `CodeJournalFull = -32004`, and MCP prefixes
     `"journal_full: "` in tool error messages while preserving all committed
     records untouched.

3. **Explicit multi-file or rotated-journal compatibility path (deferred):**
   - Existing `maxOperations` (4 MiB) and `maxHoldings` (8 MiB) on-disk bounds
     stay unchanged in schema version 1 so current binaries keep full
     compatibility without silent journal rewrites or truncation.
   - If a future milestone raises capacity beyond a single 4 MiB
     `operations.jsonl` (for example through segmented or rotated operations
     journals), existing `journal.jsonl` forward-compatibility guards
     (`newerRecord`, returning `ErrStateReview` on `schema_version > 1`) already
     ensure older executables refuse cleanly without corrupting state, under a
     new dedicated decision record and schema version.

## Consequences

- Operators and automated callers receive early `>= 90%` warnings in `library
  status`, `library check`, MCP, and RPC before reaching the append cap.
- Hitting any journal cap produces a stable machine-readable refusal
  (`journal_full` / `-32004`) across all entrypoints with existing journal bytes
  and stored assets preserved intact.
- Changing physical journal layout or adding segmentation remains an explicit,
  cleanly gated future schema bump.
