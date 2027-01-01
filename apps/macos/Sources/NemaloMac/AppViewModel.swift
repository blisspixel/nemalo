import AppKit
import Foundation
import NemaloCore
import SwiftUI

enum SidebarSection: String, CaseIterable, Identifiable {
    case home = "Home"
    case library = "Library"
    case reader = "Reader"
    case discover = "Discover & Intake"
    case lists = "Lists & Notes"
    case health = "Jobs & Health"

    var id: String { rawValue }

    var systemImage: String {
        switch self {
        case .home: return "house"
        case .library: return "books.vertical"
        case .reader: return "book"
        case .discover: return "magnifyingglass"
        case .lists: return "list.bullet.rectangle"
        case .health: return "stethoscope"
        }
    }
}

enum ColumnMeasure: String, CaseIterable, Identifiable {
    case narrow = "Narrow (560)"
    case standard = "Standard (680)"
    case wide = "Wide (820)"

    var id: String { rawValue }

    var index: Int {
        switch self {
        case .narrow: return 0
        case .standard: return 1
        case .wide: return 2
        }
    }

    static func fromIndex(_ idx: Int) -> ColumnMeasure {
        switch idx {
        case 0: return .narrow
        case 2: return .wide
        default: return .standard
        }
    }

    var width: CGFloat {
        switch self {
        case .narrow: return 560
        case .standard: return 680
        case .wide: return 820
        }
    }
}

@MainActor
final class AppViewModel: ObservableObject {
    @Published var selectedSection: SidebarSection = .home
    @Published var statusBanner: String?
    @Published var statusIsError: Bool = false
    @Published var coreStatus: String = "Starting Nemalo core..."

    @Published var themeMode: String = "system"
    @Published var themeSpec: ThemeSpec?

    @Published private(set) var libraryPath: String = ""
    @Published var libraryDraft = "" {
        didSet { if !oldValue.utf8.elementsEqual(libraryDraft.utf8) { openGeneration += 1 } }
    }
    private var openGeneration = 0
    private var libraryGeneration = 0
    private var bookmarkListGeneration = 0
    private var activeLibraryID: String?
    @Published var libraryStateSummary: String = "No library selected yet."
    @Published var doctorSummary: String = "Checking local capabilities..."
    @Published var doctorSignaturesSummary: String = "Checking scanner signatures and installed tools..."
    @Published var doctorCapabilities: [Capability] = []
    @Published var speechBadgeText: String = "Read Aloud: Checking..."
    @Published var networkAllowed: Bool = false

    @Published var bookmarksEnabled: Bool = false
    @Published var bookmarks: [BookmarkEntry] = []

    @Published var libraryQuery: String = ""
    @Published var formatFilter: String = "all"
    @Published var holdings: [ManagedHolding] = []
    @Published var selectedHolding: ManagedHolding?
    @Published var coverImage: NSImage?
    @Published var passageHits: [PassageHit] = []
    @Published var passageHeader: String = ""

    @Published var readerState = ReaderSessionState()
    @Published var navChoices: [NavigationChoice] = []
    @Published var selectedNavIndex: Int = 0
    @Published var fontSize: CGFloat = 20
    @Published var columnMeasure: ColumnMeasure = .standard
    @Published var focusMode: Bool = false
    @Published var activeSpokenWord: String = ""
    private var supportsBoundBookmarks = false
    private var bookmarkPermit: BookmarkPermit?
    private var notePermit: BookmarkPermit?
    private var draftRevision = 0
    @Published private var drafts: [BookmarkScope: String] = [:]
    @Published private var boundBookmark: BoundBookmark?
    @Published var previousBookmarkNotice: String?
    @Published private(set) var bookmarkNotice = "Open a book to save bookmarks."

    private var readerScope: BookmarkScope? {
        guard let id = activeLibraryID, let chunk = readerState.chunk else { return nil }
        return BookmarkScope(path: libraryPath, libraryID: id, assetID: chunk.assetID)
    }

    var bookmarkNoteDraft: String {
        get { readerScope.flatMap { drafts[$0] } ?? "" }
        set {
            guard let scope = readerScope else { return }
            notePermit?.revoke()
            draftRevision += 1
            drafts[scope] = newValue.isEmpty ? nil : newValue
        }
    }

    var canSaveBookmark: Bool {
        boundBookmark?.ready == true && boundBookmark?.scope == readerScope &&
            readerState.chunk?.representationID?.isEmpty == false
    }
    @Published var scrollTrigger: Int = 0

    @Published var showFindBar: Bool = false
    @Published var findQuery: String = ""
    @Published var locateMatches: [LocateMatch] = []
    @Published var locateIndex: Int = -1
    @Published var findStatusText: String = ""

    @Published var importSourcePath: String = ""
    @Published var importPreviewText: String = ""
    @Published var pendingImportPlan: String?
    @Published var pendingImportSource: String?

    @Published var discoverSource: String = "openlibrary"
    @Published var discoverQuery: String = ""
    @Published var discoverResults: [DiscoveryRecord] = []
    @Published var evaluateID: String = ""
    @Published var evaluationSummary: String = ""
    @Published var currentEvaluation: DiscoveryEvaluation?
    @Published var editions: [DiscoveryEdition] = []
    @Published var offeredFiles: [OfferedFile] = []
    @Published var selectedOfferedFile: OfferedFile?
    @Published var acquireOutputDir: String = ""

    @Published var libraryCheckOutput: String = "Run an integrity check to verify recorded holdings and cleanups."
    @Published var jobs: [RecordedJob] = []
    @Published var journals: [JournalUsage] = []
    @Published var compactPreviewText: String = "Compaction deduplicates holdings and upgrades journals to schema v2 (64 MiB ops / 128 MiB holdings)."
    @Published var pendingCompactPlan: String?

    @Published var includePackageCitations: Bool = false
    @Published var citationFormat: String = "csl"
    @Published var citationPackageSummary: String = ""

    @Published var evidenceToken: String = ""
    @Published var evidenceCheckOutput: String = ""

    @Published var readingListPath: String = ""
    @Published var readingListTitle: String = ""
    @Published var readingListProvider: String = "libby"
    @Published var readingListURL: String = ""
    @Published var readingListEntries: [ReadingListEntryStatus] = []
    @Published var readingListOpenTarget: String = ""
    @Published var pendingOpenEntryID: String?

    @Published var notesStorePath: String = ""
    @Published var notesInputPath: String = ""
    @Published var notesPreviewText: String = ""
    @Published var pendingNotesImportPlan: String?
    @Published var pendingNotesImportInput: String?
    @Published var notesBatches: [ReadingNoteBatchView] = []

    private var rpc: RpcClient?
    private var coreBinaryPath: String?
    private let speechEngine = MacSpeechEngine()
    private var pacingTask: Task<Void, Never>?
    private var speechTask: Task<Void, Never>?
    private var speechRunID: Int = 0
    private var coreGeneration: Int = 0
    private var loadGeneration: Int = 0
    private var coverGeneration: Int = 0
    private var playbackGeneration: Int = 0
    private var isAutoContinuing: Bool = false
    private var pendingOpenPath: String?
    private var readingListPreviewGen: Int = 0
    private var tocAssetID: String?
    private var tocNavigation: ContentNavigationResult?

