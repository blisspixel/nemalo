package content

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"

	"github.com/blisspixel/nemalo/internal/library"
)

func TestDerivationCacheDifferentialAndByteBound(t *testing.T) {
	ctx := context.Background()
	cache := NewDerivationCache(64 << 20)

	chapters := make([]string, 25)
	for i := range chapters {
		chapters[i] = fmt.Sprintf(`<p id="p%d">Paragraph %02d with shared quotation alpha.</p><img src="missing.png" alt="fig %d"/>`, i, i, i)
	}
	epubReq := fixture(t, chapters, func(files map[string]string) {
		files["nav.xhtml"] = `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><nav epub:type="toc"><ol><li><a href="unit0.xhtml#p0">Start</a></li></ol></nav><nav epub:type="page-list"><ol><li><a href="unit0.xhtml#p0">i</a></li></ol></nav></body></html>`
		files["book.opf"] = stringsReplaceOnce(files["book.opf"], `</manifest>`, `<item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/></manifest>`)
	})

	pdfRoot, pdfAsset := importPDF(t, pdfFixture(t))
	pdfReq := Request{SchemaVersion: 1, Catalog: pdfRoot, Root: pdfRoot, AssetID: pdfAsset, MaxBytes: 4096, Representation: "pdf-text/1"}

	plainEPUB := fixture(t, []string{"<p>Plain chapter one text.</p>", "<p>Plain chapter two text.</p>"}, nil)

	requests := []struct {
		name string
		req  Request
	}{
		{"epub_text2_units", withUnitsOnly(epubReq, "epub-text/2")},
		{"epub_text2_read", withRead(epubReq, "epub-text/2", 0, 128)},
		{"epub_text2_locate", withLocate(epubReq, "epub-text/2", "alpha")},
		{"epub_nav1_units", withUnitsOnly(epubReq, "epub-nav/1")},
		{"epub_nav1_read", withRead(epubReq, "epub-nav/1", 0, 64)},
		{"epub_pagelist_units", withUnitsOnly(epubReq, "epub-page-list/1")},
		{"epub_pagelist_read", withLabel(epubReq, "epub-page-list/1", "i")},
		{"epub_text1_read", withRead(plainEPUB, "epub-text/1", 0, 64)},
		{"pdf_text1_units", withUnitsOnly(pdfReq, "pdf-text/1")},
		{"pdf_text1_read", withRead(pdfReq, "pdf-text/1", 1, 64)},
		{"pdf_text1_locate", withLocate(pdfReq, "pdf-text/1", "finding")},
	}

	for _, tc := range requests {
		t.Run(tc.name, func(t *testing.T) {
			uncached, err1 := Get(ctx, tc.req)
			cached1, err2 := GetWithOptions(ctx, tc.req, Options{Cache: cache})
			cached2, err3 := GetWithOptions(ctx, tc.req, Options{Cache: cache})
			if (err1 != nil) != (err2 != nil) || (err1 != nil) != (err3 != nil) {
				t.Fatalf("error mismatch: uncached=%v cached1=%v cached2=%v", err1, err2, err3)
			}
			b1, _ := json.Marshal(uncached)
			b2, _ := json.Marshal(cached1)
			b3, _ := json.Marshal(cached2)
			if string(b1) != string(b2) || string(b1) != string(b3) {
				t.Fatalf("result mismatch:\nuncached=%s\ncached1=%s\ncached2=%s", b1, b2, b3)
			}
		})
	}
	if cache.Hits() == 0 || cache.Misses() == 0 || cache.UsedBytes() <= 0 || cache.UsedBytes() > 64<<20 {
		t.Fatalf("unexpected cache stats: hits=%d misses=%d used=%d", cache.Hits(), cache.Misses(), cache.UsedBytes())
	}

	// Sequential reads verify bytes every time while reusing EPUB derivation.
	extractBefore := EPUBExtractCount()
	verifyBefore := AssetVerifyCount()
	for i := 0; i < 10; i++ {
		r := withRead(epubReq, "epub-text/2", i, 64)
		if _, err := GetWithOptions(ctx, r, Options{Cache: cache}); err != nil {
			t.Fatal(err)
		}
	}
	if verifyDelta := AssetVerifyCount() - verifyBefore; verifyDelta != 10 {
		t.Fatalf("expected 10 asset verifications, got %d", verifyDelta)
	}
	if extractDelta := EPUBExtractCount() - extractBefore; extractDelta != 0 {
		t.Fatalf("expected 0 extra EPUB extractions on cached book, got %d", extractDelta)
	}
}

