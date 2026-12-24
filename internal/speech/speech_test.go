package speech

import (
	"context"
	"errors"
	"slices"
	"strings"
	"testing"
)

func fakeLookup(found map[string]string) func(string) (string, error) {
	return func(name string) (string, error) {
		if p, ok := found[name]; ok {
			return p, nil
		}
		return "", errors.New("not found")
	}
}

func TestDetectAcrossPlatforms(t *testing.T) {
	st := Detect("darwin", fakeLookup(map[string]string{"say": "/usr/bin/say"}))
	if !st.Available || st.Engine != "say" || st.Path != "/usr/bin/say" || !strings.Contains(st.Detail, "synthesized speech") {
		t.Fatalf("darwin detect = %+v", st)
	}
	if st := Detect("darwin", fakeLookup(nil)); st.Available {
		t.Fatalf("missing darwin say reported available: %+v", st)
	}

	st = Detect("windows", fakeLookup(map[string]string{"powershell.exe": `C:\Windows\System32\WindowsPowerShell\v1.0\powershell.exe`}))
	if !st.Available || st.Engine != "windows-sapi" {
		t.Fatalf("windows detect = %+v", st)
	}
	if st := Detect("windows", fakeLookup(nil)); st.Available {
		t.Fatalf("missing windows speech reported available: %+v", st)
	}

	st = Detect("linux", fakeLookup(map[string]string{"spd-say": "/usr/bin/spd-say", "espeak-ng": "/usr/bin/espeak-ng"}))
	if !st.Available || st.Engine != "spd-say" {
		t.Fatalf("linux prefers spd-say: %+v", st)
	}
	st = Detect("linux", fakeLookup(map[string]string{"espeak-ng": "/usr/bin/espeak-ng"}))
	if !st.Available || st.Engine != "espeak-ng" {
		t.Fatalf("linux falls back to espeak-ng: %+v", st)
	}
	if st := Detect("linux", fakeLookup(nil)); st.Available || !strings.Contains(st.Detail, "spd-say") {
		t.Fatalf("missing linux speech = %+v", st)
	}
}

