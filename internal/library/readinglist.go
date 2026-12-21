package library

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/blisspixel/nemalo/internal/launch"
	"github.com/blisspixel/nemalo/internal/safeio"
)

const (
	// ReadingListSchema identifies a user-owned local reading list file outside .nemalo.
	ReadingListSchema = "nemalo-reading-list/1"
	// ReadingListStatusSchema identifies an offline reading-list status report.
	ReadingListStatusSchema = "nemalo-reading-list-status/1"
	// ReadingListChangeSchema identifies an add/remove result for a reading list.
	ReadingListChangeSchema = "nemalo-reading-list-change/1"

	ReadingListKindExternal = "external_handoff"
	ReadingListKindLocal    = "local_holding"

	ReadingListActionOpenProvider = "open_in_provider"
	ReadingListActionReadOffline  = "read_offline"
	ReadingListActionMissingLocal = "missing_local_holding"

	ReadingListAvailabilityUnknown   = "availability_unknown"
	ReadingListAvailabilityLocalHeld = "local_held"

	maxReadingListBytes   = 4 << 20
	maxReadingListEntries = 2000
)

// ReadingList is a user-owned list stored outside .nemalo combining local
// holding pointers with explicit external provider title handoffs.
type ReadingList struct {
	Schema        string             `json:"schema"`
	SchemaVersion int                `json:"schema_version"`
	Name          string             `json:"name,omitempty"`
	Entries       []ReadingListEntry `json:"entries"`
}

// ReadingListEntry is one saved local holding or external provider handoff.
type ReadingListEntry struct {
	ID         string   `json:"id"`
	Title      string   `json:"title"`
	Authors    []string `json:"authors,omitempty"`
	Kind       string   `json:"kind"`
	Provider   string   `json:"provider,omitempty"`
	URL        string   `json:"url,omitempty"`
	CatalogURL string   `json:"catalog_url,omitempty"`
	AssetID    string   `json:"asset_id,omitempty"`
	Provenance string   `json:"provenance,omitempty"`
	Note       string   `json:"note,omitempty"`
	AddedAt    string   `json:"added_at"`
}

// ReadingListAddRequest adds one external handoff or local holding entry.
type ReadingListAddRequest struct {
	Path       string
	Library    string
	ID         string
	Title      string
	Authors    []string
	Provider   string
	URL        string
	CatalogURL string
	AssetID    string
	Provenance string
	Note       string
}

// ReadingListEntryStatus reports offline action state without guessing
// availability or matching external titles to local holdings by title string.
type ReadingListEntryStatus struct {
	Entry         ReadingListEntry `json:"entry"`
	ActionState   string           `json:"action_state"`
	Availability  string           `json:"availability"`
	HoldingFormat string           `json:"holding_format,omitempty"`
	HoldingStatus string           `json:"holding_status,omitempty"`
	HoldingPath   string           `json:"holding_path,omitempty"`
}

// ReadingListStatusResult is the offline status view of a reading list.
type ReadingListStatusResult struct {
	Schema        string                   `json:"schema"`
	SchemaVersion int                      `json:"schema_version"`
	Path          string                   `json:"path"`
	Library       string                   `json:"library,omitempty"`
	LibraryID     string                   `json:"library_id,omitempty"`
	Total         int                      `json:"total"`
	Entries       []ReadingListEntryStatus `json:"entries"`
	Limitations   []string                 `json:"limitations"`
}

// ReadingListChangeResult reports an add or remove mutation on a reading list.
type ReadingListChangeResult struct {
	Schema        string           `json:"schema"`
	SchemaVersion int              `json:"schema_version"`
	Action        string           `json:"action"`
	Path          string           `json:"path"`
	Entry         ReadingListEntry `json:"entry"`
	Total         int              `json:"total"`
	Durability    string           `json:"durability"`
}

func readingListDurability() string {
	if safeio.DirSyncSupported() {
		return "reading list file and directory entries synced on writes"
	}
	return "reading list file synced on writes; directory-entry power-loss durability depends on filesystem"
}

