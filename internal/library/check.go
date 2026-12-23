package library

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/blisspixel/nemalo/internal/safeio"
)

// CheckIssue is one fact that needs attention. Kind names it; Path is relative
// to the library root when it names a file.
type CheckIssue struct {
	Kind   string `json:"kind"`
	Path   string `json:"path,omitempty"`
	Detail string `json:"detail"`
}

// LibraryCheck is a read-only account of a managed library. Integrity issues
// are stored bytes that are missing, changed, or unaccounted for, unfinished
// operations, and damaged held copies; review counts are holdings that are
// intact but not checked, by reason. Nothing is repaired.
type LibraryCheck struct {
	SchemaVersion int            `json:"schema_version"`
	Library       string         `json:"library"`
	LibraryID     string         `json:"library_id"`
	Healthy       bool           `json:"healthy"`
	Holdings      int            `json:"holdings"`
	Verified      int            `json:"verified"`
	Checked       int            `json:"checked"`
	Review        map[string]int `json:"review_by_reason"`
	Unverified    int            `json:"unverified"`
	Cleanups      int            `json:"cleanups"`
	HeldFiles     int            `json:"held_files"`
	HeldBytes     int64          `json:"held_bytes"`
	Journals      []JournalUsage `json:"journals,omitempty"`
	Issues        []CheckIssue   `json:"issues"`
	Next          []string       `json:"next"`
	Limitations   []string       `json:"limitations"`
	StartAfter    string         `json:"start_after,omitempty"`
	ResumeAfter   string         `json:"resume_after,omitempty"`
}

var (
	checkByteBudget int64 = 64 << 30
)

const (
	maxCheckIssues = 1000
)

// CheckLibrary verifies every current holding's stored bytes, finds files in
// the store that no holding accounts for, reports unfinished operations, and
// verifies the held copies of every cleanup against its manifest. It takes the
// shared reader lock and writes nothing.
func CheckLibrary(ctx context.Context, directory string) (r LibraryCheck, err error) {
	return CheckLibraryFrom(ctx, directory, "")
}

