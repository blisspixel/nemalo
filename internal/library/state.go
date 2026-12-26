package library

import (
	"bytes"
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/blisspixel/nemalo/internal/safeio"
)

const journalName = "journal.jsonl"
const lockName = "writer.lock"
const maxJournalBytes = 64 << 10
const maxJournalSchemaVersion = 2

var opsLimitV2 = 64 << 20

const holdsLimitV2 = 128 << 20
const compactIntentReserve = 4096

func managedLimitsFor(schemaVersion int) (opsMax, holdsMax int) {
	if schemaVersion >= 2 {
		return opsLimitV2, holdsLimitV2
	}
	return maxOperations, maxHoldings
}

var ErrBusy = errors.New("library state is busy; retry after the active operation")
var ErrStateReview = errors.New("library control state needs review; preserve .nemalo and do not remove its lock file")
var ErrInitializationPending = errors.New("initialization is pending; repeat library init with this explicit root")
var ErrJournalFull = errors.New("library journal exceeds its byte limit; existing records were preserved")

func journalFullError(name string) error {
	return fmt.Errorf("%w (%s): run nemalo library status to inspect journal headroom", ErrJournalFull, name)
}

// newerFormatError refines ErrStateReview when a library holds a control file
// or record version this executable does not know, such as one written by a
// newer Nemalo. Refusal is unchanged; only the explanation is specific.
type newerFormatError struct{ what string }

func (e newerFormatError) Error() string {
	return "library control state needs review: " + e.what + ", which may come from a newer Nemalo; use that version, and preserve .nemalo without removing its lock file"
}

func (e newerFormatError) Is(target error) bool { return target == ErrStateReview }

// newerRecord reports a record whose schema_version is above the one this
// executable writes. It reads only that field; the caller still refuses every
// other unexpected record, so nothing is accepted that was refused before.
func newerRecord(line []byte, file string) error {
	return newerRecordFor(line, file, 1)
}

func newerRecordFor(line []byte, file string, maxSchema int) error {
	var v struct {
		SchemaVersion int `json:"schema_version"`
	}
	if json.Unmarshal(line, &v) == nil && v.SchemaVersion > maxSchema {
		return newerFormatError{fmt.Sprintf("%s has schema_version %d", file, v.SchemaVersion)}
	}
	return nil
}

var errNoControl = errors.New("no library control directory")

// JournalUsage reports the current byte footprint and fixed capacity limit of
// one append-only control journal in .nemalo/.
type JournalUsage struct {
	Name               string `json:"name"`
	Bytes              int64  `json:"bytes"`
	LimitBytes         int64  `json:"limit_bytes"`
	Percent            int    `json:"percent"`
	Warning            bool   `json:"warning,omitempty"`
	EstimatedRemaining int64  `json:"estimated_remaining,omitempty"`
	AssumedRecordBytes int64  `json:"assumed_record_bytes,omitempty"`
}

// State describes control metadata only, never content eligibility or integrity.
type State struct {
	Root               string         `json:"root"`
	LibraryID          string         `json:"library_id,omitempty"`
	Status             string         `json:"status"`
	InitializedAt      *time.Time     `json:"initialized_at,omitempty"`
	JournalRecords     int            `json:"journal_records"`
	OperationsSequence int            `json:"operations_sequence,omitempty"`
	NarrationSequence  int            `json:"narration_sequence,omitempty"`
	Journals           []JournalUsage `json:"journals,omitempty"`
	Created            bool           `json:"created"`
	Resumed            bool           `json:"resumed"`
	Durability         string         `json:"durability"`
}

type journalEvent struct {
	SchemaVersion int       `json:"schema_version"`
	Sequence      int       `json:"sequence"`
	LibraryID     string    `json:"library_id"`
	OperationID   string    `json:"operation_id"`
	Event         string    `json:"event"`
	At            time.Time `json:"at"`
}

