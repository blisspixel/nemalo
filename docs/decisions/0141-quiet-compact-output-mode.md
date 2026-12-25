# 0141: Opt-in quiet compact output mode for scripts and repeated commands

Date: 2026-12-25
Status: Accepted

## Context

Every Nemalo command prints full limitation, rights, and methodology notices by
default so interactive readers see clear safety, copyright, and scope
boundaries. In scripted or agent workflows that acquire, import, inspect, search,
and read many sources in sequence, repeating unchanged standing boilerplate text
on every command makes the core results harder to scan and forces callers to
strip notices manually (issue 168).

## Decision

1. **Preserve full notices by default (`--quiet` / `-q` is opt-in):**
   - Terminal and `--json` outputs continue printing all notices in full unless
     quiet mode is explicitly requested via `--quiet`, `-q`, `NEMALO_QUIET`, or
     `"quiet": true` in `config.json`.
   - Configuration precedence follows Nemalo's standard model:
     `config.json < NEMALO_QUIET < --quiet/-q` (including `--quiet=false` to
     re-enable full notices when config or environment enables quiet mode).

2. **Stateless exact-match standing-notice registry (`internal/present/notices.go`):**
   - Read-only CLI commands remain strictly stateless and write no hidden
     per-session cache files.
   - `internal/present` registers exact verbatim standing boilerplate
     limitations and disclaimers under stable `notice.<domain>.<name>`
     identifiers.
   - **Strict safety preservation:** `CompactTextNotices` only removes exact
     registered boilerplate lines (bare or under `Limitation:`, `Limit:`, or
     `Evidence limit:`), never findings (`Finding:`, `Review:`), warnings
     (`Warning:`), stale bindings (`Stale binding:`), budget errors,
     retractions, errors, or any limitation sentence whose wording differs from
     the registered standing text. When at least one standard notice is omitted,
     it appends one pointer line:
     `Notices: N standard notice(s) omitted (id1, ...); omit --quiet for full text.`

3. **Compact JSON envelope (`Envelope.notice_ids`):**
   - `Envelope` adds an additive optional field `notice_ids`
     (`json:"notice_ids,omitempty"`).
   - Under `--json` with quiet mode active, `CompactJSONLimitations` removes
     exact registered standing strings from `"limitations"` arrays in `data`
     and populates `notice_ids` with sorted deduplicated identifiers, while
     leaving custom/non-standard limitation entries, `findings`, `warnings`,
     `notes`, and error fields untouched.

## Consequences

- Default CLI and JSON behavior is unchanged for interactive users and existing
  scripts.
- Repeated automated workflows can pass `--quiet` / `-q` or set `NEMALO_QUIET=1`
  or `"quiet": true` to replace repetitive standing notices with compact IDs or a
  single-line pointer while still seeing every finding, warning, error, and
  unusual limitation in full.
