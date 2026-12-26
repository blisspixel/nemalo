package release

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/blisspixel/nemalo/internal/transfer"
)

// errRedirect is returned instead of the redirect URL. A refused hop can
// carry a query token, and that URL must not enter an error string.
var errRedirect = errors.New("download redirect outside approved source")

const repo = "blisspixel/nemalo"

// retryPause separates repeated lookups. When nil, Source.get waits with a
// context-aware timer. Tests set it to return immediately.
var retryPause func(time.Duration)

// Source is the published GitHub release list and its download host.
type Source struct {
	API       string
	Download  string
	Repo      string
	Token     string
	UserAgent string
	Client    *http.Client
}

// GitHub is the public Nemalo release source. token is sent only to
// api.github.com, and only as a header. An empty token is unauthenticated.
func GitHub(userAgent, token string) *Source {
	if userAgent == "" {
		userAgent = "nemalo (+https://github.com/blisspixel/nemalo)"
	}
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.Proxy = nil
	transport.DialContext = gitHubPublicDial(net.DefaultResolver.LookupNetIP, (&net.Dialer{Timeout: 10 * time.Second}).DialContext)
	return &Source{
		API: "https://api.github.com", Download: "https://github.com", Repo: repo,
		Token: token, UserAgent: userAgent,
		Client: &http.Client{Timeout: 2 * time.Minute, Transport: transport, CheckRedirect: AllowGitHubRedirect},
	}
}

func gitHubPublicDial(lookup func(context.Context, string, string) ([]netip.Addr, error), dial func(context.Context, string, string) (net.Conn, error)) func(context.Context, string, string) (net.Conn, error) {
	return func(ctx context.Context, network, address string) (net.Conn, error) {
		h, port, err := net.SplitHostPort(address)
		if err != nil || !gitHubHost(h) || port != "443" {
			return nil, errRedirect
		}
		ips, err := lookup(ctx, "ip", h)
		if err != nil {
			return nil, err
		}
		if len(ips) == 0 {
			return nil, errors.New("release source has no addresses")
		}
		for _, ip := range ips {
			if !isPublicIP(ip) {
				return nil, errors.New("release source resolved to a non-public address")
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

var nonglobalRelease = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
}

func isPublicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() || ip.Zone() != "" {
		return false
	}
	if ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip) {
		return false
	}
	for _, prefix := range nonglobalRelease {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

// AllowGitHubRedirect accepts HTTPS hops on GitHub's release hosts (default
// port, no userinfo or fragment) and drops the API token when the hop leaves
// api.github.com.
func AllowGitHubRedirect(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 || req == nil || req.URL == nil || req.URL.Scheme != "https" || req.URL.User != nil || req.URL.Port() != "" || req.URL.Fragment != "" || !gitHubHost(req.URL.Host) {
		return errRedirect
	}
	if req.URL.Host != "api.github.com" {
		req.Header.Del("Authorization")
	}
	return nil
}

func gitHubHost(host string) bool {
	switch host {
	case "github.com", "api.github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com", "github-releases.githubusercontent.com":
		return true
	default:
		return false
	}
}

func (s *Source) authorize(req *http.Request) {
	if s.UserAgent != "" {
		req.Header.Set("User-Agent", s.UserAgent)
	}
	if s.Token != "" && req.URL != nil && req.URL.Scheme == "https" && req.URL.Host == "api.github.com" {
		req.Header.Set("Authorization", "Bearer "+s.Token)
	}
}

func (s *Source) get(ctx context.Context, rawURL string, limit int) (int, http.Header, []byte, error) {
	var last error
	for attempt := 1; attempt <= 3; attempt++ {
		status, header, body, err := s.once(ctx, rawURL, limit)
		if err != nil {
			// Decision 0115: only a transport failure is worth another try.
			// A refused redirect, a body over the limit, and cancellation are not.
			if !transfer.Transient(err) {
				return 0, nil, nil, err
			}
			last = err
		} else {
			switch status {
			case http.StatusForbidden, http.StatusTooManyRequests, http.StatusOK, http.StatusNotFound:
				return status, header, body, nil
			case http.StatusInternalServerError, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
				last = fmt.Errorf("source returned HTTP %d", status)
			default:
				return status, header, body, nil
			}
		}
		if attempt < 3 {
			delay := time.Duration(attempt) * 200 * time.Millisecond
			if retryPause != nil {
				retryPause(delay)
			} else {
				timer := time.NewTimer(delay)
				select {
				case <-ctx.Done():
					timer.Stop()
					return 0, nil, nil, ctx.Err()
				case <-timer.C:
				}
			}
		}
	}
	if last == nil {
		last = errors.New("could not reach the release source")
	}
	return 0, nil, nil, last
}

func (s *Source) once(ctx context.Context, rawURL string, limit int) (int, http.Header, []byte, error) {
	if s.Client == nil {
		return 0, nil, nil, errors.New("release source has no client")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return 0, nil, nil, err
	}
	s.authorize(req)
	if strings.Contains(rawURL, "api.github.com/") || strings.HasPrefix(rawURL, s.API) {
		req.Header.Set("Accept", "application/vnd.github+json")
	}
	resp, err := s.Client.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) {
			if errors.Is(ue.Err, errRedirect) {
				return 0, nil, nil, errRedirect
			}
			if parsed, parseErr := url.Parse(ue.URL); parseErr == nil {
				parsed.User = nil
				parsed.RawQuery = ""
				parsed.Fragment = ""
				ue.URL = parsed.String()
			}
		}
		return 0, nil, nil, err
	}
	defer resp.Body.Close()
	body, err := readLimited(resp.Body, limit)
	if err != nil {
		return resp.StatusCode, resp.Header, nil, err
	}
	return resp.StatusCode, resp.Header, body, nil
}

func readLimited(r io.Reader, n int) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, int64(n)+1))
	if err != nil {
		return nil, err
	}
	if len(b) > n {
		return nil, errors.New("response exceeds the size limit")
	}
	return b, nil
}

