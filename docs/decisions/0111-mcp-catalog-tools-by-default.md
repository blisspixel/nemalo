# 0111: MCP catalog tools on by default

Status: accepted with this implementation, 2026-12-02. Supersedes the default
in [decision 0014](0014-read-only-mcp-server.md) and the plugin default in
[decision 0019](0019-agent-plugin-packages.md). Writes stay behind
`--allow-write`. Gutenberg and arXiv stay out of MCP. Amendment, 2026-12-02:
one OAPEN ORIGINAL file can be acquired through `acquisition_start` when
write, network, and a jobs store are all on
([decision 0113](0113-mcp-oapen-file.md)). OAPEN search stays unimplemented.

## Decision

`nemalo mcp serve` registers `catalog_search` and `catalog_evaluate` unless
the operator turns them off. Two ways do that, and the flag wins:

- `--no-network` forces the catalog tools off.
- config.json `"network": false` turns them off when the flag is absent.
- `--allow-network` forces them on, including over config false.
- Passing both flags is a usage error.

`network` is an optional boolean in config schema 1. Absent means on. An
older Nemalo refuses a config file that contains the field, which is the
existing unknown-field rule. A zero `mcpserver.Options` value stays offline,
so tests and other callers that omit `Network` make no provider call.

A server with no scope still refuses to start when catalog tools are off.
With them on, it can search and evaluate without a library folder. Library
paths still have to resolve inside a scope. `acquisition_start` is registered
only when write jobs and network are both on. `--no-network` removes it.
`nemalo_capabilities` field `network` reports the choice.

The Agent Plugins package still runs `nemalo mcp serve` with no `--scope`.
That server now starts and can search. `--no-network` with no scope still
refuses.

## Validation

Offline tool lists contain neither catalog tool, and the provider is not
called. A write server with a jobs store and network off has
`library_rescan_start` and does not have `acquisition_start`. CLI tests cover
config false, `--no-network`, `--allow-network` overriding config false, and
the refusal to pass both flags. The default stdio server lists both catalog
tools. The optional field is recorded on `config.Config` and on
`app.Doctor` configuration in the versioned field contract. It is omitted
from JSON when absent.
