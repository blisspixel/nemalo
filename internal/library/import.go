package library

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/blisspixel/nemalo/internal/assessment"
	"github.com/blisspixel/nemalo/internal/safeio"
	"github.com/blisspixel/nemalo/internal/scanner"
)

// ImportRequest copies one explicit file or completed intake packet into an
// initialized library. Without Apply it only assesses and reports the plan.
type ImportRequest struct {
	Library string
	Source  string
	Scan    bool
	Apply   bool
	Scanner assessment.Scanner
	// Label, when set, names an archive member as "ARCHIVE!/MEMBER". The source
	// is then a private staging copy; the label is what provenance records and
	// what an interrupted import is resumed by, because staging is temporary.
	Label string
	// Plan, when set, is the plan digest of a preview. Apply then writes only
	// when the source, its assessment, and the library still give that plan.
	Plan string
}

// ErrPlanChanged means an apply named a plan that the current source,
// assessment, or library no longer give. The requested plan was not applied. Recovery
// of an earlier rescan is reported separately.
var ErrPlanChanged = errors.New("the source, its assessment, or the library changed since the preview. The plan was not applied. Please preview again")

// ErrNeedsInit means import was asked to use a folder that is not an
// initialized library. Nothing was written.
var ErrNeedsInit = errors.New("library import requires an initialized library; run library init on this explicit directory")

// NotInitialized means a command needed an initialized library and found
// another control state. Directory is the path the caller passed, before
// this package cleans it. Detail keeps that command's own sentence.
type NotInitialized struct {
	Directory string
	Detail    string
}

func (e *NotInitialized) Error() string {
	if e == nil || e.Detail == "" {
		return "library is not initialized"
	}
	return e.Detail
}

// NotAnIntakePacket means a folder has no receipt.json, so it is not an
// acquisition packet. File is the one importable file at the top of the
// folder, or empty when there is not exactly one.
type NotAnIntakePacket struct {
	Folder string
	File   string
}

func (e *NotAnIntakePacket) Error() string {
	return e.Folder + " is not an intake packet: it has no receipt.json"
}

// provenance is the stable name of the import source: the label for an
// archive member, otherwise the absolute source path.
func (r ImportRequest) provenance(source string) string {
	if r.Label != "" {
		return r.Label
	}
	return source
}

// ImportResult is the proposed disposition. Applied reports this import, while
// RecoveredRescan reports completion of a previously authorized operation.
type ImportResult struct {
	SchemaVersion      int        `json:"schema_version"`
	Applied            bool       `json:"applied"`
	ApplyRequested     bool       `json:"apply_requested,omitempty"`
	Resumed            bool       `json:"resumed"`
	AlreadyHeld        bool       `json:"already_held"`
	LibraryID          string     `json:"library_id,omitempty"`
	Library            string     `json:"library"`
	Source             string     `json:"source"`
	SourceKind         string     `json:"source_kind,omitempty"`
	AssetID            string     `json:"asset_id,omitempty"`
	Format             string     `json:"format,omitempty"`
	Bytes              int64      `json:"bytes,omitempty"`
	SHA256             string     `json:"sha256,omitempty"`
	Status             string     `json:"status,omitempty"`
	Reason             string     `json:"reason,omitempty"`
	Path               string     `json:"path,omitempty"`
	Titles             []string   `json:"titles"`
	Languages          []string   `json:"languages"`
	IdentitiesRecorded bool       `json:"identities_recorded,omitempty"`
	IdentifiersOmitted int        `json:"identifiers_omitted,omitempty"`
	Identities         []Identity `json:"identities,omitempty"`
	Antivirus          string     `json:"antivirus,omitempty"`
	Findings           []string   `json:"findings"`
	Limitations        []string   `json:"limitations"`
	Durability         string     `json:"durability"`
	WriteOutcome       string     `json:"write_outcome,omitempty"`
	// Plan is this import's plan digest; pass it back to apply exactly this.
	// ScanRequested is whether this import asked for a scan, which the plan
	// includes, so an apply must repeat the choice.
	Plan          string `json:"plan,omitempty"`
	ScanRequested bool   `json:"scan_requested,omitempty"`
	// SourceEvidence is the normalized incoming declaration. Holding is the
	// actual proposal, including retained provenance and disposition.
	SourceEvidence *Source  `json:"source_evidence,omitempty"`
	Holding        *Holding `json:"holding,omitempty"`
	// RecoveredRescan reports completion of an earlier operation, separately
	// from whether this import was applied or refused.
	RecoveredRescan bool `json:"recovered_rescan,omitempty"`
	// ContentReadability is non-empty when an EPUB exceeds a content-retrieval
	// budget so preview and apply callers see it before attempting content read.
	ContentReadability string `json:"content_readability,omitempty"`
}

type selected struct {
	kind    string
	file    string
	receipt *packetReceipt
}

type packetReceipt struct {
	SchemaVersion int    `json:"schema_version"`
	Complete      bool   `json:"complete"`
	Status        string `json:"status"`
	FinalURL      string `json:"final_url"`
	Antivirus     string `json:"antivirus"`
	// Scan is the acquisition-time scan of the intake bytes, when one ran.
	Scan     *scanner.Result `json:"scan"`
	Transfer struct {
		SHA256 string `json:"sha256"`
		Bytes  int64  `json:"bytes"`
	} `json:"transfer"`
	Intent *struct {
		Request struct {
			SourceID  string           `json:"source_id"`
			File      string           `json:"source_file"`
			Recording *SourceRecording `json:"recording"`
		} `json:"request"`
		Selection struct {
			Titles   []string `json:"titles"`
			Creators []string `json:"creators"`
			Dates    []string `json:"dates"`
			Rights   []string `json:"rights_statements"`
			Licenses []string `json:"declared_license_urls"`
			LibriVox *struct {
				ProjectID string `json:"project_id"`
				Status    string `json:"status"`
				Project   *struct {
					Title       string `json:"title"`
					ArchiveItem string `json:"archive_item"`
				} `json:"project"`
			} `json:"librivox"`
			Identifiers []declaredIdentifier `json:"declared_identifiers"`
		} `json:"selection"`
	} `json:"intent"`
}

type importStage func(string) error

// errStoredObject means the managed file or its parent is not a single regular
// object with the expected bytes. Journals are left unchanged.
var errStoredObject = errors.New("managed asset needs review; stored files were left unchanged")

