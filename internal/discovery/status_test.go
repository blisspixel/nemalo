package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestProviderRefusalNamesTheHostAndRetry(t *testing.T) {
	marker := "SECRET-BODY-MARKER"
	maintenance := "<html>Temporarily Down for Maintenance " + marker + "</html>"
	if got := providerStatus("www.gutenberg.org", http.StatusServiceUnavailable, "21600", strings.NewReader(maintenance)); got == nil || got.Error() != "www.gutenberg.org is unavailable (HTTP 503, maintenance). It asked clients to retry after 6 hours." || strings.Contains(got.Error(), marker) {
		t.Fatal(got)
	}
	if got := providerStatus("library.oapen.org", http.StatusForbidden, "", strings.NewReader("You address is not allowed to access this API.")); got == nil || got.Error() != "library.oapen.org refused this network address (HTTP 403)." || strings.Contains(got.Error(), "not allowed") {
		t.Fatal(got)
	}
	if got := providerStatus("library.oapen.org", http.StatusForbidden, "", strings.NewReader("forbidden")); got == nil || got.Error() != "library.oapen.org refused the request (HTTP 403)." {
		t.Fatal(got)
	}
	late := strings.Repeat("x", statusBodyLimit) + "down for maintenance"
	if got := providerStatus("example.test", http.StatusServiceUnavailable, "", strings.NewReader(late)); got == nil || strings.Contains(got.Error(), "maintenance") {
		t.Fatal(got)
	}
	when := time.Date(2026, 12, 4, 18, 0, 0, 0, time.UTC)
	if got := providerStatus("example.test", http.StatusTooManyRequests, when.Format(http.TimeFormat), nil); got == nil || got.Error() != "example.test asked this client to slow down (HTTP 429). It asked clients to retry after 2026-12-04T18:00:00Z." {
		t.Fatal(got)
	}
	if got := providerStatus("", http.StatusBadGateway, "nonsense", strings.NewReader(marker)); got == nil || got.Error() != "the source returned HTTP 502." || strings.Contains(got.Error(), marker) {
		t.Fatal(got)
	}

	var calls int
	client := &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "www.gutenberg.org" {
			t.Errorf("host %s", r.URL.Host)
		}
		return &http.Response{
			StatusCode: http.StatusServiceUnavailable,
			Header:     http.Header{"Retry-After": {"21600"}},
			Body:       io.NopCloser(strings.NewReader(maintenance)),
			Request:    r,
		}, nil
	})}
	f, err := os.Create(filepath.Join(t.TempDir(), "pg.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	if _, _, _, err := downloadCatalog(ctx, client, "https://www.gutenberg.org/cache/epub/feeds/pg_catalog.csv", filepath.Dir(f.Name()), f); err == nil || err.Error() != "www.gutenberg.org is unavailable (HTTP 503, maintenance). It asked clients to retry after 6 hours. Records and pinned EPUBs are requested from gutenberg.pglaf.org." || calls != 1 {
		t.Fatal(calls, err)
	}

	calls = 0
	p := &metadataClient{client: &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Host != "library.oapen.org" {
			t.Errorf("host %s", r.URL.Host)
		}
		return &http.Response{
			StatusCode: http.StatusForbidden,
			Body:       io.NopCloser(strings.NewReader("You address is not allowed to access this API. " + marker)),
			Request:    r,
		}, nil
	})}}
	var result any
	if err := p.getJSON(context.Background(), "https://library.oapen.org/oai", &result); err == nil || err.Error() != "library.oapen.org refused this network address (HTTP 403)." || strings.Contains(err.Error(), marker) || calls != 1 {
		t.Fatal(calls, err)
	}

	calls = 0
	p = &metadataClient{client: &http.Client{Transport: roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		return &http.Response{
			StatusCode: http.StatusServiceUnavailable,
			Header:     http.Header{"Retry-After": {"21600"}, "Content-Type": {"text/html"}},
			Body:       io.NopCloser(strings.NewReader(maintenance)),
			Request:    r,
		}, nil
	})}}
	started := time.Now()
	err = p.getJSON(context.Background(), "https://www.gutenberg.org/cache/epub/feeds/pg_catalog.csv", &result)
	if err == nil || !strings.Contains(err.Error(), "www.gutenberg.org is unavailable (HTTP 503, maintenance). It asked clients to retry after 6 hours.") || !strings.Contains(err.Error(), "deadline") || strings.Contains(err.Error(), marker) || calls != 1 || time.Since(started) > 2*time.Second {
		t.Fatal(calls, time.Since(started), err)
	}
	if time.Until(p.next) < 5*time.Hour {
		t.Fatal("long Retry-After was not recorded", p.next)
	}
	// Absurd multi-day Retry-After headers are capped to maxRetryAfter (24h).
	p.deferRetry("999999999", started)
	if p.next.After(started.Add(maxRetryAfter + time.Second)) {
		t.Fatalf("unbounded Retry-After was not capped: %v", p.next.Sub(started))
	}
	// requestFile uses waitWithin and fails fast instead of blocking past deadline.
	fastCtx, fastCancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer fastCancel()
	waitStart := time.Now()
	if _, err := requestFile(fastCtx, &http.Client{}, p, func() (*http.Request, error) {
		return http.NewRequestWithContext(fastCtx, http.MethodGet, "https://example.invalid/file", nil)
	}); err == nil || !errors.Is(err, context.DeadlineExceeded) || time.Since(waitStart) > time.Second {
		t.Fatalf("requestFile did not fail fast on deferred Retry-After: %v (%v)", err, time.Since(waitStart))
	}

	raw, err := json.Marshal(Evaluation{})
	if err != nil || strings.Contains(string(raw), "checked_at") || strings.Contains(string(raw), "0001-01-01") {
		t.Fatal(string(raw), err)
	}
	raw, err = json.Marshal(Evaluation{CheckedAt: time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC)})
	if err != nil || !strings.Contains(string(raw), `"checked_at":"2026-12-04T00:00:00Z"`) {
		t.Fatal(string(raw), err)
	}
}
