package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/langtag"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/present"
)

func cmdLibraryInitStatus(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok {
		return rc.write(nil, errors.New("use library "+rc.action+" [DIRECTORY]"), 2)
	}
	var r library.State
	var err error
	if rc.action == "init" {
		r, err = rc.service.InitializeLibrary(rc.ctx, lib)
	} else {
		r, err = rc.service.LibraryStatus(rc.ctx, lib)
	}
	if err != nil {
		code := rc.write(r, err, 1)
		if rc.action == "init" {
			if dir, ok := library.MissingLibraryPath(err); ok {
				rc.hint(present.NextMissingLibrary(dir))
			}
		}
		return code
	}
	return rc.write(r, nil, 0)
}

func cmdLibraryImport(rc *runCtx) int {
	lib, src, ok := rc.resolveLibraryPair()
	if !ok {
		return rc.write(nil, errors.New("use library import [LIBRARY] SOURCE"), 2)
	}
	if rc.v.planDigest != "" && !rc.v.apply {
		return rc.write(nil, errors.New("--plan applies with --apply"), 2)
	}
	data, err := rc.service.Import(rc.ctx, library.ImportRequest{
		Library: lib, Source: src, Scan: rc.v.checkOptions.Scan, Apply: rc.v.apply, Plan: rc.v.planDigest,
	})
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(importFailureHint(data, err))
		return code
	}
	return rc.guide(rc.next(rc.write(data, nil, 0), present.NextAfterImport(data, stdoutIsTerminal(rc.out))), data.Antivirus, rc.v.checkOptions.Scan)
}

func cmdLibraryIngest(rc *runCtx) int {
	lib, folder, ok := rc.resolveLibraryPair()
	if !ok {
		return rc.write(nil, errors.New("use library ingest [LIBRARY] FOLDER [--apply] [--scan]"), 2)
	}
	data, err := rc.service.Ingest(rc.ctx, library.IngestRequest{
		Library: lib, Folder: folder, Apply: rc.v.apply, Scan: rc.v.checkOptions.Scan,
	})
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}

func cmdLibraryList(rc *runCtx) int {
	target, ok := rc.resolveSingleLibrary()
	if !ok {
		return rc.write(nil, errors.New("use library list [CATALOG|LIBRARY]"), 2)
	}
	if rc.v.limit < 1 || rc.v.limit > 100 || rc.v.offset < 0 || rc.v.offset > 100000 || len(rc.v.query) > 1000 {
		return rc.write(nil, errors.New("library list requires limit 1-100, offset 0-100000, and query at most 1000 bytes"), 2)
	}
	if !library.ValidFormatFilter(rc.v.format) {
		return rc.write(nil, errors.New("format filter must be all, epub, pdf, mp3, m4b, or m4a"), 2)
	}
	if !library.ValidStatusFilter(rc.v.holdingStatus) {
		return rc.write(nil, errors.New("status filter must be all, checked, or review"), 2)
	}
	if rc.v.languageFilter != "" {
		if _, ok := langtag.Base(rc.v.languageFilter); !ok {
			return rc.write(nil, errors.New("language filter must be a language tag or code, such as en, en-US, or eng"), 2)
		}
	}
	info, statErr := os.Lstat(target)
	managedDir := (statErr == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0) ||
		(errors.Is(statErr, os.ErrNotExist) && !strings.HasSuffix(strings.ToLower(target), ".json"))
	if managedDir {
		r, err := rc.service.ManagedHoldingsFiltered(rc.ctx, target, library.ManagedFilter{
			Query: rc.v.query, Format: rc.v.format, Status: rc.v.holdingStatus,
			Language: rc.v.languageFilter, Limit: rc.v.limit, Offset: rc.v.offset,
		})
		if err != nil {
			code := rc.write(r, err, 1)
			rc.hint(uninitializedHint(err, target))
			return code
		}
		return rc.write(r, nil, 0)
	}
	if rc.v.holdingStatus != "all" || rc.v.languageFilter != "" {
		return rc.write(nil, errors.New("--status and --language apply to a managed library directory, not a snapshot catalog"), 2)
	}
	r, err := rc.service.HoldingsFormat(target, rc.v.query, rc.v.format, rc.v.limit, rc.v.offset)
	if err != nil {
		return rc.write(r, err, 1)
	}
	return rc.write(r, nil, 0)
}

