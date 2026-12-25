package content

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

// MaxEPUBUnits is the maximum number of EPUB reading-order documents loaded by
// content retrieval. Kept equal to assessment.MaxContentEPUBUnits.
const MaxEPUBUnits = 2048

const maxStructuredParts = 16384

// BudgetDetail names the exact content retrieval limit that stopped a request.
type BudgetDetail struct {
	Budget   string `json:"budget"`
	Limit    int64  `json:"limit"`
	Observed int64  `json:"observed"`
}

type budgetError struct {
	detail BudgetDetail
	note   string
}

func newBudgetError(budget string, limit, observed int64) error {
	return &budgetError{detail: BudgetDetail{Budget: budget, Limit: limit, Observed: observed}}
}

func newBudgetErrorWithNote(budget string, limit, observed int64, note string) error {
	return &budgetError{detail: BudgetDetail{Budget: budget, Limit: limit, Observed: observed}, note: note}
}

func (e *budgetError) Error() string {
	if e.note != "" {
		return fmt.Sprintf("content retrieval budget exceeded: %s %d exceeds limit %d (%s)", e.detail.Budget, e.detail.Observed, e.detail.Limit, e.note)
	}
	return fmt.Sprintf("content retrieval budget exceeded: %s %d exceeds limit %d", e.detail.Budget, e.detail.Observed, e.detail.Limit)
}

func (e *budgetError) Unwrap() error { return errBudget }

// DecodeBookmarkCursor extracts the asset, representation, representation ID,
// unit, and offset from a content cursor token so bookmark save can accept a
// cursor directly without splitting it into four flags.
func DecodeBookmarkCursor(token string) (assetID, representation, representationID string, unit, offset int, err error) {
	if token == "" {
		return "", "", "", 0, 0, errors.New("cursor is required")
	}
	if strings.HasPrefix(token, pcmCursorPrefix) {
		return "", "", "", 0, 0, errors.New("decoded audio cursors cannot be saved as bookmarks")
	}
	c, err := parseCursor(token)
	if err != nil {
		return "", "", "", 0, 0, err
	}
	rep := c.Representation
	if rep == "" {
		rep = "epub-text/1"
	}
	return c.AssetID, rep, c.RepresentationID, c.Unit, c.Offset, nil
}

// applyCursorOptions inherits chunk size and reading options carried in c when
// the caller did not override them explicitly.
func applyCursorOptions(req *Request, c cursor) {
	if !req.MaxBytesExplicit && c.MaxBytes > 0 {
		req.MaxBytes = c.MaxBytes
	}
	if !req.CrossUnits && c.CrossUnits {
		req.CrossUnits = true
	}
	if req.EndAt == "" && c.EndAt != "" {
		req.EndAt = c.EndAt
	}
}

// applyUnitsMode filters result.Units according to req.UnitsMode ("all",
// "selected", or "none") for read responses.
func applyUnitsMode(result *Result, mode string, startUnit, endUnit int) {
	switch mode {
	case "", "all":
		return
	case "none":
		result.Units = nil
	case "selected":
		if len(result.Units) == 0 {
			return
		}
		kept := make([]Unit, 0, max(1, endUnit-startUnit+1))
		for _, u := range result.Units {
			if u.Index >= startUnit && u.Index <= endUnit {
				kept = append(kept, u)
			}
		}
		result.Units = kept
	}
}

// trimEndAtBreak shortens a mid-unit boundary to the last structural break (or,
// if no structural break fits, the last ASCII whitespace boundary) strictly
// after offset. When no break fits, end is returned unchanged so reads always
// make progress.
func trimEndAtBreak(text string, marks breakMarks, offset, end int) int {
	if end >= len(text) || end <= offset {
		return end
	}
	// First prefer an explicit structural line feed inside [offset, end).
	for i := end - 1; i >= offset; i-- {
		if text[i] != '\n' {
			continue
		}
		if marks == nil || marks.kind(i) != "" {
			if i+1 > offset {
				return i + 1
			}
		}
	}
	// Fall back to the last ASCII whitespace boundary so chunks avoid mid-word cuts.
	for i := end - 1; i > offset; i-- {
		switch text[i] {
		case ' ', '\t', '\n', '\r':
			return i + 1
		}
	}
	return end
}

func utf8Bound(text string, offset, maxBytes int) int {
	end := min(len(text), offset+maxBytes)
	for end < len(text) && !utf8.RuneStart(text[end]) {
		end--
	}
	return end
}
