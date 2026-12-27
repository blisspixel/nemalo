package cli

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/present"
	"github.com/blisspixel/nemalo/internal/reader"
	"github.com/blisspixel/nemalo/internal/tui"
)

func cmdContentCapabilities(rc *runCtx) int {
	if rc.flags.NArg() != 0 {
		return rc.write(nil, errors.New("content capabilities takes no arguments"), 2)
	}
	return rc.write(rc.service.ContentCapabilities(), nil, 0)
}

func cmdContentSearch(rc *runCtx) int {
	if rc.v.query == "" || rc.flags.NArg() > 1 || (rc.flags.NArg() == 1 && rc.visited("library")) {
		return rc.write(nil, errors.New("use content search [LIBRARY] --query TEXT"), 2)
	}
	lib, ok := rc.resolveSingleLibrary()
	if !ok || lib == "" {
		return rc.write(nil, errors.New("content search needs [LIBRARY] or --library DIRECTORY (or configured library)"), 2)
	}
	req := app.PassageRequest{
		Library: lib, Query: rc.v.query, Format: rc.v.format, Status: rc.v.holdingStatus,
		Language: rc.v.languageFilter, Holdings: append([]string(nil), rc.v.holdings...),
		Collection: rc.v.collectionFile, Limit: rc.v.limit, Continuation: rc.v.contentRequest.Cursor,
	}
	rc.passageReq = req
	data, err := rc.service.SearchPassages(rc.ctx, req)
	if err != nil {
		code := passageFailureCode(err, data)
		outData := any(nil)
		if data.Status == "cancelled" {
			outData = data
		}
		exit := rc.write(outData, err, code)
		rc.hint(uninitializedHint(err, lib))
		return exit
	}
	return rc.write(data, nil, 0)
}

func passageFailureCode(err error, data app.PassageResult) int {
	if data.Status == "cancelled" {
		return 1
	}
	if _, ok := library.MissingLibraryPath(err); ok {
		return 1
	}
	var notInit *library.NotInitialized
	if errors.As(err, &notInit) || errors.Is(err, library.ErrNeedsInit) || errors.Is(err, os.ErrNotExist) || errors.Is(err, os.ErrPermission) || errors.Is(err, library.ErrBusy) || errors.Is(err, library.ErrStateReview) {
		return 1
	}
	msg := strings.ToLower(err.Error())
	if strings.Contains(msg, "passage query") || strings.Contains(msg, "passage search") || strings.Contains(msg, "format filter") || strings.Contains(msg, "status filter") || strings.Contains(msg, "language filter") || strings.Contains(msg, "holding id") || strings.Contains(msg, "invalid passage continuation") || strings.Contains(msg, "outside this selection") {
		return 2
	}
	return 1
}

func cmdContentAccess(rc *runCtx) int {
	catalog, root, ok := rc.resolveContentTarget()
	if !ok {
		return rc.write(nil, errors.New("use content "+rc.action+" [CATALOG|LIBRARY] [--root DIRECTORY] --asset sha256:HASH"), 2)
	}
	if root == "" && !strings.HasSuffix(strings.ToLower(catalog), ".json") {
		// Allow missing library directory to reach content.Get and produce an
		// operational exit 1 (missing_library/not_found) rather than usage exit 2.
		root = catalog
	}
	req := rc.v.contentRequest
	req.Catalog, req.Root = catalog, root
	req.UnitsOnly = rc.action == "units" || rc.action == "navigation" || rc.action == "pages"
	req.Decode = rc.v.checkOptions.Decode
	req.MaxBytesExplicit = rc.visited("max-bytes")
	if rc.visited("packet") {
		p := rc.v.packet
		req.Packet = &p
	}
	if rc.visited("pcm-sample") {
		s := rc.v.pcmSample
		req.PCMSample = &s
	}
	if code, failed := applyContentAction(rc, &req); failed {
		return code
	}
	rc.v.contentRequest = req
	if err := req.Validate(); err != nil {
		return rc.write(nil, err, 2)
	}
	if req.Cursor != "" && (rc.visited("unit") || rc.visited("text-offset")) {
		return rc.write(nil, errors.New("cursor cannot be combined with explicit unit or text-offset"), 2)
	}
	r, err := rc.service.Content(rc.ctx, req)
	if err != nil {
		code := rc.write(r, err, 1)
		rc.hint(uninitializedHint(err, catalog))
		return code
	}
	return rc.write(r, nil, 0)
}

