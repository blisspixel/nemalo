# 0112: current runner and module pins

Status: accepted with this implementation, 2026-12-02. Moves the Intel CI
image and the direct `golang.org/x` pins. It does not enable automatic
upgrades. Dependabot was considered and is not used: pins stay explicit.

## Decision

The native and installer matrices use `macos-26-intel` in place of
`macos-15-intel`. `macos-26` and `macos-26-intel` are the GitHub-hosted
labels that replaced the macOS 15 Intel image. Nothing moves between hosted
and self-hosted runners. `actions/setup-go` still reads the Go version from
`go.mod`, which stays `go 1.27.4`.

Direct modules, chosen as the current stable releases on 2026-12-02:

- `golang.org/x/net` v0.63.0, replacing v0.60.0. v0.60.0 and v0.61.0 are
  affected by GO-2026-6860 and GO-2026-6866.
- `golang.org/x/sys` v0.50.0, replacing v0.48.0.
- `golang.org/x/text` v0.44.0, replacing v0.42.0.

Minimum version selection also moved these indirect modules, which the new
direct modules require: `golang.org/x/mod` v0.42.0, `golang.org/x/sync`
v0.25.0, `golang.org/x/tools` v0.52.0, and `golang.org/x/telemetry`
v0.0.0-20261009151841-97e8ea77aa2a. `golang.org/x/oauth2` and
`golang.org/x/vuln` stay at their previous pins.

The historical pin sentences in decisions 0003, 0006, 0037, 0092, and 0099
record what was chosen then. This decision is the current pin.

## Validation

`go run ./cmd/verify` and `go test -race ./...` at this commit. Hosted CI
must pass on `macos-26-intel` before the runner change is treated as
accepted. A local pass is not that evidence.

## Amendment, 2026-12-02: remaining module and tool pins

`go get -u ./...` and `go get -u tool` on this date. Go stays 1.27.4.
That is the newest released toolchain; 1.27.5 is not released.
`actions/checkout` stays v7.0.1. `actions/setup-go` moves to v7.1.0
(`d8cbb8045d7f43706b9177cceb36c1f91a6644d5`). Every module in `go.mod`
is the newest version the packages Nemalo builds can select. A newer
release of a module Nemalo does not import was not added.

Direct modules that moved:

- `charm.land/bubbletea/v2` v2.2.0, from v2.0.10.
- `charm.land/bubbles/v2` v2.2.2, from v2.2.1.
- `charm.land/lipgloss/v2` v2.1.1, from v2.0.5.
- `github.com/charmbracelet/x/ansi` v0.12.0, from v0.11.7.
- `github.com/charmbracelet/x/vt` v0.1.1, from v0.1.0.
- `github.com/modelcontextprotocol/go-sdk` v1.9.0, from v1.8.0. The
  protocol revision stays 2026-07-28. See the amendment on decision 0014.
- `github.com/rivo/uniseg` `v0.4.8-0.20261110175422-3a370411ca06`. Bubbles
  v2.2.2 requires that commit. There is no newer tagged release.

Tools: `honnef.co/go/tools` v0.8.2 and `golang.org/x/vuln` v1.10.0.

Already current and unchanged: `colorprofile` v0.4.3, `conpty` v0.2.0,
`term` v0.2.2, `creack/pty` v1.1.24, `digitorus/pdf` v0.3.0,
`jsonschema-go` v0.4.3, and the `golang.org/x/net`, `sys`, and `text`
pins above. Indirect modules moved only where minimum version selection
required it, including `xo/terminfo` v1.3.1 and `golang.org/x/oauth2`
v0.38.0.

## Amendment, 2026-12-06: replace deprecated `x/vt` with `charm.land/cvt`

`github.com/charmbracelet/x/vt` was deprecated in v0.1.2 in favor of
`charm.land/cvt`. `internal/nativecheck` now imports `charm.land/cvt` v1.0.0
with no behavior change. Go 1.27.4, the GitHub Actions SHAs (`checkout` v7.0.1,
`setup-go` v7.1.0, `attest` v4.2.2, `upload-artifact` v7.0.2), the pinned
verification tools, and all other direct modules were rechecked on 2026-12-06
and remain at their newest stable releases.
