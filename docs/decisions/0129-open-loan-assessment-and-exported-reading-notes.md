# 0129: Protected-loan stub refusal and opt-in exported reading notes

Date: 2026-12-21
Status: Accepted

## Context

Users who obtain open EPUB or PDF loans alongside protected loans and export
reading highlights or notes (such as Libby Reading Journey exports) need clear
safety boundaries:

1. Adobe Content Server Message (`.acsm`) fulfillment stubs are not open book
   files and must never be treated as importable books, fulfilled over the
   network, or stripped of DRM.
2. Exported reading notes should be usable offline independently of book bytes,
   linked to a managed holding only when declared edition identifiers
   corroborate it (never by matching titles alone), previewed before writing,
   and kept out of `.nemalo/` and diagnostic error text.

## Decision

1. **Protected-loan stub (ACSM) recognition and refusal:**
   - `internal/assessment` detects Adobe ACSM XML fulfillment tokens
     (`<fulfillmentToken` and `http://ns.adobe.com/adept` within the leading
     16 KiB) as `DetectedFormat: "acsm"` and `Status: "needs_review"` with
     explicit finding `protected_loan_stub_acsm`.
   - `library import` refuses any detected `"acsm"` file or `.acsm` extension
     during assessment before creating holdings, journal entries, or bookmarks,
     explaining that protected loans remain in their authorized provider
     reader. Folder `ingest` keeps `.acsm` files `not_imported`.

2. **Opt-in offline reading-notes import (`nemalo notes`):**
   - Stores user notes in an explicit JSON file (`nemalo-reading-notes/1`)
     outside `.nemalo/`, library `assets/`, and `cleanup/`, enforcing the same
     `internal/safeio` symlink/containment and atomic synced-write protections
     as `nemalo-reading-list/1`. Excluded from MCP like bookmarks.
   - Parses Libby Reading Journey JSON exports and portable
     `nemalo-reading-notes/1` batches strictly offline within a 4 MiB file cap
     and 5,000 entries per batch, rejecting duplicate JSON keys and invalid
     UTF-8, and never echoing user quotes, notes, or titles in error strings.
   - Links a batch to a managed holding only when normalized declared edition
     identifiers (`isbn:` / `doi:`) uniquely match one holding
     (`corroborated_identifier`). Multiple matching holdings report
     `ambiguous_multiple_holdings` without picking one; zero matching
     holdings stay `unmatched` even when title and authors match.
   - `nemalo notes import` previews by default with a deterministic
     `nemalo-notes-import-plan/1` digest, requires `--apply` (and optional
     `--plan`) to write, `nemalo notes list` views saved notes with or without
     a library, and `nemalo notes remove --batch ID` undoes one imported
     batch atomically.

## Consequences

- Protected `.acsm` stubs cannot enter managed holdings, alter bookmarks, or
  trigger hidden network fulfillment.
- Exported notes remain portable and inspectable offline without fabricating
  edition links or leaking private note content into errors.
