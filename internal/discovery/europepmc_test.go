package discovery

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

type europePMCTransport func(*http.Request) (*http.Response, error)

func (f europePMCTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestEuropePMCSearchHandoffIDsAndBounds(t *testing.T) {
	var seenURL string
	p := NewEuropePMC()
	p.SetHTTPClient(&http.Client{Transport: europePMCTransport(func(r *http.Request) (*http.Response, error) {
		seenURL = r.URL.String()
		if r.URL.Host != EuropePMCHost || r.URL.Path != "/europepmc/webservices/rest/search" {
			t.Fatalf("unexpected request: %s", r.URL)
		}
		body := `{
			"hitCount": 42,
			"resultList": {
				"result": [
					{
						"id": "38123456",
						"source": "MED",
						"pmcid": "PMC10812345",
						"doi": "https://doi.org/10.1038/s41586-023-00001-x",
						"title": "Malaria immunity mechanisms",
						"authorString": "Smith A., Jones B.",
						"pubYear": "2024",
						"pubType": "journal article"
					},
					{
						"id": "38123457",
						"source": "MED",
						"doi": "10.1000/doi-only",
						"title": "DOI-only biomedical study",
						"authorString": "Lee C.",
						"pubYear": "2023",
						"pubType": "review"
					},
					{
						"id": "PPR99999",
						"source": "PPR",
						"title": "Preprint without PMCID or DOI",
						"pubYear": "2025"
					}
				]
			}
		}`
		return &http.Response{
			StatusCode: 200,
			Header:     http.Header{"Content-Type": {"application/json"}},
			Body:       io.NopCloser(strings.NewReader(body)),
			Request:    r,
		}, nil
	})})

	page, err := p.Search(context.Background(), "malaria", 10, 20)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(seenURL, "page=3") || !strings.Contains(seenURL, "pageSize=10") || !strings.Contains(seenURL, "resultType=lite") {
		t.Fatalf("unexpected Europe PMC query URL: %s", seenURL)
	}
	if page.Source != "europepmc" || page.Total != 42 || page.Offset != 20 || len(page.Results) != 3 {
		t.Fatalf("unexpected page: %+v", page)
	}
	if page.Results[0].ID != "pmc:PMC10812345" || page.Results[0].PMCID != "PMC10812345" || page.Results[0].DOI != "10.1038/s41586-023-00001-x" || page.Results[0].Year != 2024 || len(page.Results[0].Authors) != 2 || page.Results[0].LandingPage != "https://europepmc.org/article/MED/38123456" {
		t.Fatalf("unexpected PMC result: %+v", page.Results[0])
	}
	if page.Results[1].ID != "doi:10.1000/doi-only" || page.Results[1].PMCID != "" || page.Results[1].DOI != "10.1000/doi-only" {
		t.Fatalf("unexpected DOI result: %+v", page.Results[1])
	}
	if page.Results[2].ID != "europepmc:PPR:PPR99999" || page.Results[2].LandingPage != "https://europepmc.org/article/PPR/PPR99999" {
		t.Fatalf("unexpected fallback result: %+v", page.Results[2])
	}

	// Reject invalid query/limit/offset combinations before making network requests.
	for _, tc := range []struct {
		q      string
		limit  int
		offset int
	}{
		{"", 10, 0},
		{"malaria", 0, 0},
		{"malaria", 51, 0},
		{"malaria", 10, 5},
		{"malaria", 50, 9960},
	} {
		if _, err := p.Search(context.Background(), tc.q, tc.limit, tc.offset); err == nil {
			t.Fatalf("accepted invalid args %+v", tc)
		}
	}
}

func TestEuropePMCRejectsMalformedResponses(t *testing.T) {
	cases := []string{
		`{"hitCount":-1,"resultList":{"result":[]}}`,
		`{"hitCount":1}`,
		`{"hitCount":1,"resultList":{"result":[{"id":"1","source":"MED","title":""}]}}`,
		`{"hitCount":1,"resultList":{"result":[{"id":"../bad","source":"MED","title":"Traversal"}]}}`,
		`{"hitCount":1,"resultList":{"result":[{"id":".","source":"MED","title":"Dot"}]}}`,
		`{"hitCount":2,"resultList":{"result":[{"id":"1","source":"MED","title":"A"},{"id":"2","source":"MED","title":"B"}]}}`,
	}
	for _, body := range cases {
		p := NewEuropePMC()
		p.SetHTTPClient(&http.Client{Transport: europePMCTransport(func(r *http.Request) (*http.Response, error) {
			return &http.Response{
				StatusCode: 200,
				Header:     http.Header{"Content-Type": {"application/json"}},
				Body:       io.NopCloser(strings.NewReader(body)),
				Request:    r,
			}, nil
		})})
		if _, err := p.Search(context.Background(), "query", 1, 0); err == nil {
			t.Fatalf("accepted malformed payload: %s", body)
		}
	}
	if got := normalizeEuropePMCDOI("https://dx.doi.org/10.1000/legacy"); got != "10.1000/legacy" {
		t.Fatalf("dx.doi.org normalization failed: %q", got)
	}
	if got := textField("Title\u202eHidden\u0085End", 100); strings.ContainsAny(got, "\u202e\u0085") || got != "Title Hidden End" {
		t.Fatalf("textField failed to strip bidi/C1 controls: %q", got)
	}
}
