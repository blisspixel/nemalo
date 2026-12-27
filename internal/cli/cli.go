// Package cli implements the scriptable terminal interface over application services.
package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/blisspixel/nemalo/internal/acquisition"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/config"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/inventory"
	"github.com/blisspixel/nemalo/internal/jobs"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/present"
	"github.com/blisspixel/nemalo/internal/release"
	"github.com/blisspixel/nemalo/internal/textsafe"
	"github.com/blisspixel/nemalo/internal/tui"
	"github.com/charmbracelet/x/term"
)

const Version = "0.6.5"

type Envelope struct {
	SchemaVersion int      `json:"schema_version"`
	Command       string   `json:"command"`
	Action        string   `json:"action,omitempty"`
	Status        string   `json:"status,omitempty"`
	Data          any      `json:"data,omitempty"`
	NoticeIDs     []string `json:"notice_ids,omitempty"`
	Error         string   `json:"error,omitempty"`
	ErrorCode     string   `json:"error_code,omitempty"`
	ErrorMessage  string   `json:"error_message,omitempty"`
}

func Run(ctx context.Context, args []string, out, errOut io.Writer) int {
	return Execute(ctx, args, out, errOut, app.New(), os.Getenv, config.DefaultPaths, func(ctx context.Context, s app.Service, o TerminalOptions) error {
		return tui.Run(ctx, s, os.Stdin, out, tui.Options{Plain: o.Plain, Library: o.Library, Doctor: o.Doctor, CoversOff: o.CoversOff, Theme: o.Theme})
	})
}

// TerminalOptions are the terminal interface's presentation choices.
type TerminalOptions struct {
	Plain     bool
	Library   string
	Doctor    *app.Doctor
	CoversOff bool
	Theme     string
}

type runCtx struct {
	ctx         context.Context
	command     string
	action      string
	flags       *flag.FlagSet
	v           *flagValues
	out         io.Writer
	errOut      io.Writer
	service     app.Service
	env         func(string) string
	paths       func() (config.Paths, error)
	terminal    func(context.Context, app.Service, TerminalOptions) error
	cfgPaths    config.Paths
	cfg         config.Config
	configFault string
	passageReq  app.PassageRequest
}

// Execute exposes external boundaries for offline contract and cancellation tests.
func Execute(ctx context.Context, args []string, out, errOut io.Writer, service app.Service, env func(string) string, paths func() (config.Paths, error), terminal func(context.Context, app.Service, TerminalOptions) error) int {
	if len(args) == 0 || args[0] == "help" || args[0] == "--help" || args[0] == "-h" {
		return handleHelp(args, out, errOut)
	}
	if args[0] == "--version" {
		args = append([]string{"version"}, args[1:]...)
	}
	command, action, rest := splitCommand(args)
	spec, ok := lookupSpec(command, action)
	if !ok {
		return handleUnknown(command, action, rest, out, errOut)
	}
	v := newFlagValues(env)
	fs := spec.newFlagSet(v)
	parseErr := parse(fs, rest)
	rc := &runCtx{
		ctx: ctx, command: command, action: action, flags: fs, v: v,
		out: out, errOut: errOut, service: service, env: env, paths: paths, terminal: terminal,
	}
	if errors.Is(parseErr, flag.ErrHelp) {
		if err := writeHelp(out, spec.renderHelp()); err != nil {
			return 1
		}
		return 0
	}
	if parseErr != nil {
		if hasJSONFlag(rest) && (command == "read" || command == "tui") && strings.Contains(strings.ToLower(parseErr.Error()), "json") {
			v.jsonMode = true
			if command == "read" {
				return rc.write(nil, errors.New("read is interactive and has no --json"), 2)
			}
			return rc.write(nil, errors.New("tui takes no positional arguments and does not support --json"), 2)
		}
		if hasJSONFlag(rest) && command != "mcp" && command != "rpc" {
			v.jsonMode = true
		}
		return rc.write(nil, parseErr, 2)
	}
	if spec.needsConfig {
		if code, failed := rc.loadConfig(); failed {
			return code
		}
	}
	return spec.run(rc)
}

