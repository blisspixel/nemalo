package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/present"
	"github.com/blisspixel/nemalo/internal/rpc"
)

// rpcInput is the stdio JSON-RPC input stream; tests replace it.
var rpcInput io.Reader = os.Stdin

func cmdRPC(rc *runCtx) int {
	fail := func(err error, code int) int {
		_, _ = fmt.Fprintf(rc.errOut, "nemalo: %s\n", present.Error(err))
		return code
	}
	if rc.flags.NArg() != 0 || rc.v.transport != "stdio" || rc.v.jsonMode {
		return fail(errors.New("use rpc --transport stdio [--allow-network | --no-network]"), 2)
	}
	if rc.v.noNetwork && rc.v.allowNetwork {
		return fail(errors.New("use either --allow-network or --no-network"), 2)
	}
	network := rc.cfg.Network == nil || *rc.cfg.Network
	if rc.v.noNetwork {
		network = false
	} else if rc.v.allowNetwork {
		network = true
	}
	svc := rc.service
	if svc.DerivationCache == nil {
		svc.DerivationCache = content.NewDerivationCache(content.DefaultDerivationCacheBytes)
	}
	server := rpc.New(rpc.Options{
		Service:        svc,
		Paths:          rc.cfgPaths,
		Config:         rc.cfg,
		ConfigFault:    rc.configFault,
		Version:        Version,
		NetworkEnabled: network,
		Lookup:         app.Lookup,
	})
	if err := server.Serve(rc.ctx, rpcInput, rc.out); err != nil && !errors.Is(err, io.EOF) && rc.ctx.Err() == nil {
		return fail(err, 1)
	}
	return 0
}