func readingListLimitations() []string {
	return []string{
		"External provider links are handoff references only, never loan receipts, local holdings, or availability guarantees.",
		"External titles are never matched to local holdings by title string; only explicit sha256 asset IDs open offline.",
	}
}

func validReadingListID(id string) bool {
	if id == "" || len(id) > 64 {
		return false
	}
	for i := 0; i < len(id); i++ {
		c := id[i]
		ok := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == ':' || c == '.' || c == '_' || c == '-'
		if !ok {
			return false
		}
	}
	return true
}

// ValidateProviderURL verifies an explicit external provider handoff URL
// offline against strict HTTPS and host rules for the named provider.
func ValidateProviderURL(provider, rawURL string) error {
	u, err := launch.ValidateHTTPSURL(rawURL)
	if err != nil {
		return err
	}
	host := strings.ToLower(strings.TrimSuffix(u.Hostname(), "."))
	switch provider {
	case "libby":
		switch host {
		case "share.libbyapp.com":
			if !strings.HasPrefix(u.Path, "/title/") || len(strings.TrimPrefix(u.Path, "/title/")) == 0 {
				return errors.New("a share.libbyapp.com link must name a title path such as https://share.libbyapp.com/title/ID")
			}
		case "libbyapp.com", "www.libbyapp.com":
		default:
			return errors.New("a libby handoff URL must use share.libbyapp.com, libbyapp.com, or www.libbyapp.com")
		}
	case "palace":
		if host != "thepalaceproject.org" && !strings.HasSuffix(host, ".thepalaceproject.org") {
			return errors.New("a palace handoff URL must use thepalaceproject.org or a *.thepalaceproject.org host")
		}
	case "library_catalog":
		// Any validated public HTTPS host is permitted for user-configured library catalogs.
	default:
		return errors.New("provider must be libby, palace, or library_catalog")
	}
	return nil
}

func (e ReadingListEntry) Validate() error {
	if !validReadingListID(e.ID) {
		return errors.New("reading list entry id must be 1 to 64 ASCII identifier characters")
	}
	if !validSingleLineText(e.Title, 500) {
		return errors.New("reading list title must be one line of 1 to 500 valid UTF-8 bytes without control characters")
	}
	if len(e.Authors) > 20 {
		return errors.New("reading list entry supports at most 20 authors")
	}
	for _, a := range e.Authors {
		if !validSingleLineText(a, 200) {
			return errors.New("reading list author must be one line of 1 to 200 valid UTF-8 bytes without control characters")
		}
	}
	if e.Provenance != "" && !validSingleLineText(e.Provenance, 500) {
		return errors.New("reading list provenance must be one line of at most 500 valid UTF-8 bytes without control characters")
	}
	if !validMultiLineText(e.Note, maxBookmarkNote) {
		return errors.New("reading list note must be valid UTF-8 of at most 2000 bytes without control characters")
	}
	if _, err := time.Parse(time.RFC3339, e.AddedAt); err != nil {
		return errors.New("reading list added_at must be an RFC3339 timestamp")
	}
	switch e.Kind {
	case ReadingListKindExternal:
		if e.AssetID != "" {
			return errors.New("an external_handoff entry must not set asset_id")
		}
		if err := ValidateProviderURL(e.Provider, e.URL); err != nil {
			return err
		}
		if e.CatalogURL != "" {
			if _, err := launch.ValidateHTTPSURL(e.CatalogURL); err != nil {
				return fmt.Errorf("invalid catalog_url: %w", err)
			}
		}
	case ReadingListKindLocal:
		if e.Provider != "" || e.URL != "" || e.CatalogURL != "" {
			return errors.New("a local_holding entry must not set provider, url, or catalog_url")
		}
		if !validAssetID(e.AssetID) {
			return errors.New("a local_holding entry requires an exact sha256: asset_id")
		}
	default:
		return errors.New("reading list entry kind must be external_handoff or local_holding")
	}
	return nil
}