    init() {
        let prefs = DesktopPreferences.load()
        themeMode = prefs.themeMode
        fontSize = CGFloat(prefs.fontSize)
        columnMeasure = ColumnMeasure.fromIndex(prefs.measureIndex)
        readerState.adjustRate(by: prefs.rateWpm - ReaderSessionState.defaultRate)
        if let lib = prefs.lastLibraryPath {
            libraryPath = lib
            libraryDraft = lib
        }
        let appSupport = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first
            ?? FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent(".local/share")
        let baseDir = appSupport.appendingPathComponent("nemalo")
        readingListPath = baseDir.appendingPathComponent("reading-list.json").path
        notesStorePath = baseDir.appendingPathComponent("reading-notes.json").path

        speechEngine.onWordBoundary = { [weak self] range, sanitizedText in
            Task { @MainActor in
                guard let self, self.readerState.mode == .readAloud, self.readerState.isPlaying else { return }
                let ns = sanitizedText as NSString
                if range.location != NSNotFound && range.location >= 0 && range.length >= 0 && range.location + range.length <= ns.length {
                    self.activeSpokenWord = ns.substring(with: range)
                }
            }
        }
        Task {
            await startCore(allowNetwork: false)
        }
    }

    func savePreferences() {
        DesktopPreferences(
            themeMode: themeMode,
            fontSize: Double(fontSize),
            measureIndex: columnMeasure.index,
            rateWpm: readerState.rateWpm,
            lastLibraryPath: libraryPath.isEmpty ? nil : libraryPath
        ).save()
    }

    func activePalette(colorScheme: ColorScheme) -> ThemePalette {
        ThemePaletteResolver.resolve(spec: themeSpec, mode: themeMode, osPrefersDark: colorScheme == .dark)
    }

    var preferredColorScheme: ColorScheme? {
        switch ThemePaletteResolver.normalizeMode(themeMode) {
        case "light": return .light
        case "dark": return .dark
        default: return nil
        }
    }

    func cycleTheme() {
        themeMode = ThemePaletteResolver.nextMode(themeMode)
        savePreferences()
    }

    func toggleFocusMode() {
        focusMode.toggle()
    }

    func toggleFindBar() {
        if selectedSection == .reader {
            showFindBar.toggle()
        }
    }

    func startCore(allowNetwork: Bool) async {
        coreGeneration += 1
        openGeneration += 1
        libraryGeneration += 1
        supportsBoundBookmarks = false
        retireBookmark("Core changed. Review bookmarks and reopen the book before saving.")
        loadGeneration += 1
        coverGeneration += 1
        let expectedCoreGen = coreGeneration
        stopPlayback()
        tocAssetID = nil
        tocNavigation = nil
        if let existing = rpc {
            rpc = nil
            await Task.detached { existing.close() }.value
        }
        guard coreGeneration == expectedCoreGen else { return }

        if coreBinaryPath == nil {
            coreBinaryPath = CoreLocator.resolveBinary()
        }
        guard let binPath = coreBinaryPath else {
            networkAllowed = false
            coreStatus = "nemalo binary not found (set NEMALO_CORE_BIN or place on PATH)"
            showBanner("Nemalo core binary not found. Place nemalo on PATH or set NEMALO_CORE_BIN.", isError: true)
            return
        }

        let lib = libraryPath.isEmpty ? nil : libraryPath
        let mode = themeMode
        var startedClient: RpcClient?
        do {
            let client = try await Task.detached {
                try RpcClient.start(binaryPath: binPath, libraryPath: lib, allowNetwork: allowNetwork, theme: mode)
            }.value
            guard coreGeneration == expectedCoreGen else {
                await Task.detached { client.close() }.value
                return
            }
            startedClient = client
            rpc = client

            let hello: HelloResult = try await callRpc("system.hello")
            guard coreGeneration == expectedCoreGen else { return }
            supportsBoundBookmarks = BoundBookmark.supported(by: hello.methods)
            coreStatus = "Core \(hello.release.version) (\(hello.protocolName))"
            networkAllowed = allowNetwork

            if let themeRes: ThemeResult = try? await callRpc("theme.spec") {
                guard coreGeneration == expectedCoreGen else { return }
                themeSpec = themeRes.spec
                if themeMode == "system" && !themeRes.configuredMode.isEmpty {
                    themeMode = ThemePaletteResolver.normalizeMode(themeRes.configuredMode)
                }
            }

            if libraryPath.isEmpty, let configured = hello.configuredLibrary, !configured.isEmpty {
                libraryPath = configured
                if libraryDraft.isEmpty { libraryDraft = configured }
            }

            await refreshDoctor()
            guard coreGeneration == expectedCoreGen else { return }
            if !libraryPath.isEmpty {
                await refreshLibraryOverview()
            }
        } catch {
            if let dead = startedClient, rpc === dead {
                rpc = nil
                await Task.detached { dead.close() }.value
            }
            if coreGeneration == expectedCoreGen {
                networkAllowed = false
                coreStatus = "Core failed to start"
                showBanner("Unable to start Nemalo core: \(error.localizedDescription)", isError: true)
            }
        }
    }

    func shutdown() {
        coreGeneration += 1
        loadGeneration += 1
        libraryGeneration += 1
        openGeneration += 1
        retireBookmark("")
        stopPlayback()
        savePreferences()
        rpc?.close()
        rpc = nil
    }

    func refreshDoctor(showNotice: Bool = false) async {
        do {
            let doc: DoctorReport = try await callRpc("doctor.report")
            let caps = doc.capabilities.filter(\.available).map(\.name).joined(separator: ", ")
            doctorSummary =
                "Platform: \(doc.platform)  |  Security: \(doc.securityStatus)\n" +
                "Scanner guidance: \(doc.scannerRecommendation)\n" +
                "Available capabilities: \(caps)"
            let sigText: String
            if let sig = doc.signatures {
                sigText = sig.displaySummary
            } else if let setup = doc.scannerSetup, !setup.isEmpty {
                sigText = "Scanner setup: \(setup)"
            } else {
                sigText = "Security status: \(doc.securityStatus)"
            }
            doctorSignaturesSummary = "\(doc.platform)  |  Go \(doc.go)\n\(sigText)"
            doctorCapabilities = doc.capabilities
            speechBadgeText = speechEngine.isAvailable
                ? "Read Aloud: Offline (\(speechEngine.activeVoiceName))"
                : "Read Aloud: No macOS speech voice installed"
            if showNotice {
                showBanner("Refreshed tool and security diagnostics.", isError: false)
            }
        } catch {
            doctorSummary = "Unable to inspect environment: \(error.localizedDescription)"
            if showNotice {
                showBanner(error.localizedDescription, isError: true)
            }
        }
    }

    private func resetLibraryScopedState() {
        libraryGeneration += 1
        retireBookmark("Open a book to save bookmarks.")
        loadGeneration += 1
        coverGeneration += 1
        stopPlayback()
        readerState.clear()
        tocAssetID = nil
        tocNavigation = nil
        navChoices = []
        selectedNavIndex = -1
        locateMatches = []
        locateIndex = -1
        findStatusText = ""
        holdings = []
        selectedHolding = nil
        passageHits = []
        passageHeader = ""
        coverImage = nil
        citationPackageSummary = ""
        bookmarksEnabled = false
        bookmarks = []
        journals = []
        jobs = []
        libraryCheckOutput = ""
        evidenceCheckOutput = ""
        pendingCompactPlan = nil
        pendingImportPlan = nil
        pendingImportSource = nil
        pendingOpenEntryID = nil
        readingListOpenTarget = ""
        pendingNotesImportPlan = nil
        pendingNotesImportInput = nil
    }

