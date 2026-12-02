package mcpserver

import (
	"context"
	"crypto/md5"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/jobs"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/scanner"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type cleanScanner struct{}

func (cleanScanner) Scan(context.Context, string) scanner.Result {
	return scanner.Result{Status: "no_detections_reported", Tool: "test"}
}

// archiveStub offers one PDF and serves its bytes; nothing reaches a network.
type archiveStub struct{ body string }

func (a archiveStub) Search(context.Context, string, int, int) (discovery.Page, error) {
	return discovery.Page{}, nil
}

func (a archiveStub) Evaluate(_ context.Context, id string) (discovery.Evaluation, error) {
	n := int64(len(a.body))
	sum := md5.Sum([]byte(a.body))
	return discovery.Evaluation{Complete: true, ID: id, Source: "archive", Access: "no_item_restriction_declared", Title: []string{"A title"},
		Files: []discovery.OfferedFile{{Name: "paper.pdf", Bytes: &n, MD5: hex.EncodeToString(sum[:]), Access: "public_file_candidate", DownloadURL: "https://archive.org/download/demo/paper.pdf"}}}, nil
}

func (a archiveStub) Download(context.Context, discovery.OfferedFile) (*http.Response, error) {
	return &http.Response{StatusCode: 200, ContentLength: int64(len(a.body)), Header: http.Header{}, Body: io.NopCloser(strings.NewReader(a.body))}, nil
}

func waitJob(t *testing.T, s interface {
	Get(string) (jobs.Job, error)
}, id string) jobs.Job {
	t.Helper()
	for deadline := time.Now().Add(20 * time.Second); time.Now().Before(deadline); time.Sleep(20 * time.Millisecond) {
		j, err := s.Get(id)
		if err != nil {
			t.Fatal(err)
		}
		if j.Status != jobs.Queued && j.Status != jobs.Running {
			return j
		}
	}
	t.Fatal("job did not finish")
	return jobs.Job{}
}

// Long operations start as durable jobs that finish after the call returns,
// within scope, and their state is read back through job_get and job_list.
func TestJobToolsRunAcquisitionAndRescanDurably(t *testing.T) {
	root := t.TempDir()
	if _, err := library.Initialize(context.Background(), root); err != nil {
		t.Fatal(err)
	}
	intake := t.TempDir()
	store, err := jobs.Open(filepath.Join(t.TempDir(), "jobs"), 2, 8)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close(); _ = store.Wait(context.Background()) })
	service := app.Service{Scanner: cleanScanner{}, Quarantine: filepath.Join(t.TempDir(), "quarantine"), Providers: map[string]app.Searcher{"archive": archiveStub{body: "%PDF-1.7\n%%EOF"}}}
	if names := writeToolNames(t, connect(t, service, Options{Scopes: []string{root, intake}, Write: true, Version: "test"})); slices.Contains(names, "job_get") {
		t.Fatal("job tools without a store", names)
	}
	if names := writeToolNames(t, connect(t, service, Options{Scopes: []string{root, intake}, Write: true, Jobs: store, Version: "test"})); slices.Contains(names, "acquisition_start") || !slices.Contains(names, "library_rescan_start") {
		t.Fatal("acquisition without network, or rescan missing", names)
	}
	s := connect(t, service, Options{Scopes: []string{root, intake}, Write: true, Network: true, Jobs: store, Version: "test"})
	names := writeToolNames(t, s)
	for _, want := range []string{"acquisition_start", "library_rescan_start", "job_get", "job_list", "job_cancel"} {
		if !slices.Contains(names, want) {
			t.Fatal("missing", want, names)
		}
	}
	for name, args := range map[string]map[string]any{
		"outside scope":   {"source_id": "archive:demo", "file": "paper.pdf", "output": filepath.Join(t.TempDir(), "packet")},
		"both kinds":      {"source_id": "archive:demo", "file": "paper.pdf", "recording_format": "64Kbps MP3", "output": filepath.Join(intake, "packet")},
		"no name":         {"source_id": "archive:demo", "file": "paper.pdf", "output": intake + string(filepath.Separator) + ".."},
		"gutenberg":       {"source_id": "gutenberg:1342", "file": "1342.epub.noimages", "output": filepath.Join(intake, "gutenberg")},
		"arxiv":           {"source_id": "arxiv:1706.03762v7", "file": "1706.03762v7.pdf", "output": filepath.Join(intake, "arxiv")},
		"pmc":             {"source_id": "pmc:PMC1.1", "file": "PMC1.1.pdf", "output": filepath.Join(intake, "pmc")},
		"doi":             {"source_id": "doi:10.1234/x", "file": "paper.pdf", "output": filepath.Join(intake, "doi")},
		"url":             {"source_id": "https://library.oapen.org/handle/20.500.12657/25287", "file": "book.pdf", "output": filepath.Join(intake, "url")},
		"doab":            {"source_id": "oapen:20.500.12854/26303", "file": "book.pdf", "output": filepath.Join(intake, "doab")},
		"oapen recording": {"source_id": "oapen:20.500.12657/25287", "recording_format": "64Kbps MP3", "output": filepath.Join(intake, "oapen-recording")},
		"oapen resume":    {"source_id": "oapen:20.500.12657/25287", "file": "book.pdf", "output": filepath.Join(intake, "oapen-resume"), "resume": true},
	} {
		if res, _ := call(t, s, "acquisition_start", args); !res.IsError {
			t.Fatal(name, "started")
		}
	}
	res, env := call(t, s, "acquisition_start", map[string]any{"source_id": "archive:demo", "file": "paper.pdf", "output": filepath.Join(intake, "packet")})
	if res.IsError {
		t.Fatal(env)
	}
	id := env["data"].(map[string]any)["id"].(string)
	j := waitJob(t, store, id)
	if j.Status != jobs.Succeeded || j.Kind != "acquire" || j.Result.(map[string]any)["complete"] != true {
		t.Fatalf("%+v", j)
	}
	if j.Context != nil {
		t.Fatal("omitted acquisition library invented context", j.Context)
	}
	if _, err := os.Stat(filepath.Join(intake, "packet", "receipt.json")); err != nil {
		t.Fatal("the job did not write its packet", err)
	}
	_, env = call(t, s, "job_get", map[string]any{"id": id})
	if env["data"].(map[string]any)["status"] != jobs.Succeeded {
		t.Fatal(env)
	}
	if res, _ := call(t, s, "job_cancel", map[string]any{"id": id}); !res.IsError {
		t.Fatal("a finished job was cancelled")
	}
	if _, err := library.Import(context.Background(), library.ImportRequest{Library: root, Source: filepath.Join(intake, "packet"), Apply: true}); err != nil {
		t.Fatal(err)
	}
	_, env = call(t, s, "library_rescan_start", map[string]any{"library": root})
	rescan := waitJob(t, store, env["data"].(map[string]any)["id"].(string))
	if rescan.Status != jobs.Succeeded || rescan.Kind != "library_rescan" {
		t.Fatalf("%+v", rescan)
	}
	binding, ok := rescan.Context.(map[string]any)
	if !ok || binding["schema"] != "nemalo-job-library/1" || binding["library_id"] == "" {
		t.Fatal("rescan omitted immutable context", rescan.Context)
	}
	_, env = call(t, s, "job_list", map[string]any{})
	if listed, _ := env["data"].([]any); len(listed) != 2 {
		t.Fatal(env)
	}
	if res, _ := call(t, s, "job_get", map[string]any{"id": "job:nothing"}); !res.IsError {
		t.Fatal("an unknown job was found")
	}
	// A server with other scopes sees none of these jobs.
	elsewhere := connect(t, service, Options{Scopes: []string{t.TempDir()}, Write: true, Jobs: store, Version: "test"})
	if _, env := call(t, elsewhere, "job_list", map[string]any{}); len(env["data"].([]any)) != 0 {
		t.Fatal("jobs outside scope were listed", env)
	}
	if res, _ := call(t, elsewhere, "job_get", map[string]any{"id": id}); !res.IsError {
		t.Fatal("a job outside scope was read")
	}
}

