import Foundation

/// Locates the local cgo-free Nemalo Go executable without downloading or
/// executing untrusted files.
public enum CoreLocator {
    public static func resolveBinary(
        explicitEnv: String? = nil,
        bundleDir: String? = nil,
        pathEnv: String? = nil
    ) -> String? {
        let fm = FileManager.default
        func isExecutableRegularFile(_ path: String) -> Bool {
            var isDir: ObjCBool = false
            return fm.fileExists(atPath: path, isDirectory: &isDir) && !isDir.boolValue && fm.isExecutableFile(atPath: path)
        }
        let envBin = explicitEnv ?? ProcessInfo.processInfo.environment["NEMALO_CORE_BIN"]
        if let envBin = envBin, !envBin.isEmpty, isExecutableRegularFile(envBin) {
            return URL(fileURLWithPath: envBin).standardizedFileURL.path
        }

        let base = bundleDir ?? Bundle.main.executableURL?.deletingLastPathComponent().path ?? fm.currentDirectoryPath
        let sibling = URL(fileURLWithPath: base).appendingPathComponent("nemalo").path
        if isExecutableRegularFile(sibling) {
            return URL(fileURLWithPath: sibling).standardizedFileURL.path
        }

        let pathStr = pathEnv ?? ProcessInfo.processInfo.environment["PATH"] ?? ""
        for dir in pathStr.split(separator: ":") {
            let candidate = URL(fileURLWithPath: String(dir)).appendingPathComponent("nemalo").path
            if isExecutableRegularFile(candidate) {
                return URL(fileURLWithPath: candidate).standardizedFileURL.path
            }
        }
        return nil
    }
}