func splitCommand(args []string) (command, action string, rest []string) {
	command = args[0]
	rest = args[1:]
	if isGroupCommand(command) && len(rest) > 0 {
		if strings.HasPrefix(rest[0], "-") {
			return command, "", rest
		}
		action = rest[0]
		rest = rest[1:]
	}
	return command, action, rest
}

func handleUnknown(command, action string, rest []string, out, errOut io.Writer) int {
	if isGroupCommand(command) {
		if action == "" && len(rest) > 0 && (rest[0] == "--help" || rest[0] == "-h") {
			if err := writeHelp(out, renderGroupHelp(command)); err != nil {
				return 1
			}
			return 0
		}
		jsonMode := hasJSONFlag(rest)
		msg := groupUsage(command)
		if action != "" {
			if guess := closestName(action, groupActionNames(command)); guess != "" {
				msg = fmt.Sprintf("unknown %s action %q; did you mean %q? (%s)", command, action, guess, msg)
			}
		}
		rc := &runCtx{command: command, action: action, v: &flagValues{jsonMode: jsonMode}, out: out, errOut: errOut}
		return rc.write(nil, errors.New(msg), 2)
	}
	jsonMode := hasJSONFlag(rest)
	rc := &runCtx{command: command, v: &flagValues{jsonMode: jsonMode}, out: out, errOut: errOut}
	if guess := closestName(command, topLevelNames()); guess != "" {
		return rc.write(nil, fmt.Errorf("unknown command %q; did you mean %q? use nemalo help", command, guess), 2)
	}
	return rc.write(nil, fmt.Errorf("unknown command %q; use nemalo help", command), 2)
}

func topLevelNames() []string {
	seen := map[string]bool{"help": true}
	for _, s := range allSpecs() {
		seen[s.command] = true
	}
	names := make([]string, 0, len(seen))
	for name := range seen {
		names = append(names, name)
	}
	return names
}

func groupActionNames(command string) []string {
	var names []string
	for _, s := range allSpecs() {
		if s.command == command && s.action != "" {
			names = append(names, s.action)
		}
	}
	return names
}

func closestName(input string, candidates []string) string {
	input = strings.ToLower(strings.TrimSpace(input))
	if input == "" {
		return ""
	}
	best, bestDist := "", 3
	for _, c := range candidates {
		d := editDistance(input, strings.ToLower(c))
		if d < bestDist || (d == bestDist && best != "" && c < best) {
			best, bestDist = c, d
		}
	}
	if bestDist <= 2 {
		return best
	}
	return ""
}

