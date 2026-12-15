package theme

import "testing"

func TestNormalizeAndNext(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want Mode
		ok   bool
	}{
		{"", ModeSystem, true},
		{"system", ModeSystem, true},
		{"  LIGHT ", ModeLight, true},
		{"Dark", ModeDark, true},
		{"sepia", "", false},
		{"auto", "", false},
	} {
		got, err := Normalize(tc.in)
		if tc.ok && (err != nil || got != tc.want) {
			t.Fatalf("Normalize(%q) = %q, %v; want %q, nil", tc.in, got, err, tc.want)
		}
		if !tc.ok && err == nil {
			t.Fatalf("Normalize(%q) succeeded with %q; want error", tc.in, got)
		}
	}

	if Next("") != ModeLight || Next(ModeSystem) != ModeLight || Next(ModeLight) != ModeDark || Next(ModeDark) != ModeSystem || Next(Mode("other")) != ModeSystem {
		t.Fatal("Next cycle mismatch")
	}

	if _, ok := ForMode(ModeSystem); ok {
		t.Fatal("ModeSystem must not force an explicit palette")
	}
	if p, ok := ForMode(ModeLight); !ok || p != Light() {
		t.Fatalf("ForMode(light) = %+v, %t", p, ok)
	}
	if p, ok := ForMode(ModeDark); !ok || p != Dark() {
		t.Fatalf("ForMode(dark) = %+v, %t", p, ok)
	}
	spec := DefaultSpec()
	if spec.DefaultMode != ModeSystem || spec.Light != Light() || spec.Dark != Dark() {
		t.Fatalf("unexpected spec: %+v", spec)
	}
}

func TestPalettesMeetWCAGContrast(t *testing.T) {
	for _, p := range []Palette{Light(), Dark()} {
		inkRatio, err := ContrastRatio(p.Ink, p.Surface)
		if err != nil {
			t.Fatalf("%s ink contrast error: %v", p.Name, err)
		}
		if inkRatio < 7.0 {
			t.Fatalf("%s ink on surface contrast %.2f < 7.0 (WCAG AAA)", p.Name, inkRatio)
		}
		for _, fg := range []struct {
			role, color string
			minRatio    float64
		}{
			{"muted", p.Muted, 4.5},
			{"accent", p.Accent, 4.5},
			{"success", p.Success, 4.5},
			{"warning", p.Warning, 4.5},
			{"danger", p.Danger, 4.5},
			{"network", p.Network, 4.5},
			{"reader_accent", p.ReaderAccent, 4.5},
		} {
			r, err := ContrastRatio(fg.color, p.Surface)
			if err != nil {
				t.Fatalf("%s %s contrast error: %v", p.Name, fg.role, err)
			}
			if r < fg.minRatio {
				t.Errorf("%s %s (%s) on surface (%s) contrast %.2f < %.1f", p.Name, fg.role, fg.color, p.Surface, r, fg.minRatio)
			}
		}
		for _, pair := range []struct {
			name, fg, bg string
			minRatio     float64
		}{
			{"ink_on_highlight", p.Ink, p.HighlightBg, 7.0},
			{"reader_accent_on_highlight", p.ReaderAccent, p.HighlightBg, 4.5},
			{"ink_on_surface_alt", p.Ink, p.SurfaceAlt, 7.0},
		} {
			r, err := ContrastRatio(pair.fg, pair.bg)
			if err != nil {
				t.Fatalf("%s %s error: %v", p.Name, pair.name, err)
			}
			if r < pair.minRatio {
				t.Errorf("%s %s (%s on %s) contrast %.2f < %.1f", p.Name, pair.name, pair.fg, pair.bg, r, pair.minRatio)
			}
		}
	}

	// Verify extreme and error cases of ContrastRatio.
	bw, err := ContrastRatio("#000000", "#FFFFFF")
	if err != nil || bw < 20.9 || bw > 21.1 {
		t.Fatalf("black/white contrast = %.2f, %v; want ~21.0", bw, err)
	}
	for _, bad := range []string{"", "#fff", "123456", "#GGGGGG", "#00GG00", "#0000GG"} {
		if _, err := ContrastRatio(bad, "#FFFFFF"); err == nil {
			t.Errorf("ContrastRatio(%q, #FFFFFF) succeeded; want error", bad)
		}
		if _, err := ContrastRatio("#FFFFFF", bad); err == nil {
			t.Errorf("ContrastRatio(#FFFFFF, %q) succeeded; want error", bad)
		}
	}
}
