using System.IO.Compression;
using System.Text;
using System.Text.Json;
using Nemalo.Core;
using Xunit;

namespace Nemalo.Core.Tests;

public sealed class ThemePaletteResolverTests
{
    [Fact]
    public void FallbackPalettesMeetWcagContrastTargets()
    {
        var light = ThemePaletteResolver.FallbackLight;
        var dark = ThemePaletteResolver.FallbackDark;

        Assert.True(ThemePaletteResolver.ContrastRatio(light.Ink, light.Surface) >= 12.0);
        Assert.True(ThemePaletteResolver.ContrastRatio(light.Muted, light.Surface) >= 4.5);
        Assert.True(ThemePaletteResolver.ContrastRatio(light.ReaderAccent, light.Surface) >= 4.5);
        Assert.True(ThemePaletteResolver.ContrastRatio(light.Accent, light.Surface) >= 4.5);

        Assert.True(ThemePaletteResolver.ContrastRatio(dark.Ink, dark.Surface) >= 12.0);
        Assert.True(ThemePaletteResolver.ContrastRatio(dark.Muted, dark.Surface) >= 4.5);
        Assert.True(ThemePaletteResolver.ContrastRatio(dark.ReaderAccent, dark.Surface) >= 4.5);
        Assert.True(ThemePaletteResolver.ContrastRatio(dark.Accent, dark.Surface) >= 4.5);
    }

    [Fact]
    public void ModeNormalizationAndCyclingAreDeterministic()
    {
        Assert.Equal("system", ThemePaletteResolver.NormalizeMode(null));
        Assert.Equal("system", ThemePaletteResolver.NormalizeMode("unknown"));
        Assert.Equal("light", ThemePaletteResolver.NormalizeMode("LIGHT"));
        Assert.Equal("dark", ThemePaletteResolver.NormalizeMode(" Dark "));

        Assert.Equal("light", ThemePaletteResolver.NextMode("system"));
        Assert.Equal("dark", ThemePaletteResolver.NextMode("light"));
        Assert.Equal("system", ThemePaletteResolver.NextMode("dark"));

        Assert.Equal("dark", ThemePaletteResolver.Resolve(null, "system", osPrefersDark: true).Name);
        Assert.Equal("light", ThemePaletteResolver.Resolve(null, "system", osPrefersDark: false).Name);
        Assert.Equal("light", ThemePaletteResolver.Resolve(null, "light", osPrefersDark: true).Name);
        Assert.Equal("dark", ThemePaletteResolver.Resolve(null, "dark", osPrefersDark: false).Name);
    }
}

public sealed class ReaderSessionStateTests
{
    private static ReaderLoadResult SampleChunk() => new(
        AssetId: "sha256:test",
        Representation: "epub-text/2",
        RepresentationId: "rep-1",
        Unit: 0,
        UnitLabel: "Section 1",
        Offset: 0,
        EndOffset: 42,
        Continuation: null,
        EndOfUnit: true,
        RangeStatus: "complete",
        Rate: 250,
        Units: [new ContentUnit(0, "xhtml", "ch1.xhtml", 42, null)],
        Text: "Chapter One\n\nCalm reading works.",
        Tokens:
        [
            new ReaderToken(0, "heading", "Chapter One", null, null, null, 0, 0, "paragraph", 1000, false, false),
            new ReaderToken(1, "break", "", null, null, null, 0, 12, "paragraph", 480, false, false),
            new ReaderToken(2, "word", "Calm", "C", "a", "lm", 0, 13, null, 240, false, false),
            new ReaderToken(3, "word", "reading", "re", "a", "ding", 0, 18, null, 260, false, false),
            new ReaderToken(4, "word", "works.", "wo", "r", "ks.", 0, 26, "sentence", 480, false, false),
        ],
        Utterances:
        [
            new ReaderUtterance(0, 1, 0, 0, 0, 11, "heading", "Chapter One"),
            new ReaderUtterance(2, 5, 0, 13, 0, 32, "word", "Calm reading works."),
        ]);

