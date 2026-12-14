package mcpserver

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/audio/audiotest"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/decode/decodetest"
	"github.com/blisspixel/nemalo/internal/library"
)

func TestEvidenceMCPSharedSchemaReplayScopeAndDecoderBoundaries(t *testing.T) {
	for _, decoded := range []bool{false, true} {
		t.Run(map[bool]string{false: "text", true: "decoded"}[decoded], func(t *testing.T) {
			ctx := context.Background()
			root, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			if _, err := library.Initialize(ctx, root); err != nil {
				t.Fatal(err)
			}
			data := audiotest.MP4(4)
			fake := decodetest.NewPCM(data)
			source := epub(t, t.TempDir(), "<p>Café. Source evidence with a bounded continuation.</p>")
			if decoded {
				source = filepath.Join(t.TempDir(), "track.m4b")
				if err := os.WriteFile(source, data, 0600); err != nil {
					t.Fatal(err)
				}
			}
			service := app.Service{Scanner: noScanner{t}, PCMDecoder: fake.Decode}
			held, err := service.Import(ctx, library.ImportRequest{Library: root, Source: source, Apply: true})
			if err != nil {
				t.Fatal(err)
			}
			session := connect(t, service, Options{Scopes: []string{root}, Decode: decoded})
			before := citationInventory(t, root)
			args := map[string]any{"catalog": root, "root": root, "asset": held.AssetID, "max_bytes": 1000, "evidence": true}
			req := content.Request{SchemaVersion: 1, Catalog: root, Root: root, AssetID: held.AssetID, MaxBytes: 1000, Evidence: true}
			tool := "content_read"
			if decoded {
				tool = "content_decode_read"
				args["representation"] = content.PCMRepresentation
				req.Representation, req.Decode = content.PCMRepresentation, true
			}
			res, env := call(t, session, tool, args)
			if res.IsError || env["error"] != nil {
				t.Fatal(env)
			}
			direct, err := service.Content(ctx, req)
			if err != nil {
				t.Fatal(err)
			}
			encoded, err := json.Marshal(direct)
			if err != nil {
				t.Fatal(err)
			}
			var want any
			if err := json.Unmarshal(encoded, &want); err != nil {
				t.Fatal(err)
			}
			if !jsonEqual(want, env["data"]) {
				t.Fatal("MCP/service mismatch", env)
			}
			delete(args, "evidence")
			args["evidence_reference"] = direct.Evidence.Reference
			res, env = call(t, session, tool, args)
			if res.IsError || !jsonEqual(want, env["data"]) {
				t.Fatal("MCP replay mismatch", env)
			}
			for _, operation := range []string{"content_units", "content_navigation", "content_pages", "content_source", "content_resource"} {
				calls := fake.Calls.Load()
				res, env := call(t, session, operation, args)
				if !res.IsError || env["error"] == nil || fake.Calls.Load() != calls {
					t.Fatal("evidence accepted outside read", operation, env)
				}
			}
			if decoded {
				calls := fake.Calls.Load()
				res, env := call(t, session, "content_read", args)
				if !res.IsError || fake.Calls.Load() != calls {
					t.Fatal("ordinary tool gained decoder authority", env)
				}
				res, env = call(t, session, "content_decode_units", args)
				if !res.IsError || fake.Calls.Load() != calls {
					t.Fatal("units accepted evidence", env)
				}
			}
			args["root"] = t.TempDir()
			calls := fake.Calls.Load()
			res, env = call(t, session, tool, args)
			if !res.IsError || env["error"] == nil || fake.Calls.Load() != calls {
				t.Fatal("reference bypassed scope", env)
			}
			args["root"], args["max_bytes"] = root, 1001
			res, env = call(t, session, tool, args)
			if !res.IsError {
				t.Fatal("different bounds accepted", env)
			}
			body, err := json.Marshal(env["data"])
			if err != nil {
				t.Fatal(err)
			}
			var failed content.Result
			if err := json.Unmarshal(body, &failed); err != nil {
				t.Fatal(err)
			}
			if failed.Status != "stale_reference" || failed.Evidence != nil || failed.Text != "" || failed.Resource != nil || failed.Continuation != "" {
				t.Fatal("failure leaked evidence", env)
			}
			if !reflect.DeepEqual(before, citationInventory(t, root)) {
				t.Fatal("MCP evidence wrote state")
			}
		})
	}
}

