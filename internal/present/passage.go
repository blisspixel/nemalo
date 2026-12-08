package present

import (
	"fmt"
	"strings"

	"github.com/blisspixel/nemalo/internal/app"
)

// Passages renders one page of a library passage search. Excerpts are
// collapsed to one safe row here. --json keeps the exact extracted bytes.
func Passages(r app.PassageResult) string {
	return PassagesFor(r, app.PassageRequest{})
}

// PassagesFor renders one page of a library passage search, including any
// active selection filters from req in the continuation command so the printed
// command stays valid against the bound selection.
func PassagesFor(r app.PassageResult, req app.PassageRequest) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Passage search: %s\n", words(r.Status))
	field(&b, "Query", Line(r.Query))
	field(&b, "Terms", list(r.Terms))
	field(&b, "Library", Exact(r.Library))
	if r.Complete {
		b.WriteString("Complete: yes\n")
	} else {
		b.WriteString("Complete: no\n")
	}
	fmt.Fprintf(&b, "Searched: %d\n", r.Searched)
	fmt.Fprintf(&b, "Deferred: %d\n", r.Deferred)
	if r.LanguageUnknown > 0 {
		fmt.Fprintf(&b, "Language unknown: %d\n", r.LanguageUnknown)
	}
	fmt.Fprintf(&b, "Hits: %d\n", len(r.Hits))
	for i, h := range r.Hits {
		fmt.Fprintf(&b, "\nHit %d: %s\n", i+1, firstNonEmpty(Line(h.Title), Line(h.AssetID)))
		field(&b, "  Asset", Line(h.AssetID))
		field(&b, "  Format", Line(h.Format))
		field(&b, "  Representation", Line(h.Representation))
		where := fmt.Sprintf("unit %d", h.Unit)
		if h.Representation == "pdf-text/1" {
			where = fmt.Sprintf("page index %d, label %s", h.Unit, pageLabel(h.PageLabel))
		}
		fmt.Fprintf(&b, "  %s | bytes %d..%d\n", where, h.Start, h.End)
		field(&b, "  Excerpt", Line(h.Excerpt))
		// A bare cursor is not a command: content read also needs the catalog,
		// root, and asset. Quote the whole line the same way as other next steps.
		if h.Cursor != "" {
			if c := command("nemalo", "content", "read", r.Library, "--root", r.Library, "--asset", h.AssetID, "--cursor", h.Cursor); c != "" {
				b.WriteString("  Next: " + c + "\n")
			}
		}
	}
	if len(r.Coverage) > 0 {
		b.WriteString("\nCoverage:\n")
		for _, c := range r.Coverage {
			name := Line(c.AssetID)
			if name == "" {
				name = "not held"
			}
			if c.Format != "" {
				name += " " + Line(c.Format)
			}
			line := words(c.Outcome)
			if c.Detail != "" {
				line += " (" + words(c.Detail) + ")"
			}
			fmt.Fprintf(&b, "  %s: %s\n", name, line)
		}
	}
	notes(&b, "Limitation", r.Limitations)
	if r.Continuation != "" {
		args := []string{"nemalo", "content", "search", "--library", r.Library, "--query", r.Query}
		if req.Format != "" && req.Format != "all" {
			args = append(args, "--format", req.Format)
		}
		if req.Status != "" && req.Status != "all" {
			args = append(args, "--status", req.Status)
		}
		if req.Language != "" {
			args = append(args, "--language", req.Language)
		}
		if req.Collection != "" {
			args = append(args, "--collection", req.Collection)
		}
		for _, id := range req.Holdings {
			if id != "" {
				args = append(args, "--holding", id)
			}
		}
		args = append(args, "--cursor", r.Continuation)
		if req.Library != "" {
			if c := command(args...); c != "" {
				fmt.Fprintf(&b, "Continue with: %s\n", c)
				return b.String()
			}
		}
		fmt.Fprintf(&b, "Continue with: --cursor %s\n", Line(r.Continuation))
	}
	return b.String()
}
