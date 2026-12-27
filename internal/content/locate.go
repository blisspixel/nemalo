package content

import (
	"context"
	"slices"
	"strings"
	"unicode"
	"unicode/utf8"
)

// Match is one occurrence of a requested text. Start and End are exact UTF-8
// byte offsets in the unit text, the same offsets a read locator uses, and
// Cursor reads from Start. For normalized locates, MatchedText and AppliedFolds
// disclose the real source substring and which folds bridged it to the query.
type Match struct {
	Unit         int      `json:"unit"`
	Start        int      `json:"start"`
	End          int      `json:"end"`
	PageLabel    string   `json:"page_label,omitempty"`
	Member       string   `json:"member,omitempty"`
	MatchedText  string   `json:"matched_text,omitempty"`
	AppliedFolds []string `json:"applied_folds,omitempty"`
	Cursor       string   `json:"cursor"`
}

const (
	maxMatches         = 100
	maxMatchedPreviewB = 2048
)

const (
	foldCase uint8 = 1 << iota
	foldWhitespace
	foldQuotes
	foldDashes
	foldSoftHyphen
	foldLineEndHyphen
)

var foldOrder = []struct {
	bit  uint8
	name string
}{
	{foldCase, "case"},
	{foldWhitespace, "whitespace"},
	{foldQuotes, "quotes"},
	{foldDashes, "dashes"},
	{foldSoftHyphen, "soft_hyphen"},
	{foldLineEndHyphen, "line_end_hyphen"},
}

type normEntry struct {
	normRune  rune
	origRune  rune
	origStart int
	origEnd   int
	preFolds  uint8
}

// locate finds exact or normalized occurrences of req.Find in the extracted
// text, bound to the same representation ID as reads, so a quotation can be
// cited by unit and offsets and read back from source.
func locate(ctx context.Context, req Request, result Result, units []Unit, texts []string) (Result, error) {
	if req.MatchMode == "normalized" {
		return locateNormalized(ctx, req, result, units, texts)
	}
	return locateExact(ctx, req, result, units, texts)
}

func locateExact(ctx context.Context, req Request, result Result, units []Unit, texts []string) (Result, error) {
	result.Matches = []Match{}
	result.Status = "no_matches"
	for i, text := range texts {
		for at := 0; at <= len(text); {
			if err := ctx.Err(); err != nil {
				result.Status = "cancelled"
				return result, err
			}
			j := strings.Index(text[at:], req.Find)
			if j < 0 {
				break
			}
			start := at + j
			if len(result.Matches) == maxMatches {
				result.Status, result.Units = "matches_truncated", nil
				return finishStructured(ctx, result)
			}
			result.Matches = append(result.Matches, Match{Unit: i, Start: start, End: start + len(req.Find), PageLabel: units[i].PageLabel, Member: units[i].Member,
				Cursor: encodeCursor(cursor{SchemaVersion: 1, AssetID: req.AssetID, Extractor: result.Extractor, RepresentationID: result.RepresentationID, Unit: i, Offset: start, Representation: result.Representation})})
			result.Status = "matches_found"
			at = start + max(1, len(req.Find))
		}
	}
	result.Units = nil
	return finishStructured(ctx, result)
}

