package present

import (
	"fmt"
	"strings"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/textsafe"
)

func Citation(r app.CitationResult) string {
	var b strings.Builder
	field(&b, "Citation", words(r.Status))
	if r.PackageStatus != "" {
		field(&b, "Package metadata", words(r.PackageStatus))
	}
	field(&b, "Metadata SHA-256", Line(r.MetadataSHA256))
	if r.Metadata != nil {
		field(&b, "Asset", Line(r.Metadata.AssetID))
		field(&b, "Library", Line(r.Metadata.LibraryID))
		field(&b, "Bytes", words(r.Metadata.ByteStatus))
	}
	if len(r.CSLJSON) > 0 {
		if data, err := textsafe.MarshalJSON(r.CSLJSON, true); err == nil {
			b.WriteString("CSL-JSON item array:\n")
			b.Write(data)
			b.WriteByte('\n')
		}
	}
	if len(r.UnknownFields) > 0 {
		field(&b, "Unknown fields", Line(strings.Join(r.UnknownFields, ", ")))
	}
	if r.Accessibility != nil {
		if len(r.Accessibility.ConformsTo) > 0 {
			field(&b, "Accessibility conforms to", Line(strings.Join(r.Accessibility.ConformsTo, ", ")))
		}
		if len(r.Accessibility.AccessModes) > 0 {
			field(&b, "Accessibility modes", Line(strings.Join(r.Accessibility.AccessModes, ", ")))
		}
		if len(r.Accessibility.AccessModesSufficient) > 0 {
			field(&b, "Accessibility sufficient", Line(strings.Join(r.Accessibility.AccessModesSufficient, ", ")))
		}
		if len(r.Accessibility.Features) > 0 {
			field(&b, "Accessibility features", Line(strings.Join(r.Accessibility.Features, ", ")))
		}
		if len(r.Accessibility.Hazards) > 0 {
			field(&b, "Accessibility hazards", Line(strings.Join(r.Accessibility.Hazards, ", ")))
		}
		if r.Accessibility.Summary != "" {
			field(&b, "Accessibility summary", Line(r.Accessibility.Summary))
		}
		if len(r.Accessibility.CertifiedBy) > 0 {
			field(&b, "Accessibility certified by", Line(strings.Join(r.Accessibility.CertifiedBy, ", ")))
		}
	}
	for _, f := range r.Fields {
		if f.Status == "ambiguous" {
			fmt.Fprintf(&b, "Ambiguous %s: %s\n", Line(f.Field), Line(strings.Join(f.Candidates, " | ")))
		}
	}
	for _, limit := range r.Limitations {
		fmt.Fprintf(&b, "Limit: %s\n", Line(limit))
	}
	if r.Metadata != nil {
		if data, err := textsafe.MarshalJSON(r, true); err == nil {
			b.WriteString("Portable citation with provenance and uncertainty (JSON):\n")
			b.Write(data)
			b.WriteByte('\n')
		}
	}
	return b.String()
}

// CitationBibTeX formats only unambiguous recorded declarations from r.CSLJSON
// as a generic @misc BibTeX entry without inventing author, year, publisher,
// or bibliographic type. Untrusted strings are single-lined and TeX-escaped.
func CitationBibTeX(r app.CitationResult) string {
	if len(r.CSLJSON) == 0 {
		return Citation(r)
	}
	item := r.CSLJSON[0]
	var b strings.Builder
	b.WriteString("% Recorded Nemalo declarations only; unknown fields omitted.\n")
	fmt.Fprintf(&b, "@misc{%s,\n", bibtexKey(item.ID))
	writeBibTeXNames(&b, "author", item.Author)
	writeBibTeXNames(&b, "editor", item.Editor)
	writeBibTeXNames(&b, "translator", item.Translator)
	if item.Title != "" {
		fmt.Fprintf(&b, "  title = {%s},\n", bibtexEscape(item.Title))
	}
	if item.Issued != nil && len(item.Issued.DateParts) > 0 && len(item.Issued.DateParts[0]) > 0 {
		dp := item.Issued.DateParts[0]
		fmt.Fprintf(&b, "  year = {%d},\n", dp[0])
		if len(dp) >= 2 {
			fmt.Fprintf(&b, "  month = {%d},\n", dp[1])
		}
		// Keep the classic fields and preserve day precision for readers
		// that understand the BibLaTeX date field.
		if len(dp) == 3 {
			fmt.Fprintf(&b, "  date = {%04d-%02d-%02d},\n", dp[0], dp[1], dp[2])
		}
	}
	if item.Publisher != "" {
		fmt.Fprintf(&b, "  publisher = {%s},\n", bibtexEscape(item.Publisher))
	}
	if item.Language != "" {
		fmt.Fprintf(&b, "  language = {%s},\n", bibtexEscape(item.Language))
	}
	if item.ISBN != "" {
		fmt.Fprintf(&b, "  isbn = {%s},\n", bibtexEscape(item.ISBN))
	}
	if item.DOI != "" {
		fmt.Fprintf(&b, "  doi = {%s},\n", bibtexEscape(item.DOI))
	}
	note := "Nemalo asset " + item.ID
	if r.MetadataSHA256 != "" {
		note += "; metadata sha256 " + r.MetadataSHA256
	}
	if len(r.UnknownFields) > 0 {
		note += "; unknown fields: " + strings.Join(r.UnknownFields, ", ")
	}
	fmt.Fprintf(&b, "  note = {%s}\n", bibtexEscape(note))
	b.WriteString("}\n")
	return b.String()
}

