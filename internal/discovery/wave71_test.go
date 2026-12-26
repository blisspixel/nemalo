package discovery

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/blisspixel/nemalo/internal/safeio"
)

type failingFirstReadCloser struct {
	err    error
	closed bool
}

func (f *failingFirstReadCloser) Read([]byte) (int, error) { return 0, f.err }
func (f *failingFirstReadCloser) Close() error             { f.closed = true; return nil }

func TestWave71PDFMagicBodyPropagatesTransportError(t *testing.T) {
	sentinel := errors.New("connection reset")
	rc := &failingFirstReadCloser{err: sentinel}
	body := &pdfMagicBody{rc: rc}
	buf := make([]byte, 16)
	_, err := body.Read(buf)
	if !errors.Is(err, sentinel) {
		t.Fatalf("expected transport error %v, got %v", sentinel, err)
	}
	if !rc.closed {
		t.Fatal("expected underlying body to be closed on transport error")
	}
	// Truncated EOF still reports the non-PDF signature error.
	eofBody := &pdfMagicBody{rc: io.NopCloser(http.NoBody)}
	if _, err := eofBody.Read(buf); err == nil || errors.Is(err, io.EOF) {
		t.Fatalf("expected non-PDF error on empty body, got %v", err)
	}
}

func TestWave71ChunkedGutenbergCatalogChecksSpace(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/csv")
		// Write without Content-Length using Flusher to force chunked transfer.
		if f, ok := w.(http.Flusher); ok {
			_, _ = w.Write([]byte("Text#,Title\n1,Test\n"))
			f.Flush()
		}
	}))
	defer srv.Close()

	// Confirm downloadCatalog compiles and passes a positive need on chunked responses
	// by verifying EnsureSpace is invoked with > 0 when total == -1.
	prevSpace := safeio.FreeSpace
	defer func() { safeio.FreeSpace = prevSpace }()
	var gotDir string
	safeio.FreeSpace = func(dir string, _ *os.Root) (int64, error) {
		gotDir = dir
		return 1024, nil // well below 64 MiB reserve + maxCatalogBytes
	}
	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "pg_catalog.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	_, _, _, err = downloadCatalog(context.Background(), srv.Client(), srv.URL+"/pg_catalog.csv", dir, f)
	if err == nil {
		t.Fatal("expected chunked catalog download to fail EnsureSpace when free space is tiny")
	}
	if gotDir == "" {
		t.Fatal("expected safeio.FreeSpace to be called for chunked catalog download")
	}
}
