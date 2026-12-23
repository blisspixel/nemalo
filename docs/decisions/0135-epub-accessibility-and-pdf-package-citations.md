# 0135: Declared EPUB Accessibility 1.1 metadata and verified PDF package citations

Date: 2026-12-22
Status: Accepted

## Context

In [decision 0132](0132-opt-in-package-citation-declarations.md), opt-in
`library citation --package` (`include_package: true` in MCP/RPC) projected
creators, publication date, and publisher only for EPUB holdings. Two format
gaps remained inside issue 151 (Step 4):

1. W3C EPUB Accessibility 1.1 package declarations (`dcterms:conformsTo`,
   `schema:accessMode`, `schema:accessModeSufficient`,
   `schema:accessibilityFeature`, `schema:accessibilityHazard`,
   `schema:accessibilitySummary`, and `a11y:certifiedBy`) were not extracted or
   surfaced even when present in the OPF `<metadata>`.
2. Verified PDF holdings returned `unsupported_format` under `--package`
   instead of inspecting catalog `/Metadata` XMP Dublin Core streams (preferred
   by PDF 2.0 / ISO 32000-2) and trailer `/Info` `/Author`.

## Decision

1. **Declared EPUB Accessibility 1.1 projection (`internal/assessment`, `internal/app`, `internal/present`):**
   - `ParseEPUBCitationMetadata` extracts package-level `<meta property="...">`
     and `<link rel="dcterms:conformsTo" href="...">` entries within `<metadata>`
     under strict item, length, UTF-8, control-byte, and Unicode format-character
     budgets.
   - `app.CitationResult` gains additive `accessibility` (`*assessment.EPUBAccessibilityMetadata`)
     populated only when `--package` verifies a stored EPUB that declares at
     least one accessibility field. Declared properties are surfaced as publisher
     claims without certifying conformance.

2. **Verified PDF package citations (`internal/pdftext/metadata.go`, `internal/library/metadata.go`, `internal/app/citation.go`):**
   - `library.VerifyManagedAsset` generalizes `safeio` SHA-256 verification to
     both `"epub"` and `"pdf"` holdings while keeping `Metadata.ByteStatus`
     as `"not_revalidated"` and refusing tampered bytes. Audio formats remain
     `unsupported_format`, and ID3 tags are never projected.
   - `pdftext.InspectCitationMetadata` reads the catalog `/Metadata` XMP stream
     within a 2 MiB decompression budget, 2048 XML elements, and panic recovery,
     extracting only Dublin Core (`http://purl.org/dc/elements/1.1/`)
     `dc:creator`, `dc:publisher`, and `dc:date`, plus trailer `/Info` `/Author`.
   - File timestamps (`pdf` `/CreationDate`, `/ModDate`, `xmp:CreateDate`,
     `xmp:ModifyDate`) are strictly ignored.
   - When XMP `dc:creator` and trailer `/Info` `/Author` both exist and match
     exactly, `author` is projected (`origin: "pdf_xmp_and_info"`); when they
     disagree, no `author` is projected and the conflict stays in the sidecar
     with `status: "ambiguous"`.

3. **Default journal-only citation preserved:**
   - Calling `library citation` without `--package` never opens stored EPUB or
     PDF bytes, never sets `package_verified` or `accessibility`, and produces
     identical `metadata_sha256`.

## Consequences

- `library citation`, `nemalo library citation --package` (CSL-JSON, BibTeX,
  RIS), MCP `library_citation`, and RPC `library.citation` now support verified
  PDF package declarations and declared EPUB Accessibility 1.1 metadata with no
  schema-version break (`internal/contract` remains strictly additive).
- Default journal-only behavior, `metadata_sha256`, and non-projection of audio
  ID3 tags and PDF file timestamps remain invariant.
