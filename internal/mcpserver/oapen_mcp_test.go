package mcpserver

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/jobs"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/scanner"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

const oapenUUID = "01234567-89ab-4def-8123-456789abcdef"

type oapenStub struct {
	body        string
	files       []discovery.OfferedFile
	complete    bool
	access      string
	evalErr     error
	evaluations int
	downloads   int
}

func (o *oapenStub) Search(context.Context, string, int, int) (discovery.Page, error) {
	return discovery.Page{}, errors.New("OAPEN has no search")
}

func (o *oapenStub) Evaluate(_ context.Context, id string) (discovery.Evaluation, error) {
	o.evaluations++
	if o.evalErr != nil {
		return discovery.Evaluation{}, o.evalErr
	}
	access := o.access
	if access == "" {
		access = discovery.OAPENAccess
	}
	return discovery.Evaluation{Complete: o.complete, ID: id, Source: "oapen", Access: access, Files: o.files}, nil
}

func (o *oapenStub) Download(context.Context, discovery.OfferedFile) (*http.Response, error) {
	o.downloads++
	return &http.Response{StatusCode: http.StatusOK, ContentLength: int64(len(o.body)), Header: http.Header{}, Body: io.NopCloser(strings.NewReader(o.body))}, nil
}

func oapenOriginal(body, name string) discovery.OfferedFile {
	n := int64(len(body))
	sum := md5.Sum([]byte(body))
	return discovery.OfferedFile{
		Name: name, Bytes: &n, MD5: hex.EncodeToString(sum[:]), Access: discovery.OAPENOriginalAccess,
		DownloadURL: "https://library.oapen.org/rest/bitstreams/" + oapenUUID + "/retrieve",
	}
}

func TestProviderCapabilitiesFollowTheServer(t *testing.T) {
	root := t.TempDir()
	store, err := jobs.Open(filepath.Join(t.TempDir(), "jobs"), 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close(); _ = store.Wait(context.Background()) })
	service := app.Service{Scanner: noScanner{t}}
	cases := []struct {
		name              string
		opts              Options
		evaluate, acquire string
		tool              bool
	}{
		{name: "offline", opts: Options{Scopes: []string{root}, Version: "test"}, evaluate: "implemented", acquire: "implemented"},
		{name: "network", opts: Options{Scopes: []string{root}, Network: true, Version: "test"}, evaluate: "enabled", acquire: "implemented"},
		{name: "write", opts: Options{Scopes: []string{root}, Write: true, Jobs: store, Version: "test"}, evaluate: "implemented", acquire: "implemented"},
		{name: "both", opts: Options{Scopes: []string{root}, Write: true, Network: true, Jobs: store, Version: "test"}, evaluate: "enabled", acquire: "enabled", tool: true},
	}
	for _, tc := range cases {
		s := connect(t, service, tc.opts)
		_, env := call(t, s, "nemalo_capabilities", map[string]any{})
		providers, _ := env["data"].(map[string]any)["providers"].(map[string]any)
		if providers["schema_version"] != float64(1) || providers["note"] == "" {
			t.Fatal(tc.name, providers)
		}
		if got := operationState(t, providers, "oapen", "evaluate", ""); got != tc.evaluate {
			t.Fatal(tc.name, "evaluate", got)
		}
		if got := operationState(t, providers, "oapen", "acquire", "file"); got != tc.acquire {
			t.Fatal(tc.name, "acquire", got)
		}
		if got := operationState(t, providers, "gutenberg", "acquire", "file"); got != "unavailable" {
			t.Fatal(tc.name, "gutenberg", got)
		}
		if got := operationState(t, providers, "oapen", "search", ""); got != "unavailable" {
			t.Fatal(tc.name, "search", got)
		}
		names := listedToolNames(t, s)
		has := false
		for _, name := range names {
			if name == "acquisition_start" {
				has = true
			}
		}
		if has != tc.tool {
			t.Fatal(tc.name, "tool", has, names)
		}
	}
}

func listedToolNames(t *testing.T, s interface {
	ListTools(context.Context, *mcp.ListToolsParams) (*mcp.ListToolsResult, error)
}) []string {
	t.Helper()
	list, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := make([]string, 0, len(list.Tools))
	for _, tool := range list.Tools {
		names = append(names, tool.Name)
	}
	return names
}

func operationState(t *testing.T, providers map[string]any, provider, operation, selection string) string {
	t.Helper()
	raw, _ := providers["operations"].([]any)
	for _, item := range raw {
		op := item.(map[string]any)
		gotSelection, _ := op["selection"].(string)
		if op["provider"] == provider && op["operation"] == operation && gotSelection == selection {
			reason, _ := op["reason"].(string)
			if op["state"] == "enabled" && reason != "" {
				t.Fatal("enabled operation carried a reason", op)
			}
			return op["state"].(string)
		}
	}
	t.Fatal("missing operation", provider, operation, selection)
	return ""
}

