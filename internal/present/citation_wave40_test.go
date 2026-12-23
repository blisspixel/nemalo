package present

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave40CitationPresentsAccessibilityAndPDFPackage(t *testing.T) {
	r := app.CitationResult{
		SchemaVersion:   1,
		Schema:          "nemalo-citation/1",
		Status:          "declared_metadata",
		PackageVerified: true,
		PackageStatus:   "verified_epub_package",
		MetadataSHA256:  strings.Repeat("b", 64),
		Accessibility: &assessment.EPUBAccessibilityMetadata{
			ConformsTo:            []string{"EPUB-A11Y-11_WCAG-21-AA"},
			AccessModes:           []string{"textual", "visual"},
			AccessModesSufficient: []string{"textual"},
			Features:              []string{"alternativeText", "structuralNavigation"},
			Hazards:               []string{"none"},
			Summary:               "Structured\n\u202esummary text.",
			CertifiedBy:           []string{"Cert\x07Body"},
		},
		Metadata: &library.HoldingMetadata{
			AssetID:    "sha256:" + strings.Repeat("a", 64),
			LibraryID:  "library:" + strings.Repeat("1", 32),
			ByteStatus: "not_revalidated",
		},
		CSLJSON: []app.CSLItem{{
			ID:     "sha256:" + strings.Repeat("a", 64),
			Type:   "document",
			Title:  "Accessible Manual",
			Author: []app.CSLName{{Literal: "Ada Lovelace"}},
		}},
		UnknownFields: []string{"edition", "type"},
	}

	out := Citation(r)
	for _, want := range []string{
		"Accessibility conforms to: EPUB-A11Y-11_WCAG-21-AA",
		"Accessibility modes: textual, visual",
		"Accessibility sufficient: textual",
		"Accessibility features: alternativeText, structuralNavigation",
		"Accessibility hazards: none",
		"Accessibility summary: Structured",
		"Accessibility certified by: Cert",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("missing %q in:\n%s", want, out)
		}
	}
	if strings.ContainsRune(out, '\u202e') || strings.ContainsRune(out, '\x07') {
		t.Fatalf("unsafe control/BiDi character survived present.Citation:\n%q", out)
	}

	pdfRes := app.CitationResult{
		SchemaVersion:   1,
		Schema:          "nemalo-citation/1",
		Status:          "declared_metadata",
		PackageVerified: true,
		PackageStatus:   "verified_pdf_package",
		MetadataSHA256:  strings.Repeat("c", 64),
		Metadata: &library.HoldingMetadata{
			AssetID:    "sha256:" + strings.Repeat("d", 64),
			LibraryID:  "library:" + strings.Repeat("2", 32),
			ByteStatus: "not_revalidated",
		},
		CSLJSON: []app.CSLItem{{
			ID:        "sha256:" + strings.Repeat("d", 64),
			Type:      "document",
			Title:     "Spec",
			Author:    []app.CSLName{{Literal: "Jane Austen"}},
			Issued:    &app.CSLDate{DateParts: [][]int{{1813, 1, 28}}},
			Publisher: "Murray",
		}},
	}
	if human := Citation(pdfRes); !strings.Contains(human, "Package metadata: verified pdf package") {
		t.Fatalf("PDF human citation missing package status:\n%s", human)
	}
	if bib := CitationBibTeX(pdfRes); !strings.Contains(bib, "author = {Jane Austen}") || !strings.Contains(bib, "publisher = {Murray}") {
		t.Fatalf("PDF BibTeX unexpected:\n%s", bib)
	}
	if ris := CitationRIS(pdfRes); !strings.Contains(ris, "AU  - Jane Austen") || !strings.Contains(ris, "PB  - Murray") {
		t.Fatalf("PDF RIS unexpected:\n%s", ris)
	}
}
