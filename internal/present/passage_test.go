package present

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
)

func TestPassageHitPrintsTheReadCommand(t *testing.T) {
	asset := "sha256:" + strings.Repeat("ab", 32)
	cursor := "eyJ+"
	r := app.PassageResult{
		Status: "matches_found", Query: "universally acknowledged",
		Terms:    []string{"universally", "acknowledged"},
		Library:  "/srv/my library",
		Complete: true, Searched: 1,
		Hits: []app.PassageHit{{
			AssetID: asset, Format: "epub", Title: "Pride and Prejudice",
			Representation: "epub-text/2", Excerpt: "universally acknowledged",
			Cursor: cursor, Start: 10, End: 40,
		}},
	}
	got := Passages(r)
	want := "  Next: " + command("nemalo", "content", "read", r.Library, "--root", r.Library, "--asset", asset, "--cursor", cursor)
	if want == "  Next: " || !strings.Contains(got, want+"\n") || strings.Contains(got, "Read with --cursor") {
		t.Fatal(got)
	}
	if !strings.Contains(want, "--asset "+asset) || !strings.Contains(want, "--cursor ") {
		t.Fatal(want)
	}
	r.Hits[0].Cursor = ""
	if strings.Contains(Passages(r), "Next:") {
		t.Fatal("empty cursor named a command")
	}
	r.Hits[0].Cursor = cursor
	r.Library = "bad\npath"
	if refused := Passages(r); strings.Contains(refused, "Next:") || strings.Contains(refused, "Read with") {
		t.Fatal(refused)
	}
}
