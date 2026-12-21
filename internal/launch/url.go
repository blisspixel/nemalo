package launch

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"net/url"
	"os/exec"
	"strings"
	"unicode"
	"unicode/utf8"
)

const maxLaunchURLBytes = 2048

// ValidateHTTPSURL validates that raw is an explicit public-host HTTPS URL
// without credentials, whitespace, or control characters. It never connects or
// resolves DNS.
func ValidateHTTPSURL(raw string) (*url.URL, error) {
	if raw == "" || len(raw) > maxLaunchURLBytes || !utf8.ValidString(raw) {
		return nil, errors.New("URL must be valid UTF-8 of 1 to 2048 bytes")
	}
	if strings.IndexFunc(raw, func(r rune) bool {
		return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || unicode.IsSpace(r)
	}) >= 0 {
		return nil, errors.New("URL must not contain whitespace or control characters")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("invalid URL: %w", err)
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return nil, errors.New("URL must use the https scheme")
	}
	if u.User != nil {
		return nil, errors.New("URL must not include credentials")
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	if host == "" {
		return nil, errors.New("URL must include a host")
	}
	if host == "localhost" || strings.HasSuffix(host, ".localhost") || strings.HasSuffix(host, ".local") {
		return nil, errors.New("URL host must not be a local-only name")
	}
	if ip, err := netip.ParseAddr(host); err == nil {
		ip = ip.Unmap()
		if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
			return nil, errors.New("URL host must not be a local or private IP address")
		}
	}
	return u, nil
}

// URL hands an explicit HTTPS URL to the desktop's default handler without
// using a shell.
func URL(ctx context.Context, rawURL string) error {
	if _, err := ValidateHTTPSURL(rawURL); err != nil {
		return err
	}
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
