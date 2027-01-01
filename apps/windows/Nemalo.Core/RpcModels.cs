using System.Text.Json.Serialization;

namespace Nemalo.Core;

public sealed record ReleaseIdentity(
    [property: JsonPropertyName("version")] string Version,
    [property: JsonPropertyName("commit")] string? Commit,
    [property: JsonPropertyName("go")] string? Go,
    [property: JsonPropertyName("platform")] string? Platform,
    [property: JsonPropertyName("release_url")] string? ReleaseUrl);

public sealed record HelloResult(
    [property: JsonPropertyName("protocol")] string Protocol,
    [property: JsonPropertyName("protocol_version")] int ProtocolVersion,
    [property: JsonPropertyName("release")] ReleaseIdentity Release,
    [property: JsonPropertyName("platform")] string Platform,
    [property: JsonPropertyName("network_enabled")] bool NetworkEnabled,
    [property: JsonPropertyName("configured_library")] string? ConfiguredLibrary,
    [property: JsonPropertyName("configured_theme")] string ConfiguredTheme,
    [property: JsonPropertyName("methods")] IReadOnlyList<string> Methods);

public sealed record ThemePalette(
    [property: JsonPropertyName("name")] string Name,
    [property: JsonPropertyName("surface")] string Surface,
    [property: JsonPropertyName("surface_alt")] string SurfaceAlt,
    [property: JsonPropertyName("border")] string Border,
    [property: JsonPropertyName("border_focus")] string BorderFocus,
    [property: JsonPropertyName("ink")] string Ink,
    [property: JsonPropertyName("muted")] string Muted,
    [property: JsonPropertyName("accent")] string Accent,
    [property: JsonPropertyName("success")] string Success,
    [property: JsonPropertyName("warning")] string Warning,
    [property: JsonPropertyName("danger")] string Danger,
    [property: JsonPropertyName("network")] string Network,
    [property: JsonPropertyName("reader_accent")] string ReaderAccent,
    [property: JsonPropertyName("highlight_bg")] string HighlightBg);

public sealed record ThemeSpec(
    [property: JsonPropertyName("default_mode")] string DefaultMode,
    [property: JsonPropertyName("light")] ThemePalette Light,
    [property: JsonPropertyName("dark")] ThemePalette Dark);

public sealed record ThemeResult(
    [property: JsonPropertyName("configured_mode")] string ConfiguredMode,
    [property: JsonPropertyName("spec")] ThemeSpec Spec);

public sealed record Capability(
    [property: JsonPropertyName("name")] string Name,
    [property: JsonPropertyName("available")] bool Available,
    [property: JsonPropertyName("recommended")] bool Recommended,
    [property: JsonPropertyName("use")] string Use)
{
    public string DisplaySummary =>
        $"[{ (Available ? "Available" : "Unavailable") }] {Name}" +
        (Recommended ? " (recommended)" : string.Empty) +
        $" - {Use}";
}

public sealed record ScannerSignatures(
    [property: JsonPropertyName("tool")] string Tool,
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("version")] string? Version,
    [property: JsonPropertyName("age_days")] int? AgeDays,
    [property: JsonPropertyName("advice")] string? Advice)
{
    public string DisplaySummary =>
        $"Signatures ({Tool}): {Status}" +
        (!string.IsNullOrWhiteSpace(Version) ? $"  |  version {Version}" : string.Empty) +
        (AgeDays.HasValue ? $"  |  age {AgeDays.Value}d" : string.Empty) +
        (!string.IsNullOrWhiteSpace(Advice) ? $"  |  {Advice}" : string.Empty);
}

public sealed record DoctorReport(
    [property: JsonPropertyName("platform")] string Platform,
    [property: JsonPropertyName("go")] string Go,
    [property: JsonPropertyName("security_status")] string SecurityStatus,
    [property: JsonPropertyName("scanner_recommendation")] string ScannerRecommendation,
    [property: JsonPropertyName("scanner_setup")] string? ScannerSetup,
    [property: JsonPropertyName("signatures")] ScannerSignatures? Signatures,
    [property: JsonPropertyName("capabilities")] IReadOnlyList<Capability> Capabilities);

