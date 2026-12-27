package launch

import "testing"

func TestWave73ValidateHTTPSURLRejectsRFC3986Delimiters(t *testing.T) {
	for _, bad := range []string{
		`https://share.libbyapp.com/title/1"&calc.exe`,
		`https://share.libbyapp.com/title/1\foo`,
		`https://share.libbyapp.com/title/1<tag>`,
		"https://share.libbyapp.com/title/1`id`",
		`https://share.libbyapp.com/title/{1}`,
		`https://share.libbyapp.com/title/1|2`,
		`https://share.libbyapp.com/title/1^2`,
	} {
		if _, err := ValidateHTTPSURL(bad); err == nil {
			t.Fatalf("expected unencoded delimiter URL %q to be rejected", bad)
		}
	}
	for _, encoded := range []string{
		`https://share.libbyapp.com/title/1%22%26calc.exe`,
		`https://share.libbyapp.com/title/1%5Cfoo?q=%3Ctag%3E%7Cbar`,
	} {
		if _, err := ValidateHTTPSURL(encoded); err != nil {
			t.Fatalf("expected percent-encoded URL %q to be accepted, got %v", encoded, err)
		}
	}
}
