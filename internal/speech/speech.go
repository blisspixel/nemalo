// Package speech provides bounded, offline, OS-native synthesized speech for
// explicit Read Aloud sessions. Untrusted book text is always sanitized and
// delivered via standard input rather than shell or command-line interpolation.
package speech

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// MaxUtteranceBytes bounds a single spoken utterance so speech engines never
// receive unbounded input.
const MaxUtteranceBytes = 4096

// Status describes whether an offline speech engine is detected on this host.
type Status struct {
	Available bool   `json:"available"`
	Engine    string `json:"engine,omitempty"`
	Path      string `json:"path,omitempty"`
	Detail    string `json:"detail"`
}

// Request asks a Speaker to speak one sanitized plain-text utterance offline.
type Request struct {
	Text string
	Rate int // nominal words per minute (100-1000; 0 uses 250)
}

// Speaker abstracts offline synthesized speech for production and offline tests.
type Speaker interface {
	Status() Status
	Speak(ctx context.Context, req Request) error
}

// Runner executes one speech subprocess with plain text fed on stdin.
type Runner func(ctx context.Context, exe string, args []string, stdin string) error

// Driver runs the detected OS-native offline speech engine.
type Driver struct {
	GOOS   string
	Lookup func(string) (string, error)
	Run    Runner
}

// New returns the host operating system's offline speech driver.
func New() *Driver {
	return &Driver{
		GOOS:   runtime.GOOS,
		Lookup: exec.LookPath,
		Run:    runCommand,
	}
}

// Detect inspects PATH for an installed offline speech engine without running
// any binary or making network calls.
func Detect(goos string, lookup func(string) (string, error)) Status {
	if lookup == nil {
		lookup = exec.LookPath
	}
	switch goos {
	case "darwin":
		if p, err := lookup("say"); err == nil {
			return Status{Available: true, Engine: "say", Path: p, Detail: "macOS offline speech (say) available; synthesized speech, not human narration."}
		}
		return Status{Available: false, Detail: "macOS speech binary (say) was not found on PATH."}
	case "windows":
		for _, name := range []string{"powershell.exe", "powershell"} {
			if p, err := lookup(name); err == nil {
				return Status{Available: true, Engine: "windows-sapi", Path: p, Detail: "Windows offline System.Speech available; synthesized speech, not human narration."}
			}
		}
		return Status{Available: false, Detail: "Windows PowerShell for built-in System.Speech was not found on PATH."}
	default:
		if p, err := lookup("spd-say"); err == nil {
			return Status{Available: true, Engine: "spd-say", Path: p, Detail: "Linux speech-dispatcher (spd-say) available; synthesized speech, not human narration."}
		}
		for _, name := range []string{"espeak-ng", "espeak"} {
			if p, err := lookup(name); err == nil {
				return Status{Available: true, Engine: name, Path: p, Detail: "Offline speech (" + name + ") available; synthesized speech, not human narration."}
			}
		}
		return Status{Available: false, Detail: "No offline speech engine found (install speech-dispatcher for spd-say, or espeak-ng)."}
	}
}

// Status reports offline speech availability without executing a speech engine.
func (d *Driver) Status() Status {
	if d == nil {
		return Detect(runtime.GOOS, exec.LookPath)
	}
	goos := d.GOOS
	if goos == "" {
		goos = runtime.GOOS
	}
	return Detect(goos, d.Lookup)
}

// Speak synthesizes req.Text offline using the detected host speech engine.
// Untrusted text is sanitized and delivered strictly through stdin.
func (d *Driver) Speak(ctx context.Context, req Request) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	text := SanitizeText(req.Text)
	if text == "" {
		return nil
	}
	st := d.Status()
	if !st.Available {
		return errors.New(st.Detail)
	}
	args, err := commandArgs(st.Engine, req.Rate)
	if err != nil {
		return err
	}
	runner := runCommand
	if d != nil && d.Run != nil {
		runner = d.Run
	}
	stdin := text
	if st.Engine == "espeak-ng" || st.Engine == "espeak" {
		// espeak-ng --stdin drops the final byte when input lacks a trailing newline.
		stdin = text + "\n"
	}
	if err := runner(ctx, st.Path, args, stdin); err != nil {
		// spd-say -w delegates playback to the speech-dispatcher daemon; killing
		// the client alone leaves the daemon speaking, so issue a bounded stop.
		if st.Engine == "spd-say" && ctx.Err() != nil {
			stopCtx, cancel := context.WithTimeout(context.Background(), 500*time.Millisecond)
			defer cancel()
			_ = runner(stopCtx, st.Path, []string{"-S"}, "")
		}
		return err
	}
	return nil
}

