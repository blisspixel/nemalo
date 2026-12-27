package discovery

import (
	"net/http"
	"testing"
)

func TestWave73PMCMetadataRejectsUppercaseAndNonASCIIKeys(t *testing.T) {
	valid := `{
		"pmcid":"PMC12345",
		"version":1,
		"title":"Sample Article",
		"citation":"Sample Citation",
		"doi":"10.1000/test",
		"is_pmc_openaccess":true,
		"is_manuscript":false,
		"is_historical_ocr":false,
		"is_retracted":false,
		"license_code":"CC BY",
		"pdf_url":"https://pmc-oa-opendata.s3.amazonaws.com/test.pdf"
	}`
	m, err := parsePMCMetadata([]byte(valid))
	if err != nil {
		t.Fatalf("expected valid lowercase PMC metadata, got %v", err)
	}
	if m.PMCID != "PMC12345" || m.Title != "Sample Article" {
		t.Fatalf("unexpected parsed PMC metadata: %+v", m)
	}

	for _, bad := range []string{
		`{"pmcid":"PMC12345","Title":"Shadow"}`,
		"{\"pmcid\":\"PMC12345\",\"tit\u017fe\":\"Shadow\"}",
		`{"pmcid":"PMC12345","title":"First","title":"Second"}`,
	} {
		if _, err := parsePMCMetadata([]byte(bad)); err == nil {
			t.Fatalf("expected parsePMCMetadata to reject %q", bad)
		}
	}
}

func TestWave73GutenbergAndOpenAlexReuseFileClient(t *testing.T) {
	g := NewGutenberg()
	c1 := g.mirrorClient()
	c2 := g.mirrorClient()
	if c1 == nil || c1 != c2 {
		t.Fatalf("expected Gutenberg.mirrorClient to cache a non-nil client: %p vs %p", c1, c2)
	}

	oa := NewOpenAlex()
	f1 := oa.fileClient()
	f2 := oa.fileClient()
	if f1 == nil || f1 != f2 {
		t.Fatalf("expected OpenAlex.fileClient to cache a non-nil client: %p vs %p", f1, f2)
	}
	custom := &http.Client{}
	oa.SetDownloadClient(custom)
	if got := oa.fileClient(); got != custom {
		t.Fatalf("expected custom download client %p, got %p", custom, got)
	}
}
