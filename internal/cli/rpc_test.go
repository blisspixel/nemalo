package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/rpc"
)

func TestCLIRPCServeOverStdio(t *testing.T) {
	dir := t.TempDir()
	paths := func() (config.Paths, error) {
		return config.Paths{Config: filepath.Join(dir, "missing.json"), State: filepath.Join(dir, "state"), Cache: filepath.Join(dir, "cache")}, nil
	}
	saved := rpcInput
	t.Cleanup(func() { rpcInput = saved })

	// Valid handshake + theme spec + network-disabled search refusal.
	rpcInput = strings.NewReader(
		`{"jsonrpc":"2.0","id":1,"method":"system.hello"}` + "\n" +
			`{"jsonrpc":"2.0","id":2,"method":"theme.spec"}` + "\n" +
			`{"jsonrpc":"2.0","id":3,"method":"discovery.search","params":{"source":"openlibrary","query":"test"}}` + "\n",
	)
	var out, errOut bytes.Buffer
	code := Execute(context.Background(), []string{"rpc", "--transport", "stdio", "--no-network", "--theme", "light"}, &out, &errOut, app.New(), func(string) string { return "" }, paths, func(context.Context, app.Service, TerminalOptions) error {
		return nil
	})
	if code != 0 || errOut.Len() != 0 {
		t.Fatalf("rpc failed: code=%d err=%q out=%q", code, errOut.String(), out.String())
	}
	lines := strings.Split(strings.TrimSpace(out.String()), "\n")
	if len(lines) != 3 {
		t.Fatalf("expected 3 JSON-RPC responses, got %d:\n%s", len(lines), out.String())
	}
	var helloResp struct {
		Result rpc.HelloResult `json:"result"`
	}
	if err := json.Unmarshal([]byte(lines[0]), &helloResp); err != nil {
		t.Fatal(err)
	}
	if helloResp.Result.Protocol != rpc.Protocol || helloResp.Result.NetworkEnabled || helloResp.Result.ConfiguredTheme != "light" {
		t.Fatalf("unexpected hello: %+v", helloResp.Result)
	}
	if !strings.Contains(lines[1], `"configured_mode":"light"`) || !strings.Contains(lines[2], `"code":-32003`) {
		t.Fatalf("unexpected theme/network responses:\n%s\n%s", lines[1], lines[2])
	}

	// Invalid transport or conflicting network flags fail with exit code 2.
	for _, args := range [][]string{
		{"rpc", "--transport", "http"},
		{"rpc", "--allow-network", "--no-network"},
		{"rpc", "extra-arg"},
	} {
		out.Reset()
		errOut.Reset()
		rpcInput = strings.NewReader("")
		if c := Execute(context.Background(), args, &out, &errOut, app.New(), func(string) string { return "" }, paths, func(context.Context, app.Service, TerminalOptions) error {
			return nil
		}); c != 2 {
			t.Fatalf("args %v: code=%d err=%q", args, c, errOut.String())
		}
	}
}
