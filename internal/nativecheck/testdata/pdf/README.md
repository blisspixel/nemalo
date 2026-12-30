# PDF stream fixtures

These synthetic pages reproduce [issue 200](https://github.com/blisspixel/nemalo/issues/200).
The fixture hashes in `pdf_ascii85.go` match the original report. The files
were rebuilt in Go using fixed-Huffman literal blocks for the zlib streams
and `encoding/ascii85` for the printable encoding. Keeping the exact bytes
allows independent clients to check the same asset IDs across releases.

Run `go run ./cmd/nativecheck --pdf-streams` with the binary and commit
arguments in [AGENTS.md](../../../../AGENTS.md#verify). The 65 commands cover
five setup calls, 29 reads per view and two cross-view refusals.
Compare `pdf-` and `pdf-layout-` receipts for each row. The same text on
the same page still has a different extractor and representation ID.
Replaying a reference in the other view must return `stale_reference`
with binding `extractor` and no quotation, locator or continuation.

The text operator sequence is `BT /F1 14 Tf 18 42 Td (Range probe 17) Tj ET`.
A trailing space after ET in the partial-group case changes the length
of the compressed stream without changing the displayed text.

| File | Page index | Filters in decode order | Expected |
| --- | --- | --- | --- |
| minimal.pdf | 0 | ASCII85, Flate (partial final group) | Range probe 17 |
| matrix.pdf | 0 | Flate | Range probe 17 |
| matrix.pdf | 1 | ASCII85, Flate (full final group) | Range probe 17 |
| matrix.pdf | 2 | ASCII85 | Range probe 17 |
| matrix.pdf | 3 | Flate, ASCII85 | Range probe 17 |
| matrix.pdf | 4 | Flate, ASCII85 (incorrect order) | unreadable_content |
| matrix.pdf | 5 | ASCII85, Flate (missing end marker) | unreadable_content |
| matrix.pdf | 6 | ASCII85, Flate (damaged end marker) | unreadable_content |
