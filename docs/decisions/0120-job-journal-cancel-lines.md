# 0120: one cancel line in a job journal

Status: accepted with this implementation, 2026-12-05. Issue 106.

## Decision

A job journal records `cancel_requested` at most once. Later cancel calls
in the same process do not append another line. Progress is still recorded
at most every two seconds and at most 10,000 times; further reports stay
with the running job and are not a journal line.

The fullest sequence the writer emits is one the reader and `Observe`
accept: the queued line, the running line, those progress lines, one cancel
line, and the finished line. That is `maxProgress + 4` records, which is
the observer's record limit, and it stays inside the 6 MiB read allowance.
A second cancel used to push the same journal over the record limit.

## Consequences

Cancelling a running job still stops it at its next check. A cancel that
arrives from another process is still one marker, and the owner still
records it once. This does not change the journal schema.
