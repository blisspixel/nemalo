# 0146: PDF ASCII85 content streams

Date: 2026-12-29
Status: Accepted

## Why

The [two synthetic PDFs](../../internal/nativecheck/testdata/pdf/README.md)
in [issue 200](https://github.com/blisspixel/nemalo/issues/200) isolate an
encoding error. The stream reader in digitorus/pdf v0.3.0 passes PDF framing
to [encoding/ascii85](https://pkg.go.dev/encoding/ascii85#Decode), which
expects unframed data. This lost valid text and accepted a missing terminator.
Removing bytes at the end of the PDF stream would also be wrong when the
ASCII85 data only appears after inflation.

## Decision

For page content, forms and font streams handled by the text and layout
extractors, decode ASCII85 at its declared position in the chain. Follow
[ISO 32000-1 section 7.4.3](https://opensource.adobe.com/dc-acrobat-sdk-docs/standards/pdfstandards/pdf/PDF32000_2008.pdf#page=33).
Require a final `~>`, only PDF whitespace after it, whole groups or a valid
partial group, and zero shorthand only at a group boundary. Reject overflow.
Use the zlib reader for Flate, including its final checksum. Refuse trailing
compressed bytes and partial output on errors.

The adapter accepts unencrypted ASCII85Decode and FlateDecode chains of at
most 16 stages without predictors. Unsupported combinations stay gaps.
Other filter chains use the existing library. Each decoded stage fits the
stream budget. Charge the encoded section and every decoded stage to the
aggregate stream budget, and the section to the file read allowance.
The pre-parse, cancellation and page limits in [0021](0021-pdf-pages-and-text.md)
still apply. This change does not add ASCII85 handling to parser-internal
object streams, cross-reference tables or XMP.

The pinned parser exposes no raw reader. Its Data method also decodes filters.
Isolate the dependency on its internal layout in `streamOffset`, which reads
only the numeric StreamOffset on the resolved object through reflection.
Check the field type, section bounds and endstream boundary. A missing
field fails closed. Avoid recursive string formatting, scanning arbitrary
file bytes for delimiters or modifying the source. Replace this adapter
when the parser exposes raw sections or implements PDF framing. Recheck
the exact fixtures on every dependency change.

## Compatibility

This repairs decoding before the existing extraction rules. Keep the page
order, text and layout algorithms, extractor names and cursor formats.
The representation digest includes all texts, units and located gaps.
An old cursor for a changed result must fail even on a different page.
An unaffected document keeps its exact ID. The CLI acceptance run checks
the original file hashes, locators, replay, mismatches and unchanged files.
