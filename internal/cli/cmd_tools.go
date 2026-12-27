package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/buildinfo"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/inventory"
	"github.com/blisspixel/nemalo/internal/jobs"
	"github.com/blisspixel/nemalo/internal/mcpserver"
	"github.com/blisspixel/nemalo/internal/present"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func validateInventoryLimits(limits inventory.Limits) error {
	if limits.Entries < 1 || limits.Entries > 100000 || limits.Depth < 1 || limits.Depth > 256 || limits.FileBytes < 1 || limits.TotalBytes < 1 {
		return errors.New("inventory limits require entries 1-100000, depth 1-256, max-file-bytes >= 1, and max-total-bytes >= 1")
	}
	if limits.VerifyPAR2 && !limits.PAR2 {
		return errors.New("--verify-par2 requires --par2")
	}
	return nil
}

func cmdInspect(rc *runCtx) int {
	if rc.flags.NArg() != 1 {
		return rc.write(nil, errors.New("inspect requires exactly one directory"), 2)
	}
	if err := validateInventoryLimits(rc.v.limits); err != nil {
		return rc.write(nil, err, 2)
	}
	data, err := rc.service.Inspect(rc.ctx, rc.flags.Arg(0), rc.v.limits)
	if err != nil {
		return rc.write(data, err, 1)
	}
	return rc.write(data, nil, 0)
}

func cmdCheck(rc *runCtx) int {
	if rc.flags.NArg() != 1 {
		return rc.write(nil, errors.New("check requires exactly one file"), 2)
	}
	if err := rc.v.checkOptions.Validate(); err != nil {
		return rc.write(nil, err, 2)
	}
	data, err := rc.service.Check(rc.ctx, rc.flags.Arg(0), rc.v.checkOptions)
	if err != nil {
		return rc.guide(rc.write(data, err, 1), data.Antivirus.Status, rc.v.checkOptions.Scan)
	}
	return rc.guide(rc.write(data, nil, 0), data.Antivirus.Status, rc.v.checkOptions.Scan)
}

func cmdDoctor(rc *runCtx) int {
	if rc.flags.NArg() != 0 {
		return rc.write(nil, errors.New("doctor takes no arguments"), 2)
	}
	report := rc.service.Doctor(rc.cfgPaths, rc.cfg, app.Lookup)
	id := buildinfo.Current(Version)
	report.Release = &id
	report.ConfigFault = rc.configFault
	return rc.write(report, nil, 0)
}

func cmdVersion(rc *runCtx) int {
	if rc.flags.NArg() != 0 {
		return rc.write(nil, errors.New("version takes no arguments"), 2)
	}
	id := buildinfo.Current(Version)
	if rc.v.jsonMode {
		return rc.write(id, nil, 0)
	}
	if _, err := fmt.Fprintf(rc.out, "%s\nRelease page: %s\n", id.Line(), present.Line(id.ReleaseURL)); err != nil {
		return 1
	}
	return 0
}

func cmdUpdate(rc *runCtx) int {
	return runUpdate(rc.ctx, rc.env, rc.write, rc.v.updateCheck, rc.v.updateRollback, rc.v.updateVersion, rc.v.updateTrustBundle, rc.flags.NArg())
}

func cmdTUI(rc *runCtx) int {
	if rc.v.jsonMode || rc.flags.NArg() != 0 {
		return rc.write(nil, errors.New("tui takes no positional arguments and does not support --json"), 2)
	}
	if !stdinTerminal() {
		return rc.write(nil, errors.New("tui requires an interactive terminal"), 2)
	}
	d := rc.service.Doctor(rc.cfgPaths, rc.cfg, app.Lookup)
	svc := rc.service
	if svc.DerivationCache == nil {
		svc.DerivationCache = content.NewDerivationCache(content.DefaultDerivationCacheBytes)
	}
	if err := rc.terminal(rc.ctx, svc, TerminalOptions{
		Plain: rc.v.plain, Library: rc.cfg.Library, Doctor: &d, CoversOff: rc.cfg.Covers == "off", Theme: rc.cfg.Theme,
	}); err != nil {
		return rc.write(nil, err, 1)
	}
	return 0
}

