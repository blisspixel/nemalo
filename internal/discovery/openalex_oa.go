package discovery

import (
	"errors"
	"fmt"
	"io"
	"mime"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"context"
)

var (
	recognizedOpenLicenses = map[string]bool{
		"cc-by":             true,
		"cc-by-1.0":         true,
		"cc-by-2.0":         true,
		"cc-by-2.5":         true,
		"cc-by-3.0":         true,
		"cc-by-4.0":         true,
		"cc-by-sa":          true,
		"cc-by-sa-1.0":      true,
		"cc-by-sa-2.0":      true,
		"cc-by-sa-2.5":      true,
		"cc-by-sa-3.0":      true,
		"cc-by-sa-4.0":      true,
		"cc-by-nc":          true,
		"cc-by-nc-1.0":      true,
		"cc-by-nc-2.0":      true,
		"cc-by-nc-2.5":      true,
		"cc-by-nc-3.0":      true,
		"cc-by-nc-4.0":      true,
		"cc-by-nc-sa":       true,
		"cc-by-nc-sa-1.0":   true,
		"cc-by-nc-sa-2.0":   true,
		"cc-by-nc-sa-2.5":   true,
		"cc-by-nc-sa-3.0":   true,
		"cc-by-nc-sa-4.0":   true,
		"cc-by-nd":          true,
		"cc-by-nd-1.0":      true,
		"cc-by-nd-2.0":      true,
		"cc-by-nd-2.5":      true,
		"cc-by-nd-3.0":      true,
		"cc-by-nd-4.0":      true,
		"cc-by-nc-nd":       true,
		"cc-by-nc-nd-1.0":   true,
		"cc-by-nc-nd-2.0":   true,
		"cc-by-nc-nd-2.5":   true,
		"cc-by-nc-nd-3.0":   true,
		"cc-by-nc-nd-4.0":   true,
		"cc0":               true,
		"cc0-1.0":           true,
		"public-domain":     true,
		"pd":                true,
		"pdm":               true,
		"mit":               true,
		"apache-2.0":        true,
		"bsd":               true,
		"bsd-2-clause":      true,
		"bsd-3-clause":      true,
		"ogl-uk-1.0":        true,
		"ogl-uk-2.0":        true,
		"ogl-uk-3.0":        true,
		"gpl-2.0":           true,
		"gpl-2.0-only":      true,
		"gpl-2.0-or-later":  true,
		"gpl-3.0":           true,
		"gpl-3.0-only":      true,
		"gpl-3.0-or-later":  true,
		"lgpl-2.1":          true,
		"lgpl-2.1-only":     true,
		"lgpl-2.1-or-later": true,
		"lgpl-3.0":          true,
		"lgpl-3.0-only":     true,
		"lgpl-3.0-or-later": true,
		"mpl-2.0":           true,
	}
	ccLicenseURLRe      = regexp.MustCompile(`^https://creativecommons\.org/licenses/by(?:-(?:nc|sa|nd))*\/[0-9]+\.[0-9]+\/?$`)
	ccPublicDomainURLRe = regexp.MustCompile(`^https://creativecommons\.org/publicdomain/(?:zero|mark)/1\.0/?$`)
)

const (
	// OpenAlexOAEvalAccess marks an OpenAlex evaluation that lists at least one
	// eligible open-access PDF on the fixed repository allowlist.
	OpenAlexOAEvalAccess = "open_access_locations_listed"
	// OpenAlexOAAccess marks one open-access PDF candidate offered from a fresh
	// OpenAlex evaluation.
	OpenAlexOAAccess = "openalex_oa_pdf"
)

// allowedOpenAlexOAHosts is a curated, exact-hostname allowlist (zero wildcards)
// of open-access institutional repositories and open-access scholarly publishers.
var allowedOpenAlexOAHosts = map[string]bool{
	"aclanthology.org":         true,
	"arxiv.org":                true,
	"ceur-ws.org":              true,
	"dash.harvard.edu":         true,
	"deepblue.lib.umich.edu":   true,
	"direct.mit.edu":           true,
	"discovery.ucl.ac.uk":      true,
	"dspace.mit.edu":           true,
	"elifesciences.org":        true,
	"eprints.lse.ac.uk":        true,
	"escholarship.org":         true,
	"europepmc.org":            true,
	"export.arxiv.org":         true,
	"figshare.com":             true,
	"hal.science":              true,
	"jmlr.org":                 true,
	"journals.plos.org":        true,
	"library.oapen.org":        true,
	"ndownloader.figshare.com": true,
	"openreview.net":           true,
	"ora.ox.ac.uk":             true,
	"osf.io":                   true,
	"peerj.com":                true,
	"pmc.ncbi.nlm.nih.gov":     true,
	"proceedings.mlr.press":    true,
	"proceedings.neurips.cc":   true,
	"pure.mpg.de":              true,
	"repository.cam.ac.uk":     true,
	"scielo.br":                true,
	"www.jmlr.org":             true,
	"www.ncbi.nlm.nih.gov":     true,
	"zenodo.org":               true,
}

// AllowedOpenAlexOAHost reports whether host is an exact entry on the fixed
// open-access repository/publisher allowlist.
func AllowedOpenAlexOAHost(host string) bool {
	return allowedOpenAlexOAHosts[strings.ToLower(strings.TrimSpace(host))]
}

