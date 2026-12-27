package cli

import (
	"flag"
	"fmt"
	"strings"

	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/inventory"
	"github.com/blisspixel/nemalo/internal/reader"
)

// flagSpec describes one CLI flag in one place, generating both its FlagSet
// binding and its help entry.
type flagSpec struct {
	name  string
	arg   string
	usage string
}

// flagValues holds all parsed flag values for a single command invocation.
type flagValues struct {
	jsonMode          bool
	quiet             bool
	configFile        string
	libraryDir        string
	review            string
	catalogPath       string
	plain             bool
	theme             string
	updateCheck       bool
	updateRollback    bool
	updateVersion     string
	updateTrustBundle string
	limit             int
	offset            int
	source            string
	sortOrder         string
	listFiles         bool
	listEditions      bool
	output            string
	sourceFile        string
	query             string
	format            string
	holdingStatus     string
	languageFilter    string
	auditRoot         string
	assess            bool
	apply             bool
	citePackage       bool
	noScan            bool
	scopes            multiFlag
	holdings          multiFlag
	evidenceRefs      multiFlag
	collectionFile    string
	allowNetwork      bool
	noNetwork         bool
	allowWrite        bool
	allowDecode       bool
	transport         string
	application       string
	onDetection       string
	recordingFormat   string
	findText          string
	planDigest        string
	entryID           string
	entryTitle        string
	entryProvider     string
	entryURL          string
	catalogURL        string
	entryProvenance   string
	entryNote         string
	batchID           string
	narrationFile     string
	retractNarration  string
	cleanupID         string
	checkAfter        string
	stop              bool
	resume            bool
	maxRecording      int64
	speed             bool
	guided            bool
	speak             bool
	rate              int
	contentRequest    content.Request
	representationID  string
	bookmarkInput     string
	replaceBookmarks  bool
	packet            int
	pcmSample         int64
	checkOptions      assessment.Options
	limits            inventory.Limits
}

func newFlagValues(env func(string) string) *flagValues {
	cfg := ""
	if env != nil {
		cfg = env("NEMALO_CONFIG")
	}
	return &flagValues{
		configFile:     cfg,
		limit:          10,
		source:         "openlibrary",
		sortOrder:      discovery.OrderRelevance,
		format:         "all",
		holdingStatus:  "all",
		transport:      "stdio",
		onDetection:    "quarantine",
		maxRecording:   4 << 30,
		rate:           reader.DefaultRate,
		contentRequest: content.Request{SchemaVersion: 1, MaxBytes: 4096},
		limits:         inventory.Defaults(),
	}
}

