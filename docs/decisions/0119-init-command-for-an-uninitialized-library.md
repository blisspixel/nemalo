# 0119: name library init for an uninitialized folder

Status: accepted with this implementation, 2026-12-05. Issue 101.

## Decision

`content units`, `content read`, `content navigation`, `content search`,
`library list`, and `library check` print `Next: nemalo library init PATH`
on stderr when the folder is not an initialized library. PATH is the path
the person typed. `--json` does not gain that line.

A list or check that stops before an initialized library does not print its
zero-result summary. The error stands alone, then the init command. Import
already named that command and is unchanged.

## Consequences

The hint is human output only. It does not initialize the library or change
the exit code. A folder that is missing, locked, or already initialized
keeps its own error.
