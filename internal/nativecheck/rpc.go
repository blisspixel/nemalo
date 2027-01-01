package nativecheck

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strings"
	"time"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/rpc"
)

type RPCReport struct {
	Schema string    `json:"schema"`
	Status string    `json:"status"`
	Calls  []RPCCall `json:"calls"`
}

type RPCCall struct {
	Name          string        `json:"name"`
	Method        string        `json:"method"`
	ExpectedError bool          `json:"expected_error"`
	ErrorCode     int           `json:"error_code,omitempty"`
	Duration      time.Duration `json:"duration_ns"`
}

type rpcConn interface {
	Call(ctx context.Context, id int, method string, params any) (json.RawMessage, *rpc.Error, error)
	Close() error
}

type rpcOpener func(ctx context.Context, in invocation) (rpcConn, error)

type stdioRPCConn struct {
	cmd    *exec.Cmd
	stdin  io.WriteCloser
	stdout *bufio.Reader
}

func openStdioRPC(ctx context.Context, in invocation) (rpcConn, error) {
	cmd := exec.CommandContext(ctx, in.binary, in.args...)
	cmd.Dir, cmd.Env = in.directory, in.env
	cmd.WaitDelay = 3 * time.Second
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		_ = stdin.Close()
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		_ = stdin.Close()
		return nil, err
	}
	return &stdioRPCConn{
		cmd:    cmd,
		stdin:  stdin,
		stdout: bufio.NewReaderSize(stdout, 64<<10),
	}, nil
}

func (c *stdioRPCConn) Call(_ context.Context, id int, method string, params any) (json.RawMessage, *rpc.Error, error) {
	payload := map[string]any{
		"jsonrpc": "2.0",
		"id":      id,
		"method":  method,
	}
	if params != nil {
		payload["params"] = params
	}
	line, err := json.Marshal(payload)
	if err != nil {
		return nil, nil, err
	}
	if _, err := c.stdin.Write(append(line, '\n')); err != nil {
		return nil, nil, err
	}
	respLine, err := c.stdout.ReadBytes('\n')
	if err != nil {
		return nil, nil, err
	}
	var resp struct {
		JSONRPC string          `json:"jsonrpc"`
		ID      int             `json:"id"`
		Result  json.RawMessage `json:"result"`
		Error   *rpc.Error      `json:"error"`
	}
	if err := json.Unmarshal(respLine, &resp); err != nil {
		return nil, nil, err
	}
	if resp.JSONRPC != "2.0" || resp.ID != id {
		return nil, nil, fmt.Errorf("unexpected JSON-RPC framing: jsonrpc=%q id=%d want=%d", resp.JSONRPC, resp.ID, id)
	}
	return resp.Result, resp.Error, nil
}

func (c *stdioRPCConn) Close() error {
	closeErr := c.stdin.Close()
	waitErr := c.cmd.Wait()
	return errors.Join(closeErr, waitErr)
}

func (s *suite) rpcInvoke(report *RPCReport, conn rpcConn, id int, name, method string, wantErrCode int, dst any, params any) {
	if !s.guard() {
		return
	}
	started := time.Now()
	callCtx, cancel := context.WithTimeout(s.ctx, commandDeadline)
	defer cancel()
	raw, rpcErr, err := conn.Call(callCtx, id, method, params)
	dur := time.Since(started)
	call := RPCCall{Name: name, Method: method, ExpectedError: wantErrCode != 0, Duration: dur}
	if rpcErr != nil {
		call.ErrorCode = rpcErr.Code
	}
	report.Calls = append(report.Calls, call)
	if err != nil {
		s.fail(fmt.Errorf("%s (%s): %w", name, method, err))
		return
	}
	if wantErrCode != 0 {
		if rpcErr == nil || rpcErr.Code != wantErrCode {
			s.fail(fmt.Errorf("%s (%s): error=%v, want code %d", name, method, rpcErr, wantErrCode))
		}
		return
	}
	if rpcErr != nil {
		s.fail(fmt.Errorf("%s (%s): unexpected rpc error %v", name, method, rpcErr))
		return
	}
	if dst != nil {
		if err := json.Unmarshal(raw, dst); err != nil {
			s.fail(fmt.Errorf("%s (%s): decode result: %w", name, method, err))
		}
	}
}

