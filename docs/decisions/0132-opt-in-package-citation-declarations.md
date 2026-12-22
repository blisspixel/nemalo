# 0132: Opt-in package citation declarations

Date: 2026-12-22
Status: Accepted

## Context

Committed holding records in `holdings.jsonl` intentionally omit creator, date,
and publisher declarations so journals stay compact and citation exports remain
read-only against `.nemalo/` without touching stored content files
([decision 0087](0087-source-bound-evidence-and-citations.md)). For EPUB editions
held offline in a library, callers producing CSL-JSON, BibTeX, or RIS bibliographies
need declared authors, editors, translators, publication dates, and publishers
without weakening journal-only defaults or mixing inferred metadata with verified
package declarations.

## Decision

1. **Journal-only default preserved:**
   - `Service.Citation` and default CLI `library citation`, MCP
     `library_citation`, and RPC `library.citation` calls continue reading only
     `.nemalo/holdings.jsonl` and omit opening content or receipt paths. Default
     outputs remain byte-for-byte unchanged, with `package_verified` omitted
     (`false`) and `package_status` empty.
   - `Metadata.ByteStatus` stays `"not_revalidated"` and `MetadataSHA256` stays
     identical between default and `--package` / `include_package` exports so
     existing source-bound evidence references remain bound exclusively to
     committed holding metadata.

2. **Explicit opt-in package verification:**
   - `Service.CitationWithOptions` (`CitationOptions{IncludePackage: true}`),
     CLI `--package`, MCP `include_package`, and RPC `include_package` opt into
     opening the held file once when `Format == "epub"`, verifying regular-file
     mode, exact byte length, and exact SHA-256 against the recorded asset ID.
     Tampered, resized, replaced, or unreadable EPUB files fail with no usable
     citation data.
   - Non-EPUB formats (`pdf`, `mp3`, `mp4`, etc.) do not attempt ID3, PDF, or
     container-tag author projection and report `package_status: "unsupported_format"`
     with `package_verified: false`.

3. **Strict, conservative OPF declaration projection:**
   - `assessment.InspectEPUBMetadata` / `ParseEPUBCitationMetadata` parses OPF
     XML within existing container and XML budgets using control-character
     sanitization (`sanitizeCitationToken`, `sanitizeCitationValue`).
   - Explicit MARC relator roles project `aut` -> `author`, `edt` -> `editor`,
     and `trl` -> `translator` across EPUB 2 `opf:role` and EPUB 3
     `<meta refines="#id" property="role">`. Non-author roles (`ill`, `nrt`,
     etc.) and conflicting role assignments are never promoted into `author`
     (`unprojected_role` retains candidates in the sidecar). Role-less
     `dc:creator` entries project to `author` (`origin: "package_declaration_roleless"`)
     only when no explicit `aut` creator exists.
   - `dc:date` projects to CSL `issued.date-parts` only when a single unique
     unambiguous publication date (`opf:event="publication"`, or un-evented dates
     when no publication event exists; `modification`/`creation` events are
     ignored) validates against strict W3C-DTF Gregorian calendar bounds (`YYYY`,
     `YYYY-MM`, `YYYY-MM-DD`). Ambiguous or malformed calendar dates remain in
     the `fields` sidecar as `ambiguous` or `unusable`.
   - `dc:publisher` projects only when a single unique non-empty value exists;
     multiple distinct publishers stay `ambiguous` in `fields`.
   - All package-projected `CitationField` entries set `bytes_verified: true`.

## Consequences

- Callers that need lightweight journal-only citation export without touching
  `assets/` experience zero behavior or performance change.
- Callers that opt into `--package` / `include_package` on EPUBs obtain complete
  CSL-JSON, BibTeX, and RIS records verified against the held EPUB hash while
  keeping provenance (`bytes_verified`, `origin`, `package_status`) explicit.
- Adding new bibliographic formats later requires an explicit extractor rule
  rather than ad-hoc tag guessing.