    func pickLibraryFolder() {
        let panel = NSOpenPanel()
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.canCreateDirectories = true
        panel.allowsMultipleSelection = false
        if panel.runModal() == .OK, let url = panel.url {
            libraryDraft = url.path
            openOrInitLibrary(initialize: false)
        }
    }

    // Editing a new path must not redirect any operation on the active library.
    func openOrInitLibrary(initialize: Bool = true) {
        let path = libraryDraft
        guard path.hasPrefix("/") else {
            showBanner("Choose an absolute library directory first.", isError: true)
            return
        }
        openGeneration += 1
        let generation = openGeneration
        Task {
            do {
                var state: LibraryState = try await callRpc("library.status", params: ["library": path])
                guard generation == openGeneration, !Task.isCancelled else { return }
                if initialize && state.status != "initialized" && state.root.utf8.elementsEqual(path.utf8) {
                    state = try await callRpc("library.init", params: ["library": path])
                }
                guard generation == openGeneration, !Task.isCancelled else { return }
                guard state.status == "initialized", state.root.utf8.elementsEqual(path.utf8),
                      let id = state.libraryID, !id.isEmpty else {
                    showBanner("Check the directory or use Open / Initialize. Active library unchanged.", isError: true)
                    return
                }
                resetLibraryScopedState()
                libraryPath = path
                activeLibraryID = id
                savePreferences()
                showBanner("Library ready.", isError: false)
                await refreshLibraryOverview()
            } catch {
                guard generation == openGeneration else { return }
                showBanner("Could not switch libraries. Active library unchanged.", isError: true)
            }
        }
    }

    func refreshLibraryOverview() async {
        guard !libraryPath.isEmpty else { return }
        let generation = libraryGeneration
        do {
            let state: LibraryState = try await callRpc("library.status", params: ["library": libraryPath])
            guard generation == libraryGeneration else { return }
            guard state.root.utf8.elementsEqual(libraryPath.utf8),
                  activeLibraryID == nil || activeLibraryID == state.libraryID else {
                retireBookmark("Library changed. Reopen the library before saving.")
                libraryStateSummary = "Library identity changed. Reopen the library."
                return
            }
            if state.status == "initialized" { activeLibraryID = state.libraryID }
            journals = state.journals ?? []
            var jSummary = ""
            if !journals.isEmpty {
                let maxPct = journals.map(\.percent).max() ?? 0
                let warn = journals.contains { $0.warning == true }
                jSummary = warn ? "  |  Journals: max \(maxPct)% (WARNING >= 90%)" : "  |  Journals: max \(maxPct)%"
            }
            libraryStateSummary =
                "Status: \(state.status)  |  Library ID: \(state.libraryID ?? "none")  |  Journal records: \(state.journalRecords)\(jSummary)"
            if state.status == "initialized" {
                savePreferences()
                await loadHoldings()
                guard generation == libraryGeneration else { return }
                await refreshBookmarks()
            } else {
                holdings = []
                selectedHolding = nil
                coverImage = nil
                citationPackageSummary = ""
                bookmarksEnabled = false
                bookmarks = []
            }
        } catch {
            guard generation == libraryGeneration else { return }
            holdings = []
            selectedHolding = nil
            coverImage = nil
            citationPackageSummary = ""
            bookmarksEnabled = false
            bookmarks = []
            libraryStateSummary = "Unable to inspect library: \(error.localizedDescription)"
        }
    }

    func refreshBookmarks() async {
        guard !libraryPath.isEmpty else { return }
        let generation = libraryGeneration
        bookmarkListGeneration += 1
        let request = bookmarkListGeneration
        do {
            let state: BookmarkState = try await callRpc("bookmarks.list", params: ["library": libraryPath])
            guard generation == libraryGeneration, request == bookmarkListGeneration,
                  state.library?.utf8.elementsEqual(libraryPath.utf8) == true,
                  state.libraryID == activeLibraryID else { return }
            bookmarksEnabled = state.enabled
            bookmarks = state.bookmarks ?? []
        } catch {
            // Leave prior state intact.
        }
    }

