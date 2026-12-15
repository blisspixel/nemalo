package theme

import (
	"math"
	"testing"
)

func FuzzNormalizeAndContrast(f *testing.F) {
	f.Add("system", "#FAF8F4", "#1C1917")
	f.Add("LIGHT", "#16181D", "#FB923C")
	f.Add(" dark ", "#000000", "#FFFFFF")
	f.Add("invalid", "#ZZZZZZ", "short")

	f.Fuzz(func(t *testing.T, modeRaw, hexA, hexB string) {
		m, err := Normalize(modeRaw)
		if err == nil {
			if m != ModeSystem && m != ModeLight && m != ModeDark {
				t.Fatalf("Normalize(%q) = %q, unexpected mode", modeRaw, m)
			}
			next := Next(m)
			if next != ModeSystem && next != ModeLight && next != ModeDark {
				t.Fatalf("Next(%q) = %q, unexpected mode", m, next)
			}
		}

		ratio, err := ContrastRatio(hexA, hexB)
		if err == nil {
			if math.IsNaN(ratio) || math.IsInf(ratio, 0) || ratio < 1.0 || ratio > 21.0001 {
				t.Fatalf("ContrastRatio(%q, %q) = %v out of [1, 21]", hexA, hexB, ratio)
			}
		}
	})
}