func repeatedHeadingsMCPEPUB(t *testing.T, dir, filename, title, lang, isbn, firstBody, secondBody string) string {
	t.Helper()
	files := []struct{ name, body string }{
		{"mimetype", "application/epub+zip"},
		{"META-INF/container.xml", `<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`},
		{"book.opf", `<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>` + title + `</dc:title><dc:language>` + lang + `</dc:language><dc:identifier>urn:isbn:` + isbn + `</dc:identifier></metadata><manifest><item id="ch1" href="ch1.xhtml" media-type="application/xhtml+xml"/><item id="ch2" href="ch2.xhtml" media-type="application/xhtml+xml"/><item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/></manifest><spine><itemref idref="ch1"/><itemref idref="ch2"/></spine></package>`},
		{"ch1.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><h1 id="h1">Chapter I</h1><p>` + firstBody + `</p></body></html>`},
		{"ch2.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml"><body><h1 id="h2">Chapter I</h1><p>` + secondBody + `</p></body></html>`},
		{"nav.xhtml", `<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><nav epub:type="toc"><ol><li><a href="ch1.xhtml#h1">Chapter I</a></li><li><a href="ch2.xhtml#h2">Chapter I</a></li></ol></nav></body></html>`},
	}
	return writeZipEPUB(t, filepath.Join(dir, filename), files)
}

func writeZipEPUB(t *testing.T, dest string, files []struct{ name, body string }) string {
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
	if err := os.WriteFile(dest, buf.Bytes(), 0600); err != nil {
		t.Fatal(err)
	}
	return dest
}

func TestEvidenceMCPCrossEditionRepeatedHeadingsAndChangedMetadata(t *testing.T) {
	ctx := context.Background()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := library.Initialize(ctx, root); err != nil {
		t.Fatal(err)
	}
	srcDir := t.TempDir()
	origPath := repeatedHeadingsMCPEPUB(t, srcDir, "original.epub", "Repeated Headings Treatise", "en", "9780000000001", "Original first chapter.", "Original second section sharing the repeated heading. Later qualification with bounded continuation text.")
	origBytes, err := os.ReadFile(origPath)
	if err != nil {
		t.Fatal(err)
	}
	origCopyPath := filepath.Join(srcDir, "original-copy.epub")
	if err := os.WriteFile(origCopyPath, origBytes, 0600); err != nil {
		t.Fatal(err)
	}
	transPath := repeatedHeadingsMCPEPUB(t, srcDir, "translated.epub", "Repeated Headings Treatise", "fr", "9780000000002", "Premier chapitre traduit.", "Deuxieme section traduite portant le meme titre repete. Nuance ulterieure avec continuation bornee.")

	service := app.Service{Scanner: noScanner{t}}
	origHeld, err := service.Import(ctx, library.ImportRequest{Library: root, Source: origPath, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	transHeld, err := service.Import(ctx, library.ImportRequest{Library: root, Source: transPath, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	session := connect(t, service, Options{Scopes: []string{root}})
	before := citationInventory(t, root)

	decodeResult := func(env map[string]any) content.Result {
		t.Helper()
		b, err := json.Marshal(env["data"])
		if err != nil {
			t.Fatal(err)
		}
		var out content.Result
		if err := json.Unmarshal(b, &out); err != nil {
			t.Fatal(err, string(b))
		}
		return out
	}

	for _, rep := range []string{"epub-text/2", "epub-nav/1"} {
		args := map[string]any{"catalog": root, "root": root, "asset": origHeld.AssetID, "representation": rep, "unit": 1, "max_bytes": 48, "evidence": true}
		res, env := call(t, session, "content_read", args)
		if res.IsError || env["error"] != nil {
			t.Fatalf("%s original MCP read failed: %v", rep, env)
		}
		origRes := decodeResult(env)
		if origRes.Evidence == nil || origRes.Continuation == "" {
			t.Fatalf("%s original MCP evidence missing fields: %+v", rep, origRes)
		}
		// Exact replay succeeds identically.
		replayArgs := map[string]any{"catalog": root, "root": root, "asset": origHeld.AssetID, "representation": rep, "unit": 1, "max_bytes": 48, "evidence_reference": origRes.Evidence.Reference}
		res, replayEnv := call(t, session, "content_read", replayArgs)
		if res.IsError || !jsonEqual(env["data"], replayEnv["data"]) {
			t.Fatalf("%s exact MCP replay mismatch: %v", rep, replayEnv)
		}
		// Wrong edition refusal (evidence reference and continuation cursor).
		wrongArgs := map[string]any{"catalog": root, "root": root, "asset": transHeld.AssetID, "representation": rep, "unit": 1, "max_bytes": 48, "evidence_reference": origRes.Evidence.Reference}
		res, wrongEnv := call(t, session, "content_read", wrongArgs)
		wrongRes := decodeResult(wrongEnv)
		if !res.IsError || wrongRes.Status != "stale_reference" || wrongRes.Text != "" || wrongRes.Locator != nil || wrongRes.Evidence != nil || wrongRes.Resource != nil || wrongRes.Continuation != "" {
			t.Fatalf("%s wrong edition MCP leaked payload: err=%v res=%+v", rep, res.IsError, wrongRes)
		}
		cursorArgs := map[string]any{"catalog": root, "root": root, "asset": transHeld.AssetID, "representation": rep, "cursor": origRes.Continuation, "max_bytes": 48, "evidence": true}
		res, curEnv := call(t, session, "content_read", cursorArgs)
		curRes := decodeResult(curEnv)
		if !res.IsError || curRes.Status != "stale_reference" || curRes.Text != "" || curRes.Locator != nil || curRes.Evidence != nil || curRes.Continuation != "" {
			t.Fatalf("%s wrong edition MCP cursor leaked payload: err=%v res=%+v", rep, res.IsError, curRes)
		}
		// Fresh citation on translated edition gets a new immutable identity.
		freshArgs := map[string]any{"catalog": root, "root": root, "asset": transHeld.AssetID, "representation": rep, "unit": 1, "max_bytes": 48, "evidence": true}
		res, freshEnv := call(t, session, "content_read", freshArgs)
		if res.IsError || freshEnv["error"] != nil {
			t.Fatalf("%s translated MCP fresh read failed: %v", rep, freshEnv)
		}
		freshRes := decodeResult(freshEnv)
		if freshRes.Evidence == nil || freshRes.Evidence.Reference == origRes.Evidence.Reference || freshRes.RepresentationID == origRes.RepresentationID || freshRes.Evidence.MetadataSHA256 == origRes.Evidence.MetadataSHA256 {
			t.Fatalf("%s translated MCP fresh citation reused identity: %+v", rep, freshRes)
		}
	}
	res, citeEnv := call(t, session, "library_citation", map[string]any{"library": root, "asset": transHeld.AssetID})
	if res.IsError || citeEnv["error"] != nil {
		t.Fatalf("translated library_citation failed: %v", citeEnv)
	}
	if !reflect.DeepEqual(before, citationInventory(t, root)) {
		t.Fatal("MCP cross-edition reads mutated library state")
	}

	// Capture an original text reference, update holding/metadata via second provenance import, and confirm refusal via MCP.
	res, origEnv := call(t, session, "content_read", map[string]any{"catalog": root, "root": root, "asset": origHeld.AssetID, "representation": "epub-text/2", "unit": 1, "max_bytes": 48, "evidence": true})
	if res.IsError {
		t.Fatal(origEnv)
	}
	origRef := decodeResult(origEnv).Evidence.Reference
	if linked, err := service.Import(ctx, library.ImportRequest{Library: root, Source: origCopyPath, Apply: true}); err != nil || linked.AlreadyHeld {
		t.Fatalf("second provenance import failed: %+v err=%v", linked, err)
	}
	res, staleEnv := call(t, session, "content_read", map[string]any{"catalog": root, "root": root, "asset": origHeld.AssetID, "representation": "epub-text/2", "unit": 1, "max_bytes": 48, "evidence_reference": origRef})
	staleRes := decodeResult(staleEnv)
	if !res.IsError || staleRes.Status != "stale_reference" || staleRes.Text != "" || staleRes.Locator != nil || staleRes.Evidence != nil || staleRes.Continuation != "" {
		t.Fatalf("changed metadata MCP leaked payload: err=%v res=%+v", res.IsError, staleRes)
	}
}
