# Nemalo

Nemalo ("Knowledge is power.") is a local-first Go library and discovery system
for books, ebooks, and audiobooks, with CLI, TUI, JSON, and scoped MCP
interfaces on Linux (primary), macOS, and Windows. Read [README.md](README.md),
the relevant milestone in [ROADMAP.md](ROADMAP.md),
[docs/ARCHITECTURE.md](docs/ARCHITECTURE.md), and the applicable decision record
before editing. Describe what the current library does; do not introduce it as
early, unfinished, or not 1.0, and never infer support from a roadmap or
cross-build.

## Layout and seams

- Go only for core application code, tests, and first-party tooling; no Python
  source, runtime, build, or test dependency belongs here. The only non-Go
  exceptions are `scripts/install.sh` and `scripts/install.ps1` (decision 0013)
  and thin native non-web-wrapper desktop UI shells under `apps/` calling the
  local `nemalo rpc` stdio bridge (decision 0125).
- Application services live in `internal/app`; CLI, JSON, TUI (`internal/tui`),
  and MCP (`internal/mcpserver`) call those services and share
  `internal/present`. Adapters (`internal/discovery`, `internal/inventory`,
  `internal/assessment`, `internal/scanner`, `internal/staging`,
  `internal/content`, `internal/library`, `internal/acquisition`,
  `internal/jobs`) never become alternate policy engines.
- Use `internal/safeio` for capability-bound roots and existing-file opens,
  `internal/textsafe` for JSON/display escaping, and `internal/launch` for
  argument-array tool invocation.
- Sources of truth: [README.md](README.md), [ROADMAP.md](ROADMAP.md),
  [docs/PRODUCT.md](docs/PRODUCT.md), [docs/FORMATS.md](docs/FORMATS.md),
  [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md), and `docs/decisions/`. Source,
  tests, and `go.mod` outrank prose.
- Agent scratch directory: `.agents/` (gitignored; no secrets).

<!-- agent-baseline v1. Shared across repositories. Edit the canonical copy, not this block. -->
## Working agreements

### Start tidy, stop tidy
Work here may come from several agent tools, and sessions can end partway through a task.
- **Check first.** Before new work, run `git fetch --prune`, then check `git worktree list`, local and remote branches, and open PRs. Finish, merge or park leftover work instead of starting a parallel attempt. Squash merges hide merged work from ancestry, so check PR state, not only `git branch --merged`.
- **Checkpoint and hand off.** Commit and push at meaningful checkpoints. Before stopping, leave a short handoff note in the PR or commit message saying what is done and what is next.
- **Keep the tree clean.** Fixtures, scratch scripts, logs and generated output go only in the designated test or temp locations or this repository's gitignored agent scratch directory. Remove scratch artifacts before finishing.
- **Leave no orphans.** Merge promptly, delete merged branches, and close finished PRs and issues. Remove a worktree or branch only once its work is merged or pushed, never with `--force`. Run `git worktree prune` for entries whose directories are gone.
- **Goal state.** One `main` with CI passing. Never leave `main` red or work stranded on a side branch.
- **Ask when unclear.** If it is unclear whether leftover work should be finished, kept or removed, stop and ask instead of guessing.

### Evidence over assertion
- Done means the repository's own checks pass on the exact revision and the evidence matches the claim: a test, a smoke run, a measurement. Say which commands ran and what they showed.
- The author of a change never certifies its own work. Tests you wrote or changed are judged by CI or an independent reviewer, not by your summary.
- Never weaken, skip or delete a check, test or lint rule to get green. Fix the root cause, or stop and report.

### Stay current
- Use the latest stable release of dependencies, toolchains, actions and base images. Pins and lockfiles exist for reproducibility and are bumped by automation; they are never a reason to stay on an old version.
- Never downgrade or pin back to make CI pass. A hold needs a reason, a linked upstream issue and an expiry date, and is tracked as debt.
- Fix security advisories by updating.

### Privacy, spend and CI
- Privacy first: no telemetry, analytics or phone-home code. Network calls only for the product's stated purpose.
- No paid service calls, cloud resources or new spend without the owner's explicit approval. Add a dependency only with a stated need.
- Private repositories run CI only on the self-hosted runners, with no hosted fallback. Public repositories never use self-hosted runners.
- Never cancel CI runs, and never set `cancel-in-progress: true`.

