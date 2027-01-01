package rpc

import (
	"bytes"
	"encoding/json"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/library"
)

// Unlike callRPC, keep the same Serve invocation across frames.
func bookmarkPipe(t *testing.T, srv *Server) func(int, string, any, bool) map[string]string {
	t.Helper()
	in, send := io.Pipe()
	recv, out := io.Pipe()
	done := make(chan error, 1)
	go func() {
		err := srv.Serve(t.Context(), in, out)
		in.Close()
		out.Close()
		done <- err
	}()
	t.Cleanup(func() {
		send.Close()
		recv.Close()
		if err := <-done; err != nil {
			t.Error(err)
		}
	})
	enc, dec := json.NewEncoder(send), json.NewDecoder(recv)
	return func(id int, op string, params any, success bool) map[string]string {
		t.Helper()
		if err := enc.Encode(map[string]any{
			"jsonrpc": "2.0", "id": id, "method": "bookmarks.bound." + op, "params": params,
		}); err != nil {
			t.Fatal(err)
		}
		var reply struct {
			ID     int               `json:"id"`
			Result map[string]string `json:"result"`
			Error  *Error            `json:"error"`
		}
		if err := dec.Decode(&reply); err != nil || reply.ID != id || (reply.Error == nil) != success {
			t.Fatalf("unexpected bound response for %s request %d", op, id)
		}
		return reply.Result
	}
}

func TestBoundBookmarkPipes(t *testing.T) {
	ctx := t.Context()
	root := t.TempDir()
	state, err := library.Initialize(ctx, root)
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "book.epub")
	if err := os.WriteFile(src, rpcFixtureEPUB(t), 0600); err != nil {
		t.Fatal(err)
	}
	book, err := library.Import(ctx, library.ImportRequest{Library: root, Source: src, Apply: true})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := library.EnableBookmarks(ctx, root); err != nil {
		t.Fatal(err)
	}
	srv := New(Options{Service: app.New(), Config: config.Config{Library: root}})
	raw, fault := callRPC(t, srv, "reader.load", map[string]any{"catalog": root, "root": root, "asset_id": book.AssetID, "rate": 250})
	var loaded ReaderLoadResult
	if fault != nil || json.Unmarshal(raw, &loaded) != nil || loaded.RepresentationID == "" {
		t.Fatal("synthetic reader load failed")
	}
	journal := func() []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, ".nemalo", "bookmarks.jsonl"))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	a, b := bookmarkPipe(t, srv), bookmarkPipe(t, srv)
	bind := map[string]string{"library": root, "library_id": state.LibraryID}
	a(1, "bind", map[string]string{"library": "", "library_id": state.LibraryID}, false)
	target := a(2, "bind", bind, true)["target"]
	save := map[string]any{
		"library": root, "library_id": state.LibraryID, "asset_id": book.AssetID, "target": target,
		"representation": loaded.Representation, "representation_id": loaded.RepresentationID,
		"unit": 0, "offset": 0, "cursor": "", "prior_note": "",
	}
	before := journal()
	b(1, "save", save, false)
	a(2, "save", save, false)
	if !bytes.Equal(before, journal()) {
		t.Fatal("refused save changed journal")
	}
	saved := a(3, "save", save, true)
	if saved["bookmark_id"] == "" || saved["receipt"] == "" || saved["target"] == "" || saved["target"] == target {
		t.Fatal("missing or unchanged handle")
	}
	note := map[string]string{"receipt": saved["receipt"], "text": "synthetic draft"}
	before = journal()
	a(4, "save", save, false)
	b(2, "note", note, false)
	a(5, "note", map[string]any{"receipt": saved["receipt"], "text": nil}, false)
	if !bytes.Equal(before, journal()) {
		t.Fatal("refused continuation changed journal")
	}
	if a(6, "note", note, true)["bookmark_id"] != saved["bookmark_id"] {
		t.Fatal("note changed identity")
	}
	before = journal()
	note["text"] = "duplicate"
	a(7, "note", note, false)
	save["target"] = saved["target"]
	partial := a(8, "save", save, true)
	if partial["bookmark_id"] != saved["bookmark_id"] || partial["receipt"] != "" || partial["target"] != "" {
		t.Fatal("prior note mismatch authorized a follow-up")
	}
	save["target"] = a(9, "bind", bind, true)["target"]
	save["prior_note"] = "synthetic draft"
	next := a(10, "save", save, true)
	if next["receipt"] == "" {
		t.Fatal("missing fresh receipt")
	}
	current := a(11, "bind", bind, true)["target"]
	note["receipt"] = next["receipt"]
	a(12, "note", note, false)
	a(13, "release", map[string]string{"target": next["target"]}, false)
	a(14, "release", map[string]string{"target": current}, true)
	save["target"] = current
	a(15, "save", save, false)
	if !bytes.Equal(before, journal()) {
		t.Fatal("duplicate, same-place save or stale continuation changed journal")
	}
}

func TestBoundBookmarkExpiry(t *testing.T) {
	now := time.Now()
	b := bookmarkSession{lastID: 9, handle: "test", continuation: "once", until: now.Add(time.Minute), deadline: now}
	b.expire(now)
	if b.continuation != "" || b.handle == "" {
		t.Fatal("receipt deadline")
	}
	b.expire(b.until)
	if b.handle != "" || b.lastID != 9 {
		t.Fatal("target deadline reset replay fence")
	}
}

func TestBoundBookmarkEnvelope(t *testing.T) {
	srv := New(Options{})
	b := bookmarkSession{handle: "sentinel", until: time.Now().Add(time.Minute)}
	for _, raw := range []string{
		`{"jsonrpc":"2.0","method":"bookmarks.bound.release","params":{"target":"sentinel"}}`,
		`{"jsonrpc":"2.0","id":null,"method":"bookmarks.bound.release","params":{"target":"sentinel"}}`,
		`{"jsonrpc":"2.0","id":1,"id":2,"method":"bookmarks.bound.release","params":{"target":"sentinel"}}`,
		`{"jsonrpc":"2.0","id":3,"method":"bookmarks.bound.release","params":{"Target":"sentinel"}}`,
		`{"jsonrpc":"2.0","id":4,"method":"bookmarks.bound.release","params":{"target":"x","target":"sentinel"}}`,
	} {
		r, notify := srv.dispatchSession(t.Context(), []byte(raw), &b)
		if (!notify && r.Error == nil) || b.handle != "sentinel" {
			t.Fatal("invalid envelope released target")
		}
	}
}
