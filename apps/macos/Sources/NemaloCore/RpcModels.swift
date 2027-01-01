import Foundation

public struct ReleaseIdentity: Codable, Equatable, Sendable {
    public let version: String
    public let commit: String?
    public let go: String?
    public let platform: String?
    public let releaseURL: String?

    enum CodingKeys: String, CodingKey {
        case version, commit, go, platform
        case releaseURL = "release_url"
    }
}

public struct HelloResult: Codable, Equatable, Sendable {
    public let protocolName: String
    public let protocolVersion: Int
    public let release: ReleaseIdentity
    public let platform: String
    public let networkEnabled: Bool
    public let configuredLibrary: String?
    public let configuredTheme: String
    public let methods: [String]

    enum CodingKeys: String, CodingKey {
        case protocolName = "protocol"
        case protocolVersion = "protocol_version"
        case release, platform
        case networkEnabled = "network_enabled"
        case configuredLibrary = "configured_library"
        case configuredTheme = "configured_theme"
        case methods
    }
}

public struct ThemePalette: Codable, Equatable, Sendable {
    public let name: String
    public let surface: String
    public let surfaceAlt: String
    public let border: String
    public let borderFocus: String
    public let ink: String
    public let muted: String
    public let accent: String
    public let success: String
    public let warning: String
    public let danger: String
    public let network: String
    public let readerAccent: String
    public let highlightBg: String

    public init(
        name: String,
        surface: String,
        surfaceAlt: String,
        border: String,
        borderFocus: String,
        ink: String,
        muted: String,
        accent: String,
        success: String,
        warning: String,
        danger: String,
        network: String,
        readerAccent: String,
        highlightBg: String
    ) {
        self.name = name
        self.surface = surface
        self.surfaceAlt = surfaceAlt
        self.border = border
        self.borderFocus = borderFocus
        self.ink = ink
        self.muted = muted
        self.accent = accent
        self.success = success
        self.warning = warning
        self.danger = danger
        self.network = network
        self.readerAccent = readerAccent
        self.highlightBg = highlightBg
    }

    enum CodingKeys: String, CodingKey {
        case name, surface, border, ink, muted, accent, success, warning, danger, network
        case surfaceAlt = "surface_alt"
        case borderFocus = "border_focus"
        case readerAccent = "reader_accent"
        case highlightBg = "highlight_bg"
    }
}

public struct ThemeSpec: Codable, Equatable, Sendable {
    public let defaultMode: String
    public let light: ThemePalette
    public let dark: ThemePalette

    enum CodingKeys: String, CodingKey {
        case defaultMode = "default_mode"
        case light, dark
    }
}

public struct ThemeResult: Codable, Equatable, Sendable {
    public let configuredMode: String
    public let spec: ThemeSpec

    enum CodingKeys: String, CodingKey {
        case configuredMode = "configured_mode"
        case spec
    }
}

public struct Capability: Codable, Equatable, Identifiable, Sendable {
    public var id: String { name }
    public let name: String
    public let available: Bool
    public let recommended: Bool?
    public let use: String

    public var displaySummary: String {
        let status = available ? "Available" : "Unavailable"
        let rec = (recommended == true) ? " (recommended)" : ""
        return "[\(status)] \(name)\(rec) - \(use)"
    }
}

public struct ScannerSignatures: Codable, Equatable, Sendable {
    public let tool: String
    public let status: String
    public let version: String?
    public let ageDays: Int?
    public let advice: String?

    public var displaySummary: String {
        var parts = ["Signatures (\(tool)): \(status)"]
        if let v = version, !v.isEmpty {
            parts.append("version \(v)")
        }
        if let age = ageDays {
            parts.append("age \(age)d")
        }
        if let adv = advice, !adv.isEmpty {
            parts.append(adv)
        }
        return parts.joined(separator: "  |  ")
    }

    enum CodingKeys: String, CodingKey {
        case tool, status, version, advice
        case ageDays = "age_days"
    }
}

public struct DoctorReport: Codable, Equatable, Sendable {
    public let platform: String
    public let go: String
    public let securityStatus: String
    public let scannerRecommendation: String
    public let scannerSetup: String?
    public let signatures: ScannerSignatures?
    public let capabilities: [Capability]

