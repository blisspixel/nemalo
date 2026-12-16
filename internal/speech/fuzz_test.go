package speech

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func FuzzSanitizeText(f *testing.F) {
	f.Add("Hello world.")
	f.Add("  Hello\x00\x07\x7f\u0085\u202e\u2066\u200e\u2028\u2029\ufeff\n\tworld  ")
	f.Add("Chapter 1; $(rm -rf /) `whoami`")
	f.Add("[[slnc 60000]] [[[phon]]]")
	f.Add("!-!SET SELF RATE 100")
	f.Add(string([]byte{0xff, 0xfe, 'a', 0x00, 'b'}))

	f.Fuzz(func(t *testing.T, raw string) {
		got := SanitizeText(raw)
		if len(got) > MaxUtteranceBytes {
			t.Fatalf("SanitizeText length %d exceeds MaxUtteranceBytes %d", len(got), MaxUtteranceBytes)
		}
		if !utf8.ValidString(got) {
			t.Fatalf("SanitizeText returned invalid UTF-8: %q", got)
		}
		if strings.Contains(got, "[[") {
			t.Fatalf("SanitizeText retained [[ inline command sequence in %q", got)
		}
		if strings.HasPrefix(got, "!-!") {
			t.Fatalf("SanitizeText retained !-! SSIP prefix in %q", got)
		}
		for _, r := range got {
			if r == 0 || r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) ||
				r == '\u200e' || r == '\u200f' || r == '\u061c' || r == '\ufeff' ||
				r == '\u2028' || r == '\u2029' ||
				(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
				t.Fatalf("SanitizeText retained forbidden control rune %U in %q", r, got)
			}
		}
	})
}