type storedObject struct {
	present   bool
	exclusive bool
}

// Import write outcome constants distinguish work this invocation actually
// performed from the filesystem's durability capability.
const (
	ImportWritePreview         = "preview"
	ImportWriteNotCompleted    = "not_completed"
	ImportWriteNoOpAlreadyHeld = "no_op_already_held"
	ImportWriteWritten         = "written"
)

// Import preserves the source. Checked status requires passed format checks
// and a completed no-detection scan. The initialization journal is not extended.
func Import(ctx context.Context, request ImportRequest) (ImportResult, error) {
	return importLibrary(ctx, request, nil)
}

func importLibrary(ctx context.Context, request ImportRequest, stage importStage) (result ImportResult, err error) {
	outcome := ImportWritePreview
	if request.Apply {
		outcome = ImportWriteNotCompleted
	}
	result = ImportResult{SchemaVersion: 1, ApplyRequested: request.Apply, Library: request.Library, Source: request.Source, Titles: []string{}, Languages: []string{}, Findings: []string{}, Limitations: importLimitations(), Durability: importDurability(), WriteOutcome: outcome}
	if request.Library == "" || request.Source == "" {
		return result, errors.New("library import requires an initialized library directory and a source file or intake packet")
	}
	libraryRoot, err := filepath.Abs(request.Library)
	if err != nil {
		return result, err
	}
	source, err := filepath.Abs(request.Source)
	if err != nil {
		return result, err
	}
	result.Library, result.Source = libraryRoot, source
	state, err := LibraryStatus(ctx, libraryRoot)
	if err != nil {
		return result, err
	}
	if state.Status != "initialized" {
		return result, ErrNeedsInit
	}
	result.LibraryID = state.LibraryID
	if info, statErr := safeio.Lstat(source); statErr == nil {
		if info.Mode()&os.ModeSymlink != 0 || (info.IsDir() && info.Mode()&os.ModeIrregular != 0) {
			if safeio.Contains(libraryRoot, source) {
				return result, errors.New("import source is a link that resolves inside the library; import source must be outside the library")
			}
			return result, errors.New("import source cannot be a link; import a regular EPUB, PDF, MP3, M4B, or M4A file, or a completed intake packet")
		}
	}
	if safeio.Contains(libraryRoot, source) {
		return result, errors.New("import source must be outside the library")
	}
	selected, err := selectSource(libraryRoot, source)
	if err != nil {
		return result, err
	}
	result.SourceKind = selected.kind
	if sourceTooLong(source) || sourceTooLong(selected.file) {
		return result, errors.New("import source path exceeds the stored record limit")
	}
	if safeio.Contains(libraryRoot, selected.file) || (selected.kind == "packet" && safeio.Contains(libraryRoot, source)) {
		return result, errors.New("import source must be outside the library")
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	if err = ctx.Err(); err != nil {
		return result, err
	}
	if !request.Apply {
		control, _, err := openControl(libraryRoot, false)
		if err != nil {
			return result, err
		}
		defer control.close()
		events, lines, err := lockedManaged(control, state.LibraryID)
		if err != nil {
			return result, err
		}
		if hasPendingCompact(events) {
			return result, errPendingCompact
		}
		if len(events) > 0 && events[len(events)-1].Event == "import_intent" {
			if events[len(events)-1].ImportSourceSHA256 == "" {
				return result, ErrLegacyPendingImport
			}
			return result, pendingError(events[len(events)-1].Source)
		}
		return assessPlan(ctx, result, selected, request, events, lines)
	}
	store, err := safeio.OpenRoot(libraryRoot)
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	control, _, err := openControl(libraryRoot, true)
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, control.close()) }()
	events, lines, err := lockedManaged(control, state.LibraryID)
	if err != nil {
		return result, err
	}
	if hasPendingCompact(events) {
		return result, errPendingCompact
	}
	recoveredRescan := len(events) > 0 && events[len(events)-1].Event == "rescan_intent"
	if events, lines, err = rollForwardRescan(ctx, control, events, lines); err != nil {
		return result, err
	}
	resume := false
	if len(events) > 0 && events[len(events)-1].Event == "import_intent" {
		pending := events[len(events)-1].Source
		if !sameImportSource(pending, request.provenance(source)) {
			return result, pendingError(pending)
		}
		resume = true
	}
	result, err = finish(ctx, control, store, state.LibraryID, events, lines, selected, request, stage, resume)
	result.RecoveredRescan = recoveredRescan
	return result, err
}

func assessPlan(ctx context.Context, result ImportResult, source selected, request ImportRequest, events []operation, lines []Holding) (ImportResult, error) {
	report, err := assessment.Check(ctx, source.file, assessment.Options{Scan: request.Scan}, request.Scanner)
	report = normalizeFormat(report, source.file)
	fillReport(&result, report)
	if result.Format == "acsm" {
		return result, errProtectedACSMStub
	}
	if result.SHA256 == "" {
		if err == nil {
			err = errors.New("assessment incomplete; source unchanged and nothing imported")
		}
		return result, err
	}
	if err = receiptAgrees(source.receipt, result.SHA256, result.Bytes); err != nil {
		return result, err
	}
	current := latestHoldings(lines)[result.AssetID]
	// The writer completes this previously authorized rescan before its own
	// work. Project its disposition here while keeping preview read-only.
	if len(events) > 0 {
		pending := events[len(events)-1]
		if pending.Event == "rescan_intent" && pending.AssetID == current.ID {
			current.Status, current.Reason = pending.Status, pending.Reason
		}
	}
	result, _, err = proposeImport(result, report, source, request, current, nil)
	return result, err
}

