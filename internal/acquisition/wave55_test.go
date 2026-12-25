package acquisition

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/blisspixel/nemalo/internal/discovery"
)

type stubRangeProvider struct {
	eval discovery.Evaluation
}

func (p stubRangeProvider) Search(context.Context, string, int, int) (discovery.Page, error) {
	return discovery.Page{}, nil
}

func (p stubRangeProvider) Evaluate(context.Context, string) (discovery.Evaluation, error) {
	return p.eval, nil
}

func (p stubRangeProvider) Download(context.Context, discovery.OfferedFile) (*http.Response, error) {
	return nil, nil
}

func (p stubRangeProvider) DownloadFrom(context.Context, discovery.OfferedFile, int64, string) (*http.Response, error) {
	return nil, nil
}

func TestWave55ResumeTransferClampsIntentMaxBytes(t *testing.T) {
	dir := t.TempDir()
	size := DefaultMaxBytes("book.epub") + 1
	file := discovery.OfferedFile{
		Name:        "book.epub",
		Format:      "EPUB",
		Access:      discovery.GutenbergEPUBAccess,
		DownloadURL: "https://example.invalid/book.epub",
		Bytes:       &size,
	}
	eval := discovery.Evaluation{ID: "gutenberg:1", Source: "gutenberg", Files: []discovery.OfferedFile{file}}
	intent := Intent{
		SchemaVersion: 1,
		Request: Request{
			SourceID: "gutenberg:1",
			File:     "book.epub",
			MaxBytes: math.MaxInt64,
		},
		Selection: eval,
	}
	rec := transferRecord{
		SchemaVersion: 1,
		Status:        http.StatusOK,
		ETag:          `"v1"`,
		StrongETag:    true,
		ContentLength: size,
		FinalURL:      file.DownloadURL,
		File:          "book.epub",
	}
	writeJSON := func(name string, v any) {
		b, err := json.Marshal(v)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, name), b, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	writeJSON("intent.json", intent)
	writeJSON("transfer.json", rec)
	if err := os.WriteFile(filepath.Join(dir, "content.epub"), []byte("partial"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()
	req := Request{SourceID: "gutenberg:1", File: "book.epub", MaxBytes: 1024}
	_, _, err = resumeTransfer(context.Background(), time.Now(), stubRangeProvider{eval: eval}, root, dir, eval, file, req, Result{})
	if err == nil || !strings.Contains(err.Error(), "inside the budget") {
		t.Fatalf("expected inflated intent.Request.MaxBytes to be clamped to DefaultMaxBytes, got %v", err)
	}
}
