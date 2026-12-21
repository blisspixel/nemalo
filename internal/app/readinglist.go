package app

import (
	"context"
	"errors"
	"fmt"

	"github.com/blisspixel/nemalo/internal/launch"
	"github.com/blisspixel/nemalo/internal/library"
)

// ReadingListOpenSchema identifies an explicit reading-list open preview or launch result.
const ReadingListOpenSchema = "nemalo-reading-list-open/1"

// ReadingListOpenRequest previews or opens one entry from a user reading list.
type ReadingListOpenRequest struct {
	List    string
	Library string
	ID      string
	App     string
	Apply   bool
}

// ReadingListOpenResult describes the target of opening one reading-list entry.
// Without Apply it performs no launch or export.
type ReadingListOpenResult struct {
	Schema         string                         `json:"schema"`
	SchemaVersion  int                            `json:"schema_version"`
	ApplyRequested bool                           `json:"apply_requested"`
	Applied        bool                           `json:"applied"`
	Entry          library.ReadingListEntryStatus `json:"entry"`
	Target         string                         `json:"target,omitempty"`
	Launched       string                         `json:"launched,omitempty"`
	Export         *library.ExportResult          `json:"export,omitempty"`
	Limitations    []string                       `json:"limitations"`
}

func (s Service) ReadingListAdd(ctx context.Context, req library.ReadingListAddRequest) (library.ReadingListChangeResult, error) {
	return library.ReadingListAdd(ctx, req)
}

func (s Service) ReadingListRemove(ctx context.Context, listPath, libraryDir, id string) (library.ReadingListChangeResult, error) {
	return library.ReadingListRemove(ctx, listPath, libraryDir, id)
}

func (s Service) ReadingListStatus(ctx context.Context, listPath, libraryDir string) (library.ReadingListStatusResult, error) {
	return library.ReadingListStatus(ctx, listPath, libraryDir)
}

// ReadingListOpen previews or explicitly launches one reading-list entry.
// External handoffs launch only validated HTTPS URLs on --apply with zero
// implicit requests; local holdings delegate to verified-copy library open.
func (s Service) ReadingListOpen(ctx context.Context, req ReadingListOpenRequest) (ReadingListOpenResult, error) {
	entry, resolvedLib, err := library.ReadingListLookup(ctx, req.List, req.Library, req.ID)
	if err != nil {
		return ReadingListOpenResult{}, err
	}
	res := ReadingListOpenResult{
		Schema:         ReadingListOpenSchema,
		SchemaVersion:  1,
		ApplyRequested: req.Apply,
		Entry:          entry,
		Limitations: []string{
			"External provider URLs open without network pre-fetching, redirects, or patron credentials inside Nemalo.",
			"Local holdings open via a verified read-only handoff copy, leaving the library asset unchanged.",
		},
	}
	switch entry.ActionState {
	case library.ReadingListActionOpenProvider:
		if err := library.ValidateProviderURL(entry.Entry.Provider, entry.Entry.URL); err != nil {
			return res, err
		}
		res.Target = entry.Entry.URL
		if !req.Apply {
			return res, nil
		}
		openURL := s.OpenURL
		if openURL == nil {
			openURL = func(ctx context.Context, appName, rawURL string) error {
				if appName != "" {
					return launch.WithURL(ctx, appName, rawURL)
				}
				return launch.URL(ctx, rawURL)
			}
		}
		if err := openURL(ctx, req.App, entry.Entry.URL); err != nil {
			return res, fmt.Errorf("provider URL is valid (%s), but the application did not start: %w", entry.Entry.URL, err)
		}
		res.Applied = true
		res.Launched = req.App
		if res.Launched == "" {
			res.Launched = "default browser or provider app"
		}
		return res, nil
	case library.ReadingListActionReadOffline:
		res.Target = entry.Entry.AssetID
		if !req.Apply {
			return res, nil
		}
		exp, err := s.Open(ctx, resolvedLib, entry.Entry.AssetID, req.App)
		if err != nil {
			return res, err
		}
		res.Applied = true
		res.Export = &exp
		res.Target = exp.Path
		res.Launched = exp.Launched
		return res, nil
	case library.ReadingListActionMissingLocal:
		return res, errors.New("local holding is not available offline in this library")
	default:
		return res, errors.New("unsupported reading list entry state")
	}
}