func TestOAPENAcquisitionJourneyPreservesThePacket(t *testing.T) {
	root := t.TempDir()
	if _, err := library.Initialize(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	intake := t.TempDir()
	store, err := jobs.Open(filepath.Join(t.TempDir(), "jobs"), 2, 4)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close(); _ = store.Wait(context.Background()) })
	body := "%PDF-1.7\n%%EOF"
	stub := &oapenStub{body: body, complete: true, files: []discovery.OfferedFile{oapenOriginal(body, "book.pdf")}}
	service := app.Service{Scanner: noScanner{t}, Providers: map[string]app.Searcher{"oapen": stub}}
	s := connect(t, service, Options{Scopes: []string{root, intake}, Write: true, Network: true, Jobs: store, Version: "test"})
	output := filepath.Join(intake, "packet")
	res, env := call(t, s, "acquisition_start", map[string]any{"source_id": "oapen:20.500.12657/25287", "file": "book.pdf", "output": output, "library": root, "no_scan": true})
	if res.IsError {
		t.Fatal(env)
	}
	j := waitJob(t, store, env["data"].(map[string]any)["id"].(string))
	if j.Status != jobs.Succeeded || j.Result.(map[string]any)["complete"] != true || stub.downloads != 1 || stub.evaluations != 1 {
		t.Fatalf("%+v evaluations %d downloads %d", j, stub.evaluations, stub.downloads)
	}
	kept, err := os.ReadFile(filepath.Join(output, "content.pdf"))
	if err != nil || string(kept) != body {
		t.Fatal(err, string(kept))
	}
	res, env = call(t, s, "library_import_preview", map[string]any{"library": root, "source": output})
	if res.IsError {
		t.Fatal(env)
	}
	preview := env["data"].(map[string]any)
	if preview["source_evidence"].(map[string]any)["source_id"] != "oapen:20.500.12657/25287" {
		t.Fatal(env)
	}
	res, env = call(t, s, "library_import_apply", map[string]any{"library": root, "source": output, "plan": preview["plan"]})
	if res.IsError || env["data"].(map[string]any)["applied"] != true {
		t.Fatal(env)
	}
	again, err := os.ReadFile(filepath.Join(output, "content.pdf"))
	if err != nil || string(again) != body {
		t.Fatal("import changed the intake bytes", err)
	}
	before := stub.downloads
	res, env = call(t, s, "acquisition_start", map[string]any{"source_id": "oapen:20.500.12657/25287", "file": "book.pdf", "output": output, "no_scan": true})
	if res.IsError {
		t.Fatal(env)
	}
	againJob := waitJob(t, store, env["data"].(map[string]any)["id"].(string))
	if againJob.Status == jobs.Succeeded || stub.downloads != before {
		t.Fatal("a second start adopted or repeated the packet", againJob.Status, stub.downloads, before)
	}
}

func TestOAPENAcquisitionRefusesBeforeTransfer(t *testing.T) {
	root := t.TempDir()
	intake := t.TempDir()
	store, err := jobs.Open(filepath.Join(t.TempDir(), "jobs"), 2, 8)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close(); _ = store.Wait(context.Background()) })
	body := "%PDF-1.7\n%%EOF"
	original := oapenOriginal(body, "book.pdf")
	text := original
	text.Access = "oapen_text"
	duplicate := []discovery.OfferedFile{original, original}
	sum := md5.Sum([]byte("other"))
	mismatch := original
	mismatch.MD5 = hex.EncodeToString(sum[:])
	cases := []struct {
		name      string
		stub      *oapenStub
		args      map[string]any
		downloads int
	}{
		{name: "missing", stub: &oapenStub{body: body, complete: true, files: []discovery.OfferedFile{original}}, args: map[string]any{"file": "other.pdf"}},
		{name: "duplicate", stub: &oapenStub{body: body, complete: true, files: duplicate}, args: map[string]any{"file": "book.pdf"}},
		{name: "incomplete", stub: &oapenStub{body: body, files: []discovery.OfferedFile{original}}, args: map[string]any{"file": "book.pdf"}},
		{name: "withheld", stub: &oapenStub{body: body, complete: true, access: "withheld", files: []discovery.OfferedFile{original}}, args: map[string]any{"file": "book.pdf"}},
		{name: "not original", stub: &oapenStub{body: body, complete: true, files: []discovery.OfferedFile{text}}, args: map[string]any{"file": "book.pdf"}},
		{name: "quota", stub: &oapenStub{evalErr: errors.New("quota")}, args: map[string]any{"file": "book.pdf"}},
		{name: "checksum", stub: &oapenStub{body: body, complete: true, files: []discovery.OfferedFile{mismatch}}, args: map[string]any{"file": "book.pdf"}, downloads: 1},
	}
	service := app.Service{Scanner: noScanner{t}, Providers: map[string]app.Searcher{}}
	s := connect(t, service, Options{Scopes: []string{root, intake}, Write: true, Network: true, Jobs: store, Version: "test"})
	for i, tc := range cases {
		service.Providers["oapen"] = tc.stub
		output := filepath.Join(intake, tc.name)
		args := map[string]any{"source_id": "oapen:20.500.12657/25287", "output": output, "no_scan": true}
		for k, v := range tc.args {
			args[k] = v
		}
		res, env := call(t, s, "acquisition_start", args)
		if res.IsError {
			t.Fatal(tc.name, env)
		}
		j := waitJob(t, store, env["data"].(map[string]any)["id"].(string))
		if j.Status == jobs.Succeeded || tc.stub.downloads != tc.downloads {
			t.Fatal(tc.name, j.Status, tc.stub.downloads, i)
		}
	}
}