func finish(ctx context.Context, control *control, store *os.Root, libraryID string, events []operation, lines []Holding, source selected, request ImportRequest, stage importStage, resume bool) (ImportResult, error) {
	result := ImportResult{SchemaVersion: 1, ApplyRequested: request.Apply, Library: request.Library, Source: request.Source, SourceKind: source.kind, LibraryID: libraryID, Titles: []string{}, Languages: []string{}, Findings: []string{}, Limitations: importLimitations(), Durability: importDurability(), WriteOutcome: ImportWriteNotCompleted, Resumed: resume}
	libraryRoot, err := filepath.Abs(request.Library)
	if err != nil {
		return result, err
	}
	userSource, err := filepath.Abs(request.Source)
	if err != nil {
		return result, err
	}
	if request.Label != "" {
		if len(request.Label) > 4096 || strings.ContainsAny(request.Label, "\x00\r\n") {
			return result, errors.New("archive member label is outside the record limits")
		}
		userSource = request.Label
	}
	result.Library, result.Source = libraryRoot, userSource
	var intent operation
	if resume {
		intent = events[len(events)-1]
		if intent.ImportSourceSHA256 == "" {
			return result, ErrLegacyPendingImport
		}
	}
	report, err := assessment.Check(ctx, source.file, assessment.Options{Scan: request.Scan && !resume}, request.Scanner)
	report = normalizeFormat(report, source.file)
	fillReport(&result, report)
	if result.Format == "acsm" {
		return result, errProtectedACSMStub
	}
	if result.SHA256 == "" {
		if err == nil {
			err = errors.New("assessment incomplete; source unchanged and nothing imported")
		}
		return result, err
	}
	if err = receiptAgrees(source.receipt, result.SHA256, result.Bytes); err != nil {
		return result, err
	}
	current := latestHoldings(lines)[result.AssetID]
	var resumeIntent *operation
	if resume {
		resumeIntent = &intent
	}
	result, proposal, err := proposeImport(result, report, source, request, current, resumeIntent)
	if err != nil {
		return result, err
	}
	holding := proposal.holding
	currentHash, err := canonicalDigest(current)
	if err != nil {
		return result, err
	}
	writeHolding := currentHash != proposal.holdingHash
	if err = prepareStore(ctx, store, holding.Path); err != nil {
		return result, err
	}
	obj, err := inspectStored(ctx, store, holding.Path, holding.Bytes, holding.SHA256)
	if err != nil {
		return result, err
	}
	recorded := !resume && !writeHolding
	if obj.present && obj.exclusive && recorded {
		result.AlreadyHeld, result.Applied, result.WriteOutcome = true, true, ImportWriteNoOpAlreadyHeld
		return result, nil
	}
	if obj.present && !obj.exclusive && recorded {
		if err = materialize(ctx, store, source.file, holding.Path, holding.Bytes, holding.SHA256, stage); err != nil {
			return result, err
		}
		result.AlreadyHeld, result.Applied, result.WriteOutcome = true, true, ImportWriteWritten
		return result, nil
	}
	if !obj.present {
		// Refused before any journal entry, so nothing is left to recover.
		if err = safeio.EnsureSpaceIn(store, holding.Bytes); err != nil {
			return result, err
		}
	}
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if !resume {
		intent = operation{SchemaVersion: control.recordSchemaVersion(), Sequence: nextOpSequence(events), LibraryID: libraryID, OperationID: newStateID("operation"), Event: "import_intent", Source: userSource, AssetID: holding.ID, Format: holding.Format, Bytes: holding.Bytes, Status: holding.Status, Reason: holding.Reason, At: now, ImportSourceSHA256: proposal.sourceHash, ImportHoldingSHA256: proposal.holdingHash}
		if err = reserveNew(control, intent, holding, writeHolding); err != nil {
			return result, err
		}
		if err = appendCanonical(ctx, control, operationsName, control.opsLimit(), intent); err != nil {
			return result, err
		}
		events = append(events, intent)
		if err = runStage(stage, "intent"); err != nil {
			return result, err
		}
	} else if err = reserveResume(control, intent, holding, writeHolding); err != nil {
		return result, err
	}
	if err = materialize(ctx, store, source.file, holding.Path, holding.Bytes, holding.SHA256, stage); err != nil {
		return result, err
	}
	if writeHolding {
		if err = appendCanonical(ctx, control, holdingsName, control.holdsLimit(), holding); err != nil {
			return result, err
		}
		if err = runStage(stage, "recorded"); err != nil {
			return result, err
		}
	}
	done := intent
	done.Sequence, done.Event, done.At = nextOpSequence(events), "import_completed", time.Now().UTC().Format(time.RFC3339Nano)
	if err = appendCanonical(ctx, control, operationsName, control.opsLimit(), done); err != nil {
		return result, err
	}
	result.Applied, result.WriteOutcome = true, ImportWriteWritten
	return result, nil
}

func pendingSource(root string) (string, error) {
	control, _, err := openControl(root, false)
	if err != nil {
		return "", err
	}
	defer control.close()
	stateEvents, err := readInit(control)
	if err != nil {
		return "", err
	}
	events, _, err := lockedManaged(control, stateEvents[0].LibraryID)
	if err != nil {
		return "", err
	}
	if len(events) > 0 && events[len(events)-1].Event == "import_intent" {
		return events[len(events)-1].Source, nil
	}
	return "", nil
}

func lockedManaged(control *control, libraryID string) ([]operation, []Holding, error) {
	initEvents, err := readInit(control)
	if err != nil {
		return nil, nil, err
	}
	if len(initEvents) != 2 || initEvents[0].LibraryID != libraryID {
		return nil, nil, ErrNeedsInit
	}
	control.schemaVersion = initEvents[0].SchemaVersion
	opsMax, holdsMax := managedLimitsFor(control.schemaVersion)
	events, lines, _, _, err := validateAndParseManagedLimits(control.root, libraryID, opsMax, holdsMax)
	if err != nil {
		return nil, nil, err
	}
	return events, lines, nil
}

func readInit(control *control) ([]journalEvent, error) {
	f, err := openRegular(control.root, journalName, os.O_RDONLY)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return readJournal(f)
}

var errProtectedACSMStub = errors.New("source is an Adobe ACSM protected loan fulfillment stub, not an open book file; protected loans stay in their authorized provider reader; library holdings, notes, and bookmarks were not changed")