// CheckLibraryFrom runs the same read-only library check starting after the
// holding with asset ID startAfter (empty checks from the first holding). All
// holdings remain tracked as known store paths so assets/ accounting stays
// complete across multi-pass checks of libraries larger than checkByteBudget.
func CheckLibraryFrom(ctx context.Context, directory, startAfter string) (r LibraryCheck, err error) {
	r = LibraryCheck{SchemaVersion: 1, Review: map[string]int{}, Issues: []CheckIssue{}, Next: []string{}, Limitations: []string{
		"Check verifies sizes and SHA-256 of stored and held bytes. It does not rescan, repair, move, or delete anything.",
		"A healthy library can still hold review items: limited checks and scans are evidence, not a safety guarantee.",
		"Files outside assets/ and cleanup/ in the library folder are yours and are not examined.",
	}}
	if startAfter != "" {
		if !validAssetID(startAfter) {
			return r, errors.New("check --after requires an exact sha256: asset ID")
		}
		r.StartAfter = startAfter
	}
	abs, err := filepath.Abs(directory)
	if err != nil {
		return r, err
	}
	r.Library = abs
	state, err := LibraryStatus(ctx, abs)
	if err != nil {
		return r, err
	}
	if state.Status != "initialized" {
		return r, &NotInitialized{Directory: directory, Detail: fmt.Sprintf("check requires an initialized library; control state is %q", state.Status)}
	}
	r.LibraryID = state.LibraryID
	r.Journals = state.Journals
	ctx, cancel := context.WithTimeout(ctx, time.Hour)
	defer cancel()
	store, err := safeio.OpenRoot(abs)
	if err != nil {
		return r, err
	}
	defer func() { err = errors.Join(err, store.Close()) }()
	control, _, err := openControl(abs, false)
	if err != nil {
		return r, err
	}
	defer control.close()
	events, lines, err := lockedManaged(control, state.LibraryID)
	if err != nil {
		return r, err
	}
	records, err := readCleanup(control, state.LibraryID)
	if err != nil {
		return r, err
	}
	issue := func(kind, p, detail string) {
		if len(r.Issues) < maxCheckIssues {
			r.Issues = append(r.Issues, CheckIssue{Kind: kind, Path: p, Detail: detail})
		} else if len(r.Issues) == maxCheckIssues {
			r.Issues = append(r.Issues, CheckIssue{Kind: "more_issues", Detail: "further issues were not listed"})
		}
	}

	for _, name := range []string{operationsName, holdingsName, cleanupName, bookmarkName, narrationName} {
		if tornTail(control.root, name) {
			issue("interrupted_journal_write", ".nemalo/"+name, "an interrupted write, such as a full disk, left an incomplete last line; it holds no record, and a subsequent authorized append to that journal removes it")
		}
	}
	// Unfinished operations.
	if n := len(events); n > 0 {
		switch events[n-1].Event {
		case "import_intent":
			issue("pending_import", "", "an import of "+events[n-1].Source+" was interrupted; repeat it to finish")
		case "rescan_intent":
			issue("pending_rescan", events[n-1].Source, "a rescan was interrupted; the next library write finishes it")
		case "compact_intent":
			issue("pending_compact", "", "a journal compaction was interrupted; run library compact to finish")
		}
	}
	if open := openCleanup(records); open != nil {
		issue("pending_"+strings.TrimSuffix(open.Event, "_started"), "", open.CleanupID+" was interrupted; finish it or close it with --stop")
	}

	// Current holdings against stored bytes.
	budget := checkByteBudget
	current := latestList(lines)
	known := make(map[string]bool, len(current))
	startIdx := 0
	foundAfter := startAfter == ""
	for i, h := range current {
		r.Holdings++
		known[h.Path] = true
		if startAfter != "" && h.ID == startAfter {
			startIdx = i + 1
			foundAfter = true
		}
	}
	if !foundAfter {
		return r, errors.New("check --after asset ID is not present in managed holdings")
	}
	budgetExhausted := false
	lastCheckedID := ""
	for _, h := range current[startIdx:] {
		if err := ctx.Err(); err != nil {
			return r, err
		}
		if budgetExhausted || h.Bytes > budget {
			budgetExhausted = true
			r.Unverified++
			if r.ResumeAfter == "" && lastCheckedID != "" {
				r.ResumeAfter = lastCheckedID
			}
			issue("unverified", h.Path, "the check's byte budget was spent before this holding")
			continue
		}
		budget -= h.Bytes
		lastCheckedID = h.ID
		hashErr := hashAgrees(ctx, store, h.Path, h.Bytes, h.SHA256)
		if hashErr == nil {
			if n, err := regularLinkCount(store, h.Path); err != nil || n != 1 {
				hashErr = errStoredObject
			}
		}
		switch {
		case errors.Is(hashErr, os.ErrNotExist):
			issue("missing", h.Path, "the stored file of "+h.ID+" is missing")
			continue
		case hashErr != nil:
			if ctx.Err() != nil {
				return r, ctx.Err()
			}
			issue("changed", h.Path, "the stored file of "+h.ID+" no longer has its recorded bytes, or is linked elsewhere")
			continue
		}
		r.Verified++
		if h.Status == "checked" {
			r.Checked++
		} else {
			r.Review[h.Reason]++
		}
	}

	// Files in the store that no holding accounts for.
	err = fs.WalkDir(store.FS(), "assets", func(p string, d fs.DirEntry, walkErr error) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		if walkErr != nil {
			if p == "assets" && errors.Is(walkErr, fs.ErrNotExist) {
				return fs.SkipDir
			}
			issue("unreadable", p, walkErr.Error())
			return nil
		}
		if d.IsDir() {
			return nil
		}
		switch {
		case known[p]:
		case strings.HasSuffix(p, ".partial"):
			issue("partial", p, "an unfinished copy from an interrupted import; the next import of its source finishes or replaces it")
		case d.Type()&fs.ModeSymlink != 0 || !d.Type().IsRegular():
			issue("unexpected", p, "not a regular file; the store holds only regular files")
		default:
			issue("untracked", p, "no holding records this file")
		}
		return nil
	})
	if err != nil {
		return r, err
	}

	// Held copies of every cleanup against its manifest.
	held, err := checkHeld(ctx, store, records, state.LibraryID, &budget, &budgetExhausted, issue)
	if err != nil {
		return r, err
	}
	r.Cleanups, r.HeldFiles, r.HeldBytes = held.cleanups, held.files, held.bytes
	r.Unverified += held.unverified
	if held.unverified > 0 && r.ResumeAfter == "" && lastCheckedID != "" {
		r.ResumeAfter = lastCheckedID
	}

	if r.Unverified > 0 {
		if r.ResumeAfter != "" {
			r.Next = append(r.Next, "Some bytes were not verified within the check's budget; continue read-only with --after "+r.ResumeAfter+".")
		} else {
			r.Next = append(r.Next, "Some bytes were not verified within the check's budget; run check again on a smaller library or after audit.")
		}
	}
	if scans := r.Review["unscanned"] + r.Review["scan_unavailable"] + r.Review["scan_incomplete"] + r.Review["scan_not_scanned"]; scans > 0 {
		r.Next = append(r.Next, fmt.Sprintf("%d holding(s) lack usable scan evidence: run library rescan --apply.", scans))
	}
	if r.Cleanups > 0 && r.HeldFiles > 0 {
		r.Next = append(r.Next, "Held cleanup sources can be returned with library restore, or removed with library purge once the library holds them.")
	}
	for _, j := range r.Journals {
		if j.Warning {
			r.Next = append(r.Next, fmt.Sprintf("Journal %s is at %d%% (%d/%d bytes); run nemalo library status and split new acquisitions into a new library directory before writes refuse with journal_full.", j.Name, j.Percent, j.Bytes, j.LimitBytes))
		}
	}
	r.Healthy = len(r.Issues) == 0
	if !r.Healthy {
		return r, errors.New("the library needs attention; see issues. Nothing was changed")
	}
	return r, nil
}