func cmdLibraryAudit(rc *runCtx) int {
	target, ok := rc.resolveSingleLibrary()
	if !ok {
		return rc.write(nil, errors.New("use library audit [CATALOG|LIBRARY] [--root DIRECTORY]"), 2)
	}
	snapshotFlags := rc.visited("root") || rc.visited("max-entries") || rc.visited("max-depth") || rc.visited("max-file-bytes") || rc.visited("max-total-bytes")
	info, statErr := os.Lstat(target)
	missingDir := errors.Is(statErr, os.ErrNotExist) && !strings.HasSuffix(strings.ToLower(target), ".json") && !snapshotFlags
	if statErr != nil && !missingDir {
		return rc.write(nil, statErr, 1)
	}
	if missingDir || (statErr == nil && info.IsDir() && info.Mode()&os.ModeSymlink == 0) {
		if snapshotFlags {
			return rc.write(nil, errors.New("managed library audit accepts only the library directory"), 2)
		}
		managed, err := rc.service.AuditManaged(rc.ctx, target)
		if err != nil {
			code := rc.write(managed, err, 1)
			rc.hint(uninitializedHint(err, target))
			return code
		}
		return rc.write(managed, nil, 0)
	}
	if rc.v.auditRoot == "" {
		return rc.write(nil, errors.New("library audit requires an explicit --root DIRECTORY"), 2)
	}
	if err := validateInventoryLimits(rc.v.limits); err != nil {
		return rc.write(nil, err, 2)
	}
	r, err := rc.service.Audit(rc.ctx, target, rc.v.auditRoot, rc.v.limits)
	if err != nil {
		return rc.write(r, err, 1)
	}
	return rc.write(r, nil, 0)
}

func cmdLibraryCheck(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok {
		return rc.write(nil, errors.New("use library check [LIBRARY] [--after sha256:HASH]"), 2)
	}
	data, err := rc.service.CheckLibraryFrom(rc.ctx, lib, rc.v.checkAfter)
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}

func cmdLibrarySnapshot(rc *runCtx) int {
	if rc.flags.NArg() != 1 || rc.v.output == "" {
		return rc.write(nil, errors.New("library snapshot requires DIRECTORY and --output FILE outside its root"), 2)
	}
	if err := validateInventoryLimits(rc.v.limits); err != nil {
		return rc.write(nil, err, 2)
	}
	r, err := rc.service.Snapshot(rc.ctx, rc.flags.Arg(0), rc.v.output, rc.v.limits, rc.v.assess)
	if err != nil {
		return rc.write(r, err, 1)
	}
	return rc.write(r, nil, 0)
}

func cmdLibraryRecordings(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok {
		return rc.write(nil, errors.New("use library recordings [LIBRARY] [--source archive:ITEM]"), 2)
	}
	filter := ""
	if rc.visited("source") {
		filter = rc.v.source
	}
	data, err := rc.service.Recordings(rc.ctx, lib, filter)
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}

func cmdLibraryNarration(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok || (rc.v.narrationFile == "") == (rc.v.retractNarration == "") || rc.v.apply != (rc.v.planDigest != "") {
		return rc.write(nil, errors.New("use library narration [LIBRARY] --declaration FILE or --retract ID to preview; then add --apply --plan DIGEST"), 2)
	}
	data, err := rc.service.DeclareNarration(rc.ctx, library.NarrationRequest{
		Library: lib, File: rc.v.narrationFile, Retract: rc.v.retractNarration, Apply: rc.v.apply, Plan: rc.v.planDigest,
	})
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}

func cmdLibraryRelated(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok {
		return rc.write(nil, errors.New("use library related [LIBRARY] [--asset sha256:HASH] [--limit 10] [--offset 0]"), 2)
	}
	if rc.v.limit < 1 || rc.v.limit > library.MaxRelatedGroups || rc.v.offset < 0 {
		return rc.write(nil, fmt.Errorf("library related requires --limit 1-%d and --offset >= 0", library.MaxRelatedGroups), 2)
	}
	if id := rc.v.contentRequest.AssetID; id != "" && (!strings.HasPrefix(id, "sha256:") || len(id) != 71 || strings.Trim(id[7:], "0123456789abcdef") != "") {
		return rc.write(nil, errors.New("library related --asset must be sha256: followed by 64 lowercase hex characters"), 2)
	}
	data, err := rc.service.Related(rc.ctx, library.RelatedRequest{
		Directory: lib, Holding: rc.v.contentRequest.AssetID, Limit: rc.v.limit, Offset: rc.v.offset,
	})
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}

func cmdLibraryCitation(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok || rc.v.contentRequest.AssetID == "" {
		return rc.write(nil, errors.New("use library citation [LIBRARY] --asset sha256:HASH [--format csl|bibtex|ris] [--package] [--json]"), 2)
	}
	citeFormat := "csl"
	if rc.visited("format") {
		citeFormat = rc.v.format
	}
	switch citeFormat {
	case "csl", "bibtex", "ris":
	default:
		return rc.write(nil, errors.New("citation --format must be csl, bibtex, or ris"), 2)
	}
	if rc.v.jsonMode && citeFormat != "csl" {
		return rc.write(nil, errors.New("use --format bibtex or --format ris without --json; JSON output always uses nemalo-citation/1"), 2)
	}
	data, err := rc.service.CitationWithOptions(rc.ctx, lib, rc.v.contentRequest.AssetID, app.CitationOptions{IncludePackage: rc.v.citePackage})
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	if !rc.v.jsonMode {
		switch citeFormat {
		case "bibtex":
			if _, err := io.WriteString(rc.out, present.CitationBibTeX(data)); err != nil {
				return 1
			}
			return 0
		case "ris":
			if _, err := io.WriteString(rc.out, present.CitationRIS(data)); err != nil {
				return 1
			}
			return 0
		}
	}
	return rc.write(data, nil, 0)
}

