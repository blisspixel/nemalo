package pdftext

import (
	"context"
	"strings"
	"testing"
)

func BenchmarkShortTextRuns(b *testing.B) {
	data := build(
		"<< /Type /Catalog /Pages 2 0 R >>",
		"<< /Type /Pages /Kids [3 0 R] /Count 1 >>",
		"<< /Type /Page /Parent 2 0 R /Resources << /Font << /F1 "+helvetica+" >> >> /Contents 4 0 R >>",
		stream("", "BT /F1 1 Tf "+strings.Repeat("(abcdefghij) Tj T* ", 80000)+"ET"),
	)
	b.ReportAllocs()
	for b.Loop() {
		doc, err := Extract(b.Context(), data, Defaults())
		if err != nil || len(doc.Pages) != 1 || len(doc.Pages[0].Text) != 80000*11-1 {
			b.Fatalf("unexpected page result: %v", err)
		}
	}
}

func TestSimpleFontDecodingPreservesMappingsAndLimits(t *testing.T) {
	ctx := t.Context()
	table := winAnsi
	table['x'] = 'ß'
	table['y'] = unmapped
	f := &font{kind: "simple", encoding: &table, codeBytes: 1}
	for _, tc := range []struct {
		input, want string
		missing     int
	}{
		{"hello", "hello", 0},
		{"a(x)y", "a(ß)", 1},
		{"\xe9", "é", 0},
		{"\x00", "", 1},
	} {
		got, missing, cost, ok := f.decode(ctx, tc.input, len(tc.input), len(tc.want))
		if !ok || got != tc.want || missing != tc.missing || cost != len(tc.input) {
			t.Fatalf("%q: got %q, missing=%d cost=%d ok=%v", tc.input, got, missing, cost, ok)
		}
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	for _, tc := range []struct {
		ctx        context.Context
		ops, bytes int
	}{{ctx, 4, 5}, {ctx, 5, 4}, {canceled, 5, 5}} {
		if _, _, _, ok := f.decode(tc.ctx, "hello", tc.ops, tc.bytes); ok {
			t.Fatal("accepted canceled or over-budget decode")
		}
	}
}

func TestLiteralEscapesAndNumericOperators(t *testing.T) {
	l := lexer{data: []byte(`(plain) (a(b)c) (a\(b\)c\040d) (\101b\nC) +2 -.5 .25 Tj T* (unfinished`)}
	for _, want := range []token{
		{kind: tokString, text: "plain"}, {kind: tokString, text: "a(b)c"},
		{kind: tokString, text: "a(b)c d"}, {kind: tokString, text: "Ab\nC"},
		{kind: tokNumber, num: 2}, {kind: tokNumber, num: -.5}, {kind: tokNumber, num: .25},
		{kind: tokOperator, text: "Tj"}, {kind: tokOperator, text: "T*"},
	} {
		if got, err := l.next(); err != nil || got != want {
			t.Fatalf("got %+v, %v, want %+v", got, err, want)
		}
	}
	if _, err := l.next(); err != errSyntax {
		t.Fatal("accepted incomplete literal")
	}
}