    [Fact]
    public void ModesStartPausedAndApplyRampUpAndSentenceNavigation()
    {
        var state = new ReaderSessionState();
        state.Load(SampleChunk());

        Assert.False(state.IsPlaying);
        Assert.Equal(ReaderMode.Pages, state.Mode);
        Assert.Equal(0, state.TokenIndex);

        // Pages mode stays paused on TogglePlay.
        state.TogglePlay();
        Assert.False(state.IsPlaying);

        // Switching to GuidedHighlight starts paused.
        state.SetMode(ReaderMode.GuidedHighlight);
        Assert.False(state.IsPlaying);
        state.TogglePlay();
        Assert.True(state.IsPlaying);

        // First advance skips the break token and lands on "Calm".
        Assert.True(state.AdvanceToken());
        Assert.Equal(2, state.TokenIndex);
        Assert.Equal("Calm", state.CurrentToken?.Text);

        // First word gets 1.40x gentle ramp-up dwell (240 * 1.40 = 336ms).
        Assert.Equal(TimeSpan.FromMilliseconds(336), state.CurrentDwell());

        // Switching mode always pauses playback immediately.
        state.SetMode(ReaderMode.SpeedRsvp);
        Assert.False(state.IsPlaying);

        // Rate clamping and honest skimming threshold.
        state.AdjustRate(125); // 250 + 125 = 375 > 350
        Assert.Equal(375, state.RateWpm);
        Assert.True(state.IsSkimming);

        state.AdjustRate(-1000);
        Assert.Equal(ReaderSessionState.MinRate, state.RateWpm);
        Assert.False(state.IsSkimming);

        // Utterance / sentence navigation.
        Assert.True(state.PreviousSentence());
        Assert.Equal(0, state.TokenIndex);
        Assert.Equal(0, state.ActiveParagraphIndex);
        Assert.Equal(2, state.TotalParagraphs);

        Assert.True(state.NextSentence());
        Assert.Equal(2, state.TokenIndex);
        Assert.Equal(1, state.ActiveParagraphIndex);
        Assert.Equal("Calm reading works.", state.CurrentUtterance?.Text);

        state.JumpToOffset(0, 26);
        Assert.Equal(4, state.TokenIndex);
        Assert.Equal("works.", state.CurrentToken?.Text);

        // JumpToOffset prefers word tokens over headings when they share offset 0.
        var sharedOffsetChunk = SampleChunk() with
        {
            Tokens =
            [
                new ReaderToken(0, "heading", "Chapter One", null, null, null, 0, 0, "paragraph", 1000, false, false),
                new ReaderToken(1, "word", "Calm", "C", "a", "lm", 0, 0, null, 240, false, false),
            ],
            Utterances =
            [
                new ReaderUtterance(0, 1, 0, 0, 0, 11, "heading", "Chapter One"),
            ],
        };
        state.Load(sharedOffsetChunk);
        state.JumpToOffset(0, 0);
        Assert.Equal(1, state.TokenIndex);
        Assert.Equal("Calm", state.CurrentToken?.Text);
        // Past the last utterance returns null rather than looping back to Utterances[0].
        Assert.Null(state.CurrentUtterance);
    }
}

public sealed class RpcClientTests
{
    [Fact]
    public async Task InMemoryPipeDecodesResponsesAndPropagatesRpcErrors()
    {
        var serverOutput = new StringReader(
            "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"available\":true,\"engine\":\"native\",\"detail\":\"ready\"}}\n" +
            "{\"jsonrpc\":\"2.0\",\"id\":2,\"error\":{\"code\":-32003,\"message\":\"network disabled\"}}\n");
        var clientRequests = new StringWriter();

        var ct = TestContext.Current.CancellationToken;
        await using var client = new RpcClient(serverOutput, clientRequests);
        var speech = await client.CallAsync<SpeechStatus>("speech.status", cancellationToken: ct);
        Assert.True(speech.Available);
        Assert.Equal("native", speech.Engine);

        var err = await Assert.ThrowsAsync<RpcException>(() => client.CallRawAsync("discovery.search", new { query = "test" }, ct));
        Assert.Equal(-32003, err.Code);
        Assert.Contains("network disabled", err.Message);
    }

    [Fact]
    public async Task InMemoryPipeRejectsMismatchedResponseId()
    {
        var serverOutput = new StringReader("{\"jsonrpc\":\"2.0\",\"id\":99,\"result\":{\"available\":true,\"detail\":\"ok\"}}\n");
        var clientRequests = new StringWriter();

        var ct = TestContext.Current.CancellationToken;
        await using var client = new RpcClient(serverOutput, clientRequests);
        var ex = await Assert.ThrowsAsync<InvalidOperationException>(() => client.CallRawAsync("speech.status", cancellationToken: ct));
        Assert.Contains("id mismatch", ex.Message, StringComparison.OrdinalIgnoreCase);
    }

