package library

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"time"

	"github.com/blisspixel/nemalo/internal/safeio"
)

// CompactRequest previews or applies lossless compaction and schema_version 2
// capacity upgrade (64 MiB operations.jsonl, 128 MiB holdings.jsonl) for an
// initialized managed library.
type CompactRequest struct {
	Library string
	Apply   bool
	Plan    string
}

// CompactResult describes the previewed or committed compaction state.
type CompactResult struct {
	SchemaVersion            int      `json:"schema_version"`
	Schema                   string   `json:"schema"`
	Applied                  bool     `json:"applied"`
	ApplyRequested           bool     `json:"apply_requested"`
	AlreadyCompacted         bool     `json:"already_compacted"`
	Library                  string   `json:"library"`
	LibraryID                string   `json:"library_id,omitempty"`
	JournalSchemaBefore      int      `json:"journal_schema_before"`
	JournalSchemaAfter       int      `json:"journal_schema_after"`
	OperationsBytesBefore    int64    `json:"operations_bytes_before"`
	OperationsBytesAfter     int64    `json:"operations_bytes_after"`
	HoldingsBytesBefore      int64    `json:"holdings_bytes_before"`
	HoldingsBytesAfter       int64    `json:"holdings_bytes_after"`
	HoldingsCount            int      `json:"holdings_count"`
	CheckpointSequence       int      `json:"checkpoint_sequence"`
	CheckpointHoldingsSHA256 string   `json:"checkpoint_holdings_sha256,omitempty"`
	Plan                     string   `json:"plan,omitempty"`
	Durability               string   `json:"durability"`
	Limitations              []string `json:"limitations"`
}

func compactLimitations() []string {
	return []string{
		"Compaction keeps the latest canonical holding record per asset and replaces superseded history with one SHA-256 checkpoint operation; stored assets and receipts are never moved or deleted.",
		"Applied compaction upgrades journal.jsonl to schema_version 2 (64 MiB operations.jsonl and 128 MiB holdings.jsonl limits). Earlier executables that support only schema_version 1 refuse the upgraded library cleanly with a newer-Nemalo message.",
		"Compaction refuses libraries with pending import or rescan intents or open cleanup operations.",
	}
}

var errPendingCompact = errors.New("a pending journal compaction must finish before writing; run library compact")

func hasPendingCompact(events []operation) bool {
	return len(events) > 0 && events[len(events)-1].Event == "compact_intent"
}

// CompactLibrary previews or atomically applies lossless holding deduplication
// and schema_version 2 checkpoint compaction on a managed library.
func CompactLibrary(ctx context.Context, req CompactRequest) (CompactResult, error) {
	return compactLibraryWithStage(ctx, req, nil)
}

