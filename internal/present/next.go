package present

import (
	"runtime"
	"strings"
	"unicode"

	"github.com/blisspixel/nemalo/internal/acquisition"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/textsafe"
)

// Next steps name the command that continues the first-book path: evaluate,
// acquire, import, then read. They are suggestions printed for the person to
// run; nothing is fetched or written until they do.

// ShellArg quotes s for pasting into a POSIX shell, or PowerShell on Windows,
// so no character in it is interpreted. ok is false when s holds a control or
// format character (or on Windows, Unicode single-quote delimiters that
// PowerShell parses as string boundaries).
func ShellArg(s string) (string, bool) {
	if s == "" || textsafe.Visible(s) != s {
		return "", false
	}
	safe := true
	for _, r := range s {
		if !unicode.IsPrint(r) || r == '\n' || r == '\r' || r == '\t' {
			return "", false
		}
		if runtime.GOOS == "windows" && (r == '\u2018' || r == '\u2019' || r == '\u201a' || r == '\u201b') {
			return "", false
		}
		if safe {
			isSafeChar := (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') || (r >= '0' && r <= '9')
			if runtime.GOOS == "windows" {
				isSafeChar = isSafeChar || strings.ContainsRune("/._-:+=", r) || r == '\\'
			} else {
				isSafeChar = isSafeChar || strings.ContainsRune("/._-:+@%=,", r)
			}
			if !isSafeChar {
				safe = false
			}
		}
	}
	switch {
	case safe:
		return s, true
	case runtime.GOOS == "windows":
		return "'" + strings.ReplaceAll(s, "'", "''") + "'", true
	default:
		return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'", true
	}
}

// command joins words, quoting each argument. It is "" when an argument
// cannot be shown for copying.
func command(words ...string) string {
	out := make([]string, len(words))
	for i, w := range words {
		if isPlaceholder(w) {
			out[i] = w
			continue
		}
		quoted, ok := ShellArg(w)
		if !ok {
			return ""
		}
		out[i] = quoted
	}
	return strings.Join(out, " ")
}

// isPlaceholder reports an uppercase word the person replaces, such as
// LIBRARY or NEW_DIRECTORY.
func isPlaceholder(w string) bool {
	return w != "" && strings.Trim(w, "ABCDEFGHIJKLMNOPQRSTUVWXYZ_") == ""
}

// NextAfterEvaluation names the acquire command for the first eligible EPUB,
// PDF, M4B, or M4A, or the first acquirable multi-track recording, as acquire
// would accept it from this metadata. A single loose MP3 is not suggested as
// a book path. A local Gutenberg catalog row lists no files, so it names the
// record request. An OpenAlex work names the evaluation of its first open
// location that states a pmc: or arxiv: identifier. It is "" when no file or
// recording is eligible.
func NextAfterEvaluation(e discovery.Evaluation, eligible []acquisition.Alternative) string {
	if e.Source == "gutenberg" && e.Access == "local_catalog" && len(e.Files) == 0 {
		if c := command("nemalo", "evaluate", e.ID, "--files"); c != "" {
			return "Next: " + c + "\n"
		}
		return ""
	}
	if oa := e.OpenAccess; oa != nil {
		for _, l := range oa.Locations {
			if c := command("nemalo", "evaluate", l.Identifier); l.Open && l.Identifier != "" && c != "" {
				return "Next: " + c + "\n"
			}
		}
		if len(eligible) == 0 {
			for _, l := range oa.Locations {
				if l.Open && l.PDFURL != "" {
					if safeURL := Line(l.PDFURL); safeURL != "" {
						return "Open-access PDF URL (outside fixed acquisition hosts or license unverified): " + safeURL + "\nIf downloaded manually, inspect and import with: nemalo library import LIBRARY FILE --apply\n"
					}
				}
			}
			return ""
		}
	}
	for _, want := range []string{"epub", "pdf", "m4b", "m4a"} {
		for _, a := range eligible {
			if a.Format != want {
				continue
			}
			if c := command("nemalo", "acquire", e.ID, "--file", a.File, "--output", "NEW_DIRECTORY"); c != "" {
				return "Next: " + c + "\n"
			}
		}
	}
	for _, rec := range e.Recordings {
		if !rec.Acquirable || rec.Format == "" {
			continue
		}
		if c := command("nemalo", "acquire", e.ID, "--recording", rec.Format, "--output", "NEW_DIRECTORY"); c != "" {
			return "Next: " + c + "\n"
		}
	}
	return ""
}

// NextAfterAcquisition names the import of a complete, undetected download.
// libraryRoot is the configured library, or "" for a placeholder.
func NextAfterAcquisition(r acquisition.Result, libraryRoot string) string {
	if !r.Complete || strings.HasPrefix(r.Status, "detected_") || r.Output == "" {
		return ""
	}
	if libraryRoot == "" {
		libraryRoot = "LIBRARY"
	}
	c := command("nemalo", "library", "import", libraryRoot, r.Output, "--apply")
	if c == "" {
		return ""
	}
	next := "Next: " + c + "\n"
	if libraryRoot == "LIBRARY" {
		next += "If you have no library yet, create an empty folder and run: nemalo library init LIBRARY\n"
	}
	return next
}

// NextMissingLibrary names the commands that create the folder and initialize it.
func NextMissingLibrary(directory string) string {
	dir, ok := ShellArg(directory)
	init := command("nemalo", "library", "init", directory)
	if !ok || init == "" {
		return ""
	}
	if runtime.GOOS == "windows" {
		// PowerShell 5 has no &&. New-Item -Force creates missing parents.
		return "Next: New-Item -ItemType Directory -Force -Path " + dir + "; " + init + "\n"
	}
	return "Next: mkdir -p " + dir + " && " + init + "\n"
}

// NextLibraryInit names library init for a folder that already exists.
func NextLibraryInit(directory string) string {
	if c := command("nemalo", "library", "init", directory); c != "" {
		return "Next: " + c + "\n"
	}
	return ""
}

// NextPlainFolder names import of one file and ingest of a folder that is
// not an intake packet. file is empty when the folder does not hold exactly
// one importable file.
func NextPlainFolder(libraryDir, folder, file string) string {
	var b strings.Builder
	if file != "" {
		if c := command("nemalo", "library", "import", libraryDir, file); c != "" {
			b.WriteString("Next: " + c + "\n")
		}
	}
	if c := command("nemalo", "library", "ingest", libraryDir, folder); c != "" {
		b.WriteString("Next: " + c + "\n")
	}
	return b.String()
}

// ContentReadCommand names the offline text read used when there is no terminal.
func ContentReadCommand(catalog, root, asset string) string {
	return command("nemalo", "content", "read", catalog, "--root", root, "--asset", asset)
}

// NextAfterImport names the reader for a held EPUB or PDF, or the apply step
// after a preview. terminal chooses nemalo read; a pipe or script gets
// content read, which returns the same text without a terminal.
func NextAfterImport(r library.ImportResult, terminal bool) string {
	held := r.AssetID != "" && (r.Applied || r.AlreadyHeld)
	switch {
	case !r.Applied && !r.AlreadyHeld && r.AssetID != "":
		// The apply repeats the preview's scan choice and names its plan, so
		// it writes only what this preview showed.
		words := []string{"nemalo", "library", "import", r.Library, r.Source, "--apply"}
		if r.ScanRequested {
			words = append(words, "--scan")
		}
		if r.Plan != "" {
			words = append(words, "--plan", r.Plan)
		}
		if c := command(words...); c != "" {
			return "Next: " + c + "\n"
		}
	case held && (r.Format == "epub" || r.Format == "pdf"):
		var c string
		if terminal {
			c = command("nemalo", "read", r.Library, "--root", r.Library, "--asset", r.AssetID)
		} else {
			c = ContentReadCommand(r.Library, r.Library, r.AssetID)
		}
		if c != "" {
			return "Next: " + c + "\n"
		}
	case held:
		if c := command("nemalo", "library", "open", r.Library, "--asset", r.AssetID); c != "" {
			return "Next: " + c + "\n"
		}
	}
	return ""
}