func TestDerivationCacheStillDetectsChangedSourceOnDisk(t *testing.T) {
	ctx := context.Background()
	cache := NewDerivationCache(8 << 20)
	root := t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	srcDir := t.TempDir()
	srcFile := filepath.Join(srcDir, "book.epub")
	req := fixture(t, []string{"<p>Original verified text.</p>"}, nil)
	origBytes, err := os.ReadFile(filepath.Join(req.Root, "book.epub"))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(srcFile, origBytes, 0o600); err != nil {
		t.Fatal(err)
	}
	imp, err := library.Import(ctx, library.ImportRequest{Library: root, Source: srcFile, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	managedReq := Request{SchemaVersion: 1, Catalog: root, Root: root, AssetID: imp.AssetID, MaxBytes: 64, Representation: "epub-text/2"}
	if _, err := GetWithOptions(ctx, managedReq, Options{Cache: cache}); err != nil {
		t.Fatal(err)
	}
	// Tamper stored asset bytes without changing size; verification must still fail.
	stored := filepath.Join(root, filepath.FromSlash(imp.Path))
	tampered := append([]byte(nil), origBytes...)
	tampered[len(tampered)-1] ^= 0xff
	if err := os.Chmod(stored, 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(stored, tampered, 0o600); err != nil {
		t.Fatal(err)
	}
	got, err := GetWithOptions(ctx, managedReq, Options{Cache: cache})
	if err == nil || got.Status != "changed_source" {
		t.Fatalf("expected changed_source with warm cache, got status=%q err=%v", got.Status, err)
	}
}

func TestDerivationCacheEvictionSingleFlightAndCancellation(t *testing.T) {
	ctx := context.Background()
	// Tiny cap forces eviction across books and skips oversized views.
	tiny := NewDerivationCache(12000)
	var reqs []Request
	for i := 0; i < 6; i++ {
		body := fmt.Sprintf("<p>Book %d %s</p>", i, makePad("word", 60))
		reqs = append(reqs, withRead(fixture(t, []string{body}, nil), "epub-text/2", 0, 64))
	}
	for _, r := range reqs {
		if _, err := GetWithOptions(ctx, r, Options{Cache: tiny}); err != nil {
			t.Fatal(err)
		}
		if tiny.UsedBytes() > 12000 {
			t.Fatalf("cache exceeded bound: used=%d > 12000", tiny.UsedBytes())
		}
	}
	// Oversized entry (> cache cap) must not be stored.
	impossible := NewDerivationCache(64)
	if _, err := GetWithOptions(ctx, reqs[0], Options{Cache: impossible}); err != nil {
		t.Fatal(err)
	}
	if impossible.UsedBytes() != 0 || impossible.EntryCount() != 0 {
		t.Fatalf("oversized entry stored: used=%d count=%d", impossible.UsedBytes(), impossible.EntryCount())
	}

	// Single-flight concurrent reads under -race and independent cancellation.
	sfCache := NewDerivationCache(16 << 20)
	var wg sync.WaitGroup
	errs := make([]error, 16)
	results := make([]Result, 16)
	for i := 0; i < 16; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			cctx := ctx
			if idx == 0 {
				var cancel context.CancelFunc
				cctx, cancel = context.WithCancel(ctx)
				cancel()
			}
			results[idx], errs[idx] = GetWithOptions(cctx, reqs[1], Options{Cache: sfCache})
		}(i)
	}
	wg.Wait()
	if !errors.Is(errs[0], context.Canceled) {
		t.Fatalf("expected cancelled caller 0 to fail with Canceled, got %v", errs[0])
	}
	for i := 1; i < 16; i++ {
		if errs[i] != nil {
			t.Fatalf("concurrent caller %d failed: %v", i, errs[i])
		}
		if !reflect.DeepEqual(results[i], results[1]) {
			t.Fatalf("concurrent caller %d differed from caller 1", i)
		}
	}
}

func TestDerivationCacheCancelledWaiterAllowsFreshBuild(t *testing.T) {
	c := NewDerivationCache(1 << 20)
	key := cacheKey{kind: "test", sha256: "abc", bytes: 10, extractor: "v1", representation: "epub-text/2"}
	started := make(chan struct{})
	release := make(chan struct{})
	calls := 0

	ctx1, cancel1 := context.WithCancel(context.Background())
	err1Ch := make(chan error, 1)
	go func() {
		_, err := c.getOrBuild(ctx1, key, func(buildCtx context.Context) (any, int64, error) {
			calls++
			if calls == 1 {
				close(started)
				<-release
				<-buildCtx.Done()
				return nil, 0, buildCtx.Err()
			}
			return "fresh", 5, nil
		})
		err1Ch <- err
	}()
	<-started
	cancel1()
	if err := <-err1Ch; !errors.Is(err, context.Canceled) {
		t.Fatalf("expected Canceled for caller 1, got %v", err)
	}

	// Caller 2 arrives BEFORE caller 1's blocked build returns; it must start
	// a fresh build rather than attaching to caller 1's cancelled buildCtx.
	val, err := c.getOrBuild(context.Background(), key, func(context.Context) (any, int64, error) {
		calls++
		return "fresh", 5, nil
	})
	close(release)
	if err != nil || val != "fresh" {
		t.Fatalf("caller 2 attached to cancelled inflight build: val=%v err=%v", val, err)
	}
}

func TestDerivationCacheInitiatorDeadlineAndPanicRecovery(t *testing.T) {
	c := NewDerivationCache(1 << 20)
	key := cacheKey{kind: "test", sha256: "dead", bytes: 1, extractor: "v1", representation: "epub-text/2"}
	started := make(chan struct{})
	release := make(chan struct{})

	ctxShort, cancelShort := context.WithTimeout(context.Background(), 20*time.Millisecond)
	defer cancelShort()
	errShortCh := make(chan error, 1)
	go func() {
		_, err := c.getOrBuild(ctxShort, key, func(buildCtx context.Context) (any, int64, error) {
			close(started)
			<-release
			if err := buildCtx.Err(); err != nil {
				return nil, 0, err
			}
			return "ok", 2, nil
		})
		errShortCh <- err
	}()
	<-started

	ctxLong, cancelLong := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelLong()
	resLongCh := make(chan string, 1)
	errLongCh := make(chan error, 1)
	go func() {
		v, err := c.getOrBuild(ctxLong, key, func(context.Context) (any, int64, error) {
			return "should-not-run", 2, nil
		})
		if err == nil {
			resLongCh <- v.(string)
		}
		errLongCh <- err
	}()

	time.Sleep(50 * time.Millisecond)
	close(release)
	if err := <-errShortCh; !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("expected DeadlineExceeded for short caller, got %v", err)
	}
	if err := <-errLongCh; err != nil {
		t.Fatalf("long caller failed due to initiator deadline: %v", err)
	}
	if got := <-resLongCh; got != "ok" {
		t.Fatalf("unexpected long caller result: %q", got)
	}

	panicKey := cacheKey{kind: "test", sha256: "panic", bytes: 1, extractor: "v1", representation: "epub-text/2"}
	if _, err := c.getOrBuild(context.Background(), panicKey, func(context.Context) (any, int64, error) {
		panic("boom")
	}); err == nil {
		t.Fatal("expected error when derivation builder panics")
	}
}

