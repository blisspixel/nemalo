package speech

import (
	"testing"
	"unicode/utf8"
)

func FuzzSanitizeText(f *testing.F) {
	f.Add("Hello world.")
	f.Add("  Hello\x00\x07\x7f\u0085\u202e\u2066\n\tworld  ")
	f.Add("Chapter 1; $(rm -rf /) `whoami`")
	f.Add(string([]byte{0xff, 0xfe, 'a', 0x00, 'b'}))

	f.Fuzz(func(t *testing.T, raw string) {
		got := SanitizeText(raw)
		if len(got) > MaxUtteranceBytes {
			t.Fatalf("SanitizeText length %d exceeds MaxUtteranceBytes %d", len(got), MaxUtteranceBytes)
		}
		if !utf8.ValidString(got) {
			t.Fatalf("SanitizeText returned invalid UTF-8: %q", got)
		}
		for _, r := range got {
			if r == 0 || r < 0x20 || r == 0x7f || (r >= 0x80 && r <= 0x9f) ||
				(r >= 0x202a && r <= 0x202e) || (r >= 0x2066 && r <= 0x2069) {
				t.Fatalf("SanitizeText retained forbidden control rune %U in %q", r, got)
			}
		}
	})
}
