package discovery

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
)

type oaRewriteTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (t oaRewriteTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme = t.target.Scheme
	clone.URL.Host = t.target.Host
	return t.base.RoundTrip(clone)
}

func TestOpenAlexEvaluateOffersAllowlistedLicensedOAPDFAndOAPEN(t *testing.T) {
	p := openAlexProvider(t, func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `{
			"id":"https://openalex.org/W4200000001",
			"display_name":"Open Access Paper",
			"doi":"https://doi.org/10.5281/zenodo.123456",
			"open_access":{"is_oa":true,"oa_status":"green"},
			"locations_count":5,
			"locations":[
				{"is_oa":true,"landing_page_url":"https://zenodo.org/records/123456","pdf_url":"https://zenodo.org/records/123456/files/paper.pdf","source":{"display_name":"Zenodo","type":"repository"},"license":"cc-by-4.0","version":"acceptedVersion"},
				{"is_oa":true,"landing_page_url":"https://library.oapen.org/handle/20.500.12657/48000","pdf_url":null,"license":"cc-by"},
				{"is_oa":true,"landing_page_url":"https://unlisted.example.org/item","pdf_url":"https://unlisted.example.org/item.pdf","license":"cc-by"},
				{"is_oa":true,"landing_page_url":"https://zenodo.org/records/999","pdf_url":"https://zenodo.org/records/999/files/x.pdf","license":"other-oa"},
				{"is_oa":false,"landing_page_url":"https://zenodo.org/records/888","pdf_url":"https://zenodo.org/records/888/files/y.pdf","license":"cc-by"}
			]
		}`)
	})

	e, err := p.Evaluate(context.Background(), "doi:10.5281/zenodo.123456")
	if err != nil {
		t.Fatal(err)
	}
	if e.Access != OpenAlexOAEvalAccess || len(e.Files) != 1 {
		t.Fatalf("expected 1 offered OA PDF file with %s access, got access=%q files=%+v", OpenAlexOAEvalAccess, e.Access, e.Files)
	}
	f := e.Files[0]
	if f.Name != "oa-1-zenodo.org.pdf" || f.Format != "pdf" || f.Access != OpenAlexOAAccess || f.RightsStatus != "license_cc-by-4.0" || f.Bytes != nil || !ValidOpenAlexOAOffer(f) {
		t.Fatalf("unexpected offered OA file: %+v", f)
	}
	if e.OpenAccess.Locations[1].Identifier != "oapen:20.500.12657/48000" {
		t.Fatalf("expected oapen identifier on location 2, got %+v", e.OpenAccess.Locations[1])
	}
}

func TestOpenAlexAllowlistLicenseAndDownloadGuards(t *testing.T) {
	if !AllowedOpenAlexOAHost("Zenodo.ORG") || AllowedOpenAlexOAHost("evil.zenodo.org") || AllowedOpenAlexOAHost("example.org") {
		t.Fatal("host allowlist mismatch")
	}
	for _, ok := range []string{"cc-by", "CC-BY-4.0", "cc-by-nc-sa", "cc0", "public-domain", "mit", "https://creativecommons.org/licenses/by/4.0/"} {
		if !RecognizedOpenLicense(ok) {
			t.Fatalf("expected open license %q recognized", ok)
		}
	}
	for _, bad := range []string{"", "other-oa", "implied-oa", "all-rights-reserved", "proprietary"} {
		if RecognizedOpenLicense(bad) {
			t.Fatalf("expected license %q rejected", bad)
		}
	}

	// Verify real NewFileClient redirect policy rejects non-allowlisted redirects and ports.
	client := NewFileClient(AllowedOpenAlexOAHost)
	baseReq, _ := http.NewRequest(http.MethodGet, "https://zenodo.org/files/a.pdf", nil)
	for _, badRedirect := range []string{
		"http://zenodo.org/files/a.pdf",
		"https://zenodo.org:8443/files/a.pdf",
		"https://evil.example/files/a.pdf",
		"https://sub.zenodo.org/files/a.pdf",
	} {
		req, _ := http.NewRequest(http.MethodGet, badRedirect, nil)
		if err := client.CheckRedirect(req, []*http.Request{baseReq}); err == nil {
			t.Fatalf("expected redirect to %s to be refused", badRedirect)
		}
	}
	okRedirect, _ := http.NewRequest(http.MethodGet, "https://hal.science/hal-1/document", nil)
	if err := client.CheckRedirect(okRedirect, []*http.Request{baseReq}); err != nil {
		t.Fatalf("expected allowlisted redirect to succeed, got %v", err)
	}

	// Test Download refusals for HTML Content-Type and HTML body masquerading as PDF.
	mode := "html-ct"
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch mode {
		case "html-ct":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, "<html>404</html>")
		case "html-fake-pdf":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = io.WriteString(w, "<!DOCTYPE html><html>error</html>")
		case "valid-pdf":
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = io.WriteString(w, "%PDF-1.7\nbody")
		}
	}))
	defer srv.Close()
	target, _ := url.Parse(srv.URL)

	p := NewOpenAlex()
	p.SetDownloadClient(&http.Client{Transport: oaRewriteTransport{target: target, base: srv.Client().Transport}})
	offer := OfferedFile{
		Name:        "oa-1-zenodo.org.pdf",
		Format:      "pdf",
		Access:      OpenAlexOAAccess,
		DownloadURL: "https://zenodo.org/records/1/files/paper.pdf",
	}

	if _, err := p.Download(context.Background(), offer); err == nil || !strings.Contains(err.Error(), "text/html") {
		t.Fatalf("expected HTML Content-Type refusal, got %v", err)
	}

	mode = "html-fake-pdf"
	resp, err := p.Download(context.Background(), offer)
	if err != nil {
		t.Fatal(err)
	}
	_, readErr := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if readErr == nil || !strings.Contains(readErr.Error(), "%PDF-") {
		t.Fatalf("expected %%PDF- magic header refusal on HTML payload, got %v", readErr)
	}

	mode = "valid-pdf"
	resp, err = p.Download(context.Background(), offer)
	if err != nil {
		t.Fatal(err)
	}
	gotBytes, err := io.ReadAll(resp.Body)
	_ = resp.Body.Close()
	if err != nil || string(gotBytes) != "%PDF-1.7\nbody" {
		t.Fatalf("expected intact PDF stream, got %q err=%v", gotBytes, err)
	}
}
