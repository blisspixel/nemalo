package release

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/blisspixel/nemalo/internal/buildinfo"
)

func TestMain(m *testing.M) {
	retryPause = func(time.Duration) {}
	os.Exit(m.Run())
}

func TestRedirectsStayOnGitHubHosts(t *testing.T) {
	for _, host := range []string{"github.com", "api.github.com", "objects.githubusercontent.com", "release-assets.githubusercontent.com", "github-releases.githubusercontent.com"} {
		req, err := http.NewRequest(http.MethodGet, "https://"+host+"/file", nil)
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer secret")
		if err := AllowGitHubRedirect(req, nil); err != nil {
			t.Fatal(host, err)
		}
		if host == "api.github.com" && req.Header.Get("Authorization") == "" {
			t.Fatal("dropped the API token")
		}
		if host != "api.github.com" && req.Header.Get("Authorization") != "" {
			t.Fatal("kept the token on", host)
		}
	}
	refused := []string{
		"https://example.com/file?secret=tokenvalue",
		"http://github.com/file",
		"https://user:pass@github.com/file",
		"https://github.com:8443/file",
		"https://api.github.com:443/file",
		"https://github.com/file#frag",
	}
	for _, raw := range refused {
		req, err := http.NewRequest(http.MethodGet, raw, nil)
		if err != nil {
			t.Fatal(err)
		}
		err = AllowGitHubRedirect(req, nil)
		if !errors.Is(err, errRedirect) || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "pass") {
			t.Fatal(raw, err)
		}
	}
	req, err := http.NewRequest(http.MethodGet, "https://github.com/file", nil)
	if err != nil {
		t.Fatal(err)
	}
	via := make([]*http.Request, 5)
	if err := AllowGitHubRedirect(req, via); !errors.Is(err, errRedirect) {
		t.Fatal(err)
	}
}

func TestTokenIsSentOnlyToTheAPI(t *testing.T) {
	source := GitHub("agent", "secret")
	if source.Token != "secret" || source.Client.CheckRedirect == nil || source.Repo != repo {
		t.Fatal("source was not the public release client")
	}
	download, err := http.NewRequest(http.MethodGet, "https://github.com/blisspixel/nemalo/releases/download/v0.1.0/SHA256SUMS", nil)
	if err != nil {
		t.Fatal(err)
	}
	source.authorize(download)
	if download.Header.Get("Authorization") != "" || download.Header.Get("User-Agent") != "agent" {
		t.Fatal(download.Header)
	}
	api, err := http.NewRequest(http.MethodGet, "https://api.github.com/repos/blisspixel/nemalo/releases", nil)
	if err != nil {
		t.Fatal(err)
	}
	source.authorize(api)
	if api.Header.Get("Authorization") != "Bearer secret" {
		t.Fatal(api.Header.Get("Authorization"))
	}
}

