# 0113: one OAPEN file through the MCP acquisition job

Status: accepted with this implementation, 2026-12-02. Amends the MCP
exclusion in [decision 0109](0109-oapen-library-handle.md). Gutenberg,
arXiv, and PMC stay out of MCP. OAPEN search stays unimplemented.

## Decision

`acquisition_start` accepts one `oapen:20.500.12657/N` and one file name
when the server has write, network, and a jobs store. The work is the
existing durable acquisition job and the existing OAPEN adapter. It
downloads one ORIGINAL bitstream that a fresh evaluation lists. A
recording, a resume, a DOAB handle, an arbitrary URL, and any other
source ID are refused before a transfer. Completion still does not
import. Import stays the separate preview and apply.

`nemalo_capabilities` includes `providers`, with `schema_version` 1.
Each operation is
`enabled`, `implemented`, or `unavailable`. `enabled` means this server
will run it. `implemented` means Nemalo has it and this server's
permissions leave it off. `unavailable` means this server does not offer
it. The report is built from the same table as the acquisition gate. A
state is not permission to download, import, or treat a file as safe.

Gutenberg, arXiv, and PMC evaluation and acquisition stay `unavailable`
with reason `not_in_mcp`. OAPEN search stays `unavailable` with reason
`no_search`. An OAPEN file acquisition is `enabled` only with write,
network, and a jobs store. Otherwise it is `implemented`, and the reason
names the first missing gate: `network_off`, `write_off`, or `jobs_off`.

## Validation

Offline fixtures cover one selected ORIGINAL file, then a separate MCP
preview and apply that leaves the intake bytes in place. A second start
into that folder does not download again. Missing, duplicate, incomplete,
withheld, and non-ORIGINAL selections, and a quota error, download
nothing. A checksum mismatch downloads once and does not succeed. A
detection is quarantined and the packet content file is removed. Cancelling
the job during the transfer records cancelled after one download attempt.
A read-only, network-only, or write-only server does not register
`acquisition_start`. The new fields are additions in the versioned field
contract.
