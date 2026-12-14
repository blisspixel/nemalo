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

func TestMatchPassageGraphemeSpanContractAndCanonicalInvariance(t *testing.T) {
	// Issue 121 single-term witness: NFD e+U+0301 [0,3) and NFC é [4,6) both
	// span one grapheme cluster, so earliest-on-tie selects [0,3) with original
	// bytes preserved.
	single := "e\u0301 \u00e9"
	got, ok := MatchPassage(single, []string{"\u00e9"})
	if !ok || got.Start != 0 || got.End != 3 || single[got.Start:got.End] != "e\u0301" || got.Excerpt != single {
		t.Fatalf("single-term witness = %+v, %v; want [0,3)", got, ok)
	}
	reversed := "\u00e9 e\u0301"
	got, ok = MatchPassage(reversed, []string{"e\u0301"})
	if !ok || got.Start != 0 || got.End != 2 || reversed[got.Start:got.End] != "\u00e9" || got.Excerpt != reversed {
		t.Fatalf("reversed single-term witness = %+v, %v; want [0,2)", got, ok)
	}

	// Issue 121 two-term witness: visibly identical text must select the same
	// occurrence whether the first accent is decomposed (NFD) or precomposed (NFC).
	nfdFirst := "e\u0301 x ...... \u00e9 x"
	gotNFD, ok := MatchPassage(nfdFirst, []string{"\u00e9", "x"})
	if !ok || gotNFD.Start != 0 || gotNFD.End != 5 || nfdFirst[gotNFD.Start:gotNFD.End] != "e\u0301 x" || gotNFD.Excerpt != nfdFirst {
		t.Fatalf("two-term NFD witness = %+v, %v; want [0,5)", gotNFD, ok)
	}
	nfcFirst := "\u00e9 x ...... \u00e9 x"
	gotNFC, ok := MatchPassage(nfcFirst, []string{"\u00e9", "x"})
	if !ok || gotNFC.Start != 0 || gotNFC.End != 4 || nfcFirst[gotNFC.Start:gotNFC.End] != "\u00e9 x" || gotNFC.Excerpt != nfcFirst {
		t.Fatalf("two-term NFC witness = %+v, %v; want [0,4)", gotNFC, ok)
	}

	// Grapheme span dominates UTF-8 byte length: "x ab y" is 6 bytes / 6 graphemes,
	// whereas "x e\u0301 y" is 7 bytes / 5 graphemes, so the shorter grapheme span wins.
	graphemeBeatsBytes := "x ab y ...... x e\u0301 y"
	got, ok = MatchPassage(graphemeBeatsBytes, []string{"x", "y"})
	wantStart := strings.LastIndex(graphemeBeatsBytes, "x")
	if !ok || got.Start != wantStart || got.End != len(graphemeBeatsBytes) || graphemeBeatsBytes[got.Start:got.End] != "x e\u0301 y" {
		t.Fatalf("grapheme-over-byte witness = %+v, %v; want [%d,%d)", got, ok, wantStart, len(graphemeBeatsBytes))
	}

	// Explicit no-hit controls.
	for _, tc := range []struct {
		text  string
		terms []string
	}{
		{nfdFirst, []string{"e", "x"}},
		{nfdFirst, []string{"\u00e9", "y"}},
		{single, []string{"e"}},
		{"", []string{"\u00e9"}},
		{single, nil},
	} {
		if span, matched := MatchPassage(tc.text, tc.terms); matched {
			t.Fatalf("unexpected hit for MatchPassage(%q, %q) = %+v", tc.text, tc.terms, span)
		}
	}
}

