package content

import (
	"context"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/pdftext"
	"github.com/rivo/uniseg"
	"golang.org/x/text/unicode/norm"
)

// passageExcerptLimit is the maximum excerpt, in original UTF-8 bytes.
const passageExcerptLimit = 240

// maxPassageTerms bounds distinct words in a single passage query.
const maxPassageTerms = 32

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
		if len(terms) >= maxPassageTerms {
			return "", nil, errors.New("passage query may contain at most 32 distinct words")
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
	fold               string
	isWord             bool
	unspaced           bool
}

func isASCIIString(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= utf8.RuneSelf {
			return false
		}
	}
	return true
}

func isASCIIWordByte(b byte) bool {
	return (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z') || (b >= '0' && b <= '9')
}

func minFoldRune(r rune) rune {
	minR := r
	for next := unicode.SimpleFold(r); next != r; next = unicode.SimpleFold(next) {
		if next < minR {
			minR = next
		}
	}
	return minR
}

func canonicalFold(s string) string {
	if isASCIIString(s) {
		var buf []byte
		for i := 0; i < len(s); i++ {
			b := s[i]
			if b >= 'A' && b <= 'Z' {
				if buf == nil {
					buf = []byte(s)
				}
				buf[i] = b + ('a' - 'A')
			}
		}
		if buf != nil {
			return string(buf)
		}
		return s
	}
	nfd := norm.NFD.String(s)
	var b strings.Builder
	b.Grow(len(nfd))
	for _, r := range nfd {
		b.WriteRune(minFoldRune(r))
	}
	return b.String()
}

func splitClusters(text string) []passageCluster {
	clusters, _ := splitClustersContext(context.Background(), text)
	return clusters
}

func splitClustersContext(ctx context.Context, text string) ([]passageCluster, error) {
	if isASCIIString(text) {
		clusters := make([]passageCluster, 0, len(text))
		for i := 0; i < len(text); i++ {
			if i&4095 == 0 {
				if err := ctx.Err(); err != nil {
					return nil, err
				}
			}
			end := i + 1
			if text[i] == '\r' && end < len(text) && text[end] == '\n' {
				end++
			}
			slice := text[i:end]
			fold := slice
			if len(slice) == 1 && slice[0] >= 'A' && slice[0] <= 'Z' {
				fold = string(slice[0] + ('a' - 'A'))
			}
			clusters = append(clusters, passageCluster{
				origStart: i,
				origEnd:   end,
				nfc:       slice,
				fold:      fold,
				isWord:    isASCIIWordByte(text[i]),
			})
			i = end - 1
		}
		return clusters, nil
	}
	g := uniseg.NewGraphemes(text)
	clusters := make([]passageCluster, 0, len(text)/2+1)
	step := 0
	for g.Next() {
		if step&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return nil, err
			}
		}
		step++
		from, to := g.Positions()
		raw := text[from:to]
		nfc := toNFC(raw)
		r, _ := utf8.DecodeRuneInString(nfc)
		clusters = append(clusters, passageCluster{
			origStart: from,
			origEnd:   to,
			nfc:       nfc,
			fold:      canonicalFold(nfc),
			isWord:    unicode.IsLetter(r) || unicode.IsNumber(r),
			unspaced:  isUnspacedScript(r),
		})
	}
	return clusters, nil
}

func isUnspacedScript(r rune) bool {
	if r == '\u30fc' || r == '\uff70' || r == '\u3006' || (r >= '\u3031' && r <= '\u3035') {
		return true
	}
	return unicode.In(r, unicode.Han, unicode.Hiragana, unicode.Katakana, unicode.Thai, unicode.Lao, unicode.Khmer, unicode.Myanmar)
}

// MatchPassage reports whether every term occurs in text. Matching operates on
// NFC-normalized extended grapheme clusters using Unicode simple case fold.
// Spaced scripts require whole-word boundaries; unspaced scripts (Han, Kana,
// Thai, Lao, Khmer, Myanmar) allow matches at grapheme boundaries without
// requiring spaces. Start and End select the shortest covering window in
// extended grapheme clusters (earliest on ties), returning the exact winning
// original UTF-8 byte offsets and original excerpt bytes. Because every match
// of a single term spans the same number of grapheme clusters, the single-term
// fast path matches the general multi-term objective.
func MatchPassage(text string, terms []string) (PassageSpan, bool) {
	span, ok, _ := MatchPassageContext(context.Background(), text, terms)
	return span, ok
}