public sealed record JournalUsage(
    [property: JsonPropertyName("name")] string Name,
    [property: JsonPropertyName("bytes")] long Bytes,
    [property: JsonPropertyName("limit_bytes")] long LimitBytes,
    [property: JsonPropertyName("percent")] int Percent,
    [property: JsonPropertyName("warning")] bool Warning,
    [property: JsonPropertyName("estimated_remaining")] long EstimatedRemaining = 0,
    [property: JsonPropertyName("assumed_record_bytes")] long AssumedRecordBytes = 0)
{
    public string DisplaySummary
    {
        get
        {
            var warn = Warning ? "  |  WARNING >= 90%" : string.Empty;
            var rem = EstimatedRemaining > 0 ? $"  |  ~{EstimatedRemaining} records left" : string.Empty;
            return $"{Name}: {Bytes} / {LimitBytes} bytes ({Percent}%){rem}{warn}";
        }
    }
}

public sealed record LibraryState(
    [property: JsonPropertyName("root")] string Root,
    [property: JsonPropertyName("library_id")] string? LibraryId,
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("journal_records")] int JournalRecords,
    [property: JsonPropertyName("created")] bool Created,
    [property: JsonPropertyName("resumed")] bool Resumed,
    [property: JsonPropertyName("durability")] string Durability,
    [property: JsonPropertyName("operations_sequence")] int OperationsSequence = 0,
    [property: JsonPropertyName("journals")] IReadOnlyList<JournalUsage>? Journals = null);

public sealed record HoldingSource(
    [property: JsonPropertyName("declared_titles")] IReadOnlyList<string>? DeclaredTitles = null);

public sealed record ManagedHolding(
    [property: JsonPropertyName("id")] string Id,
    [property: JsonPropertyName("sha256")] string? Sha256,
    [property: JsonPropertyName("bytes")] long Bytes,
    [property: JsonPropertyName("format")] string Format,
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("reason")] string? Reason,
    [property: JsonPropertyName("path")] string? Path,
    [property: JsonPropertyName("titles")] IReadOnlyList<string>? Titles,
    [property: JsonPropertyName("languages")] IReadOnlyList<string>? Languages,
    [property: JsonPropertyName("sources")] IReadOnlyList<HoldingSource>? Sources = null)
{
    public string DisplayTitle
    {
        get
        {
            if (Titles is { Count: > 0 } t && !string.IsNullOrWhiteSpace(t[0]))
            {
                return t[0];
            }
            if (Sources is not null)
            {
                foreach (var src in Sources)
                {
                    if (src.DeclaredTitles is { Count: > 0 } dt)
                    {
                        foreach (var candidate in dt)
                        {
                            if (!string.IsNullOrWhiteSpace(candidate))
                            {
                                return $"{candidate} (declared by source)";
                            }
                        }
                    }
                }
            }
            return Id.Length > 22 ? Id[..20] + "..." : Id;
        }
    }

    public string DisplayMeta =>
        $"{Format.ToUpperInvariant()}  |  {Status}  |  {FormatBytes(Bytes)}"
        + (Languages is { Count: > 0 } l ? $"  |  {string.Join(", ", l)}" : string.Empty);

    public string ShortId => Id.Length > 16 ? Id[..16] : Id;

    public bool IsBuiltInReadable =>
        Format.Equals("epub", StringComparison.OrdinalIgnoreCase) ||
        Format.Equals("pdf", StringComparison.OrdinalIgnoreCase);

    private static string FormatBytes(long bytes) => bytes switch
    {
        >= 1024 * 1024 => $"{bytes / (1024.0 * 1024.0):0.1} MiB",
        >= 1024 => $"{bytes / 1024.0:0.0} KiB",
        _ => $"{bytes} B",
    };
}

public sealed record ManagedPage(
    [property: JsonPropertyName("library_id")] string? LibraryId,
    [property: JsonPropertyName("library")] string? Library,
    [property: JsonPropertyName("total_holdings")] int TotalHoldings,
    [property: JsonPropertyName("offset")] int Offset,
    [property: JsonPropertyName("holdings")] IReadOnlyList<ManagedHolding> Holdings);

public sealed record CoverResult(
    [property: JsonPropertyName("asset_id")] string AssetId,
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("member")] string? Member,
    [property: JsonPropertyName("media")] string? Media,
    [property: JsonPropertyName("declaration")] string? Declaration,
    [property: JsonPropertyName("data_base64")] string? DataBase64);

