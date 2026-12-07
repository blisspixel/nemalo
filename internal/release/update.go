package release

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"runtime"
	"time"

	"github.com/blisspixel/nemalo/internal/buildinfo"
)

// UsageError is a rejected update invocation. The command exits 2.
type UsageError struct{ Message string }

func (e UsageError) Error() string { return e.Message }

// Request is one update, currency check, or rollback. Version, Check, and
// Rollback are mutually exclusive. Current is this process's release.
type Request struct {
	Current  string
	Running  string
	Modified bool
	Target   string
	Version  string
	Check    bool
	Rollback bool
}

// Report is the result of an update. Changed is true only after a file rename.
// The process that performed the rename keeps running the build it started as.
type Report struct {
	Action        string `json:"action"`
	Current       string `json:"current"`
	Running       string `json:"running,omitempty"`
	Published     string `json:"published,omitempty"`
	Newer         bool   `json:"newer"`
	Changed       bool   `json:"changed"`
	Modified      bool   `json:"modified,omitempty"`
	Path          string `json:"path,omitempty"`
	Previous      string `json:"previous,omitempty"`
	Archive       string `json:"archive,omitempty"`
	ArchiveSHA256 string `json:"archive_sha256,omitempty"`
	BinarySHA256  string `json:"binary_sha256,omitempty"`
	ReleaseURL    string `json:"release_url,omitempty"`
	Warning       string `json:"warning,omitempty"`
}

// Run checks or installs one published release, or restores the retained copy.
// It does not execute downloaded bytes.
func (s *Source) Run(ctx context.Context, req Request, now time.Time) (Report, error) {
	report := Report{Current: Bare(req.Current), Running: req.Running, Modified: req.Modified, Path: req.Target}
	modes := 0
	if req.Check {
		modes++
	}
	if req.Rollback {
		modes++
	}
	if req.Version != "" {
		modes++
	}
	if modes > 1 {
		return Report{}, UsageError{"update accepts only one of --check, --rollback, and --version"}
	}
	if req.Rollback {
		previous, warning, err := Rollback(req.Target)
		if err != nil {
			return report, err
		}
		report.Action = "rolled_back"
		report.Changed = true
		report.Previous = previous
		report.Warning = warning
		return withPage(report), nil
	}
	if !Valid(req.Current) {
		return Report{}, errors.New("invalid release version")
	}
	if req.Version != "" {
		if !Valid(req.Version) {
			return Report{}, UsageError{"invalid release version"}
		}
		return s.install(ctx, report, Bare(req.Version))
	}
	published, err := s.newest(ctx, now)
	if err != nil {
		return report, err
	}
	report.Published = published
	order, err := Compare(published, req.Current)
	if err != nil {
		return report, err
	}
	report.Newer = order > 0
	if req.Check || order <= 0 {
		report.Action = "check"
		if !req.Check {
			report.Action = "current"
		}
		return withPage(report), nil
	}
	return s.install(ctx, report, published)
}

func withPage(report Report) Report {
	version := report.Published
	if report.Action == "rolled_back" {
		version = ""
	} else if version == "" {
		version = report.Current
	}
	report.ReleaseURL = buildinfo.ReleasePage(version)
	return report
}

func (s *Source) install(ctx context.Context, report Report, version string) (Report, error) {
	order, err := Compare(version, report.Current)
	if err != nil {
		return report, err
	}
	name, sum, binary, err := s.fetch(ctx, version, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return report, err
	}
	digest := sha256.Sum256(binary)
	previous, err := Install(report.Path, binary)
	if err != nil {
		return report, err
	}
	report.Action = "installed"
	report.Published = version
	report.Newer = order > 0
	report.Changed = true
	report.Previous = previous
	report.Archive = name
	report.ArchiveSHA256 = sum
	report.BinarySHA256 = hex.EncodeToString(digest[:])
	return withPage(report), nil
}
