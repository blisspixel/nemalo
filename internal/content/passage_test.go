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

func TestPassageSearchMultilingualNFCGraphemesAndUnspacedScripts(t *testing.T) {
	// NFD and NFC canonical equivalence in both directions, keeping original byte spans.
	nfdCafe := "Drink cafe\u0301 now."
	if _, ok := MatchPassage(nfdCafe, []string{"cafe"}); ok {
		t.Fatal("accentless query matched NFD café")
	}
	got, ok := MatchPassage(nfdCafe, []string{"caf\u00e9"})
	if !ok || nfdCafe[got.Start:got.End] != "cafe\u0301" {
		t.Fatalf("NFC query missed NFD café: got=%+v ok=%v", got, ok)
	}
	if _, ok := MatchPassage("e\u0301tude", []string{"tude"}); ok {
		t.Fatal("partial word matched after NFD combining mark")
	}

	// Combining marks are accepted inside query words (not at start).
	if _, _, err := ParsePassageQuery("\u0301abc"); err == nil {
		t.Fatal("leading combining mark accepted")
	}
	_, hindiTerms, err := ParsePassageQuery("देश")
	if err != nil || len(hindiTerms) != 1 || hindiTerms[0] != "देश" {
		t.Fatalf("Hindi query refused: terms=%v err=%v", hindiTerms, err)
	}
	hindiText := "भारत एक विशाल देश है"
	if got, ok := MatchPassage(hindiText, hindiTerms); !ok || hindiText[got.Start:got.End] != "देश" {
		t.Fatalf("Hindi word missed: got=%+v ok=%v", got, ok)
	}
	if _, ok := MatchPassage(hindiText, []string{"श"}); ok {
		t.Fatal("single Devanagari consonant matched inside word")
	}
	if _, ok := MatchPassage("الْكِتَابُ", []string{"ك"}); ok {
		t.Fatal("single Arabic consonant matched inside vocalized word")
	}

	// Unspaced scripts (Han, Kana, Thai) match without requiring whole clauses.
	jp := "吾輩は猫である。名前はまだ無い。"
	if got, ok := MatchPassage(jp, []string{"猫"}); !ok || jp[got.Start:got.End] != "猫" {
		t.Fatalf("Japanese single character missed: got=%+v ok=%v", got, ok)
	}
	zh := "人之初，性本善。"
	if got, ok := MatchPassage(zh, []string{"善"}); !ok || zh[got.Start:got.End] != "善" {
		t.Fatalf("Chinese single character missed: got=%+v ok=%v", got, ok)
	}
	th := "ภาษาไทย"
	if got, ok := MatchPassage(th, []string{"ไทย"}); !ok || th[got.Start:got.End] != "ไทย" {
		t.Fatalf("Thai word missed: got=%+v ok=%v", got, ok)
	}
}

func TestPassageSearchMinimalCoveringWindow(t *testing.T) {
	// First occurrence of "lady" is far from "catherine", while a later pair
	// sits together inside a 240-byte excerpt.
	text := "A lady walked in. " + strings.Repeat("filler words here. ", 20) + "Then lady catherine spoke clearly."
	got, ok := MatchPassage(text, []string{"lady", "catherine"})
	if !ok {
		t.Fatal("expected match")
	}
	if text[got.Start:got.End] != "lady catherine" {
		t.Fatalf("span = %q, want %q", text[got.Start:got.End], "lady catherine")
	}
	if !strings.Contains(got.Excerpt, "lady") || !strings.Contains(got.Excerpt, "catherine") {
		t.Fatalf("excerpt missing terms: %q", got.Excerpt)
	}
}

func TestPassageSearchWave6Regressions(t *testing.T) {
	// Mixed unspaced + Latin/digit boundaries must match cleanly.
	for _, tc := range []struct {
		text, query, want string
	}{
		{"2024年の東京は晴れた", "2024", "2024"},
		{"2024年の東京は晴れた", "東京", "東京"},
		{"第1章の始まり", "1", "1"},
		{"PDFファイルを読む", "PDF", "PDF"},
		{"熱いコーヒーを飲む", "コーヒー", "コーヒー"},
	} {
		_, terms, err := ParsePassageQuery(tc.query)
		if err != nil {
			t.Fatalf("ParsePassageQuery(%q) err = %v", tc.query, err)
		}
		got, ok := MatchPassage(tc.text, terms)
		if !ok || tc.text[got.Start:got.End] != tc.want {
			t.Fatalf("MatchPassage(%q, %q) = %+v, %v; want %q", tc.text, tc.query, got, ok, tc.want)
		}
	}

	// An orphaned combining mark after a newline must not block a word boundary.
	orphaned := "line1\n\u0301hello world"
	if got, ok := MatchPassage(orphaned, []string{"hello"}); !ok || orphaned[got.Start:got.End] != "hello" {
		t.Fatalf("orphaned combining mark blocked match: %+v %v", got, ok)
	}

	// Queries with more than 32 distinct terms are rejected.
	var many []string
	for i := 0; i < 33; i++ {
		many = append(many, "w"+strings.Repeat("a", i+1))
	}
	if _, _, err := ParsePassageQuery(strings.Join(many, " ")); err == nil {
		t.Fatal("query with 33 distinct terms was accepted")
	}

	// Excerpt clipping stays on grapheme boundaries (never splits combining marks).
	combining := "start " + strings.Repeat("e\u0301", 120) + " end"
	got, ok := MatchPassage(combining, []string{"start", "end"})
	if !ok || len(got.Excerpt) > passageExcerptLimit {
		t.Fatalf("combining excerpt failed: %+v %v", got, ok)
	}
	if strings.HasSuffix(got.Excerpt, "e") {
		t.Fatalf("excerpt split base letter from combining mark: %q", got.Excerpt[len(got.Excerpt)-10:])
	}
	// Single-case precomposed characters (e.g. T+U+0308 vs U+1E97, H+U+0331 vs U+1E96)
	// must match case-insensitively under canonical equivalence.
	if got, ok := MatchPassage("T\u0308est word", []string{"\u1e97est"}); !ok || got.Start != 0 {
		t.Fatalf("single-case precomposed T+diaeresis missed: %+v %v", got, ok)
	}
	if got, ok := MatchPassage("H\u0331ello world", []string{"\u1e96ello"}); !ok || got.Start != 0 {
		t.Fatalf("single-case precomposed H+line-below missed: %+v %v", got, ok)
	}
}