type control struct {
	root          *os.Root
	lock          *os.File
	schemaVersion int
}

func (c *control) recordSchemaVersion() int {
	if c.schemaVersion == 0 {
		if events, err := readInit(c); err == nil && len(events) > 0 {
			c.schemaVersion = events[0].SchemaVersion
		}
	}
	if c.schemaVersion >= 2 {
		return 2
	}
	return 1
}

func (c *control) managedLimits() (int, int) {
	return managedLimitsFor(c.recordSchemaVersion())
}

func (c *control) opsLimit() int {
	opsMax, _ := c.managedLimits()
	return opsMax
}

func (c *control) holdsLimit() int {
	_, holdsMax := c.managedLimits()
	return holdsMax
}

func (c *control) close() error {
	return errors.Join(unlockState(c.lock), c.lock.Close(), c.root.Close())
}

func stateDurability() string {
	if safeio.DirSyncSupported() {
		return "journal files and directory entries synced on writes"
	}
	return "journal files synced on writes; directory-entry power-loss durability depends on filesystem"
}

func stateReport(root string) State {
	return State{Root: root, Status: "not_initialized", Durability: stateDurability()}
}

// LibraryStatus reads only .nemalo and uses a shared nonblocking OS lock. It does
// not create directories/files, read content, or repair incomplete records.
func LibraryStatus(ctx context.Context, directory string) (report State, err error) {
	if directory == "" {
		return report, errors.New("library status requires an explicit existing directory")
	}
	abs, err := filepath.Abs(directory)
	if err != nil {
		return report, err
	}
	report = stateReport(abs)
	if err = ctx.Err(); err != nil {
		return report, err
	}
	c, _, err := openControl(abs, false)
	if errors.Is(err, errNoControl) {
		return report, nil
	}
	if err != nil {
		report.Status = "unavailable"
		if errors.Is(err, ErrStateReview) {
			report.Status = "needs_review"
		}
		if errors.Is(err, ErrBusy) {
			report.Status = "busy"
		}
		return report, err
	}
	defer func() { err = errors.Join(err, c.close()) }()
	f, err := openRegular(c.root, journalName, os.O_RDONLY)
	if err != nil {
		report.Status = "needs_review"
		return report, errors.Join(ErrStateReview, err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	events, err := readJournal(f)
	if err != nil {
		report.Status = "needs_review"
		return report, err
	}
	applyEvents(&report, events)
	if err = ctx.Err(); err != nil {
		return report, err
	}
	opsMax, holdsMax := managedLimitsFor(events[0].SchemaVersion)
	_, _, opsSeq, narSeq, err := validateAndParseManagedLimits(c.root, report.LibraryID, opsMax, holdsMax)
	if err != nil {
		report.Status = "needs_review"
		return report, err
	}
	report.OperationsSequence = opsSeq
	report.NarrationSequence = narSeq
	report.Journals = inspectJournalUsage(c.root, opsMax, holdsMax)
	if len(events) == 1 {
		return report, ErrInitializationPending
	}
	return report, nil
}

// Initialize creates control metadata inside an existing, explicitly selected
// directory. A valid started initialization can resume; corrupt state is retained.
func Initialize(ctx context.Context, directory string) (State, error) {
	return initialize(ctx, directory, nil)
}

func initialize(ctx context.Context, directory string, checkpoint func(string) error) (report State, err error) {
	if directory == "" {
		return report, errors.New("library init requires an explicit existing directory")
	}
	abs, err := filepath.Abs(directory)
	if err != nil {
		return report, err
	}
	report = stateReport(abs)
	if err = ctx.Err(); err != nil {
		return report, err
	}
	c, created, err := openOrCreateControl(abs)
	if err != nil {
		report.Status = "unavailable"
		if errors.Is(err, ErrStateReview) {
			report.Status = "needs_review"
		}
		if errors.Is(err, ErrBusy) {
			report.Status = "busy"
		}
		return report, err
	}
	report.Created = created
	report.Status = "initialization_pending"
	defer func() { err = errors.Join(err, c.close()) }()
	flags := os.O_RDWR | os.O_APPEND
	if created {
		flags |= os.O_CREATE | os.O_EXCL
	}
	f, err := openRegular(c.root, journalName, flags)
	if err != nil {
		report.Status = "needs_review"
		return report, errors.Join(ErrStateReview, err)
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	var events []journalEvent
	if created {
		e := journalEvent{SchemaVersion: 1, Sequence: 1, LibraryID: newStateID("library"), OperationID: newStateID("operation"), Event: "initialization_started", At: time.Now().UTC()}
		if err = appendEvent(ctx, c, f, e); err != nil {
			return report, err
		}
		if err = safeio.SyncDir(c.root); err != nil {
			return report, err
		}
		events = []journalEvent{e}
		applyEvents(&report, events)
		if checkpoint != nil {
			if err = checkpoint("started"); err != nil {
				return report, err
			}
		}
	} else {
		events, err = readJournal(f)
		if err != nil {
			report.Status = "needs_review"
			return report, err
		}
		applyEvents(&report, events)
	}
	opsMax, holdsMax := managedLimitsFor(events[0].SchemaVersion)
	_, _, opsSeq, narSeq, err := validateAndParseManagedLimits(c.root, report.LibraryID, opsMax, holdsMax)
	if err != nil {
		report.Status = "needs_review"
		return report, err
	}
	report.OperationsSequence = opsSeq
	report.NarrationSequence = narSeq
	if len(events) == 1 {
		e := events[0]
		e.Sequence, e.Event, e.At = 2, "initialization_completed", time.Now().UTC()
		if err = appendEvent(ctx, c, f, e); err != nil {
			return report, err
		}
		events = append(events, e)
		report.Resumed = !created
	} else {
		// Repeating init is idempotent and flushes already valid journal bytes.
		if err = ctx.Err(); err != nil {
			return report, err
		}
		if err = f.Sync(); err != nil {
			return report, err
		}
	}
	applyEvents(&report, events)
	report.Journals = inspectJournalUsage(c.root, opsMax, holdsMax)
	return report, nil
}

func inspectJournalUsage(root *os.Root, opsMax, holdsMax int) []JournalUsage {
	specs := []struct {
		name         string
		limit        int64
		assumedBytes int64
	}{
		{operationsName, int64(opsMax), 1302},
		{holdingsName, int64(holdsMax), 592},
		{narrationName, int64(maxNarrationBytes), 1024},
		{bookmarkName, int64(maxBookmarkBytes), 320},
	}
	out := make([]JournalUsage, 0, len(specs))
	for _, spec := range specs {
		var size int64
		if info, err := root.Lstat(spec.name); err == nil && info.Mode().IsRegular() {
			size = info.Size()
		}
		pct := 0
		var rem int64
		if spec.limit > 0 {
			pct = int((size * 100) / spec.limit)
			if spec.limit > size && spec.assumedBytes > 0 {
				rem = (spec.limit - size) / spec.assumedBytes
			}
		}
		out = append(out, JournalUsage{
			Name:               spec.name,
			Bytes:              size,
			LimitBytes:         spec.limit,
			Percent:            pct,
			Warning:            spec.limit > 0 && size*100 >= spec.limit*90,
			EstimatedRemaining: rem,
			AssumedRecordBytes: spec.assumedBytes,
		})
	}
	return out
}

func applyEvents(s *State, events []journalEvent) {
	s.LibraryID, s.JournalRecords = events[0].LibraryID, len(events)
	s.Status = "initialization_pending"
	s.InitializedAt = nil
	if len(events) == 2 {
		at := events[1].At
		s.Status, s.InitializedAt = "initialized", &at
	}
}

func newStateID(prefix string) string {
	return prefix + ":" + hex.EncodeToString(randomID())
}

func validStateID(value, prefix string) bool {
	if len(value) != len(prefix)+33 || value[:len(prefix)+1] != prefix+":" {
		return false
	}
	b, err := hex.DecodeString(value[len(prefix)+1:])
	return err == nil && len(b) == 16 && value == prefix+":"+hex.EncodeToString(b)
}

func readJournal(f *os.File) ([]journalEvent, error) {
	b, err := io.ReadAll(io.LimitReader(f, maxJournalBytes+1))
	if err != nil {
		return nil, err
	}
	return parseInitializationJournal(b)
}

func parseInitializationJournal(b []byte) ([]journalEvent, error) {
	return parseInitializationJournalMax(b, maxJournalSchemaVersion)
}

func parseInitializationJournalMax(b []byte, maxSchema int) ([]journalEvent, error) {
	if len(b) == 0 || len(b) > maxJournalBytes || b[len(b)-1] != '\n' {
		return nil, ErrStateReview
	}
	lines := bytes.Split(b[:len(b)-1], []byte{'\n'})
	if len(lines) < 1 || len(lines) > 2 {
		return nil, ErrStateReview
	}
	events := make([]journalEvent, 0, len(lines))
	for i, line := range lines {
		if err := newerRecordFor(line, journalName, maxSchema); err != nil {
			return nil, err
		}
		var e journalEvent
		if err := json.Unmarshal(line, &e); err != nil {
			return nil, errors.Join(ErrStateReview, err)
		}
		canonical, err := json.Marshal(e)
		// Canonical encoding rejects duplicate/unknown fields and trailing data.
		if err != nil || !bytes.Equal(canonical, line) || e.SchemaVersion < 1 || e.SchemaVersion > maxSchema || e.Sequence != i+1 || !validStateID(e.LibraryID, "library") || !validStateID(e.OperationID, "operation") || e.At.IsZero() {
			return nil, ErrStateReview
		}
		if i == 0 && e.Event != "initialization_started" {
			return nil, ErrStateReview
		}
		if i == 1 && (e.Event != "initialization_completed" || e.SchemaVersion != events[0].SchemaVersion || e.LibraryID != events[0].LibraryID || e.OperationID != events[0].OperationID) {
			return nil, ErrStateReview
		}
		events = append(events, e)
	}
	return events, nil
}

func appendEvent(ctx context.Context, c *control, f *os.File, event journalEvent) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateControl(c.root); err != nil {
		return err
	}
	if err := sameEntry(c.root, journalName, f); err != nil {
		return err
	}
	if err := sameEntry(c.root, lockName, c.lock); err != nil {
		return err
	}
	b, err := json.Marshal(event)
	if err != nil {
		return err
	}
	b = append(b, '\n')
	_, err = f.Write(b)
	if err != nil {
		return err
	}
	return f.Sync()
}

// missingLibrary says an explicit library folder does not exist. Nemalo
// never creates one, so the person names an existing folder. It matches
// os.ErrNotExist.
type missingLibrary string

func (m missingLibrary) Error() string {
	return "library folder " + string(m) + " does not exist; a library is an existing folder, so create it first"
}

func (missingLibrary) Is(target error) bool { return target == os.ErrNotExist }

// MissingLibraryPath reports the folder a caller named when it does not exist.
func MissingLibraryPath(err error) (string, bool) {
	var missing missingLibrary
	if !errors.As(err, &missing) {
		return "", false
	}
	return string(missing), true
}

func openControl(directory string, write bool) (*control, bool, error) {
	return openControlMode(directory, write, false)
}

func openOrCreateControl(directory string) (*control, bool, error) {
	return openControlMode(directory, true, true)
}

func openControlMode(directory string, write, createIfMissing bool) (*control, bool, error) {
	parent, err := safeio.OpenRoot(directory)
	if errors.Is(err, os.ErrNotExist) {
		return nil, false, missingLibrary(directory)
	}
	if err != nil {
		return nil, false, fmt.Errorf("explicit library root: %w", err)
	}
	defer parent.Close()
	created := false
	info, err := parent.Lstat(".nemalo")
	if errors.Is(err, os.ErrNotExist) {
		if !createIfMissing {
			return nil, false, errNoControl
		}
		if err = parent.Mkdir(".nemalo", 0700); err != nil {
			return nil, false, err
		}
		if err = safeio.SyncDir(parent); err != nil {
			return nil, false, err
		}
		created = true
	} else if err != nil {
		return nil, false, err
	} else if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return nil, false, ErrStateReview
	}
	root, err := safeio.OpenRootIn(parent, ".nemalo")
	if err != nil {
		return nil, false, err
	}
	if !created {
		if err = validateControl(root); err != nil {
			_ = root.Close()
			return nil, false, err
		}
	}
	flags := os.O_RDONLY
	if write {
		flags = os.O_RDWR
	}
	if created {
		flags |= os.O_CREATE | os.O_EXCL
	}
	lock, err := openRegular(root, lockName, flags)
	if err != nil {
		_ = root.Close()
		return nil, false, errors.Join(ErrStateReview, err)
	}
	if err = lockState(lock, write); err != nil {
		_ = lock.Close()
		_ = root.Close()
		return nil, false, err
	}
	if err = sameEntry(root, lockName, lock); err != nil {
		_ = lock.Close()
		_ = root.Close()
		return nil, false, err
	}
	if created {
		if err = safeio.SyncDir(root); err != nil {
			_ = lock.Close()
			_ = root.Close()
			return nil, false, err
		}
	}
	return &control{root: root, lock: lock}, created, nil
}

func validateControl(root *os.Root) (err error) {
	f, err := root.Open(".")
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, f.Close()) }()
	// Seven names are supported. An eighth is already a refusal; an
	// untrusted directory must not cause an unbounded allocation first.
	entries, err := f.ReadDir(8)
	if err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if len(entries) > 7 {
		return ErrStateReview
	}
	seen := map[string]fs.DirEntry{}
	for _, entry := range entries {
		if _, ok := seen[entry.Name()]; ok {
			return ErrStateReview
		}
		seen[entry.Name()] = entry
	}
	for _, name := range []string{lockName, journalName} {
		entry, ok := seen[name]
		if !ok || !entry.Type().IsRegular() {
			return ErrStateReview
		}
		delete(seen, name)
	}
	for name, entry := range seen {
		known := name == operationsName || name == holdingsName || name == cleanupName || name == bookmarkName || name == narrationName
		if !known && entry.Type().IsRegular() {
			return newerFormatError{fmt.Sprintf("unknown control file %q", name)}
		}
		if !known || !entry.Type().IsRegular() {
			return ErrStateReview
		}
	}
	return nil
}

func openRegular(root *os.Root, name string, flags int) (*os.File, error) {
	before, err := root.Lstat(name)
	if err == nil && !before.Mode().IsRegular() {
		return nil, ErrStateReview
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	f, err := safeio.OpenRegular(root, name, before, flags)
	if err != nil {
		return nil, err
	}
	if err = sameEntry(root, name, f); err != nil {
		_ = f.Close()
		return nil, err
	}
	if before != nil {
		after, err := f.Stat()
		if err != nil || !os.SameFile(before, after) {
			_ = f.Close()
			return nil, errors.Join(ErrStateReview, err)
		}
	}
	return f, nil
}

func sameEntry(root *os.Root, name string, f *os.File) error {
	entry, err := root.Lstat(name)
	if err != nil {
		return err
	}
	opened, err := f.Stat()
	if err != nil {
		return err
	}
	if !entry.Mode().IsRegular() || !opened.Mode().IsRegular() || !os.SameFile(entry, opened) {
		return ErrStateReview
	}
	if name == lockName && opened.Size() != 0 {
		return ErrStateReview
	}
	return singleLink(f)
}