public sealed record PassageHit(
    [property: JsonPropertyName("asset_id")] string AssetId,
    [property: JsonPropertyName("format")] string Format,
    [property: JsonPropertyName("title")] string? Title,
    [property: JsonPropertyName("representation")] string Representation,
    [property: JsonPropertyName("unit")] int Unit,
    [property: JsonPropertyName("page_label")] string? PageLabel,
    [property: JsonPropertyName("start")] int Start,
    [property: JsonPropertyName("end")] int End,
    [property: JsonPropertyName("excerpt")] string Excerpt,
    [property: JsonPropertyName("cursor")] string? Cursor)
{
    public string DisplayHeader =>
        $"{(string.IsNullOrWhiteSpace(Title) ? AssetId : Title)} ({Format.ToUpperInvariant()}, unit {Unit + 1})";
}

public sealed record PassageResult(
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("complete")] bool Complete,
    [property: JsonPropertyName("query")] string Query,
    [property: JsonPropertyName("hits")] IReadOnlyList<PassageHit> Hits,
    [property: JsonPropertyName("searched")] int Searched,
    [property: JsonPropertyName("deferred")] int Deferred,
    [property: JsonPropertyName("continuation")] string? Continuation);

public sealed record ContentUnit(
    [property: JsonPropertyName("index")] int Index,
    [property: JsonPropertyName("kind")] string? Kind,
    [property: JsonPropertyName("member")] string? Member,
    [property: JsonPropertyName("text_bytes")] int TextBytes,
    [property: JsonPropertyName("page_label")] string? PageLabel)
{
    public string DisplayLabel =>
        !string.IsNullOrWhiteSpace(PageLabel)
            ? $"Page {PageLabel}"
            : !string.IsNullOrWhiteSpace(Member)
                ? $"{Index + 1}. {Member}"
                : $"Section {Index + 1}";
}

public sealed record ReaderToken(
    [property: JsonPropertyName("index")] int Index,
    [property: JsonPropertyName("kind")] string Kind,
    [property: JsonPropertyName("text")] string Text,
    [property: JsonPropertyName("before")] string? Before,
    [property: JsonPropertyName("focus")] string? Focus,
    [property: JsonPropertyName("after")] string? After,
    [property: JsonPropertyName("unit")] int Unit,
    [property: JsonPropertyName("offset")] int Offset,
    [property: JsonPropertyName("pause")] string? Pause,
    [property: JsonPropertyName("dwell_ms")] long DwellMs,
    [property: JsonPropertyName("join")] bool Join,
    [property: JsonPropertyName("soft")] bool Soft);

public sealed record ReaderUtterance(
    [property: JsonPropertyName("start_index")] int StartIndex,
    [property: JsonPropertyName("end_index")] int EndIndex,
    [property: JsonPropertyName("start_unit")] int StartUnit,
    [property: JsonPropertyName("start_offset")] int StartOffset,
    [property: JsonPropertyName("end_unit")] int EndUnit,
    [property: JsonPropertyName("end_offset")] int EndOffset,
    [property: JsonPropertyName("kind")] string Kind,
    [property: JsonPropertyName("text")] string Text);

public sealed record ReaderLoadResult(
    [property: JsonPropertyName("asset_id")] string AssetId,
    [property: JsonPropertyName("representation")] string Representation,
    [property: JsonPropertyName("representation_id")] string? RepresentationId,
    [property: JsonPropertyName("unit")] int Unit,
    [property: JsonPropertyName("unit_label")] string UnitLabel,
    [property: JsonPropertyName("offset")] int Offset,
    [property: JsonPropertyName("end_offset")] int EndOffset,
    [property: JsonPropertyName("continuation")] string? Continuation,
    [property: JsonPropertyName("end_of_unit")] bool EndOfUnit,
    [property: JsonPropertyName("range_status")] string? RangeStatus,
    [property: JsonPropertyName("rate")] int Rate,
    [property: JsonPropertyName("units")] IReadOnlyList<ContentUnit> Units,
    [property: JsonPropertyName("text")] string Text,
    [property: JsonPropertyName("tokens")] IReadOnlyList<ReaderToken> Tokens,
    [property: JsonPropertyName("utterances")] IReadOnlyList<ReaderUtterance> Utterances);