func TestSelectionMatchesTheInstaller(t *testing.T) {
	var sawDownload bool
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("token on %s", r.URL.Path)
		}
		if strings.Contains(r.URL.Path, "/releases/download/") {
			sawDownload = true
			http.NotFound(w, r)
			return
		}
		switch r.URL.Path {
		case "/repos/blisspixel/nemalo/releases":
			io.WriteString(w, `[{"tag_name":"v0.2.0","draft":true},{"tag_name":"latest","draft":false},{"tag_name":"v0.1.0-alpha.2","draft":false},{"tag_name":"v0.1.0-alpha.10","draft":false}]`)
		case "/repos/blisspixel/nemalo/tags":
			io.WriteString(w, `[{"name":"v0.1.0-alpha.10"},{"name":"v0.1.0-alpha.31"},{"name":"not-a-release"}]`)
		case "/repos/blisspixel/nemalo/releases/tags/v0.1.0-alpha.31":
			io.WriteString(w, `{"tag_name":"v0.1.0-alpha.31","draft":false}`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	got, err := testSource(t, srv, "secret").newest(context.Background(), time.Unix(1_700_000_000, 0))
	if err != nil || got != "0.1.0-alpha.31" || sawDownload {
		t.Fatal(got, err, sawDownload)
	}
}

func TestUnconfirmedTagKeepsTheReleaseList(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"missing", "", http.StatusNotFound},
		{"draft", `{"tag_name":"v0.1.0-alpha.99","draft":true}`, http.StatusOK},
		{"mismatch", `{"tag_name":"v0.1.0-alpha.1","draft":false}`, http.StatusOK},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.Path {
				case "/repos/blisspixel/nemalo/releases":
					io.WriteString(w, `[{"tag_name":"v0.1.0-alpha.30","draft":false}]`)
				case "/repos/blisspixel/nemalo/tags":
					io.WriteString(w, `[{"name":"v0.1.0-alpha.99"}]`)
				default:
					w.WriteHeader(tc.status)
					io.WriteString(w, tc.body)
				}
			}))
			defer srv.Close()
			got, err := testSource(t, srv, "").newest(context.Background(), time.Now())
			if err != nil || got != "0.1.0-alpha.30" {
				t.Fatal(got, err)
			}
		})
	}
}

func TestFullPageRefusesAChoice(t *testing.T) {
	var list strings.Builder
	list.WriteByte('[')
	for i := 0; i < 100; i++ {
		if i > 0 {
			list.WriteByte(',')
		}
		fmt.Fprintf(&list, `{"tag_name":"v0.1.%d","draft":false}`, i)
	}
	list.WriteByte(']')
	body := list.String()
	for _, path := range []string{"/releases", "/tags"} {
		t.Run(path, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if strings.HasSuffix(r.URL.Path, path) {
					io.WriteString(w, body)
					return
				}
				io.WriteString(w, `[{"tag_name":"v0.1.0","draft":false}]`)
			}))
			defer srv.Close()
			if _, err := testSource(t, srv, "").newest(context.Background(), time.Now()); err == nil {
				t.Fatal("accepted a full page")
			}
		})
	}
}

func TestRateLimitNamesTheResetAndDoesNotDownload(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if strings.Contains(r.URL.Path, "/releases/download/") {
			t.Error("downloaded during a rate limit")
		}
		w.Header().Set("X-RateLimit-Reset", fmt.Sprint(now.Unix()+10))
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()
	_, err := testSource(t, srv, "").newest(context.Background(), now)
	if err == nil || hits != 1 || !strings.Contains(err.Error(), "GitHub's API rate limit for this network is used up (resets in about 1 minute)") || !strings.Contains(err.Error(), "Set GITHUB_TOKEN, or pass --version VERSION (see https://github.com/blisspixel/nemalo/releases)") {
		t.Fatal(hits, err)
	}
	past := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-RateLimit-Reset", fmt.Sprint(now.Unix()-5))
		w.WriteHeader(http.StatusTooManyRequests)
	}))
	defer past.Close()
	_, err = testSource(t, past, "").newest(context.Background(), now)
	if err == nil || strings.Contains(err.Error(), "resets") {
		t.Fatal(err)
	}
}

func TestLookupRetriesAServerError(t *testing.T) {
	tries := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/blisspixel/nemalo/releases" {
			io.WriteString(w, `[]`)
			return
		}
		tries++
		if tries == 1 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		io.WriteString(w, `[{"tag_name":"v0.1.0-alpha.1","draft":false}]`)
	}))
	defer srv.Close()
	got, err := testSource(t, srv, "").newest(context.Background(), time.Now())
	if err != nil || got != "0.1.0-alpha.1" || tries != 2 {
		t.Fatal(got, err, tries)
	}
}

func TestOversizedReleaseBodyIsNotRetried(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		_, _ = io.WriteString(w, strings.Repeat("x", 8))
	}))
	defer srv.Close()
	_, _, _, err := testSource(t, srv, "").get(context.Background(), srv.URL+"/file", 3)
	if err == nil || hits != 1 || !strings.Contains(err.Error(), "response exceeds the size limit") {
		t.Fatal(hits, err)
	}
}