// defaultFlagSpecs defines canonical help metadata for each flag name. Commands
// may override usage text when a flag has a command-specific meaning or range.
var defaultFlagSpecs = map[string]flagSpec{
	"json":                {name: "json", usage: "structured JSON output"},
	"quiet":               {name: "quiet", usage: "omit repeated standing limitation and rights notices (-q)"},
	"after":               {name: "after", arg: "sha256:HASH", usage: "resume read-only check after this holding asset ID"},
	"config":              {name: "config", arg: "FILE", usage: "configuration file (default from platform path or NEMALO_CONFIG)"},
	"library":             {name: "library", arg: "DIRECTORY", usage: "library directory (overrides NEMALO_LIBRARY and config.json)"},
	"review":              {name: "review", arg: "DIRECTORY", usage: "review directory (overrides NEMALO_REVIEW and config.json)"},
	"catalog":             {name: "catalog", arg: "FILE", usage: "absolute pg_catalog.csv path (or NEMALO_GUTENBERG_CATALOG)"},
	"plain":               {name: "plain", usage: "linear terminal layout without panels"},
	"theme":               {name: "theme", arg: "MODE", usage: "appearance theme: system (default), light, or dark (or NEMALO_THEME)"},
	"check":               {name: "check", usage: "report whether a newer release is published"},
	"rollback":            {name: "rollback", usage: "restore the retained previous executable"},
	"version":             {name: "version", arg: "TAG", usage: "published release tag to install"},
	"trust-bundle":        {name: "trust-bundle", arg: "FILE", usage: "offline PQ ML-DSA trust bundle for optional owner-signature verification"},
	"limit":               {name: "limit", arg: "N", usage: "maximum results to return (default 10)"},
	"offset":              {name: "offset", arg: "N", usage: "zero-based result offset (default 0)"},
	"source":              {name: "source", arg: "NAME", usage: "source name or filter"},
	"sort":                {name: "sort", arg: "ORDER", usage: "relevance (default), identifier (Archive/Gutenberg), downloads (Archive)"},
	"files":               {name: "files", usage: "fetch one Gutenberg bibliographic record and list EPUB files"},
	"editions":            {name: "editions", usage: "list one page of editions for an Open Library work"},
	"output":              {name: "output", arg: "PATH", usage: "output file or directory path"},
	"file":                {name: "file", arg: "NAME", usage: "exact source file name from evaluate"},
	"query":               {name: "query", arg: "TEXT", usage: "query text (1-1000 bytes)"},
	"format":              {name: "format", arg: "FMT", usage: "all (default), epub, pdf, mp3, m4b, or m4a"},
	"status":              {name: "status", arg: "STATUS", usage: "all (default), checked, or review"},
	"language":            {name: "language", arg: "TAG", usage: "base language tag filter (managed library only, e.g. en)"},
	"root":                {name: "root", arg: "DIRECTORY", usage: "explicit source root (optional for a managed library directory)"},
	"assess":              {name: "assess", usage: "include local health facts without antivirus"},
	"apply":               {name: "apply", usage: "perform the previewed write operation"},
	"no-scan":             {name: "no-scan", usage: "skip the post-download antivirus scan"},
	"scope":               {name: "scope", arg: "DIRECTORY", usage: "directory MCP tools may access (repeatable)"},
	"holding":             {name: "holding", arg: "sha256:HASH", usage: "exact holding asset ID to search (repeatable)"},
	"collection":          {name: "collection", arg: "FILE", usage: "collection file whose resolved holdings are searched"},
	"allow-network":       {name: "allow-network", usage: "force MCP catalog tools on (and acquisition_start with --allow-write)"},
	"no-network":          {name: "no-network", usage: "disable MCP catalog tools and acquisition_start"},
	"allow-write":         {name: "allow-write", usage: "enable MCP import preview/apply and durable jobs tools"},
	"allow-decode":        {name: "allow-decode", usage: "enable explicit MCP content_decode_units/read over installed FFmpeg"},
	"transport":           {name: "transport", arg: "NAME", usage: "MCP transport (stdio)"},
	"app":                 {name: "app", arg: "APPLICATION", usage: "reader or player executable to open a verified copy"},
	"on-detection":        {name: "on-detection", arg: "ACTION", usage: "quarantine (default) or delete a detected download"},
	"recording":           {name: "recording", arg: "FORMAT", usage: "declared recording format from evaluate to acquire whole"},
	"text":                {name: "text", arg: "TEXT", usage: "exact text (1-1000 bytes) or bookmark note"},
	"match":               {name: "match", arg: "MODE", usage: "locate matching mode: exact (default) or normalized"},
	"plan":                {name: "plan", arg: "DIGEST", usage: "plan digest from the reviewed preview"},
	"declaration":         {name: "declaration", arg: "FILE", usage: "explicit narration declaration JSON file"},
	"retract":             {name: "retract", arg: "ID", usage: "narration declaration ID to withdraw"},
	"cleanup":             {name: "cleanup", arg: "ID", usage: "cleanup ID (cleanup:HEX)"},
	"stop":                {name: "stop", usage: "close a pending operation that cannot finish"},
	"resume":              {name: "resume", usage: "continue an interrupted transfer or recording"},
	"max-recording-bytes": {name: "max-recording-bytes", arg: "N", usage: "declared recording size budget (default 4 GiB, max 16 GiB)"},
	"speed":               {name: "speed", usage: "read one word at a time, starting paused"},
	"guided":              {name: "guided", usage: "read full pages with a paced word highlight, starting paused"},
	"speak":               {name: "speak", usage: "read full pages aloud with offline synthesized speech, starting paused"},
	"rate":                {name: "rate", arg: "WPM", usage: "paced reading rate in words per minute (100-1000, default 250)"},
	"asset":               {name: "asset", arg: "sha256:HASH", usage: "exact catalog or library asset ID"},
	"unit":                {name: "unit", arg: "N", usage: "zero-based unit, page, or entry index (0-9999, default 0)"},
	"text-offset":         {name: "text-offset", arg: "N", usage: "zero-based UTF-8 byte offset (0-8388608, default 0)"},
	"max-bytes":           {name: "max-bytes", arg: "N", usage: "returned chunk byte limit (4-65536, default 4096)"},
	"cursor":              {name: "cursor", arg: "TOKEN", usage: "source-bound continuation or reference token (max 2048 bytes)"},
	"units":               {name: "units", arg: "MODE", usage: "units manifest in read output: all (default), selected, or none"},
	"cross-units":         {name: "cross-units", usage: "continue text read across consecutive readable units up to --max-bytes"},
	"end-at":              {name: "end-at", arg: "MODE", usage: "stop mid-unit chunks cleanly: break"},
	"representation":      {name: "representation", arg: "ID", usage: "content representation (default epub-text/2; cursor keeps its own)"},
	"part":                {name: "part", arg: "ID", usage: "exact structured part ID (epub-structure/1 or epub-source/1)"},
	"navigation":          {name: "navigation", arg: "SOURCE", usage: "epub-nav/1 source: nav-doc or ncx"},
	"label":               {name: "label", arg: "LABEL", usage: "exact declared page label for epub-page-list/1"},
	"evidence":            {name: "evidence", usage: "attach source-bound evidence to a managed content read"},
	"evidence-reference":  {name: "evidence-reference", arg: "TOKEN", usage: "compare this read with an earlier evidence reference"},
	"ref":                 {name: "ref", arg: "TOKEN", usage: "evidence reference token to check (repeatable, 1-100)"},
	"package":             {name: "package", usage: "verify stored EPUB or PDF bytes and project declared creators, issued date, publisher, or accessibility metadata"},
	"representation-id":   {name: "representation-id", arg: "sha256:HASH", usage: "observed representation identity for bookmark save"},
	"input":               {name: "input", arg: "FILE", usage: "bookmark export JSON file to import"},
	"replace":             {name: "replace", usage: "replace differing bookmark locations on import"},
	"sample":              {name: "sample", arg: "N", usage: "encoded start sample for mpeg-audio/1 (0-1099511627776)"},
	"packet":              {name: "packet", arg: "N", usage: "zero-based original packet for mp4-audio/2 (0-7999999)"},
	"pcm-sample":          {name: "pcm-sample", arg: "N", usage: "zero-based decoded sample for mp4-pcm/1"},
	"scan":                {name: "scan", usage: "invoke installed antivirus (Defender on Windows, ClamAV elsewhere)"},
	"epubcheck":           {name: "epubcheck", usage: "run installed EPUBCheck on an EPUB snapshot"},
	"decode":              {name: "decode", usage: "explicitly decode audio with installed FFmpeg"},
	"expected-bytes":      {name: "expected-bytes", arg: "N", usage: "known expected file size in bytes"},
	"expected-sha256":     {name: "expected-sha256", arg: "HASH", usage: "known expected 64-hex SHA-256"},
	"hashes":              {name: "hashes", usage: "compute SHA-256 hashes of eligible regular files"},
	"par2":                {name: "par2", usage: "probe regular files and read bounded PAR2 packet metadata"},
	"verify-par2":         {name: "verify-par2", usage: "read-only verify companion files against PAR2 MD5 and IFSC slice checksums (requires --par2)"},
	"id":                  {name: "id", arg: "ID", usage: "reading list entry identifier"},
	"batch":               {name: "batch", arg: "ID", usage: "notes batch identifier (notes:HEX)"},
	"title":               {name: "title", arg: "TITLE", usage: "reading list title (one line, 1-500 bytes)"},
	"provider":            {name: "provider", arg: "NAME", usage: "external provider: libby, palace, or library_catalog"},
	"url":                 {name: "url", arg: "URL", usage: "explicit https:// title or catalog handoff URL"},
	"catalog-url":         {name: "catalog-url", arg: "URL", usage: "optional https:// library catalog URL for provider handoffs"},
	"provenance":          {name: "provenance", arg: "TEXT", usage: "optional origin or library note (max 500 bytes)"},
	"note":                {name: "note", arg: "TEXT", usage: "optional reader note (max 2000 bytes)"},
	"max-entries":         {name: "max-entries", arg: "N", usage: "inventory entry limit (1-100000, default 10000)"},
	"max-depth":           {name: "max-depth", arg: "N", usage: "inventory directory depth limit (1-256, default 32)"},
	"max-file-bytes":      {name: "max-file-bytes", arg: "N", usage: "per-file byte limit (default 268435456)"},
	"max-total-bytes":     {name: "max-total-bytes", arg: "N", usage: "total byte limit (default 1073741824)"},
}