func editDistance(a, b string) int {
	ra, rb := []rune(a), []rune(b)
	if len(ra) == 0 {
		return len(rb)
	}
	if len(rb) == 0 {
		return len(ra)
	}
	prev := make([]int, len(rb)+1)
	cur := make([]int, len(rb)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(ra); i++ {
		cur[0] = i
		for j := 1; j <= len(rb); j++ {
			cost := 1
			if ra[i-1] == rb[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev, cur = cur, prev
	}
	return prev[len(rb)]
}

func hasJSONFlag(args []string) bool {
	seen := false
	for _, a := range args {
		if a == "--" {
			break
		}
		if a == "--json" || a == "-json" {
			seen = true
			continue
		}
		if val, ok := strings.CutPrefix(a, "--json="); ok {
			if b, err := strconv.ParseBool(val); err == nil {
				seen = b
			}
			continue
		}
		if val, ok := strings.CutPrefix(a, "-json="); ok {
			if b, err := strconv.ParseBool(val); err == nil {
				seen = b
			}
		}
	}
	return seen
}

func (rc *runCtx) loadConfig() (int, bool) {
	p, err := rc.paths()
	if err != nil {
		return rc.write(nil, err, 2), true
	}
	rc.cfgPaths = p
	explicit := rc.visited("config") || rc.v.configFile != ""
	cfgFile := rc.v.configFile
	if cfgFile == "" {
		cfgFile = p.Config
	}
	libOverride := rc.v.libraryDir
	if libOverride != "" && !filepath.IsAbs(libOverride) {
		if abs, absErr := filepath.Abs(libOverride); absErr == nil {
			libOverride = abs
		}
	}
	c, err := config.Load(cfgFile, explicit, rc.env, config.Config{Library: libOverride, Review: rc.v.review, GutenbergCatalog: rc.v.catalogPath, Theme: rc.v.theme, Quiet: rc.v.quiet})
	if err != nil {
		if rc.command != "doctor" && rc.command != "rpc" {
			return rc.write(nil, err, 2), true
		}
		rc.configFault = err.Error()
	}
	if rc.visited("quiet") {
		c.Quiet = rc.v.quiet
	}
	rc.cfg = c
	if rc.service.Quarantine == "" && p.State != "" {
		rc.service.Quarantine = filepath.Join(p.State, "quarantine")
	}
	if rc.service.OnDetection == "" {
		rc.service.OnDetection = c.OnDetection
	}
	if rc.service.Handoff == "" && p.State != "" {
		rc.service.Handoff = filepath.Join(p.State, "handoff")
	}
	if rc.service.JobsDirectory == "" && p.State != "" {
		rc.service.JobsDirectory = filepath.Join(p.State, "jobs")
	}
	rc.service.UseGutenbergCatalog(c.GutenbergCatalog)
	return 0, false
}

func (rc *runCtx) visited(name string) bool { return visited(rc.flags, name) }

func (rc *runCtx) isQuiet() bool {
	if rc == nil {
		return false
	}
	if rc.v != nil && rc.visited("quiet") {
		return rc.v.quiet
	}
	return rc.cfg.Quiet
}

func (rc *runCtx) write(data any, err error, code int) int {
	if rc.v != nil && rc.v.jsonMode {
		outData := data
		var noticeIDs []string
		if rc.isQuiet() && data != nil {
			outData, noticeIDs = present.CompactJSONLimitations(data)
		}
		e := Envelope{SchemaVersion: 1, Command: rc.command, Action: rc.action, Status: "ok", Data: outData, NoticeIDs: noticeIDs}
		if err != nil {
			e.Status = "error"
			e.Error = err.Error()
			e.ErrorCode = classifyError(err, data, code)
			e.ErrorMessage = present.Error(err)
		}
		if encodeErr := textsafe.WriteJSON(rc.out, e, false); encodeErr != nil {
			return 1
		}
		return code
	}
	if err != nil {
		if started(data) {
			if outputErr := rc.printData(data); outputErr != nil {
				return 1
			}
		}
		_, _ = fmt.Fprintf(rc.errOut, "nemalo: %s\n", present.Error(err))
		return code
	}
	if encodeErr := rc.printData(data); encodeErr != nil {
		return 1
	}
	return code
}

func (rc *runCtx) next(code int, step string) int {
	if step != "" && !rc.v.jsonMode {
		_, _ = io.WriteString(rc.out, step)
	}
	return code
}

func (rc *runCtx) hint(step string) {
	if step != "" && !rc.v.jsonMode {
		_, _ = io.WriteString(rc.errOut, step)
	}
}

func (rc *runCtx) guide(code int, antivirus string, scanRequested bool) int {
	if h := rc.service.ScanGuidance(antivirus, scanRequested); h != "" && !rc.v.jsonMode {
		_, _ = fmt.Fprintln(rc.out, "Next: "+h)
	}
	return code
}

// resolveSingleLibrary returns the positional library argument when supplied,
// otherwise falls back to --library, NEMALO_LIBRARY, or config.json "library".
func (rc *runCtx) resolveSingleLibrary() (string, bool) {
	switch rc.flags.NArg() {
	case 1:
		if rc.visited("library") {
			return "", false
		}
		return rc.flags.Arg(0), true
	case 0:
		if rc.cfg.Library != "" {
			return rc.cfg.Library, true
		}
	}
	return "", false
}

// resolveLibraryPair resolves (library, secondArg) from 2 positionals, or from
// 1 positional plus the configured library.
func (rc *runCtx) resolveLibraryPair() (string, string, bool) {
	switch rc.flags.NArg() {
	case 2:
		if rc.visited("library") {
			return "", "", false
		}
		return rc.flags.Arg(0), rc.flags.Arg(1), true
	case 1:
		if rc.cfg.Library != "" {
			return rc.cfg.Library, rc.flags.Arg(0), true
		}
	}
	return "", "", false
}

// resolveContentTarget resolves catalog and root for content and read commands.
// For a managed library directory (positional or configured), --root defaults
// to that same directory; a snapshot JSON file still requires explicit --root.
func (rc *runCtx) resolveContentTarget() (catalog, root string, ok bool) {
	switch rc.flags.NArg() {
	case 1:
		if rc.visited("library") {
			return "", "", false
		}
		catalog = rc.flags.Arg(0)
	case 0:
		if rc.cfg.Library != "" {
			catalog = rc.cfg.Library
		} else {
			return "", "", false
		}
	default:
		return "", "", false
	}
	root = rc.v.auditRoot
	if root == "" {
		if info, err := os.Lstat(catalog); err == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0 {
			root = catalog
		}
	}
	return catalog, root, true
}

// readTerminal runs the interactive reader; tests replace it.
var readTerminal = func(ctx context.Context, s app.Service, out io.Writer, o tui.ReadOptions) (*tui.Closed, error) {
	return tui.Read(ctx, s, os.Stdin, out, o)
}

// stdinTerminal reports whether this process is attached to a terminal.
var stdinTerminal = func() bool {
	return term.IsTerminal(os.Stdin.Fd()) && term.IsTerminal(os.Stdout.Fd())
}

func stdoutIsTerminal(out io.Writer) bool {
	f, ok := out.(*os.File)
	return ok && term.IsTerminal(f.Fd())
}

func importFailureHint(data library.ImportResult, err error) string {
	var packet *library.NotAnIntakePacket
	if errors.As(err, &packet) {
		return present.NextPlainFolder(data.Library, packet.Folder, packet.File)
	}
	if errors.Is(err, library.ErrNeedsInit) {
		return present.NextLibraryInit(data.Library)
	}
	if dir, ok := library.MissingLibraryPath(err); ok {
		return present.NextMissingLibrary(dir)
	}
	return ""
}

// mcpInput is the protocol input stream; tests replace it.
var mcpInput io.Reader = os.Stdin

type nopWriteCloser struct{ io.Writer }

func (nopWriteCloser) Close() error { return nil }

type multiFlag []string

func (m *multiFlag) String() string { return strings.Join(*m, ",") }

func (m *multiFlag) Set(v string) error {
	*m = append(*m, v)
	return nil
}

func visited(flags *flag.FlagSet, name string) bool {
	if flags == nil {
		return false
	}
	seen := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == name {
			seen = true
		}
	})
	return seen
}

// parse accepts flags before or after positional arguments, preserving an explicit --.
func parse(flags *flag.FlagSet, args []string) error {
	var options, positionals []string
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--" {
			positionals = append(positionals, args[i+1:]...)
			break
		}
		if len(a) < 2 || a[0] != '-' {
			positionals = append(positionals, a)
			continue
		}
		if flags.Lookup("quiet") != nil {
			if a == "-q" {
				a = "--quiet"
			} else if val, ok := strings.CutPrefix(a, "-q="); ok {
				a = "--quiet=" + val
			}
		}
		options = append(options, a)
		name := strings.TrimLeft(strings.SplitN(a, "=", 2)[0], "-")
		f := flags.Lookup(name)
		if f == nil || strings.Contains(a, "=") {
			continue
		}
		if boolean, ok := f.Value.(interface{ IsBoolFlag() bool }); ok && boolean.IsBoolFlag() {
			continue
		}
		if i+1 >= len(args) {
			return fmt.Errorf("flag --%s requires a value", name)
		}
		i++
		options = append(options, args[i])
	}
	return flags.Parse(append(append(options, "--"), positionals...))
}

