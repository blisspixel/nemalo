import AppKit
import Darwin
import SwiftUI

final class NemaloAppDelegate: NSObject, NSApplicationDelegate {
    var onTerminate: (() -> Void)?

    func applicationDidFinishLaunching(_ notification: Notification) {
        _ = Darwin.signal(SIGPIPE, SIG_IGN)
        NSApp.setActivationPolicy(.regular)
        NSApp.activate(ignoringOtherApps: true)
    }

    func applicationWillTerminate(_ notification: Notification) {
        onTerminate?()
    }
}

@main
struct NemaloApp: App {
    @NSApplicationDelegateAdaptor(NemaloAppDelegate.self) private var appDelegate
    @StateObject private var vm = AppViewModel()

    var body: some Scene {
        WindowGroup("Nemalo") {
            ContentView(vm: vm)
                .frame(minWidth: 940, minHeight: 640)
                .onAppear {
                    let model = vm
                    appDelegate.onTerminate = { [weak model] in
                        MainActor.assumeIsolated {
                            model?.shutdown()
                        }
                    }
                }
        }
        .commands {
            CommandMenu("Reader") {
                Button("Play / Pause") { vm.togglePlayPause() }
                    .keyboardShortcut("p", modifiers: [.command])
                    .disabled(vm.selectedSection != .reader || vm.readerState.chunk == nil)
                Button("Previous Sentence") { vm.previousSentence() }
                    .keyboardShortcut(.leftArrow, modifiers: [.command, .option])
                    .disabled(vm.selectedSection != .reader || vm.readerState.chunk == nil)
                Button("Next Sentence") { vm.nextSentence() }
                    .keyboardShortcut(.rightArrow, modifiers: [.command, .option])
                    .disabled(vm.selectedSection != .reader || vm.readerState.chunk == nil)
                Button("Find Exact Text in Book") { vm.toggleFindBar() }
                    .keyboardShortcut("f", modifiers: [.command])
                    .disabled(vm.selectedSection != .reader || vm.readerState.chunk == nil)
                Button("Previous Chapter") { Task { await vm.previousChapter() } }
                    .keyboardShortcut("[", modifiers: [.command])
                    .disabled(vm.selectedSection != .reader || !vm.canGoPreviousChapter)
                Button("Next Chapter") { Task { await vm.nextChapter() } }
                    .keyboardShortcut("]", modifiers: [.command])
                    .disabled(vm.selectedSection != .reader || !vm.canGoNextChapter)
                Button("Save Explicit Bookmark") { Task { await vm.saveBookmark() } }
                    .keyboardShortcut("b", modifiers: [.command])
                    .disabled(vm.selectedSection != .reader || vm.readerState.chunk == nil)
                Button("Cycle Theme (System / Light / Dark)") { vm.cycleTheme() }
                    .keyboardShortcut("t", modifiers: [.command, .shift])
                Button("Toggle Focus Mode") { vm.toggleFocusMode() }
                    .keyboardShortcut("f", modifiers: [.command, .shift])
            }
        }
    }
}