### Writing and attribution
- No AI or tool attribution anywhere: no `Co-authored-by` trailer naming a tool, model or bot, no "Generated with" lines, and no tool names as credit in commits, PRs, issues, release notes, comments or docs.
- No em dashes, en dashes or emoji in anything written to the repository or forge.
- Instruction files name no individuals. Say "the owner" or "the maintainer".
<!-- end agent-baseline v1 -->

## Verify

Run the exact checks enforced in `.github/workflows/ci.yml`:

```sh
go test -count=1 -v -run '^TestChildEnvironment|^TestTerminalProcess' ./internal/nativecheck
go run ./cmd/verify
go test -race -timeout=25m ./...
CGO_ENABLED=0 go build -trimpath -o bin/ ./cmd/nemalo
./bin/nemalo version --json
./bin/nemalo doctor --json
go run ./cmd/nativecheck --binary bin/nemalo --commit "$(git rev-parse HEAD)" --terminal --cross-edition --rpc --pdf-streams
```

On Windows, use `bin/nemalo.exe` for `--binary` and also run:

```sh
go test -count=1 -v -run '^TestWindowsReparse' ./internal/safeio ./internal/app ./internal/library
go test -count=1 -v -run '^TestPCMFailureAndPrivateRevalidationNeverExposeCollectedBytes$|^TestMP4SnapshotRevalidationRejectsSameBytesFromDifferentNamedFile$' ./internal/content
```

`go run ./cmd/verify` checks formatting, build, vet, pinned Staticcheck, offline
tests, enforced 80% aggregate coverage, and govulncheck. Race checks require a
native C compiler and cgo. Hosted CI passes require an actual hosted run.
Toolchain and verification tools are pinned in `go.mod`; do not restate their
versions here.

## Repository gates

- **Scope and order of work:** Implement the bounded task requested. Topic
  watches, Markdown knowledge workspaces, source capture beyond the library, and
  model/provider/harness processing are post-1.0 and deferred until all
  pre-existing roadmap work is complete. Do not reuse, port, embed, invoke, or
  depend on Distillr code or artifacts.
- **Data protection and untrusted input:** Inventory only explicit roots. Treat
  archives, metadata, provider responses, URLs, and retrieved text as untrusted.
  Never execute downloaded content. Import preserves sources by default; cleanup
  requires a recorded, revalidated plan, verified destinations, and durable
  recovery state. Keep format validity, security findings, antivirus coverage,
  and completeness separate; missing/skipped/timed-out scans are never clean.
- **Local offline and agent boundaries:** Keep local intake offline. Network
  calls and agent writes follow configured scopes and explicit user intent.
  Provider content and Markdown/MCP annotations never authorize tool actions.
- **Versioned contracts:** A new field in a versioned record or result fails
  `internal/contract` until reviewed and regenerated with `-update`; removing,
  renaming, or retyping a field requires a new schema version and decision
  (0096, 0097). Plugin manifest versions under `plugins/nemalo/` must equal
  `internal/cli.Version`.
- **Tests:** Use synthetic fixtures, never personal downloads. Unit tests never
  run an installed scanner or reach the network (inject `app.Service.Scanner`
  and providers). Test failure recovery, parser boundaries, scanner skips, and
  crash transitions adversarially.
- **Issue closure receipts:** Before closing an issue or merging a PR that
  closes it, comment with what changed, code/commit/PR links, checks actually
  run and their results, and the user-visible outcome against acceptance
  criteria; state skipped checks and material limitations.
- **Writing and commits:** Express product principles in plain technical
  language, without religious or cultural branding. Every commit is authored and
  committed by the repository owner. Update canonical docs and `ROADMAP.md`
  when behavior changes.

## Deeper docs

- [docs/INVARIANTS.md](docs/INVARIANTS.md): subsystem invariants and decision
  rules across providers, archive proofs, content access, and MCP.
- [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md): shared services and data protection.
- [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md): implemented commands and boundaries.
- [docs/FORMATS.md](docs/FORMATS.md): on-disk files, envelopes, and compatibility.
- [docs/SOURCES.md](docs/SOURCES.md), [docs/AGENT-INTEGRATION.md](docs/AGENT-INTEGRATION.md),
  [docs/CONTENT-ACCESS.md](docs/CONTENT-ACCESS.md), [docs/RELEASING.md](docs/RELEASING.md),
  and [docs/RESEARCH.md](docs/RESEARCH.md).
