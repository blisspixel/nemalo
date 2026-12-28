# 0145: Replayable content selections

Date: 2026-12-28
Status: Accepted

## Context

The caller repeats the selection when verifying a bounded read
([0087](0087-source-bound-evidence-and-citations.md)). Compact manifests, cross-unit
reading and break-aware endings can affect what is returned. Older
`evidence.selection` objects omitted those options. A cursor could also
supply a 400-byte limit while the selection recorded the calling interface's
default of 4096. Copying the reported parameters could then produce a
different result and a stale reference even with unchanged library files.

## Decision

Keep the `nemalo-evidence/1` result and add three optional fields to
`selection` under [0097](0097-versioned-field-contract.md). The caller can
repeat `units`, `cross_units` and `end_at` directly in MCP. The RPC parameters
for `units` and `text_offset` are `units_mode` and `offset`. Use the original
cursor when present. Supplying a new unit or offset with it remains invalid.

For text, PDF and structured EPUB reads, repeat the byte limit actually
applied after cursor inheritance or override. If the cursor carries a
limit, the selection also spells out the manifest mode, including `all`.
This ensures that reading with an inherited limit and explicitly replaying
that limit produce the same selection. A fresh default read and an explicit
`units: "all"` without other options remain equivalent.

Mint a portable `nemaloevidence3:` token for a selection with a compact
manifest mode, cross-unit reading, a break-aware ending or a cursor that
supplies a byte limit. Ordinary selections retain `nemaloevidence2:`.
The token fields and 2048-byte cap are unchanged. The prefix must match
`schema_version`. Version 3 uses the portable result projection from
[0131](0131-portable-evidence-and-stale-bindings.md) and hashes the canonical
object containing `version` equal to 3, `result` and the effective
`selection`. A different bound still fails when the returned text fits
either limit. Only the supplied token version's comparison can succeed.

For existing v1 and v2 tokens, callers must repeat the original request,
including which byte limit they omitted. Compare the original result and
the legacy selection projection, which used the pre-inheritance bound and
omitted all three added fields. Keep v1 bound to its original library path.
A successful replay issues a current reference. Older executables cannot
verify v3 tokens. No token selects paths, grants access or enables a decoder.
The default units mode, content cursors, journal data and ordinary
non-evidence reads are unchanged.

## Verification

[Replay tests](../../internal/app/evidence_selection_test.go) reconstruct a
fresh request from the serialized selection, check cross-unit and inherited
options, and reject mismatched bounds without returning content. The same
tests check legacy projections and batch metadata checks. A batch check
does not reopen or verify stored book bytes.
