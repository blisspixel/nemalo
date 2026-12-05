# Installation

Nemalo is a local library for books, ebooks, and audiobooks on Linux, macOS,
and Windows. Install a published release below, or build this source. The
[command guide](DEVELOPMENT.md) lists what the current version does.

## Native releases

Linux and macOS:

```sh
curl -fsSL https://raw.githubusercontent.com/blisspixel/nemalo/main/scripts/install.sh | sh
```

Windows PowerShell:

```powershell
irm https://raw.githubusercontent.com/blisspixel/nemalo/main/scripts/install.ps1 | iex
```

The installers fetch the newest published release archive, verify it against the
release `SHA256SUMS`, and install one executable to `~/.local/bin` or
`%LOCALAPPDATA%\Programs\nemalo`. If the releases list omits a higher published
release, they confirm that release from its tag before choosing it. A tag with
no release is ignored. Use `--version` on Linux/macOS or `-Version`
on Windows to pin a release, and `--uninstall` or `-Uninstall` to remove it.
Checksums establish consistency with the published checksum file. For an
archive built by the release workflow,
`gh attestation verify ARCHIVE --repo blisspixel/nemalo` checks that this
repository's workflow built that file. Archives published before that
workflow have no attestation. The installers do not run this check. You can
inspect the scripts before executing them or download the archive and
checksum file from
[GitHub Releases](https://github.com/blisspixel/nemalo/releases).
On a shared network, an unauthenticated lookup can reach GitHub's API rate
limit. Set `GITHUB_TOKEN` to a token that can read this public repository; the
scripts send it only to `api.github.com` and do not put it in a process
argument or print it. A limited lookup names the reset time when GitHub sends
one, and `--version` or `-Version` selects a release without that lookup.
See [the installer decision](decisions/0013-release-installer-scripts.md).

An installed executable can replace itself with `nemalo update`. That command
uses the same release choice and SHA-256 check, then keeps one previous file
beside the executable. `nemalo update --check` only reports whether a newer
release is published and prints its page. `nemalo update --rollback` restores
the previous file and prints the releases index.
The downloaded file is not executed. `GITHUB_TOKEN` is sent only to
`api.github.com`. See [decision 0115](decisions/0115-checksum-checked-self-update.md).

## Build from source

With Go 1.27.4 or a compatible supported toolchain, from the repository root:

```sh
go build -trimpath -o bin/ ./cmd/nemalo
```

The executable is `bin/nemalo` (`bin/nemalo.exe` on Windows). No Python or Node
runtime is needed. Run `nemalo help` for the command overview and `nemalo doctor`
for scanner setup and optional tool availability. Neither installs tools.

## Agent hosts

With `nemalo` on PATH, install the read-only tools in Claude Code:

```text
/plugin marketplace add blisspixel/nemalo
/plugin install nemalo@nemalo
```

See [agent integration](AGENT-INTEGRATION.md#plugin-packages) for MCP configuration,
plugin packages, explicit filesystem scopes and write/network permissions.