func applyContentAction(rc *runCtx, req *content.Request) (int, bool) {
	switch rc.action {
	case "locate":
		if rc.v.findText == "" {
			return rc.write(nil, errors.New("use content locate [CATALOG|LIBRARY] [--root DIRECTORY] --asset sha256:HASH --text TEXT"), 2), true
		}
		req.Find = rc.v.findText
	case "pages":
		if req.Representation != "" && req.Representation != "epub-page-list/1" {
			return rc.write(nil, errors.New("content pages lists representation epub-page-list/1"), 2), true
		}
		req.Representation = "epub-page-list/1"
	case "navigation":
		if req.Representation != "" && req.Representation != "epub-nav/1" {
			return rc.write(nil, errors.New("content navigation lists representation epub-nav/1"), 2), true
		}
		req.Representation = "epub-nav/1"
	case "source":
		req.Representation = "epub-source/1"
	case "resource":
		req.Representation = "epub-structure/1"
		req.Resource = true
	}
	return 0, false
}

func cmdRead(rc *runCtx) int {
	if rc.v.jsonMode {
		return rc.write(nil, errors.New("read is interactive and has no --json"), 2)
	}
	catalog, root, ok := rc.resolveContentTarget()
	if !ok {
		return rc.write(nil, errors.New("use read [LIBRARY|CATALOG] [--root DIRECTORY] --asset sha256:HASH"), 2)
	}
	if root == "" {
		return rc.write(nil, fmt.Errorf("read needs --root; for a managed library use the same folder: --root %s", catalog), 2)
	}
	if rc.v.contentRequest.AssetID == "" {
		return rc.write(nil, errors.New("read needs --asset sha256:HASH"), 2)
	}
	if err := content.ValidateAssetID(rc.v.contentRequest.AssetID); err != nil {
		return rc.write(nil, err, 2)
	}
	if !stdinTerminal() {
		code := rc.write(nil, errors.New("read requires an interactive terminal"), 2)
		if c := present.ContentReadCommand(catalog, root, rc.v.contentRequest.AssetID); c != "" {
			rc.hint("For text without a terminal, use " + c + "\n")
		}
		return code
	}
	modeCount := 0
	for _, set := range []bool{rc.v.speed, rc.v.guided, rc.v.speak} {
		if set {
			modeCount++
		}
	}
	if modeCount > 1 {
		return rc.write(nil, errors.New("use at most one of --speed, --guided, or --speak"), 2)
	}
	if rc.v.rate < reader.MinRate || rc.v.rate > reader.MaxRate {
		return rc.write(nil, fmt.Errorf("--rate must be %d through %d words per minute", reader.MinRate, reader.MaxRate), 2)
	}
	req := rc.v.contentRequest
	req.Catalog, req.Root = catalog, root
	if err := req.Validate(); err != nil {
		return rc.write(nil, err, 2)
	}
	stop, err := readTerminal(rc.ctx, rc.service, rc.out, tui.ReadOptions{
		Catalog: req.Catalog, Root: req.Root, Asset: req.AssetID,
		Start:  reader.Position{Unit: req.Unit, Offset: req.Offset},
		Speed:  rc.v.speed,
		Guided: rc.v.guided,
		Speak:  rc.v.speak,
		Rate:   rc.v.rate,
		Theme:  rc.cfg.Theme,
	})
	if err != nil {
		return rc.write(nil, err, 1)
	}
	if stop != nil {
		if _, err = fmt.Fprintf(rc.out, "%s\nTo return there, repeat this command with --unit %d --text-offset %d.\n", stop.Summary, stop.At.Unit, stop.At.Offset); err != nil {
			return 1
		}
	}
	return 0
}

