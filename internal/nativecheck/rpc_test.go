package nativecheck

import (
	"bufio"
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/rpc"
	"github.com/blisspixel/nemalo/internal/speech"
)

// Keep one Serve invocation across frames, just like the real executable.
type inProcessRPCConn struct {
	*stdioRPCConn
	done <-chan error
}

func newInProcessRPCConn(ctx context.Context, srv *rpc.Server) *inProcessRPCConn {
	in, send := io.Pipe()
	recv, out := io.Pipe()
	done := make(chan error, 1)
	go func() {
		err := srv.Serve(ctx, in, out)
		in.Close()
		out.Close()
		done <- err
	}()
	return &inProcessRPCConn{
		stdioRPCConn: &stdioRPCConn{stdin: send, stdout: bufio.NewReader(recv)},
		done:         done,
	}
}

func (c *inProcessRPCConn) Close() error {
	return errors.Join(c.stdin.Close(), <-c.done)
}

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
	s.openRPC = func(ctx context.Context, in invocation) (rpcConn, error) {
		lib := filepath.Join(dir, "rpc-library")
		svc := app.New()
		svc.Scanner = missingScanner{&scans}
		svc.Speaker = silentSpeaker{}
		return newInProcessRPCConn(ctx, rpc.New(rpc.Options{
			Service:        svc,
			Paths:          config.Paths{Config: filepath.Join(dir, "cfg.json"), State: filepath.Join(dir, "state"), Cache: filepath.Join(dir, "cache")},
			Config:         config.Config{Library: lib, Theme: "dark"},
			Version:        "0.1.0",
			NetworkEnabled: false,
		})), nil
	}
	s.rpcBridge()
	if s.err != nil {
		t.Fatalf("rpcBridge failed: %v", s.err)
	}
	if s.result.RPC == nil || s.result.RPC.Status != "passed" || len(s.result.RPC.Calls) != 43 || scans != 0 {
		t.Fatalf("unexpected RPC report (scans=%d): %+v", scans, s.result.RPC)
	}
}