public sealed record ImportResult(
    [property: JsonPropertyName("applied")] bool Applied,
    [property: JsonPropertyName("already_held")] bool AlreadyHeld,
    [property: JsonPropertyName("asset_id")] string? AssetId,
    [property: JsonPropertyName("format")] string? Format,
    [property: JsonPropertyName("status")] string? Status,
    [property: JsonPropertyName("reason")] string? Reason,
    [property: JsonPropertyName("plan")] string? Plan,
    [property: JsonPropertyName("scan_requested")] bool ScanRequested,
    [property: JsonPropertyName("antivirus")] string? Antivirus,
    [property: JsonPropertyName("findings")] IReadOnlyList<string>? Findings,
    [property: JsonPropertyName("limitations")] IReadOnlyList<string>? Limitations,
    [property: JsonPropertyName("write_outcome")] string? WriteOutcome = null);

public sealed record ExportResult(
    [property: JsonPropertyName("asset_id")] string AssetId,
    [property: JsonPropertyName("format")] string Format,
    [property: JsonPropertyName("title")] string? Title,
    [property: JsonPropertyName("path")] string Path,
    [property: JsonPropertyName("bytes")] long Bytes,
    [property: JsonPropertyName("sha256")] string? Sha256,
    [property: JsonPropertyName("read_only")] bool ReadOnly,
    [property: JsonPropertyName("launched")] string? Launched);

public sealed record AccessibilityMetadata(
    [property: JsonPropertyName("conforms_to")] IReadOnlyList<string>? ConformsTo,
    [property: JsonPropertyName("access_modes")] IReadOnlyList<string>? AccessModes,
    [property: JsonPropertyName("access_modes_sufficient")] IReadOnlyList<string>? AccessModesSufficient,
    [property: JsonPropertyName("features")] IReadOnlyList<string>? Features,
    [property: JsonPropertyName("hazards")] IReadOnlyList<string>? Hazards,
    [property: JsonPropertyName("summary")] string? Summary,
    [property: JsonPropertyName("certified_by")] IReadOnlyList<string>? CertifiedBy);

public sealed record CslItem(
    [property: JsonPropertyName("id")] string Id,
    [property: JsonPropertyName("type")] string Type,
    [property: JsonPropertyName("title")] string? Title,
    [property: JsonPropertyName("language")] string? Language,
    [property: JsonPropertyName("ISBN")] string? Isbn,
    [property: JsonPropertyName("DOI")] string? Doi,
    [property: JsonPropertyName("publisher")] string? Publisher = null);

public sealed record CitationResult(
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("csl_json")] IReadOnlyList<CslItem>? CslJson,
    [property: JsonPropertyName("limitations")] IReadOnlyList<string>? Limitations,
    [property: JsonPropertyName("package_verified")] bool? PackageVerified = null,
    [property: JsonPropertyName("package_status")] string? PackageStatus = null,
    [property: JsonPropertyName("accessibility")] AccessibilityMetadata? Accessibility = null);

public sealed record CitationExportResult(
    [property: JsonPropertyName("format")] string Format,
    [property: JsonPropertyName("text")] string Text,
    [property: JsonPropertyName("result")] CitationResult Result);

public sealed record EvidenceCheckItem(
    [property: JsonPropertyName("reference")] string Reference,
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("asset_id")] string? AssetId = null,
    [property: JsonPropertyName("stale_binding")] string? StaleBinding = null)
{
    public string DisplaySummary =>
        $"{Status}" +
        (!string.IsNullOrWhiteSpace(StaleBinding) ? $" (stale: {StaleBinding})" : string.Empty) +
        (!string.IsNullOrWhiteSpace(AssetId) ? $"  |  {AssetId}" : string.Empty);
}

public sealed record EvidenceCheckResult(
    [property: JsonPropertyName("library")] string Library,
    [property: JsonPropertyName("library_id")] string? LibraryId,
    [property: JsonPropertyName("byte_status")] string ByteStatus,
    [property: JsonPropertyName("operations_sequence")] int OperationsSequence,
    [property: JsonPropertyName("items")] IReadOnlyList<EvidenceCheckItem> Items,
    [property: JsonPropertyName("limitations")] IReadOnlyList<string>? Limitations);

