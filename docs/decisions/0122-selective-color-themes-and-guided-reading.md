# 0122: Selective-color themes and guided paced reading

- Date: 2026-12-14
- Status: Accepted

## Context

Nemalo serves both as a library manager and as a calm, distraction-free reader
across CLI, TUI, and upcoming native desktop shells. Previously, the terminal
interface exposed only adaptive 16-color ANSI roles, speed reading offered only
one-word RSVP mode with 25-WPM steps and immediate full-speed unpause, and there
was no shared semantic palette contract for explicit light, dark, and system
themes.

## Decision

1. **Shared semantic theme contract (`internal/theme`)**:
   - Define three appearance modes: `system` (default), `light` (warm paper
     surface with deep charcoal ink), and `dark` (matte slate surface with soft
     off-white ink).
   - Keep over 95% of reading surfaces neutral; reserve semantic color for
     focus, status, explicit network actions, and a dedicated reader focal cue
     (`reader_accent` / `highlight_bg`) used only for the RSVP pivot grapheme
     and guided page highlight.
   - Verify WCAG 2.1 contrast mathematically in unit tests: body ink on reading
     surfaces meets AAA (>= 7.0:1) and every semantic role meets AA (>= 4.5:1).
   - Add an optional `theme` field (`""`, `"system"`, `"light"`, or `"dark"`) to
     `config.json` (layered `config.json < NEMALO_THEME < --theme`). Older
     Nemalo executables with `DisallowUnknownFields` continue to refuse files
     containing the new field cleanly.
   - In `system` mode, the TUI preserves its existing 16-color ANSI behavior and
     never queries the terminal background. Explicit `light` and `dark` modes
     apply the shared selective semantic foregrounds on 256-color and truecolor
     terminals while honoring `NO_COLOR`, `TERM=dumb`, and 16-color fallbacks.
     `Ctrl+T` in the TUI and `t` in the reader cycle the session theme without
     mutating `config.json`.

2. **Guided page highlight and calm pacing (`internal/reader`, `internal/tui`, `internal/cli`)**:
   - Add fine 10-WPM rate adjustment (`FineRateStep = 10`, `,` and `.` keys)
     alongside existing 25-WPM steps (`RateStep = 25`), plus a 4-word unpause
     ramp (`RampDwell`, easing from ~71% nominal speed to 100% while leaving
     headings, gaps, and breaks unchanged).
   - Add **Guided Page Highlight** mode (`w` in the Read step and reader, and
     `nemalo read --guided`), which stays on full rendered pages, calmly
     highlights the active word in place (or `[word]` without color), advances
     via `RampDwell`, follows across page boundaries, and switches seamlessly
     between Pages (`p`), Guided (`w`), and RSVP (`s`) at the exact same source
     `reader.Position`.
   - Preserve existing reader invariants: paced modes always start paused,
     closing saves nothing, help/overlays/links pause playback, and rates above
     350 WPM retain the skimming notice.

## Consequences

- `internal/contract/testdata/fields.txt` adds the single optional
  `internal/config.Config theme string ,omitempty` field (decision 0097).
- The shared `internal/theme` specification can be served directly to native
  desktop shells over the planned local stdio JSON-RPC bridge so TUI and native
  desktop apps share one semantic color contract.
