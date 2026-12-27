import Foundation

public enum ReaderMode: String, CaseIterable, Identifiable, Sendable {
    case pages = "Pages"
    case guidedHighlight = "Guided Highlight"
    case speedRsvp = "Speed RSVP"
    case readAloud = "Read Aloud"

    public var id: String { rawValue }
}

/// Pure reader pacing and mode state machine shared by the macOS app and tests.
/// Mirrors internal/reader invariants: paused start, 4-word unpause ramp-up,
/// fine 10-WPM and coarse 25-WPM steps, honest skimming notice above 350 WPM,
/// and zero covert reading history.
public struct ReaderSessionState: Sendable {
    public static let defaultRate = 250
    public static let minRate = 100
    public static let maxRate = 1000
    public static let coarseStep = 25
    public static let fineStep = 10
    public static let skimRate = 350

    private static let rampFactors: [Double] = [1.40, 1.25, 1.12, 1.05]

    public private(set) var chunk: ReaderLoadResult?
    public private(set) var mode: ReaderMode = .pages
    public private(set) var tokenIndex: Int = 0
    public private(set) var rateWpm: Int = defaultRate
    public private(set) var isPlaying: Bool = false
    public private(set) var rampStep: Int = 0

    public init() {}

    public var isSkimming: Bool {
        rateWpm > Self.skimRate && (mode == .guidedHighlight || mode == .speedRsvp)
    }

    public var totalParagraphs: Int {
        guard let chunk = chunk, !chunk.tokens.isEmpty else { return 0 }
        var count = 0
        var hasTokens = false
        for tok in chunk.tokens {
            if tok.kind == "break" && tok.soft != true {
                if hasTokens {
                    count += 1
                    hasTokens = false
                }
            } else if tok.kind != "break" {
                hasTokens = true
            }
        }
        return hasTokens ? count + 1 : count
    }

    public var activeParagraphIndex: Int {
        guard let chunk = chunk, !chunk.tokens.isEmpty else { return 0 }
        var para = 0
        var hasTokens = false
        let limit = min(tokenIndex, chunk.tokens.count - 1)
        if limit < 0 { return 0 }
        for i in 0...limit {
            if chunk.tokens[i].kind == "break" && chunk.tokens[i].soft != true {
                if hasTokens {
                    para += 1
                    hasTokens = false
                }
            } else if chunk.tokens[i].kind != "break" {
                hasTokens = true
            }
        }
        return para
    }

    public func paragraphRanges() -> [Range<Int>] {
        guard let chunk = chunk, !chunk.tokens.isEmpty else { return [] }
        var ranges: [Range<Int>] = []
        var start: Int? = nil
        for i in 0..<chunk.tokens.count {
            if chunk.tokens[i].kind == "break" && chunk.tokens[i].soft != true {
                if let s = start {
                    ranges.append(s..<i)
                    start = nil
                }
            } else if start == nil && chunk.tokens[i].kind != "break" {
                start = i
            }
        }
        if let s = start {
            ranges.append(s..<chunk.tokens.count)
        }
        return ranges
    }

    public mutating func jumpToOffset(unit: Int, offset: Int) {
        guard let chunk = chunk else { return }
        var fallback: Int?
        for (i, tok) in chunk.tokens.enumerated() where tok.kind != "break" && tok.unit == unit && tok.offset >= offset {
            if tok.kind == "word" {
                tokenIndex = i
                return
            }
            if fallback == nil {
                fallback = i
            }
        }
        if let idx = fallback {
            tokenIndex = idx
        }
    }

    public var currentToken: ReaderToken? {
        guard let chunk = chunk, tokenIndex >= 0, tokenIndex < chunk.tokens.count else {
            return nil
        }
        return chunk.tokens[tokenIndex]
    }

    public var currentUtterance: ReaderUtterance? {
        guard let chunk = chunk, !chunk.utterances.isEmpty else {
            return nil
        }
        for u in chunk.utterances where tokenIndex >= u.startIndex && tokenIndex < u.endIndex {
            return u
        }
        return nil
    }

