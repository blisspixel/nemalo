package present

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave36CitationBibTeXAndRISEscapingWithPackageFields(t *testing.T) {
	r := app.CitationResult{
		SchemaVersion:   1,
		Schema:          "nemalo-citation/1",
		Status:          "declared_metadata",
		PackageVerified: true,
		PackageStatus:   "verified_epub_package",
		MetadataSHA256:  strings.Repeat("b", 64),
		Metadata: &library.HoldingMetadata{
			AssetID:    "sha256:" + strings.Repeat("a", 64),
			LibraryID:  "library:" + strings.Repeat("1", 32),
			ByteStatus: "not_revalidated",
		},
		CSLJSON: []app.CSLItem{{
			ID:        "sha256:" + strings.Repeat("a", 64),
			Type:      "document",
			Title:     "Title {with} % # & _ $ ~ ^ \\",
			Author:    []app.CSLName{{Literal: "Doe, Jane\nTY  - JOUR"}, {Literal: "Roe & Co."}},
			Editor:    []app.CSLName{{Literal: "Ed #1"}},
			Issued:    &app.CSLDate{DateParts: [][]int{{1813, 1, 28}}},
			Publisher: "Press_Name {100%}",
		}},
		UnknownFields: []string{"edition", "type"},
	}

	human := Citation(r)
	if !strings.Contains(human, "Package metadata: verified epub package") || !strings.Contains(human, "Bytes: not revalidated") {
		t.Fatalf("unexpected human citation output:\n%s", human)
	}

	bib := CitationBibTeX(r)
	for _, want := range []string{
		"@misc{nemalo_aaaaaaaaaaaa,",
		`author = {Doe, Jane TY - JOUR and Roe \& Co.},`,
		`editor = {Ed \#1},`,
		`year = {1813},`,
		`month = {1},`,
		`publisher = {Press\_Name \{100\%\}},`,
		`\textbackslash{}`,
	} {
		if !strings.Contains(bib, want) {
			t.Fatalf("BibTeX missing %q:\n%s", want, bib)
		}
	}

	ris := CitationRIS(r)
	for _, want := range []string{
		"TY  - GEN\n",
		"AU  - Doe, Jane TY - JOUR\n",
		"AU  - Roe & Co.\n",
		"ED  - Ed #1\n",
		"PY  - 1813\n",
		"DA  - 1813/01/28/\n",
		"PB  - Press_Name {100%}\n",
		"ER  - \n",
	} {
		if !strings.Contains(ris, want) {
			t.Fatalf("RIS missing %q:\n%s", want, ris)
		}
	}
	if strings.Count(ris, "TY  - ") != 1 {
		t.Fatalf("injected RIS TY tag escaped containment:\n%s", ris)
	}
}