func selectSource(libraryRoot, source string) (selected, error) {
	info, err := safeio.Lstat(source)
	if err != nil {
		return selected{}, err
	}
	if info.Mode()&os.ModeSymlink != 0 || (info.IsDir() && info.Mode()&os.ModeIrregular != 0) {
		if safeio.Contains(libraryRoot, source) {
			return selected{}, errors.New("import source is a link that resolves inside the library; import source must be outside the library")
		}
		return selected{}, errors.New("import source cannot be a link; import a regular EPUB, PDF, MP3, M4B, or M4A file, or a completed intake packet")
	}
	if info.Mode().IsRegular() {
		if strings.EqualFold(filepath.Ext(source), ".acsm") {
			return selected{}, errProtectedACSMStub
		}
		if importFormat(source) == "" || info.Size() < 1 {
			return selected{}, errors.New("import a regular EPUB, PDF, MP3, M4B, or M4A file, or a completed intake packet")
		}
		return selected{kind: "file", file: source}, nil
	}
	if !info.IsDir() {
		return selected{}, errors.New("import a regular EPUB, PDF, MP3, M4B, or M4A file, or a completed intake packet")
	}
	root, err := safeio.OpenRoot(source)
	if err != nil {
		return selected{}, err
	}
	defer root.Close()
	receiptInfo, receiptErr := root.Lstat("receipt.json")
	if errors.Is(receiptErr, os.ErrNotExist) {
		file, err := oneImportableFile(root, source)
		if err != nil {
			return selected{}, err
		}
		return selected{}, &NotAnIntakePacket{Folder: source, File: file}
	}
	if receiptErr != nil || !receiptInfo.Mode().IsRegular() {
		return selected{}, errors.New("intake packet requires a completed receipt.json")
	}
	found := []string{}
	for _, name := range packetContents {
		entry, err := root.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			continue
		}
		if err != nil || !entry.Mode().IsRegular() || entry.Size() < 1 {
			return selected{}, errors.New("intake packet content must be one regular EPUB, PDF, MP3, M4B, or M4A file")
		}
		found = append(found, name)
	}
	if len(found) != 1 {
		return selected{}, errors.New("intake packet requires exactly one content file: content.epub, .pdf, .mp3, .m4b, or .m4a")
	}
	receipt, err := readReceipt(root)
	if err != nil {
		return selected{}, err
	}
	return selected{kind: "packet", file: filepath.Join(source, found[0]), receipt: receipt}, nil
}

func readReceipt(root *os.Root) (*packetReceipt, error) {
	info, err := root.Lstat("receipt.json")
	if err != nil || !info.Mode().IsRegular() || info.Size() < 2 || info.Size() > 4<<20 {
		return nil, errors.New("intake packet requires a completed receipt.json")
	}
	f, err := safeio.OpenRegular(root, "receipt.json", info, os.O_RDONLY)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, info.Size()+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) != info.Size() {
		return nil, errors.New("intake receipt size changed while reading; nothing imported")
	}
	var receipt packetReceipt
	// Only the version gates compatibility: this struct reads a subset of the receipt.
	err = json.Unmarshal(b, &receipt)
	if err == nil && receipt.SchemaVersion > 1 {
		return nil, fmt.Errorf("intake receipt schema_version %d is not supported by this Nemalo; it may come from a newer version, and nothing was imported", receipt.SchemaVersion)
	}
	if err != nil || receipt.SchemaVersion != 1 || !receipt.Complete || receipt.Status != "untrusted_intake" || receipt.Antivirus == "findings" || receipt.Transfer.Bytes < 1 || !validHash(receipt.Transfer.SHA256) {
		return nil, errors.New("intake packet receipt is incomplete or not untrusted intake")
	}
	return &receipt, nil
}

// withReceiptScan uses an intake packet's acquisition-time scan when no live
// scan was requested. It applies only when the receipt and its scan both report
// no detections and the receipt's SHA-256 is the assessed SHA-256, which
// receiptAgrees has already required. A live scan always takes precedence.
func withReceiptScan(report assessment.Report, receipt *packetReceipt, live bool) (assessment.Report, bool) {
	if live || receipt == nil || receipt.Scan == nil || receipt.Antivirus != "no_detections_reported" || receipt.Scan.Status != "no_detections_reported" || !strings.EqualFold(receipt.Transfer.SHA256, report.SHA256) {
		return report, live
	}
	scan := *receipt.Scan
	scan.Output = ""
	scan.Limitations = append(append([]string{}, scan.Limitations...), "This scan ran when the file was acquired, against the same SHA-256. Signatures may have changed since.")
	report.Antivirus = scan
	return report, true
}

func receiptAgrees(receipt *packetReceipt, hash string, bytes int64) error {
	if receipt == nil {
		return nil
	}
	if !strings.EqualFold(receipt.Transfer.SHA256, hash) || receipt.Transfer.Bytes != bytes {
		return errors.New("intake receipt does not match the content bytes; the packet was preserved")
	}
	return nil
}

func sourceRecord(source selected) Source {
	record := Source{Kind: source.kind, Path: source.file}
	if source.receipt == nil || source.receipt.Intent == nil {
		return record
	}
	record.SourceID = boundToken(source.receipt.Intent.Request.SourceID)
	record.SourceFile = boundToken(source.receipt.Intent.Request.File)
	if r := source.receipt.Intent.Request.Recording; r != nil && validRecording(r) && importFormat(source.file) == "mp3" {
		recording := *r
		record.Recording = &recording
	}
	record.Narration = narrationOf(source.receipt, record.SourceID, importFormat(source.file))
	record.Identities = sourceIdentities(source.receipt.Intent.Selection.Identifiers)
	if url := source.receipt.FinalURL; strings.HasPrefix(url, "https://") && len(url) <= 2000 && !strings.ContainsAny(url, " \r\n\x00") {
		record.DeclaredURL = url
	}
	record.DeclaredTitles, _ = cleanDeclaredBounded(source.receipt.Intent.Selection.Titles)
	record.DeclaredCreators, _ = cleanDeclaredBounded(source.receipt.Intent.Selection.Creators)
	record.DeclaredDates, _ = cleanDeclaredBounded(source.receipt.Intent.Selection.Dates)
	record.DeclaredRights, _ = cleanDeclared(source.receipt.Intent.Selection.Rights)
	record.DeclaredLicenses, _ = cleanDeclared(source.receipt.Intent.Selection.Licenses)
	return record
}

// narrationOf reads the narration an audio packet's receipt names: a LibriVox
// project linked at acquisition, whose record named this same Archive item.
func narrationOf(receipt *packetReceipt, sourceID, format string) *Narration {
	if format != "mp3" && format != "m4b" && format != "m4a" {
		return nil
	}
	l := receipt.Intent.Selection.LibriVox
	if l == nil || l.Status != "linked" || l.Project == nil || "archive:"+l.Project.ArchiveItem != sourceID || !validLibriVoxProject(l.ProjectID) {
		return nil
	}
	n := &Narration{ID: "librivox:" + l.ProjectID, Evidence: NarrationLinkedBack}
	if title := boundToken(l.Project.Title); validNote(title, 500) {
		n.Title = title
	}
	return n
}

