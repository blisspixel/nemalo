package launch

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os/exec"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

const maxLaunchURLBytes = 2048

var nonGlobalIPPrefixes = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("100::/64"),
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
}

var ipv6GlobalUnicastPrefix = netip.MustParsePrefix("2000::/3")

// ValidateHTTPSURL validates that raw is an explicit public-host HTTPS URL
// without credentials, whitespace, control characters, non-canonical IPv4
// literals, or non-global RFC 6890 addresses. It never connects or resolves DNS.
func ValidateHTTPSURL(raw string) (*url.URL, error) {
	if raw == "" || len(raw) > maxLaunchURLBytes || !utf8.ValidString(raw) {
		return nil, errors.New("URL must be valid UTF-8 of 1 to 2048 bytes")
	}
	if strings.IndexFunc(raw, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.IsSpace(r)
	}) >= 0 {
		return nil, errors.New("URL must not contain whitespace or control characters")
	}
	if strings.ContainsAny(raw, "\"\\<>`{}|^") {
		return nil, errors.New("URL must percent-encode disallowed RFC 3986 delimiter characters")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "https") || u.Opaque != "" {
		return nil, errors.New("URL must use the https scheme with an authority host")
	}
	if u.User != nil {
		return nil, errors.New("URL must not include credentials")
	}
	if strings.Contains(u.Host, "%") {
		return nil, errors.New("URL host must not contain percent-encoded zones or escapes")
	}
	if portStr := u.Port(); portStr != "" {
		port, err := strconv.ParseUint(portStr, 10, 16)
		if err != nil || port == 0 {
			return nil, errors.New("URL port must be between 1 and 65535")
		}
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" {
		return nil, errors.New("URL must include a host")
	}
	if strings.Contains(host, "%") {
		return nil, errors.New("URL host must not contain zone identifiers")
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		if ip.Zone() != "" ||
			!ip.IsGlobalUnicast() ||
			ip.IsLoopback() ||
			ip.IsPrivate() ||
			ip.IsLinkLocalUnicast() ||
			ip.IsLinkLocalMulticast() ||
			ip.IsMulticast() ||
			ip.IsUnspecified() {
			return nil, errors.New("URL host must not be a local or private IP address")
		}
		if ip.Is6() && !ipv6GlobalUnicastPrefix.Contains(ip) {
			return nil, errors.New("URL host must be a globally routable IPv6 address")
		}
		for _, prefix := range nonGlobalIPPrefixes {
			if prefix.Contains(ip) {
				return nil, errors.New("URL host must not use a non-global IP range")
			}
		}
		return u, nil
	}
	if err := validatePublicHostname(host); err != nil {
		return nil, err
	}
	return u, nil
}

func validatePublicHostname(host string) error {
	if len(host) > 253 || !strings.Contains(host, ".") {
		return errors.New("URL host must be a multi-label public domain name")
	}
	if host == "localhost" ||
		strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".localdomain") ||
		strings.HasSuffix(host, ".internal") ||
		strings.HasSuffix(host, ".home.arpa") {
		return errors.New("URL host must not be a local-only name")
	}
	labels := strings.Split(host, ".")
	for _, label := range labels {
		if !validDNSLabel(label) {
			return errors.New("URL host contains an invalid DNS label")
		}
	}
	last := labels[len(labels)-1]
	if isNumericOrHexLabel(last) {
		return errors.New("URL host must not be a non-canonical numeric or hex IP literal")
	}
	return nil
}

func validDNSLabel(label string) bool {
	if len(label) == 0 || len(label) > 63 || label[0] == '-' || label[len(label)-1] == '-' {
		return false
	}
	for i := 0; i < len(label); i++ {
		c := label[i]
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '-') {
			return false
		}
	}
	return true
}

func isNumericOrHexLabel(label string) bool {
	if strings.HasPrefix(label, "0x") && len(label) > 2 {
		for i := 2; i < len(label); i++ {
			c := label[i]
			if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f')) {
				return false
			}
		}
		return true
	}
	for i := 0; i < len(label); i++ {
		if label[i] < '0' || label[i] > '9' {
			return false
		}
	}
	return len(label) > 0
}

// URL hands an explicit HTTPS URL to the desktop's default handler without
// using a shell.
func URL(ctx context.Context, rawURL string) error {
	if _, err := ValidateHTTPSURL(rawURL); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	return platformOpenURL(ctx, rawURL)
}

// WithURL starts an explicitly chosen application with the validated HTTPS URL
// as its single argument, never parsed by a shell.
func WithURL(ctx context.Context, app, rawURL string) error {
	if _, err := ValidateHTTPSURL(rawURL); err != nil {
		return err
	}
	if app == "" {
		return errors.New("launch requires an application name or path")
	}
	exe, err := exec.LookPath(app)
	if err != nil {
		return fmt.Errorf("application %q is not available: %w", app, err)
	}
	cmd := exec.Command(exe, rawURL)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
