package content

import (
	"errors"
	"sort"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/pdftext"
	"github.com/rivo/uniseg"
	"golang.org/x/text/unicode/norm"
)

// passageExcerptLimit is the maximum excerpt, in original UTF-8 bytes.
const passageExcerptLimit = 240

// PassageSpan is one whole-word match inside one unit of extracted text.
// Offsets are original UTF-8 bytes. Excerpt is an exact substring of that
// text, never a folded or rewritten copy.
type PassageSpan struct {
	Start, End               int
	ExcerptStart, ExcerptEnd int
	Excerpt                  string
}

// ParsePassageQuery splits a query into whole words. Matching uses canonical
// NFC equivalence and Unicode simple case fold, so a repeated word is kept
// once in its first spelling. A token must start with a letter or number and
// contain only letters, numbers, and combining marks: punctuation is not an
// operator.
func ParsePassageQuery(query string) (string, []string, error) {
	if !utf8.ValidString(query) {
		return "", nil, errors.New("passage query must be valid UTF-8")
	}
	trimmed := strings.TrimSpace(query)
	if trimmed == "" || len(trimmed) > 1000 {
		return "", nil, errors.New("passage query must be 1 to 1000 bytes")
	}
	var terms []string
	var nfcTerms []string
	for _, field := range strings.Fields(trimmed) {
		first := true
		for _, r := range field {
			if first {
				if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
					return "", nil, errors.New("a passage query word must start with a letter or number and contain only letters, numbers, and combining marks")
				}
				first = false
				continue
			}
			if !passageWord(r) {
				return "", nil, errors.New("a passage query word must start with a letter or number and contain only letters, numbers, and combining marks")
			}
		}
		nfc := toNFC(field)
		if passageSeen(nfcTerms, nfc) {
			continue
		}
		terms = append(terms, field)
		nfcTerms = append(nfcTerms, nfc)
	}
	if len(terms) == 0 {
		return "", nil, errors.New("passage query must be 1 to 1000 bytes")
	}
	return trimmed, terms, nil
}

func toNFC(s string) string {
	if norm.NFC.IsNormalString(s) {
		return s
	}
	return norm.NFC.String(s)
}

func passageSeen(terms []string, field string) bool {
	for _, term := range terms {
		if foldEqual(term, field) {
			return true
		}
	}
	return false
}

type passageCluster struct {
	origStart, origEnd int
	nfc                string
	isWord             bool
	unspaced           bool
}

func splitClusters(text string) []passageCluster {
	g := uniseg.NewGraphemes(text)
	clusters := make([]passageCluster, 0, len(text)/2+1)
	for g.Next() {
		from, to := g.Positions()
		raw := text[from:to]
		nfc := toNFC(raw)
		r, _ := utf8.DecodeRuneInString(nfc)
		clusters = append(clusters, passageCluster{
			origStart: from,
			origEnd:   to,
			nfc:       nfc,
			isWord:    passageWord(r),
			unspaced:  isUnspacedScript(r),
		})
	}
	return clusters
}

func isUnspacedScript(r rune) bool {
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar)
}

type termOccurrence struct {
	start, end int
	termIdx    int
}

// MatchPassage reports whether every term occurs in text. Matching operates on
// NFC-normalized extended grapheme clusters using Unicode simple case fold.
// Spaced scripts require whole-word boundaries; unspaced scripts (Han, Kana,
// Thai, Lao, Khmer, Myanmar) allow matches at grapheme boundaries without
// requiring spaces. When multiple terms match, Start and End select the
// shortest covering window in original UTF-8 bytes (earliest on ties).
func MatchPassage(text string, terms []string) (PassageSpan, bool) {
	if text == "" || len(terms) == 0 || !utf8.ValidString(text) {
		return PassageSpan{}, false
	}
	clusters := splitClusters(text)
	if len(clusters) == 0 {
		return PassageSpan{}, false
	}
	var all []termOccurrence
	for ti, term := range terms {
		termClusters := splitClusters(term)
		if len(termClusters) == 0 {
			return PassageSpan{}, false
		}
		found := 0
		for i := 0; i+len(termClusters) <= len(clusters); i++ {
			if !leftBoundaryOK(clusters, i, termClusters[0]) {
				continue
			}
			if !matchClusters(clusters[i:i+len(termClusters)], termClusters) {
				continue
			}
			if !rightBoundaryOK(clusters, i+len(termClusters), termClusters[len(termClusters)-1]) {
				continue
			}
			all = append(all, termOccurrence{
				start:   clusters[i].origStart,
				end:     clusters[i+len(termClusters)-1].origEnd,
				termIdx: ti,
			})
			found++
			// Single-term queries always pick the first occurrence.
			if len(terms) == 1 {
				break
			}
		}
		if found == 0 {
			return PassageSpan{}, false
		}
	}
	start, end := bestCoveringWindow(all, len(terms))
	excerptStart, excerptEnd, excerpt := passageExcerpt(text, start, end)
	return PassageSpan{Start: start, End: end, ExcerptStart: excerptStart, ExcerptEnd: excerptEnd, Excerpt: excerpt}, true
}

