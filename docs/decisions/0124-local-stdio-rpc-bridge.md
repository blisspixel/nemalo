# 0124: Local stdio JSON-RPC bridge for native desktop shells

- Date: 2026-12-15
- Status: Accepted

## Context

Nemalo is expanding to genuine native desktop shells on Windows (WinUI 3),
macOS (SwiftUI/AppKit), and Linux (GTK4/libadwaita) without web wrappers and
without duplicating library, intake, assessment, citation, or reader policy.
Those shells need a stable, low-latency local interface to the `CGO_ENABLED=0`
Go core without opening localhost TCP ports or introducing CGO coupling.

## Decision

1. **Newline-delimited JSON-RPC 2.0 over stdio (`internal/rpc`, `nemalo rpc`)**:
   - Add `nemalo rpc [--transport stdio] [--allow-network | --no-network]`
     serving protocol `nemalo-rpc/1` (version 1) over stdin and stdout only.
   - Open zero listening sockets, keep the Go binary `CGO_ENABLED=0`, bound
     request frames to 2 MiB (`MaxRequestBytes`), reject unknown parameter
     fields, and exit cleanly on stdin EOF.
   - Respect explicit network policy (`--no-network`, `--allow-network`, or
     `config.json` `"network"`), refusing online discovery/evaluation/acquisition
     with JSON-RPC code `-32003` when network access is disabled while keeping
     local Gutenberg catalog search and all local library operations available.

2. **Single policy and pacing engine**:
   - Route every library, discovery, acquisition, job, collection, content,
     cover, bookmark, and offline speech call directly through `internal/app`.
   - Expose `theme.spec` (serving `internal/theme.DefaultSpec()`) and
     `reader.load` (returning exact source coordinates alongside `reader.Focus`
     ORP splits, `reader.Dwell` timings, and `reader.Doc.Utterances` segments)
     so native desktop shells share identical selective-color palettes, speed
     pacing, and gap-announcing Read Aloud utterances with the TUI.

3. **Native executable verification (`nativecheck --rpc`)**:
   - Exercise `nemalo rpc --transport stdio --no-network` against the real
     `CGO_ENABLED=0` binary across all six native CI architectures.

## Consequences

- Native desktop shells remain thin OS-native presentation layers with crash
  isolation over stdin/stdout pipes.
- No existing persisted format or `internal/contract` schema changes.