func started(data any) bool {
	switch v := data.(type) {
	case nil:
		return false
	case release.Report:
		return v.Changed
	case acquisition.Result:
		return v.Output != "" || v.Transfer.Bytes > 0
	case library.State:
		return v.LibraryID != "" || v.Created || v.Resumed || (v.Status != "unavailable" && v.Status != "")
	case library.ImportResult:
		return v.Applied || v.Resumed || v.AssetID != ""
	case discovery.CatalogFile:
		return v.Path != ""
	case content.Result:
		return false
	case library.ManagedPage:
		return v.LibraryID != ""
	case library.LibraryCheck:
		return v.LibraryID != ""
	case library.CompactResult:
		return v.LibraryID != ""
	case library.ExportResult:
		return v.Path != ""
	case app.ReadingListOpenResult:
		return v.Applied || (v.Export != nil && v.Export.Path != "")
	case library.Snapshot:
		return v.Output != ""
	case library.Audit:
		return v.SnapshotID != ""
	case library.ManagedAudit:
		return v.LibraryID != ""
	case library.RestoreResult:
		return v.LibraryID != "" || len(v.Files) > 0
	case library.PurgeResult:
		return v.LibraryID != "" || len(v.Files) > 0 || len(v.ArchiveGroups) > 0
	case library.RescanResult:
		return v.LibraryID != ""
	case library.IngestResult:
		return v.Applied || v.Imported > 0 || len(v.Items) > 0
	case library.RecordingsResult:
		return v.LibraryID != ""
	case library.NarrationResult:
		return v.LibraryID != ""
	case library.RelatedResult:
		return v.LibraryID != ""
	case library.CollectionStatusResult:
		return v.LibraryID != ""
	case app.CollectionAcquireResult:
		return v.Status.LibraryID != "" || v.Applied || len(v.Steps) > 0 || v.Transferred > 0
	case app.CitationResult:
		return v.Status != "" && v.Status != "unavailable"
	case app.EvidenceCheckResult:
		return v.LibraryID != ""
	case app.JobSnapshotResult:
		return v.Status == "observed" || v.LibraryID != "" || len(v.Jobs) > 0
	case discovery.Evaluation:
		return v.Complete || len(v.Files) > 0 || len(v.Title) > 0 || len(v.Editions) > 0 || len(v.Recordings) > 0
	}
	return true
}