    enum CodingKeys: String, CodingKey {
        case platform, go, signatures, capabilities
        case securityStatus = "security_status"
        case scannerRecommendation = "scanner_recommendation"
        case scannerSetup = "scanner_setup"
    }
}

public struct JournalUsage: Codable, Equatable, Identifiable, Sendable {
    public var id: String { name }
    public let name: String
    public let bytes: Int64
    public let limitBytes: Int64
    public let percent: Int
    public let warning: Bool?
    public let estimatedRemaining: Int64?
    public let assumedRecordBytes: Int64?

    public var displaySummary: String {
        let warn = (warning == true) ? "  |  WARNING >= 90%" : ""
        let rem = (estimatedRemaining ?? 0) > 0 ? "  |  ~\(estimatedRemaining!) records left" : ""
        return "\(name): \(bytes) / \(limitBytes) bytes (\(percent)%)\(rem)\(warn)"
    }

    enum CodingKeys: String, CodingKey {
        case name, bytes, percent, warning
        case limitBytes = "limit_bytes"
        case estimatedRemaining = "estimated_remaining"
        case assumedRecordBytes = "assumed_record_bytes"
    }
}

public struct LibraryState: Codable, Equatable, Sendable {
    public let root: String
    public let libraryID: String?
    public let status: String
    public let journalRecords: Int
    public let created: Bool
    public let resumed: Bool
    public let durability: String
    public let operationsSequence: Int?
    public let journals: [JournalUsage]?

    enum CodingKeys: String, CodingKey {
        case root, status, created, resumed, durability, journals
        case libraryID = "library_id"
        case journalRecords = "journal_records"
        case operationsSequence = "operations_sequence"
    }
}

public struct ManagedHolding: Codable, Equatable, Identifiable, Sendable {
    public let id: String
    public let sha256: String?
    public let bytes: Int64
    public let format: String
    public let status: String
    public let reason: String?
    public let path: String?
    public let titles: [String]?
    public let languages: [String]?
    public let sources: [HoldingSource]?

    public struct HoldingSource: Codable, Equatable, Sendable {
        public let declaredTitles: [String]?

        enum CodingKeys: String, CodingKey {
            case declaredTitles = "declared_titles"
        }
    }

    public var displayTitle: String {
        if let first = titles?.first(where: { !$0.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }) {
            return first
        }
        if let sources = sources {
            for src in sources {
                if let declared = src.declaredTitles?.first(where: { !$0.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty }) {
                    return "\(declared) (declared by source)"
                }
            }
        }
        return id.count > 22 ? String(id.prefix(20)) + "..." : id
    }

    public var displayMeta: String {
        var parts = [format.uppercased(), status, Self.formatBytes(bytes)]
        if let langs = languages, !langs.isEmpty {
            parts.append(langs.joined(separator: ", "))
        }
        return parts.joined(separator: "  |  ")
    }

    public var isBuiltInReadable: Bool {
        let fmt = format.lowercased()
        return fmt == "epub" || fmt == "pdf"
    }

    private static func formatBytes(_ bytes: Int64) -> String {
        if bytes >= 1024 * 1024 {
            return String(format: "%.1f MiB", Double(bytes) / (1024.0 * 1024.0))
        }
        if bytes >= 1024 {
            return String(format: "%.0f KiB", Double(bytes) / 1024.0)
        }
        return "\(bytes) B"
    }
}

public struct ManagedPage: Codable, Equatable, Sendable {
    public let libraryID: String?
    public let library: String?
    public let totalHoldings: Int
    public let offset: Int
    public let holdings: [ManagedHolding]

    enum CodingKeys: String, CodingKey {
        case library, offset, holdings
        case libraryID = "library_id"
        case totalHoldings = "total_holdings"
    }
}

public struct CoverResult: Codable, Equatable, Sendable {
    public let assetID: String
    public let status: String
    public let member: String?
    public let media: String?
    public let declaration: String?
    public let dataBase64: String?

    enum CodingKeys: String, CodingKey {
        case status, member, media, declaration
        case assetID = "asset_id"
        case dataBase64 = "data_base64"
    }
}