func compactLibraryWithStage(ctx context.Context, req CompactRequest, stage func(string) error) (result CompactResult, err error) {
	result = CompactResult{
		SchemaVersion:  1,
		Schema:         "nemalo-compact/1",
		ApplyRequested: req.Apply,
		Durability:     "preview_no_writes",
		Limitations:    compactLimitations(),
	}
	if req.Library == "" {
		return result, errors.New("library compact requires an explicit initialized library directory")
	}
	if err = ctx.Err(); err != nil {
		return result, err
	}
	abs, err := filepath.Abs(req.Library)
	if err != nil {
		return result, err
	}
	result.Library = abs
	if req.Apply {
		result.Durability = importDurability()
		if !validHash(req.Plan) {
			return result, errors.New("library compact --apply requires a valid 64-hex --plan digest from preview")
		}
	}

	ctrl, _, err := openControl(abs, req.Apply)
	if errors.Is(err, errNoControl) {
		return result, &NotInitialized{Directory: req.Library, Detail: "library compact requires an initialized library"}
	}
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, ctrl.close()) }()

	initEvents, err := readInit(ctrl)
	if err != nil {
		return result, err
	}
	if len(initEvents) != 2 {
		return result, ErrInitializationPending
	}
	result.LibraryID = initEvents[0].LibraryID
	result.JournalSchemaBefore = initEvents[0].SchemaVersion

	events, lines, err := lockedManaged(ctrl, result.LibraryID)
	if err != nil {
		return result, err
	}
	if len(events) > 0 {
		last := events[len(events)-1]
		if last.Event == "import_intent" {
			return result, pendingError(last.Source)
		}
		if last.Event == "rescan_intent" {
			return result, errors.New("a pending rescan must complete before compacting journals; run library rescan or library import")
		}
	}
	cleanupRecords, err := readCleanup(ctrl, result.LibraryID)
	if err != nil {
		return result, err
	}
	if open := openCleanup(cleanupRecords); open != nil {
		return result, errors.New("an open cleanup operation must finish or stop before compacting journals")
	}

	// Build sorted unique latest holdings and deterministic compacted bytes.
	current := latestHoldings(lines)
	ids := make([]string, 0, len(current))
	for id := range current {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	var holdsBuf bytes.Buffer
	for _, id := range ids {
		b, err := recordBytes(current[id])
		if err != nil {
			return result, err
		}
		holdsBuf.Write(b)
	}
	if holdsBuf.Len() > holdsLimitV2 {
		return result, journalFullError(holdingsName)
	}
	holdsAfterBytes := holdsBuf.Bytes()
	holdsSum := sha256.Sum256(holdsAfterBytes)
	holdsSHA := hex.EncodeToString(holdsSum[:])

	pendingCompact := hasPendingCompact(events)
	seq := 1
	if len(events) > 0 {
		seq = events[len(events)-1].Sequence
	}
	if len(events) > 0 && events[0].Event == "checkpoint" && !pendingCompact && len(events) > 1 {
		seq = nextOpSequence(events)
	}
	// If already compacted v2 with identical sorted holdings and single checkpoint, mark idempotent.
	already := !pendingCompact && initEvents[0].SchemaVersion == 2 && len(events) == 1 && events[0].Event == "checkpoint" &&
		events[0].CheckpointHoldingsCount == len(ids) && events[0].CheckpointHoldingsSHA256 == holdsSHA &&
		len(lines) == len(ids)
	if already {
		// Still check exact byte equality in holdings.jsonl to avoid false no-op when unsorted.
		if rawH, rErr := readOptional(ctrl.root, holdingsName, holdsLimitV2); rErr == nil && bytes.Equal(rawH, holdsAfterBytes) {
			result.AlreadyCompacted = true
		}
	}

	opsBefore := controlFileSize(ctrl.root, operationsName)
	holdsBefore := controlFileSize(ctrl.root, holdingsName)

	// Estimate checkpoint record size deterministically with a canonical sample ID/timestamp when previewing.
	sampleOp := operation{
		SchemaVersion:            2,
		Sequence:                 seq,
		LibraryID:                result.LibraryID,
		OperationID:              "operation:00000000000000000000000000000000",
		Event:                    "checkpoint",
		At:                       time.Unix(1700000000, 0).UTC().Format(time.RFC3339Nano),
		CheckpointHoldingsSHA256: holdsSHA,
		CheckpointHoldingsCount:  len(ids),
	}
	sampleOpLine, err := json.Marshal(sampleOp)
	if err != nil {
		return result, err
	}
	sampleOpLine = append(sampleOpLine, '\n')

	planHash, err := canonicalDigest(struct {
		Schema       string `json:"schema"`
		LibraryID    string `json:"library_id"`
		SchemaBefore int    `json:"schema_before"`
		OpsBefore    int64  `json:"ops_before"`
		HoldsBefore  int64  `json:"holds_before"`
		OpsSeq       int    `json:"ops_seq"`
		HoldsCount   int    `json:"holds_count"`
		HoldsSHA256  string `json:"holds_sha256"`
	}{
		Schema:       "nemalo-compact-plan/1",
		LibraryID:    result.LibraryID,
		SchemaBefore: initEvents[0].SchemaVersion,
		OpsBefore:    opsBefore,
		HoldsBefore:  holdsBefore,
		OpsSeq:       seq,
		HoldsCount:   len(ids),
		HoldsSHA256:  holdsSHA,
	})
	if err != nil {
		return result, err
	}

	result.JournalSchemaAfter = 2
	result.OperationsBytesBefore = opsBefore
	result.OperationsBytesAfter = int64(len(sampleOpLine))
	result.HoldingsBytesBefore = holdsBefore
	result.HoldingsBytesAfter = int64(len(holdsAfterBytes))
	result.HoldingsCount = len(ids)
	result.CheckpointSequence = seq
	result.CheckpointHoldingsSHA256 = holdsSHA
	result.Plan = planHash

	if !req.Apply {
		return result, nil
	}
	if req.Plan != planHash {
		return result, ErrPlanChanged
	}
	if result.AlreadyCompacted {
		result.OperationsBytesAfter = opsBefore
		result.Applied = true
		return result, nil
	}

	// Prepare exact v2 journal.jsonl bytes and exact v2 operations.jsonl checkpoint bytes.
	var journalBuf bytes.Buffer
	for _, ev := range initEvents {
		ev.SchemaVersion = 2
		b, err := json.Marshal(ev)
		if err != nil {
			return result, err
		}
		journalBuf.Write(b)
		journalBuf.WriteByte('\n')
	}
	checkpointOp := sampleOp
	checkpointOp.OperationID = newStateID("operation")
	checkpointOp.At = time.Now().UTC().Format(time.RFC3339Nano)
	opBytes, err := json.Marshal(checkpointOp)
	if err != nil {
		return result, err
	}
	opBytes = append(opBytes, '\n')
	result.OperationsBytesAfter = int64(len(opBytes))

	parentRoot, err := safeio.OpenRoot(abs)
	if err != nil {
		return result, err
	}
	defer func() { err = errors.Join(err, parentRoot.Close()) }()
	namedControl, err := parentRoot.Lstat(".nemalo")
	ctrlInfo, ctrlErr := ctrl.root.Stat(".")
	if err != nil || ctrlErr != nil || !namedControl.IsDir() || namedControl.Mode()&os.ModeSymlink != 0 || !os.SameFile(namedControl, ctrlInfo) {
		return result, ErrStateReview
	}

	// Commit in safe, recoverable order:
	// - When already at checkpoint v2, journal a compact_intent before replacing
	//   holdings.jsonl so a crash between holdings.jsonl and operations.jsonl
	//   never leaves lines[:oldCount] failing the previous checkpoint hash.
	// - When upgrading from v1, holdings.jsonl -> journal.jsonl v2 -> operations.jsonl.
	if len(events) > 0 && events[0].Event == "checkpoint" {
		if !pendingCompact {
			intent := checkpointOp
			intent.OperationID = newStateID("operation")
			intent.Event = "compact_intent"
			if err = appendCanonical(ctx, ctrl, operationsName, opsLimitV2+compactIntentReserve, intent); err != nil {
				return result, err
			}
			if err = runStage(stage, "compact_intent"); err != nil {
				return result, err
			}
		}
		if len(holdsAfterBytes) > 0 {
			if err = atomicReplaceControlFile(ctx, parentRoot, ctrl, holdingsName, holdsAfterBytes); err != nil {
				return result, err
			}
		}
		if err = runStage(stage, "holdings"); err != nil {
			return result, err
		}
		if err = atomicReplaceControlFile(ctx, parentRoot, ctrl, operationsName, opBytes); err != nil {
			return result, err
		}
		if err = runStage(stage, "operations"); err != nil {
			return result, err
		}
		result.Applied = true
		return result, nil
	}
	if len(holdsAfterBytes) > 0 {
		if err = atomicReplaceControlFile(ctx, parentRoot, ctrl, holdingsName, holdsAfterBytes); err != nil {
			return result, err
		}
	}
	if err = runStage(stage, "holdings"); err != nil {
		return result, err
	}
	if err = atomicReplaceControlFile(ctx, parentRoot, ctrl, journalName, journalBuf.Bytes()); err != nil {
		return result, err
	}
	if err = runStage(stage, "journal"); err != nil {
		return result, err
	}
	if err = atomicReplaceControlFile(ctx, parentRoot, ctrl, operationsName, opBytes); err != nil {
		return result, err
	}
	if err = runStage(stage, "operations"); err != nil {
		return result, err
	}
	result.Applied = true
	return result, nil
}

