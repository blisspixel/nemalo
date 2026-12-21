package discovery

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
)

// EuropePMCHost is the fixed HTTPS host Europe PMC search reaches (decision 0126).
const EuropePMCHost = "www.ebi.ac.uk"

const europePMCWindow = 10000

// EuropePMC searches biomedical and life-sciences literature via the keyless
// Europe PMC REST service. Results are discovery metadata only; hits with a
// valid PMCID or DOI hand off to existing PMC or OpenAlex evaluation.
type EuropePMC struct {
	*metadataClient
	endpoint string
}

func NewEuropePMC() *EuropePMC {
	return &EuropePMC{
		metadataClient: newMetadataClient(EuropePMCHost),
		endpoint:       "https://" + EuropePMCHost + "/europepmc/webservices/rest/search",
	}
}

// SetHTTPClient installs a metadata client. Tests use it so a call does not dial.
func (p *EuropePMC) SetHTTPClient(client *http.Client) {
	if client != nil {
		p.client = client
	}
}

// Search requests one page of Europe PMC literature hits in relevance order.
// Offset must be a multiple of limit within the first 10,000 results.
func (p *EuropePMC) Search(ctx context.Context, query string, limit, offset int) (Page, error) {
	page := Page{Source: "europepmc", Query: strings.TrimSpace(query), Order: OrderRelevance, Offset: offset, Results: []Result{}}
	if page.Query == "" || len(page.Query) > 1000 || limit < 1 || limit > 50 || offset < 0 || offset%limit != 0 || offset+limit > europePMCWindow {
		return page, errors.New("EuropePMC search requires a query of 1-1000 bytes, limit 1-50, and an offset that is a multiple of the limit within the first 10000 results")
	}
	u, err := url.Parse(p.endpoint)
	if err != nil {
		return page, err
	}
	q := u.Query()
	q.Set("query", page.Query)
	q.Set("format", "json")
	q.Set("resultType", "lite")
	q.Set("pageSize", strconv.Itoa(limit))
	q.Set("page", strconv.Itoa(offset/limit+1))
	u.RawQuery = q.Encode()

	var wire struct {
		HitCount   *int `json:"hitCount"`
		ResultList *struct {
			Result []struct {
				ID           string `json:"id"`
				Source       string `json:"source"`
				PMCID        string `json:"pmcid"`
				DOI          string `json:"doi"`
				Title        string `json:"title"`
				AuthorString string `json:"authorString"`
				PubYear      string `json:"pubYear"`
				PubType      string `json:"pubType"`
			} `json:"result"`
		} `json:"resultList"`
	}
	if err := p.getJSON(ctx, u.String(), &wire); err != nil {
		return page, fmt.Errorf("decode EuropePMC search: %w", err)
	}
	if wire.HitCount == nil || *wire.HitCount < 0 || wire.ResultList == nil || len(wire.ResultList.Result) > limit {
		return page, errors.New("EuropePMC returned an invalid result set")
	}
	page.Total = *wire.HitCount
	for _, item := range wire.ResultList.Result {
		title := textField(item.Title, 500)
		if title == "" {
			return page, errors.New("EuropePMC returned a result without a title")
		}
		pmcid := ""
		if paper, version, ok := SplitPMCID("pmc:" + strings.TrimSpace(item.PMCID)); ok && version == 0 {
			pmcid = paper
		}
		doi := normalizeEuropePMCDOI(item.DOI)
		src := strings.TrimSpace(item.Source)
		rawID := strings.TrimSpace(item.ID)
		validRef := validEuropePMCToken(src, 32) && validEuropePMCToken(rawID, 64)

		resultID := ""
		switch {
		case pmcid != "":
			resultID = "pmc:" + pmcid
		case doi != "":
			resultID = "doi:" + doi
		case validRef:
			resultID = "europepmc:" + src + ":" + rawID
		default:
			return page, errors.New("EuropePMC returned a result without a valid identifier")
		}

		landing := ""
		if validRef {
			landing = "https://europepmc.org/article/" + src + "/" + rawID
		}
		authors := splitEuropePMCAuthors(item.AuthorString)
		year := 0
		if y, err := strconv.Atoi(strings.TrimSpace(item.PubYear)); err == nil && y > 0 && y < 10000 {
			year = y
		}
		page.Results = append(page.Results, Result{
			ID:          resultID,
			Title:       title,
			Authors:     authors,
			Languages:   []string{},
			LandingPage: landing,
			Access:      "discovery_only",
			DOI:         doi,
			PMCID:       pmcid,
			Year:        year,
			WorkType:    textField(item.PubType, 64),
		})
	}
	return page, nil
}

func normalizeEuropePMCDOI(raw string) string {
	v := strings.TrimSpace(raw)
	lower := strings.ToLower(v)
	for _, prefix := range []string{"https://doi.org/", "http://doi.org/", "https://dx.doi.org/", "http://dx.doi.org/", "doi:"} {
		if strings.HasPrefix(lower, prefix) {
			v = strings.TrimSpace(v[len(prefix):])
			break
		}
	}
	if v != "" && ValidDOI("doi:"+v) {
		return v
	}
	return ""
}

func validEuropePMCToken(s string, maxLen int) bool {
	if len(s) == 0 || len(s) > maxLen || s == "." || strings.Contains(s, "..") {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_' || c == '-' || c == '.'
		if !ok {
			return false
		}
	}
	return true
}

func splitEuropePMCAuthors(raw string) []string {
	out := []string{}
	for _, part := range strings.Split(raw, ",") {
		if len(out) >= 50 {
			break
		}
		name := textField(strings.TrimSuffix(strings.TrimSpace(part), "."), 200)
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}
