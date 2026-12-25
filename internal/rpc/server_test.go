package rpc

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"image"
	"image/color"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/scanner"
	"github.com/blisspixel/nemalo/internal/speech"
)

type fakeRPCScanner struct{}

func (fakeRPCScanner) Scan(context.Context, string) scanner.Result {
	return scanner.Result{Status: "no_detections_reported", Tool: "synthetic"}
}

type fakeSpeaker struct {
	st     speech.Status
	spoken []speech.Request
}

func (f *fakeSpeaker) Status() speech.Status { return f.st }
func (f *fakeSpeaker) Speak(_ context.Context, r speech.Request) error {
	f.spoken = append(f.spoken, r)
	return nil
}

type fakeSearcher struct{}

func (fakeSearcher) Search(_ context.Context, query string, _, offset int) (discovery.Page, error) {
	return discovery.Page{
		Source:  "openlibrary",
		Query:   query,
		Offset:  offset,
		Total:   1,
		Results: []discovery.Result{{ID: "openlibrary:OL1W", Title: "Fixture Treatise"}},
	}, nil
}

func rpcFixtureEPUB(t *testing.T) []byte {
	t.Helper()
	var imgBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 16, 24))
	for y := range 24 {
		for x := range 16 {
			img.Set(x, y, color.RGBA{R: 29, G: 78, B: 216, A: 255})
		}
	}
	if err := png.Encode(&imgBuf, img); err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, err := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("application/epub+zip")); err != nil {
		t.Fatal(err)
	}
	for _, entry := range []struct {
		name string
		body []byte
	}{
		{"META-INF/container.xml", []byte(`<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)},
		{"book.opf", []byte(`<package xmlns="http://www.idpf.org/2007/opf" version="3.0"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:title>Bridge Test Book</dc:title><dc:language>en</dc:language></metadata><manifest><item id="cov" href="cover.png" media-type="image/png" properties="cover-image"/><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c1"/></spine></package>`)},
		{"cover.png", imgBuf.Bytes()},
		{"c1.xhtml", []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><h1>Chapter One</h1><p>Knowledge is power. Calm reading follows!<img src="cover.png" alt="Blue cover"/></p></body></html>`)},
	} {
		w, err := z.Create(entry.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(entry.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func callRPC(t *testing.T, srv *Server, method string, params any) (json.RawMessage, *Error) {
	t.Helper()
	var rawParams json.RawMessage
	if params != nil {
		b, err := json.Marshal(params)
		if err != nil {
			t.Fatal(err)
		}
		rawParams = b
	}
	reqLine, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  method,
		"params":  rawParams,
	})
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := srv.Serve(context.Background(), bytes.NewReader(append(reqLine, '\n')), &out); err != nil {
		t.Fatal(err)
	}
	var resp struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      json.RawMessage `json:"id"`
		Result  json.RawMessage `json:"result"`
		Error   *Error          `json:"error"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp); err != nil {
		t.Fatalf("invalid response JSON %q: %v", out.String(), err)
	}
	if resp.JSONRPC != "2.0" {
		t.Fatalf("jsonrpc = %q", resp.JSONRPC)
	}
	return resp.Result, resp.Error
}

func TestRPCBridgeEndToEndOfflineAndReaderLoad(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib")
	srcDir := filepath.Join(root, "src")
	if err := os.MkdirAll(libDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(srcDir, 0o700); err != nil {
		t.Fatal(err)
	}
	epubPath := filepath.Join(srcDir, "book.epub")
	if err := os.WriteFile(epubPath, rpcFixtureEPUB(t), 0o600); err != nil {
		t.Fatal(err)
	}

	sp := &fakeSpeaker{st: speech.Status{Available: true, Engine: "fake", Detail: "offline fake"}}
	svc := app.New()
	svc.Speaker = sp
	svc.Providers["openlibrary"] = fakeSearcher{}
	svc.JobsDirectory = filepath.Join(root, "jobs")

	srv := New(Options{
		Service:        svc,
		Paths:          config.Paths{Config: filepath.Join(root, "config.json"), State: filepath.Join(root, "state"), Cache: filepath.Join(root, "cache")},
		Config:         config.Config{Library: libDir, Theme: "dark"},
		Version:        "0.1.0",
		NetworkEnabled: false,
	})

	// 1. Handshake, theme spec, doctor, and speech status.
	raw, rpcErr := callRPC(t, srv, "system.hello", nil)
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var hello HelloResult
	if err := json.Unmarshal(raw, &hello); err != nil {
		t.Fatal(err)
	}
	if hello.Protocol != Protocol || hello.ProtocolVersion != ProtocolVersion || hello.NetworkEnabled || hello.ConfiguredTheme != "dark" || len(hello.Methods) < 25 {
		t.Fatalf("unexpected hello: %+v", hello)
	}

	raw, rpcErr = callRPC(t, srv, "theme.spec", nil)
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var ts ThemeResult
	if err := json.Unmarshal(raw, &ts); err != nil || ts.ConfiguredMode != "dark" || ts.Spec.Light.Surface == "" || ts.Spec.Dark.Surface == "" {
		t.Fatalf("unexpected theme.spec: %s %v", raw, err)
	}

	if _, rpcErr = callRPC(t, srv, "doctor.report", nil); rpcErr != nil {
		t.Fatal(rpcErr)
	}

	// 2. Network-disabled refusal on online search/evaluate/acquire.
	if _, rpcErr = callRPC(t, srv, "discovery.search", map[string]any{"source": "openlibrary", "query": "verne"}); rpcErr == nil || rpcErr.Code != CodeNetworkDisabled {
		t.Fatalf("expected CodeNetworkDisabled, got %v", rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "discovery.evaluate", map[string]any{"id": "archive:item"}); rpcErr == nil || rpcErr.Code != CodeNetworkDisabled {
		t.Fatalf("expected CodeNetworkDisabled on evaluate, got %v", rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "acquisition.start", map[string]any{"source_id": "archive:x", "source_file": "a.epub", "output": filepath.Join(root, "out")}); rpcErr == nil || rpcErr.Code != CodeNetworkDisabled {
		t.Fatalf("expected CodeNetworkDisabled on acquire, got %v", rpcErr)
	}

	// 3. Library init -> preview import -> apply import -> holdings -> cover -> passage search -> reader.load -> citation -> bookmarks.
	if _, rpcErr = callRPC(t, srv, "library.init", map[string]any{"library": libDir}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "library.status", nil); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	raw, rpcErr = callRPC(t, srv, "library.import", map[string]any{"source": epubPath})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var preview library.ImportResult
	if err := json.Unmarshal(raw, &preview); err != nil || preview.Applied || preview.Plan == "" {
		t.Fatalf("preview import: %s %v", raw, err)
	}
	raw, rpcErr = callRPC(t, srv, "library.import", map[string]any{"source": epubPath, "apply": true, "plan": preview.Plan})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var applied library.ImportResult
	if err := json.Unmarshal(raw, &applied); err != nil || !applied.Applied || applied.AssetID == "" {
		t.Fatalf("applied import: %s %v", raw, err)
	}
	assetID := applied.AssetID

	raw, rpcErr = callRPC(t, srv, "library.holdings", map[string]any{"limit": 10})
	if rpcErr != nil || !strings.Contains(string(raw), assetID) {
		t.Fatalf("holdings: %s %v", raw, rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "library.related", map[string]any{"asset_id": assetID}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "library.recordings", nil); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "library.citation", map[string]any{"asset_id": assetID}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "library.check", nil); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "jobs.snapshot", nil); rpcErr != nil {
		t.Fatal(rpcErr)
	}

	// Cover returns declared PNG bytes as base64.
	raw, rpcErr = callRPC(t, srv, "content.cover", map[string]any{"asset_id": assetID})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var cov CoverResult
	if err := json.Unmarshal(raw, &cov); err != nil || cov.Status != "declared" || cov.DataBase64 == "" {
		t.Fatalf("cover: %s %v", raw, err)
	}
	decoded, err := base64.StdEncoding.DecodeString(cov.DataBase64)
	if err != nil || !bytes.HasPrefix(decoded, []byte("\x89PNG")) {
		t.Fatalf("decoded cover not PNG: %v", err)
	}

	// Passage search, units, locate, read, and shared reader.load.
	if _, rpcErr = callRPC(t, srv, "content.search", map[string]any{"query": "Knowledge power"}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "content.units", map[string]any{"asset_id": assetID}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "content.locate", map[string]any{"asset_id": assetID, "text": "Knowledge is power"}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "content.read", map[string]any{"asset_id": assetID, "representation": "epub-text/2", "unit": 0}); rpcErr != nil {
		t.Fatal(rpcErr)
	}

	raw, rpcErr = callRPC(t, srv, "reader.load", map[string]any{"asset_id": assetID, "rate": 250})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var loaded ReaderLoadResult
	if err := json.Unmarshal(raw, &loaded); err != nil {
		t.Fatal(err)
	}
	if loaded.Representation != "epub-text/2" || len(loaded.Tokens) == 0 || len(loaded.Utterances) == 0 {
		t.Fatalf("reader.load incomplete: %+v", loaded)
	}
	foundORP := false
	for _, tok := range loaded.Tokens {
		if tok.Kind == "word" && tok.Text == "Knowledge" && tok.Before+tok.Focus+tok.After == "Knowledge" && tok.Focus != "" && tok.DwellMS > 0 {
			foundORP = true
		}
	}
	if !foundORP {
		t.Fatalf("reader.load missing ORP/dwell token for Knowledge: %+v", loaded.Tokens)
	}
	foundGapUtterance := false
	for _, u := range loaded.Utterances {
		if u.Kind == "gap" && strings.Contains(u.Text, "Omitted content:") {
			foundGapUtterance = true
		}
	}
	if !foundGapUtterance {
		t.Fatalf("reader.load missing explicit gap utterance: %+v", loaded.Utterances)
	}

	// Bookmarks lifecycle.
	if _, rpcErr = callRPC(t, srv, "bookmarks.enable", nil); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "bookmarks.save", map[string]any{
		"asset_id":          assetID,
		"representation":    loaded.Representation,
		"representation_id": loaded.RepresentationID,
		"unit":              0,
		"offset":            0,
	}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "bookmarks.note", map[string]any{"asset_id": assetID, "text": "Key chapter"}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "bookmarks.list", nil); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "bookmarks.resume", map[string]any{"asset_id": assetID}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "bookmarks.delete", map[string]any{"asset_id": assetID}); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "bookmarks.disable", nil); rpcErr != nil {
		t.Fatal(rpcErr)
	}

	// Speech status and speak over injected offline double.
	if _, rpcErr = callRPC(t, srv, "speech.status", nil); rpcErr != nil {
		t.Fatal(rpcErr)
	}
	if _, rpcErr = callRPC(t, srv, "speech.speak", map[string]any{"text": "Calm reading.", "rate": 250}); rpcErr != nil || len(sp.spoken) != 1 {
		t.Fatalf("speech.speak: err=%v spoken=%+v", rpcErr, sp.spoken)
	}

	// Explicit max_bytes on reader.load with a cursor must override the cursor's previous chunk size.
	smallRaw, rpcErr := callRPC(t, srv, "reader.load", map[string]any{"asset_id": assetID, "max_bytes": 16})
	if rpcErr != nil {
		t.Fatalf("reader.load small: %v", rpcErr)
	}
	var small ReaderLoadResult
	if err := json.Unmarshal(smallRaw, &small); err != nil || small.Continuation == "" {
		t.Fatalf("reader.load small decode/continuation: %s %v", smallRaw, err)
	}
	bigRaw, rpcErr := callRPC(t, srv, "reader.load", map[string]any{"asset_id": assetID, "cursor": small.Continuation, "max_bytes": 512})
	if rpcErr != nil {
		t.Fatalf("reader.load big with cursor: %v", rpcErr)
	}
	var big ReaderLoadResult
	if err := json.Unmarshal(bigRaw, &big); err != nil {
		t.Fatalf("reader.load big decode: %v", err)
	}
	if big.EndOffset-big.Offset <= 16 {
		t.Fatalf("reader.load ignored explicit max_bytes=512 with cursor from max_bytes=16: offset=%d end=%d", big.Offset, big.EndOffset)
	}

	// Online search works when NetworkEnabled is true.
	onlineSrv := New(Options{Service: svc, NetworkEnabled: true})
	raw, rpcErr = callRPC(t, onlineSrv, "discovery.search", map[string]any{"source": "openlibrary", "query": "treatise"})
	if rpcErr != nil || !strings.Contains(string(raw), "Fixture Treatise") {
		t.Fatalf("online discovery.search: %s %v", raw, rpcErr)
	}

	// content.locate auto-detects representation when omitted.
	raw, rpcErr = callRPC(t, srv, "content.locate", map[string]any{
		"asset_id": assetID,
		"text":     "Calm reading",
	})
	if rpcErr != nil || !strings.Contains(string(raw), `"matches"`) {
		t.Fatalf("content.locate auto-detect: %s %v", raw, rpcErr)
	}

	// reader.load with explicit cursor resolves representation and units cleanly.
	var locRes struct {
		Matches []struct {
			Cursor string `json:"cursor"`
		} `json:"matches"`
	}
	if err := json.Unmarshal(raw, &locRes); err != nil || len(locRes.Matches) == 0 || locRes.Matches[0].Cursor == "" {
		t.Fatalf("locate missing cursor: %s %v", raw, err)
	}
	raw, rpcErr = callRPC(t, srv, "reader.load", map[string]any{
		"asset_id": assetID,
		"cursor":   locRes.Matches[0].Cursor,
		"rate":     240,
	})
	if rpcErr != nil || !strings.Contains(string(raw), "Calm reading") {
		t.Fatalf("reader.load with cursor: %s %v", raw, rpcErr)
	}

	// library.export writes a verified copy into an explicit directory.
	exportDir := filepath.Join(root, "exported")
	if err := os.MkdirAll(exportDir, 0o700); err != nil {
		t.Fatal(err)
	}
	raw, rpcErr = callRPC(t, srv, "library.export", map[string]any{
		"asset_id":  assetID,
		"directory": exportDir,
	})
	if rpcErr != nil || !strings.Contains(string(raw), `"sha256"`) {
		t.Fatalf("library.export: %s %v", raw, rpcErr)
	}

	// content.read rejects negative max_bytes with CodeInvalidParams.
	if _, rpcErr = callRPC(t, srv, "content.read", map[string]any{"asset_id": assetID, "max_bytes": -5}); rpcErr == nil || rpcErr.Code != CodeInvalidParams {
		t.Fatalf("expected CodeInvalidParams on negative max_bytes, got %v", rpcErr)
	}
	// No-param endpoints reject unknown parameter fields strictly.
	for _, method := range []string{"system.hello", "theme.spec", "doctor.report", "speech.status"} {
		if _, rpcErr = callRPC(t, srv, method, map[string]any{"unexpected": 1}); rpcErr == nil || rpcErr.Code != CodeInvalidParams {
			t.Fatalf("%s accepted unknown param: %v", method, rpcErr)
		}
	}
}

func TestRPCFramingErrorsNotificationsAndOversizedFrames(t *testing.T) {
	srv := New(Options{Service: app.New()})
	// Malformed JSON, non-object JSON values, invalid object without id, unknown method, unknown param field, and valid notification.
	stream := strings.Join([]string{
		"",
		"{bad json",
		"null",
		"[]",
		"123",
		"{}",
		`{"jsonrpc":"1.0","method":"system.hello"}`,
		`{"jsonrpc":"1.0","id":1,"method":"system.hello"}`,
		`{"jsonrpc":"2.0","id":2,"method":"no.such.method"}`,
		`{"jsonrpc":"2.0","id":3,"method":"library.status","params":{"bogus":1}}`,
		`{"jsonrpc":"2.0","method":"system.hello"}`,
	}, "\n") + "\n"
	var out bytes.Buffer
	if err := srv.Serve(context.Background(), strings.NewReader(stream), &out); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	wantCodes := []int{
		CodeParseError,
		CodeInvalidRequest,
		CodeInvalidRequest,
		CodeInvalidRequest,
		CodeInvalidRequest,
		CodeInvalidRequest,
		CodeInvalidRequest,
		CodeMethodNotFound,
		CodeInvalidParams,
	}
	if len(lines) != len(wantCodes) {
		t.Fatalf("expected %d responses (valid notification skipped), got %d:\n%s", len(wantCodes), len(lines), out.String())
	}
	for i, line := range lines {
		var resp response
		if err := json.Unmarshal([]byte(line), &resp); err != nil || resp.Error == nil || resp.Error.Code != wantCodes[i] {
			t.Fatalf("line %d: got %s, want code %d", i, line, wantCodes[i])
		}
	}

	// Oversized request frame is rejected cleanly without dropping subsequent frames.
	big := `{"jsonrpc":"2.0","id":9,"method":"system.hello","params":{"pad":"` + strings.Repeat("a", MaxRequestBytes+10) + `"}}` + "\n" +
		`{"jsonrpc":"2.0","id":10,"method":"system.hello"}` + "\n"
	out.Reset()
	if err := srv.Serve(context.Background(), strings.NewReader(big), &out); err != nil {
		t.Fatal(err)
	}
	lines = strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 2 || !strings.Contains(lines[0], "maximum frame size") || !strings.Contains(lines[1], Protocol) {
		t.Fatalf("oversized frame recovery failed:\n%s", out.String())
	}

	// EOF-terminated oversized request (without trailing newline) must still emit an error frame.
	bigEOF := `{"jsonrpc":"2.0","id":11,"method":"system.hello","params":{"pad":"` + strings.Repeat("b", MaxRequestBytes+10) + `"}}`
	out.Reset()
	if err := srv.Serve(context.Background(), strings.NewReader(bigEOF), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "maximum frame size") {
		t.Fatalf("EOF-terminated oversized frame was silently dropped: %q", out.String())
	}

	// Canceled context exits Serve immediately.
	cctx, cancel := context.WithCancel(context.Background())
	cancel()
	out.Reset()
	if err := srv.Serve(cctx, strings.NewReader(`{"jsonrpc":"2.0","id":12,"method":"system.hello"}`+"\n"), &out); err != nil || out.Len() != 0 {
		t.Fatalf("canceled Serve: err=%v out=%q", err, out.String())
	}
}

func rpcNavFixtureEPUB(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	f, err := z.CreateHeader(&zip.FileHeader{Name: "mimetype", Method: zip.Store})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.Write([]byte("application/epub+zip")); err != nil {
		t.Fatal(err)
	}
	for _, entry := range []struct {
		name string
		body []byte
	}{
		{"META-INF/container.xml", []byte(`<container xmlns="urn:oasis:names:tc:opendocument:xmlns:container"><rootfiles><rootfile full-path="book.opf" media-type="application/oebps-package+xml"/></rootfiles></container>`)},
		{"book.opf", []byte(`<package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="pub"><metadata xmlns:dc="http://purl.org/dc/elements/1.1/"><dc:identifier id="pub">urn:uuid:00000000-0000-4000-8000-000000000001</dc:identifier><dc:title>Nav Test Book</dc:title><dc:language>en</dc:language></metadata><manifest><item id="nav" href="nav.xhtml" media-type="application/xhtml+xml" properties="nav"/><item id="c1" href="c1.xhtml" media-type="application/xhtml+xml"/><item id="c2" href="c2.xhtml" media-type="application/xhtml+xml"/></manifest><spine><itemref idref="c1"/><itemref idref="c2"/></spine></package>`)},
		{"nav.xhtml", []byte(`<html xmlns="http://www.w3.org/1999/xhtml" xmlns:epub="http://www.idpf.org/2007/ops"><body><nav epub:type="toc"><ol><li><a href="c1.xhtml#s1">Prologue</a></li><li><a href="c2.xhtml#s2">Chapter Two</a></li></ol></nav><nav epub:type="page-list"><ol><li><a href="c1.xhtml#s1">i</a></li><li><a href="c2.xhtml#s2">1</a></li></ol></nav></body></html>`)},
		{"c1.xhtml", []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><h1 id="s1">Prologue</h1><p>Opening words.</p></body></html>`)},
		{"c2.xhtml", []byte(`<html xmlns="http://www.w3.org/1999/xhtml"><body><h1 id="s2">Chapter Two</h1><p>Second section.</p></body></html>`)},
	} {
		w, err := z.Create(entry.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(entry.body); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestRPCNavigationPagesIngestAndRescan(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib")
	srcDir := filepath.Join(root, "inbox")
	if err := os.MkdirAll(libDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(srcDir, 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "navbook.epub"), rpcNavFixtureEPUB(t), 0o600); err != nil {
		t.Fatal(err)
	}

	svc := app.New()
	svc.Scanner = fakeRPCScanner{}
	srv := New(Options{
		Service:        svc,
		Paths:          config.Paths{Config: filepath.Join(root, "config.json"), State: filepath.Join(root, "state"), Cache: filepath.Join(root, "cache")},
		Config:         config.Config{Library: libDir},
		NetworkEnabled: false,
	})
	if _, rpcErr := callRPC(t, srv, "library.init", map[string]any{"library": libDir}); rpcErr != nil {
		t.Fatal(rpcErr)
	}

	// Preview ingest, then apply ingest without scan so holding starts in review.
	raw, rpcErr := callRPC(t, srv, "library.ingest", map[string]any{"folder": srcDir})
	if rpcErr != nil || !strings.Contains(string(raw), `"applied":false`) {
		t.Fatalf("preview ingest: %s %v", raw, rpcErr)
	}
	raw, rpcErr = callRPC(t, srv, "library.ingest", map[string]any{"folder": srcDir, "apply": true})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var ingested library.IngestResult
	if err := json.Unmarshal(raw, &ingested); err != nil || !ingested.Applied || len(ingested.Items) == 0 || ingested.Items[0].Import == nil {
		t.Fatalf("apply ingest: %s %v", raw, err)
	}
	assetID := ingested.Items[0].Import.AssetID

	// Declared EPUB TOC via content.navigation and page-list via content.pages.
	raw, rpcErr = callRPC(t, srv, "content.navigation", map[string]any{"asset_id": assetID})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var navRes content.Result
	if err := json.Unmarshal(raw, &navRes); err != nil || len(navRes.Navigation) == 0 || len(navRes.Navigation[0].Entries) != 2 || navRes.Navigation[0].Entries[0].Label != "Prologue" || navRes.Navigation[0].Entries[1].Label != "Chapter Two" {
		t.Fatalf("content.navigation: %s %v", raw, err)
	}

	raw, rpcErr = callRPC(t, srv, "content.pages", map[string]any{"asset_id": assetID})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var pageRes content.Result
	if err := json.Unmarshal(raw, &pageRes); err != nil || len(pageRes.PageLists) == 0 || len(pageRes.PageLists[0].Entries) != 2 {
		t.Fatalf("content.pages: %s %v", raw, err)
	}

	// Rescan preview then apply promotes the unscanned holding via fakeRPCScanner.
	raw, rpcErr = callRPC(t, srv, "library.rescan", map[string]any{})
	if rpcErr != nil || !strings.Contains(string(raw), `"applied":false`) {
		t.Fatalf("preview rescan: %s %v", raw, rpcErr)
	}
	raw, rpcErr = callRPC(t, srv, "library.rescan", map[string]any{"apply": true})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var rescanned library.RescanResult
	if err := json.Unmarshal(raw, &rescanned); err != nil || !rescanned.Applied || rescanned.Promoted != 1 {
		t.Fatalf("apply rescan: %s %v", raw, err)
	}
}

func TestRPCReadingListAndNotesRoundTrip(t *testing.T) {
	root := t.TempDir()
	libDir := filepath.Join(root, "lib")
	if err := os.MkdirAll(libDir, 0o700); err != nil {
		t.Fatal(err)
	}
	listFile := filepath.Join(root, "reading-list.json")
	notesFile := filepath.Join(root, "notes.json")
	exportFile := filepath.Join(root, "libby-journey.json")

	if err := os.WriteFile(exportFile, []byte(`{"readingJourney":{"title":{"text":"Exported Loan","isbn":"9780306406157"},"highlights":[{"quote":"Memorable line."}]}}`), 0o600); err != nil {
		t.Fatal(err)
	}

	svc := app.New()
	svc.Scanner = fakeRPCScanner{}
	srv := New(Options{
		Service:        svc,
		Paths:          config.Paths{Config: filepath.Join(root, "config.json"), State: filepath.Join(root, "state"), Cache: filepath.Join(root, "cache")},
		Config:         config.Config{Library: libDir},
		NetworkEnabled: false,
	})
	if _, rpcErr := callRPC(t, srv, "library.init", map[string]any{"library": libDir}); rpcErr != nil {
		t.Fatal(rpcErr)
	}

	// Reading list add -> status -> remove.
	raw, rpcErr := callRPC(t, srv, "reading_list.add", map[string]any{
		"path":     listFile,
		"library":  libDir,
		"id":       "rpc-libby-1",
		"title":    "External Book",
		"provider": "libby",
		"url":      "https://share.libbyapp.com/title/987",
	})
	if rpcErr != nil || !strings.Contains(string(raw), `"action":"added"`) {
		t.Fatalf("reading_list.add: %s %v", raw, rpcErr)
	}
	raw, rpcErr = callRPC(t, srv, "reading_list.status", map[string]any{"path": listFile, "library": libDir})
	if rpcErr != nil || !strings.Contains(string(raw), `"action_state":"open_in_provider"`) {
		t.Fatalf("reading_list.status: %s %v", raw, rpcErr)
	}
	raw, rpcErr = callRPC(t, srv, "reading_list.remove", map[string]any{"path": listFile, "library": libDir, "id": "rpc-libby-1"})
	if rpcErr != nil || !strings.Contains(string(raw), `"total":0`) {
		t.Fatalf("reading_list.remove: %s %v", raw, rpcErr)
	}

	// Notes import preview -> apply -> list -> remove.
	raw, rpcErr = callRPC(t, srv, "notes.import", map[string]any{"input": exportFile, "output": notesFile, "library": libDir})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var preview library.NotesImportResult
	if err := json.Unmarshal(raw, &preview); err != nil || preview.Applied || preview.Plan == "" {
		t.Fatalf("notes.import preview: %s %v", raw, err)
	}
	raw, rpcErr = callRPC(t, srv, "notes.import", map[string]any{
		"input": exportFile, "output": notesFile, "library": libDir, "apply": true, "plan": preview.Plan,
	})
	if rpcErr != nil {
		t.Fatal(rpcErr)
	}
	var applied library.NotesImportResult
	if err := json.Unmarshal(raw, &applied); err != nil || !applied.Applied || applied.TotalBatches != 1 {
		t.Fatalf("notes.import apply: %s %v", raw, err)
	}
	raw, rpcErr = callRPC(t, srv, "notes.list", map[string]any{"path": notesFile, "library": libDir})
	if rpcErr != nil || !strings.Contains(string(raw), applied.Batch.BatchID) {
		t.Fatalf("notes.list: %s %v", raw, rpcErr)
	}
	raw, rpcErr = callRPC(t, srv, "notes.remove", map[string]any{"path": notesFile, "library": libDir, "batch_id": applied.Batch.BatchID})
	if rpcErr != nil || !strings.Contains(string(raw), `"total_batches":0`) {
		t.Fatalf("notes.remove: %s %v", raw, rpcErr)
	}
}

func TestWave49RPCSecurityAndValidation(t *testing.T) {
	ctx := context.Background()
	libDir := t.TempDir()
	if _, err := library.Initialize(ctx, libDir); err != nil {
		t.Fatal(err)
	}
	srv := New(Options{Service: app.Service{}, Config: config.Config{Library: libDir}, NetworkEnabled: false})

	// 1. JSON-RPC 2.0 request id must be string, number, or null.
	for _, bad := range []string{
		`{"jsonrpc":"2.0","id":{},"method":"system.hello"}`,
		`{"jsonrpc":"2.0","id":[1],"method":"system.hello"}`,
		`{"jsonrpc":"2.0","id":true,"method":"system.hello"}`,
	} {
		resp, notify := srv.dispatch(ctx, []byte(bad))
		if notify || resp.Error == nil || resp.Error.Code != CodeInvalidRequest {
			t.Fatalf("expected CodeInvalidRequest for %s, got notify=%v resp=%+v", bad, notify, resp)
		}
	}

	// 2. Default-library confinement applies to reading_list.add and notes.import when library is omitted.
	inControl := filepath.Join(libDir, ".nemalo", "bad-list.json")
	if _, rpcErr := callRPC(t, srv, "reading_list.add", map[string]any{
		"path":     inControl,
		"id":       "x1",
		"title":    "Bad",
		"provider": "libby",
		"url":      "https://share.libbyapp.com/title/1",
	}); rpcErr == nil {
		t.Fatal("expected reading_list.add into default library .nemalo to fail")
	}
	inAssets := filepath.Join(libDir, "assets", "bad-list.json")
	if _, rpcErr := callRPC(t, srv, "reading_list.add", map[string]any{
		"path":     inAssets,
		"id":       "x2",
		"title":    "Bad",
		"provider": "libby",
		"url":      "https://share.libbyapp.com/title/2",
	}); rpcErr == nil {
		t.Fatal("expected reading_list.add into default library assets to fail")
	}
	if _, rpcErr := callRPC(t, srv, "notes.import", map[string]any{
		"input":  filepath.Join(libDir, "missing.json"),
		"output": filepath.Join(libDir, "assets", "bad-notes.json"),
	}); rpcErr == nil {
		t.Fatal("expected notes.import into default library assets to fail")
	}

	// 3. reader.load rejects negative max_bytes with CodeInvalidParams.
	if _, rpcErr := callRPC(t, srv, "reader.load", map[string]any{
		"asset_id":  "sha256:" + strings.Repeat("0", 64),
		"max_bytes": -10,
	}); rpcErr == nil || rpcErr.Code != CodeInvalidParams {
		t.Fatalf("expected CodeInvalidParams for negative max_bytes, got %+v", rpcErr)
	}

	// 4. acquisition.start validates params before returning CodeNetworkDisabled.
	if _, rpcErr := callRPC(t, srv, "acquisition.start", map[string]any{"bogus": 1}); rpcErr == nil || rpcErr.Code != CodeInvalidParams {
		t.Fatalf("expected CodeInvalidParams for invalid acquisition.start params while offline, got %+v", rpcErr)
	}

	// 5. bookmarks.save rejects empty asset_id and cursor with CodeInvalidParams.
	if _, rpcErr := callRPC(t, srv, "bookmarks.save", map[string]any{}); rpcErr == nil || rpcErr.Code != CodeInvalidParams {
		t.Fatalf("expected CodeInvalidParams for empty bookmarks.save, got %+v", rpcErr)
	}
}