public sealed record CompactResult(
    [property: JsonPropertyName("applied")] bool Applied,
    [property: JsonPropertyName("already_compacted")] bool AlreadyCompacted,
    [property: JsonPropertyName("library")] string Library,
    [property: JsonPropertyName("journal_schema_before")] int JournalSchemaBefore,
    [property: JsonPropertyName("journal_schema_after")] int JournalSchemaAfter,
    [property: JsonPropertyName("operations_bytes_before")] long OperationsBytesBefore,
    [property: JsonPropertyName("operations_bytes_after")] long OperationsBytesAfter,
    [property: JsonPropertyName("holdings_bytes_before")] long HoldingsBytesBefore,
    [property: JsonPropertyName("holdings_bytes_after")] long HoldingsBytesAfter,
    [property: JsonPropertyName("holdings_count")] int HoldingsCount,
    [property: JsonPropertyName("checkpoint_sequence")] int CheckpointSequence,
    [property: JsonPropertyName("plan")] string? Plan,
    [property: JsonPropertyName("durability")] string Durability);

public sealed record ReadingListEntry(
    [property: JsonPropertyName("id")] string Id,
    [property: JsonPropertyName("title")] string Title,
    [property: JsonPropertyName("kind")] string Kind,
    [property: JsonPropertyName("provider")] string? Provider,
    [property: JsonPropertyName("url")] string? Url,
    [property: JsonPropertyName("asset_id")] string? AssetId,
    [property: JsonPropertyName("added_at")] string AddedAt);

public sealed record ReadingListEntryStatus(
    [property: JsonPropertyName("entry")] ReadingListEntry Entry,
    [property: JsonPropertyName("action_state")] string ActionState,
    [property: JsonPropertyName("availability")] string Availability,
    [property: JsonPropertyName("holding_format")] string? HoldingFormat = null,
    [property: JsonPropertyName("holding_status")] string? HoldingStatus = null)
{
    public string DisplaySummary =>
        $"{Entry.Title}  |  {ActionState} ({Availability})" +
        (!string.IsNullOrWhiteSpace(Entry.Provider) ? $"  |  {Entry.Provider}" : string.Empty) +
        (!string.IsNullOrWhiteSpace(Entry.Url) ? $"  |  {Entry.Url}" : string.Empty);
}

public sealed record ReadingListStatusResult(
    [property: JsonPropertyName("path")] string Path,
    [property: JsonPropertyName("total")] int Total,
    [property: JsonPropertyName("entries")] IReadOnlyList<ReadingListEntryStatus> Entries);

public sealed record ReadingListChangeResult(
    [property: JsonPropertyName("action")] string Action,
    [property: JsonPropertyName("path")] string Path,
    [property: JsonPropertyName("entry")] ReadingListEntry Entry,
    [property: JsonPropertyName("total")] int Total);

public sealed record ReadingListOpenResult(
    [property: JsonPropertyName("apply_requested")] bool ApplyRequested,
    [property: JsonPropertyName("applied")] bool Applied,
    [property: JsonPropertyName("entry")] ReadingListEntryStatus Entry,
    [property: JsonPropertyName("target")] string? Target = null,
    [property: JsonPropertyName("launched")] string? Launched = null);

public sealed record ReadingNoteEntry(
    [property: JsonPropertyName("kind")] string Kind,
    [property: JsonPropertyName("quote")] string? Quote = null,
    [property: JsonPropertyName("note")] string? Note = null,
    [property: JsonPropertyName("chapter")] string? Chapter = null);

public sealed record ReadingNoteBatch(
    [property: JsonPropertyName("batch_id")] string BatchId,
    [property: JsonPropertyName("source_format")] string SourceFormat,
    [property: JsonPropertyName("work_title")] string WorkTitle,
    [property: JsonPropertyName("link_confidence")] string LinkConfidence,
    [property: JsonPropertyName("asset_id")] string? AssetId = null,
    [property: JsonPropertyName("matched_identifier")] string? MatchedIdentifier = null,
    [property: JsonPropertyName("entries")] IReadOnlyList<ReadingNoteEntry>? Entries = null)
{
    public string DisplaySummary =>
        $"{WorkTitle} ({SourceFormat}, {Entries?.Count ?? 0} notes)  |  {LinkConfidence}" +
        (!string.IsNullOrWhiteSpace(MatchedIdentifier) ? $" ({MatchedIdentifier})" : string.Empty);
}