func locateNormalized(ctx context.Context, req Request, result Result, units []Unit, texts []string) (Result, error) {
	result.MatchMode = "normalized"
	result.Limitations = append(result.Limitations, "Normalized locate applied case, whitespace, quote, dash, and hyphen folding; check matched_text and applied_folds against exact source bytes.")
	result.Matches = []Match{}
	result.Status = "no_matches"

	qTrim := strings.TrimFunc(req.Find, unicode.IsSpace)
	qEntries, qNorm := normalizeForLocate(qTrim)
	// Strip any leading/trailing collapsed space produced by boundary soft hyphens + spaces.
	for len(qEntries) > 0 && qEntries[0].normRune == ' ' {
		qEntries = qEntries[1:]
		qNorm = qNorm[1:]
	}
	for len(qEntries) > 0 && qEntries[len(qEntries)-1].normRune == ' ' {
		qEntries = qEntries[:len(qEntries)-1]
		qNorm = qNorm[:len(qNorm)-1]
	}
	if qNorm == "" || len(qEntries) == 0 {
		result.Units = nil
		return finishStructured(ctx, result)
	}

	type matchWindow struct {
		startRune int
		endRune   int
		entries   []normEntry
	}

	qRuneLen := len(qEntries)
	for i, text := range texts {
		if err := ctx.Err(); err != nil {
			result.Status = "cancelled"
			return result, err
		}
		sNorm, normErr := normalizeTextOnly(ctx, text)
		if normErr != nil {
			result.Status = "cancelled"
			return result, normErr
		}
		if len(sNorm) < len(qNorm) || !strings.Contains(sNorm, qNorm) {
			continue
		}
		var windows []matchWindow
		limitHit := false
		byteCursor, runeIdx := 0, 0
		for at := 0; at <= len(sNorm)-len(qNorm); {
			if err := ctx.Err(); err != nil {
				result.Status = "cancelled"
				return result, err
			}
			j := strings.Index(sNorm[at:], qNorm)
			if j < 0 {
				break
			}
			matchByte := at + j
			for byteCursor < matchByte {
				_, sz := utf8.DecodeRuneInString(sNorm[byteCursor:])
				byteCursor += sz
				runeIdx++
			}
			if len(result.Matches)+len(windows) == maxMatches {
				limitHit = true
				break
			}
			windows = append(windows, matchWindow{
				startRune: runeIdx,
				endRune:   runeIdx + qRuneLen,
				entries:   make([]normEntry, 0, qRuneLen),
			})
			at = matchByte + max(1, len(qNorm))
		}
		sNorm = ""
		if len(windows) > 0 {
			wi := 0
			runeIdx = 0
			var lastNorm, lastOrig rune
			hasPrev := false
			var pendingPre uint8
			step := 0
			for pos := 0; pos < len(text) && wi < len(windows); {
				step++
				if step&4095 == 0 && ctx.Err() != nil {
					result.Status = "cancelled"
					return result, ctx.Err()
				}
				r, sz := utf8.DecodeRuneInString(text[pos:])
				if r == '\u00ad' {
					pendingPre |= foldSoftHyphen
					pos += sz
					continue
				}
				if isLineHyphen(r) && hasPrev && lastNorm != ' ' && unicode.IsLetter(lastOrig) {
					if nextPos, ok := matchLineBreakContinuation(text, pos+sz); ok {
						pendingPre |= foldLineEndHyphen
						pos = nextPos
						continue
					}
				}
				for wi < len(windows) && runeIdx >= windows[wi].endRune {
					wi++
				}
				if wi >= len(windows) {
					break
				}
				if unicode.IsSpace(r) {
					wsStart := pos
					pos += sz
					for pos < len(text) {
						nr, nsz := utf8.DecodeRuneInString(text[pos:])
						if nr == '\u00ad' {
							pendingPre |= foldSoftHyphen
							pos += nsz
							continue
						}
						if !unicode.IsSpace(nr) {
							break
						}
						pos += nsz
					}
					if hasPrev && lastNorm == ' ' {
						if runeIdx > windows[wi].startRune && runeIdx <= windows[wi].endRune && len(windows[wi].entries) > 0 {
							windows[wi].entries[len(windows[wi].entries)-1].origEnd = pos
						}
						continue
					}
					if runeIdx >= windows[wi].startRune && runeIdx < windows[wi].endRune {
						windows[wi].entries = append(windows[wi].entries, normEntry{
							normRune:  ' ',
							origRune:  r,
							origStart: wsStart,
							origEnd:   pos,
							preFolds:  pendingPre,
						})
					}
					hasPrev, lastNorm, lastOrig, pendingPre = true, ' ', r, 0
					runeIdx++
					continue
				}
				nr := foldRune(r)
				if runeIdx >= windows[wi].startRune && runeIdx < windows[wi].endRune {
					windows[wi].entries = append(windows[wi].entries, normEntry{
						normRune:  nr,
						origRune:  r,
						origStart: pos,
						origEnd:   pos + sz,
						preFolds:  pendingPre,
					})
				}
				hasPrev, lastNorm, lastOrig, pendingPre = true, nr, r, 0
				runeIdx++
				pos += sz
			}
		}
		for _, w := range windows {
			if len(w.entries) != qRuneLen {
				continue
			}
			origStart := w.entries[0].origStart
			origEnd := w.entries[qRuneLen-1].origEnd
			folds := collectAppliedFolds(text, qTrim, w.entries, qEntries)
			result.Matches = append(result.Matches, Match{
				Unit:         i,
				Start:        origStart,
				End:          origEnd,
				PageLabel:    units[i].PageLabel,
				Member:       units[i].Member,
				MatchedText:  boundedMatchedPreview(text[origStart:origEnd]),
				AppliedFolds: folds,
				Cursor:       encodeCursor(cursor{SchemaVersion: 1, AssetID: req.AssetID, Extractor: result.Extractor, RepresentationID: result.RepresentationID, Unit: i, Offset: origStart, Representation: result.Representation}),
			})
			result.Status = "matches_found"
		}
		if limitHit {
			result.Status, result.Units = "matches_truncated", nil
			return finishStructured(ctx, result)
		}
	}
	result.Units = nil
	return finishStructured(ctx, result)
}

