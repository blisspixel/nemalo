import Foundation

/// Stores explicit user UI preferences locally (theme mode, typography size,
/// column measure, preferred WPM, and last selected library folder). Never
/// stores reading history, open book state, or playback progress.
public struct DesktopPreferences: Codable, Equatable, Sendable {
    public var themeMode: String
    public var fontSize: Double
    public var measureIndex: Int
    public var rateWpm: Int
    public var lastLibraryPath: String?

    public init(
        themeMode: String = "system",
        fontSize: Double = 20.0,
        measureIndex: Int = 1,
        rateWpm: Int = ReaderSessionState.defaultRate,
        lastLibraryPath: String? = nil
    ) {
        self.themeMode = themeMode
        self.fontSize = fontSize
        self.measureIndex = measureIndex
        self.rateWpm = rateWpm
        self.lastLibraryPath = lastLibraryPath
    }

    enum CodingKeys: String, CodingKey {
        case themeMode = "theme_mode"
        case fontSize = "font_size"
        case measureIndex = "measure_index"
        case rateWpm = "rate_wpm"
        case lastLibraryPath = "last_library_path"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.themeMode = (try? c.decode(String.self, forKey: .themeMode)) ?? "system"
        self.fontSize = (try? c.decode(Double.self, forKey: .fontSize)) ?? 20.0
        self.measureIndex = (try? c.decode(Int.self, forKey: .measureIndex)) ?? 1
        self.rateWpm = (try? c.decode(Int.self, forKey: .rateWpm)) ?? ReaderSessionState.defaultRate
        self.lastLibraryPath = try? c.decodeIfPresent(String.self, forKey: .lastLibraryPath)
    }

    public func sanitized() -> DesktopPreferences {
        let trimmedLib = lastLibraryPath?.trimmingCharacters(in: .whitespacesAndNewlines)
        return DesktopPreferences(
            themeMode: ThemePaletteResolver.normalizeMode(themeMode),
            fontSize: min(34.0, max(14.0, fontSize)),
            measureIndex: min(2, max(0, measureIndex)),
            rateWpm: min(ReaderSessionState.maxRate, max(ReaderSessionState.minRate, rateWpm)),
            lastLibraryPath: (trimmedLib?.isEmpty == false) ? trimmedLib : nil
        )
    }

    public static func defaultURL() -> URL {
        let base = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first
            ?? FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent("Library/Application Support")
        return base.appendingPathComponent("nemalo", isDirectory: true)
            .appendingPathComponent("desktop-prefs.json")
    }

    private static func legacyURL() -> URL {
        let base = FileManager.default.urls(for: .applicationSupportDirectory, in: .userDomainMask).first
            ?? FileManager.default.homeDirectoryForCurrentUser.appendingPathComponent("Library/Application Support")
        return base.appendingPathComponent("Nemalo", isDirectory: true)
            .appendingPathComponent("desktop-prefs.json")
    }

    public static func load(from url: URL? = nil) -> DesktopPreferences {
        let candidates: [URL] = url.map { [$0] } ?? [defaultURL(), legacyURL()]
        for target in candidates {
            if let data = try? Data(contentsOf: target),
               let decoded = try? JSONDecoder().decode(DesktopPreferences.self, from: data) {
                return decoded.sanitized()
            }
        }
        return DesktopPreferences()
    }

    public func save(to url: URL? = nil) {
        let target = url ?? Self.defaultURL()
        let clean = sanitized()
        do {
            try FileManager.default.createDirectory(at: target.deletingLastPathComponent(), withIntermediateDirectories: true)
            let encoder = JSONEncoder()
            encoder.outputFormatting = [.prettyPrinted, .sortedKeys]
            let data = try encoder.encode(clean)
            try data.write(to: target, options: .atomic)
        } catch {
            // Preference persistence is best-effort and never blocks reading.
        }
    }
}
