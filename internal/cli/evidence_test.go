package cli

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/audio/audiotest"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/decode/decodetest"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestEvidenceCLISharedReadReplayAndIndependentDecodePermission(t *testing.T) {
	for _, decoded := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "decoded"}[decoded], func(t *testing.T) {
			ctx := context.Background()
			root, state := t.TempDir(), t.TempDir()
			if _, err := library.Initialize(ctx, root); err != nil {
				t.Fatal(err)
			}
			data := audiotest.MP4(4)
			fake := decodetest.NewPCM(data)
			source := writeCLIEPUB(t, t.TempDir())
			if decoded {
				source = filepath.Join(t.TempDir(), "track.m4b")
				if err := os.WriteFile(source, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			service := app.Service{Scanner: citationScanner{t}, PCMDecoder: fake.Decode}
			held, err := service.Import(ctx, library.ImportRequest{Library: root, Source: source, Apply: true})
			if err != nil {
				t.Fatal(err)
			}
			before, stateBefore := citationFiles(t, root), citationFiles(t, state)
			run := func(args ...string) (int, content.Result, string) {
				var out, stderr bytes.Buffer
				code := Execute(ctx, args, &out, &stderr, service, func(string) string { return "" }, func() (config.Paths, error) {
					return config.Paths{Config: filepath.Join(state, "none"), State: state}, nil
				}, nil)
				var env struct {
					Data  content.Result `json:"data"`
					Error string         `json:"error"`
				}
				if err := json.Unmarshal(out.Bytes(), &env); err != nil {
					t.Fatal(code, out.String(), stderr.String(), err)
				}
				return code, env.Data, env.Error
			}
			base := []string{"content", "read", root, "--root", root, "--asset", held.AssetID, "--max-bytes", "1000", "--json"}
			req := content.Request{SchemaVersion: 1, Catalog: root, Root: root, AssetID: held.AssetID, MaxBytes: 1000, Evidence: true}
			if decoded {
				base = append(base, "--representation", content.PCMRepresentation, "--decode")
				req.Representation, req.Decode = content.PCMRepresentation, true
			}
			code, first, message := run(append(append([]string{}, base...), "--evidence")...)
			if code != 0 || message != "" || first.Evidence == nil {
				t.Fatal(code, first, message)
			}
			direct, err := service.Content(ctx, req)
			wantJSON, wantErr := json.Marshal(direct)
			gotJSON, gotErr := json.Marshal(first)
			if err != nil || wantErr != nil || gotErr != nil || !bytes.Equal(wantJSON, gotJSON) {
				t.Fatal("CLI/service mismatch", first, direct, err)
			}
			code, replayed, message := run(append(append([]string{}, base...), "--evidence-reference", first.Evidence.Reference)...)
			if code != 0 || message != "" || !reflect.DeepEqual(replayed, first) {
				t.Fatal("CLI replay mismatch", code, replayed, message)
			}
			for _, action := range []string{"units", "source", "resource", "locate", "navigation", "pages"} {
				bad := append([]string{}, base...)
				bad[1] = action
				bad = append(bad, "--evidence")
				calls := fake.Calls.Load()
				code, _, _ := run(bad...)
				if code != 2 || fake.Calls.Load() != calls {
					t.Fatal("evidence accepted outside read", action, code)
				}
			}
			if decoded {
				bad := []string{}
				for _, arg := range base {
					if arg != "--decode" {
						bad = append(bad, arg)
					}
				}
				calls := fake.Calls.Load()
				code, result, _ := run(append(bad, "--evidence-reference", first.Evidence.Reference)...)
				if code != 2 || result.Evidence != nil || result.Resource != nil || fake.Calls.Load() != calls {
					t.Fatal("replay granted decode permission", code, result)
				}
			}
			code, failed, _ := run(append(append([]string{}, base...), "--max-bytes", "1001", "--evidence-reference", first.Evidence.Reference)...)
			if code != 1 || failed.Status != "stale_reference" || failed.Evidence != nil || failed.Resource != nil || failed.Text != "" || failed.Continuation != "" {
				t.Fatal("different bound leaked evidence", code, failed)
			}
			if !decoded {
				var out, stderr bytes.Buffer
				args := []string{"content", "read", root, "--root", root, "--asset", held.AssetID, "--evidence"}
				code := Execute(ctx, args, &out, &stderr, service, func(string) string { return "" }, func() (config.Paths, error) {
					return config.Paths{Config: filepath.Join(state, "none"), State: state}, nil
				}, nil)
				if code != 0 || !strings.Contains(out.String(), "Evidence reference: nemaloevidence2:") {
					t.Fatal(code, out.String(), stderr.String())
				}
			}
			if !reflect.DeepEqual(before, citationFiles(t, root)) || !reflect.DeepEqual(stateBefore, citationFiles(t, state)) {
				t.Fatal("evidence CLI changed library/user state")
			}
		})
	}
}

