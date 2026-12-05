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
	dots := 0
	for i := 0; i < len(version); i++ {
		c := version[i]
		if c == '-' {
			return dots == 2 && i > 0 && version[i-1] != '.' && prerelease(version[i+1:])
		}
		if c == '.' {
			if i == 0 || version[i-1] == '.' {
				return false
			}
			dots++
			continue
		}
		if c < '0' || c > '9' {
			return false
		}
	}
	return dots == 2 && version[len(version)-1] != '.'
}

func prerelease(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		switch {
		case c >= '0' && c <= '9', c >= 'A' && c <= 'Z', c >= 'a' && c <= 'z', c == '.':
			if c == '.' && (i == 0 || s[i-1] == '.' || i == len(s)-1) {
				return false
			}
		default:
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