// RecognizedOpenLicense reports whether raw names a recognized open license
// permitting local acquisition and reading. Ambiguous values such as
// "other-oa" or "implied-oa" return false.
func RecognizedOpenLicense(raw string) bool {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return false
	}
	if recognizedOpenLicenses[s] {
		return true
	}
	return ccLicenseURLRe.MatchString(s) || ccPublicDomainURLRe.MatchString(s)
}

// ValidOpenAlexOAURL validates an HTTPS PDF URL on the fixed OA allowlist.
func ValidOpenAlexOAURL(raw string) bool {
	if raw == "" || len(raw) > 2048 || strings.ContainsFunc(raw, func(r rune) bool { return r <= ' ' || r == 0x7f }) {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || u.Fragment != "" {
		return false
	}
	if !strings.EqualFold(u.Host, u.Hostname()) {
		return false
	}
	return AllowedOpenAlexOAHost(u.Hostname())
}

// ValidOpenAlexOAOffer reports whether f is a valid OA PDF candidate emitted
// from OpenAlex.Evaluate.
func ValidOpenAlexOAOffer(f OfferedFile) bool {
	return f.Access == OpenAlexOAAccess &&
		strings.EqualFold(f.Format, "pdf") &&
		strings.HasSuffix(strings.ToLower(f.Name), ".pdf") &&
		ValidOpenAlexOAURL(f.DownloadURL)
}

func oaOfferedFileName(index int, rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	host := strings.ToLower(strings.TrimSpace(u.Hostname()))
	if host == "" || len(host) > 96 {
		return ""
	}
	for _, c := range host {
		if !((c >= 'a' && c <= 'z') || (c >= '0' && c <= '9') || c == '.' || c == '-') {
			return ""
		}
	}
	return "oa-" + strconv.Itoa(index) + "-" + host + ".pdf"
}

// SetDownloadClient installs a file client for OpenAlex OA downloads. Tests use
// it so mock servers do not dial public networks.
func (p *OpenAlex) SetDownloadClient(client *http.Client) {
	if client != nil && p != nil {
		p.downloadMu.Lock()
		p.downloadClient = client
		p.downloadMu.Unlock()
	}
}

func (p *OpenAlex) fileClient() *http.Client {
	if p == nil {
		return NewFileClient(AllowedOpenAlexOAHost)
	}
	p.downloadMu.Lock()
	defer p.downloadMu.Unlock()
	if p.downloadClient == nil {
		p.downloadClient = NewFileClient(AllowedOpenAlexOAHost)
	}
	return p.downloadClient
}

// Download fetches an eligible open-access PDF selected from a fresh OpenAlex
// DOI or work evaluation, verifying redirect targets, PDF content types, and
// the leading %PDF- header signature before bytes are persisted.
func (p *OpenAlex) Download(ctx context.Context, file OfferedFile) (*http.Response, error) {
	if !ValidOpenAlexOAOffer(file) {
		return nil, errors.New("file is not an eligible open-access PDF on a fixed OpenAlex host")
	}
	resp, err := requestFile(ctx, p.fileClient(), p.metadataClient, func() (*http.Request, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, file.DownloadURL, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "nemalo/0.1 (+https://github.com/blisspixel/nemalo)")
		req.Header.Set("Accept", "application/pdf")
		req.Header.Set("Accept-Encoding", "identity")
		return req, nil
	})
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return resp, nil
	}
	if rawCT := strings.TrimSpace(resp.Header.Get("Content-Type")); rawCT != "" {
		mediaType, _, err := mime.ParseMediaType(rawCT)
		if err != nil || (mediaType != "application/pdf" && mediaType != "application/x-pdf" && mediaType != "application/octet-stream" && mediaType != "binary/octet-stream") {
			_ = resp.Body.Close()
			if err != nil {
				return nil, fmt.Errorf("open access URL returned an unreadable Content-Type: %w", err)
			}
			return nil, fmt.Errorf("open access URL returned %s instead of a PDF (likely a landing, paywall, or error page)", mediaType)
		}
	}
	resp.Body = &pdfMagicBody{rc: resp.Body}
	return resp, nil
}

// pdfMagicBody ensures the stream starts with "%PDF-" so an HTML error or login
// page masquerading with a .pdf URL or generic Content-Type stops immediately.
type pdfMagicBody struct {
	rc      io.ReadCloser
	checked bool
	buf     []byte
	pos     int
}

func (b *pdfMagicBody) Read(p []byte) (int, error) {
	if !b.checked {
		var hdr [5]byte
		n, err := io.ReadFull(b.rc, hdr[:])
		if err != nil && n < 5 {
			_ = b.rc.Close()
			if !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
				return 0, err
			}
			return 0, errors.New("open access response did not begin with a %PDF- signature (likely an HTML or truncated error page)")
		}
		if string(hdr[:]) != "%PDF-" {
			_ = b.rc.Close()
			return 0, errors.New("open access response did not begin with a %PDF- signature (likely an HTML or non-PDF page)")
		}
		b.buf = hdr[:]
		b.checked = true
	}
	if b.pos < len(b.buf) {
		n := copy(p, b.buf[b.pos:])
		b.pos += n
		return n, nil
	}
	return b.rc.Read(p)
}

func (b *pdfMagicBody) Close() error {
	return b.rc.Close()
}
