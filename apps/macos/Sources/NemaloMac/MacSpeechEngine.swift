import AVFoundation
import Foundation

/// Offline macOS Read Aloud synthesizer backed by AVSpeechSynthesizer with live
/// word-boundary callbacks. Never makes network calls, never records playback
/// history, and cancels immediately on pause, navigation, or window close.
public final class MacSpeechEngine: NSObject, AVSpeechSynthesizerDelegate, @unchecked Sendable {
    private let synthesizer = AVSpeechSynthesizer()
    private let lock = NSLock()
    private var continuation: CheckedContinuation<Bool, Never>?
    private var activeUtterance: AVSpeechUtterance?
    private var activeSanitizedText: String = ""

    public var onWordBoundary: (@Sendable (NSRange, String) -> Void)?

    public override init() {
        super.init()
        synthesizer.delegate = self
    }

    public var isAvailable: Bool {
        !AVSpeechSynthesisVoice.speechVoices().isEmpty
    }

    public var activeVoiceName: String {
        AVSpeechSynthesisVoice(language: Locale.current.identifier)?.name
            ?? AVSpeechSynthesisVoice.speechVoices().first?.name
            ?? "System default"
    }

    public func speakUtterance(_ text: String, rateWpm: Int) async -> Bool {
        stop()

        let sanitized = Self.sanitize(text)
        guard !sanitized.isEmpty else { return true }

        let utterance = AVSpeechUtterance(string: sanitized)
        let ratio = Float(rateWpm) / 200.0
        let mapped = AVSpeechUtteranceDefaultSpeechRate * ratio
        utterance.rate = min(AVSpeechUtteranceMaximumSpeechRate, max(AVSpeechUtteranceMinimumSpeechRate, mapped))

        return await withTaskCancellationHandler {
            await withCheckedContinuation { (cont: CheckedContinuation<Bool, Never>) in
                lock.lock()
                if Task.isCancelled {
                    lock.unlock()
                    cont.resume(returning: false)
                    return
                }
                if let prev = continuation {
                    continuation = nil
                    activeUtterance = nil
                    lock.unlock()
                    prev.resume(returning: false)
                    lock.lock()
                }
                continuation = cont
                activeUtterance = utterance
                activeSanitizedText = sanitized
                lock.unlock()
                synthesizer.speak(utterance)
                lock.lock()
                let cancelled = (activeUtterance !== utterance)
                lock.unlock()
                if cancelled {
                    synthesizer.stopSpeaking(at: .immediate)
                }
            }
        } onCancel: {
            self.stop()
        }
    }

    public func stop() {
        synthesizer.stopSpeaking(at: .immediate)
        resolveContinuation(false, for: nil)
    }

    public func speechSynthesizer(
        _ synthesizer: AVSpeechSynthesizer,
        willSpeakRangeOfSpeechString characterRange: NSRange,
        utterance: AVSpeechUtterance
    ) {
        lock.lock()
        let matches = (activeUtterance === utterance)
        let text = activeSanitizedText
        lock.unlock()
        if matches {
            onWordBoundary?(characterRange, text)
        }
    }

    public func speechSynthesizer(_ synthesizer: AVSpeechSynthesizer, didFinish utterance: AVSpeechUtterance) {
        resolveContinuation(true, for: utterance)
    }

    public func speechSynthesizer(_ synthesizer: AVSpeechSynthesizer, didCancel utterance: AVSpeechUtterance) {
        resolveContinuation(false, for: utterance)
    }

    private func resolveContinuation(_ finishedNormally: Bool, for utterance: AVSpeechUtterance?) {
        lock.lock()
        if let u = utterance, activeUtterance !== u {
            lock.unlock()
            return
        }
        let cont = continuation
        continuation = nil
        activeUtterance = nil
        activeSanitizedText = ""
        lock.unlock()
        cont?.resume(returning: finishedNormally)
    }

    private static func sanitize(_ raw: String) -> String {
        var out = String()
        out.reserveCapacity(min(raw.count, 4096))
        var pendingSpace = false
        for scalar in raw.unicodeScalars {
            let v = scalar.value
            if v == 0 || (v < 0x20 && v != 0x09 && v != 0x0A && v != 0x0D) || v == 0x7F ||
                (v >= 0x80 && v <= 0x9F) ||
                v == 0x200E || v == 0x200F || v == 0x061C || v == 0xFEFF ||
                (v >= 0x202A && v <= 0x202E) || (v >= 0x2066 && v <= 0x2069) {
                continue
            }
            if v == 0x20 || v == 0x09 || v == 0x0A || v == 0x0D || v == 0x2028 || v == 0x2029 {
                if !out.isEmpty {
                    pendingSpace = true
                }
                continue
            }
            let addLen = (pendingSpace ? 1 : 0) + scalar.utf8.count
            if out.utf8.count + addLen > 4096 {
                break
            }
            if pendingSpace {
                out.append(" ")
                pendingSpace = false
            }
            out.unicodeScalars.append(scalar)
        }
        return out
    }
}
