package cli

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/blisspixel/nemalo/internal/buildinfo"
	"github.com/blisspixel/nemalo/internal/release"
)

// executablePath is this process. Tests replace it so an update does not
// replace the test binary.
var executablePath = os.Executable

// newUpdateSource is the published release client. Tests replace it.
var newUpdateSource = func(token string) *release.Source {
	return release.GitHub("nemalo", token)
}

func runUpdate(ctx context.Context, env func(string) string, write func(any, error, int) int, check, rollback bool, version, trustBundlePath string, narg int) int {
	modes := 0
	if check {
		modes++
	}
	if rollback {
		modes++
	}
	if version != "" {
		modes++
	}
	if modes > 1 {
		return write(nil, release.UsageError{Message: "update accepts only one of --check, --rollback, and --version"}, 2)
	}
	if narg != 0 {
		return write(nil, errors.New("update takes no arguments"), 2)
	}
	if trustBundlePath != "" && (check || rollback) {
		return write(nil, release.UsageError{Message: "--trust-bundle cannot be combined with --check or --rollback"}, 2)
	}
	if version != "" && !release.Valid(version) {
		return write(nil, release.UsageError{Message: "invalid release version"}, 2)
	}
	var trustBundle *release.TrustBundle
	if trustBundlePath != "" {
		loaded, err := release.LoadTrustBundleFile(trustBundlePath)
		if err != nil {
			return write(nil, err, 1)
		}
		trustBundle = &loaded
	}
	target, err := executablePath()
	if err != nil {
		return write(nil, err, 1)
	}
	// A PATH symlink keeps pointing at its target. The file that changes is
	// that target, which must be a regular file.
	resolved, err := filepath.EvalSymlinks(target)
	if err != nil {
		return write(nil, err, 1)
	}
	id := buildinfo.Current(Version)
	token := ""
	if env != nil {
		token = env("GITHUB_TOKEN")
	}
	report, err := newUpdateSource(token).Run(ctx, release.Request{
		Current:     Version,
		Running:     id.Line(),
		Modified:    id.Modified,
		Target:      resolved,
		Version:     version,
		Check:       check,
		Rollback:    rollback,
		TrustBundle: trustBundle,
	}, time.Now())
	var usage release.UsageError
	if errors.As(err, &usage) {
		return write(nil, err, 2)
	}
	if err != nil {
		return write(report, err, 1)
	}
	return write(report, nil, 0)
}