func cmdJobsSnapshot(rc *runCtx) int {
	count := 0
	if rc.visited("limit") {
		count = rc.v.limit
		if count < 1 || count > 100 {
			return rc.write(nil, errors.New("--limit must be 1-100"), 2)
		}
	}
	lib, ok := rc.resolveSingleLibrary()
	if !ok {
		return rc.write(nil, errors.New("use jobs snapshot [LIBRARY] [--limit N]"), 2)
	}
	data, err := rc.service.JobSnapshot(rc.ctx, app.JobSnapshotRequest{
		Library: lib, JobsDirectory: rc.service.JobsDirectory, Limit: count,
	})
	code := 0
	if err != nil || data.Status != "observed" {
		code = 1
	}
	return rc.write(data, err, code)
}

func cmdJobsStore(rc *runCtx) int {
	if !(rc.action == "list" && rc.flags.NArg() == 0 || (rc.action == "get" || rc.action == "cancel") && rc.flags.NArg() == 1) {
		return rc.write(nil, errors.New("use jobs snapshot [LIBRARY], jobs list, jobs get ID, or jobs cancel ID"), 2)
	}
	jobsDir := rc.service.JobsDirectory
	if jobsDir == "" {
		jobsDir = filepath.Join(rc.cfgPaths.State, "jobs")
	}
	store, err := jobs.Open(jobsDir, 1, 0)
	if err != nil {
		return rc.write(nil, err, 1)
	}
	defer store.Close()
	if rc.action == "list" {
		list, err := store.List()
		if err != nil {
			return rc.write(list, err, 1)
		}
		return rc.write(list, nil, 0)
	}
	fn := store.Get
	if rc.action == "cancel" {
		fn = store.Cancel
	}
	job, err := fn(rc.flags.Arg(0))
	if err != nil {
		return rc.write(job, err, 1)
	}
	return rc.write(job, nil, 0)
}

func cmdMCPServe(rc *runCtx) int {
	fail := func(err error, code int) int {
		_, _ = fmt.Fprintf(rc.errOut, "nemalo: %s\n", present.Error(err))
		return code
	}
	if rc.flags.NArg() != 0 || rc.v.transport != "stdio" || rc.v.jsonMode {
		return fail(errors.New("use mcp serve --transport stdio --scope DIRECTORY"), 2)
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
	scopes := append([]string(nil), rc.v.scopes...)
	for _, configured := range []string{rc.cfg.Library, rc.cfg.Review} {
		if configured == "" {
			continue
		}
		if info, err := os.Stat(configured); err != nil || !info.IsDir() {
			_, _ = fmt.Fprintf(rc.errOut, "nemalo: configured folder %s is not an existing directory; not added to MCP scopes\n", present.Exact(configured))
			continue
		}
		scopes = append(scopes, configured)
	}
	if err := mcpserver.ValidateOptions(mcpserver.Options{Scopes: scopes, Network: network}); err != nil {
		return fail(err, 2)
	}
	var store *jobs.Store
	if rc.v.allowWrite {
		var err error
		if store, err = jobs.Open(filepath.Join(rc.cfgPaths.State, "jobs"), 2, 8); err != nil {
			return fail(err, 1)
		}
		defer store.Close()
	}
	svc := rc.service
	if svc.DerivationCache == nil {
		svc.DerivationCache = content.NewDerivationCache(content.DefaultDerivationCacheBytes)
	}
	server, err := mcpserver.New(svc, mcpserver.Options{
		Scopes: scopes, Network: network, Write: rc.v.allowWrite,
		Decode: rc.v.allowDecode, Jobs: store, Version: Version,
	})
	if err != nil {
		return fail(err, 2)
	}
	err = server.Run(rc.ctx, &mcp.IOTransport{Reader: io.NopCloser(mcpInput), Writer: nopWriteCloser{rc.out}})
	if store != nil {
		store.Close()
		if n := store.Running(); n > 0 {
			_, _ = fmt.Fprintf(rc.errOut, "nemalo: the connection closed; finishing %d job(s) before exiting\n", n)
		}
		_ = store.Wait(rc.ctx)
	}
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, mcp.ErrConnectionClosed) && rc.ctx.Err() == nil {
		return fail(err, 1)
	}
	return 0
}
