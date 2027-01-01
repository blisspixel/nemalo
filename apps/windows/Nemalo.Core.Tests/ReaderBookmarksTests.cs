using System.Text.Json;
using Nemalo.Core;
using Xunit;

namespace Nemalo.Core.Tests;

public sealed class ReaderBookmarksTests
{
    private static readonly string Root = Path.GetFullPath("synthetic");
    private static readonly ReaderLoadResult Chunk = new("asset", "epub-text/2", "rep", 0, "Chapter", 0, 1,
        null, true, null, 250, [], "A", [], []);

    private static string Reply(int id, object result) =>
        JsonSerializer.Serialize(new { jsonrpc = "2.0", id, result }) + "\n";

    private static string Opening(string id = "A") =>
        Reply(1, new { root = Root, library_id = "A", status = "initialized" }) +
        Reply(2, new { target = "first" }) +
        Reply(3, new
        {
            library = Root, library_id = id, enabled = true,
            bookmarks = new[] { new { asset_id = "asset", note = "original" } },
        });

    private static string Saved(string target = "next") =>
        Reply(4, new { bookmark_id = "mark", target, receipt = "receipt" });

    [Fact]
    public void AllMethodsRequired()
    {
        string[] methods = ["bookmarks.bound.bind", "bookmarks.bound.save", "bookmarks.bound.note", "bookmarks.bound.release"];
        Assert.True(ReaderBookmarks.Supported(methods));
        Assert.False(ReaderBookmarks.Supported(["bookmarks.save", "bookmarks.note"]));
        foreach (var method in methods)
        {
            Assert.False(ReaderBookmarks.Supported(methods.Where(m => m != method).ToArray()));
        }
    }

    [Fact]
    public async Task WrongLibraryOrConnectionCannotContinue()
    {
        using var reader = new StringReader(Opening("B"));
        using var writer = new StringWriter();
        await using var client = new RpcClient(reader, writer);
        await using var other = new RpcClient(TextReader.Null, TextWriter.Null);
        var session = new ReaderBookmarks(client, Root, "A", "asset");
        await session.OpenAsync();
        Assert.False(session.Ready);
        Assert.False(session.Matches(client, Root, "B", "asset"));
        Assert.False(session.Matches(other, Root, "A", "asset"));
        Assert.Equal(BookmarkOutcome.Unavailable, await session.SaveAsync(Chunk, 0, 0, "new"));
        Assert.DoesNotContain("bookmarks.bound.save", writer.ToString(), StringComparison.Ordinal);
    }

    [Fact]
    public async Task RejectedBindInvalidatesTheEarlierStatus()
    {
        using var reader = new StringReader(
            Reply(1, new { root = Root, library_id = "A", status = "initialized" }) +
            "{\"jsonrpc\":\"2.0\",\"id\":2,\"error\":{\"code\":-32001,\"message\":\"changed\"}}\n");
        using var writer = new StringWriter();
        await using var client = new RpcClient(reader, writer);
        var session = new ReaderBookmarks(client, Root, "A", "asset");
        await session.OpenAsync();
        Assert.False(session.VerifiedLibrary);
        Assert.False(session.Ready);
        Assert.DoesNotContain("bookmarks.list", writer.ToString(), StringComparison.Ordinal);
    }

    [Fact]
    public async Task BlankDraftPreservesNoteAndRotatesTarget()
    {
        using var reader = new StringReader(Opening() + Saved() +
            Reply(5, new { bookmark_id = "mark", target = "third", receipt = "new" }) +
            Reply(6, new { bookmark_id = "mark" }));
        using var writer = new StringWriter();
        await using var client = new RpcClient(reader, writer);
        var session = new ReaderBookmarks(client, Root, "A", "asset");
        await session.OpenAsync();
        Assert.Equal(BookmarkOutcome.Saved, await session.SaveAsync(Chunk, 0, 0, "   "));
        Assert.Equal(BookmarkOutcome.SavedWithNote, await session.SaveAsync(Chunk, 0, 0, " new text "));
        var lines = writer.ToString().Split('\n', StringSplitOptions.RemoveEmptyEntries);
        Assert.Equal(6, lines.Length);
        using var save = JsonDocument.Parse(lines[4]);
        var position = save.RootElement.GetProperty("params");
        Assert.Equal("next", position.GetProperty("target").GetString());
        Assert.Equal("original", position.GetProperty("prior_note").GetString());
        using var note = JsonDocument.Parse(lines[5]);
        var body = note.RootElement.GetProperty("params");
        Assert.Equal("new", body.GetProperty("receipt").GetString());
        Assert.Equal(" new text ", body.GetProperty("text").GetString());
        Assert.False(body.TryGetProperty("library", out _));
    }