public struct PassageHit: Codable, Equatable, Identifiable, Sendable {
    public var id: String { "\(assetID):\(unit):\(start)" }
    public let assetID: String
    public let format: String
    public let title: String?
    public let representation: String
    public let unit: Int
    public let pageLabel: String?
    public let start: Int
    public let end: Int
    public let excerpt: String
    public let cursor: String?

    public var displayHeader: String {
        let label = (title?.isEmpty == false ? title! : assetID)
        return "\(label) (\(format.uppercased()), unit \(unit + 1))"
    }

    enum CodingKeys: String, CodingKey {
        case format, title, representation, unit, start, end, excerpt, cursor
        case assetID = "asset_id"
        case pageLabel = "page_label"
    }
}

public struct PassageResult: Codable, Equatable, Sendable {
    public let status: String
    public let complete: Bool
    public let query: String
    public let hits: [PassageHit]
    public let searched: Int
    public let deferred: Int
    public let continuation: String?
}

public struct ContentUnit: Codable, Equatable, Identifiable, Sendable {
    public var id: Int { index }
    public let index: Int
    public let kind: String?
    public let member: String?
    public let textBytes: Int
    public let pageLabel: String?

    public init(index: Int, kind: String?, member: String?, textBytes: Int, pageLabel: String?) {
        self.index = index
        self.kind = kind
        self.member = member
        self.textBytes = textBytes
        self.pageLabel = pageLabel
    }

    public var displayLabel: String {
        if let label = pageLabel, !label.isEmpty {
            return "Page \(label)"
        }
        if let member = member, !member.isEmpty {
            return "\(index + 1). \(member)"
        }
        return "Section \(index + 1)"
    }

    enum CodingKeys: String, CodingKey {
        case index, kind, member
        case textBytes = "text_bytes"
        case pageLabel = "page_label"
    }
}

public struct ReaderToken: Codable, Equatable, Identifiable, Sendable {
    public var id: Int { index }
    public let index: Int
    public let kind: String
    public let text: String
    public let before: String?
    public let focus: String?
    public let after: String?
    public let unit: Int
    public let offset: Int
    public let pause: String?
    public let dwellMs: Int64
    public let join: Bool?
    public let soft: Bool?

    public init(
        index: Int,
        kind: String,
        text: String,
        before: String?,
        focus: String?,
        after: String?,
        unit: Int,
        offset: Int,
        pause: String?,
        dwellMs: Int64,
        join: Bool?,
        soft: Bool?
    ) {
        self.index = index
        self.kind = kind
        self.text = text
        self.before = before
        self.focus = focus
        self.after = after
        self.unit = unit
        self.offset = offset
        self.pause = pause
        self.dwellMs = dwellMs
        self.join = join
        self.soft = soft
    }

    enum CodingKeys: String, CodingKey {
        case index, kind, text, before, focus, after, unit, offset, pause, join, soft
        case dwellMs = "dwell_ms"
    }
}

public struct ReaderUtterance: Codable, Equatable, Identifiable, Sendable {
    public var id: Int { startIndex }
    public let startIndex: Int
    public let endIndex: Int
    public let startUnit: Int
    public let startOffset: Int
    public let endUnit: Int
    public let endOffset: Int
    public let kind: String
    public let text: String

    public init(
        startIndex: Int,
        endIndex: Int,
        startUnit: Int,
        startOffset: Int,
        endUnit: Int,
        endOffset: Int,
        kind: String,
        text: String
    ) {
        self.startIndex = startIndex
        self.endIndex = endIndex
        self.startUnit = startUnit
        self.startOffset = startOffset
        self.endUnit = endUnit
        self.endOffset = endOffset
        self.kind = kind
        self.text = text
    }

    enum CodingKeys: String, CodingKey {
        case kind, text
        case startIndex = "start_index"
        case endIndex = "end_index"
        case startUnit = "start_unit"
        case startOffset = "start_offset"
        case endUnit = "end_unit"
        case endOffset = "end_offset"
    }
}

public struct ReaderLoadResult: Codable, Equatable, Sendable {
    public let assetID: String
    public let representation: String
    public let representationID: String?
    public let unit: Int
    public let unitLabel: String
    public let offset: Int
    public let endOffset: Int
    public let continuation: String?
    public let endOfUnit: Bool
    public let rangeStatus: String?
    public let rate: Int
    public let units: [ContentUnit]
    public let text: String
    public let tokens: [ReaderToken]
    public let utterances: [ReaderUtterance]

