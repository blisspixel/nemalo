# 0115: checksum-checked self-update

Status: accepted with this implementation, 2026-12-05. Issue 92. This does
not change a persisted library format. The behavior ships in
`0.1.0-alpha.32`.

## Decision

`nemalo version` reports the release embedded in the executable, the source
commit and commit time when the Go toolchain recorded them, the Go version,
and the platform. Text is `nemalo VERSION`, plus a 12-character commit when
one was recorded, then the release page. `version --json` is that identity,
including the page. The command does not use the network. A release tag
links to `https://github.com/blisspixel/nemalo/releases/tag/vVERSION`. An
empty or unsafe version links to the releases index.

`nemalo doctor` stays offline. Its summary and `--json` include the same
release identity. The summary does not print the release page. Tool
availability remains separate from scan evidence.

`nemalo update` is the only self-update. There is no automatic check, no
telemetry, and no MCP tool. The command is explicit consent to use the
network, except `--rollback`, which only renames local files.

Selection matches the installer in decision 0013. The newest non-draft
release is chosen from one page of up to 100. A full page fails closed. A
higher tag is used only when its release endpoint returns that same
non-draft tag. `--version TAG` skips the lookup and may install an older
published release. `--check` only looks up the release: it downloads
nothing and exits 0 whether or not a newer release exists.

The archive is the same asset the installer uses for this OS and
architecture. `SHA256SUMS` must contain exactly one digest for that asset.
The digest is compared before any file is replaced. The archive is opened
with the standard library. The only member kept is a regular file named
exactly `nemalo` or, on Windows, `nemalo.exe`. Links, paths, a second
executable, and an empty executable are refused. The extracted bytes are
not executed.

Replacement stays in the executable's directory. A symlink on `PATH` is
resolved first, so the link keeps pointing at its target. The new file is
written exclusively, mode 0755, and synced. One previous regular file is
kept, named `nemalo.previous` or `nemalo.previous.exe`. `--rollback` swaps
that file back and does not report the restored release, because the file
was not executed. Text and `--json` name the release page. A known release
links to its tag. `--rollback` links to the releases index, because the
restored file was not executed. The process that performed the rename keeps
running the build it started as.

A source build with uncommitted changes is not replaced when its release
equals the published release. `--version TAG` is the explicit replace.
A local release newer than the published release is not downgraded unless
`--version` is set. The message names that published tag.

Downloads use HTTPS only, on `github.com`, `api.github.com`,
`objects.githubusercontent.com`, `release-assets.githubusercontent.com`,
and `github-releases.githubusercontent.com`, with at most five redirects.
`GITHUB_TOKEN` is sent only to `api.github.com` as a bearer header. It is
not printed and not sent on a download. A refused redirect does not include
the redirect URL. HTTP 403 or 429 from the API is the rate limit, with the
reset interval when GitHub sends a future unix time, and is not retried.
Transport failures and HTTP 500, 502, 503, and 504 are retried up to three
times. A refused redirect, a response over its size limit, and cancellation
are not transport failures. Each is returned on the first attempt.

The installed shell scripts are unchanged. They still replace the
executable without keeping a previous file.
