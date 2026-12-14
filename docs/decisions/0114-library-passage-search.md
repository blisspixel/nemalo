# 0114: library passage search without an index

Status: accepted with this implementation, 2026-12-02. Issue 80. This does
not change a persisted format. The behavior ships in `0.1.0-alpha.29`.

## Decision

`content search` finds whole words in the extracted text of selected
holdings. CLI, JSON, MCP `content_search`, and the TUI Passages step call
`app.Service.SearchPassages`. The search writes nothing, calls no network,
runs no model, and records no reading. There is no index file and no OCR.

The selection is the filtered library, a repeatable set of holding IDs, or
one collection file. Holdings and a collection cannot be combined. An
explicit set is at most 100 IDs. A filtered library above 2000 holdings is
refused before any book is opened. Format `all` includes every holding.
`epub` and `pdf` are searched. Audio and other formats are coverage with
outcome `unsupported` and are not opened. An explicit holding that fails
the format, status, or language filter is omitted. An explicit ID or
collection item that is not in the library is `not_held`.

A query is 1 to 1000 valid UTF-8 bytes. Tokens are Unicode letters and
numbers split on Unicode whitespace. A token that contains punctuation is
rejected. Duplicate tokens that fold together keep the first spelling.
Every term must occur as a whole word, in any order, in the same EPUB
spine document (`epub-text/2`) or PDF page (`pdf-text/1`). One hit is
returned for that unit. `art` does not match `article`. A hyphen is a
boundary, so `well` matches inside `well-known`.

Matching compares runes with `unicode.SimpleFold`. It is not NFKC, mark
stripping, stemming, or full case fold. ASCII `I` matches `i`. U+0130
`İ` does not match `i`: Go's simple fold leaves `İ` unchanged, and Unicode
gives that character Turkic and full mappings only. `ß` does not match
`ss`. The excerpt and the hit offsets are original extracted bytes, so a
match for `café` keeps `é` and does not match `Cafe`.

The hit span covers the first occurrence of each term. An excerpt is an
exact substring. A span that fits in 240 bytes grows on rune boundaries
up to that limit. A wider span is clipped. `complete` is true only when
every selected holding was fully searched and nothing on this page or an
earlier page was incomplete. `matches_found` means this page has hits, or
an earlier page did and this page finished the selection. `no_matches` is
only a finished selection that never hit. `partial` is an unfinished page
with no hits. `stale_selection` means the library or the stored query no
longer matches the continuation; the command exits 0 and does not search
bytes. Cancellation returns the result and a non-zero exit. A usage error
returns no result.

The continuation is its own token, schema 1, not a content cursor. It
records whether an earlier page already matched, so the last page of a
search that found hits stays `matches_found`. A digest mismatch is
`stale_selection` before an out-of-range index is rejected. A hit cursor
opens that passage with `content read` and must not be combined with a
non-zero unit. The text report prints that command, including the catalog,
root, asset, and cursor. `--json` does not. Each request opens at most eight text holdings and returns
at most 20 hits (default 10). `PassageResult` and `PassageHit` are schema
1. The unexported continuation record is a contract root because it carries
`schema_version`, as the content cursors do. `PassageCoverage` has no
schema version and is not a root. `epub-text/2` and `pdf-text/1` list
`search` among their operations.

## Validation

Offline fixtures cover simple fold, original-byte excerpts, whole-word
AND, a wide span, text cursors, a mid-asset continuation, gap and scanned
pages, audio left closed, a deleted audio file still reported unsupported,
format filters, truncated units, a changed library, collection items that
are not held, usage errors, CLI exit codes, a TUI hit that opens the
reader without a bookmark file, and an MCP result equal to the service.
A missing collection path and a path outside the MCP scopes fail the same
way. Hosted CI is the closeout gate and is cited on the issue when it has
actually run.

## Amendment, 2026-12-14: shortest grapheme-cluster covering window (issue 121)

The paragraph above stating that the hit span covers the first occurrence of
each term, and Wave 3's intermediate original-byte covering window, are
superseded by one unified objective for both single-term and multi-term
queries:

- Matching operates on NFC-normalized extended grapheme clusters (UAX #15 and
  UAX #29) with Unicode simple case fold and canonical equivalence (including
  single-case precomposed characters), whole-word boundaries for spaced
  scripts, and grapheme boundaries for unspaced scripts (Han, Hiragana,
  Katakana, Thai, Lao, Khmer, and Myanmar).
- `Start` and `End` select the **shortest covering window in extended grapheme
  clusters, earliest on ties**, while returning the exact winning original
  UTF-8 byte offsets and exact original excerpt bytes (up to the 240-byte
  grapheme-aligned excerpt budget).
- Because every match of a single term spans the same number of grapheme
  clusters, the single-term fast path (earliest normalized match) and the
  multi-term sweep implement the exact same objective, and canonically equal
  decomposed (NFD) versus precomposed (NFC) text selects the same occurrence
  rather than flipping by UTF-8 byte length.

Persisted formats and schema version 1 (`PassageResult`, `PassageHit`, and the
search continuation token) are unchanged. Verification adds explicit single-term
and two-term canonical witnesses, a brute-force reference enumerator over tiny
Unicode strings (spaced and unspaced scripts, ties, and no-hit controls), and
same-surface CLI and TUI checks.