    public init(
        assetID: String,
        representation: String,
        representationID: String?,
        unit: Int,
        unitLabel: String,
        offset: Int,
        endOffset: Int,
        continuation: String?,
        endOfUnit: Bool,
        rangeStatus: String?,
        rate: Int,
        units: [ContentUnit],
        text: String,
        tokens: [ReaderToken],
        utterances: [ReaderUtterance]
    ) {
        self.assetID = assetID
        self.representation = representation
        self.representationID = representationID
        self.unit = unit
        self.unitLabel = unitLabel
        self.offset = offset
        self.endOffset = endOffset
        self.continuation = continuation
        self.endOfUnit = endOfUnit
        self.rangeStatus = rangeStatus
        self.rate = rate
        self.units = units
        self.text = text
        self.tokens = tokens
        self.utterances = utterances
    }

    enum CodingKeys: String, CodingKey {
        case representation, unit, offset, continuation, rate, units, text, tokens, utterances
        case assetID = "asset_id"
        case representationID = "representation_id"
        case unitLabel = "unit_label"
        case endOffset = "end_offset"
        case endOfUnit = "end_of_unit"
        case rangeStatus = "range_status"
    }
}

public struct ImportResult: Codable, Equatable, Sendable {
    public let applied: Bool
    public let alreadyHeld: Bool
    public let assetID: String?
    public let format: String?
    public let status: String?
    public let reason: String?
    public let plan: String?
    public let scanRequested: Bool?
    public let antivirus: String?
    public let findings: [String]?
    public let limitations: [String]?
    public let writeOutcome: String?

    enum CodingKeys: String, CodingKey {
        case applied, format, status, reason, plan, antivirus, findings, limitations
        case alreadyHeld = "already_held"
        case assetID = "asset_id"
        case scanRequested = "scan_requested"
        case writeOutcome = "write_outcome"
    }
}

public struct ExportResult: Codable, Equatable, Sendable {
    public let assetID: String
    public let format: String
    public let title: String?
    public let path: String
    public let bytes: Int64
    public let sha256: String?
    public let readOnly: Bool
    public let launched: String?

    enum CodingKeys: String, CodingKey {
        case format, title, path, bytes, sha256, launched
        case assetID = "asset_id"
        case readOnly = "read_only"
    }
}

public struct AccessibilityMetadata: Codable, Equatable, Sendable {
    public let conformsTo: [String]?
    public let accessModes: [String]?
    public let accessModesSufficient: [String]?
    public let features: [String]?
    public let hazards: [String]?
    public let summary: String?
    public let certifiedBy: [String]?

    enum CodingKeys: String, CodingKey {
        case features, hazards, summary
        case conformsTo = "conforms_to"
        case accessModes = "access_modes"
        case accessModesSufficient = "access_modes_sufficient"
        case certifiedBy = "certified_by"
    }
}

public struct CslItem: Codable, Equatable, Sendable {
    public let id: String
    public let type: String
    public let title: String?
    public let language: String?
    public let isbn: String?
    public let doi: String?
    public let publisher: String?

    enum CodingKeys: String, CodingKey {
        case id, type, title, language, publisher
        case isbn = "ISBN"
        case doi = "DOI"
    }
}

public struct CitationResult: Codable, Equatable, Sendable {
    public let status: String
    public let cslJSON: [CslItem]?
    public let limitations: [String]?
    public let packageVerified: Bool?
    public let packageStatus: String?
    public let accessibility: AccessibilityMetadata?

    enum CodingKeys: String, CodingKey {
        case status, limitations, accessibility
        case cslJSON = "csl_json"
        case packageVerified = "package_verified"
        case packageStatus = "package_status"
    }
}

public struct CitationExportResult: Codable, Equatable, Sendable {
    public let format: String
    public let text: String
    public let result: CitationResult
}

public struct EvidenceCheckItem: Codable, Equatable, Sendable {
    public let reference: String
    public let status: String
    public let assetID: String?
    public let staleBinding: String?

    public var displaySummary: String {
        var parts = [status]
        if let stale = staleBinding, !stale.isEmpty {
            parts.append("(stale: \(stale))")
        }
        if let asset = assetID, !asset.isEmpty {
            parts.append("|  \(asset)")
        }
        return parts.joined(separator: "  ")
    }