func TestSanitizeTextAndInjectionIsolation(t *testing.T) {
	raw := "  Hello\x00\x07\u0085\u202e\u2066\u200e\u200f\u061c\ufeff\u2028\u2029\n\tworld $(rm -rf /) `whoami` \"quoted\"  "
	got := SanitizeText(raw)
	if got != `Hello world $(rm -rf /) `+"`whoami`"+` "quoted"` {
		t.Fatalf("SanitizeText = %q", got)
	}

	// Engine inline command sequences ("[[" for say/espeak-ng, leading "!-!" for spd-say -e).
	if s := SanitizeText("[[slnc 60000]] and [[[1]]]"); strings.Contains(s, "[[") {
		t.Fatalf("SanitizeText retained [[ inline command sequence: %q", s)
	}
	if s := SanitizeText("!\x00-\u202e!SET SELF RATE 100"); strings.HasPrefix(s, "!-!") {
		t.Fatalf("SanitizeText retained !-! SSIP prefix: %q", s)
	}
	if s := SanitizeText("!-!QUIT"); strings.HasPrefix(s, "!-!") {
		t.Fatalf("SanitizeText retained !-! SSIP prefix: %q", s)
	}

	huge := strings.Repeat("é", MaxUtteranceBytes)
	bounded := SanitizeText(huge)
	if len(bounded) > MaxUtteranceBytes {
		t.Fatalf("bounded length %d > %d", len(bounded), MaxUtteranceBytes)
	}
	if !strings.HasPrefix(huge, bounded) {
		t.Fatal("SanitizeText corrupted UTF-8 boundary")
	}

	for _, tc := range []struct {
		goos      string
		bin       string
		path      string
		rate      int
		wantFlags []string
		wantTrail string
	}{
		{"darwin", "say", "/usr/bin/say", 300, []string{"-r", "300", "-f", "-"}, ""},
		{"linux", "spd-say", "/usr/bin/spd-say", 290, []string{"-w", "-e", "-r", "50"}, ""},
		{"linux", "espeak-ng", "/usr/bin/espeak-ng", 900, []string{"-s", "450", "--stdin"}, "\n"},
		{"linux", "espeak", "/usr/bin/espeak", 250, []string{"-s", "250", "--stdin"}, "\n"},
		{"windows", "powershell.exe", `C:\powershell.exe`, 250, []string{"-NoProfile", "-NonInteractive", "-Command"}, ""},
	} {
		var gotExe string
		var gotArgs []string
		var gotStdin string
		d := &Driver{
			GOOS:   tc.goos,
			Lookup: fakeLookup(map[string]string{tc.bin: tc.path}),
			Run: func(_ context.Context, exe string, args []string, stdin string) error {
				gotExe, gotArgs, gotStdin = exe, args, stdin
				return nil
			},
		}
		payload := "Chapter 1; $(calc.exe) -v badflag café"
		if err := d.Speak(context.Background(), Request{Text: payload, Rate: tc.rate}); err != nil {
			t.Fatalf("%s Speak error: %v", tc.goos, err)
		}
		if gotExe != tc.path || gotStdin != payload+tc.wantTrail {
			t.Fatalf("%s/%s exe=%q stdin=%q, want %q", tc.goos, tc.bin, gotExe, gotStdin, payload+tc.wantTrail)
		}
		if len(gotArgs) < len(tc.wantFlags) || !slices.Equal(gotArgs[:len(tc.wantFlags)], tc.wantFlags) {
			t.Fatalf("%s args = %q, want prefix %q", tc.goos, gotArgs, tc.wantFlags)
		}
		for _, a := range gotArgs {
			if strings.Contains(a, "calc.exe") || strings.Contains(a, "badflag") {
				t.Fatalf("%s leaked untrusted text into argv: %q", tc.goos, a)
			}
		}
	}
}

func TestSpeakEdgeCasesAndCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	d := &Driver{GOOS: "linux", Lookup: fakeLookup(map[string]string{"spd-say": "/usr/bin/spd-say"})}
	if err := d.Speak(ctx, Request{Text: "hello"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("cancelled Speak = %v, want context.Canceled", err)
	}

	// When spd-say is canceled mid-speech, Driver must issue a bounded -S stop.
	var calls [][]string
	midCtx, midCancel := context.WithCancel(context.Background())
	spd := &Driver{
		GOOS:   "linux",
		Lookup: fakeLookup(map[string]string{"spd-say": "/usr/bin/spd-say"}),
		Run: func(_ context.Context, _ string, args []string, _ string) error {
			calls = append(calls, slices.Clone(args))
			if len(calls) == 1 {
				midCancel()
				return context.Canceled
			}
			return nil
		},
	}
	if err := spd.Speak(midCtx, Request{Text: "interrupt me"}); !errors.Is(err, context.Canceled) {
		t.Fatalf("mid-cancel spd-say = %v, want context.Canceled", err)
	}
	if len(calls) != 2 || !slices.Equal(calls[1], []string{"-S"}) {
		t.Fatalf("expected follow-up spd-say -S stop on cancel, got calls=%q", calls)
	}

	called := false
	d.Run = func(context.Context, string, []string, string) error {
		called = true
		return nil
	}
	if err := d.Speak(context.Background(), Request{Text: " \x00\x07 "}); err != nil || called {
		t.Fatalf("empty sanitized text should no-op: err=%v called=%t", err, called)
	}

	missing := &Driver{GOOS: "linux", Lookup: fakeLookup(nil)}
	if err := missing.Speak(context.Background(), Request{Text: "hello"}); err == nil {
		t.Fatal("missing engine must fail explicitly")
	}
	if _, err := commandArgs("unknown", 250); err == nil {
		t.Fatal("unknown engine must fail")
	}
	if New() == nil {
		t.Fatal("New() returned nil")
	}
}
