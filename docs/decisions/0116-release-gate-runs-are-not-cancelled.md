# 0116: release-gate runs are not cancelled

Status: accepted with this implementation, 2026-12-05. Issue 93. This does
not change the executable.

## Decision

`ci.yml`, `fuzz.yml`, and `installed-tools.yml` each keep one concurrency
group per ref. One run proceeds, and up to 100 later runs wait. A later
push or dispatch does not cancel the run already started. No workflow sets
`cancel-in-progress`. A cancelled run is not a pass and cannot satisfy the
release check in `docs/RELEASING.md`.

The three workflows only read the repository. They do not publish a
release, so a waiting run does not race a deploy. Runs finish in the order
they started waiting.

## Evidence

On 2026-12-05, five runs on `main` were cancelled after about four minutes
when a newer run joined the same group: installed-tools
[47524045300](https://github.com/blisspixel/nemalo/actions/runs/47524045300)
and fuzz
[47524042350](https://github.com/blisspixel/nemalo/actions/runs/47524042350)
at `bbadbce7`, then CI
[47524362462](https://github.com/blisspixel/nemalo/actions/runs/47524362462),
fuzz
[47524371052](https://github.com/blisspixel/nemalo/actions/runs/47524371052),
and installed-tools
[47524373517](https://github.com/blisspixel/nemalo/actions/runs/47524373517)
at `5ff489f`. Those commits therefore have no completed fuzz or
installed-tools result.
