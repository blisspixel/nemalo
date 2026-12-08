// Package buildinfo reports the release and source commit of this executable.
// It reads the Go build settings only. It does not use the network.
package buildinfo

import (
	"runtime"
	"runtime/debug"
	"strings"
	"time"
)

// Repository is the public source and release host.
const Repository = "https://github.com/blisspixel/nemalo"

// Identity is the release this process was built from.
type Identity struct {
	Version    string `json:"version"`
	Commit     string `json:"commit,omitempty"`
	Modified   bool   `json:"modified,omitempty"`
	CommitTime string `json:"commit_time,omitempty"`
	Go         string `json:"go"`
	Platform   string `json:"platform"`
	ReleaseURL string `json:"release_url"`
}

// ReleasePage is the GitHub page for one release tag, or the releases index
// when version is empty or not a release tag. It does not use the network.
func ReleasePage(version string) string {
	version = strings.TrimPrefix(version, "v")
	if !releaseTag(version) {
		return Repository + "/releases"
	}
	return Repository + "/releases/tag/v" + version
}

func releaseTag(version string) bool {
	if version == "" {
		return false
	}
	core, pre, hasPre := strings.Cut(version, "-")
	parts := strings.Split(core, ".")
	if len(parts) != 3 {
		return false
	}
	for _, p := range parts {
		if p == "" || (len(p) > 1 && p[0] == '0') {
			return false
		}
		for i := 0; i < len(p); i++ {
			if p[i] < '0' || p[i] > '9' {
				return false
			}
		}
	}
	if !hasPre {
		return true
	}
	return prerelease(pre)
}

func prerelease(s string) bool {
	if s == "" {
		return false
	}
	for _, id := range strings.Split(s, ".") {
		if id == "" {
			return false
		}
		allDigits := true
		for i := 0; i < len(id); i++ {
			c := id[i]
			switch {
			case c >= '0' && c <= '9':
			case (c >= 'A' && c <= 'Z') || (c >= 'a' && c <= 'z') || c == '-':
				allDigits = false
			default:
				return false
			}
		}
		if allDigits && len(id) > 1 && id[0] == '0' {
			return false
		}
	}
	return true
}

// Current reads the version passed by the caller and the build settings
// recorded by the Go toolchain. A missing or unparseable commit time is omitted.
func Current(version string) Identity {
	id := Identity{Version: version, ReleaseURL: ReleasePage(version), Go: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return id
	}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			id.Commit = setting.Value
		case "vcs.modified":
			id.Modified = setting.Value == "true"
		case "vcs.time":
			if parsed, err := time.Parse(time.RFC3339, setting.Value); err == nil {
				id.CommitTime = parsed.UTC().Format(time.RFC3339)
			}
		}
	}
	return id
}

// Line is the text form: nemalo VERSION, and the commit when one was recorded.
func (id Identity) Line() string {
	line := "nemalo " + id.Version
	if len(id.Commit) >= 12 {
		line += " (" + id.Commit[:12]
		if id.Modified {
			line += ", modified"
		}
		line += ")"
	}
	return line
}