func omittedDeclared(receipt *packetReceipt) string {
	if receipt == nil || receipt.Intent == nil {
		return ""
	}
	_, rightsOmit := cleanDeclared(receipt.Intent.Selection.Rights)
	_, licenseOmit := cleanDeclared(receipt.Intent.Selection.Licenses)
	_, titleOmit := cleanDeclaredBounded(receipt.Intent.Selection.Titles)
	_, creatorOmit := cleanDeclaredBounded(receipt.Intent.Selection.Creators)
	_, dateOmit := cleanDeclaredBounded(receipt.Intent.Selection.Dates)
	url := receipt.FinalURL
	urlOmit := url != "" && !(strings.HasPrefix(url, "https://") && len(url) <= 2000 && !strings.ContainsAny(url, " \r\n\x00"))
	policyOmit := rightsOmit || licenseOmit || urlOmit
	metaOmit := titleOmit || creatorOmit || dateOmit
	switch {
	case policyOmit && metaOmit:
		return "Some declared rights, license, URL, or source metadata fields were omitted because they exceeded the stored record limit or were not valid."
	case policyOmit:
		return "A declared rights, license, or URL field was omitted because it exceeded the stored record limit or was not an https URL."
	case metaOmit:
		return "Some declared source metadata (title, creator, or date) was omitted because it exceeded the stored record limit."
	}
	return ""
}

const maxDeclaredFieldBytes = 8 << 10

func cleanDeclaredBounded(values []string) ([]string, bool) {
	if len(values) == 0 {
		return nil, false
	}
	out := make([]string, 0, min(len(values), 32))
	seen := make(map[string]struct{}, min(len(values), 32))
	usedBytes := 0
	omitted := false
	for _, raw := range values {
		v := strings.TrimSpace(raw)
		if v == "" {
			continue
		}
		if len(v) > 2000 || strings.ContainsAny(v, "\x00\r\n") {
			omitted = true
			continue
		}
		if _, dup := seen[v]; dup {
			continue
		}
		if len(out) >= 32 || usedBytes+len(v) > maxDeclaredFieldBytes {
			omitted = true
			continue
		}
		seen[v] = struct{}{}
		out = append(out, v)
		usedBytes += len(v)
	}
	if len(out) == 0 {
		return nil, omitted
	}
	return out, omitted
}

func cleanDeclared(values []string) ([]string, bool) {
	if len(values) > 32 {
		return nil, true
	}
	out := []string{}
	for _, value := range values {
		if value == "" || len(value) > 2000 || strings.ContainsAny(value, "\x00\r\n") {
			return nil, true
		}
		out = append(out, value)
	}
	if len(out) == 0 {
		return nil, false
	}
	return out, false
}

func boundToken(value string) string {
	if value == "" || len(value) > 1000 || strings.ContainsAny(value, "\x00\r\n") {
		return ""
	}
	return value
}

func mergeSources(current Holding, add Source) []Source {
	out := append([]Source{}, current.Sources...)
	for i, source := range out {
		if source.Kind == add.Kind && sameImportSource(source.Path, add.Path) {
			// A narration or identities found since the earlier import are
			// recorded on it.
			if source.Narration == nil && add.Narration != nil {
				out[i].Narration = add.Narration
			}
			if source.Identities == nil && add.Identities != nil {
				out[i].Identities = add.Identities
			}
			if len(source.DeclaredTitles) == 0 && len(add.DeclaredTitles) > 0 {
				out[i].DeclaredTitles = add.DeclaredTitles
			}
			if len(source.DeclaredCreators) == 0 && len(add.DeclaredCreators) > 0 {
				out[i].DeclaredCreators = add.DeclaredCreators
			}
			if len(source.DeclaredDates) == 0 && len(add.DeclaredDates) > 0 {
				out[i].DeclaredDates = add.DeclaredDates
			}
			return out
		}
	}
	return append(out, add)
}

func sameImportSource(recorded, requested string) bool {
	if recorded == requested {
		return true
	}
	// An archive member label names a file and a member inside it: the archive
	// part follows filesystem identity, the member name compares exactly.
	recordedArchive, recordedMember, recordedLabel := strings.Cut(recorded, "!/")
	requestedArchive, requestedMember, requestedLabel := strings.Cut(requested, "!/")
	if recordedLabel || requestedLabel {
		return recordedLabel && requestedLabel && recordedMember == requestedMember && sameImportSource(recordedArchive, requestedArchive)
	}
	if !strings.EqualFold(recorded, requested) {
		return false
	}
	a, errA := os.Lstat(recorded)
	b, errB := os.Lstat(requested)
	return errA == nil && errB == nil && os.SameFile(a, b)
}

func sourceTooLong(path string) bool {
	return len(path) > 4096 || strings.ContainsAny(path, "\x00\r\n")
}

func normalizeFormat(report assessment.Report, file string) assessment.Report {
	if report.DetectedFormat == "zip" && importFormat(file) == "epub" {
		report.DetectedFormat = "epub"
	}
	return report
}

func applyIdentities(result *ImportResult, report assessment.Report) {
	result.Identities, result.IdentifiersOmitted, result.IdentitiesRecorded = identitiesFrom(report)
}

func fillReport(result *ImportResult, report assessment.Report) {
	result.Bytes, result.SHA256, result.Format = report.Bytes, report.SHA256, report.DetectedFormat
	if validHash(report.SHA256) {
		result.AssetID = "sha256:" + report.SHA256
	}
	result.Antivirus = report.Antivirus.Status
	if report.Checks.EPUB != nil && report.Checks.EPUB.ContentReadability != "" {
		result.ContentReadability = report.Checks.EPUB.ContentReadability
	}
	if report.Findings != nil {
		result.Findings = append([]string{}, report.Findings...)
	}
}

func metaList(report assessment.Report) []string {
	if report.Checks.EPUB == nil {
		return []string{}
	}
	return boundMeta(report.Checks.EPUB.Titles)
}

func languageList(report assessment.Report) []string {
	if report.Checks.EPUB == nil {
		return []string{}
	}
	return boundMeta(report.Checks.EPUB.Languages)
}

func boundMeta(values []string) []string {
	out := []string{}
	for _, value := range values {
		if value == "" || len(value) > 2000 || strings.ContainsAny(value, "\x00\r\n") || len(out) == 32 {
			continue
		}
		out = append(out, value)
	}
	return out
}

