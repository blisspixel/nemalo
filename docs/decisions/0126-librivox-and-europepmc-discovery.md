# 0126: Keyless LibriVox and Europe PMC discovery adapters

Date: 2026-12-16
Status: Accepted

## Context

Nemalo already links LibriVox project metadata by project ID during Internet
Archive evaluation (decision 0035) and resolves explicit PubMed Central article
versions from the NLM cloud dataset (decision 0100), while Open Library,
Internet Archive, local Project Gutenberg CSV, and OpenAlex provide metadata
search. Searching directly for LibriVox audiobook projects by title or searching
Europe PMC biomedical literature required users to switch to external websites
before returning to `nemalo evaluate` and `nemalo acquire`.

Both LibriVox (`https://librivox.org/api/feed/audiobooks`) and Europe PMC
(`https://www.ebi.ac.uk/europepmc/webservices/rest/search`) publish keyless,
fixed-host HTTPS JSON search APIs suitable for bounded discovery without API
keys, user emails, accounts, or HTML scraping.

## Decision

Add two read-only, keyless, fixed-host discovery adapters under
`internal/discovery` sharing the existing `metadataClient` transport (direct
public-IP dialing, 1 req/s shared pacing, 30s timeout, 2 MiB response ceiling,
no environment proxies, no cookies, no link following):

1. **`librivox` (`librivox.org`):**
   - Extends `*discovery.LibriVox` with `Search(ctx, query, limit, offset)`
     against `https://librivox.org/api/feed/audiobooks/?format=json&extended=1&title=QUERY&limit=N&offset=M`
     (`limit` 1-50, `offset` 0-10000).
   - When a result's `url_iarchive` names a valid Internet Archive item on
     `archive.org` or `www.archive.org`, emits `ID: "archive:<item>"` so the
     user can hand off directly into `nemalo evaluate archive:<item>` and
     existing whole-recording acquisition with bidirectional LibriVox reader
     verification (decision 0035). Otherwise emits discovery-only
     `ID: "librivox:<project_id>"`.
   - Returns `Access: "discovery_only"`, `MediaType: "Audio"`, declared title,
     authors, language, optional copyright year, and checked `https://librivox.org/`
     landing page. Empty search replies (`{"books":[]}` or LibriVox's HTTP 404
     not-found reply) return an empty page rather than an error.
2. **`europepmc` (`www.ebi.ac.uk`):**
   - Adds `*discovery.EuropePMC` with `Search(ctx, query, limit, offset)`
     against `https://www.ebi.ac.uk/europepmc/webservices/rest/search?query=QUERY&format=json&resultType=lite&pageSize=N&page=P`
     (`limit` 1-50, `offset` a multiple of `limit` within the first 10,000
     results).
   - When a hit carries a valid `pmcid`, emits `ID: "pmc:<PMCID>"` and `PMCID`
     so the user can hand off directly into explicit PMC version evaluation
     (`nemalo evaluate pmc:PMC...`, decision 0100). Otherwise, when a hit
     carries a valid `doi`, emits `ID: "doi:<DOI>"` and `DOI` for OpenAlex DOI
     evaluation (decision 0107). Otherwise emits discovery-only
     `ID: "europepmc:<source>:<id>"`.
   - Returns `Access: "discovery_only"`, declared title, authors, publication
     year, publication type, and checked `https://europepmc.org/article/<source>/<id>`
     landing page.

Both adapters are registered in `app.New().Providers` and selectable with
`nemalo search QUERY --source librivox` and
`nemalo search QUERY --source europepmc`. Neither alters `SearchSources` for
`--source all`, neither downloads book or paper bytes, neither claims rights or
peer review from search presence, and neither expands MCP server capabilities
in this decision.

## Consequences

- Audiobooks on LibriVox and biomedical articles on Europe PMC are discoverable
  directly from Nemalo and hand off into the existing audited evaluation and
  acquisition pipelines without weakening fixed-host or rights boundaries.
- Zero new Go dependencies and zero versioned schema changes are introduced:
  both return standard `discovery.Page` and `discovery.Result` payloads.
- Offline unit tests verify valid pages, empty results, Archive/PMC/DOI handoff
  IDs, malformed-record refusal, and host/redirect/pacing boundaries.
