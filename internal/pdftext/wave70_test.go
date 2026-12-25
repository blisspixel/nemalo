package pdftext

import (
	"context"
	"strings"
	"testing"
)

func TestWave70PDFTextBoundsAndAssembleLayoutLinear(t *testing.T) {
	// Overlong CMap dst exceeding maxCMapDstUnits must be ignored instead of expanding unboundedly.
	bigDst := strings.Repeat("4E00", maxCMapDstUnits+4)
	cmapData := "beginbfchar\n<01> <" + bigDst + ">\nendbfchar\n"
	if m := parseCMap([]byte(cmapData)); m != nil {
		if got, ok, _ := m.lookup(1, 1); ok || got != "" {
			t.Fatalf("expected oversized CMap entry dropped, got (%q, %v)", got, ok)
		}
	}

	// Explicit 0 width in CID /W must be returned instead of falling back to DW/500.
	f := &font{kind: "composite", cidDefaultW: 1000, cidWidths: map[uint32]float64{7: 0}}
	if w := f.defaultGlyphWidth(7, 2); w != 0 {
		t.Fatalf("expected explicit 0 CID width, got %v", w)
	}

	// assembleLayoutText trims trailing spaces cleanly and records spanEnd after trimming.
	spans := []layoutSpan{
		{text: "hello   ", x0: 0, x1: 50, y: 100, fontSize: 12, spaceWidth: 3, seq: 0},
		{text: "world  ", x0: 0, x1: 50, y: 86, fontSize: 12, spaceWidth: 3, seq: 1},
	}
	text, ends, over := assembleLayoutText(context.Background(), spans, 1024)
	if over || text != "hello\nworld" {
		t.Fatalf("unexpected layout text=%q over=%v", text, over)
	}
	if ends[0] != 5 || ends[1] != len(text) {
		t.Fatalf("unexpected trimmed spanEnd map: %+v", ends)
	}

	// Lexer must not emit non-finite tokNumber values like +NaN or +Inf.
	lex := &lexer{data: []byte("+NaN -Inf 12.5")}
	tok1, _ := lex.next()
	tok2, _ := lex.next()
	tok3, _ := lex.next()
	if tok1.kind == tokNumber || tok2.kind == tokNumber || tok3.kind != tokNumber {
		t.Fatalf("expected non-finite words rejected as operators, got %+v %+v %+v", tok1, tok2, tok3)
	}
}
