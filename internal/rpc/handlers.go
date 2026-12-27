package rpc

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"runtime"
	"strings"

	"github.com/blisspixel/nemalo/internal/acquisition"
	"github.com/blisspixel/nemalo/internal/app"
	"github.com/blisspixel/nemalo/internal/buildinfo"
	"github.com/blisspixel/nemalo/internal/content"
	"github.com/blisspixel/nemalo/internal/discovery"
	"github.com/blisspixel/nemalo/internal/library"
	"github.com/blisspixel/nemalo/internal/present"
	"github.com/blisspixel/nemalo/internal/speech"
	"github.com/blisspixel/nemalo/internal/textsafe"
	"github.com/blisspixel/nemalo/internal/theme"
)

// HelloResult describes the active Go core session over stdio JSON-RPC.
type HelloResult struct {
	Protocol          string             `json:"protocol"`
	ProtocolVersion   int                `json:"protocol_version"`
	Release           buildinfo.Identity `json:"release"`
	Platform          string             `json:"platform"`
	NetworkEnabled    bool               `json:"network_enabled"`
	ConfiguredLibrary string             `json:"configured_library,omitempty"`
	ConfiguredTheme   string             `json:"configured_theme"`
	Methods           []string           `json:"methods"`
}

func (s *Server) handleHello(_ context.Context, raw json.RawMessage) (any, *Error) {
	if err := decodeParams(raw, &struct{}{}); err != nil {
		return nil, err
	}
	mode, err := theme.Normalize(s.opts.Config.Theme)
	if err != nil {
		mode = theme.ModeSystem
	}
	return HelloResult{
		Protocol:          Protocol,
		ProtocolVersion:   ProtocolVersion,
		Release:           s.releaseIdentity(),
		Platform:          runtime.GOOS + "/" + runtime.GOARCH,
		NetworkEnabled:    s.opts.NetworkEnabled,
		ConfiguredLibrary: s.opts.Config.Library,
		ConfiguredTheme:   string(mode),
		Methods:           s.Methods(),
	}, nil
}

// ThemeResult pairs the shared WCAG-verified palettes with the configured mode.
type ThemeResult struct {
	ConfiguredMode theme.Mode `json:"configured_mode"`
	Spec           theme.Spec `json:"spec"`
}

func (s *Server) handleThemeSpec(_ context.Context, raw json.RawMessage) (any, *Error) {
	if err := decodeParams(raw, &struct{}{}); err != nil {
		return nil, err
	}
	mode, err := theme.Normalize(s.opts.Config.Theme)
	if err != nil {
		mode = theme.ModeSystem
	}
	return ThemeResult{
		ConfiguredMode: mode,
		Spec:           theme.DefaultSpec(),
	}, nil
}

func (s *Server) handleDoctor(_ context.Context, raw json.RawMessage) (any, *Error) {
	if err := decodeParams(raw, &struct{}{}); err != nil {
		return nil, err
	}
	d := s.opts.Service.Doctor(s.opts.Paths, s.opts.Config, s.opts.Lookup)
	id := s.releaseIdentity()
	d.Release = &id
	d.ConfigFault = s.opts.ConfigFault
	return d, nil
}

type libraryParam struct {
	Library string `json:"library"`
}

