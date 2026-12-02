package content

import (
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/blisspixel/nemalo/internal/pdftext"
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

// ParsePassageQuery splits a query into whole words. Matching uses Unicode
// simple case fold, so a repeated word is kept once, in its first spelling.
// A token that contains anything other than letters or numbers is rejected:
// punctuation is not an operator.
func ParsePassageQuery(query string) (string, []string, error) {
	if !utf8.ValidString(query) {
		return "", nil, errors.New("passage query must be valid UTF-8")
	}
	trimmed := strings.TrimSpace(query)
	if trimmed == "" || len(trimmed) > 1000 {
		return "", nil, errors.New("passage query must be 1 to 1000 bytes")
	}
	var terms []string
	for _, field := range strings.Fields(trimmed) {
		for _, r := range field {
			if !unicode.IsLetter(r) && !unicode.IsNumber(r) {
				return "", nil, errors.New("a passage query word can contain only letters and numbers")
			}
		}
		if passageSeen(terms, field) {
			continue
		}
		terms = append(terms, field)
	}
	if len(terms) == 0 {
		return "", nil, errors.New("passage query must be 1 to 1000 bytes")
	}
	return trimmed, terms, nil
}

func passageSeen(terms []string, field string) bool {
	for _, term := range terms {
		if foldEqual(term, field) {
			return true
		}
	}
	return false
}

// MatchPassage reports whether every term occurs as a whole word in text.
// The hit is the first occurrence of each term. Start and End cover those
// occurrences in the original bytes.
func MatchPassage(text string, terms []string) (PassageSpan, bool) {
	if text == "" || len(terms) == 0 || !utf8.ValidString(text) {
		return PassageSpan{}, false
	}
	start, end := len(text), 0
	for _, term := range terms {
		at, stop, ok := findTerm(text, term)
		if !ok {
			return PassageSpan{}, false
		}
		if at < start {
			start = at
		}
		if stop > end {
			end = stop
		}
	}
	excerptStart, excerptEnd, excerpt := passageExcerpt(text, start, end)
	return PassageSpan{Start: start, End: end, ExcerptStart: excerptStart, ExcerptEnd: excerptEnd, Excerpt: excerpt}, true
}

func findTerm(text, term string) (int, int, bool) {
	termRunes := []rune(term)
	prev, hasPrev := rune(0), false
	for i := 0; i < len(text); {
		r, size := utf8.DecodeRuneInString(text[i:])
		if size <= 0 {
			return 0, 0, false
		}
		if !hasPrev || !passageWord(prev) {
			if stop, ok := matchTerm(text, i, termRunes); ok {
				return i, stop, true
			}
		}
		prev, hasPrev = r, true
		i += size
	}
	return 0, 0, false
}

func matchTerm(text string, at int, term []rune) (int, bool) {
	i := at
	for _, want := range term {
		if i >= len(text) {
			return 0, false
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		if size <= 0 || !foldEqualRune(r, want) {
			return 0, false
		}
		i += size
	}
	if i < len(text) {
		r, size := utf8.DecodeRuneInString(text[i:])
		if size > 0 && passageWord(r) {
			return 0, false
		}
	}
	return i, true
}

func passageWord(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r)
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