func (s *Source) newest(ctx context.Context, now time.Time) (string, error) {
	status, header, body, err := s.get(ctx, s.API+"/repos/"+s.Repo+"/releases?per_page=100", 16<<20)
	if err != nil {
		return "", err
	}
	if status == http.StatusForbidden || status == http.StatusTooManyRequests {
		return "", rateLimit(header, now)
	}
	if status != http.StatusOK {
		return "", errors.New("could not query the release list")
	}
	best, err := chooseRelease(body)
	if err != nil {
		return "", err
	}
	status, header, body, err = s.get(ctx, s.API+"/repos/"+s.Repo+"/tags?per_page=100", 8<<20)
	if err != nil {
		return "", err
	}
	if status == http.StatusForbidden || status == http.StatusTooManyRequests {
		return "", rateLimit(header, now)
	}
	if status != http.StatusOK {
		return "", errors.New("could not query the tag list")
	}
	higher, err := chooseHigherTag(body, best)
	if err != nil {
		return "", err
	}
	if higher == "" {
		if best == "" {
			return "", errors.New("no published release found")
		}
		return best, nil
	}
	status, header, body, err = s.get(ctx, s.API+"/repos/"+s.Repo+"/releases/tags/v"+higher, 2<<20)
	if err != nil {
		return "", err
	}
	if status == http.StatusForbidden || status == http.StatusTooManyRequests {
		return "", rateLimit(header, now)
	}
	if status == http.StatusNotFound || status != http.StatusOK || !confirmed(body, higher) {
		if best == "" {
			return "", errors.New("no published release found")
		}
		return best, nil
	}
	return higher, nil
}