func TestRefusedRedirectIsNotRetried(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		http.Redirect(w, r, "https://example.com/file?secret=tokenvalue", http.StatusFound)
	}))
	defer srv.Close()
	_, _, _, err := testSource(t, srv, "secret").get(context.Background(), srv.URL+"/file", 100)
	if !errors.Is(err, errRedirect) || hits != 1 || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "example.com") {
		t.Fatal(hits, err)
	}
}

func TestServiceUnavailableIsRetriedThreeTimes(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer srv.Close()
	_, _, _, err := testSource(t, srv, "").get(context.Background(), srv.URL+"/file", 100)
	if err == nil || hits != 3 || !strings.Contains(err.Error(), "HTTP 503") {
		t.Fatal(hits, err)
	}
}

func TestTransientReleaseFailureIsRetried(t *testing.T) {
	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = io.WriteString(w, `[]`)
	}))
	defer srv.Close()
	src := testSource(t, srv, "")
	inner := src.Client.Transport
	src.Client.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		hits++
		if hits == 1 {
			return nil, io.ErrUnexpectedEOF
		}
		return inner.RoundTrip(r)
	})
	status, _, body, err := src.get(context.Background(), srv.URL+"/repos/blisspixel/nemalo/releases", 1000)
	if err != nil || hits != 2 || status != http.StatusOK || string(body) != "[]" {
		t.Fatal(hits, status, err, string(body))
	}
}

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestOffHostRedirectIsRefusedWithoutItsURL(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "https://example.com/file?secret=tokenvalue", http.StatusFound)
	}))
	defer srv.Close()
	_, _, _, err := testSource(t, srv, "secret").fetch(context.Background(), "0.1.0-alpha.1", "linux", "amd64")
	if !errors.Is(err, errRedirect) || strings.Contains(err.Error(), "secret") || strings.Contains(err.Error(), "example.com") {
		t.Fatal(err)
	}
}

func TestChecksumMismatchLeavesTheFile(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, exeName())
	if err := os.WriteFile(target, []byte("original-executable"), 0o755); err != nil {
		t.Fatal(err)
	}
	name, _, err := Asset("0.1.0-alpha.2", runtime.GOOS, runtime.GOARCH)
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "SHA256SUMS") {
			fmt.Fprintf(w, "%s  %s\n", strings.Repeat("ab", 32), name)
			return
		}
		w.Write([]byte("not the archive"))
	}))
	defer srv.Close()
	_, err = testSource(t, srv, "").Run(context.Background(), Request{Current: "0.1.0-alpha.1", Target: target, Version: "0.1.0-alpha.2"}, time.Now())
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatal(err)
	}
	if mustRead(t, target) != "original-executable" {
		t.Fatal("mismatch replaced the file")
	}
}

func TestCheckDoesNotDownloadAndCurrentBuildStays(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, exeName())
	if err := os.WriteFile(target, []byte("local"), 0o755); err != nil {
		t.Fatal(err)
	}
	srv := releaseList(t, "0.1.0-alpha.31")
	defer srv.Close()
	report, err := testSource(t, srv, "").Run(context.Background(), Request{Current: "0.1.0-alpha.31", Modified: true, Target: target, Check: true}, time.Now())
	if err != nil || report.Action != "check" || report.Newer || report.Changed || !report.Modified || report.ReleaseURL != buildinfo.ReleasePage("0.1.0-alpha.31") || mustRead(t, target) != "local" {
		t.Fatal(report, err)
	}
	report, err = testSource(t, srv, "").Run(context.Background(), Request{Current: "0.1.0-alpha.31", Modified: true, Target: target}, time.Now())
	if err != nil || report.Action != "current" || report.Changed || mustRead(t, target) != "local" {
		t.Fatal(report, err)
	}
	report, err = testSource(t, srv, "").Run(context.Background(), Request{Current: "0.1.0-alpha.32", Target: target}, time.Now())
	if err != nil || report.Action != "current" || report.Newer || report.Changed || report.ReleaseURL != buildinfo.ReleasePage("0.1.0-alpha.31") {
		t.Fatal(report, err)
	}
}