    func enableBookmarks() async {
        guard !libraryPath.isEmpty else { return }
        do {
            let _: BookmarkState = try await callRpc("bookmarks.enable", params: ["library": libraryPath])
            await refreshBookmarks()
            showBanner("Explicit bookmarks enabled for this library.", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func deleteBookmark(assetID: String) async {
        guard !libraryPath.isEmpty else { return }
        do {
            let _: BookmarkState = try await callRpc("bookmarks.delete", params: [
                "library": libraryPath,
                "asset_id": assetID,
            ])
            await refreshBookmarks()
            showBanner("Deleted explicit bookmark.", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func resumeBookmark(assetID: String) {
        let generation = libraryGeneration
        let load = loadGeneration
        Task { await resumeBookmark(assetID: assetID, generation: generation, load: load) }
    }

    private func resumeBookmark(assetID: String, generation: Int, load: Int) async {
        guard !libraryPath.isEmpty, generation == libraryGeneration, load == loadGeneration else { return }
        do {
            let resumed: BookmarkResumeResult = try await callRpc("bookmarks.resume", params: [
                "library": libraryPath,
                "asset_id": assetID,
            ])
            guard generation == libraryGeneration, load == loadGeneration, !Task.isCancelled else { return }
            guard resumed.status.lowercased() == "restored" else {
                showBanner(resumed.detail ?? "Bookmark could not be restored (\(resumed.status)).", isError: true)
                return
            }
            let bm = resumed.bookmark
            guard bm.assetID == assetID else { throw RpcClientError.malformedResponse("Unexpected bookmark identity.") }
            let isNonTextEpub = bm.representation.lowercased().hasPrefix("epub-") &&
                bm.representation.lowercased() != "epub-text/2"
            await openInReader(
                assetID: bm.assetID,
                unit: bm.unit,
                offset: bm.offset,
                cursor: isNonTextEpub ? nil : bm.cursor,
                representation: isNonTextEpub ? "epub-text/2" : bm.representation,
                newSession: true
            )
        } catch {
            guard generation == libraryGeneration, load == loadGeneration else { return }
            showBanner("Cannot resume bookmark: \(error.localizedDescription)", isError: true)
        }
    }

    private func readerNavigationRepresentation(_ rep: String?) -> String {
        guard let rep, !rep.isEmpty else { return "epub-text/2" }
        return rep.lowercased().hasPrefix("epub-") ? "epub-text/2" : rep
    }

    func loadHoldings() async {
        guard !libraryPath.isEmpty else { return }
        passageHits = []
        passageHeader = ""
        let generation = libraryGeneration
        do {
            let page: ManagedPage = try await callRpc("library.holdings", params: [
                "library": libraryPath,
                "query": libraryQuery.trimmingCharacters(in: .whitespacesAndNewlines),
                "format": formatFilter,
                "limit": 100,
            ])
            guard generation == libraryGeneration else { return }
            holdings = page.holdings
        } catch {
            guard generation == libraryGeneration else { return }
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func searchPassages() async {
        guard !libraryPath.isEmpty else { return }
        let q = libraryQuery.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !q.isEmpty else {
            showBanner("Enter search words to search passages offline.", isError: false)
            return
        }
        let generation = libraryGeneration
        do {
            let res: PassageResult = try await callRpc("content.search", params: [
                "library": libraryPath,
                "query": q,
                "limit": 25,
            ])
            guard generation == libraryGeneration else { return }
            passageHeader = "Passage Matches (\(res.hits.count), \(res.status))"
            passageHits = res.hits
        } catch {
            guard generation == libraryGeneration else { return }
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func selectHolding(_ holding: ManagedHolding?) {
        coverGeneration += 1
        let expectedGen = coverGeneration
        selectedHolding = holding
        coverImage = nil
        citationPackageSummary = ""
        guard let holding, !libraryPath.isEmpty, holding.format.lowercased() == "epub" else { return }
        let lib = libraryPath
        Task {
            do {
                let cov: CoverResult = try await callRpc("content.cover", params: [
                    "catalog": lib,
                    "asset_id": holding.id,
                ])
                if let b64 = cov.dataBase64, let data = Data(base64Encoded: b64), let img = NSImage(data: data) {
                    if self.coverGeneration == expectedGen && self.selectedHolding?.id == holding.id {
                        self.coverImage = img
                    }
                }
            } catch {
                // Missing covers are silently omitted.
            }
        }
    }

    func openSelection(assetID: String, unit: Int = 0, offset: Int = 0, cursor: String? = nil) {
        let generation = libraryGeneration
        Task {
            guard generation == libraryGeneration else { return }
            await openInReader(assetID: assetID, unit: unit, offset: offset, cursor: cursor, newSession: true)
        }
    }

    private func releaseTarget(_ target: String, client: RpcClient?) {
        guard !target.isEmpty, let client else { return }
        Task.detached {
            _ = try? client.callRaw("bookmarks.bound.release", params: ["target": target])
        }
    }

    private func retireBookmark(_ message: String) {
        bookmarkPermit?.revoke()
        notePermit?.revoke()
        bookmarkPermit = nil
        notePermit = nil
        if let session = boundBookmark { releaseTarget(session.target, client: rpc) }
        boundBookmark = nil
        bookmarkNotice = message
    }

    private func prepareBookmark(assetID: String, generation: Int) async throws -> BoundBookmark? {
        retireBookmark("Opening reader...")
        guard supportsBoundBookmarks else {
            bookmarkNotice = "Saving unavailable. Update the core for bound bookmarks."
            return nil
        }
        guard let id = activeLibraryID, !id.isEmpty, let client = rpc else {
            throw RpcClientError.closed
        }
        let scope = BookmarkScope(path: libraryPath, libraryID: id, assetID: assetID)
        let permit = BookmarkPermit()
        bookmarkPermit = permit
        // A never-enabled journal returns an RPC error. Verify the library
        // independently even when there is no bookmark list to inspect.
        let state: BookmarkState?
        do {
            state = try await callRpc("bookmarks.list", params: ["library": scope.path], permit: permit)
        } catch is RpcError {
            state = nil
        }
        guard generation == loadGeneration, permit.isActive, !Task.isCancelled else { throw CancellationError() }
        if let state, !scope.matches(path: state.library, id: state.libraryID) {
            throw RpcClientError.malformedResponse("Bookmark library changed.")
        }
        let status: LibraryState = try await callRpc("library.status", params: ["library": scope.path], permit: permit)
        guard generation == loadGeneration, permit.isActive, !Task.isCancelled else { throw CancellationError() }
        guard status.status == "initialized", scope.matches(path: status.root, id: status.libraryID) else {
            throw RpcClientError.malformedResponse("Reader library changed.")
        }
        guard let state, let prior = scope.priorNote(in: state) else {
            retireBookmark("Check the library and enable bookmarks on Home, then reopen the book.")
            return nil
        }
        let binding: BookmarkBinding = try await callRpc("bookmarks.bound.bind", params: [
            "library": scope.path, "library_id": id,
        ], permit: permit)
        guard generation == loadGeneration, permit.isActive, !Task.isCancelled else {
            releaseTarget(binding.target, client: client)
            throw CancellationError()
        }
        guard !binding.target.isEmpty else { throw RpcClientError.closed }
        return BoundBookmark(scope: scope, permit: permit, target: binding.target, prior: prior)
    }

    @discardableResult
    private func openInReader(
        assetID: String,
        unit: Int = 0,
        offset: Int = 0,
        cursor: String? = nil,
        resumePlaybackAfter: Bool = false,
        representation: String? = nil,
        newSession: Bool = false
    ) async -> Bool {
        guard !libraryPath.isEmpty else { return false }
        loadGeneration += 1
        let expectedGen = loadGeneration
        let expectedPlaybackGen = playbackGeneration
        if !resumePlaybackAfter {
            stopPlayback()
        }
        var params: [String: Any] = [
            "catalog": libraryPath,
            "asset_id": assetID,
            "unit": unit,
            "offset": offset,
            "rate": readerState.rateWpm,
        ]
        if let representation, !representation.isEmpty {
            params["representation"] = representation
        }
        if let cursor, !cursor.isEmpty {
            params["cursor"] = cursor
        }
        let client = rpc
        let prepared: BoundBookmark?
        do {
            if newSession {
                prepared = try await prepareBookmark(assetID: assetID, generation: expectedGen)
            } else {
                prepared = nil
            }
        } catch {
            guard expectedGen == loadGeneration, !Task.isCancelled else { return false }
            let message = "Cannot verify this library. Reopen it on Home before reading."
            retireBookmark(message)
            showBanner(message, isError: true)
            return false
        }
        var installed = false
        defer {
            if let prepared, !installed {
                prepared.permit.revoke()
                releaseTarget(prepared.target, client: client)
                if expectedGen == loadGeneration {
                    bookmarkNotice = "Reopen the book before saving."
                }
            }
        }
        guard loadGeneration == expectedGen, !Task.isCancelled else { return false }
        do {
            let chunk: ReaderLoadResult = try await callRpc("reader.load", params: params, permit: prepared?.permit)
            guard chunk.assetID == assetID else { throw RpcClientError.malformedResponse("Unexpected book identity.") }
            if loadGeneration != expectedGen || Task.isCancelled {
                return false
            }
            if resumePlaybackAfter && (selectedSection != .reader || playbackGeneration != expectedPlaybackGen) {
                return false
            }
            let previousAssetID = readerState.chunk?.assetID
            readerState.load(chunk)
            if let prepared, prepared.permit.isActive {
                boundBookmark = prepared
                bookmarkNotice = ""
                installed = true
            }
            if chunk.representationID?.isEmpty != false {
                retireBookmark("This reading view has no verified representation for saving.")
            }
            if previousAssetID != chunk.assetID {
                locateMatches = []
                locateIndex = -1
                findStatusText = ""
            }
            if chunk.unit == unit && offset > 0 {
                readerState.jumpToOffset(unit: unit, offset: offset)
                scrollTrigger += 1
            }

            if chunk.representation.lowercased().hasPrefix("epub-") {
                if tocAssetID != chunk.assetID {
                    let nav: ContentNavigationResult? = try? await callRpc("content.navigation", params: [
                        "catalog": libraryPath,
                        "asset_id": chunk.assetID,
                    ])
                    if loadGeneration != expectedGen || Task.isCancelled {
                        return false
                    }
                    if resumePlaybackAfter && (selectedSection != .reader || playbackGeneration != expectedPlaybackGen) {
                        return false
                    }
                    tocAssetID = chunk.assetID
                    tocNavigation = nav
                }
            } else {
                tocAssetID = nil
                tocNavigation = nil
            }
            navChoices = NavigationChoice.buildList(units: chunk.units, navigation: tocNavigation)
            let activeOffset = (chunk.unit == unit && offset > 0) ? offset : chunk.offset
            selectedNavIndex = NavigationChoice.findActiveIndex(in: navChoices, unit: chunk.unit, offset: activeOffset)

            if !resumePlaybackAfter {
                selectedSection = .reader
            }
            if resumePlaybackAfter {
                guard playbackGeneration == expectedPlaybackGen else {
                    return false
                }
                readerState.togglePlay()
            }
            return true
        } catch {
            if loadGeneration == expectedGen {
                stopPlayback()
                showBanner("Cannot open in reader: \(error.localizedDescription)", isError: true)
            }
            return false
        }
    }

    func selectNavChoice(at index: Int) async {
        guard let chunk = readerState.chunk, index >= 0, index < navChoices.count else { return }
        let target = navChoices[index]
        await openInReader(assetID: chunk.assetID, unit: target.unit, offset: target.offset, representation: readerNavigationRepresentation(chunk.representation))
    }

    func previousChapter() async {
        guard let chunk = readerState.chunk, selectedNavIndex > 0, selectedNavIndex < navChoices.count else { return }
        let target = navChoices[selectedNavIndex - 1]
        await openInReader(assetID: chunk.assetID, unit: target.unit, offset: target.offset, representation: readerNavigationRepresentation(chunk.representation))
    }

    func nextChapter() async {
        guard let chunk = readerState.chunk, selectedNavIndex >= 0, selectedNavIndex + 1 < navChoices.count else { return }
        let target = navChoices[selectedNavIndex + 1]
        await openInReader(assetID: chunk.assetID, unit: target.unit, offset: target.offset, representation: readerNavigationRepresentation(chunk.representation))
    }

    var canGoPreviousChapter: Bool {
        readerState.chunk != nil && selectedNavIndex > 0 && selectedNavIndex < navChoices.count
    }

    var canGoNextChapter: Bool {
        readerState.chunk != nil && selectedNavIndex >= 0 && selectedNavIndex + 1 < navChoices.count
    }

    func loadNextChunk() async {
        guard let chunk = readerState.chunk, let cont = chunk.continuation, !cont.isEmpty else { return }
        await openInReader(assetID: chunk.assetID, unit: chunk.unit, offset: chunk.endOffset, cursor: cont)
    }

    func findInBook() async {
        guard let chunk = readerState.chunk, !libraryPath.isEmpty, !findQuery.isEmpty else { return }
        let generation = loadGeneration
        do {
            let res: LocateResult = try await callRpc("content.locate", params: [
                "catalog": libraryPath,
                "asset_id": chunk.assetID,
                "representation": readerNavigationRepresentation(chunk.representation),
                "text": findQuery,
            ])
            guard generation == loadGeneration else { return }
            locateMatches = res.matches ?? []
            locateIndex = locateMatches.isEmpty ? -1 : 0
            if locateIndex >= 0 {
                await jumpToLocateMatch(locateIndex)
            } else {
                findStatusText = "No exact matches"
            }
        } catch {
            guard generation == loadGeneration else { return }
            locateMatches = []
            locateIndex = -1
            findStatusText = error.localizedDescription
        }
    }

    func previousMatch() async {
        guard !locateMatches.isEmpty else { return }
        locateIndex = (locateIndex - 1 + locateMatches.count) % locateMatches.count
        await jumpToLocateMatch(locateIndex)
    }

    func nextMatch() async {
        guard !locateMatches.isEmpty else { return }
        locateIndex = (locateIndex + 1) % locateMatches.count
        await jumpToLocateMatch(locateIndex)
    }

    private func jumpToLocateMatch(_ idx: Int) async {
        guard let chunk = readerState.chunk, idx >= 0, idx < locateMatches.count else { return }
        let m = locateMatches[idx]
        findStatusText = "Match \(idx + 1)/\(locateMatches.count) (\(m.displaySummary))"
        await openInReader(assetID: chunk.assetID, unit: m.unit, offset: m.start, cursor: m.cursor)
    }

    func openExternalCopy() async {
        guard let holding = selectedHolding, !libraryPath.isEmpty else { return }
        do {
            let res: ExportResult = try await callRpc("library.open", params: [
                "library": libraryPath,
                "asset_id": holding.id,
            ])
            showBanner("Opened verified read-only handoff copy: \(res.path)", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func exportVerifiedCopy() async {
        guard let holding = selectedHolding, !libraryPath.isEmpty else { return }
        let panel = NSOpenPanel()
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.canCreateDirectories = true
        panel.allowsMultipleSelection = false
        guard panel.runModal() == .OK, let dirURL = panel.url else { return }
        do {
            let res: ExportResult = try await callRpc("library.export", params: [
                "library": libraryPath,
                "asset_id": holding.id,
                "directory": dirURL.path,
            ])
            let digest: String
            if let sha = res.sha256, sha.count >= 12 {
                digest = String(sha.prefix(12))
            } else {
                digest = res.sha256 ?? "verified"
            }
            showBanner("Exported verified copy (\(res.bytes) bytes, sha256 \(digest)...): \(res.path)", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func copyCitation(assetID explicitAssetID: String? = nil) async {
        guard let assetID = explicitAssetID ?? readerState.chunk?.assetID ?? selectedHolding?.id, !libraryPath.isEmpty else { return }
        do {
            let exported: CitationExportResult = try await callRpc("library.citation_export", params: [
                "library": libraryPath,
                "asset_id": assetID,
                "include_package": includePackageCitations,
                "format": citationFormat,
            ])
            let pb = NSPasteboard.general
            pb.clearContents()
            pb.setString(exported.text, forType: .string)

            var summaryParts: [String] = []
            if let pkg = exported.result.packageStatus, !pkg.isEmpty {
                summaryParts.append("Package status: \(pkg)")
            }
            if let a11y = exported.result.accessibility {
                var items: [String] = []
                if let c = a11y.conformsTo, !c.isEmpty { items.append("conforms_to: \(c.joined(separator: ", "))") }
                if let m = a11y.accessModes, !m.isEmpty { items.append("modes: \(m.joined(separator: ", "))") }
                if let f = a11y.features, !f.isEmpty { items.append("features: \(f.joined(separator: ", "))") }
                if !items.isEmpty { summaryParts.append("Accessibility declarations: \(items.joined(separator: "  |  "))") }
            }
            citationPackageSummary = summaryParts.joined(separator: "\n")
            showBanner("Copied \(exported.format.uppercased()) citation to clipboard.", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    private func reconcileBookmark(_ outcome: String) async {
        retireBookmark(outcome + " Reload the original library on Home and review before saving again.")
        bookmarks = []
        await refreshBookmarks()
    }

    private func previousOutcome(_ confirmed: Bool) -> String {
        confirmed
            ? "Previous book: location saved. Reload the original library and review the note."
            : "Previous book: save unconfirmed. Reload the original library and review bookmarks."
    }

    // Both the toolbar and menu capture coordinates and text before scheduling.
    func saveBookmark() {
        guard let scope = readerScope, let chunk = readerState.chunk, let repID = chunk.representationID,
              let client = rpc else { return }
        let token = readerState.currentToken
        let draft = bookmarkNoteDraft
        let revision = draftRevision
        guard let request = boundBookmark?.begin(scope: scope, representation: chunk.representation,
                                                representationID: repID, unit: token?.unit ?? chunk.unit,
                                                offset: token?.offset ?? chunk.offset, draft: draft,
                                                revision: revision) else { return }
        let noteGate = BookmarkPermit()
        notePermit = noteGate
        bookmarkNotice = "Saving bookmark..."
        Task {
            guard request.permit.isActive else { return }
            var confirmed = false
            do {
                try Task.checkCancellation()
                let saved: BookmarkReply = try await callRpc("bookmarks.bound.save", params: request.params, permit: request.permit)
                confirmed = !saved.bookmarkID.isEmpty
                guard request.permit.isActive else {
                    previousBookmarkNotice = previousOutcome(confirmed)
                    if let target = saved.target { releaseTarget(target, client: client) }
                    return
                }
                guard confirmed, !Task.isCancelled else { throw CancellationError() }
                guard let step = boundBookmark?.saved(saved, for: request) else { return }
                switch step {
                case .stale:
                    return
                case .partial:
                    await reconcileBookmark("Location saved. Note unchanged.")
                    return
                case .saved:
                    break
                case .note(let receipt):
                    guard noteGate.isActive, revision == draftRevision else {
                        await reconcileBookmark("Location saved. Draft changed.")
                        return
                    }
                    let noted: BookmarkReply = try await callRpc("bookmarks.bound.note", params: [
                        "receipt": receipt, "text": request.note,
                    ], permit: noteGate)
                    guard request.permit.isActive else {
                        previousBookmarkNotice = noted.bookmarkID == saved.bookmarkID
                            ? "Previous book: location and note saved in the original library."
                            : previousOutcome(true)
                        return
                    }
                    guard !Task.isCancelled, boundBookmark?.noted(noted, for: request) == true else { throw CancellationError() }
                    if draftRevision == request.draftRevision { bookmarkNoteDraft = "" }
                }
                bookmarkNotice = ""
                showBanner(request.note.isEmpty ? "Bookmark saved." : "Bookmark and note saved.", isError: false)
                await refreshBookmarks()
            } catch {
                guard request.permit.isActive else {
                    previousBookmarkNotice = previousOutcome(confirmed)
                    return
                }
                let outcome = confirmed ? "Location saved. Note unconfirmed." : "Bookmark unconfirmed."
                await reconcileBookmark(outcome)
            }
        }
    }

    func setReaderMode(_ mode: ReaderMode) {
        stopPlayback()
        readerState.setMode(mode)
    }

    func togglePlayPause() {
        guard selectedSection == .reader else {
            return
        }
        if readerState.mode == .pages {
            showBanner("Switch to Guided Highlight, Speed RSVP, or Read Aloud to start paced playback.", isError: false)
            return
        }
        if readerState.isPlaying || isAutoContinuing {
            stopPlayback()
            return
        }
        playbackGeneration += 1
        isAutoContinuing = false
        readerState.togglePlay()
        guard readerState.isPlaying else { return }
        if readerState.mode == .readAloud {
            startReadAloudLoop()
        } else {
            startPacingLoop()
        }
    }

    func stopPlayback() {
        playbackGeneration += 1
        isAutoContinuing = false
        pacingTask?.cancel()
        pacingTask = nil
        speechTask?.cancel()
        speechTask = nil
        speechEngine.stop()
        activeSpokenWord = ""
        readerState.pause()
    }

    func previousSentence() {
        stopPlayback()
        readerState.previousSentence()
    }

    func nextSentence() {
        stopPlayback()
        readerState.nextSentence()
    }

    func adjustRate(by delta: Int) {
        readerState.adjustRate(by: delta)
        savePreferences()
    }

    func adjustFontSize(by delta: CGFloat) {
        fontSize = min(34, max(14, fontSize + delta))
        savePreferences()
    }

    func setMeasure(_ measure: ColumnMeasure) {
        columnMeasure = measure
        savePreferences()
    }

    private func startPacingLoop() {
        pacingTask?.cancel()
        let expectedPlaybackGen = playbackGeneration
        pacingTask = Task { [weak self] in
            while let self, !Task.isCancelled, self.playbackGeneration == expectedPlaybackGen, self.readerState.isPlaying {
                let dwellNs = UInt64(max(1.0, self.readerState.currentDwellSeconds() * 1_000_000_000.0))
                try? await Task.sleep(nanoseconds: dwellNs)
                guard !Task.isCancelled, self.playbackGeneration == expectedPlaybackGen, self.readerState.isPlaying else { break }
                if !self.readerState.advanceToken() {
                    if let chunk = self.readerState.chunk, let cont = chunk.continuation, !cont.isEmpty {
                        self.isAutoContinuing = true
                        let continued = await self.openInReader(
                            assetID: chunk.assetID,
                            unit: chunk.unit,
                            offset: chunk.endOffset,
                            cursor: cont,
                            resumePlaybackAfter: true
                        )
                        if self.playbackGeneration == expectedPlaybackGen {
                            self.isAutoContinuing = false
                        }
                        if continued && self.playbackGeneration == expectedPlaybackGen && self.readerState.isPlaying {
                            continue
                        }
                    }
                    break
                }
            }
        }
    }

    private func startReadAloudLoop() {
        speechTask?.cancel()
        speechRunID += 1
        let runID = speechRunID
        let expectedPlaybackGen = playbackGeneration
        speechTask = Task { [weak self] in
            while let self, !Task.isCancelled, self.speechRunID == runID, self.playbackGeneration == expectedPlaybackGen, self.readerState.isPlaying {
                guard let utt = self.readerState.currentUtterance else { break }
                self.activeSpokenWord = ""
                let finished = await self.speechEngine.speakUtterance(utt.text, rateWpm: self.readerState.rateWpm)
                guard finished, !Task.isCancelled, self.speechRunID == runID, self.playbackGeneration == expectedPlaybackGen, self.readerState.isPlaying else { break }
                if !self.readerState.nextSentence() {
                    if let chunk = self.readerState.chunk, let cont = chunk.continuation, !cont.isEmpty {
                        self.isAutoContinuing = true
                        let continued = await self.openInReader(
                            assetID: chunk.assetID,
                            unit: chunk.unit,
                            offset: chunk.endOffset,
                            cursor: cont,
                            resumePlaybackAfter: true
                        )
                        if self.playbackGeneration == expectedPlaybackGen {
                            self.isAutoContinuing = false
                        }
                        if continued && self.speechRunID == runID && self.playbackGeneration == expectedPlaybackGen && self.readerState.isPlaying {
                            continue
                        }
                    }
                    break
                }
            }
            if let self, self.speechRunID == runID {
                self.activeSpokenWord = ""
                self.readerState.pause()
            }
        }
    }

    func pickImportFile() {
        let panel = NSOpenPanel()
        panel.canChooseDirectories = false
        panel.canChooseFiles = true
        panel.allowsMultipleSelection = false
        if panel.runModal() == .OK, let url = panel.url {
            importSourcePath = url.path
            pendingImportPlan = nil
            pendingImportSource = nil
        }
    }

    func previewImport() async {
        guard !libraryPath.isEmpty else {
            showBanner("Open an initialized library on Home first.", isError: true)
            return
        }
        let source = importSourcePath.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !source.isEmpty else { return }
        do {
            let res: ImportResult = try await callRpc("library.import", params: [
                "library": libraryPath,
                "source": source,
                "apply": false,
            ])
            pendingImportPlan = res.alreadyHeld ? nil : res.plan
            pendingImportSource = source
            importPreviewText =
                "Status: \(res.status ?? "unknown")  |  Format: \(res.format ?? "unknown")  |  Outcome: \(res.writeOutcome ?? "preview")  |  Antivirus: \(res.antivirus ?? "not_run")\n" +
                "Plan digest: \(res.plan ?? "none")\n" +
                (res.alreadyHeld ? "Already held in this library." : "Review plan and click Apply Plan to import (original file is preserved).")
        } catch {
            importPreviewText = "Preview failed: \(error.localizedDescription)"
            pendingImportPlan = nil
        }
    }

    func applyImport() async {
        guard !libraryPath.isEmpty, let source = pendingImportSource, let plan = pendingImportPlan else { return }
        do {
            let res: ImportResult = try await callRpc("library.import", params: [
                "library": libraryPath,
                "source": source,
                "apply": true,
                "plan": plan,
            ])
            pendingImportPlan = nil
            importPreviewText = "Imported asset \(res.assetID ?? "unknown") (\(res.status ?? "ok"), write_outcome=\(res.writeOutcome ?? "written")). Original source preserved."
            showBanner("Import applied cleanly.", isError: false)
            await refreshLibraryOverview()
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func searchDiscovery() async {
        let q = discoverQuery.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !q.isEmpty else { return }
        do {
            let page: DiscoveryPage = try await callRpc("discovery.search", params: [
                "source": discoverSource,
                "query": q,
                "limit": 20,
            ])
            discoverResults = page.results
        } catch let err as RpcError where err.code == -32003 {
            showBanner("Network is disabled. Turn on Allow Network above to query online catalogs.", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func evaluateSource() async {
        let id = evaluateID.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !id.isEmpty else { return }
        do {
            let lower = id.lowercased()
            let isGutenberg = lower.hasPrefix("gutenberg:")
            let isOlWork = lower.hasPrefix("openlibrary:ol") && lower.hasSuffix("w")
            let eval: DiscoveryEvaluation = try await callRpc("discovery.evaluate", params: [
                "id": id,
                "files": isGutenberg && networkAllowed,
                "editions": isOlWork,
            ])
            currentEvaluation = eval
            selectedOfferedFile = nil
            editions = eval.editions ?? []
            offeredFiles = eval.files ?? []
            let title = eval.titles?.first ?? eval.id
            let rights = (eval.rightsStatements?.isEmpty == false) ? eval.rightsStatements!.joined(separator: "; ") : "none declared"
            let editionLine = (eval.editionCount ?? 0) > 0
                ? "\nEditions: \(eval.editionCount!) declared (click an edition below to inspect)"
                : ""
            evaluationSummary =
                "\(title) (\(eval.source))  |  Access: \(eval.accessStatus ?? "unknown")\n" +
                "Rights: \(rights)\n" +
                "Landing page: \(eval.landingPage ?? "none")\(editionLine)"
        } catch let err as RpcError where err.code == -32003 {
            showBanner("Network is disabled. Turn on Allow Network above to evaluate remote items.", isError: false)
        } catch {
            evaluationSummary = "Evaluation failed: \(error.localizedDescription)"
        }
    }

    func pickAcquireOutputFolder() {
        let panel = NSOpenPanel()
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.canCreateDirectories = true
        panel.allowsMultipleSelection = false
        if panel.runModal() == .OK, let url = panel.url {
            acquireOutputDir = url.path
        }
    }

    func acquireSelectedFile() async {
        guard let eval = currentEvaluation, let file = selectedOfferedFile, file.canAcquire else { return }
        let outDir = acquireOutputDir.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !outDir.isEmpty else {
            showBanner("Choose an explicit destination intake folder first.", isError: true)
            return
        }
        do {
            let res: AcquisitionResult = try await callRpc("acquisition.start", params: [
                "source_id": eval.id,
                "source_file": file.name,
                "output": outDir,
            ])
            importSourcePath = (res.output?.isEmpty == false) ? res.output! : outDir
            pendingImportPlan = nil
            pendingImportSource = nil
            showBanner("Acquired into intake packet (\(res.status), antivirus: \(res.antivirus ?? "unknown")). Click Preview Plan above to import.", isError: false)
        } catch let err as RpcError where err.code == -32003 {
            showBanner("Network is disabled. Turn on Allow Network to acquire selected files.", isError: false)
        } catch {
            showBanner("Acquisition failed: \(error.localizedDescription)", isError: true)
        }
    }

    func runLibraryCheck() async {
        guard !libraryPath.isEmpty else { return }
        do {
            let res: LibraryCheckResult = try await callRpc("library.check", params: ["library": libraryPath])
            libraryCheckOutput =
                "Healthy: \(res.healthy)  |  Holdings: \(res.holdings)  |  Verified: \(res.verified)  |  Unverified: \(res.unverified)  |  Cleanups: \(res.cleanups)"
        } catch {
            libraryCheckOutput = "Check failed: \(error.localizedDescription)"
        }
    }

    func refreshJobs() async {
        guard !libraryPath.isEmpty else { return }
        do {
            let snap: JobSnapshotResult = try await callRpc("jobs.snapshot", params: ["library": libraryPath, "limit": 50])
            jobs = snap.jobs
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func previewCompact() async {
        guard !libraryPath.isEmpty else { return }
        do {
            let res: CompactResult = try await callRpc("library.compact", params: ["library": libraryPath, "apply": false])
            pendingCompactPlan = res.alreadyCompacted ? nil : res.plan
            compactPreviewText = res.alreadyCompacted
                ? "Already compacted on schema v\(res.journalSchemaAfter) (\(res.holdingsCount) holdings)."
                : "Preview: v\(res.journalSchemaBefore) -> v\(res.journalSchemaAfter), \(res.holdingsCount) holdings, checkpoint seq \(res.checkpointSequence). Plan \(res.plan ?? "")"
        } catch {
            compactPreviewText = "Preview failed: \(error.localizedDescription)"
            pendingCompactPlan = nil
        }
    }

    func applyCompact() async {
        guard !libraryPath.isEmpty, let plan = pendingCompactPlan else { return }
        do {
            let res: CompactResult = try await callRpc("library.compact", params: ["library": libraryPath, "apply": true, "plan": plan])
            pendingCompactPlan = nil
            compactPreviewText = "Compacted to schema v\(res.journalSchemaAfter) (\(res.holdingsCount) holdings, checkpoint seq \(res.checkpointSequence))."
            await refreshLibraryOverview()
            showBanner("Compacted library journals to schema v2.", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func verifyEvidenceToken() async {
        guard !libraryPath.isEmpty else { return }
        let token = evidenceToken.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !token.isEmpty else {
            showBanner("Paste an evidence token first.", isError: true)
            return
        }
        do {
            let res: EvidenceCheckResult = try await callRpc("evidence.check", params: ["library": libraryPath, "references": [token]])
            if let item = res.items.first {
                evidenceCheckOutput = "\(item.displaySummary)  |  ops seq \(res.operationsSequence) (\(res.byteStatus))"
            } else {
                evidenceCheckOutput = "No items returned."
            }
        } catch {
            evidenceCheckOutput = "Evidence check failed: \(error.localizedDescription)"
        }
    }

    func refreshReadingList() async {
        let p = readingListPath.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !p.isEmpty else { return }
        do {
            let res: ReadingListStatusResult = try await callRpc("reading_list.status", params: ["path": p, "library": libraryPath])
            readingListEntries = res.entries ?? []
            pendingOpenEntryID = nil
            readingListOpenTarget = ""
        } catch {
            showBanner("Reading list error: \(error.localizedDescription)", isError: true)
        }
    }

    func addReadingListEntry() async {
        let p = readingListPath.trimmingCharacters(in: .whitespacesAndNewlines)
        let title = readingListTitle.trimmingCharacters(in: .whitespacesAndNewlines)
        let url = readingListURL.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !p.isEmpty, !title.isEmpty, !url.isEmpty else {
            showBanner("Enter a reading list path, title, and provider HTTPS URL.", isError: true)
            return
        }
        do {
            let _: ReadingListChangeResult = try await callRpc("reading_list.add", params: [
                "path": p,
                "library": libraryPath,
                "title": title,
                "provider": readingListProvider,
                "url": url,
            ])
            readingListTitle = ""
            readingListURL = ""
            await refreshReadingList()
            showBanner("Added entry to external reading list.", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func onReadingListPathChanged() {
        readingListPreviewGen += 1
        pendingOpenEntryID = nil
        pendingOpenPath = nil
        readingListOpenTarget = ""
        readingListEntries = []
    }

    func onNotesStorePathChanged() {
        pendingNotesImportPlan = nil
        pendingNotesImportInput = nil
        notesPreviewText = ""
        notesBatches = []
    }

    func previewOpenReadingList(id: String) async {
        let p = readingListPath.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !p.isEmpty else { return }
        readingListPreviewGen += 1
        let expectedGen = readingListPreviewGen
        do {
            let res: ReadingListOpenResult = try await callRpc("reading_list.open", params: [
                "path": p,
                "library": libraryPath,
                "id": id,
                "apply": false,
            ])
            guard readingListPreviewGen == expectedGen,
                  readingListPath.trimmingCharacters(in: .whitespacesAndNewlines) == p else { return }
            pendingOpenEntryID = id
            pendingOpenPath = p
            readingListOpenTarget = "Preview target (\(res.entry.actionState)): \(res.target ?? "none"). Click Confirm Open to launch."
        } catch {
            if readingListPreviewGen == expectedGen {
                pendingOpenEntryID = nil
                pendingOpenPath = nil
                readingListOpenTarget = "Preview failed: \(error.localizedDescription)"
            }
        }
    }

    func confirmOpenReadingList() async {
        guard let p = pendingOpenPath, !p.isEmpty, let id = pendingOpenEntryID else { return }
        do {
            let res: ReadingListOpenResult = try await callRpc("reading_list.open", params: [
                "path": p,
                "library": libraryPath,
                "id": id,
                "apply": true,
            ])
            pendingOpenEntryID = nil
            pendingOpenPath = nil
            readingListOpenTarget = "Opened via \(res.launched ?? "system launcher"): \(res.target ?? "")"
            showBanner("Opened reading-list item.", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func removeReadingListEntry(id: String) async {
        let p = readingListPath.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !p.isEmpty else { return }
        do {
            let _: ReadingListChangeResult = try await callRpc("reading_list.remove", params: ["path": p, "library": libraryPath, "id": id])
            if pendingOpenEntryID == id {
                pendingOpenEntryID = nil
                readingListOpenTarget = ""
            }
            await refreshReadingList()
            showBanner("Removed reading-list entry.", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func pickNotesInputFile() {
        let panel = NSOpenPanel()
        panel.canChooseFiles = true
        panel.canChooseDirectories = false
        panel.allowsMultipleSelection = false
        if panel.runModal() == .OK, let url = panel.url {
            notesInputPath = url.path
            pendingNotesImportPlan = nil
            pendingNotesImportInput = nil
        }
    }

    func refreshNotes() async {
        let p = notesStorePath.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !p.isEmpty else { return }
        do {
            let res: NotesListResult = try await callRpc("notes.list", params: ["path": p, "library": libraryPath])
            notesBatches = res.batches ?? []
        } catch {
            showBanner("Notes error: \(error.localizedDescription)", isError: true)
        }
    }

    func previewImportNotes() async {
        let input = notesInputPath.trimmingCharacters(in: .whitespacesAndNewlines)
        let output = notesStorePath.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !input.isEmpty, !output.isEmpty else {
            showBanner("Choose an export input file and an external notes store path.", isError: true)
            return
        }
        do {
            let res: NotesImportResult = try await callRpc("notes.import", params: [
                "input": input,
                "output": output,
                "library": libraryPath,
                "apply": false,
            ])
            pendingNotesImportPlan = (res.alreadyRecorded == true) ? nil : res.plan
            pendingNotesImportInput = input
            notesPreviewText = "Preview: \(res.batch.workTitle) (\(res.batch.sourceFormat), \(res.batch.entries?.count ?? 0) notes)  |  Link: \(res.batch.linkConfidence)\nPlan: \(res.plan ?? "none")"
        } catch {
            notesPreviewText = "Preview failed: \(error.localizedDescription)"
            pendingNotesImportPlan = nil
        }
    }

    func applyImportNotes() async {
        let output = notesStorePath.trimmingCharacters(in: .whitespacesAndNewlines)
        guard let input = pendingNotesImportInput, let plan = pendingNotesImportPlan, !output.isEmpty else { return }
        do {
            let res: NotesImportResult = try await callRpc("notes.import", params: [
                "input": input,
                "output": output,
                "library": libraryPath,
                "apply": true,
                "plan": plan,
            ])
            pendingNotesImportPlan = nil
            notesPreviewText = "Imported batch \(res.batch.batchID) (\(res.totalBatches) batches total)."
            await refreshNotes()
            showBanner("Imported reading notes cleanly.", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    func removeNotesBatch(id: String) async {
        let p = notesStorePath.trimmingCharacters(in: .whitespacesAndNewlines)
        guard !p.isEmpty else { return }
        do {
            let _: NotesRemoveResult = try await callRpc("notes.remove", params: ["path": p, "library": libraryPath, "batch_id": id])
            await refreshNotes()
            showBanner("Removed notes batch (undo complete).", isError: false)
        } catch {
            showBanner(error.localizedDescription, isError: true)
        }
    }

    private func callRpc<T: Decodable & Sendable>(_ method: String, params: [String: Any]? = nil, permit: BookmarkPermit? = nil) async throws -> T {
        guard let client = rpc else {
            throw RpcClientError.closed
        }
        let paramsJSON: Data? = try params.map { try JSONSerialization.data(withJSONObject: $0, options: []) }
        return try await Task.detached {
            try client.call(method, paramsJSON: paramsJSON, as: T.self, permit: permit)
        }.value
    }

    private func showBanner(_ message: String, isError: Bool) {
        statusBanner = message
        statusIsError = isError
    }
}
