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
