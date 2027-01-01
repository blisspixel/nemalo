import Darwin
import Foundation

public struct RpcError: Error, Equatable, LocalizedError, Sendable {
    public let code: Int
    public let message: String

    public init(code: Int, message: String) {
        self.code = code
        self.message = message
    }

    public var errorDescription: String? {
        "RPC error \(code): \(message)"
    }
}

public enum RpcClientError: Error, LocalizedError, Sendable {
    case closed
    case malformedResponse(String)
    case processStartFailed(String)

    public var errorDescription: String? {
        switch self {
        case .closed:
            return "Nemalo core closed stdout before responding."
        case .malformedResponse(let detail):
            return "Malformed RPC response: \(detail)"
        case .processStartFailed(let detail):
            return "Unable to start Nemalo core: \(detail)"
        }
    }
}

/// Newline-delimited JSON-RPC 2.0 client over private stdin/stdout pipes to
/// `nemalo rpc --transport stdio`. Opens zero network sockets and exits the
/// core cleanly by closing stdin EOF.
public final class RpcClient: @unchecked Sendable {
    private static let maxResponseBytes = 16 * 1024 * 1024
    private let process: Process?
    private let stdinHandle: FileHandle
    private let stdoutHandle: FileHandle
    private let stderrHandle: FileHandle?
    private let stateLock = NSLock()
    private let lock = NSLock()
    private let stderrDone = DispatchGroup()
    private var nextID: Int = 0
    private var readBuffer = Data()
    private var closed = false
    private var stdinClosed = false
    private var cleanedUp = false

    public init(stdinHandle: FileHandle, stdoutHandle: FileHandle) {
        self.process = nil
        self.stdinHandle = stdinHandle
        self.stdoutHandle = stdoutHandle
        self.stderrHandle = nil
        configureRequestPipe()
    }

    private init(process: Process, stdinHandle: FileHandle, stdoutHandle: FileHandle, stderrHandle: FileHandle) {
        self.process = process
        self.stdinHandle = stdinHandle
        self.stdoutHandle = stdoutHandle
        self.stderrHandle = stderrHandle
        configureRequestPipe()
        // Discard stderr on its own thread. A FileHandle readabilityHandler
        // that calls read(upToCount:) deadlocks the handle thread, and an
        // undrained stderr pipe fills and stalls the core.
        drainDiscarding(stderrHandle)
    }

    // Keep broken writes local to this pipe. Never change the host signal handler.
    private func configureRequestPipe() {
        let fd = stdinHandle.fileDescriptor
        if fd < 0 || Darwin.fcntl(fd, F_SETNOSIGPIPE, 1) == -1 {
            markClosed()
        }
    }

    public static func start(
        binaryPath: String,
        libraryPath: String? = nil,
        allowNetwork: Bool = false,
        theme: String? = nil
    ) throws -> RpcClient {
        let proc = Process()
        proc.executableURL = URL(fileURLWithPath: binaryPath)

        var args = ["rpc", "--transport", "stdio", allowNetwork ? "--allow-network" : "--no-network"]
        if let lib = libraryPath, !lib.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
            args.append(contentsOf: ["--library", lib])
        }
        if let theme = theme, !theme.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty {
            args.append(contentsOf: ["--theme", theme])
        }
        proc.arguments = args

        let stdinPipe = Pipe()
        let stdoutPipe = Pipe()
        let stderrPipe = Pipe()
        proc.standardInput = stdinPipe
        proc.standardOutput = stdoutPipe
        proc.standardError = stderrPipe

        do {
            try proc.run()
        } catch {
            throw RpcClientError.processStartFailed(error.localizedDescription)
        }

