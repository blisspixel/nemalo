package nativecheck

import (
	"bytes"
	"context"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"github.com/modelcontextprotocol/go-sdk/mcp"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/cli"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/decode"
	"github.com/blisspixel/nemalo/internal/mcpserver"
)

func TestCrossEditionThroughRealCLIAndInMemoryMCP(t *testing.T) {
	tools := filepath.Join(t.TempDir(), "empty-tools")
	for _, key := range []string{"PATH", "ProgramData", "ProgramFiles", "ProgramFiles(x86)", "ProgramW6432", "CommonProgramFiles", "CommonProgramFiles(x86)", "CommonProgramW6432", "ALLUSERSPROFILE"} {
		t.Setenv(key, tools)
	}
	scans := 0
	service := app.Service{
		Scanner: missingScanner{&scans},
		PCMDecoder: func(context.Context, string, string, int64, decode.PCMRequest) (decode.PCMRange, error) {
			t.Fatal("cross-edition check invoked PCM decoder")
			return decode.PCMRange{}, errors.New("unexpected decoder")
		},
	}
	s := testSuite(t, func(ctx context.Context, in invocation) reply {
		var stdout, stderr bytes.Buffer
		code := cli.Execute(ctx, in.args, &stdout, &stderr, service, func(string) string { return "" }, func() (config.Paths, error) {
			return config.Paths{Config: filepath.Join(in.directory, "unused-config"), State: filepath.Join(in.directory, "state"), Cache: filepath.Join(in.directory, "cache")}, nil
		}, func(context.Context, app.Service, cli.TerminalOptions) error {
			t.Fatal("cross-edition check opened a terminal")
			return errors.New("unexpected terminal")
		})
		return reply{stdout: stdout.Bytes(), stderr: stderr.Bytes(), exit: code}
	})
	s.openMCP = func(ctx context.Context, in invocation) (*mcp.ClientSession, error) {
		var scopes []string
		for i := 0; i+1 < len(in.args); i++ {
			if in.args[i] == "--scope" {
				scopes = append(scopes, in.args[i+1])
			}
		}
		server, err := mcpserver.New(service, mcpserver.Options{Scopes: scopes, Version: "test"})
		if err != nil {
			return nil, err
		}
		st, ct := mcp.NewInMemoryTransports()
		srvCtx, cancel := context.WithCancel(ctx)
		t.Cleanup(cancel)
		go func() { _ = server.Run(srvCtx, st) }()
		return mcp.NewClient(&mcp.Implementation{Name: "test-cross-edition", Version: "1"}, nil).Connect(ctx, ct, nil)
	}

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	s.ctx = ctx
	s.crossEdition()
	if s.err != nil {
		t.Fatal(s.err)
	}
	r := s.result.CrossEdition
	if r == nil || r.Status != "passed" || r.Schema != "nemalo-cross-edition-check/1" || r.OriginalAssetID == "" || r.TranslatedAssetID == "" || r.OriginalAssetID == r.TranslatedAssetID {
		t.Fatalf("unexpected cross-edition report: %+v", r)
	}
	if len(r.CLICommands) != 21 || len(r.MCPCalls) != 16 || scans != 0 {
		t.Fatalf("unexpected counts: cli=%d mcp=%d scans=%d", len(r.CLICommands), len(r.MCPCalls), scans)
	}
	for _, c := range r.CLICommands {
		if c.Exit != c.ExpectedExit {
			t.Fatalf("CLI command %s exit %d, want %d", c.Name, c.Exit, c.ExpectedExit)
		}
	}
	for _, m := range r.MCPCalls {
		if m.IsError != m.ExpectedError {
			t.Fatalf("MCP call %s is_error=%v, want %v", m.Name, m.IsError, m.ExpectedError)
		}
	}
}