func cmdBookmark(rc *runCtx) int {
	lib, ok := rc.resolveSingleLibrary()
	if !ok {
		return rc.write(nil, errors.New("use bookmark "+rc.action+" [LIBRARY]"), 2)
	}
	fail := func(data any, err error) int {
		if err != nil {
			switch value := data.(type) {
			case library.BookmarkState:
				if value.LibraryID == "" {
					data = nil
				}
			case library.Bookmark:
				if value.ID == "" {
					data = nil
				}
			case app.BookmarkResume:
				if value.Status == "" {
					data = nil
				}
			}
			exit := rc.write(data, err, 1)
			rc.hint(uninitializedHint(err, lib))
			return exit
		}
		return rc.write(data, nil, 0)
	}
	switch rc.action {
	case "enable":
		data, err := rc.service.EnableBookmarks(rc.ctx, lib)
		return fail(data, err)
	case "disable":
		data, err := rc.service.DisableBookmarks(rc.ctx, lib)
		return fail(data, err)
	case "list":
		data, err := rc.service.ListBookmarks(rc.ctx, lib)
		return fail(data, err)
	case "save":
		req := rc.v.contentRequest
		if req.Cursor == "" && (req.AssetID == "" || req.Representation == "" || rc.v.representationID == "") {
			return rc.write(nil, errors.New("use bookmark save [LIBRARY] --asset sha256:HASH --cursor TOKEN (or --representation ID --representation-id sha256:HASH --unit N --text-offset N)"), 2)
		}
		data, err := rc.service.SaveBookmark(rc.ctx, app.BookmarkSave{
			Library: lib, AssetID: req.AssetID, Representation: req.Representation,
			RepresentationID: rc.v.representationID, Unit: req.Unit, Offset: req.Offset, Cursor: req.Cursor,
		})
		return fail(data, err)
	case "note":
		if rc.v.contentRequest.AssetID == "" {
			return rc.write(nil, errors.New("use bookmark note [LIBRARY] --asset sha256:HASH [--text NOTE]"), 2)
		}
		data, err := rc.service.SetBookmarkNote(rc.ctx, lib, rc.v.contentRequest.AssetID, rc.v.findText)
		return fail(data, err)
	case "delete":
		if rc.v.contentRequest.AssetID == "" {
			return rc.write(nil, errors.New("use bookmark delete [LIBRARY] --asset sha256:HASH"), 2)
		}
		data, err := rc.service.DeleteBookmark(rc.ctx, lib, rc.v.contentRequest.AssetID)
		return fail(data, err)
	case "export":
		if rc.v.output == "" {
			return rc.write(nil, errors.New("use bookmark export [LIBRARY] --output FILE"), 2)
		}
		data, err := rc.service.ExportBookmarks(rc.ctx, lib, rc.v.output)
		return fail(data, err)
	case "import":
		if rc.v.bookmarkInput == "" {
			return rc.write(nil, errors.New("use bookmark import [LIBRARY] --input FILE [--replace]"), 2)
		}
		data, err := rc.service.ImportBookmarks(rc.ctx, lib, rc.v.bookmarkInput, rc.v.replaceBookmarks)
		return fail(data, err)
	case "resume":
		if rc.v.contentRequest.AssetID == "" {
			return rc.write(nil, errors.New("use bookmark resume [LIBRARY] --asset sha256:HASH"), 2)
		}
		data, err := rc.service.ResumeBookmark(rc.ctx, lib, rc.v.contentRequest.AssetID)
		return fail(data, err)
	}
	return rc.write(nil, errors.New(groupUsage("bookmark")), 2)
}