        return RpcClient(
            process: proc,
            stdinHandle: stdinPipe.fileHandleForWriting,
            stdoutHandle: stdoutPipe.fileHandleForReading,
            stderrHandle: stderrPipe.fileHandleForReading
        )
    }

    private struct RpcErrorPayload: Decodable {
        let code: Int?
        let message: String?
    }

    private struct RpcEnvelope<T: Decodable>: Decodable {
        let id: Int?
        let result: T?
        let error: RpcErrorPayload?
    }

    public func call<T: Decodable>(_ method: String, params: [String: Any]? = nil, as type: T.Type = T.self) throws -> T {
        let paramsData: Data? = try params.map { try JSONSerialization.data(withJSONObject: $0, options: []) }
        return try call(method, paramsJSON: paramsData, as: type)
    }

    public func call<T: Decodable>(_ method: String, paramsJSON: Data?, as type: T.Type = T.self, permit: BookmarkPermit? = nil) throws -> T {
        let (expectedID, responseLine) = try sendAndReadLine(method, paramsJSON: paramsJSON, permit: permit)
        let env: RpcEnvelope<T>
        do {
            env = try JSONDecoder().decode(RpcEnvelope<T>.self, from: responseLine)
        } catch {
            // If error payload is present, surface RpcError rather than a decode mismatch.
            if let errEnv = try? JSONDecoder().decode(RpcEnvelope<EmptyResult>.self, from: responseLine),
               let errObj = errEnv.error {
                if errEnv.id != nil && errEnv.id != expectedID {
                    markClosed()
                    throw RpcClientError.malformedResponse("response id mismatch for '\(method)': expected \(expectedID)")
                }
                throw RpcError(code: errObj.code ?? -32001, message: errObj.message ?? "RPC error")
            }
            markClosed()
            throw error
        }
        if let errObj = env.error, env.id == nil || env.id == expectedID {
            throw RpcError(code: errObj.code ?? -32001, message: errObj.message ?? "RPC error")
        }
        guard env.id == expectedID else {
            markClosed()
            throw RpcClientError.malformedResponse("response id mismatch for '\(method)': expected \(expectedID)")
        }
        guard let result = env.result else {
            throw RpcClientError.malformedResponse("missing result and error fields")
        }
        return result
    }

    private struct EmptyResult: Decodable {}

    public func callRaw(_ method: String, params: [String: Any]? = nil) throws -> Data {
        let paramsData: Data? = try params.map { try JSONSerialization.data(withJSONObject: $0, options: []) }
        return try callRaw(method, paramsJSON: paramsData)
    }

    public func callRaw(_ method: String, paramsJSON: Data?) throws -> Data {
        let (expectedID, responseLine) = try sendAndReadLine(method, paramsJSON: paramsJSON)

        guard let obj = try? JSONSerialization.jsonObject(with: responseLine, options: []) as? [String: Any] else {
            markClosed()
            throw RpcClientError.malformedResponse("response was not a JSON object")
        }

        let idIsNull = obj["id"] is NSNull
        let respID = obj["id"] as? Int
        if (idIsNull || respID == expectedID), let errObj = obj["error"] as? [String: Any] {
            let code = errObj["code"] as? Int ?? -32001
            let message = errObj["message"] as? String ?? "RPC error"
            throw RpcError(code: code, message: message)
        }

        guard let respID = respID, respID == expectedID else {
            markClosed()
            throw RpcClientError.malformedResponse("response id mismatch for '\(method)': expected \(expectedID)")
        }

        guard let resultVal = obj["result"] else {
            throw RpcClientError.malformedResponse("missing result and error fields")
        }

        return try JSONSerialization.data(withJSONObject: resultVal, options: [])
    }

    private func isClosed() -> Bool {
        stateLock.lock()
        defer { stateLock.unlock() }
        return closed
    }

    private func markClosed() {
        stateLock.lock()
        closed = true
        let shouldCloseStdin = !stdinClosed
        stdinClosed = true
        stateLock.unlock()
        if shouldCloseStdin {
            try? stdinHandle.close()
        }
    }

    private func sendAndReadLine(_ method: String, paramsJSON: Data?, permit: BookmarkPermit? = nil) throws -> (Int, Data) {
        lock.lock()
        defer { lock.unlock() }

        if isClosed() {
            throw RpcClientError.closed
        }

        nextID += 1
        let reqID = nextID
        var req: [String: Any] = [
            "jsonrpc": "2.0",
            "id": reqID,
            "method": method,
        ]
        if let paramsJSON = paramsJSON {
            req["params"] = try JSONSerialization.jsonObject(with: paramsJSON, options: [])
        }

        var lineData = try JSONSerialization.data(withJSONObject: req, options: [])
        lineData.append(0x0A)
        if permit?.isActive == false { throw CancellationError() }
        do {
            try stdinHandle.write(contentsOf: lineData)
        } catch {
            markClosed()
            throw error
        }

        guard let responseLine = try readLineLocked() else {
            markClosed()
            throw RpcClientError.closed
        }
        return (reqID, responseLine)
    }

    public func close() {
        stateLock.lock()
        closed = true
        let shouldCloseStdin = !stdinClosed
        stdinClosed = true
        if cleanedUp {
            stateLock.unlock()
            return
        }
        cleanedUp = true
        stateLock.unlock()

        if shouldCloseStdin {
            try? stdinHandle.close()
        }
        if let proc = process {
            let deadline = Date().addingTimeInterval(1.5)
            while proc.isRunning && Date() < deadline {
                Thread.sleep(forTimeInterval: 0.02)
            }
            if proc.isRunning {
                proc.terminate()
                let termDeadline = Date().addingTimeInterval(0.5)
                while proc.isRunning && Date() < termDeadline {
                    Thread.sleep(forTimeInterval: 0.02)
                }
                if proc.isRunning {
                    Darwin.kill(proc.processIdentifier, SIGKILL)
                    let killDeadline = Date().addingTimeInterval(0.5)
                    while proc.isRunning && Date() < killDeadline {
                        Thread.sleep(forTimeInterval: 0.02)
                    }
                }
            }
        }
        lock.lock()
        try? stdoutHandle.close()
        lock.unlock()
    }

    deinit {
        close()
    }

    private func readLineLocked() throws -> Data? {
        var scanned = 0
        while true {
            let searchStart = readBuffer.index(readBuffer.startIndex, offsetBy: scanned)
            if searchStart < readBuffer.endIndex,
               let nlIndex = readBuffer[searchStart..<readBuffer.endIndex].firstIndex(of: 0x0A) {
                var line = readBuffer.subdata(in: readBuffer.startIndex..<nlIndex)
                readBuffer.removeSubrange(readBuffer.startIndex...nlIndex)
                if line.last == 0x0D {
                    line.removeLast()
                }
                if line.count > Self.maxResponseBytes {
                    markClosed()
                    throw RpcClientError.malformedResponse("response exceeded 16 MiB limit")
                }
                return line
            }
            scanned = readBuffer.count
            if readBuffer.count > Self.maxResponseBytes {
                markClosed()
                throw RpcClientError.malformedResponse("response exceeded 16 MiB limit")
            }
            // POSIX read returns as soon as the pipe has any bytes, up to the
            // buffer size. FileHandle.read(upToCount:) on a live child can wait
            // until that many bytes arrive, and the core keeps stdout open
            // after each short JSON line.
            guard let chunk = try readPipe(stdoutHandle, max: 4096), !chunk.isEmpty else {
                if !readBuffer.isEmpty {
                    var rem = readBuffer
                    readBuffer.removeAll()
                    if rem.last == 0x0D {
                        rem.removeLast()
                    }
                    if rem.count > Self.maxResponseBytes {
                        markClosed()
                        throw RpcClientError.malformedResponse("response exceeded 16 MiB limit")
                    }
                    return rem
                }
                return nil
            }
            if chunk.count > Self.maxResponseBytes - readBuffer.count {
                if let nlInChunk = chunk.firstIndex(of: 0x0A) {
                    var add = chunk.distance(from: chunk.startIndex, to: nlInChunk)
                    if add > 0 && chunk[chunk.index(chunk.startIndex, offsetBy: add - 1)] == 0x0D {
                        add -= 1
                    }
                    if add > Self.maxResponseBytes - readBuffer.count {
                        markClosed()
                        throw RpcClientError.malformedResponse("response exceeded 16 MiB limit")
                    }
                } else {
                    markClosed()
                    throw RpcClientError.malformedResponse("response exceeded 16 MiB limit")
                }
            }
            readBuffer.append(chunk)
        }
    }

    private func readPipe(_ handle: FileHandle, max: Int) throws -> Data? {
        var buffer = [UInt8](repeating: 0, count: max)
        while true {
            let n = Darwin.read(handle.fileDescriptor, &buffer, max)
            if n > 0 {
                return Data(buffer.prefix(n))
            }
            if n == 0 {
                return nil
            }
            if errno == EINTR {
                continue
            }
            throw RpcClientError.closed
        }
    }

    private func drainDiscarding(_ handle: FileHandle) {
        stderrDone.enter()
        let group = stderrDone
        Thread.detachNewThread {
            defer {
                try? handle.close()
                group.leave()
            }
            let fd = handle.fileDescriptor
            var buffer = [UInt8](repeating: 0, count: 4096)
            while true {
                let n = Darwin.read(fd, &buffer, buffer.count)
                if n < 0 && errno == EINTR {
                    continue
                }
                if n <= 0 {
                    return
                }
            }
        }
    }
}