func boundedMatchedPreview(s string) string {
	if len(s) <= maxMatchedPreviewB {
		return s
	}
	cut := maxMatchedPreviewB - 3
	for cut > 0 && !utf8.RuneStart(s[cut]) {
		cut--
	}
	return s[:cut] + "..."
}

func collectAppliedFolds(srcText, qryText string, srcSpan, qrySpan []normEntry) []string {
	var mask uint8
	for j := range srcSpan {
		se, qe := srcSpan[j], qrySpan[j]
		if j > 0 {
			srcGap := srcText[srcSpan[j-1].origEnd:se.origStart]
			qryGap := qryText[qrySpan[j-1].origEnd:qe.origStart]
			if srcGap != qryGap {
				mask |= se.preFolds | qe.preFolds
			}
		}
		srcRaw := srcText[se.origStart:se.origEnd]
		qryRaw := qryText[qe.origStart:qe.origEnd]
		if srcRaw == qryRaw {
			continue
		}
		if se.normRune == ' ' {
			mask |= foldWhitespace
			continue
		}
		if se.normRune == '\'' || se.normRune == '"' {
			if isTypographicQuote(se.origRune) || isTypographicQuote(qe.origRune) {
				mask |= foldQuotes
				continue
			}
		}
		if se.normRune == '-' {
			if isVariantDash(se.origRune) || isVariantDash(qe.origRune) {
				mask |= foldDashes
				continue
			}
		}
		if se.origRune != qe.origRune && unicode.ToLower(se.origRune) == unicode.ToLower(qe.origRune) {
			mask |= foldCase
		}
	}
	if mask == 0 {
		return nil
	}
	var out []string
	for _, f := range foldOrder {
		if mask&f.bit != 0 {
			out = append(out, f.name)
		}
	}
	return out
}

func normalizeTextOnly(ctx context.Context, s string) (string, error) {
	if s == "" {
		return "", nil
	}
	var b strings.Builder
	b.Grow(len(s))
	var lastNorm rune
	hasPrev := false
	var lastOrig rune
	step := 0
	for i := 0; i < len(s); {
		step++
		if step&4095 == 0 && ctx.Err() != nil {
			return "", ctx.Err()
		}
		r, sz := utf8.DecodeRuneInString(s[i:])
		if r == '\u00ad' {
			i += sz
			continue
		}
		if isLineHyphen(r) && hasPrev && lastNorm != ' ' && unicode.IsLetter(lastOrig) {
			if nextPos, ok := matchLineBreakContinuation(s, i+sz); ok {
				i = nextPos
				continue
			}
		}
		if unicode.IsSpace(r) {
			i += sz
			for i < len(s) {
				nr, nsz := utf8.DecodeRuneInString(s[i:])
				if nr == '\u00ad' || unicode.IsSpace(nr) {
					i += nsz
					continue
				}
				break
			}
			if hasPrev && lastNorm == ' ' {
				continue
			}
			b.WriteByte(' ')
			lastNorm, lastOrig, hasPrev = ' ', r, true
			continue
		}
		nr := foldRune(r)
		b.WriteRune(nr)
		lastNorm, lastOrig, hasPrev = nr, r, true
		i += sz
	}
	return b.String(), nil
}