    enum CodingKeys: String, CodingKey {
        case reference, status
        case assetID = "asset_id"
        case staleBinding = "stale_binding"
    }
}

public struct EvidenceCheckResult: Codable, Equatable, Sendable {
    public let library: String
    public let libraryID: String?
    public let byteStatus: String
    public let operationsSequence: Int
    public let items: [EvidenceCheckItem]
    public let limitations: [String]?

    enum CodingKeys: String, CodingKey {
        case library, items, limitations
        case libraryID = "library_id"
        case byteStatus = "byte_status"
        case operationsSequence = "operations_sequence"
    }
}

public struct CompactResult: Codable, Equatable, Sendable {
    public let applied: Bool
    public let alreadyCompacted: Bool
    public let library: String
    public let journalSchemaBefore: Int
    public let journalSchemaAfter: Int
    public let holdingsCount: Int
    public let checkpointSequence: Int
    public let plan: String?
    public let durability: String

    enum CodingKeys: String, CodingKey {
        case applied, library, plan, durability
        case alreadyCompacted = "already_compacted"
        case journalSchemaBefore = "journal_schema_before"
        case journalSchemaAfter = "journal_schema_after"
        case holdingsCount = "holdings_count"
        case checkpointSequence = "checkpoint_sequence"
    }
}

public struct ReadingListEntry: Codable, Equatable, Sendable {
    public let id: String
    public let title: String
    public let kind: String
    public let provider: String?
    public let url: String?
    public let assetID: String?
    public let addedAt: String

    enum CodingKeys: String, CodingKey {
        case id, title, kind, provider, url
        case assetID = "asset_id"
        case addedAt = "added_at"
    }
}

public struct ReadingListEntryStatus: Codable, Equatable, Identifiable, Sendable {
    public var id: String { entry.id }
    public let entry: ReadingListEntry
    public let actionState: String
    public let availability: String
    public let holdingFormat: String?
    public let holdingStatus: String?

    public var displaySummary: String {
        var parts = [entry.title, "\(actionState) (\(availability))"]
        if let p = entry.provider, !p.isEmpty { parts.append(p) }
        if let u = entry.url, !u.isEmpty { parts.append(u) }
        return parts.joined(separator: "  |  ")
    }

    enum CodingKeys: String, CodingKey {
        case entry, availability
        case actionState = "action_state"
        case holdingFormat = "holding_format"
        case holdingStatus = "holding_status"
    }
}

public struct ReadingListStatusResult: Codable, Equatable, Sendable {
    public let path: String
    public let total: Int
    public let entries: [ReadingListEntryStatus]?
}

public struct ReadingListChangeResult: Codable, Equatable, Sendable {
    public let action: String
    public let path: String
    public let entry: ReadingListEntry
    public let total: Int
}

public struct ReadingListOpenResult: Codable, Equatable, Sendable {
    public let applyRequested: Bool
    public let applied: Bool
    public let entry: ReadingListEntryStatus
    public let target: String?
    public let launched: String?

    enum CodingKeys: String, CodingKey {
        case applied, entry, target, launched
        case applyRequested = "apply_requested"
    }
}

public struct ReadingNoteEntry: Codable, Equatable, Sendable {
    public let kind: String
    public let quote: String?
    public let note: String?
    public let chapter: String?
}

public struct ReadingNoteBatch: Codable, Equatable, Sendable {
    public let batchID: String
    public let sourceFormat: String
    public let workTitle: String
    public let linkConfidence: String
    public let assetID: String?
    public let matchedIdentifier: String?
    public let entries: [ReadingNoteEntry]?

    public var displaySummary: String {
        var s = "\(workTitle) (\(sourceFormat), \(entries?.count ?? 0) notes)  |  \(linkConfidence)"
        if let m = matchedIdentifier, !m.isEmpty { s += " (\(m))" }
        return s
    }

    enum CodingKeys: String, CodingKey {
        case entries
        case batchID = "batch_id"
        case sourceFormat = "source_format"
        case workTitle = "work_title"
        case linkConfidence = "link_confidence"
        case assetID = "asset_id"
        case matchedIdentifier = "matched_identifier"
    }
}

