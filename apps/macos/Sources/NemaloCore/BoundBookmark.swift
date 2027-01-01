import Foundation

// A path can be canonically equivalent in Swift but different to the core.
public struct BookmarkScope: Hashable, Sendable {
    private let root: Data
    public let libraryID: String
    public let assetID: String

    public init(path: String, libraryID: String, assetID: String) {
        root = Data(path.utf8)
        self.libraryID = libraryID
        self.assetID = assetID
    }

    public var path: String { String(decoding: root, as: UTF8.self) }

    public func matches(path: String?, id: String?) -> Bool {
        path?.utf8.elementsEqual(root) == true && id?.utf8.elementsEqual(libraryID.utf8) == true
    }

    public func priorNote(in state: BookmarkState) -> String? {
        guard state.enabled, matches(path: state.library, id: state.libraryID),
              let entries = state.bookmarks else { return nil }
        guard let entry = entries.first(where: { $0.assetID == assetID }) else { return "" }
        return entry.note
    }
}

// The client serializes requests. A switch can occur while waiting for that
// queue, so check this permit under the client lock before writing the frame.
public final class BookmarkPermit: @unchecked Sendable {
    private let lock = NSLock()
    private var active = true

    public init() {}

    public func revoke() {
        lock.lock()
        active = false
        lock.unlock()
    }

    public var isActive: Bool {
        lock.lock()
        defer { lock.unlock() }
        return active
    }
}

public struct BookmarkBinding: Decodable, Sendable {
    public let target: String
}

public struct BookmarkReply: Decodable, Sendable {
    public let bookmarkID: String
    public let target: String?
    public let receipt: String?

    enum CodingKeys: String, CodingKey {
        case bookmarkID = "bookmark_id"
        case target, receipt
    }
}

public struct BoundBookmark: Sendable {
    public static func supported(by methods: [String]) -> Bool {
        ["bind", "save", "note", "release"].allSatisfy { methods.contains("bookmarks.bound." + $0) }
    }

    public struct Save: Sendable {
        public let scope: BookmarkScope
        public let permit: BookmarkPermit
        public let note: String
        public let draftRevision: Int
        fileprivate let id = UUID()
        fileprivate let target: String
        fileprivate let prior: String
        fileprivate let representation: String
        fileprivate let representationID: String
        fileprivate let unit: Int
        fileprivate let offset: Int

        public var params: [String: Any] {
            ["library": scope.path, "library_id": scope.libraryID, "asset_id": scope.assetID,
             "target": target, "prior_note": prior, "representation": representation,
             "representation_id": representationID, "unit": unit, "offset": offset, "cursor": ""]
        }
    }

    public enum Step: Equatable {
        case stale, partial, saved
        case note(String)
    }

    public let scope: BookmarkScope
    public let permit: BookmarkPermit
    public private(set) var target: String
    private var prior: String
    private var currentSave: UUID?
    private var pendingID: String?

    public init(scope: BookmarkScope, permit: BookmarkPermit, target: String, prior: String) {
        self.scope = scope
        self.permit = permit
        self.target = target
        self.prior = prior
    }

    public var ready: Bool { permit.isActive && !target.isEmpty && pendingID == nil }

    public mutating func begin(scope: BookmarkScope, representation: String, representationID: String,
                               unit: Int, offset: Int, draft: String, revision: Int) -> Save? {
        guard ready, scope == self.scope, !representationID.isEmpty else { return nil }
        let request = Save(scope: scope, permit: permit,
                           note: draft.trimmingCharacters(in: .whitespacesAndNewlines).isEmpty ? "" : draft,
                           draftRevision: revision, target: target, prior: prior,
                           representation: representation, representationID: representationID,
                           unit: unit, offset: offset)
        currentSave = request.id
        pendingID = ""
        return request
    }

    public mutating func saved(_ reply: BookmarkReply, for request: Save) -> Step {
        guard currentSave == request.id, permit === request.permit, permit.isActive, pendingID == "", target == request.target else { return .stale }
        guard !reply.bookmarkID.isEmpty, let next = reply.target, !next.isEmpty, next != target,
              let receipt = reply.receipt, !receipt.isEmpty else {
            permit.revoke()
            return .partial
        }
        target = next
        if request.note.isEmpty {
            pendingID = nil
            return .saved
        }
        pendingID = reply.bookmarkID
        return .note(receipt)
    }

    public mutating func noted(_ reply: BookmarkReply, for request: Save) -> Bool {
        guard currentSave == request.id, permit === request.permit, permit.isActive, !reply.bookmarkID.isEmpty,
              pendingID == reply.bookmarkID else { return false }
        prior = request.note
        pendingID = nil
        return true
    }
}