func chooseRelease(body []byte) (string, error) {
	var list []struct {
		TagName string `json:"tag_name"`
		Draft   bool   `json:"draft"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		return "", errors.New("could not read the release list")
	}
	if len(list) >= 100 {
		return "", errors.New("the release list is too long to choose a version")
	}
	best := ""
	for _, item := range list {
		if item.Draft || !Valid(item.TagName) {
			continue
		}
		if best == "" || compare(item.TagName, best) > 0 {
			best = item.TagName
		}
	}
	return Bare(best), nil
}

func chooseHigherTag(body []byte, current string) (string, error) {
	var list []struct {
		Name string `json:"name"`
	}
	if err := json.Unmarshal(body, &list); err != nil {
		return "", errors.New("could not read the tag list")
	}
	if len(list) >= 100 {
		return "", errors.New("the tag list is too long to choose a version")
	}
	best := ""
	for _, item := range list {
		if !Valid(item.Name) {
			continue
		}
		if best == "" || compare(item.Name, best) > 0 {
			best = item.Name
		}
	}
	if best == "" || (current != "" && compare(best, current) <= 0) {
		return "", nil
	}
	return Bare(best), nil
}

func confirmed(body []byte, want string) bool {
	var one struct {
		TagName string `json:"tag_name"`
		Draft   bool   `json:"draft"`
	}
	if json.Unmarshal(body, &one) != nil || one.Draft || !Valid(one.TagName) {
		return false
	}
	return Bare(one.TagName) == Bare(want)
}

func rateLimit(header http.Header, now time.Time) error {
	msg := "GitHub's API rate limit for this network is used up"
	reset := strings.TrimSpace(header.Get("X-RateLimit-Reset"))
	if unix, err := parseUnix(reset); err == nil {
		left := unix - now.Unix()
		if left >= 0 {
			mins := (left + 59) / 60
			if mins < 1 {
				mins = 1
			}
			unit := "minutes"
			if mins == 1 {
				unit = "minute"
			}
			msg += fmt.Sprintf(" (resets in about %d %s)", mins, unit)
		}
	}
	msg += ". Set GITHUB_TOKEN, or pass --version VERSION (see https://github.com/blisspixel/nemalo/releases)"
	return errors.New(msg)
}

func parseUnix(s string) (int64, error) {
	if s == "" || strings.Trim(s, "0123456789") != "" {
		return 0, errors.New("not a unix time")
	}
	return strconv.ParseInt(s, 10, 64)
}

func (s *Source) fetch(ctx context.Context, version, goos, goarch string) (archiveName, archiveSum string, binary []byte, err error) {
	version = Bare(version)
	archiveName, _, err = Asset(version, goos, goarch)
	if err != nil {
		return "", "", nil, err
	}
	base := strings.TrimRight(s.Download, "/") + "/" + s.Repo + "/releases/download/v" + version
	status, _, sums, err := s.get(ctx, base+"/SHA256SUMS", 1<<20)
	if err != nil {
		return "", "", nil, err
	}
	if status == http.StatusNotFound {
		return "", "", nil, fmt.Errorf("release %s was not found", version)
	}
	if status != http.StatusOK {
		return "", "", nil, errors.New("could not download the release checksums")
	}
	want, err := digestFor(string(sums), archiveName)
	if err != nil {
		return "", "", nil, err
	}
	status, _, payload, err := s.get(ctx, base+"/"+archiveName, maxArchive)
	if err != nil {
		return "", "", nil, err
	}
	if status == http.StatusNotFound {
		return "", "", nil, fmt.Errorf("release %s has no archive %s", version, archiveName)
	}
	if status != http.StatusOK {
		return "", "", nil, errors.New("could not download the release archive")
	}
	sum := sha256.Sum256(payload)
	if hex.EncodeToString(sum[:]) != want {
		return "", "", nil, fmt.Errorf("checksum mismatch for %s", archiveName)
	}
	binary, err = ExtractBinary(payload, goos)
	if err != nil {
		return "", "", nil, err
	}
	return archiveName, want, binary, nil
}

func digestFor(sums, name string) (string, error) {
	found := ""
	n := 0
	for _, line := range strings.Split(sums, "\n") {
		fields := strings.Fields(strings.TrimRight(line, "\r"))
		if len(fields) != 2 {
			continue
		}
		file := strings.TrimPrefix(fields[1], "*")
		if file != name {
			continue
		}
		n++
		found = strings.ToLower(fields[0])
	}
	if n != 1 || len(found) != 64 || strings.Trim(found, "0123456789abcdef") != "" {
		return "", errors.New("SHA256SUMS does not list exactly one valid digest for the archive")
	}
	return found, nil
}

func (s *Source) fetchSignature(ctx context.Context, version, archiveName string) (*OwnerSignature, error) {
	base := strings.TrimRight(s.Download, "/") + "/" + s.Repo + "/releases/download/v" + Bare(version)
	sigAsset := SignatureAssetName(archiveName)
	status, _, raw, err := s.get(ctx, base+"/"+sigAsset, maxOwnerSigBytes)
	if err != nil {
		return nil, err
	}
	if status == http.StatusNotFound {
		return nil, ErrPQSignatureMissing
	}
	if status != http.StatusOK {
		return nil, errors.New("could not download the release owner signature")
	}
	sig, err := ParseOwnerSignature(raw)
	if err != nil {
		return nil, err
	}
	return &sig, nil
}
