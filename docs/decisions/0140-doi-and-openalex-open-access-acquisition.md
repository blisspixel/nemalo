# 0140: Acquire open-access PDFs from evaluated DOI and OpenAlex locations

Date: 2026-12-25
Status: Accepted

## Context

`nemalo evaluate doi:DOI` and `nemalo evaluate openalex:W...` already query
OpenAlex works and list declared `open_access.locations` with licenses and
PDF URLs, plus `pmc:` and `arxiv:` identifiers. However, `acquire` previously
rejected `doi:` and `openalex:` identifiers even when `evaluate` listed an
explicit open-access PDF on a trusted repository with a recognized open license,
forcing readers to download PDFs manually outside intake receipts and rights
provenance (issue 164).

## Decision

1. **Fixed OA repository/publisher host allowlist and license check (`internal/discovery/openalex_oa.go`):**
   - `OpenAlex.Evaluate` recognizes `oapen:20.500.12657/N` location identifiers
     alongside `pmc:` and `arxiv:`.
   - When an OpenAlex location declares `is_oa: true`, a recognized open
     license (`cc-by*`, `cc0*`, `public-domain`, `pd`, `mit`, `apache-2.0`,
     `bsd*`, `ogl-*`, `gpl*`, `lgpl*`, `mpl*`, or Creative Commons license URLs),
     and a valid `https://` `pdf_url` on a curated exact-hostname allowlist of
     major open-access repositories and OA publishers (no wildcards),
     `OpenAlex.Evaluate` offers a deterministic `OfferedFile` (`oa-N-<host>.pdf`,
     `access_status: "openalex_oa_pdf"`, `Bytes: nil`) and sets
     `Evaluation.Access` to `"open_access_locations_listed"`.
   - Works whose locations are closed, lack a recognized open license, have no
     `pdf_url`, or point off-allowlist remain `discovery_only` with zero offered
     files, preserving all existing evaluation contracts and printing manual
     `nemalo library import` guidance when an open `pdf_url` is present.

2. **Safe bounded OA PDF transfer (`OpenAlex.Download` and `internal/acquisition`):**
   - `OpenAlex.Download` uses `NewFileClient(AllowedOpenAlexOAHost)` with
     public global-unicast IP pinning, proxy suppression, identity encoding, and
     redirect target enforcement so every hop remains on the fixed allowlist.
   - `OpenAlex.Download` refuses non-PDF HTTP `Content-Type` values (such as
     `text/html` paywalls or 404 pages) and verifies that the response stream
     begins with `%PDF-` before writing intake bytes to disk; `assessment` still
     runs full PDF page-tree and active-content checks prior to receipt
     completion.
   - `internal/acquisition` accepts `doi:` and `openalex:` PDF selections,
     handles undeclared `file.Bytes` cleanly by checking `Content-Length` (or
     chunked bounds) against `Request.MaxBytes`, and records fresh OpenAlex
     evaluation metadata and license provenance in the intake receipt.
   - Scoped MCP network acquisition remains restricted to explicitly allowed
     catalog tools; MCP does not add arbitrary OA acquisition.

## Consequences

- `nemalo evaluate doi:DOI` followed by `nemalo acquire doi:DOI --file oa-1-...pdf --output INTAKE`
  creates a verified, scanned intake packet with full DOI and open-license
  provenance for allowlisted OA repositories while refusing HTML interstitials
  and off-allowlist redirects cleanly.