func (s *Server) handleLibraryStatus(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p libraryParam
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	res, err := s.opts.Service.LibraryStatus(ctx, lib)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryInit(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p libraryParam
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	res, err := s.opts.Service.InitializeLibrary(ctx, lib)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryHoldings(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library  string `json:"library"`
		Query    string `json:"query"`
		Format   string `json:"format"`
		Status   string `json:"status"`
		Language string `json:"language"`
		Limit    int    `json:"limit"`
		Offset   int    `json:"offset"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	if p.Format == "" {
		p.Format = "all"
	}
	if p.Status == "" {
		p.Status = "all"
	}
	if p.Limit <= 0 {
		p.Limit = 25
	}
	res, err := s.opts.Service.ManagedHoldingsFiltered(ctx, lib, library.ManagedFilter{
		Query:    p.Query,
		Format:   p.Format,
		Status:   p.Status,
		Language: p.Language,
		Limit:    p.Limit,
		Offset:   p.Offset,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryRelated(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		AssetID string `json:"asset_id"`
		Limit   int    `json:"limit"`
		Offset  int    `json:"offset"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	if p.Limit <= 0 {
		p.Limit = 25
	}
	res, err := s.opts.Service.Related(ctx, library.RelatedRequest{
		Directory: lib,
		Holding:   p.AssetID,
		Limit:     p.Limit,
		Offset:    p.Offset,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryRecordings(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		Source  string `json:"source"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	res, err := s.opts.Service.Recordings(ctx, lib, p.Source)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryCitation(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library        string `json:"library"`
		AssetID        string `json:"asset_id"`
		IncludePackage bool   `json:"include_package"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and asset_id are required"}
	}
	res, err := s.opts.Service.CitationWithOptions(ctx, lib, p.AssetID, app.CitationOptions{IncludePackage: p.IncludePackage})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

// CitationExportResult pairs formatted citation text rendered through
// internal/present with the underlying structured citation and uncertainty data.
type CitationExportResult struct {
	Format string             `json:"format"`
	Text   string             `json:"text"`
	Result app.CitationResult `json:"result"`
}

func (s *Server) handleLibraryCitationExport(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library        string `json:"library"`
		AssetID        string `json:"asset_id"`
		IncludePackage bool   `json:"include_package"`
		Format         string `json:"format"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and asset_id are required"}
	}
	format := strings.ToLower(strings.TrimSpace(p.Format))
	if format == "" {
		format = "csl"
	}
	switch format {
	case "csl", "bibtex", "ris", "summary":
	default:
		return nil, &Error{Code: CodeInvalidParams, Message: "format must be csl, bibtex, ris, or summary"}
	}
	res, err := s.opts.Service.CitationWithOptions(ctx, lib, p.AssetID, app.CitationOptions{IncludePackage: p.IncludePackage})
	if err != nil {
		return nil, opErr(err)
	}
	var text string
	switch format {
	case "csl":
		data, err := textsafe.MarshalJSON(res.CSLJSON, true)
		if err != nil {
			return nil, &Error{Code: CodeInternalError, Message: present.Error(err)}
		}
		text = string(data)
	case "bibtex":
		text = present.CitationBibTeX(res)
	case "ris":
		text = present.CitationRIS(res)
	case "summary":
		text = present.Citation(res)
	}
	return CitationExportResult{
		Format: format,
		Text:   text,
		Result: res,
	}, nil
}

func (s *Server) handleLibraryCheck(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		After   string `json:"after"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	res, err := s.opts.Service.CheckLibraryFrom(ctx, lib, p.After)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryImport(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		Source  string `json:"source"`
		Apply   bool   `json:"apply"`
		Plan    string `json:"plan"`
		Scan    bool   `json:"scan"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.Source == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and source are required"}
	}
	res, err := s.opts.Service.Import(ctx, library.ImportRequest{
		Library: lib,
		Source:  p.Source,
		Apply:   p.Apply,
		Plan:    p.Plan,
		Scan:    p.Scan,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryIngest(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		Folder  string `json:"folder"`
		Apply   bool   `json:"apply"`
		Scan    bool   `json:"scan"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.Folder == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and folder are required"}
	}
	res, err := s.opts.Service.Ingest(ctx, library.IngestRequest{
		Library: lib,
		Folder:  p.Folder,
		Apply:   p.Apply,
		Scan:    p.Scan,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryRescan(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		Apply   bool   `json:"apply"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	res, err := s.opts.Service.Rescan(ctx, library.RescanRequest{
		Library: lib,
		Apply:   p.Apply,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryOpen(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		AssetID string `json:"asset_id"`
		App     string `json:"app"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and asset_id are required"}
	}
	res, err := s.opts.Service.Open(ctx, lib, p.AssetID, p.App)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryExport(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library   string `json:"library"`
		AssetID   string `json:"asset_id"`
		Directory string `json:"directory"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.AssetID == "" || p.Directory == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library, asset_id, and directory are required"}
	}
	res, err := s.opts.Service.Export(ctx, library.ExportRequest{
		Library:   lib,
		AssetID:   p.AssetID,
		Directory: p.Directory,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryCleanup(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		Folder  string `json:"folder"`
		Apply   string `json:"apply"`
		Stop    bool   `json:"stop"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.Folder == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and folder are required"}
	}
	res, err := s.opts.Service.Cleanup(ctx, library.CleanupRequest{
		Library: lib,
		Folder:  p.Folder,
		Apply:   p.Apply,
		Stop:    p.Stop,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryRestore(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library   string `json:"library"`
		CleanupID string `json:"cleanup_id"`
		Apply     bool   `json:"apply"`
		Stop      bool   `json:"stop"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.CleanupID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and cleanup_id are required"}
	}
	res, err := s.opts.Service.Restore(ctx, library.RestoreRequest{
		Library:   lib,
		CleanupID: p.CleanupID,
		Apply:     p.Apply,
		Stop:      p.Stop,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryPurge(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library   string `json:"library"`
		CleanupID string `json:"cleanup_id"`
		Apply     string `json:"apply"`
		Stop      bool   `json:"stop"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.CleanupID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and cleanup_id are required"}
	}
	res, err := s.opts.Service.Purge(ctx, library.PurgeRequest{
		Library:   lib,
		CleanupID: p.CleanupID,
		Apply:     p.Apply,
		Stop:      p.Stop,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleDiscoverySearch(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Source  string `json:"source"`
		Query   string `json:"query"`
		Order   string `json:"order"`
		Limit   int    `json:"limit"`
		Offset  int    `json:"offset"`
		Catalog string `json:"catalog"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Query) == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "query is required"}
	}
	if p.Source == "" {
		p.Source = "openlibrary"
	}
	if p.Order == "" {
		p.Order = discovery.OrderRelevance
	}
	if p.Limit <= 0 {
		p.Limit = 10
	}
	if p.Source == "gutenberg" {
		cat := p.Catalog
		if cat == "" {
			cat = s.opts.Config.GutenbergCatalog
		}
		res, err := s.opts.Service.SearchGutenberg(ctx, cat, p.Query, p.Order, p.Limit, p.Offset)
		if err != nil {
			return nil, opErr(err)
		}
		return res, nil
	}
	if !s.opts.NetworkEnabled {
		return nil, &Error{Code: CodeNetworkDisabled, Message: "network requests are disabled for this RPC session"}
	}
	if p.Order == "" {
		p.Order = discovery.OrderRelevance
	}
	res, err := s.opts.Service.SearchSourceOrdered(ctx, p.Source, p.Query, p.Order, p.Limit, p.Offset)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleDiscoveryEvaluate(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		ID       string `json:"id"`
		Files    bool   `json:"files"`
		Editions bool   `json:"editions"`
		Limit    int    `json:"limit"`
		Offset   int    `json:"offset"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.ID) == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "id is required"}
	}
	isLocalGutenberg := strings.HasPrefix(p.ID, "gutenberg:") && !p.Files && !p.Editions
	if !isLocalGutenberg && !s.opts.NetworkEnabled {
		return nil, &Error{Code: CodeNetworkDisabled, Message: "network requests are disabled for this RPC session"}
	}
	if p.Files && p.Editions {
		return nil, &Error{Code: CodeInvalidParams, Message: "files and editions cannot both be true"}
	}
	if p.Files {
		res, err := s.opts.Service.EvaluateGutenbergFiles(ctx, p.ID)
		if err != nil {
			return nil, opErr(err)
		}
		return res, nil
	}
	if p.Editions {
		if p.Limit <= 0 {
			p.Limit = 10
		}
		res, err := s.opts.Service.EvaluateOpenLibraryEditions(ctx, p.ID, p.Limit, p.Offset)
		if err != nil {
			return nil, opErr(err)
		}
		return res, nil
	}
	res, err := s.opts.Service.Evaluate(ctx, p.ID)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleAcquisitionStart(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		SourceID    string `json:"source_id"`
		SourceFile  string `json:"source_file"`
		Output      string `json:"output"`
		MaxBytes    int64  `json:"max_bytes"`
		NoScan      bool   `json:"no_scan"`
		OnDetection string `json:"on_detection"`
		Resume      bool   `json:"resume"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if !s.opts.NetworkEnabled {
		return nil, &Error{Code: CodeNetworkDisabled, Message: "network requests are disabled for this RPC session"}
	}
	if p.SourceID == "" || p.SourceFile == "" || p.Output == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "source_id, source_file, and output are required"}
	}
	if p.MaxBytes < 0 {
		return nil, &Error{Code: CodeInvalidParams, Message: "max_bytes must be non-negative"}
	}
	maxBytes := p.MaxBytes
	if maxBytes == 0 {
		maxBytes = acquisition.DefaultMaxBytes(p.SourceFile)
	}
	res, err := s.opts.Service.Acquire(ctx, acquisition.Request{
		SourceID:    p.SourceID,
		File:        p.SourceFile,
		Output:      p.Output,
		MaxBytes:    maxBytes,
		NoScan:      p.NoScan,
		OnDetection: p.OnDetection,
		Resume:      p.Resume,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleJobsSnapshot(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		Limit   int    `json:"limit"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	res, err := s.opts.Service.JobSnapshot(ctx, app.JobSnapshotRequest{
		Library:       lib,
		JobsDirectory: s.opts.Service.JobsDirectory,
		Limit:         p.Limit,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleCollectionsStatus(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library    string `json:"library"`
		Collection string `json:"collection"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.Collection == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and collection are required"}
	}
	res, err := s.opts.Service.CollectionStatus(ctx, lib, p.Collection)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleCollectionsDiff(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Before string `json:"before"`
		After  string `json:"after"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if p.Before == "" || p.After == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "before and after collection paths are required"}
	}
	res, err := s.opts.Service.CollectionDiff(ctx, p.Before, p.After)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleContentUnits(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Catalog        string `json:"catalog"`
		Root           string `json:"root"`
		AssetID        string `json:"asset_id"`
		Representation string `json:"representation"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	cat := s.defaultLibrary(p.Catalog)
	root := p.Root
	if root == "" {
		root = cat
	}
	if cat == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "catalog/library and asset_id are required"}
	}
	if p.Representation == "" {
		res, err := s.opts.Service.TextUnits(ctx, cat, root, p.AssetID)
		if err != nil {
			return nil, opErr(err)
		}
		return res, nil
	}
	res, err := s.opts.Service.Content(ctx, content.Request{
		SchemaVersion:  1,
		Catalog:        cat,
		Root:           root,
		AssetID:        p.AssetID,
		Representation: p.Representation,
		UnitsOnly:      true,
		MaxBytes:       4096,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleContentNavigation(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Catalog string `json:"catalog"`
		Root    string `json:"root"`
		AssetID string `json:"asset_id"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	cat := s.defaultLibrary(p.Catalog)
	root := p.Root
	if root == "" {
		root = cat
	}
	if cat == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "catalog/library and asset_id are required"}
	}
	res, err := s.opts.Service.Content(ctx, content.Request{
		SchemaVersion:  1,
		Catalog:        cat,
		Root:           root,
		AssetID:        p.AssetID,
		Representation: "epub-nav/1",
		UnitsOnly:      true,
		MaxBytes:       4096,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleContentPages(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Catalog string `json:"catalog"`
		Root    string `json:"root"`
		AssetID string `json:"asset_id"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	cat := s.defaultLibrary(p.Catalog)
	root := p.Root
	if root == "" {
		root = cat
	}
	if cat == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "catalog/library and asset_id are required"}
	}
	res, err := s.opts.Service.Content(ctx, content.Request{
		SchemaVersion:  1,
		Catalog:        cat,
		Root:           root,
		AssetID:        p.AssetID,
		Representation: "epub-page-list/1",
		UnitsOnly:      true,
		MaxBytes:       4096,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleContentRead(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Catalog           string `json:"catalog"`
		Root              string `json:"root"`
		AssetID           string `json:"asset_id"`
		Representation    string `json:"representation"`
		Unit              int    `json:"unit"`
		Offset            int    `json:"offset"`
		MaxBytes          int    `json:"max_bytes"`
		Cursor            string `json:"cursor"`
		UnitsMode         string `json:"units_mode"`
		CrossUnits        bool   `json:"cross_units"`
		EndAt             string `json:"end_at"`
		Part              string `json:"part"`
		Navigation        string `json:"navigation"`
		Label             string `json:"label"`
		Evidence          bool   `json:"evidence"`
		EvidenceReference string `json:"evidence_reference"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	cat := s.defaultLibrary(p.Catalog)
	root := p.Root
	if root == "" {
		root = cat
	}
	if cat == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "catalog/library and asset_id are required"}
	}
	if p.MaxBytes < 0 {
		return nil, &Error{Code: CodeInvalidParams, Message: "max_bytes must be non-negative"}
	}
	maxBytes := p.MaxBytes
	if maxBytes == 0 {
		maxBytes = 16384
	}
	req := content.Request{
		SchemaVersion:     1,
		Catalog:           cat,
		Root:              root,
		AssetID:           p.AssetID,
		Representation:    p.Representation,
		Unit:              p.Unit,
		Offset:            p.Offset,
		MaxBytes:          maxBytes,
		MaxBytesExplicit:  p.MaxBytes > 0,
		Cursor:            p.Cursor,
		UnitsMode:         p.UnitsMode,
		CrossUnits:        p.CrossUnits,
		EndAt:             p.EndAt,
		Part:              p.Part,
		Navigation:        p.Navigation,
		Label:             p.Label,
		Evidence:          p.Evidence,
		EvidenceReference: p.EvidenceReference,
	}
	res, err := s.opts.Service.Content(ctx, req)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleContentLocate(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Catalog        string `json:"catalog"`
		Root           string `json:"root"`
		AssetID        string `json:"asset_id"`
		Representation string `json:"representation"`
		Text           string `json:"text"`
		Match          string `json:"match"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	cat := s.defaultLibrary(p.Catalog)
	root := p.Root
	if root == "" {
		root = cat
	}
	if cat == "" || p.AssetID == "" || p.Text == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "catalog, asset_id, and text are required"}
	}
	rep := p.Representation
	if rep == "" {
		unitsRes, uerr := s.opts.Service.TextUnits(ctx, cat, root, p.AssetID)
		if uerr != nil {
			return nil, opErr(uerr)
		}
		rep = unitsRes.Representation
	}
	res, err := s.opts.Service.Content(ctx, content.Request{
		SchemaVersion:  1,
		Catalog:        cat,
		Root:           root,
		AssetID:        p.AssetID,
		Representation: rep,
		Find:           p.Text,
		MatchMode:      p.Match,
		MaxBytes:       4096,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleContentSearch(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library      string   `json:"library"`
		Query        string   `json:"query"`
		Format       string   `json:"format"`
		Status       string   `json:"status"`
		Language     string   `json:"language"`
		Holdings     []string `json:"holdings"`
		Collection   string   `json:"collection"`
		Limit        int      `json:"limit"`
		Continuation string   `json:"continuation"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || strings.TrimSpace(p.Query) == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and query are required"}
	}
	res, err := s.opts.Service.SearchPassages(ctx, app.PassageRequest{
		Library:      lib,
		Query:        p.Query,
		Format:       p.Format,
		Status:       p.Status,
		Language:     p.Language,
		Holdings:     p.Holdings,
		Collection:   p.Collection,
		Limit:        p.Limit,
		Continuation: p.Continuation,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

// CoverResult returns a declared local EPUB cover encoded as base64.
type CoverResult struct {
	AssetID     string `json:"asset_id"`
	Status      string `json:"status"`
	Member      string `json:"member,omitempty"`
	Media       string `json:"media,omitempty"`
	Declaration string `json:"declaration,omitempty"`
	DataBase64  string `json:"data_base64,omitempty"`
}

func (s *Server) handleContentCover(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Catalog string `json:"catalog"`
		Root    string `json:"root"`
		AssetID string `json:"asset_id"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	cat := s.defaultLibrary(p.Catalog)
	root := p.Root
	if root == "" {
		root = cat
	}
	if cat == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "catalog and asset_id are required"}
	}
	c, err := s.opts.Service.Cover(ctx, cat, root, p.AssetID)
	if err != nil {
		return nil, opErr(err)
	}
	out := CoverResult{
		AssetID:     c.AssetID,
		Status:      c.Status,
		Member:      c.Member,
		Media:       c.Media,
		Declaration: c.Declaration,
	}
	if len(c.Data) > 0 {
		out.DataBase64 = base64.StdEncoding.EncodeToString(c.Data)
	}
	return out, nil
}

func (s *Server) handleBookmarksList(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p libraryParam
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	res, err := s.opts.Service.ListBookmarks(ctx, lib)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleBookmarksEnable(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p libraryParam
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	res, err := s.opts.Service.EnableBookmarks(ctx, lib)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleBookmarksDisable(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p libraryParam
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	res, err := s.opts.Service.DisableBookmarks(ctx, lib)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleBookmarksSave(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library          string `json:"library"`
		AssetID          string `json:"asset_id"`
		Representation   string `json:"representation"`
		RepresentationID string `json:"representation_id"`
		Unit             int    `json:"unit"`
		Offset           int    `json:"offset"`
		Cursor           string `json:"cursor"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library path is required"}
	}
	if strings.TrimSpace(p.AssetID) == "" && strings.TrimSpace(p.Cursor) == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "asset_id or cursor is required"}
	}
	res, err := s.opts.Service.SaveBookmark(ctx, app.BookmarkSave{
		Library:          lib,
		AssetID:          p.AssetID,
		Representation:   p.Representation,
		RepresentationID: p.RepresentationID,
		Unit:             p.Unit,
		Offset:           p.Offset,
		Cursor:           p.Cursor,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleBookmarksNote(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		AssetID string `json:"asset_id"`
		Text    string `json:"text"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and asset_id are required"}
	}
	res, err := s.opts.Service.SetBookmarkNote(ctx, lib, p.AssetID, p.Text)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleBookmarksDelete(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		AssetID string `json:"asset_id"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and asset_id are required"}
	}
	res, err := s.opts.Service.DeleteBookmark(ctx, lib, p.AssetID)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleBookmarksResume(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		AssetID string `json:"asset_id"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" || p.AssetID == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library and asset_id are required"}
	}
	res, err := s.opts.Service.ResumeBookmark(ctx, lib, p.AssetID)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleReadingListStatus(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Path    string `json:"path"`
		Library string `json:"library"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Path) == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "path is required"}
	}
	res, err := s.opts.Service.ReadingListStatus(ctx, p.Path, s.defaultLibrary(p.Library))
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleReadingListAdd(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Path       string   `json:"path"`
		Library    string   `json:"library"`
		ID         string   `json:"id"`
		Title      string   `json:"title"`
		Authors    []string `json:"authors"`
		Provider   string   `json:"provider"`
		URL        string   `json:"url"`
		CatalogURL string   `json:"catalog_url"`
		AssetID    string   `json:"asset_id"`
		Provenance string   `json:"provenance"`
		Note       string   `json:"note"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Path) == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "path is required"}
	}
	res, err := s.opts.Service.ReadingListAdd(ctx, library.ReadingListAddRequest{
		Path:       p.Path,
		Library:    s.defaultLibrary(p.Library),
		ID:         p.ID,
		Title:      p.Title,
		Authors:    p.Authors,
		Provider:   p.Provider,
		URL:        p.URL,
		CatalogURL: p.CatalogURL,
		AssetID:    p.AssetID,
		Provenance: p.Provenance,
		Note:       p.Note,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleReadingListRemove(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Path    string `json:"path"`
		Library string `json:"library"`
		ID      string `json:"id"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Path) == "" || strings.TrimSpace(p.ID) == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "path and id are required"}
	}
	res, err := s.opts.Service.ReadingListRemove(ctx, p.Path, s.defaultLibrary(p.Library), p.ID)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleReadingListOpen(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Path    string `json:"path"`
		Library string `json:"library"`
		ID      string `json:"id"`
		App     string `json:"app"`
		Apply   bool   `json:"apply"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Path) == "" || strings.TrimSpace(p.ID) == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "path and id are required"}
	}
	res, err := s.opts.Service.ReadingListOpen(ctx, app.ReadingListOpenRequest{
		List:    p.Path,
		Library: s.defaultLibrary(p.Library),
		ID:      p.ID,
		App:     p.App,
		Apply:   p.Apply,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleNotesImport(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Input   string `json:"input"`
		Output  string `json:"output"`
		Library string `json:"library"`
		Apply   bool   `json:"apply"`
		Plan    string `json:"plan"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Input) == "" || strings.TrimSpace(p.Output) == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "input and output are required"}
	}
	res, err := s.opts.Service.ImportNotes(ctx, library.NotesImportRequest{
		Input:   p.Input,
		Output:  p.Output,
		Library: s.defaultLibrary(p.Library),
		Apply:   p.Apply,
		Plan:    p.Plan,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleNotesList(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Path    string `json:"path"`
		Library string `json:"library"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Path) == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "path is required"}
	}
	res, err := s.opts.Service.ListNotes(ctx, p.Path, s.defaultLibrary(p.Library))
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleNotesRemove(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Path    string `json:"path"`
		Library string `json:"library"`
		BatchID string `json:"batch_id"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if strings.TrimSpace(p.Path) == "" || strings.TrimSpace(p.BatchID) == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "path and batch_id are required"}
	}
	res, err := s.opts.Service.RemoveNotesBatch(ctx, p.Path, s.defaultLibrary(p.Library), p.BatchID)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleSpeechStatus(_ context.Context, raw json.RawMessage) (any, *Error) {
	if err := decodeParams(raw, &struct{}{}); err != nil {
		return nil, err
	}
	return s.opts.Service.SpeechStatus(), nil
}

func (s *Server) handleSpeechSpeak(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Text string `json:"text"`
		Rate int    `json:"rate"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	if err := s.opts.Service.Speak(ctx, speech.Request{Text: p.Text, Rate: p.Rate}); err != nil {
		return nil, opErr(err)
	}
	return map[string]any{"spoken": true}, nil
}

func (s *Server) handleEvidenceCheck(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library    string   `json:"library"`
		References []string `json:"references"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library is required"}
	}
	res, err := s.opts.Service.CheckEvidence(ctx, lib, p.References)
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}

func (s *Server) handleLibraryCompact(ctx context.Context, raw json.RawMessage) (any, *Error) {
	var p struct {
		Library string `json:"library"`
		Apply   bool   `json:"apply"`
		Plan    string `json:"plan"`
	}
	if err := decodeParams(raw, &p); err != nil {
		return nil, err
	}
	lib := s.defaultLibrary(p.Library)
	if lib == "" {
		return nil, &Error{Code: CodeInvalidParams, Message: "library is required"}
	}
	res, err := s.opts.Service.CompactLibrary(ctx, library.CompactRequest{
		Library: lib,
		Apply:   p.Apply,
		Plan:    p.Plan,
	})
	if err != nil {
		return nil, opErr(err)
	}
	return res, nil
}
