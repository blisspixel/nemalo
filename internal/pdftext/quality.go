package pdftext

import (
	"fmt"
	"unicode"
	"unicode/utf8"
)

const (
	minQualityLines    = 8
	fragmentedLinePct  = 45
	minQualityTokens   = 20
	splitTokenPct      = 40
	minSingleLetterRun = 3
)

// assessPageQuality inspects extracted page text in O(N) without mutating it
// and returns explicit quality gaps when line fragmentation or split words
// indicate degraded extraction.
func assessPageQuality(text string, isLayout bool) []Gap {
	if text == "" {
		return nil
	}
	nonEmptyLines := 0
	singleWordLines := 0
	totalTokens := 0
	singleLetterTokens := 0

	// Track consecutive single-letter tokens so normal prose articles ("a", "I")
	// do not trigger split_tokens unless part of a multi-letter split run.
	runLen := 0
	runExempt := 0

	flushRun := func() {
		if runLen >= minSingleLetterRun {
			singleLetterTokens += runLen
		} else if runLen > 0 {
			singleLetterTokens += runLen - runExempt
		}
		runLen = 0
		runExempt = 0
	}

	// Scan lines in a single pass.
	for start := 0; start <= len(text); {
		end := len(text)
		for i := start; i < len(text); i++ {
			if text[i] == '\n' {
				end = i
				break
			}
		}
		line := text[start:end]
		lineWords := 0
		pos := 0
		for pos < len(line) {
			r, size := utf8.DecodeRuneInString(line[pos:])
			if unicode.IsSpace(r) {
				pos += size
				continue
			}
			tokStart := pos
			runeCount := 0
			var firstRune rune
			for pos < len(line) {
				tr, tsize := utf8.DecodeRuneInString(line[pos:])
				if unicode.IsSpace(tr) {
					break
				}
				if runeCount == 0 {
					firstRune = tr
				}
				runeCount++
				pos += tsize
			}
			_ = tokStart
			lineWords++
			totalTokens++
			if runeCount == 1 && unicode.IsLetter(firstRune) {
				runLen++
				if firstRune == 'a' || firstRune == 'A' || firstRune == 'I' {
					runExempt++
				}
			} else {
				flushRun()
			}
		}
		if lineWords > 0 {
			nonEmptyLines++
			if lineWords == 1 {
				singleWordLines++
			}
		}
		if end == len(text) {
			break
		}
		start = end + 1
	}
	flushRun()

	var gaps []Gap
	if nonEmptyLines >= minQualityLines && singleWordLines*100 >= nonEmptyLines*fragmentedLinePct {
		detail := fmt.Sprintf("%d of %d non-empty lines hold a single word; consider --representation pdf-layout/1", singleWordLines, nonEmptyLines)
		if isLayout {
			detail = fmt.Sprintf("%d of %d non-empty lines hold a single word after position grouping", singleWordLines, nonEmptyLines)
		}
		gaps = append(gaps, Gap{
			Kind:   "fragmented_lines",
			Detail: detail,
			Offset: 0,
			Count:  singleWordLines,
		})
	}
	if totalTokens >= minQualityTokens && singleLetterTokens*100 >= totalTokens*splitTokenPct {
		detail := fmt.Sprintf("%d of %d tokens are isolated single letters; consider --representation pdf-layout/1", singleLetterTokens, totalTokens)
		if isLayout {
			detail = fmt.Sprintf("%d of %d tokens are isolated single letters after position grouping", singleLetterTokens, totalTokens)
		}
		gaps = append(gaps, Gap{
			Kind:   "split_tokens",
			Detail: detail,
			Offset: 0,
			Count:  singleLetterTokens,
		})
	}
	return gaps
}
