package nativecheck

import (
	"path/filepath"
	"strings"

	"github.com/blisspixel/nemalo/internal/present"
)

var plainTerminalCases = []string{
	"startup", "search", "provider-action", "provider", "order-action", "order",
	"holdings-action", "holdings-form", "holdings", "browse-action", "results", "second", "details", "details-return",
	"report-action", "report", "report-return", "fields", "format-action", "format",
	"manage", "missing-folder", "folder", "init-action", "review", "cancel",
	"jobs-action", "jobs", "import-action", "import-review", "import-cancel",
	"cleanup-action", "cleanup-review", "cleanup-cancel", "exit",
}

// plainAction checks the real cursor on the chosen row and the complete
// query before sending Enter. A review must clearly identify its effect.
func (d *terminalDriver) plainAction(id, key, name string) {
	d.key(id+"-action", "\x0f"+name, func(f terminalScreen) bool {
		lines := strings.Split(f.text, "\n")
		if f.cursorHidden || f.cursorX != 0 || f.cursorY < 0 || f.cursorY >= len(lines) {
			return false
		}
		row := lines[f.cursorY]
		return strings.Contains(f.text, "Find: "+name) && strings.HasPrefix(row, "> "+key+" ") &&
			strings.Contains(row, name) && (!strings.HasPrefix(name, "Review ") || strings.Contains(row, "  review"))
	})
}

func (d *terminalDriver) plain(empty string) {
	d.observe("startup", 0, containsScreen("Home: [Home]", "Local and offline", "Results | Selected 1 of 3 on this page"))
	// Change the search controls without entering a query or starting a request.
	d.send("\x0fGo to Discover: Search")
	d.key("search", "\r", containsScreen("Discover: [Search]", "> Query", "openlibrary", "Results | Not loaded"))
	d.plainAction("provider", "F2", "Change the search provider")
	d.key("provider", "\r", containsScreen("Search provider: Internet Archive", "F3 order: relevance", "Results | Not loaded"))
	d.plainAction("order", "F3", "Change the result order")
	d.key("order", "\r", containsScreen("F3 order: downloads", "Press Enter to search", "Results | Not loaded"))

	d.plainAction("holdings", "Alt+6", "Go to Library: Holdings")
	d.key("holdings-form", "\r", containsScreen("Library: [Holdings]", "> Catalog", "Results | Not loaded"))
	d.send(d.suite.path("mouse-library"))
	loaded := d.key("holdings", "\r", containsScreen("Selected 1 of 50 on this page", "55 matches, offset 0", ">  1  Pointer 01"))
	d.plainAction("browse", "F6", "Browse the results")
	d.key("results", "\r", containsScreen("> Results | Selected 1 of 50", ">  1  Pointer 01"))
	second := func(f terminalScreen) bool {
		return f.cursorHidden && containsScreen("> Results | Selected 2 of 50", ">  2  Pointer 02", "| Pointer 02")(f)
	}
	d.key("second", "\x1b[B", second)
	d.key("details", "\r", containsScreen("> Item details", "Pointer 02", "Review: unscanned"))
	d.key("details-return", "\x1b", second)
	const report = "Show or hide the full report"
	d.plainAction("report", "F5", report)
	d.key("report", "\r", containsScreen("> Full evidence report", "Matching holdings: 55, from offset 0", "Pointer 01"))
	d.key("report-return", "\x0f"+report+"\r", second)
	d.send("\x0fReturn to the fields")
	d.key("fields", "\r", func(f terminalScreen) bool {
		return !f.cursorHidden && f.cursorY == loaded.cursorY && f.cursorX == loaded.cursorX &&
			containsScreen("> Catalog", "Results | Selected 2 of 50", ">  2  Pointer 02")(f)
	})
	d.plainAction("format", "F4", "Change the format filter")
	d.key("format", "\r", containsScreen("filename format pdf", "Format filter changed", "Results | Not loaded"))
	d.plainReviews(empty)
	d.send("\x03")
}

// A review path may wrap at a space or inside a component. Match every
// visible character, including the spaces within each line.
func plainReviewPath(f terminalScreen, label, path string) bool {
	prefix := label + ":"
	_, rest, ok := strings.Cut(f.text, "\n"+prefix)
	if !ok {
		return false
	}
	want := " " + present.Exact(path)
	for line := range strings.SplitSeq(rest, "\n") {
		want, ok = strings.CutPrefix(want, line)
		if !ok || want == "" {
			return ok
		}
		want = strings.TrimPrefix(want, " ")
	}
	return false
}

