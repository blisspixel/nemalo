import Darwin
import Foundation
import XCTest
@testable import NemaloCore

final class NemaloCoreTests: XCTestCase {
    func testFallbackPalettesMeetWcagContrastTargets() {
        let light = ThemePaletteResolver.fallbackLight
        let dark = ThemePaletteResolver.fallbackDark

        XCTAssertGreaterThanOrEqual(ThemePaletteResolver.contrastRatio(light.ink, light.surface), 12.0)
        XCTAssertGreaterThanOrEqual(ThemePaletteResolver.contrastRatio(light.muted, light.surface), 4.5)
        XCTAssertGreaterThanOrEqual(ThemePaletteResolver.contrastRatio(light.readerAccent, light.surface), 4.5)
        XCTAssertGreaterThanOrEqual(ThemePaletteResolver.contrastRatio(light.accent, light.surface), 4.5)

        XCTAssertGreaterThanOrEqual(ThemePaletteResolver.contrastRatio(dark.ink, dark.surface), 12.0)
        XCTAssertGreaterThanOrEqual(ThemePaletteResolver.contrastRatio(dark.muted, dark.surface), 4.5)
        XCTAssertGreaterThanOrEqual(ThemePaletteResolver.contrastRatio(dark.readerAccent, dark.surface), 4.5)
        XCTAssertGreaterThanOrEqual(ThemePaletteResolver.contrastRatio(dark.accent, dark.surface), 4.5)
    }

    func testModeNormalizationAndCycling() {
        XCTAssertEqual("system", ThemePaletteResolver.normalizeMode(nil))
        XCTAssertEqual("system", ThemePaletteResolver.normalizeMode("unexpected"))
        XCTAssertEqual("light", ThemePaletteResolver.normalizeMode("LIGHT"))
        XCTAssertEqual("dark", ThemePaletteResolver.normalizeMode(" Dark "))

        XCTAssertEqual("light", ThemePaletteResolver.nextMode("system"))
        XCTAssertEqual("dark", ThemePaletteResolver.nextMode("light"))
        XCTAssertEqual("system", ThemePaletteResolver.nextMode("dark"))

        XCTAssertEqual("dark", ThemePaletteResolver.resolve(spec: nil, mode: "system", osPrefersDark: true).name)
        XCTAssertEqual("light", ThemePaletteResolver.resolve(spec: nil, mode: "system", osPrefersDark: false).name)
        XCTAssertEqual("light", ThemePaletteResolver.resolve(spec: nil, mode: "light", osPrefersDark: true).name)
        XCTAssertEqual("dark", ThemePaletteResolver.resolve(spec: nil, mode: "dark", osPrefersDark: false).name)
    }

