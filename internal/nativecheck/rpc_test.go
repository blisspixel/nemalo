package nativecheck

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/rpc"
	"github.com/blisspixel/nemalo/internal/speech"
)

type inProcessRPCConn struct {
	srv *rpc.Server
}

func (c *inProcessRPCConn) Call(ctx context.Context, id int, method string, params any) (json.RawMessage, *rpc.Error, error) {
	payload := map[string]any{"jsonrpc": "2.0", "id": id, "method": method}
	if params != nil {
		payload["params"] = params
	}
	reqLine, err := json.Marshal(payload)
	if err != nil {
		return nil, nil, err
	}
	var out bytes.Buffer
	if err := c.srv.Serve(ctx, bytes.NewReader(append(reqLine, '\n')), &out); err != nil {
		return nil, nil, err
	}
	var resp struct {
		Result json.RawMessage `json:"result"`
		Error  *rpc.Error      `json:"error"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(out.Bytes()), &resp); err != nil {
		return nil, nil, err
	}
	return resp.Result, resp.Error, nil
}

func (*inProcessRPCConn) Close() error { return nil }

type silentSpeaker struct{}

func (silentSpeaker) Status() speech.Status {
	return speech.Status{Available: false, Detail: "offline test"}
}
func (silentSpeaker) Speak(context.Context, speech.Request) error { return nil }

func TestNativecheckRPCBridgeSuite(t *testing.T) {
	dir := t.TempDir()
	root, err := os.OpenRoot(dir)
	if err != nil {
		t.Fatal(err)
	}
	defer root.Close()

	scans := 0
	s := newSuite(context.Background(), root, dir, nil)
	s.openRPC = func(_ context.Context, in invocation) (rpcConn, error) {
		lib := filepath.Join(dir, "rpc-library")
		svc := app.New()
		svc.Scanner = missingScanner{&scans}
		svc.Speaker = silentSpeaker{}
		return &inProcessRPCConn{
			srv: rpc.New(rpc.Options{
				Service:        svc,
				Paths:          config.Paths{Config: filepath.Join(dir, "cfg.json"), State: filepath.Join(dir, "state"), Cache: filepath.Join(dir, "cache")},
				Config:         config.Config{Library: lib, Theme: "dark"},
				Version:        "0.1.0",
				NetworkEnabled: false,
			}),
		}, nil
	}
	s.rpcBridge()
	if s.err != nil {
		t.Fatalf("rpcBridge failed: %v", s.err)
	}
	if s.result.RPC == nil || s.result.RPC.Status != "passed" || len(s.result.RPC.Calls) != 33 || scans != 0 {
		t.Fatalf("unexpected RPC report (scans=%d): %+v", scans, s.result.RPC)
	}
}
