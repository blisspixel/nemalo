import AppKit
import NemaloCore
import SwiftUI

extension Color {
    init(nemaloHex hex: String) {
        if let rgb = ThemePaletteResolver.parseHex(hex) {
            self.init(
                red: Double(rgb.r) / 255.0,
                green: Double(rgb.g) / 255.0,
                blue: Double(rgb.b) / 255.0
            )
        } else {
            self = .primary
        }
    }
}

struct ContentView: View {
    @ObservedObject var vm: AppViewModel
    @Environment(\.colorScheme) private var colorScheme

    private var palette: ThemePalette {
        vm.activePalette(colorScheme: colorScheme)
    }

    var body: some View {
        Group {
            if vm.focusMode && vm.selectedSection == .reader {
                VStack(spacing: 0) {
                    statusBannerView
                    readerView
                }
            } else {
                NavigationSplitView {
                    sidebar
                } detail: {
                    detailContainer
                }
            }
        }
        .background(Color(nemaloHex: palette.surface))
        .preferredColorScheme(vm.preferredColorScheme)
        .onChange(of: vm.selectedSection) { _, next in
            if next != .reader {
                vm.stopPlayback()
            }
        }
    }

    private var sidebar: some View {
        VStack(alignment: .leading, spacing: 0) {
            List(SidebarSection.allCases, selection: $vm.selectedSection) { section in
                Label(section.rawValue, systemImage: section.systemImage)
                    .tag(section)
                    .accessibilityLabel(section.rawValue)
            }
            .listStyle(.sidebar)

            Divider()
            VStack(alignment: .leading, spacing: 8) {
                Button("Theme: \(vm.themeMode.capitalized)") {
                    vm.cycleTheme()
                }
                .accessibilityLabel("Cycle color theme")

                Text(vm.coreStatus)
                    .font(.caption)
                    .foregroundColor(Color(nemaloHex: palette.muted))
                    .lineLimit(3)
            }
            .padding(12)
        }
        .navigationSplitViewColumnWidth(min: 190, ideal: 220, max: 260)
    }

    @ViewBuilder
    private var statusBannerView: some View {
        if let notice = vm.previousBookmarkNotice {
            HStack {
                Text(notice).font(.callout)
                Spacer()
                Button("Dismiss previous bookmark notice") { vm.previousBookmarkNotice = nil }
            }
            .padding(10)
        }
        if let banner = vm.statusBanner {
            HStack(spacing: 10) {
                Text(banner)
                    .font(.callout)
                    .foregroundColor(Color(nemaloHex: vm.statusIsError ? palette.danger : palette.ink))
                Spacer()
                Button("Dismiss") { vm.statusBanner = nil }
                    .buttonStyle(.borderless)
            }
            .padding(.horizontal, 18)
            .padding(.vertical, 10)
            .background(Color(nemaloHex: palette.surfaceAlt))
            .overlay(Rectangle().frame(height: 1).foregroundColor(Color(nemaloHex: palette.border)), alignment: .bottom)
        }
    }

    private var detailContainer: some View {
        VStack(spacing: 0) {
            statusBannerView

            Group {
                switch vm.selectedSection {
                case .home:
                    homeView
                case .library:
                    libraryView
                case .reader:
                    readerView
                case .discover:
                    discoverView
                case .lists:
                    listsView
                case .health:
                    healthView
                }
            }
            .onChange(of: vm.selectedSection) { _, next in
                if next == .lists {
                    Task {
                        await vm.refreshReadingList()
                        await vm.refreshNotes()
                    }
                }
            }
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .background(Color(nemaloHex: palette.surface))
        }
    }

    // MARK: - Home

    private var homeView: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                VStack(alignment: .leading, spacing: 4) {
                    Text("Nemalo")
                        .font(.largeTitle.weight(.semibold))
                        .foregroundColor(Color(nemaloHex: palette.ink))
                    Text("Local-first library and calm distraction-free reader. Offline by default.")
                        .font(.subheadline)
                        .foregroundColor(Color(nemaloHex: palette.muted))
                }

