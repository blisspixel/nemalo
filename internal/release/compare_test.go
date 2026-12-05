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