type heldSummary struct {
	cleanups, files, unverified int
	bytes                       int64
}

// checkHeld verifies each completed cleanup's held copies that its journal
// says were moved and not restored since, and reports cleanup folders with
// no journal record.
func checkHeld(ctx context.Context, store *os.Root, records []cleanupRecord, libraryID string, budget *int64, budgetExhausted *bool, issue func(kind, p, detail string)) (heldSummary, error) {
	var s heldSummary
	started := map[string]cleanupRecord{}
	for _, rec := range records {
		if rec.Event == "cleanup_started" {
			started[rec.CleanupID] = rec
		}
	}
	ids := make([]string, 0, len(started))
	for id := range started {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		if err := ctx.Err(); err != nil {
			return s, err
		}
		s.cleanups++
		m, err := readManifest(store, started[id], libraryID)
		if err != nil {
			issue("cleanup_manifest", holdingSlash(id)+"/manifest.json", "the manifest of "+id+" is missing or does not match its journal record")
			continue
		}
		for _, e := range m.Entries {
			if e.Disposition != "move" {
				continue
			}
			for _, f := range e.Files {
				held := path.Join(holdingSlash(id), "files", f.Path)
				info, err := store.Lstat(filepath.FromSlash(held))
				if errors.Is(err, os.ErrNotExist) {
					continue // not moved, or restored
				}
				if *budgetExhausted || f.Bytes > *budget {
					*budgetExhausted = true
					s.unverified++
					issue("unverified", held, "the check's byte budget was spent before this held copy")
					continue
				}
				*budget -= f.Bytes
				// An unreadable or mismatched copy is reported, never treated as held.
				ok := false
				if err == nil && info.Mode().IsRegular() {
					ok, _ = heldCopy(ctx, store, held, f)
				}
				if ctx.Err() != nil {
					return s, ctx.Err()
				}
				if !ok {
					issue("held_changed", held, "a held cleanup copy no longer has its planned bytes")
					continue
				}
				s.files++
				s.bytes += f.Bytes
			}
		}
	}
	// A cleanup folder without a journal record is left from an interruption
	// before the cleanup began; it holds at most a manifest.
	dirs, err := fs.ReadDir(store.FS(), cleanupDir)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return s, err
	}
	for _, d := range dirs {
		if _, ok := started["cleanup:"+d.Name()]; !ok {
			issue("cleanup_orphan", path.Join(cleanupDir, d.Name()), "no cleanup journal record names this folder; it was left before a cleanup began")
		}
	}
	return s, nil
}