func normalizeForLocate(s string) ([]normEntry, string) {
	if s == "" {
		return nil, ""
	}
	entries := make([]normEntry, 0, len(s))
	var b strings.Builder
	b.Grow(len(s))
	var pendingPre uint8

	for i := 0; i < len(s); {
		r, sz := utf8.DecodeRuneInString(s[i:])
		if r == '\u00ad' {
			pendingPre |= foldSoftHyphen
			i += sz
			continue
		}
		if isLineHyphen(r) && len(entries) > 0 && entries[len(entries)-1].normRune != ' ' && unicode.IsLetter(entries[len(entries)-1].origRune) {
			if nextPos, ok := matchLineBreakContinuation(s, i+sz); ok {
				pendingPre |= foldLineEndHyphen
				i = nextPos
				continue
			}
		}
		if unicode.IsSpace(r) {
			wsStart := i
			i += sz
			for i < len(s) {
				nr, nsz := utf8.DecodeRuneInString(s[i:])
				if nr == '\u00ad' {
					pendingPre |= foldSoftHyphen
					i += nsz
					continue
				}
				if !unicode.IsSpace(nr) {
					break
				}
				i += nsz
			}
			// Do not merge into a second space if the previous entry was already space
			// (e.g. when a soft hyphen stood between two spaces).
			if len(entries) > 0 && entries[len(entries)-1].normRune == ' ' {
				entries[len(entries)-1].origEnd = i
				continue
			}
			entries = append(entries, normEntry{
				normRune:  ' ',
				origRune:  r,
				origStart: wsStart,
				origEnd:   i,
				preFolds:  pendingPre,
			})
			b.WriteByte(' ')
			pendingPre = 0
			continue
		}

		nr := foldRune(r)
		entries = append(entries, normEntry{
			normRune:  nr,
			origRune:  r,
			origStart: i,
			origEnd:   i + sz,
			preFolds:  pendingPre,
		})
		b.WriteRune(nr)
		pendingPre = 0
		i += sz
	}
	return slices.Clip(entries), b.String()
}

func isLineHyphen(r rune) bool {
	return r == '-' || r == '\u2010' || r == '\u2011'
}

func matchLineBreakContinuation(s string, pos int) (int, bool) {
	p := pos
	if p < len(s) && s[p] == '\r' {
		p++
	}
	if p >= len(s) || s[p] != '\n' {
		return 0, false
	}
	p++
	for p < len(s) && (s[p] == ' ' || s[p] == '\t') {
		p++
	}
	if p >= len(s) {
		return 0, false
	}
	nextR, _ := utf8.DecodeRuneInString(s[p:])
	if !unicode.IsLetter(nextR) {
		return 0, false
	}
	return p, true
}

func isTypographicQuote(r rune) bool {
	switch r {
	case '\u2018', '\u2019', '\u201a', '\u201b', '\u2032', '\uff07',
		'\u201c', '\u201d', '\u201e', '\u201f', '\u2033', '\uff02':
		return true
	}
	return false
}

func isVariantDash(r rune) bool {
	switch r {
	case '\u2010', '\u2011', '\u2012', '\u2013', '\u2014', '\u2015', '\u2212', '\ufe58', '\ufe63', '\uff0d':
		return true
	}
	return false
}

func foldRune(r rune) rune {
	switch r {
	case '\u2018', '\u2019', '\u201a', '\u201b', '\u2032', '\uff07':
		return '\''
	case '\u201c', '\u201d', '\u201e', '\u201f', '\u2033', '\uff02':
		return '"'
	case '\u2010', '\u2011', '\u2012', '\u2013', '\u2014', '\u2015', '\u2212', '\ufe58', '\ufe63', '\uff0d':
		return '-'
	}
	return unicode.ToLower(r)
}