public struct ReadingNoteBatchView: Codable, Equatable, Identifiable, Sendable {
    public var id: String { batch.batchID }
    public let batch: ReadingNoteBatch
    public let holdingPresent: Bool

    public var displaySummary: String {
        batch.displaySummary + (holdingPresent ? "  |  held locally" : "")
    }

    enum CodingKeys: String, CodingKey {
        case batch
        case holdingPresent = "holding_present"
    }
}

public struct NotesImportResult: Codable, Equatable, Sendable {
    public let applied: Bool
    public let alreadyRecorded: Bool?
    public let input: String
    public let output: String
    public let plan: String?
    public let batch: ReadingNoteBatch
    public let totalBatches: Int

    enum CodingKeys: String, CodingKey {
        case applied, input, output, plan, batch
        case alreadyRecorded = "already_recorded"
        case totalBatches = "total_batches"
    }
}

public struct NotesListResult: Codable, Equatable, Sendable {
    public let path: String
    public let totalBatches: Int
    public let batches: [ReadingNoteBatchView]?

    enum CodingKeys: String, CodingKey {
        case path, batches
        case totalBatches = "total_batches"
    }
}

public struct NotesRemoveResult: Codable, Equatable, Sendable {
    public let path: String
    public let removed: ReadingNoteBatch
    public let totalBatches: Int

    enum CodingKeys: String, CodingKey {
        case path, removed
        case totalBatches = "total_batches"
    }
}

public struct DiscoveryRecord: Codable, Equatable, Identifiable, Sendable {
    public let id: String
    public let title: String
    public let authors: [String]?
    public let languages: [String]?
    public let landingPage: String?
    public let accessType: String?
    public let year: Int?

    public var displaySubtitle: String {
        var parts = [authors?.isEmpty == false ? authors!.joined(separator: ", ") : "Unknown author"]
        if let access = accessType, !access.isEmpty {
            parts.append(access)
        }
        if let y = year, y > 0 {
            parts.append("\(y)")
        }
        return parts.joined(separator: "  |  ")
    }

    enum CodingKeys: String, CodingKey {
        case id, title, authors, languages, year
        case landingPage = "landing_page"
        case accessType = "access_type"
    }
}

public struct DiscoveryPage: Codable, Equatable, Sendable {
    public let source: String
    public let query: String
    public let total: Int
    public let results: [DiscoveryRecord]
}

public struct BookmarkEntry: Codable, Equatable, Identifiable, Sendable {
    public var id: String { bookmarkID ?? "\(assetID):\(unit):\(offset)" }
    public let bookmarkID: String?
    public let assetID: String
    public let representation: String
    public let representationID: String?
    public let unit: Int
    public let offset: Int
    public let cursor: String?
    public let note: String?

    public var displaySummary: String {
        var out = "\(assetID)  |  unit \(unit + 1), offset \(offset)"
        if let n = note, !n.isEmpty {
            out += "  |  \(n)"
        }
        return out
    }

    enum CodingKeys: String, CodingKey {
        case representation, unit, offset, cursor, note
        case bookmarkID = "id"
        case assetID = "asset_id"
        case representationID = "representation_id"
    }
}

public struct BookmarkState: Codable, Equatable, Sendable {
    enum CodingKeys: String, CodingKey {
        case library, enabled, bookmarks
        case libraryID = "library_id"
    }

    public let library: String?
    public let libraryID: String?
    public let enabled: Bool
    public let bookmarks: [BookmarkEntry]?
}

public struct BookmarkResumeResult: Codable, Equatable, Sendable {
    public let status: String
    public let detail: String?
    public let bookmark: BookmarkEntry
}

public struct SpeechStatus: Codable, Equatable, Sendable {
    public let available: Bool
    public let engine: String?
    public let detail: String
}

public struct LibraryCheckResult: Codable, Equatable, Sendable {
    public let healthy: Bool
    public let holdings: Int
    public let verified: Int
    public let checked: Int
    public let unverified: Int
    public let cleanups: Int
    public let heldFiles: Int
    public let limitations: [String]?

    enum CodingKeys: String, CodingKey {
        case healthy, holdings, verified, checked, unverified, cleanups, limitations
        case heldFiles = "held_files"
    }
}