// rpcBridge exercises nemalo rpc --transport stdio --no-network against the
// selected native executable over real stdin/stdout pipes.
func (s *suite) rpcBridge() {
	r := &RPCReport{Schema: "nemalo-rpc-check/1", Status: "failed", Calls: []RPCCall{}}
	s.result.RPC = r
	s.mkdir("rpc-library")
	s.mkdir("rpc-source")
	bookBytes, err := repeatedHeadingsBookFixture(
		"Native RPC Reader Fixture",
		"en",
		"9780000000099",
		"Knowledge is power. Native desktop shells call one Go core.",
		"Second chapter keeps clean coordinates and offline utterances.",
	)
	s.fail(err)
	if !s.guard() {
		return
	}
	s.write("rpc-source/book.epub", bookBytes)
	lib := s.path("rpc-library")
	bookPath := s.path("rpc-source/book.epub")

	opener := s.openRPC
	if opener == nil {
		opener = openStdioRPC
	}
	conn, err := opener(s.ctx, invocation{
		binary:    s.binary,
		directory: s.directory,
		env:       s.env,
		args:      []string{"rpc", "--transport", "stdio", "--no-network", "--library", lib, "--theme", "dark"},
	})
	if err != nil {
		s.fail(fmt.Errorf("rpc start: %w", err))
		return
	}

	var hello rpc.HelloResult
	s.rpcInvoke(r, conn, 1, "rpc-hello", "system.hello", 0, &hello, nil)
	s.require(hello.Protocol == rpc.Protocol && hello.ProtocolVersion == rpc.ProtocolVersion && !hello.NetworkEnabled && hello.ConfiguredTheme == "dark", "rpc-hello contract mismatch")

	var themeRes rpc.ThemeResult
	s.rpcInvoke(r, conn, 2, "rpc-theme", "theme.spec", 0, &themeRes, nil)
	s.require(themeRes.ConfiguredMode == "dark" && themeRes.Spec.Light.Surface != "" && themeRes.Spec.Dark.Surface != "", "rpc-theme missing palettes")

	s.rpcInvoke(r, conn, 3, "rpc-doctor", "doctor.report", 0, nil, nil)
	s.rpcInvoke(r, conn, 4, "rpc-init", "library.init", 0, nil, map[string]any{"library": lib})
	s.rpcInvoke(r, conn, 5, "rpc-rescan-preview", "library.rescan", 0, nil, nil)

	var preview library.ImportResult
	s.rpcInvoke(r, conn, 6, "rpc-import-preview", "library.import", 0, &preview, map[string]any{"source": bookPath})
	s.require(!preview.Applied && preview.Plan != "", "rpc-import-preview missing plan digest")

	var applied library.ImportResult
	s.rpcInvoke(r, conn, 7, "rpc-import-apply", "library.import", 0, &applied, map[string]any{"source": bookPath, "apply": true, "plan": preview.Plan})
	s.require(applied.Applied && applied.AssetID != "", "rpc-import-apply did not store asset")

	var holdings library.ManagedPage
	s.rpcInvoke(r, conn, 8, "rpc-holdings", "library.holdings", 0, &holdings, map[string]any{"limit": 10})
	s.require(holdings.Total == 1, "rpc-holdings expected 1 holding")

	var loaded rpc.ReaderLoadResult
	s.rpcInvoke(r, conn, 9, "rpc-reader-load", "reader.load", 0, &loaded, map[string]any{"asset_id": applied.AssetID, "rate": 250})
	s.require(loaded.Representation == "epub-text/2" && len(loaded.Tokens) > 0 && len(loaded.Utterances) > 0, "rpc-reader-load missing tokens or utterances")

	s.rpcInvoke(r, conn, 10, "rpc-citation", "library.citation", 0, nil, map[string]any{"asset_id": applied.AssetID})
	s.rpcInvoke(r, conn, 11, "rpc-content-navigation", "content.navigation", 0, nil, map[string]any{"asset_id": applied.AssetID})
	s.rpcInvoke(r, conn, 12, "rpc-content-pages", "content.pages", 0, nil, map[string]any{"asset_id": applied.AssetID})
	s.rpcInvoke(r, conn, 13, "rpc-ingest-preview", "library.ingest", 0, nil, map[string]any{"folder": s.path("rpc-source")})
	s.rpcInvoke(r, conn, 14, "rpc-speech-status", "speech.status", 0, nil, nil)
	s.rpcInvoke(r, conn, 15, "rpc-network-refused", "discovery.search", rpc.CodeNetworkDisabled, nil, map[string]any{"source": "openlibrary", "query": "test"})
	s.rpcInvoke(r, conn, 16, "rpc-unknown-method", "does.not.exist", rpc.CodeMethodNotFound, nil, nil)

	var st library.State
	s.rpcInvoke(r, conn, 17, "rpc-library-status", "library.status", 0, &st, nil)
	s.require(len(st.Journals) >= 2 && st.Journals[0].EstimatedRemaining > 0 && st.OperationsSequence > 0, "rpc-library-status missing journals headroom")

	var pkgCite app.CitationResult
	s.rpcInvoke(r, conn, 18, "rpc-citation-package", "library.citation", 0, &pkgCite, map[string]any{"asset_id": applied.AssetID, "include_package": true})
	s.require(pkgCite.PackageVerified && pkgCite.PackageStatus == "verified_epub_package", "rpc-citation-package did not verify epub package")

	var bibCite rpc.CitationExportResult
	s.rpcInvoke(r, conn, 19, "rpc-citation-export-bibtex", "library.citation_export", 0, &bibCite, map[string]any{"asset_id": applied.AssetID, "include_package": true, "format": "bibtex"})
	s.require(bibCite.Format == "bibtex" && strings.Contains(bibCite.Text, "@misc{"), "rpc-citation-export-bibtex unexpected output")

	var risCite rpc.CitationExportResult
	s.rpcInvoke(r, conn, 20, "rpc-citation-export-ris", "library.citation_export", 0, &risCite, map[string]any{"asset_id": applied.AssetID, "include_package": true, "format": "ris"})
	s.require(risCite.Format == "ris" && strings.Contains(risCite.Text, "TY  - GEN"), "rpc-citation-export-ris unexpected output")

	var evContent content.Result
	s.rpcInvoke(r, conn, 21, "rpc-content-evidence", "content.read", 0, &evContent, map[string]any{"asset_id": applied.AssetID, "representation": "epub-text/2", "unit": 0, "max_bytes": 64, "evidence": true})
	s.require(evContent.Evidence != nil && strings.HasPrefix(evContent.Evidence.Reference, "nemaloevidence2:"), "rpc-content-evidence missing portable nemaloevidence2 token")

	var evCheck app.EvidenceCheckResult
	s.rpcInvoke(r, conn, 22, "rpc-evidence-check", "evidence.check", 0, &evCheck, map[string]any{"references": []string{evContent.Evidence.Reference}})
	s.require(len(evCheck.Items) == 1 && evCheck.Items[0].Status == "current", "rpc-evidence-check did not confirm current reference")

	rlPath := s.path("rpc-reading-list.json")
	var rlAdd library.ReadingListChangeResult
	s.rpcInvoke(r, conn, 23, "rpc-reading-list-add", "reading_list.add", 0, &rlAdd, map[string]any{"path": rlPath, "title": "Libby Fixture", "provider": "libby", "url": "https://share.libbyapp.com/title/12345"})
	s.require(rlAdd.Total == 1 && rlAdd.Entry.ID != "", "rpc-reading-list-add failed")

	var rlStatus library.ReadingListStatusResult
	s.rpcInvoke(r, conn, 24, "rpc-reading-list-status", "reading_list.status", 0, &rlStatus, map[string]any{"path": rlPath})
	s.require(rlStatus.Total == 1 && len(rlStatus.Entries) == 1 && rlStatus.Entries[0].ActionState == library.ReadingListActionOpenProvider, "rpc-reading-list-status unexpected state")

	var rlOpen app.ReadingListOpenResult
	s.rpcInvoke(r, conn, 25, "rpc-reading-list-open-preview", "reading_list.open", 0, &rlOpen, map[string]any{"path": rlPath, "id": rlAdd.Entry.ID, "apply": false})
	s.require(!rlOpen.Applied && rlOpen.Target == "https://share.libbyapp.com/title/12345", "rpc-reading-list-open-preview unexpected state")

	var rlRm library.ReadingListChangeResult
	s.rpcInvoke(r, conn, 26, "rpc-reading-list-remove", "reading_list.remove", 0, &rlRm, map[string]any{"path": rlPath, "id": rlAdd.Entry.ID})
	s.require(rlRm.Total == 0, "rpc-reading-list-remove failed")

	notesInput := s.path("rpc-koreader-notes.json")
	notesStore := s.path("rpc-reading-notes.json")
	s.write("rpc-koreader-notes.json", []byte(`{"title":"Native RPC Reader Fixture","author":"Fixture Author","entries":[{"chapter":"Chapter I","text":"Knowledge is power.","note":"Verified excerpt","time":1700000000}]}`))

	var notesPrev library.NotesImportResult
	s.rpcInvoke(r, conn, 27, "rpc-notes-import-preview", "notes.import", 0, &notesPrev, map[string]any{"input": notesInput, "output": notesStore, "apply": false})
	s.require(!notesPrev.Applied && notesPrev.Plan != "" && notesPrev.Batch.SourceFormat == "koreader_json" && len(notesPrev.Batch.Entries) == 1, "rpc-notes-import-preview unexpected result")

	var notesApplied library.NotesImportResult
	s.rpcInvoke(r, conn, 28, "rpc-notes-import-apply", "notes.import", 0, &notesApplied, map[string]any{"input": notesInput, "output": notesStore, "apply": true, "plan": notesPrev.Plan})
	s.require(notesApplied.Applied && notesApplied.TotalBatches == 1, "rpc-notes-import-apply failed")

	var notesListed library.NotesListResult
	s.rpcInvoke(r, conn, 29, "rpc-notes-list", "notes.list", 0, &notesListed, map[string]any{"path": notesStore})
	s.require(notesListed.TotalBatches == 1 && len(notesListed.Batches) == 1, "rpc-notes-list failed")

	var notesRemoved library.NotesRemoveResult
	s.rpcInvoke(r, conn, 30, "rpc-notes-remove", "notes.remove", 0, &notesRemoved, map[string]any{"path": notesStore, "batch_id": notesApplied.Batch.BatchID})
	s.require(notesRemoved.TotalBatches == 0, "rpc-notes-remove failed")

	var cmpPrev library.CompactResult
	s.rpcInvoke(r, conn, 31, "rpc-compact-preview", "library.compact", 0, &cmpPrev, map[string]any{"apply": false})
	s.require(!cmpPrev.Applied && cmpPrev.Plan != "" && cmpPrev.JournalSchemaBefore == 1 && cmpPrev.JournalSchemaAfter == 2, "rpc-compact-preview unexpected state")

	var cmpApplied library.CompactResult
	s.rpcInvoke(r, conn, 32, "rpc-compact-apply", "library.compact", 0, &cmpApplied, map[string]any{"apply": true, "plan": cmpPrev.Plan})
	s.require(cmpApplied.Applied && cmpApplied.JournalSchemaAfter == 2 && cmpApplied.CheckpointSequence > 0, "rpc-compact-apply failed")

	var stV2 library.State
	s.rpcInvoke(r, conn, 33, "rpc-library-status-v2", "library.status", 0, &stV2, nil)
	s.require(len(stV2.Journals) >= 2 && stV2.Journals[0].LimitBytes == 64<<20, "rpc-library-status-v2 missing v2 journal limit")

	s.rpcBoundBookmarks(r, conn, hello, lib, stV2.LibraryID, applied.AssetID)

	if err := conn.Close(); err != nil && !strings.Contains(err.Error(), "already closed") {
		s.fail(fmt.Errorf("rpc clean EOF close: %w", err))
	}
	if s.err == nil {
		r.Status = "passed"
	}
}

