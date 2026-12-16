package nativecheck

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
	"time"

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

	if err := conn.Close(); err != nil && !strings.Contains(err.Error(), "already closed") {
		s.fail(fmt.Errorf("rpc clean EOF close: %w", err))
	}
	if s.err == nil {
		r.Status = "passed"
	}
}