    func testReaderSessionStatePacingRampAndSentenceNavigation() {
        let chunk = ReaderLoadResult(
            assetID: "sha256:test",
            representation: "epub-text/2",
            representationID: "rep-1",
            unit: 0,
            unitLabel: "Section 1",
            offset: 0,
            endOffset: 42,
            continuation: nil,
            endOfUnit: true,
            rangeStatus: "complete",
            rate: 250,
            units: [ContentUnit(index: 0, kind: "xhtml", member: "ch1.xhtml", textBytes: 42, pageLabel: nil)],
            text: "Chapter One\n\nCalm reading works.",
            tokens: [
                ReaderToken(index: 0, kind: "heading", text: "Chapter One", before: nil, focus: nil, after: nil, unit: 0, offset: 0, pause: "paragraph", dwellMs: 1000, join: false, soft: false),
                ReaderToken(index: 1, kind: "break", text: "", before: nil, focus: nil, after: nil, unit: 0, offset: 12, pause: "paragraph", dwellMs: 480, join: false, soft: false),
                ReaderToken(index: 2, kind: "word", text: "Calm", before: "C", focus: "a", after: "lm", unit: 0, offset: 13, pause: nil, dwellMs: 240, join: false, soft: false),
                ReaderToken(index: 3, kind: "word", text: "reading", before: "re", focus: "a", after: "ding", unit: 0, offset: 18, pause: nil, dwellMs: 260, join: false, soft: false),
                ReaderToken(index: 4, kind: "word", text: "works.", before: "wo", focus: "r", after: "ks.", unit: 0, offset: 26, pause: "sentence", dwellMs: 480, join: false, soft: false),
            ],
            utterances: [
                ReaderUtterance(startIndex: 0, endIndex: 1, startUnit: 0, startOffset: 0, endUnit: 0, endOffset: 11, kind: "heading", text: "Chapter One"),
                ReaderUtterance(startIndex: 2, endIndex: 5, startUnit: 0, startOffset: 13, endUnit: 0, endOffset: 32, kind: "word", text: "Calm reading works."),
            ]
        )

        var state = ReaderSessionState()
        state.load(chunk)
        XCTAssertFalse(state.isPlaying)
        XCTAssertEqual(state.mode, .pages)
        XCTAssertEqual(state.tokenIndex, 0)

        state.togglePlay()
        XCTAssertFalse(state.isPlaying)

        state.setMode(.guidedHighlight)
        XCTAssertFalse(state.isPlaying)
        state.togglePlay()
        XCTAssertTrue(state.isPlaying)

        XCTAssertTrue(state.advanceToken())
        XCTAssertEqual(state.tokenIndex, 2)
        XCTAssertEqual(state.currentToken?.text, "Calm")
        XCTAssertEqual(state.currentDwellSeconds(), 0.336, accuracy: 0.001)

        state.setMode(.speedRsvp)
        XCTAssertFalse(state.isPlaying)

        state.adjustRate(by: 125)
        XCTAssertEqual(state.rateWpm, 375)
        XCTAssertTrue(state.isSkimming)

        state.adjustRate(by: -1000)
        XCTAssertEqual(state.rateWpm, ReaderSessionState.minRate)
        XCTAssertFalse(state.isSkimming)

        XCTAssertTrue(state.previousSentence())
        XCTAssertEqual(state.tokenIndex, 0)
        XCTAssertEqual(state.activeParagraphIndex, 0)
        XCTAssertEqual(state.totalParagraphs, 2)
        XCTAssertEqual(state.paragraphRanges().count, 2)

        XCTAssertTrue(state.nextSentence())
        XCTAssertEqual(state.tokenIndex, 2)
        XCTAssertEqual(state.activeParagraphIndex, 1)
        XCTAssertEqual(state.currentUtterance?.text, "Calm reading works.")

        state.jumpToOffset(unit: 0, offset: 26)
        XCTAssertEqual(state.tokenIndex, 4)
        XCTAssertEqual(state.currentToken?.text, "works.")

        // JumpToOffset prefers word tokens over headings at offset 0, and
        // currentUtterance returns nil past the final utterance.
        let sharedOffsetChunk = ReaderLoadResult(
            assetID: "sha256:test",
            representation: "epub-text/2",
            representationID: "rep-1",
            unit: 0,
            unitLabel: "Section 1",
            offset: 0,
            endOffset: 10,
            continuation: nil,
            endOfUnit: true,
            rangeStatus: "complete",
            rate: 250,
            units: [ContentUnit(index: 0, kind: "xhtml", member: "ch1.xhtml", textBytes: 10, pageLabel: nil)],
            text: "Calm",
            tokens: [
                ReaderToken(index: 0, kind: "heading", text: "Chapter One", before: nil, focus: nil, after: nil, unit: 0, offset: 0, pause: "paragraph", dwellMs: 1000, join: false, soft: false),
                ReaderToken(index: 1, kind: "word", text: "Calm", before: "C", focus: "a", after: "lm", unit: 0, offset: 0, pause: nil, dwellMs: 240, join: false, soft: false),
            ],
            utterances: [
                ReaderUtterance(startIndex: 0, endIndex: 1, startUnit: 0, startOffset: 0, endUnit: 0, endOffset: 11, kind: "heading", text: "Chapter One"),
            ]
        )
        state.load(sharedOffsetChunk)
        state.jumpToOffset(unit: 0, offset: 0)
        XCTAssertEqual(state.tokenIndex, 1)
        XCTAssertEqual(state.currentToken?.text, "Calm")
        XCTAssertNil(state.currentUtterance)
    }

    func testDesktopPreferencesRoundTripAndSanitization() throws {
        let tempDir = FileManager.default.temporaryDirectory
            .appendingPathComponent("nemalo-mac-prefs-\(UUID().uuidString)")
        try FileManager.default.createDirectory(at: tempDir, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: tempDir) }

        let fileURL = tempDir.appendingPathComponent("desktop-prefs.json")
        XCTAssertEqual(DesktopPreferences.load(from: fileURL).themeMode, "system")

        let prefs = DesktopPreferences(
            themeMode: " DARK ",
            fontSize: 99,
            measureIndex: 5,
            rateWpm: 2000,
            lastLibraryPath: "  /Users/example/Books  "
        )
        prefs.save(to: fileURL)

        let loaded = DesktopPreferences.load(from: fileURL)
        XCTAssertEqual(loaded.themeMode, "dark")
        XCTAssertEqual(loaded.fontSize, 34.0)
        XCTAssertEqual(loaded.measureIndex, 2)
        XCTAssertEqual(loaded.rateWpm, ReaderSessionState.maxRate)
        XCTAssertEqual(loaded.lastLibraryPath, "/Users/example/Books")