    [Fact]
    public async Task LiveGoCoreStdioRoundTripWhenBinaryProvided()
    {
        var binary = Environment.GetEnvironmentVariable("NEMALO_TEST_BINARY");
        if (string.IsNullOrWhiteSpace(binary) || !File.Exists(binary))
        {
            return;
        }

        var ct = TestContext.Current.CancellationToken;
        var tempDir = Path.Combine(Path.GetTempPath(), "nemalo-win-test-" + Guid.NewGuid().ToString("N"));
        Directory.CreateDirectory(tempDir);
        try
        {
            var libDir = Path.Combine(tempDir, "library");
            Directory.CreateDirectory(libDir);
            var epubPath = Path.Combine(tempDir, "sample.epub");
            CreateSyntheticEpub(epubPath, "Windows Shell Fixture", "Quiet typography keeps attention on the text.");

            await using var client = RpcClient.Start(binary, libraryPath: libDir, allowNetwork: false, theme: "system");

            var hello = await client.CallAsync<HelloResult>("system.hello", cancellationToken: ct);
            Assert.Equal("nemalo-rpc/1", hello.Protocol);
            Assert.Equal(1, hello.ProtocolVersion);
            Assert.False(hello.NetworkEnabled);
            Assert.Contains("reader.load", hello.Methods);

            var theme = await client.CallAsync<ThemeResult>("theme.spec", cancellationToken: ct);
            Assert.Equal("#FAF8F4", theme.Spec.Light.Surface);
            Assert.Equal("#16181D", theme.Spec.Dark.Surface);

            // Network discovery must fail closed with -32003 when launched with --no-network.
            var netErr = await Assert.ThrowsAsync<RpcException>(
                () => client.CallRawAsync("discovery.search", new { source = "openlibrary", query = "typography" }, ct));
            Assert.Equal(-32003, netErr.Code);

            // Initialize library, preview + apply import, list holdings, load reader tokens, and verify bookmarks.
            var init = await client.CallAsync<LibraryState>("library.init", new { library = libDir }, ct);
            Assert.Equal("initialized", init.Status);

            var preview = await client.CallAsync<ImportResult>("library.import", new { library = libDir, source = epubPath, apply = false }, ct);
            Assert.False(preview.Applied);
            Assert.False(string.IsNullOrWhiteSpace(preview.Plan));

            var applied = await client.CallAsync<ImportResult>(
                "library.import",
                new { library = libDir, source = epubPath, apply = true, plan = preview.Plan },
                ct);
            Assert.True(applied.Applied);
            Assert.False(string.IsNullOrWhiteSpace(applied.AssetId));

            var holdings = await client.CallAsync<ManagedPage>("library.holdings", new { library = libDir }, ct);
            Assert.Equal(1, holdings.TotalHoldings);
            Assert.Single(holdings.Holdings);
            Assert.Equal("Windows Shell Fixture", holdings.Holdings[0].DisplayTitle);

            var reader = await client.CallAsync<ReaderLoadResult>(
                "reader.load",
                new { catalog = libDir, asset_id = applied.AssetId, rate = 260 },
                ct);
            Assert.Contains("Quiet typography", reader.Text);
            Assert.NotEmpty(reader.Tokens);
            Assert.NotEmpty(reader.Utterances);

            var state = new ReaderSessionState();
            state.Load(reader);
            Assert.Equal(260, state.RateWpm);
            Assert.False(state.IsPlaying);

            var passages = await client.CallAsync<PassageResult>(
                "content.search",
                new { library = libDir, query = "typography" },
                ct);
            Assert.NotEmpty(passages.Hits);

            var located = await client.CallAsync<LocateResult>(
                "content.locate",
                new { catalog = libDir, asset_id = applied.AssetId, representation = reader.Representation, text = "Quiet typography" },
                ct);
            Assert.NotNull(located.Matches);
            Assert.NotEmpty(located.Matches);

            var enabledBm = await client.CallAsync<BookmarkState>("bookmarks.enable", new { library = libDir }, ct);
            Assert.True(enabledBm.Enabled);

            var saved = await client.CallAsync<BookmarkEntry>("bookmarks.save", new
            {
                library = libDir,
                asset_id = applied.AssetId,
                representation = reader.Representation,
                representation_id = reader.RepresentationId,
                unit = 0,
                offset = 0,
            }, ct);
            Assert.Equal(applied.AssetId, saved.AssetId);

            var noted = await client.CallAsync<BookmarkEntry>("bookmarks.note", new
            {
                library = libDir,
                asset_id = applied.AssetId,
                text = "Key opening quote",
            }, ct);
            Assert.Equal("Key opening quote", noted.Note);
            Assert.True(ReaderBookmarks.Supported(hello.Methods));
            Assert.NotNull(init.LibraryId);
            var session = new ReaderBookmarks(client, init.Root, init.LibraryId, reader.AssetId);
            await session.OpenAsync();
            Assert.True(session.Ready);
            Assert.Equal(BookmarkOutcome.Saved, await session.SaveAsync(reader, 0, 0, " "));
            Assert.Equal(BookmarkOutcome.SavedWithNote, await session.SaveAsync(reader, 0, 0, "Bound note"));
            var checkedNotes = await client.CallAsync<BookmarkState>("bookmarks.list", new { library = init.Root }, ct);
            Assert.Equal("Bound note", Assert.Single(checkedNotes.Bookmarks!).Note);
            session.Close();

            var deleted = await client.CallAsync<BookmarkState>("bookmarks.delete", new
            {
                library = libDir,
                asset_id = applied.AssetId,
            }, ct);
            Assert.Empty(deleted.Bookmarks ?? Array.Empty<BookmarkEntry>());

            var doctor = await client.CallAsync<DoctorReport>("doctor.report", cancellationToken: ct);
            Assert.NotEmpty(doctor.Capabilities);
            Assert.Contains(doctor.Capabilities, c => c.Name == "speech");

            var cite = await client.CallAsync<CitationResult>("library.citation", new
            {
                library = libDir,
                asset_id = applied.AssetId,
            }, ct);
            Assert.Equal("declared_metadata", cite.Status);
            Assert.NotNull(cite.CslJson);
            Assert.Contains(cite.CslJson, item => item.Title == "Windows Shell Fixture");

            var citeBib = await client.CallAsync<CitationExportResult>("library.citation_export", new
            {
                library = libDir,
                asset_id = applied.AssetId,
                include_package = true,
                format = "bibtex",
            }, ct);
            Assert.Equal("bibtex", citeBib.Format);
            Assert.Contains("@misc{", citeBib.Text);
            Assert.True(citeBib.Result.PackageVerified == true);

            var libState = await client.CallAsync<LibraryState>("library.status", new { library = libDir }, ct);
            Assert.NotNull(libState.Journals);
            Assert.True(libState.Journals!.Count >= 2);
            Assert.True(libState.OperationsSequence > 0);

            using var evDoc = JsonDocument.Parse((await client.CallRawAsync("content.read", new
            {
                catalog = libDir,
                asset_id = applied.AssetId,
                representation = "epub-text/2",
                unit = 0,
                max_bytes = 64,
                evidence = true,
            }, ct)).GetRawText());
            var token = evDoc.RootElement.GetProperty("evidence").GetProperty("reference").GetString()!;
            Assert.StartsWith("nemaloevidence2:", token);

            var evCheck = await client.CallAsync<EvidenceCheckResult>("evidence.check", new
            {
                library = libDir,
                references = new[] { token },
            }, ct);
            Assert.Single(evCheck.Items);
            Assert.Equal("current", evCheck.Items[0].Status);

            var rlPath = Path.Combine(tempDir, "reading-list.json");
            var rlAdd = await client.CallAsync<ReadingListChangeResult>("reading_list.add", new
            {
                path = rlPath,
                library = libDir,
                title = "External Libby Fixture",
                provider = "libby",
                url = "https://share.libbyapp.com/title/12345",
            }, ct);
            Assert.Equal(1, rlAdd.Total);

            var rlOpenPreview = await client.CallAsync<ReadingListOpenResult>("reading_list.open", new
            {
                path = rlPath,
                library = libDir,
                id = rlAdd.Entry.Id,
                apply = false,
            }, ct);
            Assert.False(rlOpenPreview.Applied);
            Assert.Equal("https://share.libbyapp.com/title/12345", rlOpenPreview.Target);

            var rlRemoved = await client.CallAsync<ReadingListChangeResult>("reading_list.remove", new
            {
                path = rlPath,
                library = libDir,
                id = rlAdd.Entry.Id,
            }, ct);
            Assert.Equal(0, rlRemoved.Total);

            var notesInput = Path.Combine(tempDir, "koreader.json");
            var notesStore = Path.Combine(tempDir, "reading-notes.json");
            await File.WriteAllTextAsync(notesInput, """{"title":"Windows Notes","author":"Fixture","entries":[{"chapter":"Ch 1","text":"Highlighted phrase.","time":1700000000}]}""", ct);
            var notesPreview = await client.CallAsync<NotesImportResult>("notes.import", new
            {
                input = notesInput,
                output = notesStore,
                library = libDir,
                apply = false,
            }, ct);
            Assert.False(notesPreview.Applied);
            Assert.False(string.IsNullOrWhiteSpace(notesPreview.Plan));
            Assert.Equal("koreader_json", notesPreview.Batch.SourceFormat);

            var notesApplied = await client.CallAsync<NotesImportResult>("notes.import", new
            {
                input = notesInput,
                output = notesStore,
                library = libDir,
                apply = true,
                plan = notesPreview.Plan,
            }, ct);
            Assert.True(notesApplied.Applied);
            Assert.Equal(1, notesApplied.TotalBatches);

            var notesRemoved = await client.CallAsync<NotesRemoveResult>("notes.remove", new
            {
                path = notesStore,
                library = libDir,
                batch_id = notesApplied.Batch.BatchId,
            }, ct);
            Assert.Equal(0, notesRemoved.TotalBatches);

            var compactPreview = await client.CallAsync<CompactResult>("library.compact", new { library = libDir, apply = false }, ct);
            Assert.False(compactPreview.Applied);
            Assert.False(string.IsNullOrWhiteSpace(compactPreview.Plan));
            var compactApplied = await client.CallAsync<CompactResult>("library.compact", new { library = libDir, apply = true, plan = compactPreview.Plan }, ct);
            Assert.True(compactApplied.Applied);
            Assert.Equal(2, compactApplied.JournalSchemaAfter);

            var exportDir = Path.Combine(tempDir, "exported");
            Directory.CreateDirectory(exportDir);
            var exported = await client.CallAsync<ExportResult>("library.export", new
            {
                library = libDir,
                asset_id = applied.AssetId,
                directory = exportDir,
            }, ct);
            Assert.True(File.Exists(exported.Path));
            Assert.True(exported.Bytes > 0);
            Assert.False(string.IsNullOrWhiteSpace(exported.Sha256));
        }
        finally
        {
            try
            {
                Directory.Delete(tempDir, recursive: true);
            }
            catch
            {
                // Ignore temp cleanup races on Windows.
            }
        }
    }

