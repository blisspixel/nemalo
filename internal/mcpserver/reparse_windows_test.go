//go:build windows

package mcpserver

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/testfs"
)

func TestWindowsReparseMCPScopeRejectsJunctionEscape(t *testing.T) {
	outside, asset := managedLibrary(t)
	inside := t.TempDir()
	junction := filepath.Join(inside, "escape-junction")
	testfs.Junction(t, junction, outside)

	session := connect(t, app.Service{Scanner: noScanner{t}}, Options{Scopes: []string{inside}, Version: "test"})
	for _, tc := range []struct {
		tool string
		args map[string]any
	}{
		{"content_read", map[string]any{"catalog": junction, "root": junction, "asset": asset}},
		{"content_search", map[string]any{"library": junction, "query": "hello"}},
	} {
		res, env := call(t, session, tc.tool, tc.args)
		if !res.IsError || env["error"] == nil || !strings.Contains(env["error"].(string), "not an accessible path") {
			t.Fatalf("%s via junction was not refused: res=%+v env=%+v", tc.tool, res, env)
		}
	}
}
