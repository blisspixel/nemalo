# 0131: Portable evidence references, stale bindings, and batch check

Date: 2026-12-22
Status: Accepted

## Context

`nemaloevidence1:` evidence references (decision 0087) hashed `content.Result`
with `Library` left populated, binding every reference to the library's
absolute mount directory so copying a library to another folder invalidated
existing citations. When a reference went stale from a moved library, a rescan
promotion, a second provenance copy, or a narration update, `stale_reference`
gave no indication of which binding changed, and MCP instructions attributed
every `stale_reference` only to a changed source or extractor. Checking many
saved references also required one full-book replay per reference.

## Decision

1. **Portable version-2 evidence tokens (`nemaloevidence2:`):**
   - Newly minted evidence references use `SchemaVersion: 2` and prefix
     `nemaloevidence2:`. Their `retrievalDigestV2` clears `Result.Library`
     alongside `Evidence`, `Limitations`, `SourcePath`, and `CatalogID` so
     valid citations replay as current after a library directory is moved or
     copied.
   - `nemaloevidence1:` tokens (`SchemaVersion: 1`) remain accepted and replay
     against their original `retrievalDigest` at the original library path.

2. **Deterministic `stale_binding` disclosure:**
   - Additive `Result.StaleBinding` (`asset`, `library`, `holding`, `metadata`,
     `extractor`, `representation`, or `retrieval`) names the exact binding that
     failed when `stale_reference` occurs, still returning zero quotation,
     range, continuation, path, or URL.

3. **Library journal sequence numbers and read-only batch `evidence_check`:**
   - `library.State` exposes `operations_sequence` and `narration_sequence`
     from already-parsed journals so callers can skip checks when neither has
     advanced.
   - `Service.CheckEvidence`, `nemalo library evidence-check`, read-only MCP
     `evidence_check`, and RPC `evidence.check` accept 1 to 100 tokens and
     verify library identity, holding digest, and metadata digest in one
     journal pass (`byte_status: "not_revalidated"`), returning `current`,
     `stale` with `stale_binding`, `not_held`, or `invalid_reference` without
     opening stored books or returning quotes.

4. **Synchronized guidance:**
   - MCP server instructions and `plugins/nemalo/skills/nemalo/SKILL.md`
     document all seven `stale_binding` causes, `nemaloevidence2:` portability,
     `library_status` sequences, `evidence_check`, and exact re-minting rules.

## Consequences

- Copying a library preserves `nemaloevidence2:` citations while reporting
  `stale_binding: retrieval` for legacy `nemaloevidence1:` references.
- Consumers can detect unchanged libraries in one `library_status` call and
  triage batches cheaply before re-minting fresh evidence reads.