func materialize(ctx context.Context, root *os.Root, source, rel string, size int64, hash string, stage importStage) error {
	final, err := assetOSPath(rel)
	if err != nil {
		return err
	}
	partialName := rel + ".partial"
	partial, err := assetOSPath(partialName)
	if err != nil {
		return err
	}
	if err := mkdirSlash(root, path.Dir(rel)); err != nil {
		return err
	}
	switch err := hashAgrees(ctx, root, rel, size, hash); {
	case err == nil:
		if info, statErr := root.Lstat(partial); statErr == nil {
			if !info.Mode().IsRegular() {
				return errStoredObject
			}
			if rmErr := root.Remove(partial); rmErr != nil {
				return rmErr
			}
		} else if !errors.Is(statErr, os.ErrNotExist) {
			return statErr
		}
		if err = requireExclusive(root, rel); err != nil {
			return err
		}
		if err = runStage(stage, "copied"); err != nil {
			return err
		}
		return runStage(stage, "linked")
	case !errors.Is(err, os.ErrNotExist):
		return err
	}
	if info, statErr := root.Lstat(partial); statErr == nil {
		if !info.Mode().IsRegular() {
			return errStoredObject
		}
		n, nerr := regularLinkCount(root, partialName)
		if nerr != nil {
			return nerr
		}
		if n != 1 {
			return errStoredObject
		}
		if hashErr := hashAgrees(ctx, root, partialName, size, hash); hashErr == nil {
			if err := root.Link(partial, final); err != nil {
				return err
			}
			if err := safeio.SyncSubdir(root, filepath.Dir(final)); err != nil {
				return err
			}
			if err := root.Remove(partial); err != nil {
				return err
			}
			if err = requireExclusive(root, rel); err != nil {
				return err
			}
			if err := runStage(stage, "copied"); err != nil {
				return err
			}
			return runStage(stage, "linked")
		} else if err := root.Remove(partial); err != nil {
			return err
		}
	}
	if err := copyPartial(ctx, root, source, partial, size, hash); err != nil {
		return err
	}
	n, nerr := regularLinkCount(root, partialName)
	if nerr != nil {
		return nerr
	}
	if n != 1 {
		_ = root.Remove(partial)
		return errStoredObject
	}
	if err := runStage(stage, "copied"); err != nil {
		return err
	}
	if err := root.Link(partial, final); err != nil {
		return err
	}
	if err := safeio.SyncSubdir(root, filepath.Dir(final)); err != nil {
		return err
	}
	if err := root.Remove(partial); err != nil {
		return err
	}
	if err := requireExclusive(root, rel); err != nil {
		return err
	}
	return runStage(stage, "linked")
}

func prepareStore(ctx context.Context, root *os.Root, rel string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := mkdirSlash(root, path.Dir(rel)); err != nil {
		return err
	}
	partial := rel + ".partial"
	name, err := assetOSPath(partial)
	if err != nil {
		return err
	}
	info, err := root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return errStoredObject
	}
	n, err := regularLinkCount(root, partial)
	if err != nil {
		return err
	}
	if n == 1 || (n == 2 && partialIsFinal(root, rel)) {
		return nil
	}
	return errStoredObject
}

func inspectStored(ctx context.Context, root *os.Root, rel string, size int64, hash string) (storedObject, error) {
	err := hashAgrees(ctx, root, rel, size, hash)
	if errors.Is(err, os.ErrNotExist) {
		return storedObject{}, nil
	}
	if err != nil {
		return storedObject{}, err
	}
	n, err := regularLinkCount(root, rel)
	if err != nil {
		return storedObject{}, err
	}
	if n == 1 {
		return storedObject{present: true, exclusive: true}, nil
	}
	if n == 2 && partialIsFinal(root, rel) {
		return storedObject{present: true, exclusive: false}, nil
	}
	return storedObject{}, errStoredObject
}

func partialIsFinal(root *os.Root, rel string) bool {
	final, err := assetOSPath(rel)
	if err != nil {
		return false
	}
	partial, err := assetOSPath(rel + ".partial")
	if err != nil {
		return false
	}
	a, errA := root.Lstat(final)
	b, errB := root.Lstat(partial)
	return errA == nil && errB == nil && a.Mode().IsRegular() && b.Mode().IsRegular() && os.SameFile(a, b)
}

func requireExclusive(root *os.Root, rel string) error {
	n, err := regularLinkCount(root, rel)
	if err != nil {
		return err
	}
	if n != 1 {
		return errStoredObject
	}
	return nil
}

func regularLinkCount(root *os.Root, slash string) (uint64, error) {
	name, err := assetOSPath(slash)
	if err != nil {
		return 0, err
	}
	info, err := root.Lstat(name)
	if err != nil {
		return 0, err
	}
	if !info.Mode().IsRegular() {
		return 0, errStoredObject
	}
	f, err := safeio.OpenRegular(root, name, info, os.O_RDONLY)
	if err != nil {
		return 0, err
	}
	defer f.Close()
	n, err := linkCount(f)
	if err != nil {
		return 0, err
	}
	current, err := root.Lstat(name)
	if err != nil || !os.SameFile(info, current) {
		return 0, errStoredObject
	}
	return n, nil
}

func reserveNew(control *control, intent operation, holding Holding, writeHolding bool) error {
	intentLine, err := recordBytes(intent)
	if err != nil {
		return err
	}
	completed := intent
	completed.Event = completedEvent(intent.Event)
	completed.Sequence = intent.Sequence + 1
	completedLine, err := recordBytes(completed)
	if err != nil {
		return err
	}
	if err = roomFor(control, operationsName, control.opsLimit(), len(intentLine)+len(completedLine)+32); err != nil {
		return err
	}
	if !writeHolding {
		return nil
	}
	line, err := recordBytes(holding)
	if err != nil {
		return err
	}
	return roomFor(control, holdingsName, control.holdsLimit(), len(line)+32)
}

func reserveResume(control *control, intent operation, holding Holding, writeHolding bool) error {
	completed := intent
	completed.Event = completedEvent(intent.Event)
	completed.Sequence = intent.Sequence + 1
	completed.At = time.Now().UTC().Format(time.RFC3339Nano)
	line, err := recordBytes(completed)
	if err != nil {
		return err
	}
	if err = roomFor(control, operationsName, control.opsLimit(), len(line)+32); err != nil {
		return err
	}
	if !writeHolding {
		return nil
	}
	holdingLine, err := recordBytes(holding)
	if err != nil {
		return err
	}
	return roomFor(control, holdingsName, control.holdsLimit(), len(holdingLine)+32)
}