func uninitializedHint(err error, directory string) string {
	if err == nil {
		return ""
	}
	if missing, ok := library.MissingLibraryPath(err); ok {
		return present.NextMissingLibrary(missing)
	}
	var gap *library.NotInitialized
	if errors.As(err, &gap) || errors.Is(err, library.ErrNeedsInit) {
		if directory == "" {
			return ""
		}
		return present.NextLibraryInit(directory)
	}
	return ""
}

func (rc *runCtx) printData(data any) error {
	quiet := rc.isQuiet()
	switch value := data.(type) {
	case acquisition.RecordingResult:
		text := present.RecordingFor(value, rc.cfg.Library)
		if quiet {
			text = present.CompactTextNotices(text)
		}
		_, err := io.WriteString(rc.out, text)
		return err
	case app.PassageResult:
		text := present.PassagesFor(value, rc.passageReq)
		if quiet {
			text = present.CompactTextNotices(text)
		}
		_, err := io.WriteString(rc.out, text)
		return err
	}
	return printDataText(rc.out, data, rc.v.contentRequest.Catalog, rc.v.contentRequest.Root, quiet)
}

func printData(out io.Writer, data any) error {
	return printDataFor(out, data, "", "")
}

func printDataFor(out io.Writer, data any, catalog, root string) error {
	return printDataText(out, data, catalog, root, false)
}