func writeBibTeXNames(b *strings.Builder, field string, names []app.CSLName) {
	if len(names) == 0 {
		return
	}
	parts := make([]string, len(names))
	for i, name := range names {
		part := bibtexEscape(name.Literal)
		// Protect literal names containing the BibTeX name separator.
		// Escape source braces before adding the grouping braces.
		if strings.Contains(" "+strings.ToLower(part)+" ", " and ") {
			part = "{" + part + "}"
		}
		parts[i] = part
	}
	fmt.Fprintf(b, "  %s = {%s},\n", field, strings.Join(parts, " and "))
}

// CitationRIS formats only unambiguous recorded declarations from r.CSLJSON as
// a generic RIS record (TY - GEN) without inventing unknown fields. All values
// are collapsed to single escaped lines so source text cannot inject RIS tags.
func CitationRIS(r app.CitationResult) string {
	if len(r.CSLJSON) == 0 {
		return Citation(r)
	}
	item := r.CSLJSON[0]
	var b strings.Builder
	b.WriteString("TY  - GEN\n")
	fmt.Fprintf(&b, "ID  - %s\n", Line(item.ID))
	for _, a := range item.Author {
		fmt.Fprintf(&b, "AU  - %s\n", Line(a.Literal))
	}
	for _, e := range item.Editor {
		fmt.Fprintf(&b, "ED  - %s\n", Line(e.Literal))
	}
	if item.Title != "" {
		fmt.Fprintf(&b, "TI  - %s\n", Line(item.Title))
	}
	if item.Issued != nil && len(item.Issued.DateParts) > 0 && len(item.Issued.DateParts[0]) > 0 {
		dp := item.Issued.DateParts[0]
		switch len(dp) {
		case 1:
			fmt.Fprintf(&b, "PY  - %04d\n", dp[0])
		case 2:
			fmt.Fprintf(&b, "PY  - %04d\n", dp[0])
			fmt.Fprintf(&b, "DA  - %04d/%02d//\n", dp[0], dp[1])
		default:
			fmt.Fprintf(&b, "PY  - %04d\n", dp[0])
			fmt.Fprintf(&b, "DA  - %04d/%02d/%02d/\n", dp[0], dp[1], dp[2])
		}
	}
	if item.Publisher != "" {
		fmt.Fprintf(&b, "PB  - %s\n", Line(item.Publisher))
	}
	if item.Language != "" {
		fmt.Fprintf(&b, "LA  - %s\n", Line(item.Language))
	}
	if item.ISBN != "" {
		fmt.Fprintf(&b, "SN  - %s\n", Line(item.ISBN))
	}
	if item.DOI != "" {
		fmt.Fprintf(&b, "DO  - %s\n", Line(item.DOI))
	}
	b.WriteString("N1  - Recorded Nemalo declarations only")
	// Keep the role explicit in the generic RIS record without assigning
	// authorship or editorship to a translator.
	for _, translator := range item.Translator {
		b.WriteString("; Translator: ")
		b.WriteString(Line(translator.Literal))
	}
	if r.MetadataSHA256 != "" {
		b.WriteString("; metadata sha256 ")
		b.WriteString(Line(r.MetadataSHA256))
	}
	if len(r.UnknownFields) > 0 {
		b.WriteString("; unknown fields: ")
		b.WriteString(Line(strings.Join(r.UnknownFields, ", ")))
	}
	b.WriteString("\nER  - \n")
	return b.String()
}

func bibtexKey(assetID string) string {
	raw := strings.TrimPrefix(strings.ToLower(strings.TrimSpace(assetID)), "sha256:")
	if raw == "" || len(raw) > 64 {
		return "nemalo_unknown"
	}
	for i := 0; i < len(raw); i++ {
		c := raw[i]
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') {
			return "nemalo_unknown"
		}
	}
	if len(raw) > 12 {
		raw = raw[:12]
	}
	return "nemalo_" + raw
}

func bibtexEscape(s string) string {
	clean := Line(s)
	var b strings.Builder
	b.Grow(len(clean))
	for _, r := range clean {
		switch r {
		case '\\':
			b.WriteString(`\textbackslash{}`)
		case '{':
			b.WriteString(`\{`)
		case '}':
			b.WriteString(`\}`)
		case '%':
			b.WriteString(`\%`)
		case '#':
			b.WriteString(`\#`)
		case '&':
			b.WriteString(`\&`)
		case '_':
			b.WriteString(`\_`)
		case '$':
			b.WriteString(`\$`)
		case '~':
			b.WriteString(`\textasciitilde{}`)
		case '^':
			b.WriteString(`\textasciicircum{}`)
		default:
			b.WriteRune(r)
		}
	}
	return b.String()
}
