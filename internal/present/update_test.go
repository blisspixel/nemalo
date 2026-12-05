package present

import (
	"strings"
	"testing"

	"github.com/blisspixel/nemalo/internal/buildinfo"
	"github.com/blisspixel/nemalo/internal/release"
)

func TestUpdateTextStatesWhatChanged(t *testing.T) {
	check := Update(release.Report{Action: "check", Current: "0.1.0-alpha.31", Running: "nemalo 0.1.0-alpha.31", Published: "0.1.0-alpha.32", Newer: true})
	if !strings.Contains(check, "A newer release is published: 0.1.0-alpha.32.\n") || !strings.Contains(check, "Nothing was downloaded. Run nemalo update to install it.\n") || !strings.Contains(check, "Release page: "+buildinfo.ReleasePage("0.1.0-alpha.32")+"\n") {
		t.Fatal(check)
	}
	same := Update(release.Report{Action: "current", Current: "0.1.0-alpha.32", Published: "0.1.0-alpha.32"})
	if !strings.Contains(same, "This release 0.1.0-alpha.32 is the newest published release.\nNothing was changed.\n") {
		t.Fatal(same)
	}
	dirty := Update(release.Report{Action: "check", Current: "0.1.0-alpha.32", Published: "0.1.0-alpha.32", Modified: true})
	if !strings.Contains(dirty, "uncommitted changes") || !strings.Contains(dirty, "Pass --version 0.1.0-alpha.32") || !strings.Contains(dirty, "Nothing was downloaded.") {
		t.Fatal(dirty)
	}
	ahead := Update(release.Report{Action: "current", Current: "0.1.0-alpha.32", Published: "0.1.0-alpha.31"})
	if !strings.Contains(ahead, "newer than published release 0.1.0-alpha.31") || !strings.Contains(ahead, "Nothing was changed.") || !strings.Contains(ahead, "Pass --version 0.1.0-alpha.31 to install that published release.") {
		t.Fatal(ahead)
	}
	installed := Update(release.Report{Action: "installed", Published: "0.1.0-alpha.32", Running: "nemalo 0.1.0-alpha.31", Previous: "/tmp/evil\nNext: owned", Archive: "nemalo_0.1.0-alpha.32_linux_amd64.tar.gz", ArchiveSHA256: "abc", BinarySHA256: "def", ReleaseURL: "https://github.com/blisspixel/nemalo/releases\nNext: owned", Changed: true})
	if !strings.Contains(installed, "Installed 0.1.0-alpha.32.\n") || !strings.Contains(installed, "still nemalo 0.1.0-alpha.31") || strings.Contains(installed, "\nNext") || !strings.Contains(installed, "Archive SHA-256: abc\n") || !strings.Contains(installed, "Release page: ") {
		t.Fatal(installed)
	}
	back := Update(release.Report{Action: "rolled_back", Running: "nemalo 0.1.0-alpha.32", Previous: "/opt/nemalo.previous", Changed: true})
	if !strings.Contains(back, "Restored the previous executable.\n") || !strings.Contains(back, "was not executed") || strings.Contains(back, "Installed") || !strings.Contains(back, "Release page: "+buildinfo.ReleasePage("")+"\n") || strings.Contains(back, "/releases/tag/") {
		t.Fatal(back)
	}
}