// ConPTY can acknowledge input before the form processes it. Wait for the
// focused field at its start, then for the path before issuing Ctrl+O.
// Long paths scroll horizontally, so check the visible final component here.
// The job identity and full review paths are checked separately below.
func (d *terminalDriver) plainPath(id, control, label, path string) {
	for i, input := range []string{control, path} {
		if !d.suite.guard() {
			return
		}
		before, err := d.session.send(input)
		if err != nil {
			d.save(id, d.session.screen(), err)
			return
		}
		suffix := ""
		if i == 1 {
			suffix = filepath.Base(path)
		}
		frame, err := d.session.waitScreen(before, func(f terminalScreen) bool {
			return plainFieldReady(f, label, suffix)
		})
		if err != nil {
			d.save(id, frame, err)
			return
		}
	}
}

func plainFieldReady(f terminalScreen, label, suffix string) bool {
	lines := strings.Split(f.text, "\n")
	if f.cursorHidden || f.cursorY < 0 || f.cursorY >= len(lines) {
		return false
	}
	row := lines[f.cursorY]
	if !strings.HasPrefix(row, "> "+label+" ") {
		return false
	}
	const fieldStart = 13 // marker, space and the plain form's 11-cell label
	if suffix == "" {
		return f.cursorX == fieldStart
	}
	return f.cursorX > fieldStart && strings.HasSuffix(row, string(filepath.Separator)+suffix)
}

func (d *terminalDriver) plainReviews(empty string) {
	d.send("\x0fGo to Manage: Status")
	d.key("manage", "\r", containsScreen("Manage: [Status]", "> Folder", "Establish a library identity."))
	const initAction = "Review library initialization"
	d.send("\x0f" + initAction)
	d.key("missing-folder", "\r", containsScreen("Enter an existing library folder first."))
	folder := d.key("folder", empty, containsScreen("plain-empty"))
	d.plainAction("init", "F7", initAction)
	d.key("review", "\r", func(f terminalScreen) bool {
		return f.cursorHidden && containsScreen("Initialize library control state", "Enter initializes this exact root.", "Escape returns without writing.", "Enter initialize  Esc back")(f) &&
			plainReviewPath(f, "Explicit root", empty)
	})
	// Ctrl+O must not open a palette during the pending write. Escape alone
	// must return to the original form. The suite also snapshots this folder.
	d.send("\x0f")
	d.key("cancel", "\x1b", func(f terminalScreen) bool {
		return !f.cursorHidden && f.cursorX == folder.cursorX && f.cursorY == folder.cursorY && f.text == folder.text
	})

	lib, source := d.suite.path("library"), d.suite.path("source")
	d.plainPath("jobs-action", "\x15", "Folder", lib)
	d.plainAction("jobs", "F10", "Show recorded jobs")
	d.key("jobs", "\r", containsScreen("Job observation: observed", "Recorded job observation", "Library identity: library:"))
	d.plainPath("import-action", "\x0e", "Source", source)
	d.plainAction("import", "F8", "Review an import")
	d.key("import-review", "\r", func(f terminalScreen) bool {
		return f.cursorHidden && containsScreen("Review import.", "Enter imports this exact source.", "Enter import  Esc back")(f) &&
			plainReviewPath(f, "Library", lib) && plainReviewPath(f, "Source", source)
	})
	d.key("import-cancel", "\x1b", containsScreen("> Source", "Job observation: observed"))
	d.plainAction("cleanup", "F9", "Review a cleanup")
	d.key("cleanup-review", "\r", func(f terminalScreen) bool {
		return f.cursorHidden && containsScreen("Review cleanup.", "Escape returns without moving.", "Move: 1 (", "Keep: 0", "Plan digest:", "Enter move to holding  Esc back")(f) &&
			plainReviewPath(f, "Library", lib) && plainReviewPath(f, "Folder", source)
	})
	d.key("cleanup-cancel", "\x1b", func(f terminalScreen) bool {
		return !f.cursorHidden && containsScreen("Manage: [Status]", "> Source", "Establish a library identity.", "Results | Not loaded")(f)
	})
}
