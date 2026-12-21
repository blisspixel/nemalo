package cli

import (
	"errors"

	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/library"
)

func (rc *runCtx) resolveOptionalFileAndLibrary(usage string) (file, lib string, ok bool) {
	switch rc.flags.NArg() {
	case 2:
		if rc.visited("library") {
			return "", "", false
		}
		return rc.flags.Arg(0), rc.flags.Arg(1), true
	case 1:
		return rc.flags.Arg(0), rc.cfg.Library, true
	default:
		return "", "", false
	}
}

func cmdReadingList(rc *runCtx) int {
	switch rc.action {
	case "add":
		if rc.flags.NArg() != 1 || rc.v.entryTitle == "" {
			return rc.write(nil, errors.New("use reading-list add LIST --title TITLE (--url HTTPS_URL --provider libby|palace|library_catalog | --asset sha256:HASH)"), 2)
		}
		data, err := rc.service.ReadingListAdd(rc.ctx, library.ReadingListAddRequest{
			Path:       rc.flags.Arg(0),
			Library:    rc.cfg.Library,
			ID:         rc.v.entryID,
			Title:      rc.v.entryTitle,
			Provider:   rc.v.entryProvider,
			URL:        rc.v.entryURL,
			CatalogURL: rc.v.catalogURL,
			AssetID:    rc.v.contentRequest.AssetID,
			Provenance: rc.v.entryProvenance,
			Note:       rc.v.entryNote,
		})
		if err != nil {
			code := 1
			msg := err.Error()
			if rc.v.entryURL == "" && rc.v.contentRequest.AssetID == "" ||
				rc.v.entryURL != "" && rc.v.contentRequest.AssetID != "" ||
				len(msg) > 0 && isReadingListUsageError(msg) {
				code = 2
			}
			return rc.write(nil, err, code)
		}
		return rc.write(data, nil, 0)
	case "status":
		listFile, lib, ok := rc.resolveOptionalFileAndLibrary("reading-list status")
		if !ok {
			return rc.write(nil, errors.New("use reading-list status LIST [LIBRARY]"), 2)
		}
		data, err := rc.service.ReadingListStatus(rc.ctx, listFile, lib)
		if err != nil {
			code := rc.write(nil, err, 1)
			rc.hint(uninitializedHint(err, lib))
			return code
		}
		return rc.write(data, nil, 0)
	case "open":
		listFile, lib, ok := rc.resolveOptionalFileAndLibrary("reading-list open")
		if !ok || rc.v.entryID == "" {
			return rc.write(nil, errors.New("use reading-list open LIST [LIBRARY] --id ID [--app APPLICATION] [--apply]"), 2)
		}
		data, err := rc.service.ReadingListOpen(rc.ctx, app.ReadingListOpenRequest{
			List:    listFile,
			Library: lib,
			ID:      rc.v.entryID,
			App:     rc.v.application,
			Apply:   rc.v.apply,
		})
		if err != nil {
			code := rc.write(data, err, 1)
			rc.hint(uninitializedHint(err, lib))
			return code
		}
		return rc.write(data, nil, 0)
	case "remove":
		if rc.flags.NArg() != 1 || rc.v.entryID == "" {
			return rc.write(nil, errors.New("use reading-list remove LIST --id ID"), 2)
		}
		data, err := rc.service.ReadingListRemove(rc.ctx, rc.flags.Arg(0), rc.cfg.Library, rc.v.entryID)
		if err != nil {
			return rc.write(nil, err, 1)
		}
		return rc.write(data, nil, 0)
	}
	return rc.write(nil, errors.New(groupUsage("reading-list")), 2)
}

func isReadingListUsageError(msg string) bool {
	for _, needle := range []string{
		"provider must be",
		"URL must",
		"invalid URL",
		"share.libbyapp.com",
		"libby handoff",
		"palace handoff",
		"invalid catalog_url",
		"reading list title",
		"reading list entry id",
		"reading list provenance",
		"reading list note",
		"a local_holding entry",
		"an external_handoff entry",
		"requires exactly one of",
	} {
		if containsFold(msg, needle) {
			return true
		}
	}
	return false
}

func containsFold(haystack, needle string) bool {
	if len(needle) > len(haystack) {
		return false
	}
	for i := 0; i <= len(haystack)-len(needle); i++ {
		if equalFoldASCII(haystack[i:i+len(needle)], needle) {
			return true
		}
	}
	return false
}

func equalFoldASCII(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := 0; i < len(a); i++ {
		ca, cb := a[i], b[i]
		if ca >= 'A' && ca <= 'Z' {
			ca += 'a' - 'A'
		}
		if cb >= 'A' && cb <= 'Z' {
			cb += 'a' - 'A'
		}
		if ca != cb {
			return false
		}
	}
	return true
}