// bindFlag registers exactly one flag onto fs bound to v.
func bindFlag(fs *flag.FlagSet, v *flagValues, spec flagSpec) {
	if bindCoreFlag(fs, v, spec) || bindContentFlag(fs, v, spec) {
		return
	}
	panic(fmt.Sprintf("unknown flag spec %q", spec.name))
}

func bindCoreFlag(fs *flag.FlagSet, v *flagValues, spec flagSpec) bool {
	switch spec.name {
	case "json":
		fs.BoolVar(&v.jsonMode, "json", false, spec.usage)
	case "quiet":
		fs.BoolVar(&v.quiet, "quiet", false, spec.usage)
	case "config":
		fs.StringVar(&v.configFile, "config", v.configFile, spec.usage)
	case "library":
		fs.StringVar(&v.libraryDir, "library", "", spec.usage)
	case "review":
		fs.StringVar(&v.review, "review", "", spec.usage)
	case "catalog":
		fs.StringVar(&v.catalogPath, "catalog", "", spec.usage)
	case "plain":
		fs.BoolVar(&v.plain, "plain", false, spec.usage)
	case "theme":
		fs.StringVar(&v.theme, "theme", "", spec.usage)
	case "check":
		fs.BoolVar(&v.updateCheck, "check", false, spec.usage)
	case "rollback":
		fs.BoolVar(&v.updateRollback, "rollback", false, spec.usage)
	case "version":
		fs.StringVar(&v.updateVersion, "version", "", spec.usage)
	case "trust-bundle":
		fs.StringVar(&v.updateTrustBundle, "trust-bundle", "", spec.usage)
	case "limit":
		fs.IntVar(&v.limit, "limit", v.limit, spec.usage)
	case "offset":
		fs.IntVar(&v.offset, "offset", 0, spec.usage)
	case "source":
		fs.StringVar(&v.source, "source", v.source, spec.usage)
	case "sort":
		fs.StringVar(&v.sortOrder, "sort", v.sortOrder, spec.usage)
	case "files":
		fs.BoolVar(&v.listFiles, "files", false, spec.usage)
	case "editions":
		fs.BoolVar(&v.listEditions, "editions", false, spec.usage)
	case "output":
		fs.StringVar(&v.output, "output", "", spec.usage)
	case "file":
		fs.StringVar(&v.sourceFile, "file", "", spec.usage)
	case "query":
		fs.StringVar(&v.query, "query", "", spec.usage)
	case "format":
		fs.StringVar(&v.format, "format", v.format, spec.usage)
	case "status":
		fs.StringVar(&v.holdingStatus, "status", v.holdingStatus, spec.usage)
	case "language":
		fs.StringVar(&v.languageFilter, "language", "", spec.usage)
	case "root":
		fs.StringVar(&v.auditRoot, "root", "", spec.usage)
	case "assess":
		fs.BoolVar(&v.assess, "assess", false, spec.usage)
	case "apply":
		fs.BoolVar(&v.apply, "apply", false, spec.usage)
	case "package":
		fs.BoolVar(&v.citePackage, "package", false, spec.usage)
	case "no-scan":
		fs.BoolVar(&v.noScan, "no-scan", false, spec.usage)
	case "scope":
		fs.Var(&v.scopes, "scope", spec.usage)
	case "holding":
		fs.Var(&v.holdings, "holding", spec.usage)
	case "ref":
		fs.Var(&v.evidenceRefs, "ref", spec.usage)
	case "collection":
		fs.StringVar(&v.collectionFile, "collection", "", spec.usage)
	case "allow-network":
		fs.BoolVar(&v.allowNetwork, "allow-network", false, spec.usage)
	case "no-network":
		fs.BoolVar(&v.noNetwork, "no-network", false, spec.usage)
	case "allow-write":
		fs.BoolVar(&v.allowWrite, "allow-write", false, spec.usage)
	case "allow-decode":
		fs.BoolVar(&v.allowDecode, "allow-decode", false, spec.usage)
	case "transport":
		fs.StringVar(&v.transport, "transport", v.transport, spec.usage)
	case "app":
		fs.StringVar(&v.application, "app", "", spec.usage)
	case "on-detection":
		fs.StringVar(&v.onDetection, "on-detection", v.onDetection, spec.usage)
	case "recording":
		fs.StringVar(&v.recordingFormat, "recording", "", spec.usage)
	case "text":
		fs.StringVar(&v.findText, "text", "", spec.usage)
	case "plan":
		fs.StringVar(&v.planDigest, "plan", "", spec.usage)
	case "declaration":
		fs.StringVar(&v.narrationFile, "declaration", "", spec.usage)
	case "retract":
		fs.StringVar(&v.retractNarration, "retract", "", spec.usage)
	case "cleanup":
		fs.StringVar(&v.cleanupID, "cleanup", "", spec.usage)
	case "after":
		fs.StringVar(&v.checkAfter, "after", "", spec.usage)
	case "stop":
		fs.BoolVar(&v.stop, "stop", false, spec.usage)
	case "resume":
		fs.BoolVar(&v.resume, "resume", false, spec.usage)
	case "max-recording-bytes":
		fs.Int64Var(&v.maxRecording, "max-recording-bytes", v.maxRecording, spec.usage)
	default:
		return false
	}
	return true
}

