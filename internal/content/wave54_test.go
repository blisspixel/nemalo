package content

import (
	"context"
	"testing"
)

func TestWave54HeadScriptRejectedAndTarjanCycles(t *testing.T) {
	ctx := context.Background()
	headScript := []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><head><title/><script>evil()</script></head><body><p>Book text</p></body></html>`)
	if _, err := extractDocument(ctx, headScript, 0); err == nil {
		t.Fatal("expected <script> inside <head> to be rejected by extractDocument")
	}
	for _, doc := range []string{
		`<html xmlns="http://www.w3.org/1999/xhtml"><head><a href="vbscript:evil()"/></head><body><p>Book text</p></body></html>`,
		`<html xmlns="http://www.w3.org/1999/xhtml"><head><a href="data:text/html,evil"/></head><body><p>Book text</p></body></html>`,
		`<html xmlns="http://www.w3.org/1999/xhtml"><body><a href="vbscript:evil()">bad</a></body></html>`,
		`<html xmlns="http://www.w3.org/1999/xhtml"><body><a href="da&#x09;ta:text/html,evil">bad</a></body></html>`,
	} {
		if _, err := extractDocument(ctx, []byte(doc), 0); err == nil {
			t.Fatalf("expected active URL in %s to be rejected", doc)
		}
	}

	// Cycle detection via Tarjan SCC: 0/p0 -> 1/p0 -> 0/p0 (cyclic), 0/p0 -> 2/p0 (acyclic).
	lCycle := &Link{Href: "b.xhtml#p0"}
	lAcyclic := &Link{Href: "c.xhtml#p0"}
	docs := []document{
		{
			unit:  Unit{Member: "a.xhtml"},
			parts: []Part{{ID: "id:p0", Parent: "root", Link: lCycle}, {ID: "id:p1", Parent: "root", Link: lAcyclic}},
		},
		{
			unit:  Unit{Member: "b.xhtml"},
			parts: []Part{{ID: "id:p0", Parent: "root", Link: &Link{Href: "a.xhtml#p0"}}},
		},
		{
			unit:  Unit{Member: "c.xhtml"},
			parts: []Part{{ID: "id:p0", Parent: "root"}},
		},
	}
	if err := resolveLinks(ctx, docs); err != nil {
		t.Fatal(err)
	}
	if !lCycle.Cyclic {
		t.Fatal("expected mutually linked parts to be marked cyclic")
	}
	if lAcyclic.Cyclic {
		t.Fatal("expected acyclic link not to be marked cyclic")
	}
}