func TestAcquisitionContextRequiresExplicitInitializedScopedLibrary(t *testing.T) {
	root := t.TempDir()
	state, err := library.Initialize(context.Background(), root)
	if err != nil {
		t.Fatal(err)
	}
	intake := t.TempDir()
	uninitialized := t.TempDir()
	store, err := jobs.Open(filepath.Join(t.TempDir(), "jobs"), 1, 2)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close(); _ = store.Wait(context.Background()) })
	service := app.Service{Scanner: cleanScanner{}, Providers: map[string]app.Searcher{"archive": archiveStub{body: "%PDF-1.7\n%%EOF"}}}
	s := connect(t, service, Options{Scopes: []string{root, intake, uninitialized}, Write: true, Network: true, Jobs: store, Version: "test"})
	for _, lib := range []string{t.TempDir(), uninitialized, filepath.Join(root, "missing")} {
		res, env := call(t, s, "acquisition_start", map[string]any{"source_id": "archive:demo", "file": "paper.pdf", "output": filepath.Join(intake, "refused"), "library": lib, "no_scan": true})
		if !res.IsError {
			t.Fatal("invalid context started job", env)
		}
	}
	list, err := store.List()
	if err != nil || len(list) != 0 {
		t.Fatal("refused contexts created jobs", list, err)
	}
	res, env := call(t, s, "acquisition_start", map[string]any{"source_id": "archive:demo", "file": "paper.pdf", "output": filepath.Join(intake, "selected"), "library": root, "no_scan": true})
	if res.IsError {
		t.Fatal(env)
	}
	j := waitJob(t, store, env["data"].(map[string]any)["id"].(string))
	binding, ok := j.Context.(map[string]any)
	if !ok || binding["library_id"] != state.LibraryID || binding["schema"] != "nemalo-job-library/1" {
		t.Fatal(j)
	}
	page, err := library.FindManaged(context.Background(), root, "", "all", "all", 20, 0)
	if err != nil || len(page.Holdings) != 0 {
		t.Fatal("declared context imported content", page, err)
	}
}