        try Data("{corrupt".utf8).write(to: fileURL)
        let fallback = DesktopPreferences.load(from: fileURL)
        XCTAssertEqual(fallback.themeMode, "system")
        XCTAssertEqual(fallback.rateWpm, ReaderSessionState.defaultRate)
    }

    func testNavigationChoicePrefersNavDocAndFallsBackToUnits() {
        let units = [
            ContentUnit(index: 0, kind: "xhtml", member: "ch1.xhtml", textBytes: 200, pageLabel: nil),
            ContentUnit(index: 1, kind: "xhtml", member: "ch2.xhtml", textBytes: 200, pageLabel: nil),
        ]
        let nav = ContentNavigationResult(
            status: "extracted",
            navigation: [
                NavDocument(
                    evidence: "ncx",
                    path: "OEBPS/toc.ncx",
                    problem: nil,
                    entries: [
                        NavEntry(label: "NCX Chapter", order: 0, level: 1, evidence: "ncx", status: "resolved", unit: 0, offset: 0),
                    ]
                ),
                NavDocument(
                    evidence: "nav-doc",
                    path: "OEBPS/nav.xhtml",
                    problem: nil,
                    entries: [
                        NavEntry(label: "Chapter One", order: 0, level: 1, evidence: "nav-doc", status: "resolved", unit: 0, offset: 0),
                        NavEntry(label: "Section 1.2", order: 1, level: 2, evidence: "nav-doc", status: "resolved", unit: 0, offset: 120),
                        NavEntry(label: "Broken Link", order: 2, level: 1, evidence: "nav-doc", status: "unresolved", unit: nil, offset: nil),
                        NavEntry(label: "Chapter Two", order: 3, level: 1, evidence: "nav-doc", status: "resolved", unit: 1, offset: 0),
                    ]
                ),
            ]
        )

        let choices = NavigationChoice.buildList(units: units, navigation: nav)
        XCTAssertEqual(choices.count, 3)
        XCTAssertEqual(choices[0].displayLabel, "Chapter One")
        XCTAssertEqual(choices[0].unit, 0)
        XCTAssertEqual(choices[0].offset, 0)
        XCTAssertEqual(choices[1].displayLabel, "  Section 1.2")
        XCTAssertEqual(choices[1].unit, 0)
        XCTAssertEqual(choices[1].offset, 120)
        XCTAssertEqual(choices[2].displayLabel, "Chapter Two")
        XCTAssertEqual(choices[2].unit, 1)

        XCTAssertEqual(NavigationChoice.findActiveIndex(in: choices, unit: 0, offset: 40), 0)
        XCTAssertEqual(NavigationChoice.findActiveIndex(in: choices, unit: 0, offset: 120), 1)
        XCTAssertEqual(NavigationChoice.findActiveIndex(in: choices, unit: 1, offset: 15), 2)

        let fallback = NavigationChoice.buildList(units: units, navigation: nil)
        XCTAssertEqual(fallback.count, 2)
        XCTAssertEqual(fallback[0].displayLabel, "1. ch1.xhtml")
        XCTAssertEqual(fallback[1].displayLabel, "2. ch2.xhtml")
    }

    func testInMemoryPipeDecodesResponsesAndPropagatesErrors() throws {
        let clientOutPipe = Pipe()
        let serverOutPipe = Pipe()

        let responses =
            "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"available\":true,\"engine\":\"say\",\"detail\":\"ready\"}}\n" +
            "{\"jsonrpc\":\"2.0\",\"id\":2,\"error\":{\"code\":-32003,\"message\":\"network disabled\"}}\n"
        try serverOutPipe.fileHandleForWriting.write(contentsOf: Data(responses.utf8))
        try serverOutPipe.fileHandleForWriting.close()

        let client = RpcClient(
            stdinHandle: clientOutPipe.fileHandleForWriting,
            stdoutHandle: serverOutPipe.fileHandleForReading
        )
        defer { client.close() }

        let speech: SpeechStatus = try client.call("speech.status")
        XCTAssertTrue(speech.available)
        XCTAssertEqual(speech.engine, "say")

        XCTAssertThrowsError(try client.callRaw("discovery.search", params: ["query": "test"])) { err in
            guard let rpcErr = err as? RpcError else {
                return XCTFail("Expected RpcError, got \(err)")
            }
            XCTAssertEqual(rpcErr.code, -32003)
        }
    }

    func testInMemoryPipeRejectsMismatchedResponseID() throws {
        let clientOutPipe = Pipe()
        let serverOutPipe = Pipe()

        try serverOutPipe.fileHandleForWriting.write(contentsOf: Data("{\"jsonrpc\":\"2.0\",\"id\":99,\"result\":{\"available\":true,\"detail\":\"ok\"}}\n".utf8))
        try serverOutPipe.fileHandleForWriting.close()

        let client = RpcClient(
            stdinHandle: clientOutPipe.fileHandleForWriting,
            stdoutHandle: serverOutPipe.fileHandleForReading
        )
        defer { client.close() }

        XCTAssertThrowsError(try client.call("speech.status", as: SpeechStatus.self)) { err in
            XCTAssertTrue(err.localizedDescription.lowercased().contains("id mismatch"), "unexpected error: \(err)")
        }
    }

    func testLiveGoCoreStdioRoundTripWhenBinaryProvided() throws {
        guard let binary = ProcessInfo.processInfo.environment["NEMALO_TEST_BINARY"],
              !binary.isEmpty,
              FileManager.default.isExecutableFile(atPath: binary) else {
            return
        }

        let tempDir = FileManager.default.temporaryDirectory
            .appendingPathComponent("nemalo-mac-test-\(UUID().uuidString)")
        try FileManager.default.createDirectory(at: tempDir, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: tempDir) }

        let libDir = tempDir.appendingPathComponent("library").path
        try FileManager.default.createDirectory(atPath: libDir, withIntermediateDirectories: true)
        let epubURL = tempDir.appendingPathComponent("sample.epub")
        try Self.writeSyntheticEpub(
            to: epubURL,
            title: "macOS Shell Fixture",
            body: "Quiet typography keeps attention on the text."
        )

        let client = try RpcClient.start(binaryPath: binary, libraryPath: libDir, allowNetwork: false, theme: "system")
        defer { client.close() }

        let hello: HelloResult = try client.call("system.hello")
        XCTAssertEqual(hello.protocolName, "nemalo-rpc/1")
        XCTAssertEqual(hello.protocolVersion, 1)
        XCTAssertFalse(hello.networkEnabled)
        XCTAssertTrue(hello.methods.contains("reader.load"))

        let theme: ThemeResult = try client.call("theme.spec")
        XCTAssertEqual(theme.spec.light.surface, "#FAF8F4")
        XCTAssertEqual(theme.spec.dark.surface, "#16181D")

        XCTAssertThrowsError(try client.callRaw("discovery.search", params: ["source": "openlibrary", "query": "typography"])) { err in
            XCTAssertEqual((err as? RpcError)?.code, -32003)
        }

        let initState: LibraryState = try client.call("library.init", params: ["library": libDir])
        XCTAssertEqual(initState.status, "initialized")

        let preview: ImportResult = try client.call("library.import", params: ["library": libDir, "source": epubURL.path, "apply": false])
        XCTAssertFalse(preview.applied)
        XCTAssertNotNil(preview.plan)

        let applied: ImportResult = try client.call("library.import", params: [
            "library": libDir,
            "source": epubURL.path,
            "apply": true,
            "plan": preview.plan ?? "",
        ])
        XCTAssertTrue(applied.applied)
        let assetID = try XCTUnwrap(applied.assetID)

        let holdings: ManagedPage = try client.call("library.holdings", params: ["library": libDir])
        XCTAssertEqual(holdings.totalHoldings, 1)
        XCTAssertEqual(holdings.holdings.first?.displayTitle, "macOS Shell Fixture")

        let reader: ReaderLoadResult = try client.call("reader.load", params: [
            "catalog": libDir,
            "asset_id": assetID,
            "rate": 260,
        ])
        XCTAssertTrue(reader.text.contains("Quiet typography"))
        XCTAssertFalse(reader.tokens.isEmpty)
        XCTAssertFalse(reader.utterances.isEmpty)

        var state = ReaderSessionState()
        state.load(reader)
        XCTAssertEqual(state.rateWpm, 260)
        XCTAssertFalse(state.isPlaying)

        let passages: PassageResult = try client.call("content.search", params: [
            "library": libDir,
            "query": "typography",
        ])
        XCTAssertFalse(passages.hits.isEmpty)

        let located: LocateResult = try client.call("content.locate", params: [
            "catalog": libDir,
            "asset_id": assetID,
            "representation": reader.representation,
            "text": "Quiet typography",
        ])
        XCTAssertFalse((located.matches ?? []).isEmpty)

        let enabledBm: BookmarkState = try client.call("bookmarks.enable", params: ["library": libDir])
        XCTAssertTrue(enabledBm.enabled)

        var saveParams: [String: Any] = [
            "library": libDir,
            "asset_id": assetID,
            "representation": reader.representation,
            "unit": 0,
            "offset": 0,
        ]
        if let repID = reader.representationID {
            saveParams["representation_id"] = repID
        }
        let saved: BookmarkEntry = try client.call("bookmarks.save", params: saveParams)
        XCTAssertEqual(saved.assetID, assetID)

        let noted: BookmarkEntry = try client.call("bookmarks.note", params: [
            "library": libDir,
            "asset_id": assetID,
            "text": "Opening note",
        ])
        XCTAssertEqual(noted.note, "Opening note")

        XCTAssertTrue(BoundBookmark.supported(by: hello.methods))
        let libraryID = try XCTUnwrap(initState.libraryID)
        let scope = BookmarkScope(path: libDir, libraryID: libraryID, assetID: assetID)
        let list: BookmarkState = try client.call("bookmarks.list", params: ["library": libDir])
        let prior = try XCTUnwrap(scope.priorNote(in: list))
        XCTAssertEqual(prior, "Opening note")
        let binding: BookmarkBinding = try client.call("bookmarks.bound.bind", params: [
            "library": libDir, "library_id": libraryID,
        ])
        var session = BoundBookmark(scope: scope, permit: BookmarkPermit(), target: binding.target, prior: prior)
        let request = try XCTUnwrap(session.begin(
            scope: scope, representation: reader.representation, representationID: reader.representationID ?? "",
            unit: 0, offset: 0, draft: "  Second note  ", revision: 1
        ))
        let result: BookmarkReply = try client.call("bookmarks.bound.save", params: request.params)
        guard case .note(let receipt) = session.saved(result, for: request) else {
            return XCTFail("Expected guarded note continuation")
        }
        let noteParams = ["receipt": receipt, "text": request.note]
        let confirmed: BookmarkReply = try client.call("bookmarks.bound.note", params: noteParams)
        XCTAssertTrue(session.noted(confirmed, for: request))
        XCTAssertThrowsError(try client.callRaw("bookmarks.bound.note", params: noteParams))
        let checked: BookmarkState = try client.call("bookmarks.list", params: ["library": libDir])
        XCTAssertEqual(scope.priorNote(in: checked), "  Second note  ")
        _ = try client.callRaw("bookmarks.bound.release", params: ["target": session.target])

        let deleted: BookmarkState = try client.call("bookmarks.delete", params: [
            "library": libDir,
            "asset_id": assetID,
        ])
        XCTAssertTrue((deleted.bookmarks ?? []).isEmpty)

        let doctor: DoctorReport = try client.call("doctor.report")
        XCTAssertFalse(doctor.capabilities.isEmpty)
        XCTAssertTrue(doctor.capabilities.contains { $0.name == "speech" })

        let cite: CitationResult = try client.call("library.citation", params: [
            "library": libDir,
            "asset_id": assetID,
        ])
        XCTAssertEqual(cite.status, "declared_metadata")
        XCTAssertTrue((cite.cslJSON ?? []).contains { $0.title == "macOS Shell Fixture" })

        let citeBib: CitationExportResult = try client.call("library.citation_export", params: [
            "library": libDir,
            "asset_id": assetID,
            "include_package": true,
            "format": "bibtex",
        ])
        XCTAssertEqual(citeBib.format, "bibtex")
        XCTAssertTrue(citeBib.text.contains("@misc{"))
        XCTAssertEqual(citeBib.result.packageVerified, true)

        let libState: LibraryState = try client.call("library.status", params: ["library": libDir])
        XCTAssertFalse((libState.journals ?? []).isEmpty)
        XCTAssertGreaterThan(libState.operationsSequence ?? 0, 0)

        let evRaw = try client.callRaw("content.read", params: [
            "catalog": libDir,
            "asset_id": assetID,
            "representation": "epub-text/2",
            "unit": 0,
            "max_bytes": 64,
            "evidence": true,
        ])
        let evObj = try XCTUnwrap(try JSONSerialization.jsonObject(with: evRaw, options: []) as? [String: Any])
        let evField = try XCTUnwrap(evObj["evidence"] as? [String: Any])
        let token = try XCTUnwrap(evField["reference"] as? String)
        XCTAssertTrue(token.hasPrefix("nemaloevidence2:"))

        let evCheck: EvidenceCheckResult = try client.call("evidence.check", params: [
            "library": libDir,
            "references": [token],
        ])
        XCTAssertEqual(evCheck.items.first?.status, "current")

        let rlPath = tempDir.appendingPathComponent("reading-list.json").path
        let rlAdd: ReadingListChangeResult = try client.call("reading_list.add", params: [
            "path": rlPath,
            "library": libDir,
            "title": "External Libby Fixture",
            "provider": "libby",
            "url": "https://share.libbyapp.com/title/12345",
        ])
        XCTAssertEqual(rlAdd.total, 1)

        let rlOpen: ReadingListOpenResult = try client.call("reading_list.open", params: [
            "path": rlPath,
            "library": libDir,
            "id": rlAdd.entry.id,
            "apply": false,
        ])
        XCTAssertFalse(rlOpen.applied)
        XCTAssertEqual(rlOpen.target, "https://share.libbyapp.com/title/12345")

        let rlRemoved: ReadingListChangeResult = try client.call("reading_list.remove", params: [
            "path": rlPath,
            "library": libDir,
            "id": rlAdd.entry.id,
        ])
        XCTAssertEqual(rlRemoved.total, 0)

        let notesInput = tempDir.appendingPathComponent("koreader.json").path
        let notesStore = tempDir.appendingPathComponent("reading-notes.json").path
        try Data("{\"title\":\"macOS Notes\",\"author\":\"Fixture\",\"entries\":[{\"chapter\":\"Ch 1\",\"text\":\"Highlighted phrase.\",\"time\":1700000000}]}".utf8).write(to: URL(fileURLWithPath: notesInput))
        let notesPreview: NotesImportResult = try client.call("notes.import", params: [
            "input": notesInput,
            "output": notesStore,
            "library": libDir,
            "apply": false,
        ])
        XCTAssertFalse(notesPreview.applied)
        XCTAssertEqual(notesPreview.batch.sourceFormat, "koreader_json")

        let notesApplied: NotesImportResult = try client.call("notes.import", params: [
            "input": notesInput,
            "output": notesStore,
            "library": libDir,
            "apply": true,
            "plan": notesPreview.plan ?? "",
        ])
        XCTAssertTrue(notesApplied.applied)
        XCTAssertEqual(notesApplied.totalBatches, 1)

        let notesRemoved: NotesRemoveResult = try client.call("notes.remove", params: [
            "path": notesStore,
            "library": libDir,
            "batch_id": notesApplied.batch.batchID,
        ])
        XCTAssertEqual(notesRemoved.totalBatches, 0)

        let cmpPreview: CompactResult = try client.call("library.compact", params: ["library": libDir, "apply": false])
        XCTAssertFalse(cmpPreview.applied)
        let cmpApplied: CompactResult = try client.call("library.compact", params: ["library": libDir, "apply": true, "plan": cmpPreview.plan ?? ""])
        XCTAssertTrue(cmpApplied.applied)
        XCTAssertEqual(cmpApplied.journalSchemaAfter, 2)

        let exportDir = tempDir.appendingPathComponent("exported").path
        try FileManager.default.createDirectory(atPath: exportDir, withIntermediateDirectories: true)
        let exported: ExportResult = try client.call("library.export", params: [
            "library": libDir,
            "asset_id": assetID,
            "directory": exportDir,
        ])
        XCTAssertTrue(FileManager.default.fileExists(atPath: exported.path))
        XCTAssertGreaterThan(exported.bytes, 0)
        XCTAssertFalse((exported.sha256 ?? "").isEmpty)
    }

    // Minimal pure-Swift stored-mode ZIP writer so tests have zero external dependencies.
    private static func writeSyntheticEpub(to url: URL, title: String, body: String) throws {
        let files: [(String, Data)] = [
            ("mimetype", Data("application/epub+zip".utf8)),
            ("META-INF/container.xml", Data("""
            <?xml version="1.0" encoding="UTF-8"?>
            <container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
              <rootfiles>
                <rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/>
              </rootfiles>
            </container>
            """.utf8)),
            ("OEBPS/content.opf", Data("""
            <?xml version="1.0" encoding="UTF-8"?>
            <package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="uid">
              <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
                <dc:identifier id="uid">urn:uuid:11111111-2222-3333-4444-555555555556</dc:identifier>
                <dc:title>\(title)</dc:title>
                <dc:language>en</dc:language>
              </metadata>
              <manifest>
                <item id="c1" href="ch1.xhtml" media-type="application/xhtml+xml"/>
              </manifest>
              <spine>
                <itemref idref="c1"/>
              </spine>
            </package>
            """.utf8)),
            ("OEBPS/ch1.xhtml", Data("""
            <?xml version="1.0" encoding="UTF-8"?>
            <html xmlns="http://www.w3.org/1999/xhtml">
              <head><title>\(title)</title></head>
              <body>
                <h1>\(title)</h1>
                <p>\(body)</p>
              </body>
            </html>
            """.utf8)),
        ]

        var archive = Data()
        var centralDir = Data()

        for (name, content) in files {
            let nameData = Data(name.utf8)
            let crc = crc32(content)
            let offset = UInt32(archive.count)

            // Local file header
            archive.appendLE(UInt32(0x04034B50))
            archive.appendLE(UInt16(20)) // version needed
            archive.appendLE(UInt16(0))  // flags
            archive.appendLE(UInt16(0))  // compression = store
            archive.appendLE(UInt16(0))  // mod time
            archive.appendLE(UInt16(0))  // mod date
            archive.appendLE(crc)
            archive.appendLE(UInt32(content.count))
            archive.appendLE(UInt32(content.count))
            archive.appendLE(UInt16(nameData.count))
            archive.appendLE(UInt16(0))  // extra len
            archive.append(nameData)
            archive.append(content)

            // Central directory header
            centralDir.appendLE(UInt32(0x02014B50))
            centralDir.appendLE(UInt16(20)) // version made by
            centralDir.appendLE(UInt16(20)) // version needed
            centralDir.appendLE(UInt16(0))  // flags
            centralDir.appendLE(UInt16(0))  // compression = store
            centralDir.appendLE(UInt16(0))  // mod time
            centralDir.appendLE(UInt16(0))  // mod date
            centralDir.appendLE(crc)
            centralDir.appendLE(UInt32(content.count))
            centralDir.appendLE(UInt32(content.count))
            centralDir.appendLE(UInt16(nameData.count))
            centralDir.appendLE(UInt16(0))  // extra len
            centralDir.appendLE(UInt16(0))  // comment len
            centralDir.appendLE(UInt16(0))  // disk start
            centralDir.appendLE(UInt16(0))  // internal attrs
            centralDir.appendLE(UInt32(0))  // external attrs
            centralDir.appendLE(offset)
            centralDir.append(nameData)
        }

        let cdOffset = UInt32(archive.count)
        let cdSize = UInt32(centralDir.count)
        archive.append(centralDir)

        // End of central directory record
        archive.appendLE(UInt32(0x06054B50))
        archive.appendLE(UInt16(0))
        archive.appendLE(UInt16(0))
        archive.appendLE(UInt16(files.count))
        archive.appendLE(UInt16(files.count))
        archive.appendLE(cdSize)
        archive.appendLE(cdOffset)
        archive.appendLE(UInt16(0))

        try archive.write(to: url)
    }

    private static func crc32(_ data: Data) -> UInt32 {
        var crc: UInt32 = 0xFFFFFFFF
        for byte in data {
            crc ^= UInt32(byte)
            for _ in 0..<8 {
                if (crc & 1) != 0 {
                    crc = (crc >> 1) ^ 0xEDB88320
                } else {
                    crc >>= 1
                }
            }
        }
        return crc ^ 0xFFFFFFFF
    }

    func testWave50CoreLocatorRejectsDirectoriesAndReaderSoftBreaksAndBounds() throws {
        let dir = FileManager.default.temporaryDirectory.appendingPathComponent("nemalo-dir-bin-\(UUID().uuidString)")
        try FileManager.default.createDirectory(at: dir, withIntermediateDirectories: true)
        defer { try? FileManager.default.removeItem(at: dir) }
        XCTAssertNil(CoreLocator.resolveBinary(explicitEnv: dir.path, bundleDir: dir.path, pathEnv: ""))

        let chunk = ReaderLoadResult(
            assetID: "sha256:" + String(repeating: "0", count: 64),
            representation: "epub-text/2",
            representationID: nil,
            unit: 0,
            unitLabel: "Ch 1",
            offset: 0,
            endOffset: 20,
            continuation: nil,
            endOfUnit: true,
            rangeStatus: nil,
            rate: 250,
            units: [],
            text: "line1\nline2",
            tokens: [
                ReaderToken(index: 0, kind: "word", text: "line1", before: "li", focus: "n", after: "e1", unit: 0, offset: 0, pause: nil, dwellMs: 240, join: false, soft: false),
                ReaderToken(index: 1, kind: "break", text: "\n", before: nil, focus: nil, after: nil, unit: 0, offset: 5, pause: nil, dwellMs: 240, join: false, soft: true),
                ReaderToken(index: 2, kind: "word", text: "line2", before: "li", focus: "n", after: "e2", unit: 0, offset: 6, pause: nil, dwellMs: 240, join: false, soft: false),
            ],
            utterances: [
                ReaderUtterance(startIndex: 99, endIndex: 100, startUnit: 0, startOffset: 0, endUnit: 0, endOffset: 1, kind: "sentence", text: "oob")
            ]
        )
        var state = ReaderSessionState()
        state.load(chunk)
        XCTAssertEqual(state.paragraphRanges().count, 1)
        XCTAssertEqual(state.totalParagraphs, 1)
        XCTAssertFalse(state.nextSentence())
        XCTAssertEqual(state.tokenIndex, 0)
    }

    func testWave56DwellClampAndOversizedRpcRefusal() throws {
        let hugeChunk = ReaderLoadResult(
            assetID: "sha256:" + String(repeating: "1", count: 64),
            representation: "epub-text/2",
            representationID: nil,
            unit: 0,
            unitLabel: "Ch 1",
            offset: 0,
            endOffset: 5,
            continuation: nil,
            endOfUnit: true,
            rangeStatus: nil,
            rate: 1000,
            units: [],
            text: "hi",
            tokens: [
                ReaderToken(index: 0, kind: "word", text: "hi", before: "h", focus: "i", after: "", unit: 0, offset: 0, pause: nil, dwellMs: 999_999, join: false, soft: false),
            ],
            utterances: []
        )
        var state = ReaderSessionState()
        state.load(hugeChunk)
        state.adjustRate(by: -900)
        XCTAssertLessThanOrEqual(state.currentDwellSeconds(), 60.0)

        let outPipe = Pipe()
        let inPipe = Pipe()
        guard Darwin.fcntl(outPipe.fileHandleForWriting.fileDescriptor, F_SETNOSIGPIPE, 1) == 0 else {
            return XCTFail("Could not suppress SIGPIPE on the test writer")
        }
        let client = RpcClient(stdinHandle: inPipe.fileHandleForWriting, stdoutHandle: outPipe.fileHandleForReading)
        let writerGroup = DispatchGroup()
        defer {
            client.close()
            writerGroup.wait()
        }
        let writerQueue = DispatchQueue(label: "nemalo-wave56-oversize")
        writerGroup.enter()
        writerQueue.async {
            defer { writerGroup.leave() }
            let chunk = Data(repeating: 0x61, count: 64 * 1024)
            var sent = 0
            let target = (16 * 1024 * 1024) + 128
            while sent < target {
                let take = min(chunk.count, target - sent)
                if (try? outPipe.fileHandleForWriting.write(contentsOf: chunk.prefix(take))) == nil {
                    break
                }
                sent += take
            }
            try? outPipe.fileHandleForWriting.write(contentsOf: Data([0x0A]))
            try? outPipe.fileHandleForWriting.close()
        }
        XCTAssertThrowsError(try client.call("speech.status", as: SpeechStatus.self)) { error in
            XCTAssertTrue(error.localizedDescription.contains("16 MiB"), "unexpected error: \(error)")
        }
    }

    func testWave71DeclaredTitlePartialPrefsAndIdMismatchClose() throws {
        let holdingJSON = """
        {"id":"sha256:\(String(repeating: "a", count: 64))","bytes":512,"format":"pdf","status":"checked","titles":[],"sources":[{"declared_titles":["Source Title"]}]}
        """.data(using: .utf8)!
        let holding = try JSONDecoder().decode(ManagedHolding.self, from: holdingJSON)
        XCTAssertEqual(holding.displayTitle, "Source Title (declared by source)")

        let partialPrefs = #"{"theme_mode":"dark","font_size":"bad","rate_wpm":320}"#.data(using: .utf8)!
        let decoded = try JSONDecoder().decode(DesktopPreferences.self, from: partialPrefs).sanitized()
        XCTAssertEqual(decoded.themeMode, "dark")
        XCTAssertEqual(decoded.fontSize, 20.0)
        XCTAssertEqual(decoded.rateWpm, 320)

        let outPipe = Pipe()
        let inPipe = Pipe()
        let client = RpcClient(stdinHandle: inPipe.fileHandleForWriting, stdoutHandle: outPipe.fileHandleForReading)
        defer { client.close() }
        try outPipe.fileHandleForWriting.write(contentsOf: Data("{\"jsonrpc\":\"2.0\",\"id\":99,\"result\":{}}\n".utf8))
        XCTAssertThrowsError(try client.callRaw("speech.status"))
        XCTAssertThrowsError(try client.callRaw("speech.status")) { error in
            guard case RpcClientError.closed = error else {
                XCTFail("expected RpcClientError.closed after id mismatch, got \(error)")
                return
            }
        }
    }

    func testWave72OversizedResponseCallsMarkClosedAndClosesStdin() throws {
        let outPipe = Pipe()
        let inPipe = Pipe()
        guard Darwin.fcntl(outPipe.fileHandleForWriting.fileDescriptor, F_SETNOSIGPIPE, 1) == 0 else {
            return XCTFail("Could not suppress SIGPIPE on the test writer")
        }
        let client = RpcClient(stdinHandle: inPipe.fileHandleForWriting, stdoutHandle: outPipe.fileHandleForReading)
        let writerGroup = DispatchGroup()
        defer {
            client.close()
            writerGroup.wait()
        }

        let writerThread = DispatchQueue(label: "test.wave72.oversized")
        writerGroup.enter()
        writerThread.async {
            defer { writerGroup.leave() }
            let chunk = Data(repeating: 0x61, count: 65536)
            var sent = 0
            while sent < 16 * 1024 * 1024 + 65536 {
                if (try? outPipe.fileHandleForWriting.write(contentsOf: chunk)) == nil {
                    break
                }
                sent += chunk.count
            }
            try? outPipe.fileHandleForWriting.write(contentsOf: Data([0x0A]))
            try? outPipe.fileHandleForWriting.close()
        }

        XCTAssertThrowsError(try client.callRaw("speech.status"))
        // markClosed() must close stdinHandle synchronously so reading inPipe sees EOF immediately after the request line.
        let written = inPipe.fileHandleForReading.readDataToEndOfFile()
        XCTAssertFalse(written.isEmpty)
        XCTAssertThrowsError(try client.callRaw("speech.status")) { error in
            guard case RpcClientError.closed = error else {
                XCTFail("expected RpcClientError.closed, got \(error)")
                return
            }
        }
    }

    func testBrokenPipeWriteMarksClosedWithoutSigpipe() throws {
        let outPipe = Pipe()
        let inPipe = Pipe()
        let client = RpcClient(stdinHandle: inPipe.fileHandleForWriting, stdoutHandle: outPipe.fileHandleForReading)
        defer { client.close() }

        XCTAssertGreaterThan(Darwin.fcntl(inPipe.fileHandleForWriting.fileDescriptor, F_GETNOSIGPIPE), 0)
        try inPipe.fileHandleForReading.close()
        XCTAssertThrowsError(try client.callRaw("speech.status"))
        XCTAssertThrowsError(try client.callRaw("speech.status")) { error in
            guard case RpcClientError.closed = error else {
                XCTFail("expected RpcClientError.closed after broken pipe write, got \(error)")
                return
            }
        }
    }

    func testReaderSessionStateClearResetsDocumentStatePreservingPreferences() {
        let chunk = ReaderLoadResult(
            assetID: "sha256:clear-test",
            representation: "epub-text/2",
            representationID: "rep-clear",
            unit: 0,
            unitLabel: "Section 1",
            offset: 0,
            endOffset: 10,
            continuation: nil,
            endOfUnit: true,
            rangeStatus: "complete",
            rate: 300,
            units: [ContentUnit(index: 0, kind: "xhtml", member: "ch1.xhtml", textBytes: 10, pageLabel: nil)],
            text: "Calm text.",
            tokens: [
                ReaderToken(index: 0, kind: "word", text: "Calm", before: "C", focus: "a", after: "lm", unit: 0, offset: 0, pause: nil, dwellMs: 240, join: false, soft: false),
                ReaderToken(index: 1, kind: "word", text: "text.", before: "te", focus: "x", after: "t.", unit: 0, offset: 5, pause: "sentence", dwellMs: 480, join: false, soft: false),
            ],
            utterances: [
                ReaderUtterance(startIndex: 0, endIndex: 2, startUnit: 0, startOffset: 0, endUnit: 0, endOffset: 10, kind: "word", text: "Calm text."),
            ]
        )

        var state = ReaderSessionState()
        state.load(chunk)
        state.setMode(.speedRsvp)
        state.adjustRate(by: 125)
        let configuredRate = state.rateWpm
        state.togglePlay()
        XCTAssertTrue(state.advanceToken())
        XCTAssertNotNil(state.chunk)
        XCTAssertGreaterThan(state.tokenIndex, 0)

        state.clear()

        XCTAssertNil(state.chunk)
        XCTAssertNil(state.currentToken)
        XCTAssertEqual(state.tokenIndex, 0)
        XCTAssertFalse(state.isPlaying)
        XCTAssertEqual(state.rampStep, 0)
        XCTAssertEqual(state.mode, .speedRsvp)
        XCTAssertEqual(state.rateWpm, configuredRate)
    }
}

private extension Data {
    mutating func appendLE(_ value: UInt16) {
        var le = value.littleEndian
        Swift.withUnsafeBytes(of: &le) { append(contentsOf: $0) }
    }

    mutating func appendLE(_ value: UInt32) {
        var le = value.littleEndian
        Swift.withUnsafeBytes(of: &le) { append(contentsOf: $0) }
    }
}