    private static void CreateSyntheticEpub(string path, string title, string body)
    {
        using var fs = new FileStream(path, FileMode.Create, FileAccess.Write);
        using var zip = new ZipArchive(fs, ZipArchiveMode.Create);

        var mime = zip.CreateEntry("mimetype", CompressionLevel.NoCompression);
        using (var w = new StreamWriter(mime.Open(), new UTF8Encoding(false)))
        {
            w.Write("application/epub+zip");
        }

        WriteEntry(zip, "META-INF/container.xml",
            """
            <?xml version="1.0" encoding="UTF-8"?>
            <container version="1.0" xmlns="urn:oasis:names:tc:opendocument:xmlns:container">
              <rootfiles>
                <rootfile full-path="OEBPS/content.opf" media-type="application/oebps-package+xml"/>
              </rootfiles>
            </container>
            """);

        WriteEntry(zip, "OEBPS/content.opf",
            $"""
            <?xml version="1.0" encoding="UTF-8"?>
            <package xmlns="http://www.idpf.org/2007/opf" version="3.0" unique-identifier="uid">
              <metadata xmlns:dc="http://purl.org/dc/elements/1.1/">
                <dc:identifier id="uid">urn:uuid:11111111-2222-3333-4444-555555555555</dc:identifier>
                <dc:title>{title}</dc:title>
                <dc:language>en</dc:language>
              </metadata>
              <manifest>
                <item id="c1" href="ch1.xhtml" media-type="application/xhtml+xml"/>
              </manifest>
              <spine>
                <itemref idref="c1"/>
              </spine>
            </package>
            """);

        WriteEntry(zip, "OEBPS/ch1.xhtml",
            $"""
            <?xml version="1.0" encoding="UTF-8"?>
            <html xmlns="http://www.w3.org/1999/xhtml">
              <head><title>{title}</title></head>
              <body>
                <h1>{title}</h1>
                <p>{body}</p>
              </body>
            </html>
            """);
    }

