package buildinfo

import (
	"strings"
	"testing"
)

func TestCurrentNamesTheReleaseGoAndPlatform(t *testing.T) {
	id := Current("0.1.0-alpha.32")
	if id.Version != "0.1.0-alpha.32" || !strings.HasPrefix(id.Go, "go") || !strings.Contains(id.Platform, "/") {
		t.Fatal(id)
	}
	if !strings.HasPrefix(id.Line(), "nemalo 0.1.0-alpha.32") {
		t.Fatal(id.Line())
	}
	if id.CommitTime != "" && !strings.Contains(id.CommitTime, "T") {
		t.Fatal(id.CommitTime)
	}
}
