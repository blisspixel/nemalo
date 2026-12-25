package cli

import (
	"errors"

	"github.com/blisspixel/nemalo/internal/library"
)

func cmdNotes(rc *runCtx) int {
	switch rc.action {
	case "import":
		if rc.v.bookmarkInput == "" || rc.v.output == "" || rc.flags.NArg() > 1 || (rc.flags.NArg() == 1 && rc.visited("library")) {
			return rc.write(nil, errors.New("use notes import --input FILE --output NOTES_FILE [LIBRARY] [--apply --plan DIGEST]"), 2)
		}
		if rc.v.planDigest != "" && !rc.v.apply {
			return rc.write(nil, errors.New("--plan applies only with --apply"), 2)
		}
		lib := rc.cfg.Library
		if rc.flags.NArg() == 1 {
			lib = rc.flags.Arg(0)
		}
		data, err := rc.service.ImportNotes(rc.ctx, library.NotesImportRequest{
			Input:   rc.v.bookmarkInput,
			Output:  rc.v.output,
			Library: lib,
			Apply:   rc.v.apply,
			Plan:    rc.v.planDigest,
		})
		if err != nil {
			code := rc.write(nil, err, 1)
			rc.hint(uninitializedHint(err, lib))
			return code
		}
		return rc.write(data, nil, 0)
	case "list":
		notesFile, lib, ok := rc.resolveOptionalFileAndLibrary()
		if !ok {
			return rc.write(nil, errors.New("use notes list NOTES_FILE [LIBRARY]"), 2)
		}
		data, err := rc.service.ListNotes(rc.ctx, notesFile, lib)
		if err != nil {
			code := rc.write(nil, err, 1)
			rc.hint(uninitializedHint(err, lib))
			return code
		}
		return rc.write(data, nil, 0)
	case "remove":
		if rc.flags.NArg() != 1 || rc.v.batchID == "" {
			return rc.write(nil, errors.New("use notes remove NOTES_FILE --batch BATCH_ID"), 2)
		}
		data, err := rc.service.RemoveNotesBatch(rc.ctx, rc.flags.Arg(0), rc.cfg.Library, rc.v.batchID)
		if err != nil {
			code := rc.write(nil, err, 1)
			rc.hint(uninitializedHint(err, rc.cfg.Library))
			return code
		}
		return rc.write(data, nil, 0)
	}
	return rc.write(nil, errors.New(groupUsage("notes")), 2)
}
