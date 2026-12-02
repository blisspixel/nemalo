package content

import (
	"strings"
	"testing"
	"unicode/utf8"
)

func TestParsePassageQueryRejectsOperatorsAndKeepsTheFirstSpelling(t *testing.T) {
	trimmed, terms, err := ParsePassageQuery("  Art art  İstanbul ")
	if err != nil || trimmed != "Art art  İstanbul" || len(terms) != 2 || terms[0] != "Art" || terms[1] != "İstanbul" {
		t.Fatal(trimmed, terms, err)
	}
	for _, query := range []string{"", "   ", "well-known", "hello,", "../x", "$(rm)", "a\x00b", string([]byte{0xff}), strings.Repeat("a", 1001)} {
		if _, _, err = ParsePassageQuery(query); err == nil {
			t.Fatal("accepted", query)
		}
	}
	if _, terms, err = ParsePassageQuery(strings.Repeat("a", 1000)); err != nil || len(terms) != 1 {
		t.Fatal(terms, err)
	}
}

func TestMatchPassageUsesOriginalBytesAndSimpleFold(t *testing.T) {
	city := "The city is İstanbul today."
	got, ok := MatchPassage(city, []string{"İstanbul"})
	if !ok || city[got.Start:got.End] != "İstanbul" || !strings.Contains(got.Excerpt, "İstanbul") {
		t.Fatal(got, ok)
	}
	// Unicode simple case fold leaves U+0130 unchanged. It is not the Turkic fold.
	if _, ok = MatchPassage(city, []string{"istanbul"}); ok {
		t.Fatal("simple fold mapped İ to i")
	}
	if _, ok = MatchPassage("The city is Istanbul today.", []string{"istanbul"}); !ok {
		t.Fatal("I did not match i")
	}
	if _, ok = MatchPassage("Drink Café now", []string{"café"}); !ok {
		t.Fatal("folded letter was missed")
	}
	if _, ok = MatchPassage("Drink Cafe now", []string{"Café"}); ok {
		t.Fatal("mark stripping matched")
	}
	if _, ok = MatchPassage("eine Straße", []string{"strasse"}); ok {
		t.Fatal("full case fold matched")
	}
	if _, ok = MatchPassage("eine Straße", []string{"straße"}); !ok {
		t.Fatal("simple fold missed")
	}
	if _, ok = MatchPassage("an article", []string{"art"}); ok {
		t.Fatal("partial word matched")
	}
	well, ok := MatchPassage("the well-known bay", []string{"well", "known"})
	if !ok || well.Excerpt != "the well-known bay" {
		t.Fatal(well, ok)
	}
	if _, ok = MatchPassage("red fish", []string{"blue", "red"}); ok {
		t.Fatal("missing term matched")
	}
	both, ok := MatchPassage("blue water and red fish", []string{"red", "blue"})
	if !ok || both.Excerpt[both.Start-both.ExcerptStart:both.End-both.ExcerptStart] != "blue water and red" {
		t.Fatal(both, ok)
	}
}

func TestPassageExcerptClipsAWideSpanAndStaysOnRuneBoundaries(t *testing.T) {
	text := strings.Repeat("a", 200) + " kelpwort " + strings.Repeat("b", 200)
	got, ok := MatchPassage(text, []string{"kelpwort"})
	if !ok || got.Excerpt != text[got.ExcerptStart:got.ExcerptEnd] || len(got.Excerpt) > passageExcerptLimit || !utf8.ValidString(got.Excerpt) {
		t.Fatal(got, ok)
	}
	if got.ExcerptStart > got.Start || got.ExcerptEnd < got.End {
		t.Fatal("short span was clipped", got)
	}
	wide := "alpha " + strings.Repeat("m", 300) + " omega"
	got, ok = MatchPassage(wide, []string{"alpha", "omega"})
	if !ok || got.End-got.Start <= passageExcerptLimit || got.ExcerptStart != got.Start || len(got.Excerpt) > passageExcerptLimit || !strings.HasPrefix(got.Excerpt, "alpha") {
		t.Fatal(got, ok)
	}
	if !utf8.ValidString(got.Excerpt) || wide[got.ExcerptStart:got.ExcerptEnd] != got.Excerpt {
		t.Fatal("excerpt left the original bytes")
	}
	// The span itself remains the real distance between the terms.
	if wide[got.Start:got.End] != wide[strings.Index(wide, "alpha"):strings.Index(wide, "omega")+len("omega")] {
		t.Fatal(wide[got.Start:got.End])
	}
}

func TestTextCursorNamesTheTextRepresentation(t *testing.T) {
	id := "sha256:" + strings.Repeat("ab", 32)
	token, err := TextCursor(id, "epub-text/2", id, 3, 9)
	if err != nil {
		t.Fatal(err)
	}
	c, err := parseCursor(token)
	if err != nil || c.Representation != "epub-text/2" || c.Extractor != TextExtractorV2 || c.Unit != 3 || c.Offset != 9 || c.RepresentationID != id {
		t.Fatal(c, err)
	}
	pdf, err := TextCursor(id, "pdf-text/1", id, 0, 0)
	if err != nil {
		t.Fatal(err)
	}
	if c, err = parseCursor(pdf); err != nil || c.Representation != "pdf-text/1" {
		t.Fatal(c, err)
	}
	if _, err = TextCursor(id, "mpeg-audio/1", id, 0, 0); err == nil {
		t.Fatal("audio cursor")
	}
	if _, err = TextCursor("sha256:abcd", "epub-text/2", id, 0, 0); err == nil {
		t.Fatal("short id")
	}
}