func leftBoundaryOK(clusters []passageCluster, at int, first passageCluster) bool {
	if at == 0 {
		return true
	}
	prev := clusters[at-1]
	if !prev.isWord {
		return true
	}
	return prev.unspaced && first.unspaced
}

func rightBoundaryOK(clusters []passageCluster, after int, last passageCluster) bool {
	if after >= len(clusters) {
		return true
	}
	next := clusters[after]
	if !next.isWord {
		return true
	}
	return next.unspaced && last.unspaced
}

func matchClusters(window, want []passageCluster) bool {
	for i := range want {
		if window[i].nfc == want[i].nfc {
			continue
		}
		if !foldEqual(window[i].nfc, want[i].nfc) {
			return false
		}
	}
	return true
}

func bestCoveringWindow(all []termOccurrence, numTerms int) (int, int) {
	if numTerms == 1 {
		return all[0].start, all[0].end
	}
	sort.Slice(all, func(i, j int) bool {
		if all[i].start != all[j].start {
			return all[i].start < all[j].start
		}
		if all[i].end != all[j].end {
			return all[i].end < all[j].end
		}
		return all[i].termIdx < all[j].termIdx
	})
	counts := make([]int, numTerms)
	latestEnd := make([]int, numTerms)
	covered := 0
	bestStart, bestEnd := 0, 0
	haveBest := false
	left := 0
	for right := 0; right < len(all); right++ {
		occ := all[right]
		if counts[occ.termIdx] == 0 {
			covered++
		}
		counts[occ.termIdx]++
		latestEnd[occ.termIdx] = occ.end
		for covered == numTerms {
			winStart := all[left].start
			winEnd := 0
			for _, e := range latestEnd {
				if e > winEnd {
					winEnd = e
				}
			}
			if !haveBest || (winEnd-winStart) < (bestEnd-bestStart) {
				bestStart, bestEnd = winStart, winEnd
				haveBest = true
			}
			drop := all[left]
			counts[drop.termIdx]--
			if counts[drop.termIdx] == 0 {
				covered--
			}
			left++
		}
	}
	return bestStart, bestEnd
}

func passageWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r)
}

// foldEqual reports Unicode simple case-fold equality. It does not expand a
// rune, so ß does not match ss, and it does not strip marks.
func foldEqual(a, b string) bool {
	for {
		if a == "" && b == "" {
			return true
		}
		ra, sa := utf8.DecodeRuneInString(a)
		rb, sb := utf8.DecodeRuneInString(b)
		if sa <= 0 || sb <= 0 || !foldEqualRune(ra, rb) {
			return false
		}
		a, b = a[sa:], b[sb:]
	}
}

func foldEqualRune(a, b rune) bool {
	if a == b {
		return true
	}
	for r := unicode.SimpleFold(a); r != a; r = unicode.SimpleFold(r) {
		if r == b {
			return true
		}
	}
	return false
}

// passageExcerpt grows a short span on rune boundaries, right side first,
// or clips a wide span forward from its first term. The result stays within
// passageExcerptLimit original bytes.
func passageExcerpt(text string, start, end int) (int, int, string) {
	if start < 0 || end < start || end > len(text) {
		return 0, 0, ""
	}
	if end-start > passageExcerptLimit {
		stop := start
		for stop < len(text) {
			_, size := utf8.DecodeRuneInString(text[stop:])
			if size <= 0 || stop+size-start > passageExcerptLimit {
				break
			}
			stop += size
		}
		return start, stop, text[start:stop]
	}
	left, right := start, end
	for right-left < passageExcerptLimit {
		grew := false
		if right < len(text) {
			_, size := utf8.DecodeRuneInString(text[right:])
			if size > 0 && right+size-left <= passageExcerptLimit {
				right += size
				grew = true
			}
		}
		if left > 0 && right-left < passageExcerptLimit {
			_, size := utf8.DecodeLastRuneInString(text[:left])
			if size > 0 && right-(left-size) <= passageExcerptLimit {
				left -= size
				grew = true
			}
		}
		if !grew {
			break
		}
	}
	return left, right, text[left:right]
}

// TextCursor is the content continuation that reads epub-text/2 or pdf-text/1
// at one extracted-text offset. It does not open the book. A follow-up read
// passes this cursor alone.
func TextCursor(assetID, representation, representationID string, unit, offset int) (string, error) {
	if !validContentID(assetID) || !validContentID(representationID) {
		return "", errors.New("text cursor requires sha256 asset and representation ids")
	}
	var extractor string
	switch representation {
	case "epub-text/2":
		extractor = TextExtractorV2
	case "pdf-text/1":
		extractor = pdftext.Extractor
	default:
		return "", errors.New("text cursor applies to epub-text/2 or pdf-text/1")
	}
	if unit < 0 || unit >= maxRequestUnit || offset < 0 || offset > maxText {
		return "", errors.New("text cursor position is outside the retrieval bounds")
	}
	token := encodeCursor(cursor{SchemaVersion: 1, AssetID: assetID, Extractor: extractor, RepresentationID: representationID, Unit: unit, Offset: offset, Representation: representation})
	if len(token) > 2048 {
		return "", errBudget
	}
	return token, nil
}
