package cli

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/buildinfo"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/release"
)

func TestUpdateCheckDoesNotNeedALibrary(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(dir, updateExe())
	if err := os.WriteFile(target, []byte("local-executable"), 0o755); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("token on %s", r.URL.Path)
		}
		if strings.Contains(r.URL.Path, "/releases/download/") {
			t.Errorf("check downloaded %s", r.URL.Path)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/releases"):
			fmt.Fprintf(w, `[{"tag_name":"v%s","draft":false}]`, Version)
		case strings.HasSuffix(r.URL.Path, "/tags"):
			fmt.Fprintf(w, `[{"name":"v%s"}]`, Version)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	restoreUpdate(t, target, func(token string) *release.Source {
		if token != "secret-token" {
			t.Errorf("token %q", token)
		}
		client := srv.Client()
		client.CheckRedirect = release.AllowGitHubRedirect
		return &release.Source{API: srv.URL, Download: srv.URL, Repo: "blisspixel/nemalo", Token: token, UserAgent: "test", Client: client}
	})
	var out, errOut bytes.Buffer
	code := Execute(context.Background(), []string{"update", "--check"}, &out, &errOut, app.New(), func(k string) string {
		if k == "GITHUB_TOKEN" {
			return "secret-token"
		}
		return ""
	}, func() (config.Paths, error) { return config.Paths{}, errors.New("no paths") }, nil)
	if code != 0 || errOut.Len() != 0 || !strings.Contains(out.String(), "Nothing was downloaded") || strings.Contains(out.String(), "Installed") || !strings.Contains(out.String(), "Release page: "+buildinfo.ReleasePage(Version)+"\n") {
		t.Fatal(code, out.String(), errOut.String())
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "local-executable" {
		t.Fatal(err, string(got))
	}
}

func TestUpdateRollbackRestoresThePreviousFile(t *testing.T) {
	dir := t.TempDir()
	name := updateExe()
	target := filepath.Join(dir, name)
	if err := os.WriteFile(target, []byte("current"), 0o755); err != nil {
		t.Fatal(err)
	}
	previous := release.PreviousPath(target)
	if err := os.WriteFile(previous, []byte("previous"), 0o755); err != nil {
		t.Fatal(err)
	}
	restoreUpdate(t, target, func(string) *release.Source {
		// Rollback returns before the client is used. A nil client fails closed
		// if a later edit starts a request.
		return &release.Source{}
	})
	var out, errOut bytes.Buffer
	code := Execute(context.Background(), []string{"update", "--rollback"}, &out, &errOut, app.New(), func(string) string { return "" }, func() (config.Paths, error) { return config.Paths{}, errors.New("no paths") }, nil)
	text := out.String()
	if code != 0 || errOut.Len() != 0 || !strings.Contains(text, "was not executed") || strings.Contains(text, "Installed") || !strings.Contains(text, "Release page: "+buildinfo.ReleasePage("")+"\n") || strings.Contains(text, "/releases/tag/") {
		t.Fatal(code, text, errOut.String())
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != "previous" {
		t.Fatal(err, string(got))
	}
}

func TestUpdateInstallsAChecksummedRelease(t *testing.T) {
	payload := []byte("replacement executable")
	archiveDir := t.TempDir()
	art, err := release.Archive(archiveDir, "0.1.0-alpha.1", release.Target{OS: runtime.GOOS, Arch: runtime.GOARCH}, payload, []byte("license"), []byte("notices"))
	if err != nil {
		t.Fatal(err)
	}
	archive, err := os.ReadFile(filepath.Join(archiveDir, art.Name))
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	target := filepath.Join(dir, updateExe())
	if err := os.WriteFile(target, []byte("before"), 0o755); err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			t.Errorf("token on %s", r.URL.Path)
		}
		switch {
		case strings.HasSuffix(r.URL.Path, "/SHA256SUMS"):
			fmt.Fprintf(w, "%s  %s\n", art.SHA256, art.Name)
		case strings.HasSuffix(r.URL.Path, "/"+art.Name):
			w.Write(archive)
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)
	restoreUpdate(t, target, func(token string) *release.Source {
		client := srv.Client()
		client.CheckRedirect = release.AllowGitHubRedirect
		return &release.Source{API: srv.URL, Download: srv.URL, Repo: "blisspixel/nemalo", Token: token, UserAgent: "test", Client: client}
	})
	var out, errOut bytes.Buffer
	code := Execute(context.Background(), []string{"update", "--version", "0.1.0-alpha.1"}, &out, &errOut, app.New(), func(string) string { return "" }, func() (config.Paths, error) { return config.Paths{}, errors.New("no paths") }, nil)
	if code != 0 || !strings.Contains(out.String(), "Installed 0.1.0-alpha.1.") || !strings.Contains(out.String(), "until you start it again") || !strings.Contains(out.String(), art.SHA256) || !strings.Contains(out.String(), "Release page: "+buildinfo.ReleasePage("0.1.0-alpha.1")+"\n") {
		t.Fatal(code, out.String(), errOut.String())
	}
	got, err := os.ReadFile(target)
	if err != nil || string(got) != string(payload) {
		t.Fatal(err, string(got))
	}
}

func restoreUpdate(t *testing.T, target string, source func(string) *release.Source) {
	t.Helper()
	savedPath, savedSource := executablePath, newUpdateSource
	t.Cleanup(func() {
		executablePath = savedPath
		newUpdateSource = savedSource
	})
	executablePath = func() (string, error) { return target, nil }
	newUpdateSource = source
}

func updateExe() string {
	if runtime.GOOS == "windows" {
		return "nemalo.exe"
	}
	return "nemalo"
}
