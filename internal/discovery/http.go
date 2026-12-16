package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/blisspixel/nemalo/internal/transfer"
)

const maxResponse = 2 << 20

type metadataClient struct {
	client *http.Client
	mu     sync.Mutex
	next   time.Time
}

func newMetadataClient(host string) *metadataClient {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	// Explicit provider requests use direct connections. Environment proxies could
	// bypass destination checks and need a separate, deliberate trust policy.
	transport.Proxy = nil
	transport.MaxConnsPerHost = 2
	transport.DialContext = publicDial(host, net.DefaultResolver.LookupNetIP, (&net.Dialer{Timeout: 10 * time.Second}).DialContext)
	return &metadataClient{client: &http.Client{Timeout: 30 * time.Second, Transport: transport,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) > 3 || req.URL.Scheme != "https" || req.URL.Host != host || req.URL.User != nil || req.URL.Fragment != "" {
				return errors.New("catalog redirect outside approved source")
			}
			return nil
		},
	}}
}

type lookupIP func(context.Context, string, string) ([]netip.Addr, error)
type dialIP func(context.Context, string, string) (net.Conn, error)

func publicDial(host string, lookup lookupIP, dial dialIP) dialIP {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		h, port, err := net.SplitHostPort(address)
		if err != nil || h != host || port != "443" {
			return nil, errors.New("connection outside approved provider")
		}
		ips, err := lookup(ctx, "ip", h)
		if err != nil {
			return nil, err
		}
		if len(ips) == 0 {
			return nil, errors.New("provider has no addresses")
		}
		for _, ip := range ips {
			if !publicIP(ip) {
				return nil, errors.New(h + " resolved to a non-public address")
			}
		}
		var attempts error
		for _, ip := range ips {
			conn, err := dial(ctx, network, net.JoinHostPort(ip.String(), port))
			if err == nil {
				return conn, nil
			}
			attempts = errors.Join(attempts, err)
			if ctx.Err() != nil {
				break
			}
		}
		return nil, attempts
	}
}

var nonglobal = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
}

func publicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.Zone() != "" {
		return false
	}
	if ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip) {
		return false
	}
	for _, prefix := range nonglobal {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

// metadataAttempts bounds one metadata request: the first try and up to two
// more after a transport failure or a transient server reply.
const metadataAttempts = 3

// getJSON bounds the decompressed body and shares pacing across a provider's
// search and item lookups. It never follows links supplied in response
// metadata. A dropped connection, a timeout, or HTTP 429, 500, 502, 503, or
// 504 is tried again at most twice, inside the same 30-second deadline and
// one-request-per-second pacing, after any Retry-After the source sent.
// A wait the deadline cannot cover ends the request and says so.
func (p *metadataClient) getJSON(ctx context.Context, endpoint string, target any) error {
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	var err error
	for attempt := 1; attempt <= metadataAttempts; attempt++ {
		if waitErr := p.waitWithin(ctx); waitErr != nil {
			if err != nil {
				return fmt.Errorf("%w; %w", err, waitErr)
			}
			return waitErr
		}
		var retry bool
		retry, err = p.getJSONOnce(ctx, endpoint, target)
		if err == nil || !retry || ctx.Err() != nil {
			return err
		}
	}
	return err
}

// waitWithin waits for the next request slot unless it falls after the
// deadline, which is reported instead of waited for.
func (p *metadataClient) waitWithin(ctx context.Context) error {
	p.mu.Lock()
	next := p.next
	p.mu.Unlock()
	if deadline, ok := ctx.Deadline(); ok && next.After(deadline) {
		return fmt.Errorf("the source asked to wait until %s, after this request's deadline; try again then: %w", next.UTC().Format(time.RFC3339), context.DeadlineExceeded)
	}
	return p.wait(ctx)
}

// getJSONOnce makes one request. retry reports a failure another try may not
// repeat: a transport failure or a transient server status.
func (p *metadataClient) getJSONOnce(ctx context.Context, endpoint string, target any) (retry bool, err error) {
	u, err := url.Parse(endpoint)
	if err != nil {
		return false, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "nemalo/0.1 (+https://github.com/blisspixel/nemalo)")
	resp, err := p.client.Do(req)
	if err != nil {
		return transfer.Transient(err), err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == 429 || resp.StatusCode == 503 {
			p.deferRetry(resp.Header.Get("Retry-After"), time.Now())
		}
		err := providerStatus(u.Hostname(), resp.StatusCode, resp.Header.Get("Retry-After"), resp.Body)
		switch resp.StatusCode {
		case 429, 500, 502, 503, 504:
			return true, err
		}
		return false, err
	}
	contentType, _, err := mime.ParseMediaType(resp.Header.Get("Content-Type"))
	if err != nil || (contentType != "application/json" && !(strings.HasPrefix(contentType, "application/") && strings.HasSuffix(contentType, "+json"))) {
		return false, errors.New("catalog did not return a JSON content type")
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxResponse+1))
	if err != nil {
		return transfer.Transient(err), err
	}
	if len(body) > maxResponse {
		return false, errors.New("catalog response exceeds 2 MiB")
	}
	if err := json.Unmarshal(body, target); err != nil {
		return false, fmt.Errorf("decode catalog: %w", err)
	}
	return false, nil
}