    private static void WriteEntry(ZipArchive zip, string name, string content)
    {
        var entry = zip.CreateEntry(name, CompressionLevel.Fastest);
        using var w = new StreamWriter(entry.Open(), new UTF8Encoding(false));
        w.Write(content);
    }
}

public sealed class CoreLocatorTests
{
    [Fact]
    public void ResolvesExplicitEnvAndSiblingExecutable()
    {
        var tempDir = Path.Combine(Path.GetTempPath(), "nemalo-locator-test-" + Guid.NewGuid().ToString("N"));
        Directory.CreateDirectory(tempDir);
        try
        {
            var exeName = OperatingSystem.IsWindows() ? "nemalo.exe" : "nemalo";
            var siblingPath = Path.Combine(tempDir, exeName);
            File.WriteAllText(siblingPath, string.Empty);

            var explicitPath = Path.Combine(tempDir, "custom-nemalo.exe");
            File.WriteAllText(explicitPath, string.Empty);

            Assert.Equal(Path.GetFullPath(explicitPath), CoreLocator.ResolveBinary(explicitEnv: explicitPath, appBaseDirectory: tempDir));
            Assert.Equal(Path.GetFullPath(siblingPath), CoreLocator.ResolveBinary(explicitEnv: string.Empty, appBaseDirectory: tempDir));
        }
        finally
        {
            Directory.Delete(tempDir, recursive: true);
        }
    }
}

