package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestWave55GutenbergEncodingETagRetryAndRecordingSaturation(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("fake"))
	}))
	defer srv.Close()

	dir := t.TempDir()
	f, err := os.Create(filepath.Join(dir, "pg_catalog.csv"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	_, _, _, err = downloadCatalog(context.Background(), srv.Client(), srv.URL+"/pg_catalog.csv", dir, f)
	if err == nil || (!strings.Contains(err.Error(), "compressed transfer encoding") && !strings.Contains(err.Error(), "Content-Encoding")) {
		t.Fatalf("expected compressed transfer encoding refusal, got %v", err)
	}

	if retryCatalog(context.Background(), errors.New("temporary"), 100, 100, `"v1"`, 1) {
		t.Fatal("expected retryCatalog to return false when n >= total")
	}

	// Recording declared_bytes must saturate at math.MaxInt64 instead of wrapping negative.
	b1 := int64(math.MaxInt64)
	b2 := int64(100)
	f1 := archiveFile{Name: "a.mp3", Format: "VBR MP3", Size: json.RawMessage(`"9223372036854775807"`)}
	f2 := archiveFile{Name: "b.mp3", Format: "VBR MP3", Size: json.RawMessage(`"100"`)}
	recs := recordings([]archiveFile{f1, f2}, []OfferedFile{{Bytes: &b1}, {Bytes: &b2}})
	if len(recs) != 1 {
		t.Fatalf("got %d recordings, want 1", len(recs))
	}
	if recs[0].Bytes != math.MaxInt64 {
		t.Fatalf("expected saturated MaxInt64, got %d", recs[0].Bytes)
	}
}
