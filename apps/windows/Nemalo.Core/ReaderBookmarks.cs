using System.Text.Json;

namespace Nemalo.Core;

public enum BookmarkOutcome
{
    Unavailable,
    Saved,
    SavedWithNote,
    SavedReviewNote,
    SaveUnconfirmed,
    NoteUnconfirmed,
}

// One committed reader on one pipe. Access from the UI thread. Handles and
// the prior note stay in memory and never appear in exceptions or preferences.
public sealed class ReaderBookmarks(RpcClient client, string root, string libraryId, string asset)
{
    private readonly CancellationTokenSource _lifetime = new();
    private string? _target;
    private string _prior = "";
    private CancellationTokenSource? _pendingNote;
    private bool _started;
    private bool _verified;
    public bool VerifiedLibrary { get; private set; }
    public bool Saving { get; private set; }
    public bool Ready => _verified && _target != null && !Saving && !_lifetime.IsCancellationRequested;
    public string Reason { get; private set; } = "Reopen this book to verify the bookmark destination.";

    public static bool Supported(IReadOnlyList<string>? methods) =>
        methods != null && new[] { "bind", "save", "note", "release" }
            .All(name => methods.Contains("bookmarks.bound." + name, StringComparer.Ordinal));

    public bool Matches(RpcClient? rpc, string? path, string? id, string assetId) =>
        ReferenceEquals(client, rpc) && root == path && libraryId == id && asset == assetId;

    public async Task OpenAsync()
    {
        if (_started || _lifetime.IsCancellationRequested)
        {
            return;
        }
        _started = true;
        try
        {
            if (!Path.IsPathFullyQualified(root) || string.IsNullOrWhiteSpace(libraryId))
            {
                return;
            }
            var status = await client.CallAsync<LibraryState>("library.status", new { library = root });
            if (status.Status != "initialized" || status.Root != root || status.LibraryId != libraryId ||
                _lifetime.IsCancellationRequested)
            {
                return;
            }
            var binding = await client.CallForReaderAsync("bookmarks.bound.bind",
                new { library = root, library_id = libraryId }, _lifetime.Token);
            _target = Required(binding, "target");
            if (_lifetime.IsCancellationRequested)
            {
                Close();
                return;
            }
            // A rejected bind may signal replacement after library.status.
            // A verified bind with a never-enabled journal still permits reading.
            VerifiedLibrary = true;
            Reason = "Check bookmarks on Home, then reopen the book.";
            var state = await client.CallAsync<BookmarkState>("bookmarks.list", new { library = root });
            VerifiedLibrary = state.Library == root && state.LibraryId == libraryId;
            if (_lifetime.IsCancellationRequested || !state.Enabled || !VerifiedLibrary || state.Bookmarks is null)
            {
                Close();
                return;
            }
            var current = state.Bookmarks.SingleOrDefault(b => b.AssetId == asset);
            _prior = current is null ? "" : current.Note ?? throw new InvalidDataException();
            _verified = true;
            Reason = "";
        }
        catch
        {
            Close();
        }
    }

    public void DraftChanged() => _pendingNote?.Cancel();

    public void Close()
    {
        _lifetime.Cancel();
        if (_target is { } target)
        {
            _target = null;
            _ = ReleaseAsync(target);
        }
    }

    private async Task ReleaseAsync(string target)
    {
        try
        {
            await client.CallRawAsync("bookmarks.bound.release", new { target });
        }
        catch
        {
            // Retired locally. The server also invalidates on bind, expiry or EOF.
        }
    }

    private static string Required(JsonElement reply, string name) =>
        reply.GetProperty(name).GetString() is { Length: > 0 } value ? value : throw new InvalidDataException();

    public async Task<BookmarkOutcome> SaveAsync(ReaderLoadResult chunk, int unit, int offset, string draft)
    {
        if (!Ready || chunk.AssetId != asset || string.IsNullOrEmpty(chunk.RepresentationId))
        {
            return BookmarkOutcome.Unavailable;
        }
        Saving = true;
        var target = _target;
        _target = null;
        using var note = CancellationTokenSource.CreateLinkedTokenSource(_lifetime.Token);
        _pendingNote = note;
        var outcome = BookmarkOutcome.SaveUnconfirmed;
        Reason = "Review the original bookmark on Home and reopen the book before saving again.";
        try
        {
            var saved = await client.CallForReaderAsync("bookmarks.bound.save", new
            {
                target, library = root, library_id = libraryId, asset_id = asset,
                representation = chunk.Representation, representation_id = chunk.RepresentationId,
                unit, offset, cursor = "", prior_note = _prior,
            }, _lifetime.Token);
            var id = Required(saved, "bookmark_id");
            outcome = BookmarkOutcome.SavedReviewNote;
            _target = Required(saved, "target");
            if (_target == target) throw new InvalidDataException();
            var receipt = Required(saved, "receipt");
            if (_lifetime.IsCancellationRequested)
            {
                Close();
                return outcome;
            }
            if (string.IsNullOrWhiteSpace(draft))
            {
                return BookmarkOutcome.Saved;
            }
            if (note.IsCancellationRequested)
            {
                return outcome;
            }
            outcome = BookmarkOutcome.NoteUnconfirmed;
            var written = await client.CallForReaderAsync("bookmarks.bound.note", new { receipt, text = draft }, note.Token);
            if (Required(written, "bookmark_id") != id)
            {
                Close();
                return outcome;
            }
            _prior = draft;
            return BookmarkOutcome.SavedWithNote;
        }
        catch
        {
            Close();
            return outcome;
        }
        finally
        {
            _pendingNote = null;
            Saving = false;
        }
    }
}
