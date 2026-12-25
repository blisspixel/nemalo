package cli

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"

	"github.com/blisspixel/nemalo/internal/present"
	"github.com/charmbracelet/x/term"
)

// overview is the one-screen help, grouped by the path a book takes.
const overview = `Nemalo VERSION
Knowledge is power.

Usage: nemalo <command> [options]

Find      search QUERY, evaluate ID, catalog fetch gutenberg
Acquire   acquire ID --file NAME --output NEW_DIRECTORY,
          collection diff, collection status, collection acquire
Check     inspect DIRECTORY, check FILE [--scan]
Keep      library init, import, ingest, list, audit, check, cleanup,
          restore, purge, rescan, open, export, recordings, related,
          narration, citation, evidence-check, compact, snapshot, status
Read      read [LIBRARY] --asset sha256:HASH,
          content units, navigation, pages, read, locate, search,
          source, resource, capabilities
          bookmark enable/disable/list/save/note/delete/export/import/resume
          reading-list add/status/open/remove; notes import/list/remove
Tools     tui, doctor, mcp serve, rpc, jobs, version, update

First book: catalog fetch gutenberg, search, evaluate --files, acquire,
library init, library import --apply, read. Each step prints the next.

nemalo help COMMAND [ACTION] shows a command's options and limits.
Library commands fall back to --library, NEMALO_LIBRARY, or config.json.
Exit codes: 0 success, 1 operation failed or incomplete, 2 invalid usage.
`

func handleHelp(args []string, out, errOut io.Writer) int {
	text := overview
	if len(args) > 1 && args[0] == "help" {
		resolved, ok := resolveHelpTopic(args[1:])
		if !ok {
			topic := strings.Join(args[1:], " ")
			if len(args) == 2 {
				if guess := closestName(args[1], topLevelNames()); guess != "" {
					_, _ = fmt.Fprintf(errOut, "nemalo: no help for %s; did you mean %q? help is available for %s\n", present.Line(topic), guess, topics())
					return 2
				}
			} else if len(args) == 3 && isGroupCommand(args[1]) {
				if guess := closestName(args[2], groupActionNames(args[1])); guess != "" {
					_, _ = fmt.Fprintf(errOut, "nemalo: no help for %s; did you mean %q?\n", present.Line(topic), args[1]+" "+guess)
					return 2
				}
			}
			_, _ = fmt.Fprintf(errOut, "nemalo: no help for %s; help is available for %s\n", present.Line(topic), topics())
			return 2
		}
		text = resolved
	}
	if err := writeHelp(out, text); err != nil {
		return 1
	}
	return 0
}

func resolveHelpTopic(parts []string) (string, bool) {
	if len(parts) == 0 {
		return overview, true
	}
	if len(parts) == 1 {
		if parts[0] == "help" {
			return "nemalo help [COMMAND [ACTION]]\n  Show the overview, a command group, or one action's options and limits.\n", true
		}
		if spec, ok := lookupSpec(parts[0], ""); ok {
			return spec.renderHelp(), true
		}
		if isGroupCommand(parts[0]) {
			return renderGroupHelp(parts[0]), true
		}
		return "", false
	}
	if len(parts) == 2 {
		if spec, ok := lookupSpec(parts[0], parts[1]); ok {
			return spec.renderHelp(), true
		}
	}
	return "", false
}

// topics lists the top-level commands that have help, for an unknown topic.
func topics() string {
	seen := map[string]bool{"help": true}
	for _, s := range allSpecs() {
		seen[s.command] = true
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	sort.Strings(names)
	return strings.Join(names, ", ")
}

// writeHelp writes help text wrapped to the terminal width, or 80 columns
// when output is not a terminal.
func writeHelp(out io.Writer, text string) error {
	width := 80
	if f, ok := out.(*os.File); ok && term.IsTerminal(f.Fd()) {
		if w, _, err := term.GetSize(f.Fd()); err == nil && w >= 20 && w < width {
			width = w
		}
	}
	_, err := io.WriteString(out, wrapHelp(strings.ReplaceAll(text, "VERSION", Version), width))
	return err
}

// wrapHelp breaks a line wider than width at spaces, continuing it under its
// own indent plus two. A word wider than the row is left whole.
func wrapHelp(text string, width int) string {
	var b strings.Builder
	for _, line := range strings.SplitAfter(text, "\n") {
		body := strings.TrimSuffix(line, "\n")
		indent := body[:len(body)-len(strings.TrimLeft(body, " "))]
		for len(body) > width {
			lead := len(body) - len(strings.TrimLeft(body, " "))
			cut := strings.LastIndex(body[:width+1], " ")
			if cut < lead {
				next := strings.IndexByte(body[lead:], ' ')
				if next < 0 {
					break
				}
				cut = lead + next
			}
			b.WriteString(strings.TrimRight(body[:cut], " "))
			b.WriteByte('\n')
			body = indent + "  " + strings.TrimLeft(body[cut+1:], " ")
		}
		b.WriteString(body)
		if strings.HasSuffix(line, "\n") {
			b.WriteByte('\n')
		}
	}
	return b.String()
}
