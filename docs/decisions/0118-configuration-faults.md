# 0118: configuration faults name the file

Status: accepted with this implementation, 2026-12-05. Issue 99.

## Decision

A configuration fault names the configuration file. A JSON syntax or type
fault also names the 1-based line and column where the decoder stopped. A
truncated file says the file ended before the JSON object finished. That
error does not wrap `io.ErrUnexpectedEOF`, so it is not rewritten as a closed
connection.

`doctor` still runs when the file cannot be loaded. The text summary adds
one `Config:` line and `Next: edit PATH` only when that fault is set. JSON
carries the same sentence in `config_fault`. Other commands still exit 2.
`version`, `help`, and `update` do not need the file.

## Consequences

`config_fault` is an addition on the unversioned doctor report. Existing
doctor text stays within its line budget when the file loads. A relative
library or review path, an unknown field, a trailing comma, and an
unsupported `schema_version` name the file as well.