func bruteMatchPassageGraphemeSpan(text string, terms []string) (int, int, bool) {
	if text == "" || len(terms) == 0 || len(terms) > maxPassageTerms || !utf8.ValidString(text) {
		return 0, 0, false
	}
	clusters := splitClusters(text)
	if len(clusters) == 0 {
		return 0, 0, false
	}
	type occ struct{ start, end int }
	all := make([][]occ, len(terms))
	for ti, term := range terms {
		tc := splitClusters(term)
		if len(tc) == 0 {
			return 0, 0, false
		}
		for i := 0; i+len(tc) <= len(clusters); i++ {
			if leftBoundaryOK(clusters, i, tc[0]) && matchClusters(clusters[i:i+len(tc)], tc) && rightBoundaryOK(clusters, i+len(tc), tc[len(tc)-1]) {
				all[ti] = append(all[ti], occ{start: i, end: i + len(tc)})
			}
		}
		if len(all[ti]) == 0 {
			return 0, 0, false
		}
	}
	haveBest := false
	bestStart, bestEnd := 0, 0
	var search func(ti, curStart, curEnd int)
	search = func(ti, curStart, curEnd int) {
		if ti == len(all) {
			span := curEnd - curStart
			bestSpan := bestEnd - bestStart
			if !haveBest || span < bestSpan || (span == bestSpan && curStart < bestStart) {
				bestStart, bestEnd = curStart, curEnd
				haveBest = true
			}
			return
		}
		for _, o := range all[ti] {
			s, e := o.start, o.end
			if ti > 0 {
				if curStart < s {
					s = curStart
				}
				if curEnd > e {
					e = curEnd
				}
			}
			search(ti+1, s, e)
		}
	}
	search(0, 0, 0)
	if !haveBest {
		return 0, 0, false
	}
	return clusters[bestStart].origStart, clusters[bestEnd-1].origEnd, true
}

func TestMatchPassageMatchesBruteForceReferenceOverTinyUnicodeStrings(t *testing.T) {
	check := func(text string, terms []string) {
		t.Helper()
		wantStart, wantEnd, wantOK := bruteMatchPassageGraphemeSpan(text, terms)
		got, gotOK := MatchPassage(text, terms)
		if gotOK != wantOK {
			t.Fatalf("MatchPassage(%q, %q) ok=%v, want %v (got=%+v)", text, terms, gotOK, wantOK, got)
		}
		if !wantOK {
			return
		}
		if got.Start != wantStart || got.End != wantEnd {
			t.Fatalf("MatchPassage(%q, %q) = [%d,%d) (%q), want [%d,%d) (%q)", text, terms, got.Start, got.End, text[got.Start:got.End], wantStart, wantEnd, text[wantStart:wantEnd])
		}
		if got.Excerpt != text[got.ExcerptStart:got.ExcerptEnd] || len(got.Excerpt) > passageExcerptLimit || !utf8.ValidString(got.Excerpt) {
			t.Fatalf("MatchPassage(%q, %q) invalid excerpt %+v", text, terms, got)
		}
		if got.ExcerptStart > got.Start || (got.End-got.Start <= passageExcerptLimit && got.ExcerptEnd < got.End) {
			t.Fatalf("MatchPassage(%q, %q) excerpt missed span %+v", text, terms, got)
		}
	}

	// Exhaustive spaced-script Unicode token strings (length 1..4) covering
	// NFD vs NFC accents, single-case precomposed folds, multi-cluster tokens,
	// ties, and no-hit controls.
	spacedTokens := []string{"e\u0301", "\u00e9", "x", "ab", "T\u0308", "\u1e97"}
	spacedQueries := [][]string{
		{"\u00e9"},
		{"e\u0301"},
		{"\u00e9", "x"},
		{"x", "e\u0301"},
		{"\u00e9", "ab"},
		{"\u00e9", "x", "\u1e97"},
		{"T\u0308", "x"},
		{"e", "x"}, // no-hit control: missing accent
	}
	for length := 1; length <= 4; length++ {
		parts := make([]string, length)
		var buildSpaced func(depth int)
		buildSpaced = func(depth int) {
			if depth == length {
				text := strings.Join(parts, " ")
				for _, q := range spacedQueries {
					check(text, q)
				}
				return
			}
			for _, tok := range spacedTokens {
				parts[depth] = tok
				buildSpaced(depth + 1)
			}
		}
		buildSpaced(0)
	}

	// Exhaustive unspaced-script strings (length 1..5) including overlapping
	// terms, mixed Latin/CJK boundaries, and no-hit controls.
	unspacedTokens := []string{"東", "京", "a", " "}
	unspacedQueries := [][]string{
		{"東"},
		{"東京"},
		{"東", "京"},
		{"東", "東京"},
		{"京", "東京"},
		{"東", "a"},
		{"東", "京", "a"},
		{"西"}, // no-hit control
	}
	var buildUnspaced func(depth, target int, sb string)
	buildUnspaced = func(depth, target int, sb string) {
		if depth == target {
			for _, q := range unspacedQueries {
				check(sb, q)
			}
			return
		}
		for _, tok := range unspacedTokens {
			buildUnspaced(depth+1, target, sb+tok)
		}
	}
	for length := 1; length <= 5; length++ {
		buildUnspaced(0, length, "")
	}
}