func TestGetWithOptionsClearsBreaksAndUnsupportedUnitsOnError(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	req := fixture(t, []string{`<p>Alpha</p><p>Beta</p>`}, nil)
	cancel()
	got, err := GetWithOptions(ctx, req, Options{})
	if err == nil {
		t.Fatal("expected cancelled error")
	}
	if len(got.Breaks) != 0 || len(got.UnsupportedUnits) != 0 {
		t.Fatalf("expected Breaks and UnsupportedUnits cleared on error, got breaks=%v unsupported=%v", got.Breaks, got.UnsupportedUnits)
	}
}

func withUnitsOnly(base Request, rep string) Request {
	r := base
	r.Representation = rep
	r.UnitsOnly = true
	return r
}

func withRead(base Request, rep string, unit, maxBytes int) Request {
	r := base
	r.Representation = rep
	r.Unit = unit
	r.MaxBytes = maxBytes
	return r
}

func withLocate(base Request, rep, find string) Request {
	r := base
	r.Representation = rep
	r.Find = find
	return r
}

func withLabel(base Request, rep, label string) Request {
	r := base
	r.Representation = rep
	r.Label = label
	return r
}

func makePad(word string, n int) string {
	out := make([]byte, 0, n*(len(word)+1))
	for i := 0; i < n; i++ {
		if i > 0 {
			out = append(out, ' ')
		}
		out = append(out, word...)
	}
	return string(out)
}

func stringsReplaceOnce(s, old, repl string) string {
	for i := 0; i+len(old) <= len(s); i++ {
		if s[i:i+len(old)] == old {
			return s[:i] + repl + s[i+len(old):]
		}
	}
	return s
}