public sealed record ReadingNoteBatchView(
    [property: JsonPropertyName("batch")] ReadingNoteBatch Batch,
    [property: JsonPropertyName("holding_present")] bool HoldingPresent)
{
    public string DisplaySummary =>
        $"{Batch.DisplaySummary}" + (HoldingPresent ? "  |  held locally" : string.Empty);
}

public sealed record NotesImportResult(
    [property: JsonPropertyName("applied")] bool Applied,
    [property: JsonPropertyName("already_recorded")] bool AlreadyRecorded,
    [property: JsonPropertyName("input")] string Input,
    [property: JsonPropertyName("output")] string Output,
    [property: JsonPropertyName("plan")] string? Plan,
    [property: JsonPropertyName("batch")] ReadingNoteBatch Batch,
    [property: JsonPropertyName("total_batches")] int TotalBatches);

public sealed record NotesListResult(
    [property: JsonPropertyName("path")] string Path,
    [property: JsonPropertyName("total_batches")] int TotalBatches,
    [property: JsonPropertyName("batches")] IReadOnlyList<ReadingNoteBatchView> Batches);

public sealed record NotesRemoveResult(
    [property: JsonPropertyName("path")] string Path,
    [property: JsonPropertyName("removed")] ReadingNoteBatch Removed,
    [property: JsonPropertyName("total_batches")] int TotalBatches);

public sealed record DiscoveryRecord(
    [property: JsonPropertyName("id")] string Id,
    [property: JsonPropertyName("title")] string Title,
    [property: JsonPropertyName("authors")] IReadOnlyList<string>? Authors,
    [property: JsonPropertyName("languages")] IReadOnlyList<string>? Languages,
    [property: JsonPropertyName("landing_page")] string? LandingPage,
    [property: JsonPropertyName("access_type")] string? AccessType,
    [property: JsonPropertyName("year")] int Year)
{
    public string DisplaySubtitle =>
        (Authors is { Count: > 0 } a ? string.Join(", ", a) : "Unknown author")
        + (!string.IsNullOrWhiteSpace(AccessType) ? $"  |  {AccessType}" : string.Empty)
        + (Year > 0 ? $"  |  {Year}" : string.Empty);
}

public sealed record DiscoveryPage(
    [property: JsonPropertyName("source")] string Source,
    [property: JsonPropertyName("query")] string Query,
    [property: JsonPropertyName("total")] int Total,
    [property: JsonPropertyName("results")] IReadOnlyList<DiscoveryRecord> Results);

public sealed record BookmarkEntry(
    [property: JsonPropertyName("id")] string? Id,
    [property: JsonPropertyName("asset_id")] string AssetId,
    [property: JsonPropertyName("representation")] string Representation,
    [property: JsonPropertyName("representation_id")] string? RepresentationId,
    [property: JsonPropertyName("unit")] int Unit,
    [property: JsonPropertyName("offset")] int Offset,
    [property: JsonPropertyName("cursor")] string? Cursor,
    [property: JsonPropertyName("note")] string? Note)
{
    public string DisplaySummary =>
        $"{AssetId}  |  unit {Unit + 1}, offset {Offset}"
        + (!string.IsNullOrWhiteSpace(Note) ? $"  |  {Note}" : string.Empty);
}

public sealed record BookmarkState(
    [property: JsonPropertyName("library")] string? Library,
    [property: JsonPropertyName("enabled")] bool Enabled,
    [property: JsonPropertyName("bookmarks")] IReadOnlyList<BookmarkEntry>? Bookmarks,
    [property: JsonPropertyName("library_id")] string? LibraryId = null);

public sealed record BookmarkResumeResult(
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("detail")] string? Detail,
    [property: JsonPropertyName("bookmark")] BookmarkEntry Bookmark);

public sealed record SpeechStatus(
    [property: JsonPropertyName("available")] bool Available,
    [property: JsonPropertyName("engine")] string? Engine,
    [property: JsonPropertyName("detail")] string Detail);

public sealed record LibraryCheckResult(
    [property: JsonPropertyName("healthy")] bool Healthy,
    [property: JsonPropertyName("holdings")] int Holdings,
    [property: JsonPropertyName("verified")] int Verified,
    [property: JsonPropertyName("checked")] int Checked,
    [property: JsonPropertyName("unverified")] int Unverified,
    [property: JsonPropertyName("cleanups")] int Cleanups,
    [property: JsonPropertyName("held_files")] int HeldFiles,
    [property: JsonPropertyName("limitations")] IReadOnlyList<string>? Limitations);