public struct RecordedJob: Codable, Equatable, Identifiable, Sendable {
    public let id: String
    public let kind: String
    public let recordedStatus: String
    public let recordedUpdated: String
    public let journalIntegrity: String
    public let relationship: String

    public var displaySummary: String {
        "\(kind) (\(recordedStatus))  |  \(journalIntegrity)  |  \(relationship)"
    }

    enum CodingKeys: String, CodingKey {
        case id, kind, relationship
        case recordedStatus = "recorded_status"
        case recordedUpdated = "recorded_updated"
        case journalIntegrity = "journal_integrity"
    }
}

public struct JobSnapshotResult: Codable, Equatable, Sendable {
    public let status: String
    public let catalogObservation: String
    public let jobs: [RecordedJob]

    enum CodingKeys: String, CodingKey {
        case status, jobs
        case catalogObservation = "catalog_observation"
    }
}

public struct LocateMatch: Codable, Equatable, Identifiable, Sendable {
    public var id: String { "\(unit):\(start):\(end)" }
    public let unit: Int
    public let start: Int
    public let end: Int
    public let pageLabel: String?
    public let member: String?
    public let cursor: String

    public var displaySummary: String {
        if let label = pageLabel, !label.isEmpty {
            return "Page \(label) (offset \(start))"
        }
        return "Unit \(unit + 1) (offset \(start))"
    }

    enum CodingKeys: String, CodingKey {
        case unit, start, end, member, cursor
        case pageLabel = "page_label"
    }
}

public struct LocateResult: Codable, Equatable, Sendable {
    public let status: String
    public let representation: String?
    public let matches: [LocateMatch]?
}

public struct OfferedFile: Codable, Equatable, Identifiable, Sendable {
    public var id: String { name }
    public let name: String
    public let sourceFormat: String?
    public let candidateKind: String?
    public let declaredBytes: Int64?
    public let accessStatus: String?
    public let rightsStatus: String?
    public let drmStatus: String?
    public let downloadURL: String?

    public var canAcquire: Bool {
        guard let url = downloadURL else { return false }
        return !url.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty
    }

    public var displaySummary: String {
        "\(name)  |  \(sourceFormat ?? "unknown")  |  \(accessStatus ?? "unknown")  |  \(canAcquire ? "acquirable" : "metadata only")"
    }

    enum CodingKeys: String, CodingKey {
        case name
        case sourceFormat = "source_format"
        case candidateKind = "candidate_kind"
        case declaredBytes = "declared_bytes"
        case accessStatus = "access_status"
        case rightsStatus = "rights_status"
        case drmStatus = "drm_status"
        case downloadURL = "download_url"
    }
}

public struct DiscoveryEdition: Codable, Equatable, Identifiable, Sendable {
    public let id: String
    public let title: String?
    public let languages: [String]?
    public let publishers: [String]?
    public let dates: [String]?
    public let isbns: [String]?
    public let archiveID: String?
    public let landingPage: String?
    public let findings: [String]?

    public var targetID: String {
        if let aid = archiveID, !aid.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
            return aid
        }
        return id
    }

    public var displaySummary: String {
        var parts = [(title?.isEmpty == false) ? title! : id]
        if let d = dates?.first, !d.isEmpty {
            parts[0] += " (\(d))"
        }
        if let pub = publishers?.first, !pub.isEmpty {
            parts.append(pub)
        }
        parts.append(targetID)
        return parts.joined(separator: "  |  ")
    }

    enum CodingKeys: String, CodingKey {
        case id, title, languages, publishers, dates, isbns, findings
        case archiveID = "archive_id"
        case landingPage = "landing_page"
    }
}

public struct DiscoveryEvaluation: Codable, Equatable, Sendable {
    public let complete: Bool
    public let id: String
    public let source: String
    public let titles: [String]?
    public let creators: [String]?
    public let rightsStatements: [String]?
    public let landingPage: String?
    public let accessStatus: String?
    public let files: [OfferedFile]?
    public let editions: [DiscoveryEdition]?
    public let editionCount: Int?
    public let limitations: [String]?

    enum CodingKeys: String, CodingKey {
        case complete, id, source, titles, creators, files, editions, limitations
        case rightsStatements = "rights_statements"
        case landingPage = "landing_page"
        case accessStatus = "access_status"
        case editionCount = "edition_count"
    }
}

