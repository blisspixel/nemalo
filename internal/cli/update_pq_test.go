package cli

import (
	"bytes"
	"context"
	"crypto/mldsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/release"
)

func TestWave70CLIUpdateWithPQTrustBundle(t *testing.T) {
	payload := []byte("signed-replacement-0.6.0")
	binSum := sha256.Sum256(payload)
	archiveDir := t.TempDir()
	art, err := release.Archive(archiveDir, "0.6.0", release.Target{OS: runtime.GOOS, Arch: runtime.GOARCH}, payload, []byte("license"), []byte("notices"))
	if err != nil {
		t.Fatal(err)
	}
	archive, err := os.ReadFile(filepath.Join(archiveDir, art.Name))
	if err != nil {
		t.Fatal(err)
	}

	sk, err := mldsa.GenerateKey(mldsa.MLDSA65())
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	bundle := release.TrustBundle{
		Schema:     release.PQTrustBundleSchema,
		Repo:       "blisspixel/nemalo",
		MinVersion: "0.6.0",
		Keys: []release.TrustedKey{{
			KeyID:     "cli-pq-k1",
			Algorithm: release.PQAlgMLDSA65,
			PublicKey: base64.StdEncoding.EncodeToString(sk.PublicKey().Bytes()),
			NotBefore: now.Add(-time.Hour),
			NotAfter:  now.Add(24 * time.Hour),
		}},
	}
	bundleBytes, _ := json.Marshal(bundle)
	bundlePath := filepath.Join(t.TempDir(), "trust-bundle.json")
	if err := os.WriteFile(bundlePath, bundleBytes, 0o600); err != nil {
		t.Fatal(err)
	}

	sigDoc, err := release.SignRelease(sk, "cli-pq-k1", release.SignedRelease{
		Repo:          "blisspixel/nemalo",
		Version:       "0.6.0",
		GoOS:          runtime.GOOS,
		GoArch:        runtime.GOARCH,
		Archive:       art.Name,
		ArchiveSHA256: art.SHA256,
		BinarySHA256:  hex.EncodeToString(binSum[:]),
		IssuedAt:      now,
	})
	if err != nil {
		t.Fatal(err)
	}
	sigBytes, _ := json.Marshal(sigDoc)

	serveSig := true
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/SHA256SUMS"):
			fmt.Fprintf(w, "%s  %s\n", art.SHA256, art.Name)
		case strings.HasSuffix(r.URL.Path, "/"+art.Name):
			w.Write(archive)
		case strings.HasSuffix(r.URL.Path, "/"+release.SignatureAssetName(art.Name)):
			if serveSig {
				w.Write(sigBytes)
			} else {
				http.NotFound(w, r)
			}
		default:
			http.NotFound(w, r)
		}
	}))
	t.Cleanup(srv.Close)

	dir := t.TempDir()
	target := filepath.Join(dir, updateExe())
	if err := os.WriteFile(target, []byte("before-pq"), 0o755); err != nil {
		t.Fatal(err)
	}
	restoreUpdate(t, target, func(string) *release.Source {
		client := srv.Client()
		client.CheckRedirect = release.AllowGitHubRedirect
		return &release.Source{API: srv.URL, Download: srv.URL, Repo: "blisspixel/nemalo", UserAgent: "test", Client: client}
	})

	// Combining --trust-bundle with --check or --rollback exits 2.
	for _, flagName := range []string{"--check", "--rollback"} {
		var out, errOut bytes.Buffer
		code := Execute(context.Background(), []string{"update", flagName, "--trust-bundle", bundlePath}, &out, &errOut, app.New(), func(string) string { return "" }, func() (config.Paths, error) { return config.Paths{}, errors.New("no paths") }, nil)
		if code != 2 {
			t.Fatalf("expected exit 2 for %s --trust-bundle, got %d out=%q err=%q", flagName, code, out.String(), errOut.String())
		}
	}

	// Missing signature fails closed with exit 1 and preserves prior executable.
	serveSig = false
	var missOut, missErr bytes.Buffer
	code := Execute(context.Background(), []string{"update", "--version", "0.6.0", "--trust-bundle", bundlePath}, &missOut, &missErr, app.New(), func(string) string { return "" }, func() (config.Paths, error) { return config.Paths{}, errors.New("no paths") }, nil)
	if code != 1 {
		t.Fatalf("expected exit 1 on missing PQ signature, got %d err=%q", code, missErr.String())
	}
	gotBefore, _ := os.ReadFile(target)
	if string(gotBefore) != "before-pq" {
		t.Fatalf("prior executable was overwritten on missing signature: %q", gotBefore)
	}

	// Verified ML-DSA update succeeds and prints Owner verification line.
	serveSig = true
	var out, errOut bytes.Buffer
	code = Execute(context.Background(), []string{"update", "--version", "0.6.0", "--trust-bundle", bundlePath}, &out, &errOut, app.New(), func(string) string { return "" }, func() (config.Paths, error) { return config.Paths{}, errors.New("no paths") }, nil)
	if code != 0 || !strings.Contains(out.String(), "Owner verification: verified mldsa (ML-DSA-65, key cli-pq-k1)") {
		t.Fatalf("expected verified ML-DSA output, got code=%d out=%q err=%q", code, out.String(), errOut.String())
	}
	gotAfter, _ := os.ReadFile(target)
	if string(gotAfter) != string(payload) {
		t.Fatalf("unexpected installed payload %q", gotAfter)
	}
}