    public mutating func load(_ newChunk: ReaderLoadResult) {
        chunk = newChunk
        let desired = newChunk.rate > 0 ? newChunk.rate : Self.defaultRate
        rateWpm = min(Self.maxRate, max(Self.minRate, desired))
        isPlaying = false
        rampStep = 0
        tokenIndex = nextDisplayableIndex(from: 0)
    }

    public mutating func clear() {
        chunk = nil
        tokenIndex = 0
        isPlaying = false
        rampStep = 0
    }

    public mutating func setMode(_ newMode: ReaderMode) {
        guard mode != newMode else { return }
        mode = newMode
        isPlaying = false
        rampStep = 0
        if chunk != nil {
            tokenIndex = nextDisplayableIndex(from: tokenIndex)
        }
    }

    public mutating func togglePlay() {
        guard mode != .pages, let chunk = chunk, !chunk.tokens.isEmpty else {
            isPlaying = false
            return
        }
        isPlaying.toggle()
        if isPlaying {
            rampStep = 0
        }
    }

    public mutating func pause() {
        isPlaying = false
    }

    public mutating func adjustRate(by delta: Int) {
        rateWpm = min(Self.maxRate, max(Self.minRate, rateWpm + delta))
    }

    public func currentDwellSeconds() -> TimeInterval {
        guard let tok = currentToken else { return 0.24 }
        var ms = computeBaseDwellMs(tok)
        if tok.kind == "word" && rampStep >= 0 && rampStep < Self.rampFactors.count {
            ms *= Self.rampFactors[rampStep]
        }
        return min(60.0, max(1.0, ms.rounded()) / 1000.0)
    }

    @discardableResult
    public mutating func advanceToken() -> Bool {
        guard let chunk = chunk, tokenIndex < chunk.tokens.count else {
            isPlaying = false
            return false
        }
        if chunk.tokens[tokenIndex].kind == "word" && rampStep < Self.rampFactors.count {
            rampStep += 1
        }
        let next = nextDisplayableIndex(from: tokenIndex + 1)
        if next >= chunk.tokens.count {
            isPlaying = false
            return false
        }
        tokenIndex = next
        return true
    }

    @discardableResult
    public mutating func previousSentence() -> Bool {
        guard let chunk = chunk, !chunk.utterances.isEmpty else { return false }
        for u in chunk.utterances.reversed() where u.startIndex < tokenIndex && u.startIndex >= 0 && u.startIndex < chunk.tokens.count {
            tokenIndex = u.startIndex
            return true
        }
        let first = chunk.utterances[0].startIndex
        if first >= 0 && first < chunk.tokens.count {
            tokenIndex = first
        }
        return false
    }

    @discardableResult
    public mutating func nextSentence() -> Bool {
        guard let chunk = chunk, !chunk.utterances.isEmpty else { return false }
        for u in chunk.utterances where u.startIndex > tokenIndex && u.startIndex >= 0 && u.startIndex < chunk.tokens.count {
            tokenIndex = u.startIndex
            return true
        }
        isPlaying = false
        return false
    }

    private func nextDisplayableIndex(from start: Int) -> Int {
        guard let chunk = chunk else { return 0 }
        var idx = max(0, start)
        while idx < chunk.tokens.count && chunk.tokens[idx].kind == "break" {
            idx += 1
        }
        return idx
    }

    private func computeBaseDwellMs(_ tok: ReaderToken) -> Double {
        let loadedRate = (chunk?.rate ?? 0) > 0 ? chunk!.rate : Self.defaultRate
        let scaled = Double(tok.dwellMs) * Double(loadedRate) / Double(rateWpm)
        if tok.kind == "heading" || tok.kind == "gap" {
            return max(750.0, scaled)
        }
        return max(10.0, scaled)
    }
}
