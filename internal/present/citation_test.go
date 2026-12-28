package present

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
)

func TestCitationKeepsLiteralNamesAndTranslatorRoles(t *testing.T) {
	res := app.CitationResult{CSLJSON: []app.CSLItem{{
		Author:     []app.CSLName{{Literal: "Ink AND Tide"}, {Literal: "Sand"}},
		Editor:     []app.CSLName{{Literal: "A\tand\nB"}},
		Translator: []app.CSLName{{Literal: "First & Co."}, {Literal: "Sea {and} Wind\nAU  - Inserted"}},
	}}}
	bib := CitationBibTeX(res)
	for _, want := range []string{
		`author = {{Ink AND Tide} and Sand},`,
		`editor = {{A and B}},`,
		`translator = {First \& Co. and Sea \{and\} Wind AU - Inserted},`,
	} {
		if !strings.Contains(bib, want) {
			t.Errorf("missing %q in %s", want, bib)
		}
	}
	ris := CitationRIS(res)
	if !strings.Contains(ris, "N1  - Recorded Nemalo declarations only; Translator: First & Co.; Translator: Sea {and} Wind AU - Inserted\n") ||
		strings.Count(ris, "\nAU  - ") != 2 || strings.Count(ris, "\nED  - ") != 1 {
		t.Errorf("unexpected RIS credits: %s", ris)
	}
}

func TestCitationBibTeXAndRISExport(t *testing.T) {
	res := app.CitationResult{
		SchemaVersion:  1,
		Schema:         "nemalo-citation/1",
		Status:         "declared_metadata",
		MetadataSHA256: "abcdef0123456789",
		CSLJSON: []app.CSLItem{{
			ID:       "sha256:0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef",
			Type:     "document",
			Title:    "Notes on {A} & B_1 % # $ ^ ~ \\\nER  - \nTY  - BOOK",
			Language: "en",
			ISBN:     "9780306406157",
			DOI:      "10.123/example_1",
		}},
		UnknownFields: []string{"URL", "author", "edition", "issued", "publisher", "type"},
	}

	bib := CitationBibTeX(res)
	if !strings.HasPrefix(bib, "% Recorded Nemalo declarations only") || !strings.Contains(bib, "@misc{nemalo_0123456789ab,\n") {
		t.Fatalf("unexpected BibTeX header/key:\n%s", bib)
	}
	for _, want := range []string{
		`title = {Notes on \{A\} \& B\_1 \% \# \$ \textasciicircum{} \textasciitilde{} \textbackslash{} ER - TY - BOOK}`,
		`language = {en}`,
		`isbn = {9780306406157}`,
		`doi = {10.123/example\_1}`,
		`note = {Nemalo asset sha256:0123456789abcdef`,
	} {
		if !strings.Contains(bib, want) {
			t.Fatalf("BibTeX missing %q:\n%s", want, bib)
		}
	}
	for _, forbidden := range []string{"author =", "year =", "publisher ="} {
		if strings.Contains(bib, forbidden) {
			t.Fatalf("BibTeX invented unknown field %q:\n%s", forbidden, bib)
		}
	}

	ris := CitationRIS(res)
	lines := strings.Split(strings.TrimSuffix(ris, "\n"), "\n")
	if len(lines) != 8 || lines[0] != "TY  - GEN" || lines[len(lines)-1] != "ER  - " {
		t.Fatalf("unexpected RIS line structure (possible tag injection):\n%s", ris)
	}
	for _, want := range []string{
		"ID  - sha256:0123456789abcdef",
		`TI  - Notes on {A} & B_1 % # $ ^ ~ \ ER - TY - BOOK`,
		"LA  - en",
		"SN  - 9780306406157",
		"DO  - 10.123/example_1",
		"N1  - Recorded Nemalo declarations only",
	} {
		if !strings.Contains(ris, want) {
			t.Fatalf("RIS missing %q:\n%s", want, ris)
		}
	}

	// Empty CSLJSON falls back to plain Citation output without panicking.
	empty := app.CitationResult{Status: "unavailable"}
	if !strings.Contains(CitationBibTeX(empty), "Citation:") || !strings.Contains(CitationRIS(empty), "Citation:") {
		t.Fatal("empty CSLJSON did not fall back cleanly")
	}
	if got := bibtexKey("non-hex"); got != "nemalo_unknown" {
		t.Fatalf("bibtexKey(non-hex) = %q", got)
	}
}