// Keep the reader and both writes on one connection. No handles or drafts
// belong in the acceptance report.
func (s *suite) rpcBoundBookmarks(r *RPCReport, conn rpcConn, hello rpc.HelloResult, lib, libraryID, asset string) {
	for _, method := range []string{"bind", "save", "note", "release"} {
		s.require(slices.Contains(hello.Methods, "bookmarks.bound."+method), "rpc missing bound bookmark capability")
	}
	var state library.BookmarkState
	s.rpcInvoke(r, conn, 34, "rpc-bookmark-enable", "bookmarks.enable", 0, &state, map[string]string{"library": lib})
	s.require(state.Enabled && state.Library == lib && state.LibraryID == libraryID && libraryID != "" && len(state.Bookmarks) == 0, "unexpected bookmark baseline")

	var bound map[string]string
	s.rpcInvoke(r, conn, 35, "rpc-bookmark-bind", "bookmarks.bound.bind", 0, &bound, map[string]string{"library": lib, "library_id": libraryID})
	s.require(bound["target"] != "", "bookmark bind missing target")
	var chunk rpc.ReaderLoadResult
	s.rpcInvoke(r, conn, 36, "rpc-bookmark-reader", "reader.load", 0, &chunk, map[string]any{"catalog": lib, "root": lib, "asset_id": asset, "rate": 250})
	s.require(chunk.AssetID == asset && chunk.RepresentationID != "" && chunk.Representation == "epub-text/2", "bound reader identity mismatch")

	save := map[string]any{
		"target": bound["target"], "library": lib, "library_id": libraryID, "asset_id": asset,
		"representation": chunk.Representation, "representation_id": chunk.RepresentationID,
		"unit": chunk.Unit, "offset": chunk.Offset, "cursor": "", "prior_note": "",
	}
	var saved map[string]string
	s.rpcInvoke(r, conn, 37, "rpc-bookmark-save", "bookmarks.bound.save", 0, &saved, save)
	s.require(saved["bookmark_id"] != "" && saved["receipt"] != "" && saved["target"] != "" && saved["target"] != bound["target"], "bound save missing continuation")

	const journal = "rpc-library/.nemalo/bookmarks.jsonl"
	before := s.read(journal)
	s.rpcInvoke(r, conn, 38, "rpc-bookmark-old-target", "bookmarks.bound.save", rpc.CodeOperationFailed, nil, save)
	s.require(bytes.Equal(before, s.read(journal)), "rejected target changed bookmark journal")

	const text = "Synthetic reader note"
	var noted map[string]string
	s.rpcInvoke(r, conn, 39, "rpc-bookmark-note", "bookmarks.bound.note", 0, &noted, map[string]string{"receipt": saved["receipt"], "text": text})
	s.require(noted["bookmark_id"] == saved["bookmark_id"], "bound note changed bookmark ID")
	after := s.read(journal)
	s.require(bytes.HasPrefix(after, before) && len(after) > len(before), "bound note did not append")
	s.rpcInvoke(r, conn, 40, "rpc-bookmark-replay", "bookmarks.bound.note", rpc.CodeOperationFailed, nil, map[string]string{"receipt": saved["receipt"], "text": "duplicate"})
	s.rpcInvoke(r, conn, 41, "rpc-bookmark-release", "bookmarks.bound.release", 0, nil, map[string]string{"target": saved["target"]})
	save["target"] = saved["target"]
	s.rpcInvoke(r, conn, 42, "rpc-bookmark-released", "bookmarks.bound.save", rpc.CodeOperationFailed, nil, save)
	s.require(bytes.Equal(after, s.read(journal)), "replay or release changed bookmark journal")

	var current library.BookmarkState
	s.rpcInvoke(r, conn, 43, "rpc-bookmark-readback", "bookmarks.list", 0, &current, map[string]string{"library": lib})
	s.require(current.Library == lib && current.LibraryID == libraryID && len(current.Bookmarks) == 1, "bound bookmark readback failed")
	if s.guard() {
		mark := current.Bookmarks[0]
		s.require(mark.ID == saved["bookmark_id"] && mark.AssetID == asset && mark.Note == text &&
			mark.Representation == chunk.Representation && mark.RepresentationID == chunk.RepresentationID &&
			mark.Unit == chunk.Unit && mark.Offset == chunk.Offset, "bound bookmark location or note mismatch")
	}
}
