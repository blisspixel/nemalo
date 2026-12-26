package content

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestWave71MatchPassageCanonicalFoldAndCancel(t *testing.T) {
	// Precomputed canonical fold preserves NFD+simple-fold equivalence (e.g. T+U+0308 vs U+1E97).
	span, ok := MatchPassage("Alpha T\u0308est Beta", []string{"\u1e97est"})
	if !ok || span.Excerpt == "" {
		t.Fatalf("expected canonical fold match for T+U+0308 vs U+1E97, got ok=%t span=%+v", ok, span)
	}
	if got := canonicalFold("T\u0308"); got != canonicalFold("\u1e97") {
		t.Fatalf("canonicalFold mismatch: %x vs %x", got, canonicalFold("\u1e97"))
	}
	// Unspaced Han multi-term non-matching scan stays fast and honors canceled context.
	han := strings.Repeat("一", 40000)
	terms := []string{"二", "三", "四", "五", "六", "七", "八", "九"}
	if _, matched := MatchPassage(han, terms); matched {
		t.Fatal("unexpected match in Han corpus")
	}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if _, _, err := MatchPassageContext(ctx, han, terms); !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled, got %v", err)
	}
}