// SanitizeText strips control and directional formatting characters, collapses
// whitespace, neutralizes inline speech-engine command sequences ("[[" for
// say/espeak-ng and leading "!-!" for spd-say -e), and bounds plain text to
// MaxUtteranceBytes on a valid UTF-8 rune boundary.
func SanitizeText(raw string) string {
	var b strings.Builder
	space := false
	lastByte := byte(0)
	for _, r := range raw {
		if r == 0 || (r < 0x20 && r != '\t' && r != '\n' && r != '\r') || r == 0x7f ||
			(r >= 0x80 && r <= 0x9f) ||
			r == '\u200e' || r == '\u200f' || r == '\u061c' || r == '\ufeff' ||
			(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
			continue
		}
		if r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\u2028' || r == '\u2029' {
			if b.Len() > 0 {
				space = true
			}
			continue
		}
		if !space && r == '[' && lastByte == '[' {
			space = true
		}
		if !space && r == '!' && b.Len() == 2 && b.String() == "!-" {
			space = true
		}
		add := utf8.RuneLen(r)
		if space {
			add++
		}
		if b.Len()+add > MaxUtteranceBytes {
			break
		}
		if space {
			b.WriteByte(' ')
			space = false
		}
		b.WriteRune(r)
		if r < utf8.RuneSelf {
			lastByte = byte(r)
		} else {
			lastByte = 0
		}
	}
	return b.String()
}

// commandArgs returns fixed argument arrays for each offline engine. Book text
// is never placed in args; it is always delivered over stdin.
func commandArgs(engine string, rate int) ([]string, error) {
	if rate <= 0 {
		rate = 250
	}
	switch engine {
	case "say":
		return []string{"-r", strconv.Itoa(clamp(rate, 90, 450)), "-f", "-"}, nil
	case "spd-say":
		// spd-say -w waits until speech finishes, -e reads plain text from stdin,
		// and -r expects a relative rate in [-100, 100].
		rel := clamp((rate-180)*100/220, -100, 100)
		return []string{"-w", "-e", "-r", strconv.Itoa(rel)}, nil
	case "espeak-ng", "espeak":
		return []string{"-s", strconv.Itoa(clamp(rate, 80, 450)), "--stdin"}, nil
	case "windows-sapi":
		// System.Speech.Synthesis.SpeechSynthesizer.Speak treats its string
		// strictly as literal text (never SSML). Text is read directly from the
		// raw UTF-8 standard input stream so headless/no-console hosts do not
		// fail on SetConsoleCP ([Console]::InputEncoding).
		sapiRate := clamp((rate-180)/25, -10, 10)
		script := fmt.Sprintf(
			"$sr=New-Object System.IO.StreamReader([Console]::OpenStandardInput(),[System.Text.Encoding]::UTF8); Add-Type -AssemblyName System.Speech; $s=New-Object System.Speech.Synthesis.SpeechSynthesizer; try { $s.Rate=%d; $t=$sr.ReadToEnd(); if ($t.Length -gt 0) { $s.Speak($t) } } finally { $s.Dispose(); $sr.Dispose() }",
			sapiRate,
		)
		return []string{"-NoProfile", "-NonInteractive", "-Command", script}, nil
	default:
		return nil, fmt.Errorf("unsupported speech engine %q", engine)
	}
}

func runCommand(ctx context.Context, exe string, args []string, stdin string) error {
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.WaitDelay = 2 * time.Second
	hideWindow(cmd)
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Stdout = io.Discard
	var stderr strings.Builder
	cmd.Stderr = &limitedWriter{w: &stderr, max: 512}
	if err := cmd.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		detail := strings.TrimSpace(stderr.String())
		if detail != "" {
			return fmt.Errorf("%w: %s", err, detail)
		}
		return err
	}
	return nil
}

type limitedWriter struct {
	w   *strings.Builder
	max int
}

func (l *limitedWriter) Write(p []byte) (int, error) {
	if rem := l.max - l.w.Len(); rem > 0 {
		l.w.Write(p[:min(len(p), rem)])
	}
	return len(p), nil
}

func clamp(v, lo, hi int) int {
	return min(hi, max(lo, v))
}