// Validate checks a reading list structure and every entry offline.
func (l ReadingList) Validate() error {
	if l.Schema != ReadingListSchema || l.SchemaVersion != 1 {
		if l.SchemaVersion > 1 {
			return fmt.Errorf("reading list schema_version %d is not supported by this Nemalo; it may come from a newer version", l.SchemaVersion)
		}
		return errors.New("reading list requires schema nemalo-reading-list/1 and schema_version 1")
	}
	if l.Name != "" && !validSingleLineText(l.Name, 200) {
		return errors.New("reading list name must be one line of at most 200 bytes without control characters")
	}
	if len(l.Entries) > maxReadingListEntries {
		return fmt.Errorf("reading list supports at most %d entries", maxReadingListEntries)
	}
	seen := make(map[string]bool, len(l.Entries))
	for _, entry := range l.Entries {
		if err := entry.Validate(); err != nil {
			return err
		}
		if seen[entry.ID] {
			return fmt.Errorf("reading list contains duplicate entry id %q", entry.ID)
		}
		seen[entry.ID] = true
	}
	return nil
}

func readReadingListFile(ctx context.Context, listPath, libraryDir string) (string, ReadingList, error) {
	abs, data, err := readUserJSONBytes(ctx, listPath, libraryDir, "reading list", maxReadingListBytes)
	if err != nil {
		return "", ReadingList{}, err
	}
	var list ReadingList
	if err := decodeStrictJSON(data, &list, "reading list"); err != nil {
		return "", ReadingList{}, err
	}
	if list.Entries == nil {
		list.Entries = []ReadingListEntry{}
	}
	if err := list.Validate(); err != nil {
		return "", ReadingList{}, err
	}
	return abs, list, nil
}

// ReadingListAdd creates or updates a user reading list file outside .nemalo
// with one external provider handoff or local holding pointer.
func ReadingListAdd(ctx context.Context, req ReadingListAddRequest) (ReadingListChangeResult, error) {
	if req.Path == "" {
		return ReadingListChangeResult{}, errors.New("reading-list add requires a reading list file path")
	}
	if (req.URL != "") == (req.AssetID != "") {
		return ReadingListChangeResult{}, errors.New("reading-list add requires exactly one of --url (external handoff) or --asset (local holding)")
	}
	entry := ReadingListEntry{
		ID:         req.ID,
		Title:      req.Title,
		Authors:    req.Authors,
		Provider:   req.Provider,
		URL:        req.URL,
		CatalogURL: req.CatalogURL,
		AssetID:    req.AssetID,
		Provenance: req.Provenance,
		Note:       req.Note,
		AddedAt:    time.Now().UTC().Format(time.RFC3339),
	}
	if entry.ID == "" {
		entry.ID = newStateID("rl")
	}
	if req.AssetID != "" {
		entry.Kind = ReadingListKindLocal
	} else {
		entry.Kind = ReadingListKindExternal
	}
	if err := entry.Validate(); err != nil {
		return ReadingListChangeResult{}, err
	}

	var list ReadingList
	abs, loaded, err := readReadingListFile(ctx, req.Path, req.Library)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return ReadingListChangeResult{}, err
		}
		abs, err = validateOutsideLibraryControl(req.Path, req.Library, "reading list")
		if err != nil {
			return ReadingListChangeResult{}, err
		}
		list = ReadingList{Schema: ReadingListSchema, SchemaVersion: 1, Entries: []ReadingListEntry{}}
	} else {
		list = loaded
	}
	for _, existing := range list.Entries {
		if existing.ID == entry.ID {
			return ReadingListChangeResult{}, fmt.Errorf("reading list already contains entry %q", entry.ID)
		}
	}
	list.Entries = append(list.Entries, entry)
	if err := list.Validate(); err != nil {
		return ReadingListChangeResult{}, err
	}
	written, err := writeUserJSONFile(ctx, abs, req.Library, "reading list", maxReadingListBytes, list)
	if err != nil {
		return ReadingListChangeResult{}, err
	}
	return ReadingListChangeResult{
		Schema:        ReadingListChangeSchema,
		SchemaVersion: 1,
		Action:        "added",
		Path:          written,
		Entry:         entry,
		Total:         len(list.Entries),
		Durability:    readingListDurability(),
	}, nil
}