func TestInstallVerifiesThenReplaces(t *testing.T) {
	payload := []byte("replacement executable")
	name, sum, archive := fixtureArchive(t, "0.1.0-alpha.2", payload)
	dir := t.TempDir()
	target := filepath.Join(dir, exeName())
	if err := os.WriteFile(target, []byte("before"), 0o755); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("token on %s", r.URL.Path)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/SHA256SUMS"):
			fmt.Fprintf(w, "%s  %s\n%s *other\n", strings.ToUpper(sum), name, strings.Repeat("cd", 32))
		case strings.HasSuffix(r.URL.Path, "/"+name):
			w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	report, err := testSource(t, srv, "secret").Run(context.Background(), Request{Current: "0.1.0-alpha.1", Running: "nemalo 0.1.0-alpha.1", Target: target, Version: "0.1.0-alpha.2"}, time.Now())
	if err != nil || report.Action != "installed" || !report.Changed || !report.Newer || report.Published != "0.1.0-alpha.2" || report.Archive != name || report.ArchiveSHA256 != sum || report.ReleaseURL != buildinfo.ReleasePage("0.1.0-alpha.2") {
		t.Fatal(report, err)
	}
	if mustRead(t, target) != string(payload) || mustRead(t, report.Previous) != "before" {
		t.Fatal(mustRead(t, target), mustRead(t, report.Previous))
	}
	digest := sha256.Sum256(payload)
	if report.BinarySHA256 != hex.EncodeToString(digest[:]) {
		t.Fatal(report.BinarySHA256)
	}
	older, err := testSource(t, srv, "").Run(context.Background(), Request{Current: "0.1.0-alpha.9", Target: target, Version: "v0.1.0-alpha.2"}, time.Now())
	if err != nil || older.Newer || older.Published != "0.1.0-alpha.2" || !older.Changed || older.ReleaseURL != buildinfo.ReleasePage("0.1.0-alpha.2") {
		t.Fatal(older, err)
	}
}