public sealed record RecordedJob(
    [property: JsonPropertyName("id")] string Id,
    [property: JsonPropertyName("kind")] string Kind,
    [property: JsonPropertyName("recorded_status")] string RecordedStatus,
    [property: JsonPropertyName("recorded_updated")] string RecordedUpdated,
    [property: JsonPropertyName("journal_integrity")] string JournalIntegrity,
    [property: JsonPropertyName("relationship")] string Relationship)
{
    public string DisplaySummary => $"{Kind} ({RecordedStatus})  |  {JournalIntegrity}  |  {Relationship}";
}

public sealed record JobSnapshotResult(
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("catalog_observation")] string CatalogObservation,
    [property: JsonPropertyName("jobs")] IReadOnlyList<RecordedJob> Jobs);

public sealed record LocateMatch(
    [property: JsonPropertyName("unit")] int Unit,
    [property: JsonPropertyName("start")] int Start,
    [property: JsonPropertyName("end")] int End,
    [property: JsonPropertyName("page_label")] string? PageLabel,
    [property: JsonPropertyName("member")] string? Member,
    [property: JsonPropertyName("cursor")] string Cursor)
{
    public string DisplaySummary =>
        !string.IsNullOrWhiteSpace(PageLabel)
            ? $"Page {PageLabel} (offset {Start})"
            : $"Unit {Unit + 1} (offset {Start})";
}

public sealed record LocateResult(
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("representation")] string? Representation,
    [property: JsonPropertyName("matches")] IReadOnlyList<LocateMatch>? Matches);

public sealed record OfferedFile(
    [property: JsonPropertyName("name")] string Name,
    [property: JsonPropertyName("source_format")] string? SourceFormat,
    [property: JsonPropertyName("candidate_kind")] string? CandidateKind,
    [property: JsonPropertyName("declared_bytes")] long? DeclaredBytes,
    [property: JsonPropertyName("access_status")] string? AccessStatus,
    [property: JsonPropertyName("rights_status")] string? RightsStatus,
    [property: JsonPropertyName("drm_status")] string? DrmStatus,
    [property: JsonPropertyName("download_url")] string? DownloadUrl)
{
    public bool CanAcquire => !string.IsNullOrWhiteSpace(DownloadUrl);

    public string DisplaySummary =>
        $"{Name}  |  {SourceFormat ?? "unknown"}  |  {AccessStatus ?? "unknown"}"
        + (CanAcquire ? "  |  acquirable" : "  |  metadata only");
}

public sealed record DiscoveryEdition(
    [property: JsonPropertyName("id")] string Id,
    [property: JsonPropertyName("title")] string? Title,
    [property: JsonPropertyName("languages")] IReadOnlyList<string>? Languages,
    [property: JsonPropertyName("publishers")] IReadOnlyList<string>? Publishers,
    [property: JsonPropertyName("dates")] IReadOnlyList<string>? Dates,
    [property: JsonPropertyName("isbns")] IReadOnlyList<string>? Isbns,
    [property: JsonPropertyName("archive_id")] string? ArchiveId,
    [property: JsonPropertyName("landing_page")] string? LandingPage,
    [property: JsonPropertyName("findings")] IReadOnlyList<string>? Findings)
{
    public string TargetId => !string.IsNullOrWhiteSpace(ArchiveId) ? ArchiveId : Id;

    public string DisplaySummary =>
        $"{(string.IsNullOrWhiteSpace(Title) ? Id : Title)}" +
        (Dates is { Count: > 0 } d ? $" ({d[0]})" : string.Empty) +
        (Publishers is { Count: > 0 } p ? $"  |  {p[0]}" : string.Empty) +
        (!string.IsNullOrWhiteSpace(ArchiveId) ? $"  |  {ArchiveId}" : $"  |  {Id}");
}