func bindContentFlag(fs *flag.FlagSet, v *flagValues, spec flagSpec) bool {
	switch spec.name {
	case "speed":
		fs.BoolVar(&v.speed, "speed", false, spec.usage)
	case "guided":
		fs.BoolVar(&v.guided, "guided", false, spec.usage)
	case "speak":
		fs.BoolVar(&v.speak, "speak", false, spec.usage)
	case "rate":
		fs.IntVar(&v.rate, "rate", v.rate, spec.usage)
	case "asset":
		fs.StringVar(&v.contentRequest.AssetID, "asset", "", spec.usage)
	case "unit":
		fs.IntVar(&v.contentRequest.Unit, "unit", 0, spec.usage)
	case "text-offset":
		fs.IntVar(&v.contentRequest.Offset, "text-offset", 0, spec.usage)
	case "max-bytes":
		fs.IntVar(&v.contentRequest.MaxBytes, "max-bytes", 4096, spec.usage)
	case "cursor":
		fs.StringVar(&v.contentRequest.Cursor, "cursor", "", spec.usage)
	case "units":
		fs.StringVar(&v.contentRequest.UnitsMode, "units", "", spec.usage)
	case "cross-units":
		fs.BoolVar(&v.contentRequest.CrossUnits, "cross-units", false, spec.usage)
	case "end-at":
		fs.StringVar(&v.contentRequest.EndAt, "end-at", "", spec.usage)
	case "representation":
		fs.StringVar(&v.contentRequest.Representation, "representation", "", spec.usage)
	case "part":
		fs.StringVar(&v.contentRequest.Part, "part", "", spec.usage)
	case "navigation":
		fs.StringVar(&v.contentRequest.Navigation, "navigation", "", spec.usage)
	case "label":
		fs.StringVar(&v.contentRequest.Label, "label", "", spec.usage)
	case "match":
		fs.StringVar(&v.contentRequest.MatchMode, "match", "", spec.usage)
	case "evidence":
		fs.BoolVar(&v.contentRequest.Evidence, "evidence", false, spec.usage)
	case "evidence-reference":
		fs.StringVar(&v.contentRequest.EvidenceReference, "evidence-reference", "", spec.usage)
	case "representation-id":
		fs.StringVar(&v.representationID, "representation-id", "", spec.usage)
	case "input":
		fs.StringVar(&v.bookmarkInput, "input", "", spec.usage)
	case "replace":
		fs.BoolVar(&v.replaceBookmarks, "replace", false, spec.usage)
	case "sample":
		fs.Int64Var(&v.contentRequest.Sample, "sample", 0, spec.usage)
	case "packet":
		fs.IntVar(&v.packet, "packet", 0, spec.usage)
	case "pcm-sample":
		fs.Int64Var(&v.pcmSample, "pcm-sample", 0, spec.usage)
	case "scan":
		fs.BoolVar(&v.checkOptions.Scan, "scan", false, spec.usage)
	case "epubcheck":
		fs.BoolVar(&v.checkOptions.EPUBCheck, "epubcheck", false, spec.usage)
	case "decode":
		fs.BoolVar(&v.checkOptions.Decode, "decode", false, spec.usage)
	case "expected-bytes":
		fs.Int64Var(&v.checkOptions.ExpectedBytes, "expected-bytes", 0, spec.usage)
	case "expected-sha256":
		fs.StringVar(&v.checkOptions.ExpectedSHA256, "expected-sha256", "", spec.usage)
	case "hashes":
		fs.BoolVar(&v.limits.Hashes, "hashes", false, spec.usage)
	case "par2":
		fs.BoolVar(&v.limits.PAR2, "par2", false, spec.usage)
	case "verify-par2":
		fs.BoolVar(&v.limits.VerifyPAR2, "verify-par2", false, spec.usage)
	case "id":
		fs.StringVar(&v.entryID, "id", "", spec.usage)
	case "batch":
		fs.StringVar(&v.batchID, "batch", "", spec.usage)
	case "title":
		fs.StringVar(&v.entryTitle, "title", "", spec.usage)
	case "provider":
		fs.StringVar(&v.entryProvider, "provider", "", spec.usage)
	case "url":
		fs.StringVar(&v.entryURL, "url", "", spec.usage)
	case "catalog-url":
		fs.StringVar(&v.catalogURL, "catalog-url", "", spec.usage)
	case "provenance":
		fs.StringVar(&v.entryProvenance, "provenance", "", spec.usage)
	case "note":
		fs.StringVar(&v.entryNote, "note", "", spec.usage)
	case "max-entries":
		fs.IntVar(&v.limits.Entries, "max-entries", v.limits.Entries, spec.usage)
	case "max-depth":
		fs.IntVar(&v.limits.Depth, "max-depth", v.limits.Depth, spec.usage)
	case "max-file-bytes":
		fs.Int64Var(&v.limits.FileBytes, "max-file-bytes", v.limits.FileBytes, spec.usage)
	case "max-total-bytes":
		fs.Int64Var(&v.limits.TotalBytes, "max-total-bytes", v.limits.TotalBytes, spec.usage)
	default:
		return false
	}
	return true
}

func makeFlagSpecs(names ...string) []flagSpec {
	out := make([]flagSpec, 0, len(names))
	for _, item := range names {
		// Allow inline "name:custom usage" overrides per command.
		name, custom, hasCustom := strings.Cut(item, ":")
		spec, ok := defaultFlagSpecs[name]
		if !ok {
			panic(fmt.Sprintf("unknown default flag %q", name))
		}
		if hasCustom {
			spec.usage = custom
		}
		out = append(out, spec)
	}
	return out
}

func flagOptionHead(s flagSpec) string {
	head := "--" + s.name
	if s.arg != "" {
		head += " " + s.arg
	}
	return head
}

func formatFlagOptionWidth(s flagSpec, width int) string {
	return fmt.Sprintf("  %-*s %s", width, flagOptionHead(s), s.usage)
}
