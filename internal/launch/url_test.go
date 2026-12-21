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
	} {
		if _, err := ValidateHTTPSURL(valid); err != nil {
			t.Fatalf("expected valid URL %q, got %v", valid, err)
		}
	}
	for _, bad := range []string{
		"",
		"http://share.libbyapp.com/title/1",
		"javascript:alert(1)",
		"file:///etc/passwd",
		"https://user:pass@share.libbyapp.com/title/1",
		"https://localhost/title/1",
		"https://book.local/item",
		"https://127.0.0.1/title/1",
		"https://192.168.1.5/catalog",
		"https://[::1]/title/1",
		"https://share.libbyapp.com/title/1\nfoo",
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
