package release

import "testing"

func TestWave55ParseUnixOverflow(t *testing.T) {
	if _, err := parseUnix("99999999999999999999999999999999"); err == nil {
		t.Fatal("expected overflow error from parseUnix")
	}
	got, err := parseUnix("1735000000")
	if err != nil || got != 1735000000 {
		t.Fatalf("got (%d, %v), want (1735000000, nil)", got, err)
	}
}
