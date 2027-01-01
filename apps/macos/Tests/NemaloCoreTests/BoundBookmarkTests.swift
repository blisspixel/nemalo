import Foundation
import XCTest
@testable import NemaloCore

final class BoundBookmarkTests: XCTestCase {
    private let scope = BookmarkScope(path: "/café", libraryID: "A", assetID: "asset")
    private let saved = BookmarkReply(bookmarkID: "one", target: "rotated", receipt: "receipt")

    private func session() -> BoundBookmark {
        BoundBookmark(scope: scope, permit: BookmarkPermit(), target: "original", prior: "before")
    }

    private func start(_ s: inout BoundBookmark, note: String = "  my draft  ") throws -> BoundBookmark.Save {
        try XCTUnwrap(s.begin(scope: scope, representation: "epub-text/2", representationID: "rep",
                              unit: 4, offset: 7, draft: note, revision: 3))
    }

    func testLegacyAndWrongIdentityCannotStart() throws {
        let methods = ["bind", "save", "note", "release"].map { "bookmarks.bound." + $0 }
        XCTAssertTrue(BoundBookmark.supported(by: methods))
        for missing in methods {
            XCTAssertFalse(BoundBookmark.supported(by: methods.filter { $0 != missing } + ["bookmarks.save", "bookmarks.note"]))
        }
        var s = session()
        for wrong in [
            BookmarkScope(path: "/cafe\u{301}", libraryID: "A", assetID: "asset"),
            BookmarkScope(path: scope.path, libraryID: "B", assetID: "asset"),
            BookmarkScope(path: scope.path, libraryID: "A", assetID: "different"),
        ] {
            XCTAssertNil(s.begin(scope: wrong, representation: "epub-text/2", representationID: "rep",
                                 unit: 4, offset: 7, draft: "note", revision: 1))
        }
        let list = BookmarkState(library: scope.path, libraryID: "B", enabled: true, bookmarks: [])
        XCTAssertFalse(scope.matches(path: list.library, id: list.libraryID))
        XCTAssertNil(scope.priorNote(in: list))
        let alias = BookmarkState(library: "/cafe\u{301}", libraryID: "A", enabled: true, bookmarks: [])
        XCTAssertFalse(scope.matches(path: alias.library, id: alias.libraryID))
        XCTAssertNil(scope.priorNote(in: alias))
        let disabled = BookmarkState(library: scope.path, libraryID: "A", enabled: false, bookmarks: [])
        XCTAssertTrue(scope.matches(path: disabled.library, id: disabled.libraryID))
        XCTAssertNil(scope.priorNote(in: disabled))
        XCTAssertFalse(scope.matches(path: scope.path, id: nil))
    }

    func testRotationAndLocationOnly() throws {
        var s = session()
        let first = try start(&s, note: " \n\t ")
        XCTAssertEqual(first.note, "")
        XCTAssertFalse(s.ready)
        XCTAssertEqual(s.saved(saved, for: first), .saved)
        XCTAssertEqual(s.saved(saved, for: first), .stale)
        let second = try start(&s)
        XCTAssertEqual(second.params["target"] as? String, "rotated")
        XCTAssertEqual(second.params["prior_note"] as? String, "before")
        XCTAssertEqual(second.note, "  my draft  ")
        XCTAssertEqual(second.draftRevision, 3)
        let changed = BookmarkReply(bookmarkID: "two", target: "third", receipt: "next")
        XCTAssertEqual(s.saved(changed, for: second), .note("next"))
        XCTAssertFalse(s.noted(saved, for: second))
        XCTAssertTrue(s.noted(changed, for: second))
        XCTAssertFalse(s.noted(changed, for: second))
        let third = try start(&s)
        XCTAssertEqual(third.params["prior_note"] as? String, second.note)
        XCTAssertEqual(s.saved(BookmarkReply(bookmarkID: "two", target: nil, receipt: nil), for: third), .partial)
        XCTAssertFalse(s.ready)
    }

    func testLossAndReopenFenceOldCompletion() throws {
        for afterSave in [false, true] {
            var s = session()
            let request = try start(&s)
            if afterSave { XCTAssertEqual(s.saved(saved, for: request), .note("receipt")) }
            request.permit.revoke()
            XCTAssertFalse(s.ready)
            XCTAssertEqual(s.saved(saved, for: request), .stale)
            XCTAssertFalse(s.noted(saved, for: request))
            s = session()
            let fresh = try start(&s)
            XCTAssertEqual(s.saved(saved, for: request), .stale)
            XCTAssertEqual(s.saved(saved, for: fresh), .note("receipt"))
            XCTAssertFalse(s.noted(saved, for: request))
            XCTAssertTrue(s.noted(saved, for: fresh))
        }
    }

    func testRevokedNoteNeverReachesPipe() throws {
        let input = Pipe()
        let output = Pipe()
        try output.fileHandleForWriting.close()
        let client = RpcClient(stdinHandle: input.fileHandleForWriting, stdoutHandle: output.fileHandleForReading)
        let permit = BookmarkPermit()
        permit.revoke()
        XCTAssertThrowsError(try client.call("bookmarks.bound.note", paramsJSON: Data("{}".utf8),
                                            as: BookmarkReply.self, permit: permit)) { error in
            XCTAssertTrue(error is CancellationError)
        }
        client.close()
        XCTAssertTrue(input.fileHandleForReading.readDataToEndOfFile().isEmpty)
    }
}