// maxRetryAfter bounds how far ahead a single Retry-After header may push the
// shared per-provider pace slot, preserving legitimate multi-hour maintenance
// windows while preventing a misbehaving server from wedging clients for days.
const maxRetryAfter = 24 * time.Hour

func (p *metadataClient) deferRetry(raw string, now time.Time) {
	until := retryUntil(raw, now)
	if limit := now.Add(maxRetryAfter); until.After(limit) {
		until = limit
	}
	p.mu.Lock()
	p.next = maxTime(p.next, until)
	p.mu.Unlock()
}

// statusBodyLimit is how much of an error page may be inspected for a fixed
// phrase. The bytes themselves are never copied into the error.
const statusBodyLimit = 4096

type statusCodeError struct {
	code int
	msg  string
}

func (e statusCodeError) Error() string { return e.msg }

// providerStatus names the host Nemalo requested, the HTTP status, and, only
// when the bounded body supports it, maintenance or an address refusal.
// Retry-After is reported and is not waited for here.
func providerStatus(host string, status int, retryAfter string, body io.Reader) error {
	if host == "" {
		host = "the source"
	}
	snippet := strings.ToLower(readBounded(body, statusBodyLimit))
	maintenance := strings.Contains(snippet, "down for maintenance")
	addressRefused := strings.Contains(snippet, "address") && strings.Contains(snippet, "not allowed")
	phrase := retryPhrase(retryAfter)
	var msg string
	switch status {
	case http.StatusServiceUnavailable:
		reason := ""
		if maintenance {
			reason = ", maintenance"
		}
		msg = fmt.Sprintf("%s is unavailable (HTTP %d%s)", host, status, reason)
	case http.StatusForbidden:
		if addressRefused {
			msg = host + " refused this network address (HTTP 403)"
		} else {
			msg = host + " refused the request (HTTP 403)"
		}
	case http.StatusTooManyRequests:
		msg = fmt.Sprintf("%s asked this client to slow down (HTTP 429)", host)
	default:
		msg = fmt.Sprintf("%s returned HTTP %d", host, status)
	}
	if phrase != "" {
		msg += ". " + phrase
	} else if !strings.HasSuffix(msg, ".") {
		msg += "."
	}
	return statusCodeError{code: status, msg: msg}
}

func readBounded(r io.Reader, n int64) string {
	if r == nil {
		return ""
	}
	b, _ := io.ReadAll(io.LimitReader(r, n))
	return string(b)
}

// retryPhrase reports a Retry-After delay. An integer number of seconds is a
// duration; an HTTP date is UTC RFC3339. Anything else is omitted.
func retryPhrase(raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return ""
	}
	if seconds, err := strconv.ParseInt(raw, 10, 64); err == nil && seconds >= 0 {
		return "It asked clients to retry after " + formatRetryDelay(seconds) + "."
	}
	if date, err := http.ParseTime(raw); err == nil {
		return "It asked clients to retry after " + date.UTC().Format(time.RFC3339) + "."
	}
	return ""
}

func formatRetryDelay(seconds int64) string {
	switch {
	case seconds >= 3600 && seconds%3600 == 0:
		return counted(seconds/3600, "hour")
	case seconds >= 60 && seconds%60 == 0:
		return counted(seconds/60, "minute")
	default:
		return counted(seconds, "second")
	}
}

func counted(n int64, unit string) string {
	if n == 1 {
		return "1 " + unit
	}
	return fmt.Sprintf("%d %ss", n, unit)
}

// requestHost is the host of a URL this process chose to request.
func requestHost(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return u.Hostname()
}

// retryUntil reads a Retry-After value, in seconds or as an HTTP date; an
// absent or unreadable value gives the zero time.
func retryUntil(raw string, now time.Time) time.Time {
	if seconds, err := strconv.ParseInt(raw, 10, 64); err == nil && seconds >= 0 {
		return now.Add(time.Duration(min(seconds, int64(math.MaxInt64/int64(time.Second)))) * time.Second)
	}
	if date, err := http.ParseTime(raw); err == nil {
		return date
	}
	return time.Time{}
}

func (p *metadataClient) wait(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		p.mu.Lock()
		now := time.Now()
		if !now.Before(p.next) {
			p.next = now.Add(time.Second)
			p.mu.Unlock()
			return nil
		}
		delay := p.next.Sub(now)
		p.mu.Unlock()
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
			// Another response may have extended Retry-After while this caller
			// waited. Recheck before granting the next request slot.
		}
	}
}

func maxTime(a, b time.Time) time.Time {
	if a.After(b) {
		return a
	}
	return b
}
