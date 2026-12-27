package app

import (
	"errors"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/library"
)

func TestCitationBudgetDoesNotProjectPartialPackage(t *testing.T) {
	opf := `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
		<dc:title>Test</dc:title><dc:language>en</dc:language><dc:creator>A</dc:creator>` +
		strings.Repeat("<dc:publisher>Press</dc:publisher>", 16) + `<dc:publisher>Other</dc:publisher>
		</metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest>
		<spine><itemref idref="u"/></spine></package>`
	root, imported := importCitationBytes(t, ".epub", buildPackageCitationEPUB(t, opf))
	svc := Service{Scanner: citationNoScan{t}}
	got, err := svc.CitationWithOptions(t.Context(), root, imported.AssetID, CitationOptions{IncludePackage: true})
	if !errors.Is(err, library.ErrMetadataBudget) || got.Status != "budget_exceeded" || got.PackageVerified ||
		got.Metadata != nil || got.MetadataSHA256 != "" || len(got.CSLJSON)+len(got.Fields) != 0 {
		t.Fatalf("unexpected partial citation: %+v, %v", got, err)
	}
	journal, err := svc.Citation(t.Context(), root, imported.AssetID)
	if err != nil || len(journal.CSLJSON) != 1 || journal.CSLJSON[0].Publisher != "" || journal.PackageVerified {
		t.Fatalf("journal-only citation: %+v, %v", journal, err)
	}
}