func printDataText(out io.Writer, data any, catalog, root string, quiet bool) error {
	if text, ok := formatTextData(data, catalog, root); ok {
		if quiet {
			text = present.CompactTextNotices(text)
		}
		_, err := io.WriteString(out, text)
		return err
	}
	if value, ok := data.(string); ok {
		_, err := fmt.Fprintln(out, value)
		return err
	}
	return textsafe.WriteJSON(out, data, true)
}

func formatTextData(data any, catalog, root string) (string, bool) {
	switch value := data.(type) {
	case app.Doctor:
		return present.Doctor(value), true
	case release.Report:
		return present.Update(value), true
	case acquisition.Result:
		return present.Acquisition(value), true
	case acquisition.RecordingResult:
		return present.Recording(value), true
	case library.CollectionStatusResult:
		return present.CollectionStatus(value), true
	case library.CollectionDiffResult:
		return present.CollectionDiff(value), true
	case app.CollectionAcquireResult:
		return present.CollectionAcquire(value), true
	case library.RelatedResult:
		return present.Related(value), true
	case library.RecordingsResult:
		return present.Recordings(value), true
	case library.NarrationResult:
		return present.NarrationChange(value), true
	case library.CleanupResult:
		return present.Cleanup(value), true
	case library.LibraryCheck:
		return present.LibraryCheck(value), true
	case library.CompactResult:
		return present.CompactResult(value), true
	case library.PurgeResult:
		return present.Purge(value), true
	case []jobs.Job:
		return present.Jobs(value), true
	case jobs.Job:
		return present.Job(value), true
	case app.JobSnapshotResult:
		return present.JobSnapshot(value), true
	case library.RestoreResult:
		return present.Restore(value), true
	case library.State:
		return present.LibraryState(value), true
	case discovery.Evaluation:
		return present.Evaluation(value), true
	case library.Snapshot:
		return present.Snapshot(value), true
	case library.Page:
		return present.Holdings(value), true
	case library.ManagedPage:
		return present.ManagedHoldings(value), true
	case app.CitationResult:
		return present.Citation(value), true
	case app.EvidenceCheckResult:
		return present.EvidenceCheck(value), true
	case library.Audit:
		return present.Audit(value), true
	case library.ImportResult:
		return present.Import(value), true
	case library.ManagedAudit:
		return present.ManagedAudit(value), true
	case library.RescanResult:
		return present.Rescan(value), true
	case library.ExportResult:
		return present.Export(value), true
	case library.IngestResult:
		return present.Ingest(value), true
	case assessment.Report:
		return present.Health(value), true
	case app.MultiPage:
		return present.MultiSearch(value), true
	case discovery.Page:
		return present.Search(value), true
	case discovery.CatalogFile:
		return present.Catalog(value), true
	case app.PassageResult:
		return present.Passages(value), true
	case content.Capabilities:
		return present.Capabilities(value), true
	case content.Result:
		return present.ContentCommandFor(value, catalog, root), true
	case library.BookmarkState:
		return present.Bookmarks(value), true
	case library.Bookmark:
		return present.Bookmark(value), true
	case app.BookmarkResume:
		return present.BookmarkResume(value.Status, value.Detail, value.Bookmark, value.Content), true
	case library.ReadingListChangeResult:
		return present.ReadingListChange(value), true
	case library.ReadingListStatusResult:
		return present.ReadingListStatus(value), true
	case app.ReadingListOpenResult:
		return present.ReadingListOpen(value), true
	case library.NotesImportResult:
		return present.NotesImport(value), true
	case library.NotesListResult:
		return present.NotesList(value), true
	case library.NotesRemoveResult:
		return present.NotesRemove(value), true
	case inventory.Report:
		return present.Inventory(value), true
	}
	return "", false
}

func recordingAntivirus(r acquisition.RecordingResult) string {
	for _, track := range r.Tracks {
		if track.Antivirus != "no_detections_reported" {
			return track.Antivirus
		}
	}
	return "no_detections_reported"
}
