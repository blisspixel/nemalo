package launch

import (
	"context"
	"strings"
	"testing"
)

func TestValidateHTTPSURL(t *testing.T) {
	for _, valid := range []string{
		"https://share.libbyapp.com/title/123456",
		"https://catalog.thepalaceproject.org/WA0060",
		"https://www.krl.org/resources/download/",
		"https://library.example.org:8443/catalog?q=books#top",
		"https://[2606:4700:4700::1111]/catalog",
	} {
		if _, err := ValidateHTTPSURL(valid); err != nil {
			t.Fatalf("expected valid URL %q, got %v", valid, err)
		}
	}
	for _, bad := range []string{
		"",
		"http://share.libbyapp.com/title/1",
		"javascript:alert(1)",
		"https:share.libbyapp.com/title/1",
		"file:///etc/passwd",
		"https://user:pass@share.libbyapp.com/title/1",
		"https://localhost/title/1",
		"https://sub.localhost/title/1",
		"https://book.local/item",
		"https://printer.localdomain/item",
		"https://service.internal/item",
		"https://nas.home.arpa/item",
		"https://intranet/book",
		"https://127.0.0.1/title/1",
		"https://192.168.1.5/catalog",
		"https://10.0.0.1/catalog",
		"https://100.64.0.1/cgnat",
		"https://169.254.169.254/latest/meta-data/",
		"https://0.1.2.3/item",
		"https://192.0.2.1/test-net",
		"https://198.18.0.1/bench",
		"https://198.51.100.1/test-net-2",
		"https://203.0.113.1/test-net-3",
		"https://240.0.0.1/future",
		"https://2130706433/",
		"https://0x7f000001/",
		"https://0177.0.0.1/",
		"https://127.1/",
		"https://10.1/",
		"https://0x7f.1/",
		"https://[::1]/title/1",
		"https://[::ffff:127.0.0.1]/",
		"https://[64:ff9b::127.0.0.1]/",
		"https://[fe80::1%25eth0]/",
		"https://[2001:db8::1]/",
		"https://[2001::1]/",
		"https://[2001:2::1]/",
		"https://[2002:7f00:0001::]/",
		"https://[3fff::1]/",
		"https://192.88.99.1/",
		"https://[fc00::1]/",
		"https://example.com:99999/",
		"https://example.com:0/",
		"https://share.libbyapp.com/title/1\nfoo",
		"https://share.libbyapp.com/title/1\u202efoo",
		"https://share.libbyapp.com/title/1 with space",
		"https://share.libbyapp.com/" + strings.Repeat("a", 2040),
	} {
		if _, err := ValidateHTTPSURL(bad); err == nil {
			t.Fatalf("expected URL %q to be rejected", bad)
		}
	}
	if err := URL(context.Background(), "http://example.com"); err == nil {
		t.Fatal("URL accepted http scheme")
	}
	if err := WithURL(context.Background(), "missing-app-binary-test", "http://example.com"); err == nil {
		t.Fatal("WithURL accepted http scheme")
	}
}

func FuzzValidateHTTPSURL(f *testing.F) {
	f.Add("https://share.libbyapp.com/title/123456")
	f.Add("https://127.1/secret")
	f.Add("https://[fe80::1%25eth0]/")
	f.Fuzz(func(t *testing.T, raw string) {
		if len(raw) > 4096 {
			return
		}
		u, err := ValidateHTTPSURL(raw)
		if err != nil {
			return
		}
		if !strings.EqualFold(u.Scheme, "https") || u.User != nil || u.Opaque != "" {
			t.Fatalf("ValidateHTTPSURL accepted unsafe URL %q: %+v", raw, u)
		}
	})
}
