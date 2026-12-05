# 0117: attested release archives

Status: accepted with this implementation, 2026-12-05. Issue 94. This does
not change the installers or the executable.

## Decision

A tag matching `v*` runs `.github/workflows/release.yml`. The same job can
be dispatched on a commit before the tag exists. It runs
`go run ./cmd/package` on the clean checkout, then attests the six archives
and `SHA256SUMS` with `actions/attest` pinned to
`1e69f48acb82d1966a394da916b4c1698aa569d6` (v4.2.2). That action records
SLSA build provenance. The job permissions are `contents: read`,
`id-token: write`, and `attestations: write`. It uploads the package,
including `BUILD.txt`, as a workflow artifact. It does not create or
publish a GitHub release.

Publishing stays a maintainer step after the release checks. Compare the
artifact digests with a local package of the same commit before creating
the release. An immutable release cannot have its assets replaced, so a
mismatch stops the publish. The published bytes are the attested bytes.

`gh attestation verify ARCHIVE --repo blisspixel/nemalo` checks that
record. Archives published before this workflow have no attestation.
Checksums still detect a change in transit. They are not a publisher
identity. The installers and `nemalo update` still check only
`SHA256SUMS`. They do not require an attestation, and they do not execute
the downloaded archive.
