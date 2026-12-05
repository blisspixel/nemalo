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
	if id.ReleaseURL != ReleasePage("0.1.0-alpha.32") {
		t.Fatal(id.ReleaseURL)
	}
}

func TestReleasePageStaysOnThisRepository(t *testing.T) {
	const index = Repository + "/releases"
	const tag = index + "/tag/v0.1.0-alpha.32"
	if ReleasePage("0.1.0-alpha.32") != tag || ReleasePage("v0.1.0-alpha.32") != tag {
		t.Fatal(ReleasePage("0.1.0-alpha.32"), ReleasePage("v0.1.0-alpha.32"))
	}
	for _, bad := range []string{"", "v", " ", "latest", "0.1", "0.1.0-", "0.1.0.", "0.1.0/evil", "0.1.0?x", "0.1.0#x", "0.1.0\nNext", "0.1.0\t", "../x", "vv0.1.0", "0.1.0-alpha."} {
		if got := ReleasePage(bad); got != index {
			t.Fatalf("%q -> %s", bad, got)
		}
	}
}
