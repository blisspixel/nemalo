package cli

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func writeCLIPresentationDanglingEPUB(t *testing.T) string {
	t.Helper()
	files := map[string]string{
		"META-INF/container.xml": `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`,
		"book.opf":               `<package xmlns="http://www.idpf.org/2007/opf"><metadata><title>IA Book</title><language>en</language></metadata><manifest><item id="u" href="unit.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="missing"/><itemref idref="u"/></spine></package>`,
		"unit.xhtml":             `<html xmlns="http://www.w3.org/1999/xhtml"><body><p>Morgan chapter survives.</p></body></html>`,
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, _ := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	_, _ = f.Write([]byte("application/epub+zip"))
	for _, name := range []string{"META-INF/container.xml", "book.opf", "unit.xhtml"} {
		w, _ := z.Create(name)
		_, _ = w.Write([]byte(files[name]))
	}
	_ = z.Close()
	p := filepath.Join(t.TempDir(), "ia.epub")
	if err := os.WriteFile(p, buf.Bytes(), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}

func TestWave68QuietModePreservesSkippedSpineLimitation(t *testing.T) {
	lib := t.TempDir()
	epubPath := writeCLIPresentationDanglingEPUB(t)
	if code, _, errOut := execute(t, []string{"library", "init", lib, "--json"}, nil); code != 0 || errOut != "" {
		t.Fatalf("init failed: code=%d err=%s", code, errOut)
	}
	code, impJSON, errOut := execute(t, []string{"library", "import", lib, epubPath, "--apply", "--json"}, nil)
	if code != 0 || errOut != "" {
		t.Fatalf("import failed: code=%d err=%s out=%s", code, errOut, impJSON)
	}
	var imp struct {
		Data struct {
			AssetID string `json:"asset_id"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(impJSON), &imp); err != nil {
		t.Fatal(err)
	}

	wantLim := "1 spine entry had no manifest item and was skipped; reading order text may be incomplete."

	code, txtOut, errOut := execute(t, []string{"content", "read", lib, "--asset", imp.Data.AssetID, "--quiet"}, nil)
	if code != 0 || errOut != "" || !strings.Contains(txtOut, "Morgan chapter survives.") || !strings.Contains(txtOut, wantLim) {
		t.Fatalf("quiet text content read missing text or limitation: code=%d err=%q out=%s", code, errOut, txtOut)
	}

	code, jsonOut, errOut := execute(t, []string{"content", "read", lib, "--asset", imp.Data.AssetID, "--json", "--quiet"}, nil)
	if code != 0 || errOut != "" {
		t.Fatalf("quiet JSON content read failed: code=%d err=%q", code, errOut)
	}
	var env struct {
		NoticeIDs []string `json:"notice_ids"`
		Data      struct {
			Text        string   `json:"text"`
			Limitations []string `json:"limitations"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(jsonOut), &env); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(env.Data.Text, "Morgan chapter survives.") || !slices.Contains(env.Data.Limitations, wantLim) || len(env.NoticeIDs) == 0 {
		t.Fatalf("expected skipped-spine limitation preserved and standing notices compacted, got %+v", env)
	}
}
