import AVFoundation
import Foundation

/// Offline macOS Read Aloud synthesizer backed by AVSpeechSynthesizer with live
/// word-boundary callbacks. Never makes network calls, never records playback
/// history, and cancels immediately on pause, navigation, or window close.
public final class MacSpeechEngine: NSObject, AVSpeechSynthesizerDelegate, @unchecked Sendable {
    private let synthesizer = AVSpeechSynthesizer()
    private let lock = NSLock()
    private var continuation: CheckedContinuation<Bool, Never>?

    public var onWordBoundary: (@Sendable (NSRange) -> Void)?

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

        let trimmed = String(text.trimmingCharacters(in: .whitespacesAndNewlines).prefix(4096))
        guard !trimmed.isEmpty else { return true }

        let utterance = AVSpeechUtterance(string: trimmed)
        let ratio = Float(rateWpm) / 200.0
        let mapped = AVSpeechUtteranceDefaultSpeechRate * ratio
        utterance.rate = min(AVSpeechUtteranceMaximumSpeechRate, max(AVSpeechUtteranceMinimumSpeechRate, mapped))

        return await withTaskCancellationHandler {
            await withCheckedContinuation { (cont: CheckedContinuation<Bool, Never>) in
                lock.lock()
                if let prev = continuation {
                    continuation = nil
                    lock.unlock()
                    prev.resume(returning: false)
                    lock.lock()
                }
                continuation = cont
                lock.unlock()
                synthesizer.speak(utterance)
            }
        } onCancel: {
            self.stop()
        }
    }

    public func stop() {
        synthesizer.stopSpeaking(at: .immediate)
        resolveContinuation(false)
    }

    public func speechSynthesizer(
        _ synthesizer: AVSpeechSynthesizer,
        willSpeakRangeOfSpeechString characterRange: NSRange,
        utterance: AVSpeechUtterance
    ) {
        onWordBoundary?(characterRange)
    }

    public func speechSynthesizer(_ synthesizer: AVSpeechSynthesizer, didFinish utterance: AVSpeechUtterance) {
        resolveContinuation(true)
    }

    public func speechSynthesizer(_ synthesizer: AVSpeechSynthesizer, didCancel utterance: AVSpeechUtterance) {
        resolveContinuation(false)
    }

    private func resolveContinuation(_ finishedNormally: Bool) {
        lock.lock()
        let cont = continuation
        continuation = nil
        lock.unlock()
        cont?.resume(returning: finishedNormally)
    }
}
