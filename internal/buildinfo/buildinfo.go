// Package buildinfo reports the release and source commit of this executable.
// It reads the Go build settings only. It does not use the network.
package buildinfo

import (
	"runtime"
	"runtime/debug"
	"time"
)

// Identity is the release this process was built from.
type Identity struct {
	Version    string `json:"version"`
	Commit     string `json:"commit,omitempty"`
	Modified   bool   `json:"modified,omitempty"`
	CommitTime string `json:"commit_time,omitempty"`
	Go         string `json:"go"`
	Platform   string `json:"platform"`
}

// Current reads the version passed by the caller and the build settings
// recorded by the Go toolchain. A missing or unparseable commit time is omitted.
func Current(version string) Identity {
	id := Identity{Version: version, Go: runtime.Version(), Platform: runtime.GOOS + "/" + runtime.GOARCH}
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
