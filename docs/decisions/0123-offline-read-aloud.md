# 0123: Offline read aloud over shared utterance boundaries

- Date: 2026-12-14
- Status: Accepted

## Context

Readers benefit from hands-free and read-along speech without uploading book
text to remote services or introducing third-party audio dependencies. Nemalo
must also keep synthesized speech visually distinct from human audiobook
narrations, announce omitted content explicitly, never execute or shell-expand
untrusted book text, and never record reading or listening history.

## Decision

1. **Shared utterance segmentation (`internal/reader/speech.go`)**:
   - Segment delivered `reader.Doc` items into deterministic `Utterance` values
     bound to exact source item indices and `reader.Position` coordinates.
   - Align word utterances to the same sentence and block boundaries used by
     paced reading, emit headings distinctly, and announce extraction gaps
     explicitly (`Omitted content: ...`) rather than skipping them silently.

2. **Offline OS-native speech adapter (`internal/speech`)**:
   - Detect host offline speech tools without executing them (`say` on macOS,
     built-in Windows `System.Speech` via PowerShell on Windows, `spd-say` with
     `espeak-ng`/`espeak` fallback on Linux).
   - Expose availability in `nemalo doctor` as an optional `speech` capability.
   - Sanitize control characters, cap single utterances at 4096 UTF-8 bytes,
     and pass untrusted book text strictly via standard input (`stdin`) to fixed
     argument arrays so book text is never interpolated into shells, scripts,
     or command flags.
   - Inject `app.Service.Speaker` in unit tests so offline test suites never
     invoke host audio/speech tools.

3. **Explicit reader and CLI controls (`internal/tui`, `internal/cli`)**:
   - Add Read Aloud mode (`a` in the Read step and reader, and
     `nemalo read --speak`, mutually exclusive with `--speed` and `--guided`).
   - Always open paused, label output explicitly as `read aloud (synthesized)`,
     highlight the active utterance on the full rendered page, advance and
     follow pages automatically while speaking, cancel in-flight speech
     immediately on pause/navigation/help/overlays/close, reject late completion
     messages by generation counter, and record no playback history.

## Consequences

- Zero new Go dependencies and zero network calls.
- The same `reader.Utterance` boundaries can drive native desktop speech APIs
  (`Windows.Media.SpeechSynthesis`, `AVSpeechSynthesizer`, `speech-dispatcher`)
  over the planned stdio JSON-RPC bridge.