// writeToolNames lists a write server's tools. Job tools are not
// destructive and not idempotent, and only acquisition reaches the network.
func writeToolNames(t *testing.T, s interface {
	ListTools(context.Context, *mcp.ListToolsParams) (*mcp.ListToolsResult, error)
}) []string {
	t.Helper()
	list, err := s.ListTools(context.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	names := []string{}
	for _, tool := range list.Tools {
		a := tool.Annotations
		if strings.HasPrefix(tool.Name, "job_") || strings.HasSuffix(tool.Name, "_start") {
			network := tool.Name == "acquisition_start"
			if a == nil || a.ReadOnlyHint || a.IdempotentHint || a.DestructiveHint == nil || *a.DestructiveHint || a.OpenWorldHint == nil || *a.OpenWorldHint != network {
				t.Fatal("job tool annotations", tool.Name, a)
			}
		}
		names = append(names, tool.Name)
	}
	return names
}

func listedJobIDs(t *testing.T, s *mcp.ClientSession) []string {
	t.Helper()
	_, env := call(t, s, "job_list", map[string]any{})
	raw, ok := env["data"].([]any)
	if !ok {
		t.Fatalf("job_list data %#v", env["data"])
	}
	ids := make([]string, 0, len(raw))
	for _, item := range raw {
		ids = append(ids, item.(map[string]any)["id"].(string))
	}
	return ids
}

// Scope selection happens before the 100-job limit. An older in-scope job
// remains listed when 100 newer jobs are outside the server's scopes.
func TestJobListSelectsScopeBeforeTheLimit(t *testing.T) {
	service := app.Service{Scanner: cleanScanner{}}
	now := time.Now().UTC()
	write := func(t *testing.T, dir string, n int, output string, at time.Time) string {
		t.Helper()
		id := fmt.Sprintf("job:%032x", n)
		stamp := at.Format(time.RFC3339Nano)
		body := fmt.Sprintf("{\"schema_version\":1,\"event\":\"queued\",\"at\":%q,\"kind\":\"acquire\",\"request\":{\"output\":%q}}\n{\"schema_version\":1,\"event\":\"finished\",\"at\":%q,\"status\":\"succeeded\"}\n", stamp, output, stamp)
		if err := os.WriteFile(filepath.Join(dir, id[len("job:"):]+".jsonl"), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		return id
	}
	singleRoot := t.TempDir()
	singleDir := filepath.Join(t.TempDir(), "jobs")
	single, err := jobs.Open(singleDir, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { single.Close() })
	one := write(t, singleDir, 1, filepath.Join(singleRoot, "one"), now)
	two := write(t, singleDir, 2, filepath.Join(singleRoot, "two"), now.Add(-time.Minute))
	session := connect(t, service, Options{Scopes: []string{singleRoot}, Write: true, Jobs: single, Version: "test"})
	if ids := listedJobIDs(t, session); len(ids) != 2 || !slices.Contains(ids, one) || !slices.Contains(ids, two) {
		t.Fatal("single scope", ids)
	}

	inRoot := t.TempDir()
	outRoot := t.TempDir()
	dir := filepath.Join(t.TempDir(), "jobs")
	store, err := jobs.Open(dir, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { store.Close() })
	older := write(t, dir, 1, filepath.Join(inRoot, "older"), now.Add(-4*time.Hour))
	outside := make([]string, 0, 100)
	for i := 1; i <= 100; i++ {
		outside = append(outside, write(t, dir, 100+i, filepath.Join(outRoot, fmt.Sprintf("out-%d", i)), now.Add(time.Duration(-3*time.Hour)+time.Duration(i)*time.Minute)))
	}
	scoped := connect(t, service, Options{Scopes: []string{inRoot}, Write: true, Jobs: store, Version: "test"})
	if ids := listedJobIDs(t, scoped); len(ids) != 1 || ids[0] != older {
		t.Fatalf("older in-scope job = %v, want %s", ids, older)
	}
	elsewhere := connect(t, service, Options{Scopes: []string{t.TempDir()}, Write: true, Jobs: store, Version: "test"})
	if ids := listedJobIDs(t, elsewhere); len(ids) != 0 {
		t.Fatal("empty eligible set", ids)
	}
	if res, _ := call(t, scoped, "job_get", map[string]any{"id": outside[0]}); !res.IsError {
		t.Fatal("out-of-scope job was readable")
	}
	newest := map[string]bool{}
	for i := 1; i <= 101; i++ {
		id := write(t, dir, 200+i, filepath.Join(inRoot, fmt.Sprintf("in-%d", i)), now.Add(time.Duration(-2*time.Hour)+time.Duration(i)*time.Minute))
		if i > 1 {
			newest[id] = true
		}
	}
	ids := listedJobIDs(t, scoped)
	if len(ids) != 100 {
		t.Fatal(len(ids))
	}
	for _, id := range ids {
		if !newest[id] {
			t.Fatal("listed a job outside the newest 100 in-scope jobs", id)
		}
	}
}

func TestJobResultScopesRecoveryDiagnostics(t *testing.T) {
	root := t.TempDir()
	scopes := scope{roots: []string{root}}
	failure := errors.New("recovery unavailable")
	for _, key := range []string{"library", "output"} {
		job := jobs.Job{ID: "fixture", Request: map[string]any{key: t.TempDir()}}
		for _, err := range []error{nil, failure} {
			got, diagnostic := scopes.jobResult(job, err)
			if got.ID != "" || got.Request != nil || diagnostic != jobs.ErrNotFound {
				t.Fatal("unscoped result carried job data or diagnostics")
			}
		}
		job.Request = map[string]any{key: root}
		got, diagnostic := scopes.jobResult(job, failure)
		if got.ID != job.ID || diagnostic != failure {
			t.Fatal("lost in-scope recovery details")
		}
	}
}