// ReadingListRemove deletes one entry by ID from a reading list file outside .nemalo.
func ReadingListRemove(ctx context.Context, listPath, libraryDir, id string) (ReadingListChangeResult, error) {
	if !validReadingListID(id) {
		return ReadingListChangeResult{}, errors.New("reading-list remove requires a valid --id")
	}
	abs, list, err := readReadingListFile(ctx, listPath, libraryDir)
	if err != nil {
		return ReadingListChangeResult{}, err
	}
	var removed *ReadingListEntry
	kept := make([]ReadingListEntry, 0, len(list.Entries))
	for _, e := range list.Entries {
		if e.ID == id {
			cp := e
			removed = &cp
			continue
		}
		kept = append(kept, e)
	}
	if removed == nil {
		return ReadingListChangeResult{}, fmt.Errorf("reading list entry %q not found", id)
	}
	list.Entries = kept
	written, err := writeUserJSONFile(ctx, abs, libraryDir, "reading list", maxReadingListBytes, list)
	if err != nil {
		return ReadingListChangeResult{}, err
	}
	return ReadingListChangeResult{
		Schema:        ReadingListChangeSchema,
		SchemaVersion: 1,
		Action:        "removed",
		Path:          written,
		Entry:         *removed,
		Total:         len(list.Entries),
		Durability:    readingListDurability(),
	}, nil
}

// ReadingListStatus resolves every entry strictly offline, distinguishing local
// offline holdings from external provider handoffs without matching by title.
func ReadingListStatus(ctx context.Context, listPath, libraryDir string) (ReadingListStatusResult, error) {
	abs, list, err := readReadingListFile(ctx, listPath, libraryDir)
	if err != nil {
		return ReadingListStatusResult{}, err
	}
	res := ReadingListStatusResult{
		Schema:        ReadingListStatusSchema,
		SchemaVersion: 1,
		Path:          abs,
		Total:         len(list.Entries),
		Entries:       make([]ReadingListEntryStatus, 0, len(list.Entries)),
		Limitations:   readingListLimitations(),
	}
	var holdings map[string]Holding
	if libraryDir != "" {
		absLib, libID, lines, err := readLibraryHoldings(ctx, libraryDir, "reading-list status requires an initialized library; run library init on this explicit directory")
		if err != nil {
			return ReadingListStatusResult{}, err
		}
		res.Library = absLib
		res.LibraryID = libID
		holdings = latestHoldings(lines)
	}
	for _, entry := range list.Entries {
		if err := ctx.Err(); err != nil {
			return ReadingListStatusResult{}, err
		}
		st := ReadingListEntryStatus{
			Entry:        entry,
			Availability: ReadingListAvailabilityUnknown,
		}
		switch entry.Kind {
		case ReadingListKindExternal:
			st.ActionState = ReadingListActionOpenProvider
		case ReadingListKindLocal:
			if h, ok := holdings[entry.AssetID]; ok {
				st.ActionState = ReadingListActionReadOffline
				st.Availability = ReadingListAvailabilityLocalHeld
				st.HoldingFormat = h.Format
				st.HoldingStatus = h.Status
				st.HoldingPath = h.Path
			} else {
				st.ActionState = ReadingListActionMissingLocal
			}
		}
		res.Entries = append(res.Entries, st)
	}
	return res, nil
}

// ReadingListLookup finds one entry's offline status by ID for deliberate open.
func ReadingListLookup(ctx context.Context, listPath, libraryDir, id string) (ReadingListEntryStatus, string, error) {
	if !validReadingListID(id) {
		return ReadingListEntryStatus{}, "", errors.New("reading-list open requires a valid --id")
	}
	status, err := ReadingListStatus(ctx, listPath, libraryDir)
	if err != nil {
		return ReadingListEntryStatus{}, "", err
	}
	for _, item := range status.Entries {
		if item.Entry.ID == id {
			return item, status.Library, nil
		}
	}
	return ReadingListEntryStatus{}, "", fmt.Errorf("reading list entry %q not found", id)
}