public struct AcquisitionResult: Codable, Equatable, Sendable {
    public let complete: Bool
    public let status: String
    public let output: String?
    public let contentPath: String?
    public let antivirus: String?

    enum CodingKeys: String, CodingKey {
        case complete, status, output, antivirus
        case contentPath = "content_path"
    }
}

public struct NavEntry: Codable, Equatable, Sendable {
    public let label: String
    public let order: Int
    public let level: Int
    public let evidence: String
    public let status: String
    public let unit: Int?
    public let offset: Int?

    public init(
        label: String,
        order: Int,
        level: Int,
        evidence: String,
        status: String,
        unit: Int?,
        offset: Int?
    ) {
        self.label = label
        self.order = order
        self.level = level
        self.evidence = evidence
        self.status = status
        self.unit = unit
        self.offset = offset
    }
}

public struct NavDocument: Codable, Equatable, Sendable {
    public let evidence: String
    public let path: String?
    public let problem: String?
    public let entries: [NavEntry]?

    public init(evidence: String, path: String?, problem: String?, entries: [NavEntry]?) {
        self.evidence = evidence
        self.path = path
        self.problem = problem
        self.entries = entries
    }
}

public struct ContentNavigationResult: Codable, Equatable, Sendable {
    public let status: String
    public let navigation: [NavDocument]?

    public init(status: String, navigation: [NavDocument]?) {
        self.status = status
        self.navigation = navigation
    }
}

public struct NavigationChoice: Equatable, Identifiable, Sendable {
    public let id: Int
    public let unit: Int
    public let offset: Int
    public let displayLabel: String

    public init(id: Int, unit: Int, offset: Int, displayLabel: String) {
        self.id = id
        self.unit = unit
        self.offset = offset
        self.displayLabel = displayLabel
    }

    public static func buildList(
        units: [ContentUnit],
        navigation: ContentNavigationResult?
    ) -> [NavigationChoice] {
        if let docs = navigation?.navigation, !docs.isEmpty {
            var preferred: NavDocument?
            for doc in docs {
                guard let entries = doc.entries, !entries.isEmpty else { continue }
                if doc.evidence.caseInsensitiveCompare("nav-doc") == .orderedSame {
                    preferred = doc
                    break
                }
                if preferred == nil {
                    preferred = doc
                }
            }
            if let entries = preferred?.entries, !entries.isEmpty {
                var list: [NavigationChoice] = []
                list.reserveCapacity(entries.count)
                for entry in entries {
                    guard entry.status.caseInsensitiveCompare("resolved") == .orderedSame,
                          let targetUnit = entry.unit else {
                        continue
                    }
                    let trimmed = entry.label.trimmingCharacters(in: .whitespacesAndNewlines)
                    let label = trimmed.isEmpty ? "Section \(targetUnit + 1)" : trimmed
                    let depth = min(4, max(0, entry.level - 1))
                    let prefix = depth > 0 ? String(repeating: " ", count: depth * 2) : ""
                    list.append(NavigationChoice(
                        id: list.count,
                        unit: targetUnit,
                        offset: max(0, entry.offset ?? 0),
                        displayLabel: prefix + label
                    ))
                }
                if !list.isEmpty {
                    return list
                }
            }
        }

        return units.enumerated().map { idx, u in
            NavigationChoice(id: idx, unit: u.index, offset: 0, displayLabel: u.displayLabel)
        }
    }

    public static func findActiveIndex(
        in choices: [NavigationChoice],
        unit: Int,
        offset: Int
    ) -> Int {
        guard !choices.isEmpty else { return 0 }
        var best = -1
        var bestUnit = Int.min
        var bestOffset = Int.min
        for (i, choice) in choices.enumerated() {
            if choice.unit < unit || (choice.unit == unit && choice.offset <= offset) {
                if best < 0 || choice.unit > bestUnit || (choice.unit == bestUnit && choice.offset >= bestOffset) {
                    best = i
                    bestUnit = choice.unit
                    bestOffset = choice.offset
                }
            }
        }
        if best >= 0 {
            return best
        }
        if let idx = choices.firstIndex(where: { $0.unit == unit }) {
            return idx
        }
        return 0
    }
}
