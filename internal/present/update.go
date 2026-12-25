package present

import (
	"fmt"
	"strings"

	"github.com/blisspixel/nemalo/internal/buildinfo"
	"github.com/blisspixel/nemalo/internal/release"
)

// Update reports a release check, install, or rollback. It does not claim a
// restored file's release, because that file was not executed.
func Update(r release.Report) string {
	var b strings.Builder
	switch r.Action {
	case "installed":
		fmt.Fprintf(&b, "Installed %s.\n", Line(r.Published))
		if r.Running != "" {
			fmt.Fprintf(&b, "This process is still %s until you start it again.\n", Line(r.Running))
		}
	case "rolled_back":
		b.WriteString("Restored the previous executable.\n")
		if r.Running != "" {
			fmt.Fprintf(&b, "This process is still %s until you start it again.\n", Line(r.Running))
		}
		b.WriteString("The restored file was not executed, so its release is not reported.\n")
	case "check", "current":
		writeCurrency(&b, r)
	default:
		if r.Current != "" {
			fmt.Fprintf(&b, "Release %s.\n", Line(r.Current))
		}
	}
	field(&b, "Previous", Exact(r.Previous))
	field(&b, "Warning", Line(r.Warning))
	field(&b, "Archive", Line(r.Archive))
	field(&b, "Archive SHA-256", Line(r.ArchiveSHA256))
	field(&b, "Binary SHA-256", Line(r.BinarySHA256))
	if r.OwnerVerification != "" {
		owner := words(r.OwnerVerification)
		if r.OwnerAlgorithm != "" || r.OwnerKeyID != "" {
			owner += fmt.Sprintf(" (%s, key %s)", Line(r.OwnerAlgorithm), Line(r.OwnerKeyID))
		}
		field(&b, "Owner verification", owner)
	}
	field(&b, "Release page", Line(releasePage(r)))
	return b.String()
}

func releasePage(r release.Report) string {
	if r.ReleaseURL != "" {
		return r.ReleaseURL
	}
	version := r.Published
	if r.Action == "rolled_back" {
		version = ""
	} else if version == "" {
		version = r.Current
	}
	return buildinfo.ReleasePage(version)
}

func writeCurrency(b *strings.Builder, r release.Report) {
	done := "Nothing was changed."
	if r.Action == "check" {
		done = "Nothing was downloaded."
	}
	switch {
	case r.Newer:
		fmt.Fprintf(b, "A newer release is published: %s.\n", Line(r.Published))
		fmt.Fprintf(b, "This process is %s.\n", Line(runningLine(r)))
		fmt.Fprintf(b, "%s Run nemalo update to install it.\n", done)
	case r.Modified && r.Published != "" && r.Published == r.Current:
		fmt.Fprintf(b, "This build has uncommitted changes and matches published release %s.\n", Line(r.Published))
		fmt.Fprintf(b, "%s Pass --version %s to replace this file.\n", done, Line(r.Published))
	case r.Published != "" && r.Published != r.Current:
		fmt.Fprintf(b, "This release %s is newer than published release %s.\n", Line(r.Current), Line(r.Published))
		fmt.Fprintf(b, "%s Pass --version %s to install that published release.\n", done, Line(r.Published))
	default:
		published := r.Published
		if published == "" {
			published = r.Current
		}
		fmt.Fprintf(b, "This release %s is the newest published release.\n", Line(published))
		fmt.Fprintf(b, "%s\n", done)
	}
}

func runningLine(r release.Report) string {
	if r.Running != "" {
		return r.Running
	}
	return "nemalo " + r.Current
}
