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
    private let process: Process?
    private let stdinHandle: FileHandle
    private let stdoutHandle: FileHandle
    private let stderrHandle: FileHandle?
    private let lock = NSLock()
    private var nextID: Int = 0
    private var readBuffer = Data()
    private var closed = false

    public init(stdinHandle: FileHandle, stdoutHandle: FileHandle) {
        self.process = nil
        self.stdinHandle = stdinHandle
        self.stdoutHandle = stdoutHandle
        self.stderrHandle = nil
    }

    private init(process: Process, stdinHandle: FileHandle, stdoutHandle: FileHandle, stderrHandle: FileHandle) {
        self.process = process
        self.stdinHandle = stdinHandle
        self.stdoutHandle = stdoutHandle
        self.stderrHandle = stderrHandle
        // Drain stderr asynchronously so diagnostics never block the child pipe.
        stderrHandle.readabilityHandler = { handle in
            _ = handle.availableData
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

    public func call<T: Decodable>(_ method: String, params: [String: Any]? = nil, as type: T.Type = T.self) throws -> T {
        let paramsData: Data? = try params.map { try JSONSerialization.data(withJSONObject: $0, options: []) }
        return try call(method, paramsJSON: paramsData, as: type)
    }

    public func call<T: Decodable>(_ method: String, paramsJSON: Data?, as type: T.Type = T.self) throws -> T {
        let resultData = try callRaw(method, paramsJSON: paramsJSON)
        return try JSONDecoder().decode(T.self, from: resultData)
    }

    public func callRaw(_ method: String, params: [String: Any]? = nil) throws -> Data {
        let paramsData: Data? = try params.map { try JSONSerialization.data(withJSONObject: $0, options: []) }
        return try callRaw(method, paramsJSON: paramsData)
    }

    public func callRaw(_ method: String, paramsJSON: Data?) throws -> Data {
        lock.lock()
        defer { lock.unlock() }

        if closed {
            throw RpcClientError.closed
        }

        nextID += 1
        var req: [String: Any] = [
            "jsonrpc": "2.0",
            "id": nextID,
            "method": method,
        ]
        if let paramsJSON = paramsJSON {
            req["params"] = try JSONSerialization.jsonObject(with: paramsJSON, options: [])
        }

        var lineData = try JSONSerialization.data(withJSONObject: req, options: [])
        lineData.append(0x0A)
        try stdinHandle.write(contentsOf: lineData)

        guard let responseLine = try readLineLocked() else {
            throw RpcClientError.closed
        }

        guard let obj = try JSONSerialization.jsonObject(with: responseLine, options: []) as? [String: Any] else {
            throw RpcClientError.malformedResponse("response was not a JSON object")
        }

        if let errObj = obj["error"] as? [String: Any] {
            let code = errObj["code"] as? Int ?? -32001
            let message = errObj["message"] as? String ?? "RPC error"
            throw RpcError(code: code, message: message)
        }

        guard let resultVal = obj["result"] else {
            throw RpcClientError.malformedResponse("missing result and error fields")
        }

        return try JSONSerialization.data(withJSONObject: resultVal, options: [])
    }

    public func close() {
        lock.lock()
        if closed {
            lock.unlock()
            return
        }
        closed = true
        lock.unlock()

        stderrHandle?.readabilityHandler = nil
        try? stdinHandle.close()
        if let proc = process {
            let deadline = Date().addingTimeInterval(3.0)
            while proc.isRunning && Date() < deadline {
                Thread.sleep(forTimeInterval: 0.02)
            }
            if proc.isRunning {
                proc.terminate()
            }
        }
        try? stdoutHandle.close()
        try? stderrHandle?.close()
    }

    deinit {
        close()
    }

    private func readLineLocked() throws -> Data? {
        while true {
            if let nlIndex = readBuffer.firstIndex(of: 0x0A) {
                var line = readBuffer.subdata(in: readBuffer.startIndex..<nlIndex)
                readBuffer.removeSubrange(readBuffer.startIndex...nlIndex)
                if line.last == 0x0D {
                    line.removeLast()
                }
                return line
            }
            let chunk = stdoutHandle.availableData
            if chunk.isEmpty {
                if !readBuffer.isEmpty {
                    let rem = readBuffer
                    readBuffer.removeAll()
                    return rem
                }
                return nil
            }
            readBuffer.append(chunk)
        }
    }
}
