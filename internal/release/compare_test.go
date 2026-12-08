package release

import "testing"

func TestCompareFollowsTheInstallerRules(t *testing.T) {
	newer := [][2]string{
		{"0.1.0-alpha.10", "0.1.0-alpha.9"},
		{"0.1.0-alpha.31", "0.1.0-alpha.30"},
		{"v0.1.0-alpha.2", "0.1.0-alpha.1"},
		{"1.0.0", "1.0.0-alpha.1"},
		{"0.2.0", "0.1.9"},
		{"0.1.0-beta", "0.1.0-alpha"},
		{"0.1.0-alpha.1", "0.1.0-alpha"},
		{"0.1.0-rc.1", "0.1.0-alpha.99"},
		{"0.1.0-alpha", "0.1.0-1"},
	}
	for _, pair := range newer {
		got, err := Compare(pair[0], pair[1])
		if err != nil || got <= 0 {
			t.Fatalf("%s vs %s: %d %v", pair[0], pair[1], got, err)
		}
		back, err := Compare(pair[1], pair[0])
		if err != nil || back >= 0 {
			t.Fatalf("reverse %s vs %s: %d %v", pair[1], pair[0], back, err)
		}
	}
	if got, err := Compare("v0.1.0-alpha.31", "0.1.0-alpha.31"); err != nil || got != 0 {
		t.Fatal(got, err)
	}
	if _, err := Compare("latest", "0.1.0"); err == nil {
		t.Fatal("accepted a word")
	}
}

func TestCompareStrictSemVerChainAndRejectsMalformedTags(t *testing.T) {
	// SemVer 2.0.0 section 11 precedence chain.
	chain := []string{
		"1.0.0-alpha",
		"1.0.0-alpha.1",
		"1.0.0-alpha.beta",
		"1.0.0-beta",
		"1.0.0-beta.2",
		"1.0.0-beta.11",
		"1.0.0-rc.1",
		"1.0.0",
	}
	for i := 0; i < len(chain); i++ {
		for j := i + 1; j < len(chain); j++ {
			got, err := Compare(chain[j], chain[i])
			if err != nil || got <= 0 {
				t.Fatalf("Compare(%q, %q) = %d, %v; want > 0", chain[j], chain[i], got, err)
			}
			rev, err := Compare(chain[i], chain[j])
			if err != nil || rev >= 0 {
				t.Fatalf("Compare(%q, %q) = %d, %v; want < 0", chain[i], chain[j], rev, err)
			}
		}
	}
	invalid := []string{
		"01.0.0",
		"1.01.0",
		"1.0.01",
		"1.0.0-01",
		"1.0.0-alpha.01",
		"1.0.0-alpha.",
		"1.0.0-alpha..1",
		"1.0.0-.alpha",
		"1.0.0-",
		"1.0",
		"v",
	}
	for _, bad := range invalid {
		if _, err := Compare(bad, "1.0.0"); err == nil {
			t.Errorf("Compare accepted invalid tag %q", bad)
		}
		if _, err := Compare("1.0.0", bad); err == nil {
			t.Errorf("Compare accepted invalid tag %q as second arg", bad)
		}
	}
	// SemVer 2.0.0 permits hyphens inside prerelease identifiers (1.0.0-alpha-1, 1.0.0-0-1).
	for _, valid := range []string{"1.0.0-alpha-1", "1.0.0-0-1", "v1.2.3-rc-1.2-a"} {
		if !Valid(valid) {
			t.Errorf("Valid rejected SemVer hyphenated prerelease %q", valid)
		}
		if c, err := Compare("2.0.0", valid); err != nil || c <= 0 {
			t.Errorf("Compare(2.0.0, %q) = %d, %v", valid, c, err)
		}
	}
}