public sealed class DesktopPreferencesTests
{
    [Fact]
    public void SavesLoadsAndSanitizesExplicitUiPreferencesWithoutHistory()
    {
        var tempDir = Path.Combine(Path.GetTempPath(), "nemalo-prefs-test-" + Guid.NewGuid().ToString("N"));
        Directory.CreateDirectory(tempDir);
        try
        {
            var path = Path.Combine(tempDir, "desktop-prefs.json");
            Assert.Equal("system", DesktopPreferences.Load(path).ThemeMode);

            var prefs = new DesktopPreferences(
                ThemeMode: " DARK ",
                FontSize: 99,
                MeasureIndex: 5,
                RateWpm: 2000,
                LastLibraryPath: "  C:\\Books  ");
            prefs.Save(path);

            var loaded = DesktopPreferences.Load(path);
            Assert.Equal("dark", loaded.ThemeMode);
            Assert.Equal(34.0, loaded.FontSize);
            Assert.Equal(2, loaded.MeasureIndex);
            Assert.Equal(ReaderSessionState.MaxRate, loaded.RateWpm);
            Assert.Equal("C:\\Books", loaded.LastLibraryPath);

            // Corrupt JSON falls back cleanly to defaults.
            File.WriteAllText(path, "{invalid-json");
            var fallback = DesktopPreferences.Load(path);
            Assert.Equal("system", fallback.ThemeMode);
            Assert.Equal(ReaderSessionState.DefaultRate, fallback.RateWpm);
        }
        finally
        {
            Directory.Delete(tempDir, recursive: true);
        }
    }
}

public sealed class NavigationChoiceTests
{
    [Fact]
    public void PrefersNavDocIndentsNestedEntriesSkipsUnresolvedAndFallsBackToUnits()
    {
        var units = new[]
        {
            new ContentUnit(0, "xhtml", "ch1.xhtml", 200, null),
            new ContentUnit(1, "xhtml", "ch2.xhtml", 200, null),
        };
        var nav = new ContentNavigationResult(
            Status: "extracted",
            Navigation:
            [
                new NavDocument(
                    Evidence: "ncx",
                    Path: "OEBPS/toc.ncx",
                    Problem: null,
                    Entries:
                    [
                        new NavEntry("NCX Chapter", 0, 1, "ncx", "resolved", 0, 0),
                    ]),
                new NavDocument(
                    Evidence: "nav-doc",
                    Path: "OEBPS/nav.xhtml",
                    Problem: null,
                    Entries:
                    [
                        new NavEntry("Chapter One", 0, 1, "nav-doc", "resolved", 0, 0),
                        new NavEntry("Section 1.2", 1, 2, "nav-doc", "resolved", 0, 120),
                        new NavEntry("Broken Link", 2, 1, "nav-doc", "unresolved", null, null),
                        new NavEntry("Chapter Two", 3, 1, "nav-doc", "resolved", 1, 0),
                    ]),
            ]);

        var choices = NavigationChoice.BuildList(units, nav);
        Assert.Equal(3, choices.Count);
        Assert.Equal("Chapter One", choices[0].DisplayLabel);
        Assert.Equal(0, choices[0].Unit);
        Assert.Equal(0, choices[0].Offset);
        Assert.Equal("  Section 1.2", choices[1].DisplayLabel);
        Assert.Equal(0, choices[1].Unit);
        Assert.Equal(120, choices[1].Offset);
        Assert.Equal("Chapter Two", choices[2].DisplayLabel);
        Assert.Equal(1, choices[2].Unit);

        Assert.Equal(0, NavigationChoice.FindActiveIndex(choices, unit: 0, offset: 40));
        Assert.Equal(1, NavigationChoice.FindActiveIndex(choices, unit: 0, offset: 120));
        Assert.Equal(2, NavigationChoice.FindActiveIndex(choices, unit: 1, offset: 15));

        var fallback = NavigationChoice.BuildList(units, navigation: null);
        Assert.Equal(2, fallback.Count);
        Assert.Equal("1. ch1.xhtml", fallback[0].DisplayLabel);
        Assert.Equal("2. ch2.xhtml", fallback[1].DisplayLabel);
    }

