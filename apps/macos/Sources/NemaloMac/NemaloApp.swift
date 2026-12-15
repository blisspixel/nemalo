import AppKit
import SwiftUI

final class NemaloAppDelegate: NSObject, NSApplicationDelegate {
    var onTerminate: (() -> Void)?

    func applicationDidFinishLaunching(_ notification: Notification) {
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
                        Task { @MainActor in
                            model?.shutdown()
                        }
                    }
                }
        }
        .commands {
            CommandMenu("Reader") {
                Button("Play / Pause") { vm.togglePlayPause() }
                    .keyboardShortcut("p", modifiers: [.command])
                Button("Save Explicit Bookmark") { Task { await vm.saveBookmark() } }
                    .keyboardShortcut("b", modifiers: [.command])
                Button("Cycle Theme (System / Light / Dark)") { vm.cycleTheme() }
                    .keyboardShortcut("t", modifiers: [.command, .shift])
                Button("Toggle Focus Mode") { vm.toggleFocusMode() }
                    .keyboardShortcut("f", modifiers: [.command, .shift])
            }
        }
    }
}