func TestOAPENDetectionDoesNotPublishIntake(t *testing.T) {
	intake := t.TempDir()
	store, err := jobs.Open(filepath.Join(t.TempDir(), "jobs"), 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close(); _ = store.Wait(context.Background()) })
	body := "%PDF-1.7\n%%EOF"
	stub := &oapenStub{body: body, complete: true, files: []discovery.OfferedFile{oapenOriginal(body, "book.pdf")}}
	service := app.Service{Scanner: statusScanner("findings"), Quarantine: filepath.Join(t.TempDir(), "quarantine"), Providers: map[string]app.Searcher{"oapen": stub}}
	s := connect(t, service, Options{Scopes: []string{intake}, Write: true, Network: true, Jobs: store, Version: "test"})
	res, env := call(t, s, "acquisition_start", map[string]any{"source_id": "oapen:20.500.12657/25287", "file": "book.pdf", "output": filepath.Join(intake, "packet")})
	if res.IsError {
		t.Fatal(env)
	}
	j := waitJob(t, store, env["data"].(map[string]any)["id"].(string))
	result, _ := j.Result.(map[string]any)
	if j.Status == jobs.Succeeded || result["complete"] == true || result["status"] != "detected_quarantined" || stub.downloads != 1 {
		t.Fatal(j.Status, result, stub.downloads)
	}
	if _, err := os.Stat(filepath.Join(intake, "packet", "content.pdf")); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("detected bytes stayed in the packet", err)
	}
}

type statusScanner string

func (s statusScanner) Scan(context.Context, string) scanner.Result {
	return scanner.Result{Status: string(s)}
}

type cancelOAPEN struct {
	oapenStub
	started chan struct{}
}

func (c *cancelOAPEN) Download(ctx context.Context, _ discovery.OfferedFile) (*http.Response, error) {
	c.downloads++
	close(c.started)
	<-ctx.Done()
	return nil, ctx.Err()
}

func TestOAPENAcquisitionCancelStopsBeforeASecondTransfer(t *testing.T) {
	intake := t.TempDir()
	store, err := jobs.Open(filepath.Join(t.TempDir(), "jobs"), 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close(); _ = store.Wait(context.Background()) })
	body := "%PDF-1.7\n%%EOF"
	stub := &cancelOAPEN{oapenStub: oapenStub{body: body, complete: true, files: []discovery.OfferedFile{oapenOriginal(body, "book.pdf")}}, started: make(chan struct{})}
	service := app.Service{Scanner: noScanner{t}, Providers: map[string]app.Searcher{"oapen": stub}}
	s := connect(t, service, Options{Scopes: []string{intake}, Write: true, Network: true, Jobs: store, Version: "test"})
	res, env := call(t, s, "acquisition_start", map[string]any{"source_id": "oapen:20.500.12657/25287", "file": "book.pdf", "output": filepath.Join(intake, "packet"), "no_scan": true})
	if res.IsError {
		t.Fatal(env)
	}
	id := env["data"].(map[string]any)["id"].(string)
	<-stub.started
	if res, env := call(t, s, "job_cancel", map[string]any{"id": id}); res.IsError {
		t.Fatal(env)
	}
	j := waitJob(t, store, id)
	if j.Status != jobs.Cancelled || stub.downloads != 1 {
		t.Fatal(j.Status, stub.downloads)
	}
}
