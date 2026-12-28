package cli

import (
	"flag"
	"io"
	"strings"
)

type cmdSpec struct {
	command     string
	action      string
	usage       string
	summary     string
	notes       string
	needsConfig bool
	flags       []flagSpec
	run         func(*runCtx) int
}

func (s cmdSpec) newFlagSet(v *flagValues) *flag.FlagSet {
	name := s.command
	if s.action != "" {
		name += " " + s.action
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.SetOutput(io.Discard)
	for _, f := range s.flags {
		bindFlag(fs, v, f)
	}
	return fs
}

func (s cmdSpec) renderHelp() string {
	var b strings.Builder
	b.WriteString(s.usage)
	b.WriteString("\n  ")
	b.WriteString(s.summary)
	b.WriteString("\n")
	if len(s.flags) > 0 {
		b.WriteString("\nOptions:\n")
		col := 26
		for _, f := range s.flags {
			if w := len(flagOptionHead(f)); w+2 > col {
				col = w + 2
			}
		}
		for _, f := range s.flags {
			b.WriteString(formatFlagOptionWidth(f, col))
			b.WriteByte('\n')
		}
	}
	if s.notes != "" {
		b.WriteByte('\n')
		b.WriteString(strings.TrimRight(s.notes, "\n"))
		b.WriteByte('\n')
	}
	return b.String()
}

var groupCommands = map[string]string{
	"library":      "use library init/status/import/ingest/list/recordings/narration/related/citation/evidence-check/compact/cleanup/restore/purge/rescan/open/export/audit/check/snapshot",
	"content":      "use content search/units/navigation/pages/read/locate/source/resource/capabilities",
	"bookmark":     "use bookmark enable/disable/list/save/note/delete/export/import/resume [LIBRARY]",
	"reading-list": "use reading-list add/status/open/remove LIST [LIBRARY]",
	"notes":        "use notes import/list/remove [OPTIONS]",
	"collection":   "use collection diff BEFORE AFTER, collection status COLLECTION [LIBRARY], or collection acquire COLLECTION [LIBRARY] --output INTAKE [--apply]",
	"jobs":         "use jobs snapshot [LIBRARY], jobs list, jobs get ID, or jobs cancel ID",
	"catalog":      "use catalog fetch gutenberg --output FILE",
	"mcp":          "use mcp serve --transport stdio [--scope DIRECTORY]",
}

func isGroupCommand(name string) bool {
	_, ok := groupCommands[name]
	return ok
}

func groupUsage(name string) string {
	if u, ok := groupCommands[name]; ok {
		return u
	}
	return "use nemalo help"
}

var groupNotes = map[string]string{
	"bookmark":     "Bookmarks are explicit local records; MCP does not read or write them.",
	"reading-list": "Reading lists are user-owned files kept outside .nemalo; external handoffs never verify availability or capture credentials.",
	"notes":        "Exported notes are stored outside .nemalo and link to holdings only by corroborated edition identifiers; MCP access is read-only (notes_list).",
}

func renderGroupHelp(command string) string {
	var b strings.Builder
	for _, s := range allSpecs() {
		if s.command != command {
			continue
		}
		b.WriteString(s.usage)
		b.WriteString("\n  ")
		b.WriteString(s.summary)
		b.WriteString("\n")
	}
	if note := groupNotes[command]; note != "" {
		b.WriteByte('\n')
		b.WriteString(note)
		b.WriteByte('\n')
	}
	b.WriteString("\nRun nemalo help ")
	b.WriteString(command)
	b.WriteString(" ACTION for one action's options and numeric ranges.\n")
	return b.String()
}

var registeredSpecs []cmdSpec

func allSpecs() []cmdSpec {
	if registeredSpecs == nil {
		registeredSpecs = append(discoverySpecs(), contentSpecs()...)
		registeredSpecs = append(registeredSpecs, librarySpecs()...)
		registeredSpecs = append(registeredSpecs, toolSpecs()...)
	}
	return registeredSpecs
}

func lookupSpec(command, action string) (cmdSpec, bool) {
	for _, s := range allSpecs() {
		if s.command == command && s.action == action {
			return s, true
		}
	}
	return cmdSpec{}, false
}

func discoverySpecs() []cmdSpec {
	return []cmdSpec{
		{
			command: "search", needsConfig: true, run: cmdSearch,
			usage:   "nemalo search QUERY [options]",
			summary: "Search Open Library, Internet Archive, OpenAlex, LibriVox, Europe PMC, or a local Gutenberg catalog.",
			flags: makeFlagSpecs(
				"source:openlibrary (default), archive, gutenberg, openalex, librivox, europepmc, or all",
				"sort",
				"limit:page size (1-50, default 10)",
				"offset:result offset (0-10000, default 0)",
				"catalog", "config", "json", "quiet",
			),
			notes: "OpenAlex and Europe PMC require --offset to be a multiple of --limit within 10000 results. --source all searches the book catalogs by relevance without ranking across sources.",
		},
		{
			command: "evaluate", needsConfig: true, run: cmdEvaluate,
			usage:   "nemalo evaluate ID [--files|--editions]",
			summary: "Inspect source-declared files, rights, editions, and access restrictions.",
			flags: makeFlagSpecs(
				"files", "editions",
				"limit:editions page size (1-50, default 10; with --editions)",
				"offset:editions offset (0-10000, default 0; with --editions)",
				"catalog", "config", "json", "quiet",
			),
			notes: "ID is archive:ITEM, gutenberg:NUMBER, arxiv:ID[vN], pmc:PMCnumber[.version], oapen:20.500.12657/N, openalex:WORK, doi:DOI, or openlibrary:WORK|EDITION. oapen:20.500.12657/N lists ORIGINAL bitstreams only (other prefixes including DOAB are refused). There is no OAPEN search.",
		},
		{
			command: "catalog", action: "fetch", needsConfig: true, run: cmdCatalogFetch,
			usage:   "nemalo catalog fetch gutenberg --output FILE",
			summary: "Download the official Gutenberg pg_catalog.csv to a new file.",
			flags:   makeFlagSpecs("output:new destination file path outside .nemalo", "config", "json", "quiet"),
		},
		{
			command: "acquire", needsConfig: true, run: cmdAcquire,
			usage:   "nemalo acquire ID --file NAME --output NEW_DIRECTORY [options]",
			summary: "Download one selected ebook, paper version, or whole audiobook recording into untrusted intake.",
			flags: makeFlagSpecs(
				"file",
				"output:new intake directory (missing parents are created)",
				"max-file-bytes:transfer byte limit (1-268435456, or up to 2147483648 for M4B/M4A)",
				"recording",
				"max-recording-bytes",
				"resume", "no-scan", "on-detection", "config", "json", "quiet",
			),
			notes: "Supports archive:ITEM, gutenberg:NUMBER, arxiv:IDvN, pmc:PMCnumber.N, oapen:20.500.12657/N, doi:DOI, and openalex:WORK:\nnemalo acquire oapen:20.500.12657/N --file NAME --output NEW_DIRECTORY\nnemalo acquire doi:10.7717/peerj.4375 --file NAME --output NEW_DIRECTORY\nIncomplete output is retained. arXiv, PMC, OAPEN, and OpenAlex/DOI packets cannot be resumed.",
		},
		{
			command: "collection", action: "diff", needsConfig: true, run: cmdCollectionDiff,
			usage:   "nemalo collection diff BEFORE AFTER",
			summary: "Compare two collection files offline without writing.",
			flags:   makeFlagSpecs("config", "json", "quiet"),
		},
		{
			command: "collection", action: "status", needsConfig: true, run: cmdCollectionStatus,
			usage:   "nemalo collection status COLLECTION [LIBRARY]",
			summary: "Resolve a collection file against library holdings offline.",
			flags:   makeFlagSpecs("library", "config", "json", "quiet"),
		},
		{
			command: "collection", action: "acquire", needsConfig: true, run: cmdCollectionAcquire,
			usage:   "nemalo collection acquire COLLECTION [LIBRARY] --output INTAKE [options]",
			summary: "Preview or acquire missing collection items into INTAKE.",
			flags: makeFlagSpecs(
				"output:intake directory for acquired packets",
				"apply", "plan",
				"max-total-bytes:total transfer byte budget for the run (min 1)",
				"max-recording-bytes",
				"no-scan", "on-detection", "library", "config", "json", "quiet",
			),
		},
	}
}

func contentSpecs() []cmdSpec {
	return []cmdSpec{
		{
			command: "content", action: "search", needsConfig: true, run: cmdContentSearch,
			usage:   "nemalo content search [LIBRARY] --query TEXT [options]",
			summary: "Find whole words in EPUB documents and PDF pages offline without an index.",
			notes:   "Accepts an optional positional LIBRARY in place of --library, or uses the configured library.",
			flags: makeFlagSpecs(
				"library", "query", "format", "status", "language",
				"limit:max hits per page (1-20, default 10)",
				"cursor", "holding", "collection", "config", "json", "quiet",
			),
		},
		{
			command: "content", action: "units", needsConfig: true, run: cmdContentAccess,
			usage:   "nemalo content units [CATALOG|LIBRARY] [--root DIRECTORY] --asset sha256:HASH",
			summary: "List reading-order documents, PDF pages, or audio tracks offline.",
			flags:   makeFlagSpecs("root", "asset", "representation", "navigation", "decode", "library", "config", "json", "quiet"),
		},
		{
			command: "content", action: "navigation", needsConfig: true, run: cmdContentAccess,
			usage:   "nemalo content navigation [CATALOG|LIBRARY] [--root DIRECTORY] --asset sha256:HASH",
			summary: "List source-declared EPUB contents (nav and NCX) offline.",
			flags:   makeFlagSpecs("root", "asset", "representation", "navigation", "library", "config", "json", "quiet"),
		},
		{
			command: "content", action: "pages", needsConfig: true, run: cmdContentAccess,
			usage:   "nemalo content pages [CATALOG|LIBRARY] [--root DIRECTORY] --asset sha256:HASH",
			summary: "List source-declared EPUB page labels offline.",
			flags:   makeFlagSpecs("root", "asset", "representation", "library", "config", "json", "quiet"),
		},
		{
			command: "content", action: "read", needsConfig: true, run: cmdContentAccess,
			usage:   "nemalo content read [CATALOG|LIBRARY] [--root DIRECTORY] --asset sha256:HASH [options]",
			summary: "Retrieve bounded source text or selected audio ranges offline.",
			flags: makeFlagSpecs(
				"root", "asset", "representation", "unit", "text-offset", "max-bytes", "cursor",
				"units", "cross-units", "end-at", "part", "navigation", "label",
				"sample", "packet", "decode", "pcm-sample", "evidence", "evidence-reference",
				"library", "config", "json", "quiet",
			),
			notes: "Default representation is epub-text/2. Repeat --units on each read. Navigation and page marker cursors do not carry a byte limit. Explicit --decode is required for mp4-pcm/1.",
		},
		{
			command: "content", action: "locate", needsConfig: true, run: cmdContentAccess,
			usage:   "nemalo content locate [CATALOG|LIBRARY] [--root DIRECTORY] --asset sha256:HASH --text TEXT [--match exact|normalized]",
			summary: "Find exact or normalized quotations in epub-text/2, pdf-text/1, or pdf-layout/1.",
			flags:   makeFlagSpecs("root", "asset", "representation", "text:quotation to locate (1-1000 UTF-8 bytes)", "match", "library", "config", "json", "quiet"),
		},
		{
			command: "content", action: "source", needsConfig: true, run: cmdContentAccess,
			usage:   "nemalo content source [CATALOG|LIBRARY] [--root DIRECTORY] --asset sha256:HASH",
			summary: "Read bounded original EPUB XHTML/XML source bytes.",
			flags:   makeFlagSpecs("root", "asset", "unit", "text-offset", "max-bytes", "cursor", "part", "library", "config", "json", "quiet"),
		},
		{
			command: "content", action: "resource", needsConfig: true, run: cmdContentAccess,
			usage:   "nemalo content resource [CATALOG|LIBRARY] [--root DIRECTORY] --asset sha256:HASH --cursor TOKEN",
			summary: "Read referenced local EPUB image bytes as base64 without rendering.",
			flags:   makeFlagSpecs("root", "asset", "max-bytes", "cursor", "library", "config", "json", "quiet"),
		},
		{
			command: "content", action: "capabilities", needsConfig: false, run: cmdContentCapabilities,
			usage:   "nemalo content capabilities [--json]",
			summary: "Report supported content representations, operations, and extraction budgets.",
			flags:   makeFlagSpecs("json", "quiet"),
		},
		{
			command: "read", needsConfig: true, run: cmdRead,
			usage:   "nemalo read [LIBRARY|CATALOG] [--root DIRECTORY] --asset sha256:HASH [options]",
			summary: "Open the interactive terminal reader for EPUB or PDF text.",
			flags:   makeFlagSpecs("root", "asset", "unit", "text-offset", "speed", "guided", "speak", "rate", "theme", "library", "config"),
			notes:   "Requires an interactive terminal and writes no reading position. Closing prints the unit and offset to return to.",
		},
		{command: "bookmark", action: "enable", needsConfig: true, run: cmdBookmark, usage: "nemalo bookmark enable [LIBRARY]", summary: "Enable explicit local bookmarks in a library.", flags: makeFlagSpecs("library", "config", "json", "quiet")},
		{command: "bookmark", action: "disable", needsConfig: true, run: cmdBookmark, usage: "nemalo bookmark disable [LIBRARY]", summary: "Disable new bookmark saves and resume while keeping saved places.", flags: makeFlagSpecs("library", "config", "json", "quiet")},
		{command: "bookmark", action: "list", needsConfig: true, run: cmdBookmark, usage: "nemalo bookmark list [LIBRARY]", summary: "List saved explicit bookmarks.", flags: makeFlagSpecs("library", "config", "json", "quiet")},
		{
			command: "bookmark", action: "save", needsConfig: true, run: cmdBookmark,
			usage:   "nemalo bookmark save [LIBRARY] --asset sha256:HASH (--cursor TOKEN | --representation ID --representation-id sha256:HASH --unit N --text-offset N)",
			summary: "Save one explicit source location from a read cursor or explicit coordinates.",
			flags:   makeFlagSpecs("asset", "cursor", "representation", "representation-id", "unit", "text-offset", "library", "config", "json", "quiet"),
		},
		{command: "bookmark", action: "note", needsConfig: true, run: cmdBookmark, usage: "nemalo bookmark note [LIBRARY] --asset sha256:HASH [--text NOTE]", summary: "Set or clear the reader note on a saved bookmark.", flags: makeFlagSpecs("asset", "text:reader note (max 2000 bytes; empty clears)", "library", "config", "json", "quiet")},
		{command: "bookmark", action: "delete", needsConfig: true, run: cmdBookmark, usage: "nemalo bookmark delete [LIBRARY] --asset sha256:HASH", summary: "Remove one asset's saved bookmark.", flags: makeFlagSpecs("asset", "library", "config", "json", "quiet")},
		{command: "bookmark", action: "export", needsConfig: true, run: cmdBookmark, usage: "nemalo bookmark export [LIBRARY] --output FILE", summary: "Export current bookmarks to a new file outside .nemalo.", flags: makeFlagSpecs("output:new bookmark export file path", "library", "config", "json", "quiet")},
		{command: "bookmark", action: "import", needsConfig: true, run: cmdBookmark, usage: "nemalo bookmark import [LIBRARY] --input FILE [--replace]", summary: "Import bookmarks from an export file.", flags: makeFlagSpecs("input", "replace", "library", "config", "json", "quiet")},
		{command: "bookmark", action: "resume", needsConfig: true, run: cmdBookmark, usage: "nemalo bookmark resume [LIBRARY] --asset sha256:HASH", summary: "Open the saved location when stored bytes still match.", flags: makeFlagSpecs("asset", "library", "config", "json", "quiet")},
		{
			command: "reading-list", action: "add", needsConfig: true, run: cmdReadingList,
			usage:   "nemalo reading-list add LIST --title TITLE [options]",
			summary: "Save an external provider title handoff or local holding to LIST outside .nemalo.",
			flags:   makeFlagSpecs("title", "url", "provider", "catalog-url", "asset", "provenance", "note", "id:optional custom entry ID (1-64 ASCII chars)", "library", "config", "json", "quiet"),
		},
		{
			command: "reading-list", action: "status", needsConfig: true, run: cmdReadingList,
			usage:   "nemalo reading-list status LIST [LIBRARY]",
			summary: "Show offline availability and open actions for entries in LIST.",
			flags:   makeFlagSpecs("library", "config", "json", "quiet"),
		},
		{
			command: "reading-list", action: "open", needsConfig: true, run: cmdReadingList,
			usage:   "nemalo reading-list open LIST [LIBRARY] --id ID [options]",
			summary: "Preview or open a reading-list provider URL or verified local holding copy.",
			flags:   makeFlagSpecs("id:reading list entry ID to open", "app", "apply:open the provider URL or verified local holding copy", "library", "config", "json", "quiet"),
		},
		{
			command: "reading-list", action: "remove", needsConfig: true, run: cmdReadingList,
			usage:   "nemalo reading-list remove LIST --id ID",
			summary: "Remove one entry by ID from LIST.",
			flags:   makeFlagSpecs("id:reading list entry ID to remove", "library", "config", "json", "quiet"),
		},
		{
			command: "notes", action: "import", needsConfig: true, run: cmdNotes,
			usage:   "nemalo notes import --input FILE --output NOTES_FILE [LIBRARY]",
			summary: "Preview or import exported reading notes outside .nemalo.",
			flags:   makeFlagSpecs("input:exported notes JSON file (Libby reading journey, KOReader JSON, or nemalo-reading-notes/1)", "output:notes file path outside .nemalo", "apply:record the previewed notes batch", "plan", "library", "config", "json", "quiet"),
		},
		{
			command: "notes", action: "list", needsConfig: true, run: cmdNotes,
			usage:   "nemalo notes list NOTES_FILE [LIBRARY]",
			summary: "Show saved reading-note batches and corroborated local holdings offline.",
			flags:   makeFlagSpecs("library", "config", "json", "quiet"),
		},
		{
			command: "notes", action: "remove", needsConfig: true, run: cmdNotes,
			usage:   "nemalo notes remove NOTES_FILE --batch BATCH_ID",
			summary: "Remove one imported reading-note batch from NOTES_FILE.",
			flags:   makeFlagSpecs("batch", "library", "config", "json", "quiet"),
		},
	}
}

func librarySpecs() []cmdSpec {
	return []cmdSpec{
		{command: "library", action: "init", needsConfig: true, run: cmdLibraryInitStatus, usage: "nemalo library init [DIRECTORY]", summary: "Initialize local control state in an existing explicit folder.", flags: makeFlagSpecs("library", "config", "json", "quiet")},
		{command: "library", action: "status", needsConfig: true, run: cmdLibraryInitStatus, usage: "nemalo library status [DIRECTORY]", summary: "Read control identity and journal state without creating files.", flags: makeFlagSpecs("library", "config", "json", "quiet")},
		{command: "library", action: "import", needsConfig: true, run: cmdLibraryImport, usage: "nemalo library import [LIBRARY] SOURCE [--apply [--plan DIGEST]] [--scan]", summary: "Assess and optionally store one book, audio file, or intake packet.", flags: makeFlagSpecs("apply", "plan", "scan", "library", "config", "json", "quiet")},
		{command: "library", action: "ingest", needsConfig: true, run: cmdLibraryIngest, usage: "nemalo library ingest [LIBRARY] FOLDER [--apply] [--scan]", summary: "Import all supported files, packets, and archive members from a folder.", flags: makeFlagSpecs("apply", "scan", "library", "config", "json", "quiet")},
		{
			command: "library", action: "list", needsConfig: true, run: cmdLibraryList,
			usage:   "nemalo library list [CATALOG|LIBRARY] [options]",
			summary: "Browse a snapshot catalog or managed library holdings.",
			flags: makeFlagSpecs(
				"query:literal metadata/path/hash filter (0-1000 bytes)",
				"format", "status", "language",
				"limit:page size (1-100, default 10)",
				"offset:result offset (0-100000, default 0)",
				"library", "config", "json", "quiet",
			),
		},
		{command: "library", action: "recordings", needsConfig: true, run: cmdLibraryRecordings, usage: "nemalo library recordings [LIBRARY] [--source archive:ITEM]", summary: "List held audiobook recordings in declared track order.", flags: makeFlagSpecs("source:optional archive:ITEM filter to verify and index tracks", "library", "config", "json", "quiet")},
		{command: "library", action: "narration", needsConfig: true, run: cmdLibraryNarration, usage: "nemalo library narration [LIBRARY] --declaration FILE|--retract ID [options]", summary: "Preview or record an explicit user narration declaration or withdrawal.", flags: makeFlagSpecs("declaration", "retract", "apply", "plan", "library", "config", "json", "quiet")},
		{
			command: "library", action: "related", needsConfig: true, run: cmdLibraryRelated,
			usage:   "nemalo library related [LIBRARY] [--asset sha256:HASH] [--limit N] [--offset N]",
			summary: "Group holdings sharing declared identifiers, narrations, or source items.",
			flags:   makeFlagSpecs("asset", "limit:page size (1-200, default 10)", "offset:result offset (0 or more, default 0)", "library", "config", "json", "quiet"),
		},
		{command: "library", action: "citation", needsConfig: true, run: cmdLibraryCitation, usage: "nemalo library citation [LIBRARY] --asset sha256:HASH [--format csl|bibtex|ris] [--package] [--json]", summary: "Export recorded citation metadata (and optional verified EPUB or PDF package declarations) as CSL-JSON, BibTeX, or RIS.", flags: makeFlagSpecs("asset", "format:citation format: csl (default), bibtex, or ris", "package", "library", "config", "json", "quiet")},
		{command: "library", action: "evidence-check", needsConfig: true, run: cmdLibraryEvidenceCheck, usage: "nemalo library evidence-check [LIBRARY] --ref TOKEN [--ref TOKEN ...]", summary: "Check 1-100 evidence references against committed library journals without opening stored bytes.", flags: makeFlagSpecs("ref", "library", "config", "json", "quiet")},
		{command: "library", action: "compact", needsConfig: true, run: cmdLibraryCompact, usage: "nemalo library compact [LIBRARY] [--apply --plan DIGEST]", summary: "Preview or atomically compact committed holdings/operations journals and upgrade capacity to schema v2.", flags: makeFlagSpecs("apply", "plan", "library", "config", "json", "quiet")},
		{command: "library", action: "cleanup", needsConfig: true, run: cmdLibraryCleanup, usage: "nemalo library cleanup [LIBRARY] FOLDER [--apply --plan DIGEST | --stop]", summary: "Preview or move held sources into the recoverable holding area.", flags: makeFlagSpecs("apply", "plan", "stop", "library", "config", "json", "quiet")},
		{command: "library", action: "restore", needsConfig: true, run: cmdLibraryRestore, usage: "nemalo library restore [LIBRARY] --cleanup ID [--apply | --stop]", summary: "Restore held cleanup files to their original folder without replacing.", flags: makeFlagSpecs("cleanup", "apply", "stop", "library", "config", "json", "quiet")},
		{command: "library", action: "purge", needsConfig: true, run: cmdLibraryPurge, usage: "nemalo library purge [LIBRARY] --cleanup ID [--apply --plan DIGEST | --stop]", summary: "Preview or permanently remove held cleanup copies still verified in the library.", flags: makeFlagSpecs("cleanup", "apply", "plan", "stop", "library", "config", "json", "quiet")},
		{command: "library", action: "rescan", needsConfig: true, run: cmdLibraryRescan, usage: "nemalo library rescan [LIBRARY] [--apply]", summary: "Scan review holdings lacking usable scan evidence and record each finished batch.", flags: makeFlagSpecs("apply", "library", "config", "json", "quiet")},
		{command: "library", action: "open", needsConfig: true, run: cmdLibraryOpenExport, usage: "nemalo library open [LIBRARY] --asset sha256:HASH [--app APPLICATION]", summary: "Open a verified read-only copy in an external reader or player.", flags: makeFlagSpecs("asset", "app", "library", "config", "json", "quiet")},
		{command: "library", action: "export", needsConfig: true, run: cmdLibraryOpenExport, usage: "nemalo library export [LIBRARY] --asset sha256:HASH --output DIRECTORY", summary: "Export one verified holding copy without overwriting.", flags: makeFlagSpecs("asset", "output:destination directory outside .nemalo", "library", "config", "json", "quiet")},
		{
			command: "library", action: "audit", needsConfig: true, run: cmdLibraryAudit,
			usage:   "nemalo library audit [CATALOG|LIBRARY] [--root DIRECTORY]",
			summary: "Verify managed library holdings or audit a snapshot catalog against an explicit root.",
			flags:   makeFlagSpecs("root:explicit audit root (required for snapshot catalogs)", "max-entries", "max-depth", "max-file-bytes", "max-total-bytes", "library", "config", "json", "quiet"),
		},
		{command: "library", action: "check", needsConfig: true, run: cmdLibraryCheck, usage: "nemalo library check [LIBRARY] [--after sha256:HASH]", summary: "Verify stored bytes, held copies, untracked files, and pending operations read-only.", flags: makeFlagSpecs("after", "library", "config", "json", "quiet")},
		{
			command: "library", action: "snapshot", needsConfig: true, run: cmdLibrarySnapshot,
			usage:   "nemalo library snapshot DIRECTORY --output FILE [options]",
			summary: "Save a portable byte-identity catalog snapshot outside DIRECTORY.",
			flags:   makeFlagSpecs("output:new snapshot JSON path outside DIRECTORY", "assess", "max-entries", "max-depth", "max-file-bytes", "max-total-bytes", "config", "json", "quiet"),
		},
	}
}

func toolSpecs() []cmdSpec {
	return []cmdSpec{
		{
			command: "inspect", needsConfig: true, run: cmdInspect,
			usage:   "nemalo inspect DIRECTORY [options]",
			summary: "Read-only inventory of an explicitly selected folder.",
			flags:   makeFlagSpecs("hashes", "par2", "verify-par2", "max-entries", "max-depth", "max-file-bytes", "max-total-bytes", "config", "json", "quiet"),
			notes:   "Inventory reads no file bodies by default and never extracts archives or scans for malware. --verify-par2 requires --par2 and verifies companion files read-only without repairing.",
		},
		{
			command: "check", needsConfig: true, run: cmdCheck,
			usage:   "nemalo check FILE [options]",
			summary: "Bounded file health assessment without rendering or executing content.",
			flags:   makeFlagSpecs("scan", "epubcheck", "decode", "expected-bytes", "expected-sha256", "config", "json", "quiet"),
			notes:   "--scan is recommended for a file you did not produce. Missing or failed scans never mean clean.",
		},
		{
			command: "doctor", needsConfig: true, run: cmdDoctor,
			usage:   "nemalo doctor [options]",
			summary: "Report release, paths, configuration, recommended scanner, and optional tools offline.",
			flags:   makeFlagSpecs("config", "library", "review", "json", "quiet"),
		},
		{
			command: "tui", needsConfig: true, run: cmdTUI,
			usage:   "nemalo tui [--plain] [--theme MODE] [--library DIRECTORY] [--review DIRECTORY] [--catalog FILE] [--config FILE]",
			summary: "Open the interactive terminal interface.",
			flags:   makeFlagSpecs("plain", "theme", "library", "review", "catalog", "config"),
		},
		{
			command: "mcp", action: "serve", needsConfig: true, run: cmdMCPServe,
			usage:   "nemalo mcp serve [--scope DIRECTORY] [options]",
			summary: "Serve scoped MCP tools over stdio; read-only by default.",
			flags:   makeFlagSpecs("scope", "allow-network", "no-network", "allow-write", "allow-decode", "transport", "library", "review", "config"),
		},
		{
			command: "rpc", needsConfig: true, run: cmdRPC,
			usage:   "nemalo rpc [--transport stdio] [--allow-network | --no-network] [options]",
			summary: "Serve local newline-delimited JSON-RPC 2.0 over stdio for native desktop shells.",
			flags:   makeFlagSpecs("transport:RPC transport (stdio)", "allow-network:enable RPC network discovery and acquisition", "no-network:disable RPC network discovery and acquisition", "library", "review", "catalog", "theme", "config"),
			notes:   "Opens no TCP ports and exits cleanly on stdin EOF. Routes every operation through the shared Go application services.",
		},
		{
			command: "jobs", action: "snapshot", needsConfig: true, run: cmdJobsSnapshot,
			usage:   "nemalo jobs snapshot [LIBRARY] [--limit N]",
			summary: "Passively observe recorded jobs bound to LIBRARY without mutating state.",
			flags:   makeFlagSpecs("limit:max jobs to list (1-100, default 20)", "library", "config", "json", "quiet"),
		},
		{command: "jobs", action: "list", needsConfig: true, run: cmdJobsStore, usage: "nemalo jobs list", summary: "List durable jobs started by MCP servers.", flags: makeFlagSpecs("config", "json", "quiet")},
		{command: "jobs", action: "get", needsConfig: true, run: cmdJobsStore, usage: "nemalo jobs get JOB_ID", summary: "Show one durable job's status, progress, and result or error.", flags: makeFlagSpecs("config", "json", "quiet")},
		{command: "jobs", action: "cancel", needsConfig: true, run: cmdJobsStore, usage: "nemalo jobs cancel JOB_ID", summary: "Request cancellation of a running durable job.", flags: makeFlagSpecs("config", "json", "quiet")},
		{command: "version", needsConfig: false, run: cmdVersion, usage: "nemalo version [--json]", summary: "Show this release, build commit, Go version, platform, and release page offline.", flags: makeFlagSpecs("json", "quiet")},
		{
			command: "update", needsConfig: false, run: cmdUpdate,
			usage:   "nemalo update [--check | --rollback | --version TAG] [--trust-bundle FILE] [--json]",
			summary: "Check for, install after SHA256SUMS (and optional ML-DSA) verification, or roll back a published release.",
			flags:   makeFlagSpecs("check", "rollback", "version", "trust-bundle", "json", "quiet"),
		},
	}
}