                card {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Active Library").font(.headline)
                        HStack(spacing: 8) {
                            TextField("Choose or enter a local library folder...", text: $vm.libraryDraft)
                                .textFieldStyle(.roundedBorder)
                                .onSubmit { vm.openOrInitLibrary() }
                                .accessibilityLabel("Library directory path")
                            Button("Browse...") { vm.pickLibraryFolder() }
                            Button("Open / Initialize") { vm.openOrInitLibrary() }
                        }
                        Text("Active folder: " + (vm.libraryPath.isEmpty ? "None" : vm.libraryPath))
                            .font(.callout)
                        Text(vm.libraryStateSummary)
                            .font(.callout)
                            .foregroundColor(Color(nemaloHex: palette.muted))
                    }
                }

                card {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Environment & Protection").font(.headline)
                        Text(vm.doctorSummary)
                            .font(.callout)
                            .foregroundColor(Color(nemaloHex: palette.ink))
                        HStack(spacing: 10) {
                            badge(
                                vm.networkAllowed ? "Network: Enabled (Explicit)" : "Network: Offline",
                                borderHex: vm.networkAllowed ? palette.network : palette.border
                            )
                            badge(vm.speechBadgeText, borderHex: palette.border)
                        }
                    }
                }

                card {
                    VStack(alignment: .leading, spacing: 10) {
                        HStack {
                            VStack(alignment: .leading, spacing: 2) {
                                Text("Explicit Bookmarks").font(.headline)
                                Text("Only positions you explicitly save appear here. No reading history is tracked automatically.")
                                    .font(.caption)
                                    .foregroundColor(Color(nemaloHex: palette.muted))
                            }
                            Spacer()
                            Button(vm.bookmarksEnabled ? "Bookmarks Enabled" : "Enable Bookmarks") {
                                Task { await vm.enableBookmarks() }
                            }
                            .disabled(vm.bookmarksEnabled)
                        }
                        if vm.bookmarks.isEmpty {
                            Text("No saved bookmarks yet.")
                                .font(.callout)
                                .foregroundColor(Color(nemaloHex: palette.muted))
                        } else {
                            ForEach(vm.bookmarks) { bm in
                                HStack(spacing: 10) {
                                    Button {
                                        vm.resumeBookmark(assetID: bm.assetID)
                                    } label: {
                                        Text(bm.displaySummary)
                                            .font(.callout)
                                            .foregroundColor(Color(nemaloHex: palette.ink))
                                            .frame(maxWidth: .infinity, alignment: .leading)
                                    }
                                    .buttonStyle(.plain)

                                    Button("Resume") {
                                        vm.resumeBookmark(assetID: bm.assetID)
                                    }
                                    .controlSize(.small)

                                    Button("Delete") {
                                        Task { await vm.deleteBookmark(assetID: bm.assetID) }
                                    }
                                    .controlSize(.small)
                                }
                                .padding(.vertical, 3)
                            }
                        }
                    }
                }
            }
            .frame(maxWidth: 920, alignment: .leading)
            .padding(24)
        }
    }

    // MARK: - Library

    private var libraryView: some View {
        VStack(spacing: 14) {
            HStack(spacing: 8) {
                TextField("Filter holdings by title or search exact passages offline...", text: $vm.libraryQuery)
                    .textFieldStyle(.roundedBorder)
                    .onSubmit { Task { await vm.loadHoldings() } }
                    .accessibilityLabel("Library filter and passage search")
                Picker("Format", selection: $vm.formatFilter) {
                    ForEach(["all", "epub", "pdf", "mp3", "m4b", "m4a"], id: \.self) { fmt in
                        Text(fmt).tag(fmt)
                    }
                }
                .labelsHidden()
                .frame(width: 100)
                Button("Filter Library") { Task { await vm.loadHoldings() } }
                Button("Search Passages") { Task { await vm.searchPassages() } }
            }

            HStack(alignment: .top, spacing: 16) {
                VStack(spacing: 12) {
                    card {
                        List(vm.holdings, selection: Binding(
                            get: { vm.selectedHolding?.id },
                            set: { id in vm.selectHolding(vm.holdings.first { $0.id == id }) }
                        )) { item in
                            VStack(alignment: .leading, spacing: 2) {
                                Text(item.displayTitle).font(.headline)
                                Text(item.displayMeta).font(.caption).foregroundColor(Color(nemaloHex: palette.muted))
                            }
                            .padding(.vertical, 3)
                            .tag(item.id)
                        }
                        .frame(minHeight: 260)
                    }

                    if !vm.passageHits.isEmpty {
                        card {
                            VStack(alignment: .leading, spacing: 6) {
                                Text(vm.passageHeader).font(.headline)
                                ScrollView {
                                    VStack(alignment: .leading, spacing: 8) {
                                        ForEach(vm.passageHits) { hit in
                                            Button {
                                                vm.openSelection(assetID: hit.assetID, unit: hit.unit, offset: hit.start, cursor: hit.cursor)
                                            } label: {
                                                VStack(alignment: .leading, spacing: 2) {
                                                    Text(hit.displayHeader).font(.subheadline.weight(.semibold))
                                                    Text(hit.excerpt).font(.caption).foregroundColor(Color(nemaloHex: palette.muted))
                                                }
                                                .frame(maxWidth: .infinity, alignment: .leading)
                                                .padding(.vertical, 3)
                                            }
                                            .buttonStyle(.plain)
                                        }
                                    }
                                }
                                .frame(maxHeight: 160)
                            }
                        }
                    }
                }
                .frame(maxWidth: .infinity)

                card {
                    ScrollView {
                        VStack(alignment: .leading, spacing: 12) {
                            if let img = vm.coverImage {
                                Image(nsImage: img)
                                    .resizable()
                                    .scaledToFit()
                                    .frame(maxHeight: 220)
                                    .cornerRadius(6)
                                    .accessibilityLabel("Book cover artwork")
                            }
                            if let holding = vm.selectedHolding {
                                Text(holding.displayTitle).font(.title3.weight(.semibold))
                                Text(holding.displayMeta).font(.callout).foregroundColor(Color(nemaloHex: palette.muted))
                                if let reason = holding.reason, !reason.isEmpty {
                                    Text("Reason: \(reason)").font(.caption)
                                }
                                if !holding.isBuiltInReadable {
                                    Text("External/audio format: open verified copy externally or export a verified copy.")
                                        .font(.caption)
                                        .foregroundColor(Color(nemaloHex: palette.muted))
                                }
                                Text("Asset ID: \(holding.id)")
                                    .font(.caption2)
                                    .textSelection(.enabled)
                                    .foregroundColor(Color(nemaloHex: palette.muted))

                                Divider()
                                Button(holding.isBuiltInReadable ? "Open in Reader" : "Open in Reader (EPUB/PDF only)") {
                                    vm.openSelection(assetID: holding.id)
                                }
                                .disabled(!holding.isBuiltInReadable)
                                .frame(maxWidth: .infinity)
                                Button("Open Verified Copy Externally") {
                                    Task { await vm.openExternalCopy() }
                                }
                                .frame(maxWidth: .infinity)
                                Button("Export Verified Copy...") {
                                    Task { await vm.exportVerifiedCopy() }
                                }
                                .frame(maxWidth: .infinity)
                                Toggle("Verify package metadata (--package)", isOn: $vm.includePackageCitations)
                                Picker("Format", selection: $vm.citationFormat) {
                                    Text("CSL-JSON").tag("csl")
                                    Text("BibTeX").tag("bibtex")
                                    Text("RIS").tag("ris")
                                    Text("Summary").tag("summary")
                                }
                                .pickerStyle(.menu)
                                Button("Copy Citation") {
                                    Task { await vm.copyCitation(assetID: holding.id) }
                                }
                                .frame(maxWidth: .infinity)
                                if !vm.citationPackageSummary.isEmpty {
                                    Text(vm.citationPackageSummary)
                                        .font(.caption2)
                                        .foregroundColor(Color(nemaloHex: palette.muted))
                                }
                            } else {
                                Text("Select a holding to inspect metadata, cover artwork, or open in the reader.")
                                    .foregroundColor(Color(nemaloHex: palette.muted))
                            }
                        }
                    }
                }
                .frame(width: 280)
            }
        }
        .padding(24)
    }

    // MARK: - Reader

    private var readerView: some View {
        VStack(spacing: 12) {
            card {
                VStack(alignment: .leading, spacing: 8) {
                    HStack(spacing: 8) {
                        Button("Prev Ch") { Task { await vm.previousChapter() } }
                            .disabled(!vm.canGoPreviousChapter)
                            .accessibilityLabel("Previous chapter")
                        if vm.readerState.chunk != nil, !vm.navChoices.isEmpty {
                            Picker("Section", selection: Binding(
                                get: { vm.selectedNavIndex },
                                set: { idx in Task { await vm.selectNavChoice(at: idx) } }
                            )) {
                                ForEach(vm.navChoices) { choice in
                                    Text(choice.displayLabel).tag(choice.id)
                                }
                            }
                            .labelsHidden()
                            .accessibilityLabel("Chapter or table of contents picker")
                        } else {
                            Text("No book open").foregroundColor(Color(nemaloHex: palette.muted))
                            Spacer()
                        }
                        Button("Next Ch") { Task { await vm.nextChapter() } }
                            .disabled(!vm.canGoNextChapter)
                            .accessibilityLabel("Next chapter")

                        Picker("Mode", selection: Binding(
                            get: { vm.readerState.mode },
                            set: { vm.setReaderMode($0) }
                        )) {
                            ForEach(ReaderMode.allCases) { m in
                                Text(m.rawValue).tag(m)
                            }
                        }
                        .pickerStyle(.segmented)
                        .frame(maxWidth: 400)
                        .accessibilityLabel("Reading mode")

                        Button("Find") { vm.toggleFindBar() }
                        Button("Bookmark") { vm.saveBookmark() }
                            .disabled(!vm.canSaveBookmark)
                        Button("Cite") { Task { await vm.copyCitation(assetID: vm.readerState.chunk?.assetID) } }
                        Button(vm.focusMode ? "Exit Focus" : "Focus") { vm.toggleFocusMode() }
                    }

                    if !vm.bookmarkNotice.isEmpty {
                        Text(vm.bookmarkNotice).font(.callout)
                    }

                    HStack(spacing: 8) {
                        Button(vm.readerState.isPlaying ? "Pause" : "Play") { vm.togglePlayPause() }
                        Button("Prev Sentence") { vm.previousSentence() }
                        Button("Next Sentence") { vm.nextSentence() }
                        Divider().frame(height: 16)
                        Button("-25") { vm.adjustRate(by: -ReaderSessionState.coarseStep) }
                            .accessibilityLabel("Decrease reading rate by 25 WPM")
                        Button("-10") { vm.adjustRate(by: -ReaderSessionState.fineStep) }
                            .accessibilityLabel("Decrease reading rate by 10 WPM")
                        Text("\(vm.readerState.rateWpm) WPM")
                            .font(.callout.monospacedDigit().weight(.semibold))
                            .frame(minWidth: 74)
                        Button("+10") { vm.adjustRate(by: ReaderSessionState.fineStep) }
                            .accessibilityLabel("Increase reading rate by 10 WPM")
                        Button("+25") { vm.adjustRate(by: ReaderSessionState.coarseStep) }
                            .accessibilityLabel("Increase reading rate by 25 WPM")
                        Divider().frame(height: 16)
                        Button("A-") { vm.adjustFontSize(by: -2) }
                            .accessibilityLabel("Decrease font size")
                        Button("A+") { vm.adjustFontSize(by: 2) }
                            .accessibilityLabel("Increase font size")
                        Picker("Measure", selection: Binding(
                            get: { vm.columnMeasure },
                            set: { vm.setMeasure($0) }
                        )) {
                            ForEach(ColumnMeasure.allCases) { m in
                                Text(m.rawValue).tag(m)
                            }
                        }
                        .labelsHidden()
                        .frame(width: 140)
                        .accessibilityLabel("Column measure")
                        TextField("Optional bookmark note...", text: $vm.bookmarkNoteDraft)
                            .textFieldStyle(.roundedBorder)
                            .frame(width: 165)
                        Spacer()
                        if !readerNotice.isEmpty {
                            Text(readerNotice)
                                .font(.caption)
                                .foregroundColor(Color(nemaloHex: palette.readerAccent))
                        }
                    }
                }
            }

            if vm.showFindBar {
                card {
                    HStack(spacing: 8) {
                        TextField("Find exact case-sensitive text in this book...", text: $vm.findQuery)
                            .textFieldStyle(.roundedBorder)
                            .onSubmit { Task { await vm.findInBook() } }
                        Button("Locate") { Task { await vm.findInBook() } }
                        Button("Prev Match") { Task { await vm.previousMatch() } }
                            .disabled(vm.locateMatches.count < 2)
                        Button("Next Match") { Task { await vm.nextMatch() } }
                            .disabled(vm.locateMatches.count < 2)
                        Text(vm.findStatusText)
                            .font(.caption)
                            .foregroundColor(Color(nemaloHex: palette.muted))
                        Button("Close") { vm.showFindBar = false }
                    }
                }
            }

            if vm.readerState.mode == .speedRsvp {
                rsvpStage
            } else {
                proseSurface
            }

            HStack {
                Text(readerFooter)
                    .font(.caption)
                    .foregroundColor(Color(nemaloHex: palette.muted))
                Spacer()
                Button("Load Next Chunk") { Task { await vm.loadNextChunk() } }
                    .disabled((vm.readerState.chunk?.continuation ?? "").isEmpty)
            }
        }
        .padding(24)
        .onExitCommand {
            if vm.showFindBar {
                vm.showFindBar = false
            } else if vm.readerState.isPlaying {
                vm.stopPlayback()
            } else if vm.focusMode {
                vm.toggleFocusMode()
            }
        }
    }

    private var readerNotice: String {
        if vm.readerState.mode == .readAloud {
            if vm.readerState.isPlaying && !vm.activeSpokenWord.isEmpty {
                return "Read Aloud (synthesized): \"\(vm.activeSpokenWord)\""
            }
            return vm.readerState.isPlaying
                ? "Read Aloud (synthesized, offline)"
                : "Read Aloud paused (synthesized voice, offline)"
        }
        if vm.readerState.isSkimming {
            return "Skimming pace (>350 WPM): comprehension drops at high speeds."
        }
        return ""
    }

    private var readerFooter: String {
        guard let chunk = vm.readerState.chunk else {
            return "Open a holding from Library to start reading."
        }
        let shownTok = chunk.tokens.isEmpty ? 0 : min(vm.readerState.tokenIndex + 1, chunk.tokens.count)
        var line = "\(chunk.unitLabel)  |  token \(shownTok)/\(chunk.tokens.count)"
        if let tok = vm.readerState.currentToken {
            line += "  |  unit \(tok.unit + 1), offset \(tok.offset)"
        }
        return line
    }

    private var proseSurface: some View {
        ScrollViewReader { proxy in
            ScrollView {
                VStack(alignment: .leading, spacing: 14) {
                    if let chunk = vm.readerState.chunk {
                        let ranges = vm.readerState.paragraphRanges()
                        ForEach(Array(ranges.enumerated()), id: \.offset) { paraIdx, range in
                            Text(buildParagraphAttributedString(chunk, range: range))
                                .font(.system(size: vm.fontSize, design: .serif))
                                .lineSpacing(vm.fontSize * 0.55)
                                .textSelection(.enabled)
                                .frame(maxWidth: vm.columnMeasure.width, alignment: .leading)
                                .id(paraIdx)
                        }
                    } else {
                        Text("Open an EPUB or PDF from Library to begin reading.")
                            .foregroundColor(Color(nemaloHex: palette.muted))
                    }
                }
                .frame(maxWidth: .infinity)
                .padding(.vertical, 22)
                .padding(.horizontal, 24)
            }
            .onChange(of: vm.readerState.activeParagraphIndex) { _, activePara in
                if vm.readerState.mode == .guidedHighlight || vm.readerState.mode == .readAloud {
                    withAnimation(.easeInOut(duration: 0.25)) {
                        proxy.scrollTo(activePara, anchor: .center)
                    }
                }
            }
            .onChange(of: vm.scrollTrigger) { _, _ in
                let target = vm.readerState.activeParagraphIndex
                withAnimation(.easeInOut(duration: 0.2)) {
                    proxy.scrollTo(target, anchor: .center)
                }
            }
        }
    }

    private func buildParagraphAttributedString(_ chunk: ReaderLoadResult, range: Range<Int>) -> AttributedString {
        var result = AttributedString()
        let activeUtterance = vm.readerState.mode == .readAloud ? vm.readerState.currentUtterance : nil
        let inkColor = Color(nemaloHex: palette.ink)
        let mutedColor = Color(nemaloHex: palette.muted)
        let accentColor = Color(nemaloHex: palette.readerAccent)
        let highlightBg = Color(nemaloHex: palette.highlightBg)
        var first = true

        for i in range {
            let tok = chunk.tokens[i]
            if tok.kind == "break" {
                if tok.soft == true {
                    result.append(AttributedString("\n"))
                    first = true
                }
                continue
            }
            if !first && !(tok.join ?? false) {
                result.append(AttributedString(" "))
            }
            first = false

            let isGuided = vm.readerState.mode == .guidedHighlight && i == vm.readerState.tokenIndex
            let isAloud = activeUtterance != nil && i >= activeUtterance!.startIndex && i < activeUtterance!.endIndex

            var seg = AttributedString(tok.text)
            if tok.kind == "heading" {
                seg.font = .system(size: vm.fontSize * 1.15, weight: .semibold, design: .serif)
                seg.foregroundColor = (isGuided || isAloud) ? accentColor : inkColor
            } else if tok.kind == "gap" {
                seg.font = .system(size: vm.fontSize * 0.95, design: .serif).italic()
                seg.foregroundColor = (isGuided || isAloud) ? accentColor : mutedColor
            } else if isGuided || isAloud {
                seg.font = .system(size: vm.fontSize, weight: .semibold, design: .serif)
                seg.foregroundColor = accentColor
                seg.backgroundColor = highlightBg
            } else {
                seg.foregroundColor = inkColor
            }
            result.append(seg)
        }
        return result
    }

    // Pixel-pinned true-center ORP stage: left and right wings have identical
    // infinite width so the focal character stays locked at exact x = 50%.
    private var rsvpStage: some View {
        VStack {
            Spacer()
            card {
                VStack(spacing: 16) {
                    Text("|")
                        .font(.callout.weight(.semibold))
                        .foregroundColor(Color(nemaloHex: palette.muted))
                        .accessibilityHidden(true)
                    rsvpPinnedRow
                        .accessibilityElement(children: .ignore)
                        .accessibilityLabel("Current RSVP word")
                        .accessibilityValue(vm.readerState.currentToken?.text ?? "End of chunk")
                    Text("|")
                        .font(.callout.weight(.semibold))
                        .foregroundColor(Color(nemaloHex: palette.muted))
                        .accessibilityHidden(true)
                    Text(
                        vm.readerState.isPlaying
                            ? "\(vm.readerState.rateWpm) WPM  |  Press Pause to hold position"
                            : "Paused  |  Press Play to resume with a gentle 4-word ramp-up"
                    )
                    .font(.callout)
                    .foregroundColor(Color(nemaloHex: palette.muted))
                }
                .padding(.horizontal, 28)
                .padding(.vertical, 32)
            }
            .frame(width: 680)
            Spacer()
        }
        .frame(maxWidth: .infinity, maxHeight: .infinity)
    }

    @ViewBuilder
    private var rsvpPinnedRow: some View {
        if let tok = vm.readerState.currentToken {
            if tok.kind == "word", let focus = tok.focus, !focus.isEmpty {
                HStack(spacing: 0) {
                    Text(tok.before ?? "")
                        .font(.system(size: 44, design: .serif))
                        .foregroundColor(Color(nemaloHex: palette.ink))
                        .lineLimit(1)
                        .minimumScaleFactor(0.6)
                        .frame(maxWidth: .infinity, alignment: .trailing)
                    Text(focus)
                        .font(.system(size: 44, weight: .bold, design: .serif))
                        .foregroundColor(Color(nemaloHex: palette.readerAccent))
                        .lineLimit(1)
                    Text(tok.after ?? "")
                        .font(.system(size: 44, design: .serif))
                        .foregroundColor(Color(nemaloHex: palette.ink))
                        .lineLimit(1)
                        .minimumScaleFactor(0.6)
                        .frame(maxWidth: .infinity, alignment: .leading)
                }
            } else {
                Text(tok.text)
                    .font(.system(size: 38, weight: .bold, design: .serif))
                    .foregroundColor(Color(nemaloHex: palette.readerAccent))
            }
        } else {
            Text("End of chunk")
                .font(.system(size: 36, design: .serif))
                .foregroundColor(Color(nemaloHex: palette.muted))
        }
    }

    // MARK: - Discover & Intake

    private var discoverView: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                card {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Local File Intake (Offline, Preview First)").font(.headline)
                        Text("Nemalo preserves your original source files and requires an explicit plan preview before importing.")
                            .font(.callout)
                            .foregroundColor(Color(nemaloHex: palette.muted))
                        HStack(spacing: 8) {
                            TextField("Select a local EPUB, PDF, MP3, M4B, M4A file or intake packet directory...", text: $vm.importSourcePath)
                                .textFieldStyle(.roundedBorder)
                                .onChange(of: vm.importSourcePath) { _, _ in
                                    vm.pendingImportPlan = nil
                                    vm.pendingImportSource = nil
                                }
                            Button("Pick File...") { vm.pickImportFile() }
                            Button("Preview Plan") { Task { await vm.previewImport() } }
                            Button("Apply Plan") { Task { await vm.applyImport() } }
                                .disabled(vm.pendingImportPlan == nil)
                        }
                        if !vm.importPreviewText.isEmpty {
                            Text(vm.importPreviewText).font(.callout)
                        }
                    }
                }

                card {
                    VStack(alignment: .leading, spacing: 12) {
                        HStack {
                            VStack(alignment: .leading, spacing: 2) {
                                Text("Catalog Discovery & Evaluation").font(.headline)
                                Text("Network providers stay disabled until you explicitly switch Allow Network on.")
                                    .font(.caption)
                                    .foregroundColor(Color(nemaloHex: palette.muted))
                            }
                            Spacer()
                            Toggle("Allow Network", isOn: Binding(
                                get: { vm.networkAllowed },
                                set: { enabled in Task { await vm.startCore(allowNetwork: enabled) } }
                            ))
                            .toggleStyle(.switch)
                        }

                        HStack(spacing: 8) {
                            Picker("Source", selection: $vm.discoverSource) {
                                Text("Open Library").tag("openlibrary")
                                Text("Internet Archive").tag("archive")
                                Text("OpenAlex").tag("openalex")
                                Text("LibriVox").tag("librivox")
                                Text("Europe PMC").tag("europepmc")
                                Text("Project Gutenberg").tag("gutenberg")
                            }
                            .labelsHidden()
                            .frame(width: 180)
                            TextField("Search title, author, or topic...", text: $vm.discoverQuery)
                                .textFieldStyle(.roundedBorder)
                                .onSubmit { Task { await vm.searchDiscovery() } }
                            Button("Search") { Task { await vm.searchDiscovery() } }
                        }

                        ForEach(vm.discoverResults) { rec in
                            Button {
                                vm.evaluateID = rec.id
                            } label: {
                                VStack(alignment: .leading, spacing: 2) {
                                    Text(rec.title).font(.subheadline.weight(.semibold))
                                    Text(rec.displaySubtitle).font(.caption).foregroundColor(Color(nemaloHex: palette.muted))
                                    Text(rec.id).font(.caption2).foregroundColor(Color(nemaloHex: palette.muted))
                                }
                                .frame(maxWidth: .infinity, alignment: .leading)
                                .padding(.vertical, 4)
                            }
                            .buttonStyle(.plain)
                            Divider()
                        }

                        HStack(spacing: 8) {
                            TextField("Source ID to evaluate (e.g. archive:..., openlibrary:OL...W, gutenberg:1342, arxiv:..., oapen:...)", text: $vm.evaluateID)
                                .textFieldStyle(.roundedBorder)
                                .onSubmit { Task { await vm.evaluateSource() } }
                            Button("Evaluate Source") { Task { await vm.evaluateSource() } }
                        }
                        if !vm.evaluationSummary.isEmpty {
                            Text(vm.evaluationSummary).font(.callout)
                        }
                        if !vm.editions.isEmpty {
                            ForEach(vm.editions) { ed in
                                Button {
                                    vm.evaluateID = ed.targetID
                                    Task { await vm.evaluateSource() }
                                } label: {
                                    HStack {
                                        Text(ed.displaySummary)
                                            .font(.callout)
                                            .foregroundColor(Color(nemaloHex: palette.accent))
                                        Spacer()
                                    }
                                    .padding(.vertical, 2)
                                }
                                .buttonStyle(.plain)
                            }
                        }
                        if !vm.offeredFiles.isEmpty {
                            ForEach(vm.offeredFiles) { file in
                                Button {
                                    vm.selectedOfferedFile = file
                                } label: {
                                    HStack {
                                        Text(file.displaySummary)
                                            .font(.callout)
                                            .foregroundColor(Color(nemaloHex: vm.selectedOfferedFile?.id == file.id ? palette.accent : palette.ink))
                                        Spacer()
                                    }
                                    .padding(.vertical, 2)
                                }
                                .buttonStyle(.plain)
                            }
                            if vm.offeredFiles.contains(where: \.canAcquire) {
                                HStack(spacing: 8) {
                                    TextField("Explicit intake destination folder...", text: $vm.acquireOutputDir)
                                        .textFieldStyle(.roundedBorder)
                                    Button("Pick Folder...") { vm.pickAcquireOutputFolder() }
                                    Button("Acquire Selected File") { Task { await vm.acquireSelectedFile() } }
                                        .disabled(vm.selectedOfferedFile?.canAcquire != true)
                                }
                            }
                        }
                    }
                }
            }
            .frame(maxWidth: 920, alignment: .leading)
            .padding(24)
        }
    }

    // MARK: - Lists & Notes

    private var listsView: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                card {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Local Reading List (Outside .nemalo/)").font(.headline)
                        Text("Distinguishes offline read_offline holdings from open_in_provider links without patron credentials.")
                            .font(.caption)
                            .foregroundColor(Color(nemaloHex: palette.muted))
                        HStack(spacing: 8) {
                            TextField("Path to reading-list.json...", text: $vm.readingListPath)
                                .textFieldStyle(.roundedBorder)
                                .onChange(of: vm.readingListPath) { _, _ in
                                    vm.onReadingListPathChanged()
                                }
                            Button("Load List") { Task { await vm.refreshReadingList() } }
                        }
                        HStack(spacing: 8) {
                            TextField("Title...", text: $vm.readingListTitle)
                                .textFieldStyle(.roundedBorder)
                            Picker("Provider", selection: $vm.readingListProvider) {
                                Text("libby").tag("libby")
                                Text("palace").tag("palace")
                                Text("catalog").tag("library_catalog")
                            }
                            .labelsHidden()
                            .frame(width: 110)
                            TextField("https://share.libbyapp.com/title/...", text: $vm.readingListURL)
                                .textFieldStyle(.roundedBorder)
                            Button("Add Link") { Task { await vm.addReadingListEntry() } }
                        }
                        if vm.readingListEntries.isEmpty {
                            Text("No reading list entries yet.").font(.callout).foregroundColor(Color(nemaloHex: palette.muted))
                        } else {
                            ForEach(vm.readingListEntries) { item in
                                HStack(spacing: 8) {
                                    Text(item.displaySummary).font(.callout).frame(maxWidth: .infinity, alignment: .leading)
                                    Button("Preview Open") { Task { await vm.previewOpenReadingList(id: item.entry.id) } }
                                        .controlSize(.small)
                                    Button("Remove") { Task { await vm.removeReadingListEntry(id: item.entry.id) } }
                                        .controlSize(.small)
                                }
                                Divider()
                            }
                        }
                        if vm.pendingOpenEntryID != nil || !vm.readingListOpenTarget.isEmpty {
                            HStack(spacing: 8) {
                                Text(vm.readingListOpenTarget).font(.caption).foregroundColor(Color(nemaloHex: palette.muted))
                                Spacer()
                                if vm.pendingOpenEntryID != nil {
                                    Button("Confirm Open") { Task { await vm.confirmOpenReadingList() } }
                                }
                            }
                        }
                    }
                }

                card {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Exported Reading Notes (Libby / KOReader / Portable JSON)").font(.headline)
                        Text("Stored outside .nemalo/. Links only on corroborated ISBN/DOI identity; unmatched notes stay readable with undo per batch.")
                            .font(.caption)
                            .foregroundColor(Color(nemaloHex: palette.muted))
                        HStack(spacing: 8) {
                            TextField("Path to reading-notes.json...", text: $vm.notesStorePath)
                                .textFieldStyle(.roundedBorder)
                                .onChange(of: vm.notesStorePath) { _, _ in
                                    vm.onNotesStorePathChanged()
                                }
                            Button("Load Notes") { Task { await vm.refreshNotes() } }
                        }
                        HStack(spacing: 8) {
                            TextField("Select exported JSON file...", text: $vm.notesInputPath)
                                .textFieldStyle(.roundedBorder)
                                .onChange(of: vm.notesInputPath) { _, _ in
                                    vm.pendingNotesImportPlan = nil
                                    vm.pendingNotesImportInput = nil
                                }
                            Button("Pick Export...") { vm.pickNotesInputFile() }
                            Button("Preview Import") { Task { await vm.previewImportNotes() } }
                            Button("Confirm Import") { Task { await vm.applyImportNotes() } }
                                .disabled(vm.pendingNotesImportPlan == nil)
                        }
                        if !vm.notesPreviewText.isEmpty {
                            Text(vm.notesPreviewText).font(.caption).foregroundColor(Color(nemaloHex: palette.muted))
                        }
                        if vm.notesBatches.isEmpty {
                            Text("No imported note batches yet.").font(.callout).foregroundColor(Color(nemaloHex: palette.muted))
                        } else {
                            ForEach(vm.notesBatches) { b in
                                HStack(spacing: 8) {
                                    Text(b.displaySummary).font(.callout).frame(maxWidth: .infinity, alignment: .leading)
                                    Button("Undo Batch") { Task { await vm.removeNotesBatch(id: b.batch.batchID) } }
                                        .controlSize(.small)
                                }
                                Divider()
                            }
                        }
                    }
                }
            }
            .frame(maxWidth: 920, alignment: .leading)
            .padding(24)
        }
    }

    // MARK: - Jobs & Health

    private var healthView: some View {
        ScrollView {
            VStack(alignment: .leading, spacing: 18) {
                card {
                    VStack(alignment: .leading, spacing: 10) {
                        HStack(spacing: 10) {
                            Button("Verify Library Integrity") { Task { await vm.runLibraryCheck() } }
                            Button("Refresh Jobs Snapshot") { Task { await vm.refreshJobs() } }
                            Button("Refresh Diagnostics") { Task { await vm.refreshDoctor(showNotice: true) } }
                        }
                        Text(vm.libraryCheckOutput).font(.callout)
                    }
                }

                card {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Journal Capacity & Lossless Compaction").font(.headline)
                        if vm.journals.isEmpty {
                            Text("Open a library to inspect journal capacity.").font(.callout).foregroundColor(Color(nemaloHex: palette.muted))
                        } else {
                            ForEach(vm.journals) { j in
                                Text(j.displaySummary).font(.caption)
                            }
                        }
                        HStack(spacing: 10) {
                            Button("Preview Compaction") { Task { await vm.previewCompact() } }
                            Button("Apply Compaction (Schema v2)") { Task { await vm.applyCompact() } }
                                .disabled(vm.pendingCompactPlan == nil)
                        }
                        Text(vm.compactPreviewText).font(.caption).foregroundColor(Color(nemaloHex: palette.muted))
                    }
                }

                card {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Evidence Reference Check (versions 1, 2 and 3)").font(.headline)
                        HStack(spacing: 8) {
                            TextField("Paste evidence reference token...", text: $vm.evidenceToken)
                                .textFieldStyle(.roundedBorder)
                            Button("Verify Token") { Task { await vm.verifyEvidenceToken() } }
                        }
                        if !vm.evidenceCheckOutput.isEmpty {
                            Text(vm.evidenceCheckOutput).font(.caption)
                        }
                    }
                }

                card {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Tool & Security Capabilities").font(.headline)
                        Text(vm.doctorSignaturesSummary)
                            .font(.callout)
                            .foregroundColor(Color(nemaloHex: palette.muted))
                        if vm.doctorCapabilities.isEmpty {
                            Text("No capability report loaded yet.")
                                .font(.callout)
                                .foregroundColor(Color(nemaloHex: palette.muted))
                        } else {
                            ForEach(vm.doctorCapabilities) { cap in
                                Text(cap.displaySummary)
                                    .font(.caption)
                                    .foregroundColor(Color(nemaloHex: palette.ink))
                                Divider()
                            }
                        }
                    }
                }

                card {
                    VStack(alignment: .leading, spacing: 10) {
                        Text("Recorded Jobs").font(.headline)
                        if vm.jobs.isEmpty {
                            Text("No recorded jobs yet.").font(.callout).foregroundColor(Color(nemaloHex: palette.muted))
                        } else {
                            ForEach(vm.jobs) { job in
                                Text(job.displaySummary).font(.callout)
                                Divider()
                            }
                        }
                    }
                }
            }
            .frame(maxWidth: 920, alignment: .leading)
            .padding(24)
        }
    }

    // MARK: - Helpers

    private func card<Content: View>(@ViewBuilder _ content: () -> Content) -> some View {
        content()
            .padding(16)
            .background(Color(nemaloHex: palette.surfaceAlt))
            .overlay(
                RoundedRectangle(cornerRadius: 8)
                    .stroke(Color(nemaloHex: palette.border), lineWidth: 1)
            )
            .cornerRadius(8)
    }

    private func badge(_ text: String, borderHex: String) -> some View {
        Text(text)
            .font(.caption)
            .foregroundColor(Color(nemaloHex: palette.ink))
            .padding(.horizontal, 10)
            .padding(.vertical, 5)
            .overlay(
                RoundedRectangle(cornerRadius: 5)
                    .stroke(Color(nemaloHex: borderHex), lineWidth: 1)
            )
    }
}