func recordBytes(value any) ([]byte, error) {
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	data = append(data, '\n')
	if len(data) > maxRecord {
		return nil, errors.New("library record exceeds 64 KiB")
	}
	return data, nil
}

func roomFor(control *control, name string, max int, need int) error {
	if need < 1 || need > max {
		return journalFullError(name)
	}
	info, err := control.root.Lstat(name)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return ErrStateReview
	}
	if info.Size() > int64(max-need) {
		// Allow a torn tail up to maxRecord so appendCanonical can strip it before deciding.
		if !tornTail(control.root, name) || info.Size() > int64(max)+int64(maxRecord) {
			return journalFullError(name)
		}
	}
	return nil
}

func assetOSPath(slash string) (string, error) {
	base := strings.TrimSuffix(slash, ".partial")
	if (strings.HasSuffix(slash, ".partial") && base+".partial" != slash) || strings.Contains(base, `\`) || path.Clean(base) != base {
		return "", errors.New("managed asset path is outside the library store")
	}
	parts := strings.Split(base, "/")
	hash, format, ok := strings.Cut(parts[len(parts)-1], ".")
	if len(parts) != 4 || parts[0] != "assets" || parts[1] != "sha256" || !ok || strings.Contains(format, ".") || !validHash(hash) || parts[2] != hash[:2] || !validFormat(format) {
		return "", errors.New("managed asset path is outside the library store")
	}
	return filepath.FromSlash(slash), nil
}

func hashAgrees(ctx context.Context, root *os.Root, slash string, size int64, hash string) error {
	name, err := assetOSPath(slash)
	if err != nil {
		return err
	}
	info, err := root.Lstat(name)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() || info.Size() != size {
		return errStoredObject
	}
	f, err := safeio.OpenRegular(root, name, info, os.O_RDONLY)
	if err != nil {
		return err
	}
	defer f.Close()
	sum := sha256.New()
	n, err := io.Copy(sum, io.LimitReader(importReader{ctx, f}, size+1))
	if err != nil || n != size || hex.EncodeToString(sum.Sum(nil)) != hash {
		return errStoredObject
	}
	current, err := root.Lstat(name)
	if err != nil || !os.SameFile(info, current) {
		return errStoredObject
	}
	return nil
}

func copyPartial(ctx context.Context, root *os.Root, source, partial string, size int64, hash string) error {
	parent, err := safeio.OpenResolvedRoot(filepath.Dir(source))
	if err != nil {
		return err
	}
	defer parent.Close()
	base := filepath.Base(source)
	before, err := parent.Lstat(base)
	if err != nil {
		return err
	}
	in, err := safeio.OpenRegular(parent, base, before, os.O_RDONLY)
	if err != nil {
		return err
	}
	defer in.Close()
	if err := safeio.EnsureSpaceIn(root, size); err != nil {
		return err
	}
	out, err := root.OpenFile(partial, os.O_RDWR|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	sum := sha256.New()
	n, copyErr := io.Copy(io.MultiWriter(writeFault("import copy", out), sum), io.LimitReader(importReader{ctx, in}, size+1))
	syncErr := out.Sync()
	closeErr := out.Close()
	after, statErr := in.Stat()
	current, currentErr := parent.Lstat(base)
	if copyErr != nil || syncErr != nil || closeErr != nil || statErr != nil || currentErr != nil || n != size || hex.EncodeToString(sum.Sum(nil)) != hash || !os.SameFile(before, current) || after.Size() != before.Size() {
		_ = root.Remove(partial)
		return errors.Join(copyErr, syncErr, closeErr, statErr, currentErr, errors.New("import copy did not match the assessed source"))
	}
	return nil
}

func mkdirSlash(root *os.Root, slash string) error {
	if slash == "" || slash == "." {
		return nil
	}
	if strings.Contains(slash, `\`) || path.Clean(slash) != slash || strings.HasPrefix(slash, "/") {
		return errStoredObject
	}
	acc := ""
	for _, part := range strings.Split(slash, "/") {
		if part == "" || part == "." || part == ".." {
			return errStoredObject
		}
		acc = path.Join(acc, part)
		name := filepath.FromSlash(acc)
		info, err := root.Lstat(name)
		if errors.Is(err, os.ErrNotExist) {
			if mkErr := root.Mkdir(name, 0700); mkErr != nil {
				return mkErr
			}
			info, err = root.Lstat(name)
		}
		if err != nil || !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
			return errStoredObject
		}
	}
	return nil
}

func appendCanonical(ctx context.Context, control *control, name string, max int, value any) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateControl(control.root); err != nil {
		return err
	}
	if err := sameEntry(control.root, lockName, control.lock); err != nil {
		return err
	}
	data, err := json.Marshal(value)
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if len(data) > maxRecord {
		return errors.New("library record exceeds 64 KiB")
	}
	info, err := control.root.Lstat(name)
	flags := os.O_RDWR
	created := false
	if errors.Is(err, os.ErrNotExist) {
		flags |= os.O_CREATE | os.O_EXCL
		created = true
	} else if err != nil {
		return err
	} else if info.Size() > int64(max)+int64(maxRecord) {
		return journalFullError(name)
	}
	f, err := openRegular(control.root, name, flags)
	if err != nil {
		return err
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil {
		return err
	}
	size := st.Size()
	if size > 0 {
		var tail [1]byte
		if _, err = f.ReadAt(tail[:], size-1); err != nil {
			return ErrStateReview
		}
		if tail[0] != '\n' {
			if size, err = dropTornTail(f, size); err != nil {
				return err
			}
		}
	}
	if size+int64(len(data)) > int64(max) {
		return journalFullError(name)
	}
	if _, err = f.Seek(0, io.SeekEnd); err != nil {
		return err
	}
	if _, err = writeFault("journal", f).Write(data); err != nil {
		return err
	}
	if err = f.Sync(); err != nil {
		return err
	}
	if created {
		return safeio.SyncDir(control.root)
	}
	return nil
}

// oneImportableFile returns the only regular EPUB, PDF, MP3, M4B, or M4A
// file directly in root. More than one, or none, returns an empty path.
func oneImportableFile(root *os.Root, source string) (string, error) {
	dir, err := root.Open(".")
	if err != nil {
		return "", err
	}
	defer dir.Close()
	entries, err := dir.ReadDir(-1)
	if err != nil {
		return "", err
	}
	found := ""
	count := 0
	for _, entry := range entries {
		name := entry.Name()
		if name == "." || name == ".." || importFormat(name) == "" {
			continue
		}
		info, err := root.Lstat(name)
		if err != nil || !info.Mode().IsRegular() || info.Mode()&os.ModeSymlink != 0 || info.Size() < 1 {
			continue
		}
		count++
		found = filepath.Join(source, name)
	}
	if count != 1 {
		return "", nil
	}
	return found, nil
}

func importFormat(name string) string {
	switch strings.ToLower(filepath.Ext(name)) {
	case ".epub", ".pdf", ".mp3", ".m4b", ".m4a":
		return strings.TrimPrefix(strings.ToLower(filepath.Ext(name)), ".")
	}
	return ""
}

func runStage(stage importStage, name string) error {
	if stage == nil || name == "" {
		return nil
	}
	return stage(name)
}

func importDurability() string {
	if safeio.DirSyncSupported() {
		return "file_and_directory_synced"
	}
	return "file_synced; directory entry power-loss durability depends on filesystem"
}

func importLimitations() []string {
	durabilityNote := "File and directory entries are synced on writes where supported by the operating system."
	if !safeio.DirSyncSupported() {
		durabilityNote = "File sync is required. Directory-entry durability across power loss depends on the filesystem."
	}
	return []string{
		"Import copies the assessed bytes and preserves the source. Nothing is deleted.",
		"checked requires an EPUB, a PDF whose page tree was walked and whose active content was fully examined and empty, an MP3 whose frames were indexed without damage or truncation, or an M4B or M4A whose every sample was located inside its media data, with limited checks passed and a scan that reported no detections. Other results stay in review.",
		"Review is not a safety guarantee. PDF page content, audio decoding, archive extraction, and cleanup are not part of this operation.",
		"An EPUB package identifier is recorded evidence. It does not merge files or assign a recording or track.",
		durabilityNote,
	}
}

type importReader struct {
	ctx context.Context
	r   io.Reader
}

func (r importReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.r.Read(p)
}

// ManagedAsset resolves one committed holding for offline content reads.
// The returned location is relative to the library root.
func ManagedAsset(ctx context.Context, directory, assetID string) (Asset, string, error) {
	var asset Asset
	var libraryID string
	err := withManagedHolding(ctx, directory, assetID, func(_ *control, _ string, holding Holding, _ []Holding) error {
		asset = Asset{ID: holding.ID, SHA256: holding.SHA256, Bytes: holding.Bytes, Locations: []Location{{Path: filepath.FromSlash(holding.Path), CandidateKind: "managed_holding"}}}
		libraryID = holding.LibraryID
		return nil
	})
	if err != nil {
		return Asset{}, "", err
	}
	return asset, libraryID, nil
}

// ManagedAudit compares committed holdings with their stored bytes.
// It does not repair files or inventory unrelated library contents.
type ManagedAudit struct {
	LibraryID string    `json:"library_id"`
	Root      string    `json:"root"`
	Assets    int       `json:"assets"`
	Matching  int       `json:"matching_checked"`
	Findings  []Finding `json:"findings"`
	Security  string    `json:"security_status"`
}

func AuditManaged(ctx context.Context, directory string) (audit ManagedAudit, err error) {
	audit = ManagedAudit{Findings: []Finding{}, Security: "not_scanned"}
	abs, err := filepath.Abs(directory)
	if err != nil {
		return audit, err
	}
	audit.Root = abs
	state, err := LibraryStatus(ctx, abs)
	if err != nil {
		return audit, err
	}
	if state.Status != "initialized" {
		return audit, errors.New("managed audit requires an initialized library")
	}
	audit.LibraryID = state.LibraryID
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	store, err := safeio.OpenRoot(abs)
	if err != nil {
		return audit, err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	control, _, err := openControl(abs, false)
	if err != nil {
		return audit, err
	}
	defer control.close()
	_, lines, err := lockedManaged(control, state.LibraryID)
	if err != nil {
		return audit, err
	}
	var read int64
	for _, holding := range latestList(lines) {
		audit.Assets++
		if read > 5<<30-holding.Bytes {
			audit.Findings = append(audit.Findings, Finding{Path: holding.Path, Status: "unverified", Detail: "audit byte budget reached"})
			continue
		}
		hashErr := hashAgrees(ctx, store, holding.Path, holding.Bytes, holding.SHA256)
		if hashErr == nil {
			n, nerr := regularLinkCount(store, holding.Path)
			if nerr != nil || n != 1 {
				hashErr = errStoredObject
			}
		}
		if hashErr != nil {
			status := "changed"
			if errors.Is(hashErr, os.ErrNotExist) {
				status = "missing"
			}
			audit.Findings = append(audit.Findings, Finding{Path: holding.Path, Status: status, ExpectedSHA256: holding.SHA256, Detail: holding.Status + ": " + holding.Reason})
			continue
		}
		read += holding.Bytes
		if holding.Status != "checked" {
			audit.Findings = append(audit.Findings, Finding{Path: holding.Path, Status: "review", ExpectedSHA256: holding.SHA256, Detail: holding.Reason})
			continue
		}
		audit.Matching++
	}
	if len(audit.Findings) > 0 {
		return audit, errors.New("managed holdings need review; stored files were not changed")
	}
	return audit, nil
}

func latestList(lines []Holding) []Holding {
	index := map[string]int{}
	out := []Holding{}
	for _, holding := range lines {
		if at, ok := index[holding.ID]; ok {
			out[at] = holding
			continue
		}
		index[holding.ID] = len(out)
		out = append(out, holding)
	}
	return out
}

// pendingError tells how to finish an interrupted import. An archive member
// is named "ARCHIVE!/MEMBER" and resumes through ingest of its folder.
func pendingError(pending string) error {
	if strings.Contains(pending, "!/") {
		return fmt.Errorf("import is pending for %s; repeat library ingest --apply with the folder that contains that archive", pending)
	}
	return fmt.Errorf("import is pending for %s; repeat library import --apply with that source", pending)
}