// MatchPassageContext reports whether every term occurs in text while honoring
// context cancellation during cluster splitting and multi-term sweeping.
func MatchPassageContext(ctx context.Context, text string, terms []string) (PassageSpan, bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	if err := ctx.Err(); err != nil {
		return PassageSpan{}, false, err
	}
	if text == "" || len(terms) == 0 || len(terms) > maxPassageTerms || !utf8.ValidString(text) {
		return PassageSpan{}, false, nil
	}
	clusters, err := splitClustersContext(ctx, text)
	if err != nil {
		return PassageSpan{}, false, err
	}
	if len(clusters) == 0 {
		return PassageSpan{}, false, nil
	}
	termClusters := make([][]passageCluster, len(terms))
	for ti, term := range terms {
		tc, err := splitClustersContext(ctx, term)
		if err != nil {
			return PassageSpan{}, false, err
		}
		if len(tc) == 0 {
			return PassageSpan{}, false, nil
		}
		termClusters[ti] = tc
	}
	if len(terms) == 1 {
		tc := termClusters[0]
		for i := 0; i+len(tc) <= len(clusters); i++ {
			if i&4095 == 0 {
				if err := ctx.Err(); err != nil {
					return PassageSpan{}, false, err
				}
			}
			if !leftBoundaryOK(clusters, i, tc[0]) {
				continue
			}
			if !matchClusters(clusters[i:i+len(tc)], tc) {
				continue
			}
			if !rightBoundaryOK(clusters, i+len(tc), tc[len(tc)-1]) {
				continue
			}
			start, end := clusters[i].origStart, clusters[i+len(tc)-1].origEnd
			excerptStart, excerptEnd, excerpt := passageExcerptClusters(text, clusters, i, i+len(tc))
			return PassageSpan{Start: start, End: end, ExcerptStart: excerptStart, ExcerptEnd: excerptEnd, Excerpt: excerpt}, true, nil
		}
		return PassageSpan{}, false, nil
	}

	// Sweep ending cluster index e monotonically. For any fixed window end e+1
	// in grapheme cluster coordinates, minimizing (e+1) - min_t startIdx_t over
	// occurrences ending at or before e is achieved by taking each term's most
	// recent occurrence ending at or before e. Updating only on a strict span
	// improvement finds the exact shortest covering window in extended grapheme
	// clusters (earliest on ties) in O(len(terms)) extra memory without sorting,
	// while returning the winning window's original UTF-8 byte offsets.
	seen := make([]bool, len(terms))
	lastStartIdx := make([]int, len(terms))
	covered := 0
	bestStart, bestEnd := 0, 0
	bestStartIdx, bestEndIdx := 0, 0
	haveBest := false

	for e := 0; e < len(clusters); e++ {
		if e&4095 == 0 {
			if err := ctx.Err(); err != nil {
				return PassageSpan{}, false, err
			}
		}
		updated := false
		for ti, tc := range termClusters {
			i := e - len(tc) + 1
			if i < 0 {
				continue
			}
			if !leftBoundaryOK(clusters, i, tc[0]) {
				continue
			}
			if !matchClusters(clusters[i:e+1], tc) {
				continue
			}
			if !rightBoundaryOK(clusters, e+1, tc[len(tc)-1]) {
				continue
			}
			if !seen[ti] {
				seen[ti] = true
				covered++
			}
			lastStartIdx[ti] = i
			updated = true
		}
		if !updated || covered < len(terms) {
			continue
		}
		winStartIdx := lastStartIdx[0]
		for ti := 1; ti < len(terms); ti++ {
			if lastStartIdx[ti] < winStartIdx {
				winStartIdx = lastStartIdx[ti]
			}
		}
		winSpan := (e + 1) - winStartIdx
		if !haveBest || winSpan < (bestEndIdx-bestStartIdx) {
			bestStartIdx, bestEndIdx = winStartIdx, e+1
			bestStart, bestEnd = clusters[winStartIdx].origStart, clusters[e].origEnd
			haveBest = true
		}
	}
	if !haveBest {
		return PassageSpan{}, false, nil
	}
	excerptStart, excerptEnd, excerpt := passageExcerptClusters(text, clusters, bestStartIdx, bestEndIdx)
	return PassageSpan{Start: bestStart, End: bestEnd, ExcerptStart: excerptStart, ExcerptEnd: excerptEnd, Excerpt: excerpt}, true, nil
}

func leftBoundaryOK(clusters []passageCluster, at int, first passageCluster) bool {
	if at == 0 {
		return true
	}
	prev := clusters[at-1]
	if !prev.isWord {
		return true
	}
	return prev.unspaced || first.unspaced
}

func rightBoundaryOK(clusters []passageCluster, after int, last passageCluster) bool {
	if after >= len(clusters) {
		return true
	}
	next := clusters[after]
	if !next.isWord {
		return true
	}
	return next.unspaced || last.unspaced
}

func matchClusters(window, want []passageCluster) bool {
	for i := range want {
		if window[i].nfc != want[i].nfc && window[i].fold != want[i].fold {
			return false
		}
	}
	return true
}

func passageWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r)
}

// foldEqual reports Unicode simple case-fold equality under canonical
// equivalence. It compares NFD decompositions when non-ASCII strings differ so
// characters that precompose in only one case (such as T+U+0308 and U+1E97)
// match case-insensitively without expanding ß to ss or stripping marks.
func foldEqual(a, b string) bool {
	if a == b {
		return true
	}
	if !isASCIIString(a) || !isASCIIString(b) {
		a = norm.NFD.String(a)
		b = norm.NFD.String(b)
	}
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

// passageExcerptClusters grows a short span on grapheme cluster boundaries,
// right side first, or clips a wide span forward from its first cluster. The
// result stays within passageExcerptLimit original UTF-8 bytes without
// splitting combining marks or ZWJ sequences.
func passageExcerptClusters(text string, clusters []passageCluster, startIdx, endIdx int) (int, int, string) {
	if startIdx < 0 || endIdx <= startIdx || endIdx > len(clusters) {
		return 0, 0, ""
	}
	start := clusters[startIdx].origStart
	end := clusters[endIdx-1].origEnd
	if end-start > passageExcerptLimit {
		stop := start
		for i := startIdx; i < len(clusters); i++ {
			if clusters[i].origEnd-start > passageExcerptLimit {
				break
			}
			stop = clusters[i].origEnd
		}
		return start, stop, text[start:stop]
	}
	leftIdx, rightIdx := startIdx, endIdx
	left, right := start, end
	for right-left < passageExcerptLimit {
		grew := false
		if rightIdx < len(clusters) {
			nextRight := clusters[rightIdx].origEnd
			if nextRight-left <= passageExcerptLimit {
				right = nextRight
				rightIdx++
				grew = true
			}
		}
		if leftIdx > 0 && right-left < passageExcerptLimit {
			nextLeft := clusters[leftIdx-1].origStart
			if right-nextLeft <= passageExcerptLimit {
				left = nextLeft
				leftIdx--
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
