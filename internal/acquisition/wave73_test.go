package acquisition

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestWave73EnsureSafeDirRootBlocksControlAndSymlinkTraversal(t *testing.T) {
	ctx := context.Background()
	tmp := t.TempDir()

	root, norm, err := ensureSafeDirRoot(filepath.Join(tmp, "a", "b"), 0o755, allowOutsideNemalo)
	if err != nil {
		t.Fatalf("expected safe nested dir creation, got %v", err)
	}
	_ = root.Close()
	if !strings.HasSuffix(filepath.ToSlash(norm), "/a/b") {
		t.Fatalf("unexpected normalized path %q", norm)
	}

	if _, _, err := ensureSafeDirRoot(filepath.Join(tmp, ".nemalo", "sub"), 0o755, allowOutsideNemalo); err == nil {
		t.Fatal("expected ensureSafeDirRoot to reject .nemalo path")
	}

	lib := filepath.Join(t.TempDir(), "lib")
	if err := os.MkdirAll(lib, 0o755); err != nil {
		t.Fatal(err)
	}
	if _, err := library.Initialize(ctx, lib); err != nil {
		t.Fatal(err)
	}
	if err := ensureSafeOutputParent(filepath.Join(lib, ".nemalo", "sub")); err == nil {
		t.Fatal("expected ensureSafeOutputParent to reject existing library .nemalo ancestor")
	}
	link := filepath.Join(t.TempDir(), "alias")
	if err := os.Symlink(filepath.Join(lib, ".nemalo"), link); err != nil {
		t.Skipf("symlink creation unavailable in this environment: %v", err)
	}
	target := filepath.Join(link, "out")
	if err := ensureSafeOutputParent(target); err == nil {
		t.Fatal("expected ensureSafeOutputParent to reject symlinked .nemalo ancestor")
	}
	if _, _, err := ensureSafeDirRoot(target, 0o755, allowOutsideNemalo); err == nil {
		t.Fatal("expected ensureSafeDirRoot to reject symlinked .nemalo ancestor")
	}
}

type cancelBodyProvider struct {
	eval   discovery.Evaluation
	cancel context.CancelFunc
}

func (p cancelBodyProvider) Search(context.Context, string, int, int) (discovery.Page, error) {
	return discovery.Page{}, nil
}

func (p cancelBodyProvider) Evaluate(context.Context, string) (discovery.Evaluation, error) {
	return p.eval, nil
}

func (p cancelBodyProvider) Download(context.Context, discovery.OfferedFile) (*http.Response, error) {
	return nil, nil
}

func (p cancelBodyProvider) DownloadFrom(context.Context, discovery.OfferedFile, int64, string) (*http.Response, error) {
	return &http.Response{
		StatusCode:    http.StatusPartialContent,
		ContentLength: 15,
		Header:        http.Header{"ETag": []string{`"v1"`}, "Content-Range": []string{"bytes 5-19/20"}},
		Body:          io.NopCloser(&cancelRead{cancel: p.cancel}),
	}, nil
}

type cancelRead struct {
	cancel context.CancelFunc
}

func (c *cancelRead) Read([]byte) (int, error) {
	if c.cancel != nil {
		c.cancel()
	}
	return 0, errors.New("socket read interrupted")
}

func TestWave73ResumeNormalizesCanceledContextError(t *testing.T) {
	dir := t.TempDir()
	size := int64(20)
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
			MaxBytes: 4096,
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
	if err := os.WriteFile(filepath.Join(dir, "content.epub"), []byte("12345"), 0o600); err != nil {
		t.Fatal(err)
	}
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	ctx, cancel := context.WithCancel(context.Background())
	req := Request{SourceID: "gutenberg:1", File: "book.epub", MaxBytes: 4096}
	_, _, err = resumeTransfer(ctx, time.Now(), cancelBodyProvider{eval: eval, cancel: cancel}, root, dir, eval, file, req, Result{})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context.Canceled after canceled resumed read, got %v", err)
	}
}
