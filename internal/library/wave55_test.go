package library

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestWave55ReadOptionalAndBookmarkTornTail(t *testing.T) {
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.jsonl")
	if err := os.WriteFile(empty, nil, 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	got, err := readOptional(root, "empty.jsonl", 1024)
	if err != nil || got != nil {
		t.Fatalf("expected (nil, nil) for 0-byte readOptional, got len=%d err=%v", len(got), err)
	}

	// Huge torn tail exceeding maxRecord must return ErrStateReview.
	oversized := bytes.Repeat([]byte("x"), maxRecord+1)
	if err := os.WriteFile(filepath.Join(dir, bookmarkName), oversized, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := readBookmarkPrefix(root); !errors.Is(err, ErrStateReview) {
		t.Fatalf("expected ErrStateReview for oversized torn bookmark tail, got %v", err)
	}
	ctrl := &control{root: root}
	if err := repairBookmarkTail(context.Background(), ctrl, "lib-1"); !errors.Is(err, ErrStateReview) {
		t.Fatalf("expected ErrStateReview from repairBookmarkTail, got %v", err)
	}
}
