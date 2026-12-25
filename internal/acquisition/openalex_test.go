package acquisition

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
)

type oaMockTransport struct {
	target *url.URL
	base   http.RoundTripper
}

func (t oaMockTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	clone := req.Clone(req.Context())
	clone.URL.Scheme = t.target.Scheme
	clone.URL.Host = t.target.Host
	return t.base.RoundTrip(clone)
}

func TestOpenAlexDOIAcquisitionAndHTMLRefusal(t *testing.T) {
	validPDF := pdftest.Pages("", "Open access theorem and proof.")
	bodyKind := "pdf"

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/doi:") {
			w.Header().Set("Content-Type", "application/json")
			_, _ = io.WriteString(w, `{
				"id":"https://openalex.org/W4200000001",
				"display_name":"Open Access Monograph",
				"doi":"https://doi.org/10.5281/zenodo.123456",
				"open_access":{"is_oa":true,"oa_status":"green"},
				"locations_count":1,
				"locations":[
					{"is_oa":true,"landing_page_url":"https://zenodo.org/records/123456","pdf_url":"https://zenodo.org/records/123456/files/paper.pdf","source":{"display_name":"Zenodo","type":"repository"},"license":"cc-by-4.0","version":"publishedVersion"}
				]
			}`)
			return
		}
		if bodyKind == "html" {
			w.Header().Set("Content-Type", "application/pdf")
			_, _ = io.WriteString(w, "<html><body>404 Not Found</body></html>")
			return
		}
		w.Header().Set("Content-Type", "application/pdf")
		_, _ = w.Write(validPDF)
	}))
	defer srv.Close()
	target, _ := url.Parse(srv.URL)

	p := discovery.NewOpenAlex()
	p.SetHTTPClient(&http.Client{Transport: oaMockTransport{target: target, base: srv.Client().Transport}})
	p.SetDownloadClient(&http.Client{Transport: oaMockTransport{target: target, base: srv.Client().Transport}})

	// Note: NewOpenAlex creates endpoint "https://api.openalex.org/works", and our
	// oaMockTransport routes both api.openalex.org and zenodo.org to srv!
	out := filepath.Join(t.TempDir(), "intake-ok")
	res, err := Acquire(context.Background(), p, Request{
		SourceID: "doi:10.5281/zenodo.123456",
		File:     "oa-1-zenodo.org.pdf",
		Output:   out,
		MaxBytes: DefaultMaxBytes("oa-1-zenodo.org.pdf"),
		NoScan:   true,
	})
	if err != nil || !res.Complete || res.Status != "untrusted_intake" || res.Transfer.Bytes != int64(len(validPDF)) {
		t.Fatalf("DOI OA acquisition failed: %+v err=%v", res, err)
	}
	receiptBytes, err := os.ReadFile(filepath.Join(out, "receipt.json"))
	if err != nil {
		t.Fatal(err)
	}
	var receipt Result
	if err := json.Unmarshal(receiptBytes, &receipt); err != nil {
		t.Fatal(err)
	}
	if receipt.Intent == nil || receipt.Intent.Selection.ID != "doi:10.5281/zenodo.123456" || len(receipt.Intent.Selection.Files) != 1 || receipt.Intent.Selection.Files[0].RightsStatus != "license_cc-by-4.0" {
		t.Fatalf("missing DOI/license provenance in receipt: %+v", receipt.Intent)
	}

	// HTML masquerading under .pdf is rejected cleanly without creating a receipt.
	bodyKind = "html"
	badOut := filepath.Join(t.TempDir(), "intake-bad")
	badRes, badErr := Acquire(context.Background(), p, Request{
		SourceID: "doi:10.5281/zenodo.123456",
		File:     "oa-1-zenodo.org.pdf",
		Output:   badOut,
		MaxBytes: DefaultMaxBytes("oa-1-zenodo.org.pdf"),
		NoScan:   true,
	})
	if badErr == nil || badRes.Complete {
		t.Fatalf("expected HTML masquerading as PDF to be rejected, got %+v err=%v", badRes, badErr)
	}
	if _, statErr := os.Stat(filepath.Join(badOut, "receipt.json")); !os.IsNotExist(statErr) {
		t.Fatalf("receipt.json should not exist on failed OA download: %v", statErr)
	}
}
