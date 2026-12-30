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

func TestPDFCitationBudgetPreservesJournalOnlyFallback(t *testing.T) {
	xmp := `<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns:dc="http://purl.org/dc/elements/1.1/">
 <rdf:Description dc:creator="Declared Author"><dc:publisher>Press</dc:publisher><dc:publisher>` + strings.Repeat("x", 501) + `</dc:publisher></rdf:Description></rdf:RDF>`
	root, imp := importCitationBytes(t, ".pdf", buildCitationPDF(xmp, "<< /Author (Declared Author) >>", "budget"))
	svc := Service{Scanner: citationNoScan{t}}
	got, err := svc.CitationWithOptions(t.Context(), root, imp.AssetID, CitationOptions{IncludePackage: true})
	if !errors.Is(err, library.ErrMetadataBudget) || got.Status != "budget_exceeded" || got.PackageVerified || got.PackageStatus != "" ||
		got.Metadata != nil || got.MetadataSHA256 != "" || len(got.CSLJSON)+len(got.Fields)+len(got.UnknownFields) != 0 {
		t.Fatalf("partial PDF citation: %+v, %v", got, err)
	}
	journal, err := svc.Citation(t.Context(), root, imp.AssetID)
	if err != nil || len(journal.CSLJSON) != 1 || len(journal.CSLJSON[0].Author) != 0 || journal.CSLJSON[0].Publisher != "" || journal.PackageVerified {
		t.Fatalf("journal-only PDF citation: %+v, %v", journal, err)
	}
}

func TestPDFCitationRefusesMixedSubjectsWithoutPartialCredits(t *testing.T) {
	const xmp = `<rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#" xmlns:dc="http://purl.org/dc/elements/1.1/">
		<rdf:Description rdf:about="" dc:creator="Writer"/>
		<rdf:Description rdf:about="#cover" dc:creator="Artist" dc:publisher="Gallery"/>
	</rdf:RDF>`
	root, imp := importCitationBytes(t, ".pdf", buildCitationPDF(xmp, "<< /Author (Writer) >>", "mixed subjects"))
	svc := Service{Scanner: citationNoScan{t}}
	got, err := svc.CitationWithOptions(t.Context(), root, imp.AssetID, CitationOptions{IncludePackage: true})
	if err == nil || got.Status != "unavailable" || got.PackageVerified || got.PackageStatus != "" ||
		got.Metadata != nil || got.MetadataSHA256 != "" || len(got.CSLJSON)+len(got.Fields)+len(got.UnknownFields) != 0 {
		t.Fatalf("mixed PDF subjects produced a citation: %+v, %v", got, err)
	}
	journal, err := svc.Citation(t.Context(), root, imp.AssetID)
	if err != nil || len(journal.CSLJSON) != 1 || len(journal.CSLJSON[0].Author) != 0 || journal.CSLJSON[0].Publisher != "" || journal.PackageVerified {
		t.Fatalf("journal-only PDF citation: %+v, %v", journal, err)
	}
}