func controlFileSize(root *os.Root, name string) int64 {
	if info, err := root.Lstat(name); err == nil && info.Mode().IsRegular() {
		return info.Size()
	}
	return 0
}

func atomicReplaceControlFile(ctx context.Context, parent *os.Root, ctrl *control, target string, data []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := validateControl(ctrl.root); err != nil {
		return err
	}
	if err := sameEntry(ctrl.root, lockName, ctrl.lock); err != nil {
		return err
	}
	if err := safeio.EnsureSpaceIn(parent, int64(len(data))); err != nil {
		return err
	}
	var rnd [8]byte
	if _, err := rand.Read(rnd[:]); err != nil {
		return err
	}
	tmp := ".nemalo-compact-" + hex.EncodeToString(rnd[:]) + ".tmp"
	f, err := parent.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	_, writeErr := f.Write(data)
	syncErr, closeErr := f.Sync(), f.Close()
	if err := errors.Join(writeErr, syncErr, closeErr); err != nil {
		_ = parent.Remove(tmp)
		return err
	}
	if err := parent.Rename(tmp, filepath.ToSlash(filepath.Join(".nemalo", target))); err != nil {
		_ = parent.Remove(tmp)
		return err
	}
	return errors.Join(safeio.SyncDir(ctrl.root), safeio.SyncDir(parent))
}