func repeatedHeadingsCLIEPUB(t *testing.T, title, lang, isbn, firstBody, secondBody string) []byte {
	t.Helper()
	files := []struct{ name, body string }{
		{"mimetype", "application/epub+zip"},
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`},
		{"book.opf", `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>` + title + `</dc:title><dc:language>` + lang + `</dc:language><dc:identifier>urn:isbn:` + isbn + `</dc:identifier></metadata><manifest><item id="ch1" href="ch1.xhtml" media-type="application/xhtml+xml"/><item id="ch2" href="ch2.xhtml" media-type="application/xhtml+xml"/><item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/></manifest><spine><itemref idref="ch1"/><itemref idref="ch2"/></spine></package>`},
		{"ch1.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><h1 id="h1">Chapter I</h1><p>` + firstBody + `</p></body></html>`},
		{"ch2.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><h1 id="h2">Chapter I</h1><p>` + secondBody + `</p></body></html>`},
		{"nav.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><nav epub:type="toc"><ol><li><a href="ch1.xhtml#h1">Chapter I</a></li><li><a href="ch2.xhtml#h2">Chapter I</a></li></ol></nav></body></html>`},
	}
	return zipCLIBytes(t, files)
}

func zipCLIBytes(t *testing.T, files []struct{ name, body string }) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, f := range files {
		w, err := z.CreateHeader(&zip.FileHeader{Name: f.name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(f.body)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestEvidenceCLICrossEditionRepeatedHeadingsAndChangedMetadata(t *testing.T) {
	ctx := context.Background()
	root, state := t.TempDir(), t.TempDir()
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	origBytes := repeatedHeadingsCLIEPUB(t, "Repeated Headings Treatise", "en", "9780000000001", "Original first chapter.", "Original second section sharing the repeated heading. Later qualification with bounded continuation text.")
	transBytes := repeatedHeadingsCLIEPUB(t, "Repeated Headings Treatise", "fr", "9780000000002", "Premier chapitre traduit.", "Deuxieme section traduite portant le meme titre repete. Nuance ulterieure avec continuation bornee.")
	srcDir := t.TempDir()
	origPath := filepath.Join(srcDir, "original.epub")
	origCopyPath := filepath.Join(srcDir, "original-copy.epub")
	transPath := filepath.Join(srcDir, "translated.epub")
	for p, data := range map[string][]byte{origPath: origBytes, origCopyPath: origBytes, transPath: transBytes} {
		if err := os.WriteFile(p, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
	service := app.Service{Scanner: citationScanner{t}}
	origHeld, err := service.Import(ctx, library.ImportRequest{Library: root, Source: origPath, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	transHeld, err := service.Import(ctx, library.ImportRequest{Library: root, Source: transPath, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	runContent := func(args ...string) (int, content.Result, string) {
		t.Helper()
		var out, stderr bytes.Buffer
		code := Execute(ctx, args, &out, &stderr, service, func(string) string { return "" }, func() (config.Paths, error) {
			return config.Paths{Config: filepath.Join(state, "none"), State: state}, nil
		}, nil)
		var env struct {
			Data  content.Result `json:"data"`
			Error string         `json:"error"`
		}
		if err := json.Unmarshal(out.Bytes(), &env); err != nil {
			t.Fatal(code, out.String(), stderr.String(), err)
		}
		return code, env.Data, env.Error
	}
	before := citationFiles(t, root)
	baseOrig := []string{"content", "read", root, "--root", root, "--asset", origHeld.AssetID, "--representation", "epub-text/2", "--unit", "1", "--max-bytes", "48", "--json"}
	code, origRes, msg := runContent(append(append([]string{}, baseOrig...), "--evidence")...)
	if code != 0 || msg != "" || origRes.Evidence == nil || origRes.Continuation == "" || !strings.Contains(origRes.Text, "Original second") {
		t.Fatalf("original CLI evidence failed: code=%d msg=%q res=%+v", code, msg, origRes)
	}
	code, replayed, msg := runContent(append(append([]string{}, baseOrig...), "--evidence-reference", origRes.Evidence.Reference)...)
	if code != 0 || msg != "" || !reflect.DeepEqual(replayed, origRes) {
		t.Fatalf("original CLI replay mismatch: code=%d msg=%q", code, msg)
	}
	// Wrong edition refusal (evidence reference and continuation cursor).
	baseTrans := []string{"content", "read", root, "--root", root, "--asset", transHeld.AssetID, "--representation", "epub-text/2", "--unit", "1", "--max-bytes", "48", "--json"}
	code, wrongEd, _ := runContent(append(append([]string{}, baseTrans...), "--evidence-reference", origRes.Evidence.Reference)...)
	if code != 1 || wrongEd.Status != "stale_reference" || wrongEd.Text != "" || wrongEd.Locator != nil || wrongEd.Evidence != nil || wrongEd.Resource != nil || wrongEd.Continuation != "" {
		t.Fatalf("wrong edition leaked payload: code=%d res=%+v", code, wrongEd)
	}
	code, wrongCur, _ := runContent("content", "read", root, "--root", root, "--asset", transHeld.AssetID, "--representation", "epub-text/2", "--cursor", origRes.Continuation, "--max-bytes", "48", "--evidence", "--json")
	if code != 1 || wrongCur.Status != "stale_reference" || wrongCur.Text != "" || wrongCur.Locator != nil || wrongCur.Evidence != nil || wrongCur.Continuation != "" {
		t.Fatalf("wrong edition cursor leaked payload: code=%d res=%+v", code, wrongCur)
	}
	// Fresh citation on translated edition gets a new immutable identity matching library citation.
	code, transRes, msg := runContent(append(append([]string{}, baseTrans...), "--evidence")...)
	if code != 0 || msg != "" || transRes.Evidence == nil || !strings.Contains(transRes.Text, "Deuxieme section") || transRes.Evidence.Reference == origRes.Evidence.Reference || transRes.RepresentationID == origRes.RepresentationID {
		t.Fatalf("translated CLI fresh citation invalid: code=%d msg=%q res=%+v", code, msg, transRes)
	}
	var citeOut, citeErr bytes.Buffer
	if citeCode := Execute(ctx, []string{"library", "citation", root, "--asset", transHeld.AssetID, "--json"}, &citeOut, &citeErr, service, func(string) string { return "" }, func() (config.Paths, error) {
		return config.Paths{Config: filepath.Join(state, "none"), State: state}, nil
	}, nil); citeCode != 0 {
		t.Fatalf("library citation failed: code=%d err=%s", citeCode, citeErr.String())
	}
	var citeEnv struct {
		Data struct {
			MetadataSHA256 string `json:"metadata_sha256"`
		} `json:"data"`
	}
	if err := json.Unmarshal(citeOut.Bytes(), &citeEnv); err != nil || citeEnv.Data.MetadataSHA256 != transRes.Evidence.MetadataSHA256 {
		t.Fatalf("translated citation metadata mismatch: %+v err=%v", citeEnv, err)
	}
	if !reflect.DeepEqual(before, citationFiles(t, root)) {
		t.Fatal("CLI cross-edition reads mutated library state")
	}
	// Changed holding/metadata invalidates the old reference without leaking payload.
	if linked, err := service.Import(ctx, library.ImportRequest{Library: root, Source: origCopyPath, Apply: true}); err != nil || linked.AlreadyHeld {
		t.Fatalf("second provenance import failed: %+v err=%v", linked, err)
	}
	code, staleMeta, _ := runContent(append(append([]string{}, baseOrig...), "--evidence-reference", origRes.Evidence.Reference)...)
	if code != 1 || staleMeta.Status != "stale_reference" || staleMeta.Text != "" || staleMeta.Locator != nil || staleMeta.Evidence != nil || staleMeta.Continuation != "" {
		t.Fatalf("changed metadata leaked payload: code=%d res=%+v", code, staleMeta)
	}
	code, freshMeta, msg := runContent(append(append([]string{}, baseOrig...), "--evidence")...)
	if code != 0 || msg != "" || freshMeta.Evidence == nil || freshMeta.Evidence.Reference == origRes.Evidence.Reference {
		t.Fatalf("fresh citation after metadata change failed: code=%d msg=%q res=%+v", code, msg, freshMeta)
	}
}
