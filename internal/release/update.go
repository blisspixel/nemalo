package release

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"runtime"
	"time"

	"github.com/blisspixel/nemalo/internal/buildinfo"
)

// UsageError is a rejected update invocation. The command exits 2.
type UsageError struct{ Message string }

func (e UsageError) Error() string { return e.Message }

// Request is one update, currency check, or rollback. Version, Check, and
// Rollback are mutually exclusive. Current is this process's release. When
// TrustBundle is set, an install fetches and verifies the detached FIPS 204
// ML-DSA owner signature before replacing the executable.
type Request struct {
	Current     string
	Running     string
	Modified    bool
	Target      string
	Version     string
	Check       bool
	Rollback    bool
	TrustBundle *TrustBundle
}

// Report is the result of an update. Changed is true only after a file rename.
// The process that performed the rename keeps running the build it started as.
type Report struct {
	Action            string `json:"action"`
	Current           string `json:"current"`
	Running           string `json:"running,omitempty"`
	Published         string `json:"published,omitempty"`
	Newer             bool   `json:"newer"`
	Changed           bool   `json:"changed"`
	Modified          bool   `json:"modified,omitempty"`
	Path              string `json:"path,omitempty"`
	Previous          string `json:"previous,omitempty"`
	Archive           string `json:"archive,omitempty"`
	ArchiveSHA256     string `json:"archive_sha256,omitempty"`
	BinarySHA256      string `json:"binary_sha256,omitempty"`
	ReleaseURL        string `json:"release_url,omitempty"`
	Warning           string `json:"warning,omitempty"`
	OwnerVerification string `json:"owner_verification,omitempty"`
	OwnerAlgorithm    string `json:"owner_algorithm,omitempty"`
	OwnerKeyID        string `json:"owner_key_id,omitempty"`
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
	if req.TrustBundle != nil && (req.Check || req.Rollback) {
		return Report{}, UsageError{"--trust-bundle cannot be combined with --check or --rollback"}
	}
	if req.TrustBundle != nil {
		if err := validateTrustBundle(*req.TrustBundle); err != nil {
			return Report{}, err
		}
		if req.TrustBundle.Repo != s.Repo {
			return Report{}, fmt.Errorf("%w: repository mismatch", ErrPQPayloadMismatch)
		}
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
		return s.install(ctx, report, Bare(req.Version), req.TrustBundle, now)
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
	return s.install(ctx, report, published, req.TrustBundle, now)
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

func (s *Source) install(ctx context.Context, report Report, version string, trustBundle *TrustBundle, now time.Time) (Report, error) {
	if trustBundle != nil {
		if err := validateTrustBundle(*trustBundle); err != nil {
			return report, err
		}
		if trustBundle.Repo != s.Repo {
			return report, fmt.Errorf("%w: repository mismatch", ErrPQPayloadMismatch)
		}
		if trustBundle.MinVersion != "" {
			if cmp, err := Compare(Bare(version), trustBundle.MinVersion); err != nil || cmp < 0 {
				return report, fmt.Errorf("%w: target %s < floor %s", ErrPQVersionDowngrade, Bare(version), Bare(trustBundle.MinVersion))
			}
		}
	}
	order, err := Compare(version, report.Current)
	if err != nil {
		return report, err
	}
	name, sum, binary, err := s.fetch(ctx, version, runtime.GOOS, runtime.GOARCH)
	if err != nil {
		return report, err
	}
	digest := sha256.Sum256(binary)
	binaryHex := hex.EncodeToString(digest[:])
	if trustBundle != nil {
		sig, sigErr := s.fetchSignature(ctx, version, name)
		if sigErr != nil {
			return report, sigErr
		}
		verifiedKey, verifyErr := VerifyOwnerSignature(*trustBundle, sig, SignedRelease{
			Schema:        PQSignatureSchema,
			Repo:          s.Repo,
			Version:       Bare(version),
			GoOS:          runtime.GOOS,
			GoArch:        runtime.GOARCH,
			Archive:       name,
			ArchiveSHA256: sum,
			BinarySHA256:  binaryHex,
		}, now)
		if verifyErr != nil {
			return report, verifyErr
		}
		report.OwnerVerification = "verified_mldsa"
		report.OwnerAlgorithm = verifiedKey.Algorithm
		report.OwnerKeyID = verifiedKey.KeyID
	}
	previous, warning, err := installWithWarning(report.Path, binary)
	if err != nil {
		return report, err
	}
	report.Action = "installed"
	report.Published = version
	report.Newer = order > 0
	report.Changed = true
	report.Previous = previous
	report.Warning = warning
	report.Archive = name
	report.ArchiveSHA256 = sum
	report.BinarySHA256 = binaryHex
	return withPage(report), nil
}