func cmdLibraryEvidenceCheck(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok || len(rc.v.evidenceRefs) == 0 {
		return rc.write(nil, errors.New("use library evidence-check [LIBRARY] --ref TOKEN [--ref TOKEN ...]"), 2)
	}
	if len(rc.v.evidenceRefs) > 100 {
		return rc.write(nil, errors.New("evidence check accepts 1 to 100 --ref tokens"), 2)
	}
	data, err := rc.service.CheckEvidence(rc.ctx, lib, rc.v.evidenceRefs)
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}

func cmdLibraryCompact(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok || rc.v.apply != (rc.v.planDigest != "") {
		return rc.write(nil, errors.New("use library compact [LIBRARY] to preview, then add --apply --plan DIGEST"), 2)
	}
	data, err := rc.service.CompactLibrary(rc.ctx, library.CompactRequest{
		Library: lib,
		Apply:   rc.v.apply,
		Plan:    rc.v.planDigest,
	})
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}

func cmdLibraryCleanup(rc *runCtx) int {
	if rc.v.stop {
		lib, ok := rc.resolveSingleLibrary()
		if !ok || rc.v.apply || rc.v.planDigest != "" {
			return rc.write(nil, errors.New("use library cleanup [LIBRARY] --stop"), 2)
		}
		data, err := rc.service.Cleanup(rc.ctx, library.CleanupRequest{Library: lib, Folder: lib, Stop: true})
		if err != nil {
			code := rc.write(data, err, 1)
			rc.hint(uninitializedHint(err, lib))
			return code
		}
		return rc.write(data, nil, 0)
	}
	lib, folder, ok := rc.resolveLibraryPair()
	if !ok || rc.v.apply != (rc.v.planDigest != "") {
		return rc.write(nil, errors.New("use library cleanup [LIBRARY] FOLDER to preview, then add --apply --plan DIGEST"), 2)
	}
	data, err := rc.service.Cleanup(rc.ctx, library.CleanupRequest{Library: lib, Folder: folder, Apply: rc.v.planDigest})
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}

func cmdLibraryRestore(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok || rc.v.cleanupID == "" || (rc.v.stop && rc.v.apply) {
		return rc.write(nil, errors.New("use library restore [LIBRARY] --cleanup ID [--apply | --stop]"), 2)
	}
	data, err := rc.service.Restore(rc.ctx, library.RestoreRequest{
		Library: lib, CleanupID: rc.v.cleanupID, Apply: rc.v.apply, Stop: rc.v.stop,
	})
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}

func cmdLibraryPurge(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok || rc.v.cleanupID == "" || rc.v.apply != (rc.v.planDigest != "") || (rc.v.stop && rc.v.apply) {
		return rc.write(nil, errors.New("use library purge [LIBRARY] --cleanup ID to preview, then add --apply --plan DIGEST; --stop closes a pending purge"), 2)
	}
	data, err := rc.service.Purge(rc.ctx, library.PurgeRequest{
		Library: lib, CleanupID: rc.v.cleanupID, Apply: rc.v.planDigest, Stop: rc.v.stop,
	})
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}

func cmdLibraryRescan(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok {
		return rc.write(nil, errors.New("use library rescan [LIBRARY] [--apply]"), 2)
	}
	data, err := rc.service.Rescan(rc.ctx, library.RescanRequest{Library: lib, Apply: rc.v.apply})
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}

func cmdLibraryOpenExport(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok || rc.v.contentRequest.AssetID == "" || (rc.action == "export" && rc.v.output == "") {
		suffix := " [--app APPLICATION]"
		if rc.action == "export" {
			suffix = " --output DIRECTORY"
		}
		return rc.write(nil, fmt.Errorf("use library %s [LIBRARY] --asset sha256:HASH%s", rc.action, suffix), 2)
	}
	var data library.ExportResult
	var err error
	if rc.action == "open" {
		data, err = rc.service.Open(rc.ctx, lib, rc.v.contentRequest.AssetID, rc.v.application)
	} else {
		data, err = rc.service.Export(rc.ctx, library.ExportRequest{Library: lib, AssetID: rc.v.contentRequest.AssetID, Directory: rc.v.output})
	}
	if err != nil {
		code := rc.write(data, err, 1)
		rc.hint(uninitializedHint(err, lib))
		return code
	}
	return rc.write(data, nil, 0)
}