public sealed record DiscoveryEvaluation(
    [property: JsonPropertyName("complete")] bool Complete,
    [property: JsonPropertyName("id")] string Id,
    [property: JsonPropertyName("source")] string Source,
    [property: JsonPropertyName("titles")] IReadOnlyList<string>? Titles,
    [property: JsonPropertyName("creators")] IReadOnlyList<string>? Creators,
    [property: JsonPropertyName("rights_statements")] IReadOnlyList<string>? RightsStatements,
    [property: JsonPropertyName("landing_page")] string? LandingPage,
    [property: JsonPropertyName("access_status")] string? AccessStatus,
    [property: JsonPropertyName("files")] IReadOnlyList<OfferedFile>? Files,
    [property: JsonPropertyName("editions")] IReadOnlyList<DiscoveryEdition>? Editions,
    [property: JsonPropertyName("edition_count")] int EditionCount,
    [property: JsonPropertyName("limitations")] IReadOnlyList<string>? Limitations);

public sealed record AcquisitionResult(
    [property: JsonPropertyName("complete")] bool Complete,
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("output")] string? Output,
    [property: JsonPropertyName("content_path")] string? ContentPath,
    [property: JsonPropertyName("antivirus")] string? Antivirus);

public sealed record NavEntry(
    [property: JsonPropertyName("label")] string Label,
    [property: JsonPropertyName("order")] int Order,
    [property: JsonPropertyName("level")] int Level,
    [property: JsonPropertyName("evidence")] string Evidence,
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("unit")] int? Unit,
    [property: JsonPropertyName("offset")] int? Offset);

public sealed record NavDocument(
    [property: JsonPropertyName("evidence")] string Evidence,
    [property: JsonPropertyName("path")] string? Path,
    [property: JsonPropertyName("problem")] string? Problem,
    [property: JsonPropertyName("entries")] IReadOnlyList<NavEntry>? Entries);

public sealed record ContentNavigationResult(
    [property: JsonPropertyName("status")] string Status,
    [property: JsonPropertyName("navigation")] IReadOnlyList<NavDocument>? Navigation);

public sealed record NavigationChoice(int Unit, int Offset, string DisplayLabel)
{
    public static IReadOnlyList<NavigationChoice> BuildList(
        IReadOnlyList<ContentUnit> units,
        ContentNavigationResult? navigation)
    {
        if (navigation?.Navigation is { Count: > 0 } docs)
        {
            NavDocument? preferred = null;
            foreach (var doc in docs)
            {
                if (doc.Entries is not { Count: > 0 })
                {
                    continue;
                }
                if (string.Equals(doc.Evidence, "nav-doc", StringComparison.OrdinalIgnoreCase))
                {
                    preferred = doc;
                    break;
                }
                preferred ??= doc;
            }

            if (preferred?.Entries is { Count: > 0 } entries)
            {
                var list = new List<NavigationChoice>(entries.Count);
                foreach (var e in entries)
                {
                    if (!string.Equals(e.Status, "resolved", StringComparison.OrdinalIgnoreCase) || e.Unit is null)
                    {
                        continue;
                    }
                    var label = string.IsNullOrWhiteSpace(e.Label) ? $"Section {e.Unit.Value + 1}" : e.Label.Trim();
                    var depth = Math.Clamp(e.Level - 1, 0, 4);
                    var prefix = depth > 0 ? new string(' ', depth * 2) : string.Empty;
                    list.Add(new NavigationChoice(e.Unit.Value, Math.Max(0, e.Offset ?? 0), prefix + label));
                }
                if (list.Count > 0)
                {
                    return list;
                }
            }
        }

        var fallback = new List<NavigationChoice>(units.Count);
        foreach (var u in units)
        {
            fallback.Add(new NavigationChoice(u.Index, 0, u.DisplayLabel));
        }
        return fallback;
    }

    public static int FindActiveIndex(IReadOnlyList<NavigationChoice> choices, int unit, int offset)
    {
        if (choices.Count == 0)
        {
            return 0;
        }
        var best = -1;
        var bestUnit = int.MinValue;
        var bestOffset = int.MinValue;
        for (var i = 0; i < choices.Count; i++)
        {
            var c = choices[i];
            if (c.Unit < unit || (c.Unit == unit && c.Offset <= offset))
            {
                if (best < 0 || c.Unit > bestUnit || (c.Unit == bestUnit && c.Offset >= bestOffset))
                {
                    best = i;
                    bestUnit = c.Unit;
                    bestOffset = c.Offset;
                }
            }
        }
        if (best >= 0)
        {
            return best;
        }
        for (var i = 0; i < choices.Count; i++)
        {
            if (choices[i].Unit == unit)
            {
                return i;
            }
        }
        return 0;
    }
}