    [Theory]
    [InlineData("lost save", BookmarkOutcome.SaveUnconfirmed)]
    [InlineData("partial", BookmarkOutcome.SavedReviewNote)]
    [InlineData("unchanged target", BookmarkOutcome.SavedReviewNote)]
    [InlineData("lost note", BookmarkOutcome.NoteUnconfirmed)]
    [InlineData("wrong bookmark", BookmarkOutcome.NoteUnconfirmed)]
    [InlineData("stale receipt", BookmarkOutcome.NoteUnconfirmed)]
    public async Task DoNotReplay(string fault, BookmarkOutcome expected)
    {
        var tail = fault switch
        {
            "lost save" => "",
            "partial" => Reply(4, new { bookmark_id = "mark" }),
            "unchanged target" => Saved("first"),
            "lost note" => Saved(),
            "wrong bookmark" => Saved() + Reply(5, new { bookmark_id = "other" }),
            _ => Saved() + "{\"jsonrpc\":\"2.0\",\"id\":5,\"error\":{\"code\":-32001,\"message\":\"stale\"}}\n",
        };
        using var reader = new StringReader(Opening() + tail);
        using var writer = new StringWriter();
        await using var client = new RpcClient(reader, writer);
        var session = new ReaderBookmarks(client, Root, "A", "asset");
        await session.OpenAsync();
        Assert.Equal(expected, await session.SaveAsync(Chunk, 0, 0, "draft"));
        var before = writer.ToString();
        Assert.Equal(BookmarkOutcome.Unavailable, await session.SaveAsync(Chunk, 0, 0, "retry"));
        Assert.Equal(before, writer.ToString());
        Assert.DoesNotContain("\"bookmarks.note\"", before, StringComparison.Ordinal);
        if (expected != BookmarkOutcome.NoteUnconfirmed)
        {
            Assert.DoesNotContain("bookmarks.bound.note", before, StringComparison.Ordinal);
        }
    }

    private sealed class OnWrite(Action interrupt) : StringWriter
    {
        public override Task WriteLineAsync(ReadOnlyMemory<char> buffer, CancellationToken cancellationToken = default)
        {
            if (buffer.ToString().Contains("bookmarks.bound.save", StringComparison.Ordinal)) interrupt();
            return base.WriteLineAsync(buffer, cancellationToken);
        }
    }

    [Theory]
    [InlineData(true)]
    [InlineData(false)]
    public async Task SwitchOrEditDuringSaveStopsNote(bool close)
    {
        using var reader = new StringReader(Opening() + Saved());
        ReaderBookmarks? session = null;
        using var writer = new OnWrite(() =>
        {
            if (close) session!.Close();
            else session!.DraftChanged();
        });
        await using var client = new RpcClient(reader, writer);
        session = new ReaderBookmarks(client, Root, "A", "asset");
        await session.OpenAsync();
        Assert.Equal(BookmarkOutcome.SavedReviewNote, await session.SaveAsync(Chunk, 0, 0, "draft"));
        Assert.DoesNotContain("bookmarks.bound.note", writer.ToString(), StringComparison.Ordinal);
        Assert.Equal(!close, session.Ready);
    }

    private sealed class HeldReply : TextReader
    {
        private bool _opening = true;
        public TaskCompletionSource<bool> Release { get; } = new(TaskCreationOptions.RunContinuationsAsynchronously);

        public override async ValueTask<int> ReadAsync(Memory<char> buffer, CancellationToken cancellationToken = default)
        {
            string frames;
            if (_opening)
            {
                _opening = false;
                frames = Opening();
            }
            else
            {
                await Release.Task.WaitAsync(cancellationToken);
                frames = Reply(4, new { status = "ok" });
            }
            frames.AsMemory().CopyTo(buffer);
            return frames.Length;
        }
    }

    [Fact]
    public async Task RetireBeforeAdmissionPreventsQueuedSave()
    {
        using var reader = new HeldReply();
        using var writer = new StringWriter();
        await using var client = new RpcClient(reader, writer);
        var session = new ReaderBookmarks(client, Root, "A", "asset");
        await session.OpenAsync();
        Assert.True(session.Ready);
        var pending = client.CallRawAsync("speech.status", cancellationToken: TestContext.Current.CancellationToken);
        var save = session.SaveAsync(Chunk, 0, 0, "draft");
        session.Close();
        reader.Release.SetResult(true);
        await pending;
        Assert.Equal(BookmarkOutcome.SaveUnconfirmed, await save);
        Assert.DoesNotContain("bookmarks.bound.save", writer.ToString(), StringComparison.Ordinal);
        Assert.False(session.Ready);
    }
}