    [Fact]
    public async Task Wave50RpcClientHandlesNullIdErrorAndEofClosedState()
    {
        // id: null error response must surface RpcException rather than id mismatch.
        using (var reader = new StringReader("{\"jsonrpc\":\"2.0\",\"id\":null,\"error\":{\"code\":-32600,\"message\":\"bad request\"}}\n"))
        using (var writer = new StringWriter())
        {
            var client = new RpcClient(reader, writer);
            var ex = await Assert.ThrowsAsync<RpcException>(() => client.CallRawAsync("system.hello", cancellationToken: TestContext.Current.CancellationToken));
            Assert.Equal(-32600, ex.Code);
            Assert.Equal("bad request", ex.Message);
        }

        // EOF on stdout marks client closed so subsequent calls throw ObjectDisposedException.
        using (var reader = new StringReader(string.Empty))
        using (var writer = new StringWriter())
        {
            var client = new RpcClient(reader, writer);
            await Assert.ThrowsAsync<EndOfStreamException>(() => client.CallRawAsync("system.hello", cancellationToken: TestContext.Current.CancellationToken));
            await Assert.ThrowsAsync<ObjectDisposedException>(() => client.CallRawAsync("system.hello", cancellationToken: TestContext.Current.CancellationToken));
            await client.DisposeAsync();
        }
    }

    [Fact]
    public void Wave56ReaderSessionStateBoundsAndSoftBreaks()
    {
        var chunk = new ReaderLoadResult(
            AssetId: "sha256:" + new string('0', 64),
            Representation: "epub-text/2",
            RepresentationId: null,
            Unit: 0,
            UnitLabel: "Ch 1",
            Offset: 0,
            EndOffset: 11,
            Continuation: null,
            EndOfUnit: true,
            RangeStatus: null,
            Rate: 250,
            Units: [],
            Text: "line1\nline2",
            Tokens:
            [
                new ReaderToken(0, "word", "line1", "li", "n", "e1", 0, 0, null, 240, false, false),
                new ReaderToken(1, "break", "\n", null, null, null, 0, 5, null, 240, false, true),
                new ReaderToken(2, "word", "line2", "li", "n", "e2", 0, 6, null, 240, false, false),
            ],
            Utterances:
            [
                new ReaderUtterance(99, 100, 0, 0, 0, 1, "sentence", "oob"),
                new ReaderUtterance(-5, 0, 0, 0, 0, 1, "sentence", "neg"),
            ]);
        var state = new ReaderSessionState();
        state.Load(chunk);
        Assert.Equal(1, state.TotalParagraphs);
        Assert.Equal(0, state.ActiveParagraphIndex);
        Assert.False(state.PreviousSentence());
        Assert.False(state.NextSentence());
        Assert.Equal(0, state.TokenIndex);
    }

    [Fact]
    public async Task Wave56RpcClientRejectsOversizedLine()
    {
        var big = new string('a', (16 * 1024 * 1024) + 64) + "\n";
        using var reader = new StringReader(big);
        using var writer = new StringWriter();
        await using var client = new RpcClient(reader, writer);
        var ex = await Assert.ThrowsAsync<InvalidDataException>(() => client.CallRawAsync("speech.status", cancellationToken: TestContext.Current.CancellationToken));
        Assert.Contains("16 MiB", ex.Message, StringComparison.Ordinal);
        await Assert.ThrowsAsync<ObjectDisposedException>(() => client.CallRawAsync("speech.status", cancellationToken: TestContext.Current.CancellationToken));
    }