func TestNewerReleaseIsInstalled(t *testing.T) {
	payload := []byte("newer executable")
	name, sum, archive := fixtureArchive(t, "0.1.0-alpha.2", payload)
	dir := t.TempDir()
	target := filepath.Join(dir, exeName())
	if err := os.WriteFile(target, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases"):
			io.WriteString(w, `[{"tag_name":"v0.1.0-alpha.2","draft":false}]`)
		case strings.HasSuffix(r.URL.Path, "/tags"):
			io.WriteString(w, `[{"name":"v0.1.0-alpha.2"}]`)
		case strings.HasSuffix(r.URL.Path, "/SHA256SUMS"):
			fmt.Fprintf(w, "%s  %s\n", sum, name)
		case strings.HasSuffix(r.URL.Path, "/"+name):
			w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	report, err := testSource(t, srv, "").Run(context.Background(), Request{Current: "0.1.0-alpha.1", Running: "nemalo 0.1.0-alpha.1", Target: target}, time.Now())
	if err != nil || report.Action != "installed" || !report.Newer || !report.Changed || report.Published != "0.1.0-alpha.2" || report.ArchiveSHA256 != sum || report.ReleaseURL != buildinfo.ReleasePage("0.1.0-alpha.2") {
		t.Fatal(report, err)
	}
	if mustRead(t, target) != string(payload) || mustRead(t, report.Previous) != "old" {
		t.Fatal(mustRead(t, target))
	}
}

func TestUpdateUsageIsExclusive(t *testing.T) {
	report, err := (&Source{}).Run(context.Background(), Request{Check: true, Rollback: true, Current: "0.1.0"}, time.Now())
	var usage UsageError
	if !errors.As(err, &usage) || report.ReleaseURL != "" {
		t.Fatal(err, report.ReleaseURL)
	}
	report, err = (&Source{}).Run(context.Background(), Request{Current: "0.1.0", Version: "latest"}, time.Now())
	if !errors.As(err, &usage) || report.ReleaseURL != "" {
		t.Fatal(err, report.ReleaseURL)
	}
	if report, err := (&Source{}).Run(context.Background(), Request{Current: "latest"}, time.Now()); err == nil || report.ReleaseURL != "" {
		t.Fatal("invalid current accepted", err, report.ReleaseURL)
	}
}

func TestRollbackNamesTheReleasesIndex(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, exeName())
	if err := os.WriteFile(target, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(PreviousPath(target), []byte("previous"), 0o755); err != nil {
		t.Fatal(err)
	}
	report, err := (&Source{}).Run(context.Background(), Request{Current: "0.1.0-alpha.32", Target: target, Rollback: true}, time.Now())
	if err != nil || report.Action != "rolled_back" || report.ReleaseURL != buildinfo.ReleasePage("") || strings.Contains(report.ReleaseURL, "/tag/") {
		t.Fatal(report, err)
	}
	if mustRead(t, target) != "previous" {
		t.Fatal(mustRead(t, target))
	}
}

func TestDigestForAcceptsOneChecksum(t *testing.T) {
	name := "nemalo_0.1.0-alpha.1_linux_amd64.tar.gz"
	sum := strings.Repeat("ab", 32)
	got, err := digestFor(sum+"  "+name+"\n"+strings.Repeat("cd", 32)+" *other\n", name)
	if err != nil || got != sum {
		t.Fatal(got, err)
	}
	got, err = digestFor(strings.ToUpper(sum)+" *"+name+"\n", name)
	if err != nil || got != sum {
		t.Fatal(got, err)
	}
	if _, err := digestFor(sum+"  "+name+"\n"+sum+"  "+name+"\n", name); err == nil {
		t.Fatal("duplicate accepted")
	}
	if _, err := digestFor("zz  "+name+"\n", name); err == nil {
		t.Fatal("short digest accepted")
	}
}

func TestReadLimitedStops(t *testing.T) {
	if _, err := readLimited(strings.NewReader("abcdef"), 3); err == nil {
		t.Fatal("over the limit")
	}
	got, err := readLimited(strings.NewReader("ab"), 3)
	if err != nil || string(got) != "ab" {
		t.Fatal(err, got)
	}
}

func testSource(t *testing.T, srv *httptest.Server, token string) *Source {
	t.Helper()
	client := srv.Client()
	client.CheckRedirect = AllowGitHubRedirect
	return &Source{API: srv.URL, Download: srv.URL, Repo: repo, Token: token, UserAgent: "test", Client: client}
}

func releaseList(t *testing.T, version string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/releases/download/") {
			t.Errorf("downloaded %s", r.URL.Path)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases"):
			fmt.Fprintf(w, `[{"tag_name":"v%s","draft":false}]`, version)
		case strings.HasSuffix(r.URL.Path, "/tags"):
			fmt.Fprintf(w, `[{"name":"v%s"}]`, version)
		default:
			http.NotFound(w, r)
		}
	}))
}

func fixtureArchive(t *testing.T, version string, payload []byte) (name, sum string, archive []byte) {
	t.Helper()
	dir := t.TempDir()
	art, err := Archive(dir, version, Target{runtime.GOOS, runtime.GOARCH}, payload, []byte("license"), []byte("notices"))
	if err != nil {
		t.Fatal(err)
	}
	archive, err = os.ReadFile(filepath.Join(dir, art.Name))
	if err != nil {
		t.Fatal(err)
	}
	return art.Name, art.SHA256, archive
}

func exeName() string {
	if runtime.GOOS == "windows" {
		return "nemalo.exe"
	}
	return "nemalo"
}
