package app

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/pdftext/pdftest"
)

func setupBenchEPUBLibrary(tb testing.TB, units int, unitBytes int) (string, string) {
	tb.Helper()
	ctx := context.Background()
	root := tb.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		tb.Fatal(err)
	}
	pad := "benchmark paragraph words. "
	if unitBytes > len(pad) {
		pad = strings.Repeat("word ", unitBytes/5)
	}
	bodies := make([]string, units)
	for i := range bodies {
		marker := fmt.Sprintf("Unit %04d ", i)
		if i == units/2 {
			marker += "rarebenchneedle "
		}
		bodies[i] = marker + pad
	}
	epubBytes := epubWithDocuments(bodies...)
	p := filepath.Join(tb.TempDir(), "bench.epub")
	if err := os.WriteFile(p, epubBytes, 0o600); err != nil {
		tb.Fatal(err)
	}
	imp, err := library.Import(ctx, library.ImportRequest{Library: root, Source: p, Apply: true})
	if err != nil {
		tb.Fatal(err)
	}
	return root, imp.AssetID
}

func setupBenchPDFLibrary(tb testing.TB, pages int) (string, string) {
	tb.Helper()
	ctx := context.Background()
	root := tb.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		tb.Fatal(err)
	}
	texts := make([]string, pages)
	for i := range texts {
		marker := fmt.Sprintf("Page %04d synthetic text line", i)
		if i == pages/2 {
			marker += " rarebenchneedle"
		}
		texts[i] = marker
	}
	data := pdftest.Pages("0 << /S /D >>", texts...)
	p := filepath.Join(tb.TempDir(), "bench.pdf")
	if err := os.WriteFile(p, data, 0o600); err != nil {
		tb.Fatal(err)
	}
	imp, err := library.Import(ctx, library.ImportRequest{Library: root, Source: p, Apply: true})
	if err != nil {
		tb.Fatal(err)
	}
	return root, imp.AssetID
}

func BenchmarkPassageSearch400Units(b *testing.B) {
	root, _ := setupBenchEPUBLibrary(b, 400, 200)
	s := New()
	ctx := context.Background()
	for b.Loop() {
		res, err := s.SearchPassages(ctx, PassageRequest{Library: root, Query: "rarebenchneedle"})
		if err != nil || len(res.Hits) != 1 {
			b.Fatalf("SearchPassages: hits=%d err=%v", len(res.Hits), err)
		}
	}
}

func BenchmarkPassageSearch500PagesPDF(b *testing.B) {
	root, _ := setupBenchPDFLibrary(b, 500)
	s := New()
	ctx := context.Background()
	for b.Loop() {
		res, err := s.SearchPassages(ctx, PassageRequest{Library: root, Query: "rarebenchneedle"})
		if err != nil || len(res.Hits) != 1 {
			b.Fatalf("SearchPassages PDF: hits=%d err=%v", len(res.Hits), err)
		}
	}
}

func benchmarkSequential4KiBReads1MiBWithService(b *testing.B, s Service, root, asset string) {
	ctx := context.Background()
	for b.Loop() {
		cursor := ""
		reads := 0
		for {
			req := content.Request{
				SchemaVersion:    1,
				Catalog:          root,
				Root:             root,
				AssetID:          asset,
				MaxBytes:         4096,
				MaxBytesExplicit: true,
				UnitsMode:        "none",
			}
			if cursor == "" {
				req.Unit = 0
			} else {
				req.Cursor = cursor
			}
			got, err := s.Content(ctx, req)
			if err != nil {
				b.Fatalf("read %d failed: %v", reads, err)
			}
			reads++
			if got.EndOfSource || got.Continuation == "" {
				break
			}
			cursor = got.Continuation
		}
		if reads < 200 {
			b.Fatalf("expected >= 200 4KiB reads for ~1 MiB book, got %d", reads)
		}
	}
}

func BenchmarkSequential4KiBReads1MiB(b *testing.B) {
	// 100 units * ~10 KiB = ~1 MiB of extracted text (~256 sequential 4 KiB reads).
	root, asset := setupBenchEPUBLibrary(b, 100, 10240)
	benchmarkSequential4KiBReads1MiBWithService(b, New(), root, asset)
}

func BenchmarkSequential4KiBReads1MiBCached(b *testing.B) {
	root, asset := setupBenchEPUBLibrary(b, 100, 10240)
	s := New()
	s.DerivationCache = content.NewDerivationCache(content.DefaultDerivationCacheBytes)
	benchmarkSequential4KiBReads1MiBWithService(b, s, root, asset)
}