    [Fact]
    public async Task Wave64RpcClientHandlesMultiChunkAndSplitCRLF()
    {
        var filler = new string('x', 4080);
        var line1 = $"{{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{{\"pad\":\"{filler}\"}}}}";
        var padToBoundary = new string('y', 4096 - ((line1.Length + 1) % 4096) - 1);
        var resp1 = $"{{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{{\"pad\":\"{filler}{padToBoundary}\"}}}}\r\n";
        var resp2 = $"{{\"jsonrpc\":\"2.0\",\"id\":2,\"result\":{{\"big\":\"{new string('z', 9000)}\"}}}}\n";
        using var reader = new StringReader(resp1 + resp2);
        using var writer = new StringWriter();
        await using var client = new RpcClient(reader, writer);
        var r1 = await client.CallRawAsync("first", cancellationToken: TestContext.Current.CancellationToken);
        var r2 = await client.CallRawAsync("second", cancellationToken: TestContext.Current.CancellationToken);
        Assert.Equal(filler.Length + padToBoundary.Length, r1.GetProperty("pad").GetString()!.Length);
        Assert.Equal(9000, r2.GetProperty("big").GetString()!.Length);
    }

    [Fact]
    public async Task Wave71DesktopFixesDeclaredTitleClearAndIdMismatchClose()
    {
        var holding = new ManagedHolding(
            "sha256:" + new string('a', 64), null, 1024, "pdf", "checked", null, null,
            Titles: Array.Empty<string>(),
            Languages: new[] { "en" },
            Sources: new[] { new HoldingSource(new[] { "Declared Book" }) });
        Assert.Equal("Declared Book (declared by source)", holding.DisplayTitle);

        var state = new ReaderSessionState();
        state.Load(new ReaderLoadResult(
            "sha256:" + new string('a', 64), "pdf-layout/1", "nemalo.pdf.layout/1",
            0, "Page 1", 0, 10, null, false, null, 250,
            Array.Empty<ContentUnit>(), "hello",
            new[] { new ReaderToken(0, "word", "hello", "he", "l", "lo", 0, 0, null, 200, false, false) },
            Array.Empty<ReaderUtterance>()));
        state.Clear();
        Assert.Null(state.Chunk);
        Assert.Equal(0, state.TokenIndex);
        Assert.False(state.IsPlaying);

        using var reader = new StringReader("{\"jsonrpc\":\"2.0\",\"id\":99,\"result\":{}}\n");
        using var writer = new StringWriter();
        await using var client = new RpcClient(reader, writer);
        await Assert.ThrowsAsync<InvalidOperationException>(() => client.CallRawAsync("speech.status", cancellationToken: TestContext.Current.CancellationToken));
        await Assert.ThrowsAsync<ObjectDisposedException>(() => client.CallRawAsync("speech.status", cancellationToken: TestContext.Current.CancellationToken));
    }

    private sealed class BlockingFaultingReader : TextReader
    {
        private readonly TaskCompletionSource<int> _pendingRead = new(TaskCreationOptions.RunContinuationsAsynchronously);

        public override async ValueTask<int> ReadAsync(Memory<char> buffer, CancellationToken cancellationToken = default)
        {
            return await _pendingRead.Task.ConfigureAwait(false);
        }

        public void CompleteWithException(Exception ex) => _pendingRead.TrySetException(ex);
    }

    [Fact]
    public async Task Wave72CancellationAbortsWaitClosesStreamAndObservesFaultedReader()
    {
        using var reader = new BlockingFaultingReader();
        using var writer = new StringWriter();
        await using var client = new RpcClient(reader, writer);

        using var cts = new CancellationTokenSource(TimeSpan.FromMilliseconds(50));
        await Assert.ThrowsAnyAsync<OperationCanceledException>(() => client.CallRawAsync("speech.status", cancellationToken: cts.Token));

        // Subsequent call must observe closed stream immediately.
        await Assert.ThrowsAsync<ObjectDisposedException>(() => client.CallRawAsync("speech.status", cancellationToken: TestContext.Current.CancellationToken));

        // Faulting the abandoned read task must not escalate as an unobserved task exception.
        reader.CompleteWithException(new IOException("late read failure"));
        await Task.Delay(50, TestContext.Current.CancellationToken);
        GC.Collect();
        GC.WaitForPendingFinalizers();
    }
}
