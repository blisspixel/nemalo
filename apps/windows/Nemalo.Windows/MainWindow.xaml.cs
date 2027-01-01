using System.Text.Json;
using Microsoft.UI.Dispatching;
using Microsoft.UI.Text;
using Microsoft.UI.Xaml;
using Microsoft.UI.Xaml.Automation;
using Microsoft.UI.Xaml.Controls;
using Microsoft.UI.Xaml.Documents;
using Microsoft.UI.Xaml.Input;
using Microsoft.UI.Xaml.Media;
using Microsoft.UI.Xaml.Media.Imaging;
using Nemalo.Core;
using Windows.ApplicationModel.DataTransfer;
using Windows.Storage.Pickers;
using Windows.Storage.Streams;
using Windows.System;
using Windows.UI;
using Windows.UI.ViewManagement;
using WinRT.Interop;

namespace Nemalo.Windows;

public sealed partial class MainWindow : Window
{
    private readonly ReaderSessionState _readerState = new();
    private readonly WindowsSpeechEngine _speechEngine = new();
    private readonly UISettings _uiSettings = new();
    private readonly DispatcherTimer _pacingTimer = new();

    private RpcClient? _rpc;
    private ThemeSpec? _themeSpec;
    private DesktopPreferences _prefs;
    private string _themeMode = "system";
    private string? _coreBinaryPath;
    private string? _libraryPath;
    private string? _libraryId;
    private int _openAttempt;
    private int _libraryEpoch;
    private int _draftGeneration;
    private bool _supportsBoundBookmarks;
    private ReaderBookmarks? _readerBookmarks;
    private ReaderBookmarks? _openingBookmarks;
    private (string Root, string Id, string Asset)? _draftKey;
    private readonly Dictionary<(string Root, string Id, string Asset), string> _drafts = new();
    private bool _networkAllowed;
    private bool _suppressNetworkEvent;
    private int _coreGeneration;
    private bool _closed;
    private int _loadGeneration;
    private int _playbackGeneration;
    private bool _autoContinuing;
    private bool _focusMode;
    private bool _suppressUnitEvent;
    private string? _previewedReadingListPath;
    private string? _previewedReadingListEntryId;
    private int _readingListPreviewGen;
    private ManagedHolding? _selectedHolding;
    private BookmarkEntry? _selectedBookmark;
    private string? _pendingImportPlan;
    private string? _pendingImportSource;
    private DiscoveryEvaluation? _currentEvaluation;
    private OfferedFile? _selectedOfferedFile;
    private IReadOnlyList<LocateMatch> _locateMatches = Array.Empty<LocateMatch>();
    private int _locateIndex = -1;
    private CancellationTokenSource? _speechCts;
    private int _coverRequestId;
    private ReaderLoadResult? _renderedChunk;
    private string? _renderedThemeKey;
    private readonly Dictionary<int, (Run Run, string Kind)> _tokenRuns = new();
    private readonly List<int> _highlightedTokens = new();
    private bool _pendingScrollToActive;
    private string? _tocAssetId;
    private ContentNavigationResult? _tocNavigation;
    private IReadOnlyList<NavigationChoice> _navChoices = Array.Empty<NavigationChoice>();
    private ReadingListEntryStatus? _selectedReadingListEntry;
    private ReadingNoteBatchView? _selectedNotesBatch;
    private string? _pendingNotesImportPlan;
    private string? _pendingNotesImportInput;
    private string? _pendingCompactPlan;

    public MainWindow()
    {
        InitializeComponent();
        BookmarkNoteBox.TextChanging += (_, _) =>
        {
            _draftGeneration++;
            _readerBookmarks?.DraftChanged();
        };
        LibraryPathBox.TextChanging += (_, _) => _openAttempt++;
        UpdateBookmarkControl();

        _prefs = DesktopPreferences.Load();
        _themeMode = _prefs.ThemeMode;
        _libraryPath = _prefs.LastLibraryPath;
        if (!string.IsNullOrWhiteSpace(_libraryPath))
        {
            LibraryPathBox.Text = _libraryPath;
        }
        ProseTextBlock.FontSize = _prefs.FontSize;
        ProseTextBlock.LineHeight = _prefs.FontSize * 1.65;
        _readerState.AdjustRate(_prefs.RateWpm - ReaderSessionState.DefaultRate);
        MeasurePicker.SelectedIndex = _prefs.MeasureIndex;

        _pacingTimer.Tick += OnPacingTick;
        _speechEngine.WordBoundaryReached += OnSpeechWordBoundary;
        _uiSettings.ColorValuesChanged += OnSystemColorValuesChanged;
        Closed += OnWindowClosed;

        ApplyTheme();
        var userDataDir = Path.Combine(Environment.GetFolderPath(Environment.SpecialFolder.LocalApplicationData), "nemalo");
        ReadingListPathBox.Text = Path.Combine(userDataDir, "reading-list.json");
        NotesStorePathBox.Text = Path.Combine(userDataDir, "reading-notes.json");
        ImportSourceBox.TextChanged += (_, _) =>
        {
            _pendingImportPlan = null;
            _pendingImportSource = null;
            ApplyImportButton.IsEnabled = false;
        };
        NotesInputPathBox.TextChanged += (_, _) =>
        {
            _pendingNotesImportPlan = null;
            _pendingNotesImportInput = null;
            ApplyNotesImportButton.IsEnabled = false;
        };
        NotesStorePathBox.TextChanged += (_, _) =>
        {
            _pendingNotesImportPlan = null;
            _pendingNotesImportInput = null;
            _selectedNotesBatch = null;
            ApplyNotesImportButton.IsEnabled = false;
            RemoveNotesBatchButton.IsEnabled = false;
            NotesBatchesList.ItemsSource = null;
        };
        ReadingListPathBox.TextChanged += (_, _) =>
        {
            _readingListPreviewGen++;
            _previewedReadingListPath = null;
            _previewedReadingListEntryId = null;
            _selectedReadingListEntry = null;
            ReadingListListView.ItemsSource = null;
            ReadingListOpenPreviewText.Text = string.Empty;
            PreviewOpenReadingListButton.IsEnabled = false;
            ConfirmOpenReadingListButton.IsEnabled = false;
            RemoveReadingListButton.IsEnabled = false;
        };
        NavView.SelectedItem = NavView.MenuItems[0];
        _ = InitializeCoreAsync(allowNetwork: false);
    }

    private void SavePreferences()
    {
        _prefs = new DesktopPreferences(
            ThemeMode: _themeMode,
            FontSize: ProseTextBlock.FontSize,
            MeasureIndex: MeasurePicker.SelectedIndex >= 0 ? MeasurePicker.SelectedIndex : 1,
            RateWpm: _readerState.RateWpm,
            LastLibraryPath: _libraryPath).Sanitized();
        _prefs.Save();
    }

    private async Task InitializeCoreAsync(bool allowNetwork)
    {
        var expectedCoreGen = ++_coreGeneration;
        _supportsBoundBookmarks = false;
        _openAttempt++;
        _libraryEpoch++;
        RetireBookmarks();
        StopPlayback();
        _tocAssetId = null;
        _tocNavigation = null;
        if (_rpc is not null)
        {
            var old = _rpc;
            _rpc = null;
            await old.DisposeAsync();
        }
        if (expectedCoreGen != _coreGeneration || _closed)
        {
            return;
        }

        _coreBinaryPath ??= CoreLocator.ResolveBinary();
        if (string.IsNullOrWhiteSpace(_coreBinaryPath))
        {
            if (_closed)
            {
                return;
            }
            _networkAllowed = false;
            SyncNetworkToggle();
            UpdateNetworkBadge();
            CoreStatusText.Text = "nemalo.exe not found (set NEMALO_CORE_BIN or place next to app)";
            ShowBanner("Nemalo core binary not found. Place nemalo.exe beside Nemalo.Windows.exe or set NEMALO_CORE_BIN.", InfoBarSeverity.Warning);
            return;
        }

        RpcClient? started = null;
        try
        {
            started = RpcClient.Start(_coreBinaryPath, _libraryPath, allowNetwork, _themeMode);
            if (_closed || expectedCoreGen != _coreGeneration)
            {
                _rpc = null;
                await started.DisposeAsync();
                return;
            }
            _rpc = started;
            var hello = await started.CallAsync<HelloResult>("system.hello");
            if (expectedCoreGen != _coreGeneration || _closed)
            {
                return;
            }
            _supportsBoundBookmarks = ReaderBookmarks.Supported(hello.Methods);
            UpdateBookmarkControl();
            CoreStatusText.Text = $"Core {hello.Release.Version} ({hello.Protocol})";
            _networkAllowed = allowNetwork;
            SyncNetworkToggle();
            UpdateNetworkBadge();

            try
            {
                var themeRes = await started.CallAsync<ThemeResult>("theme.spec");
                if (expectedCoreGen != _coreGeneration || _closed)
                {
                    return;
                }
                _themeSpec = themeRes.Spec;
                if (_themeMode == "system" && !string.IsNullOrWhiteSpace(themeRes.ConfiguredMode))
                {
                    _themeMode = ThemePaletteResolver.NormalizeMode(themeRes.ConfiguredMode);
                }
            }
            catch
            {
                // Keep default palette when optional theme.spec query fails.
            }
            if (_closed || expectedCoreGen != _coreGeneration)
            {
                return;
            }
            ApplyTheme();

            if (string.IsNullOrWhiteSpace(_libraryPath) && !string.IsNullOrWhiteSpace(hello.ConfiguredLibrary))
            {
                _libraryPath = hello.ConfiguredLibrary;
                LibraryPathBox.Text = _libraryPath;
            }

            await RefreshDoctorAsync();
            if (expectedCoreGen != _coreGeneration || _closed)
            {
                return;
            }
            if (!string.IsNullOrWhiteSpace(_libraryPath))
            {
                await RefreshLibraryOverviewAsync();
            }
        }
        catch (Exception ex)
        {
            if (started is not null && ReferenceEquals(_rpc, started))
            {
                _rpc = null;
                await started.DisposeAsync();
            }
            if (expectedCoreGen == _coreGeneration && !_closed)
            {
                _networkAllowed = false;
                SyncNetworkToggle();
                UpdateNetworkBadge();
                CoreStatusText.Text = "Core failed to start";
                ShowBanner($"Unable to start Nemalo core: {ex.Message}", InfoBarSeverity.Error);
            }
        }
    }

    private void SyncNetworkToggle()
    {
        _suppressNetworkEvent = true;
        NetworkToggle.IsOn = _networkAllowed;
        _suppressNetworkEvent = false;
    }

    private async Task RefreshDoctorAsync()
    {
        if (_rpc is null)
        {
            return;
        }
        var doc = await _rpc.CallAsync<DoctorReport>("doctor.report");
        var availableCaps = doc.Capabilities.Where(c => c.Available).Select(c => c.Name);
        DoctorSummaryText.Text =
            $"Platform: {doc.Platform}  |  Security: {doc.SecurityStatus}\n" +
            $"Scanner guidance: {doc.ScannerRecommendation}\n" +
            $"Available capabilities: {string.Join(", ", availableCaps)}";

        var sigSummary = doc.Signatures?.DisplaySummary
            ?? (!string.IsNullOrWhiteSpace(doc.ScannerSetup) ? $"Scanner setup: {doc.ScannerSetup}" : $"Security status: {doc.SecurityStatus}");
        DoctorSignaturesText.Text = $"{doc.Platform}  |  Go {doc.Go}\n{sigSummary}";
        CapabilitiesList.ItemsSource = doc.Capabilities;

        SpeechBadgeText.Text = _speechEngine.IsAvailable
            ? $"Read Aloud: Offline ({_speechEngine.ActiveVoiceName})"
            : "Read Aloud: No Windows speech voice installed";
    }

    private async Task RefreshLibraryOverviewAsync()
    {
        var epoch = _libraryEpoch;
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        try
        {
            var state = await _rpc.CallAsync<LibraryState>("library.status", new { library = _libraryPath });
            if (_closed || epoch != _libraryEpoch) return;
            if (state.Root != _libraryPath || state.Status != "initialized" ||
                string.IsNullOrWhiteSpace(state.LibraryId) || (_libraryId != null && state.LibraryId != _libraryId))
            {
                RetireBookmarks();
                ClearLibraryOverviewViews();
                LibraryStateSummary.Text = "Verify the library path and open the library again.";
                return;
            }
            _libraryId = state.LibraryId;
            var jSummary = string.Empty;
            if (state.Journals is { Count: > 0 })
            {
                var maxPct = state.Journals.Max(j => j.Percent);
                var anyWarn = state.Journals.Any(j => j.Warning);
                jSummary = anyWarn
                    ? $"  |  Journals: max {maxPct}% (WARNING >= 90%)"
                    : $"  |  Journals: max {maxPct}%";
                JournalsList.ItemsSource = state.Journals;
            }
            else
            {
                JournalsList.ItemsSource = Array.Empty<JournalUsage>();
            }
            LibraryStateSummary.Text = $"Status: {state.Status}  |  Library ID: {state.LibraryId ?? "none"}  |  Journal records: {state.JournalRecords}{jSummary}";

            SavePreferences();
            await LoadHoldingsAsync();
            if (!_closed && epoch == _libraryEpoch) await RefreshBookmarksAsync();
        }
        catch (Exception ex)
        {
            if (_closed || epoch != _libraryEpoch) return;
            ClearLibraryOverviewViews();
            LibraryStateSummary.Text = $"Unable to inspect library: {ex.Message}";
        }
    }

    private void ClearLibraryOverviewViews()
    {
        HoldingsList.ItemsSource = Array.Empty<ManagedHolding>();
        _selectedHolding = null;
        CoverImage.Source = null;
        CoverImage.Visibility = Visibility.Collapsed;
        DetailTitle.Text = "Select a holding";
        DetailMeta.Text = string.Empty;
        DetailId.Text = string.Empty;
        DetailAccessibilityText.Text = string.Empty;
        DetailAccessibilityText.Visibility = Visibility.Collapsed;
        BookmarksList.ItemsSource = Array.Empty<BookmarkEntry>();
        _selectedBookmark = null;
        EnableBookmarksButton.Content = "Enable Bookmarks";
        EnableBookmarksButton.IsEnabled = true;
        ResumeBookmarkButton.IsEnabled = false;
        DeleteBookmarkButton.IsEnabled = false;
    }

    private void ResetLibraryScopedState()
    {
        _libraryEpoch++;
        StopPlayback();
        RetireBookmarks();
        SwitchBookmarkDraft(null);
        _loadGeneration++;
        _readerState.Clear();
        _renderedChunk = null;
        _tocAssetId = null;
        _tocNavigation = null;
        _navChoices = Array.Empty<NavigationChoice>();
        UnitPicker.ItemsSource = _navChoices;
        PrevChapterButton.IsEnabled = false;
        NextChapterButton.IsEnabled = false;
        _locateMatches = Array.Empty<LocateMatch>();
        _locateIndex = -1;
        FindStatusText.Text = string.Empty;
        PrevMatchButton.IsEnabled = false;
        NextMatchButton.IsEnabled = false;
        PassagesList.ItemsSource = Array.Empty<PassageHit>();
        PassagesCard.Visibility = Visibility.Collapsed;
        JournalsList.ItemsSource = Array.Empty<JournalUsage>();
        JobsList.ItemsSource = Array.Empty<object>();
        LibraryCheckOutput.Text = string.Empty;
        EvidenceCheckOutput.Text = string.Empty;
        _pendingCompactPlan = null;
        ApplyCompactButton.IsEnabled = false;
        _pendingImportPlan = null;
        _pendingImportSource = null;
        ApplyImportButton.IsEnabled = false;
        _pendingNotesImportPlan = null;
        _pendingNotesImportInput = null;
        ApplyNotesImportButton.IsEnabled = false;
        _selectedReadingListEntry = null;
        PreviewOpenReadingListButton.IsEnabled = false;
        ConfirmOpenReadingListButton.IsEnabled = false;
        RemoveReadingListButton.IsEnabled = false;
        _selectedNotesBatch = null;
        RemoveNotesBatchButton.IsEnabled = false;
        ClearLibraryOverviewViews();
        RenderReader();
    }

    private async Task RefreshBookmarksAsync()
    {
        var epoch = _libraryEpoch;
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        try
        {
            var state = await _rpc.CallAsync<BookmarkState>("bookmarks.list", new { library = _libraryPath });
            if (_closed || epoch != _libraryEpoch) return;
            if (state.Library != _libraryPath || state.LibraryId != _libraryId)
            {
                RetireBookmarks();
                ClearLibraryOverviewViews();
                LibraryStateSummary.Text = "Library changed. Open the original library to review bookmarks.";
                return;
            }
            EnableBookmarksButton.Content = state.Enabled ? "Bookmarks Enabled" : "Enable Bookmarks";
            EnableBookmarksButton.IsEnabled = !state.Enabled;
            BookmarksList.ItemsSource = state.Bookmarks ?? Array.Empty<BookmarkEntry>();
        }
        catch (Exception)
        {
            if (_closed || epoch != _libraryEpoch) return;
            EnableBookmarksButton.Content = "Enable Bookmarks";
            EnableBookmarksButton.IsEnabled = true;
            BookmarksList.ItemsSource = Array.Empty<BookmarkEntry>();
        }
        _selectedBookmark = null;
        ResumeBookmarkButton.IsEnabled = false;
        DeleteBookmarkButton.IsEnabled = false;
    }

    private async Task LoadHoldingsAsync()
    {
        var epoch = _libraryEpoch;
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        var format = (FormatFilterBox.SelectedItem as ComboBoxItem)?.Content?.ToString() ?? "all";
        var page = await _rpc.CallAsync<ManagedPage>("library.holdings", new
        {
            library = _libraryPath,
            query = LibraryQueryBox.Text?.Trim() ?? string.Empty,
            format,
            limit = 100,
        });
        if (_closed || epoch != _libraryEpoch || page.Library != _libraryPath || page.LibraryId != _libraryId) return;
        HoldingsList.ItemsSource = page.Holdings;
    }

    private void OnNavSelectionChanged(NavigationView sender, NavigationViewSelectionChangedEventArgs args)
    {
        if (args.SelectedItemContainer?.Tag is not string tag)
        {
            return;
        }
        if (tag != "reader")
        {
            StopPlayback();
        }
        HomePanel.Visibility = tag == "home" ? Visibility.Visible : Visibility.Collapsed;
        LibraryPanel.Visibility = tag == "library" ? Visibility.Visible : Visibility.Collapsed;
        ReaderPanel.Visibility = tag == "reader" ? Visibility.Visible : Visibility.Collapsed;
        DiscoverPanel.Visibility = tag == "discover" ? Visibility.Visible : Visibility.Collapsed;
        ListsPanel.Visibility = tag == "lists" ? Visibility.Visible : Visibility.Collapsed;
        HealthPanel.Visibility = tag == "health" ? Visibility.Visible : Visibility.Collapsed;
        if (tag == "lists")
        {
            _ = RefreshReadingListAsync();
            _ = RefreshNotesAsync();
        }
    }

    private async void OnBrowseLibraryClick(object sender, RoutedEventArgs e)
    {
        try
        {
            var picker = new FolderPicker();
            picker.FileTypeFilter.Add("*");
            InitializeWithWindow.Initialize(picker, WindowNative.GetWindowHandle(this));
            var folder = await picker.PickSingleFolderAsync();
            if (folder is not null)
            {
                LibraryPathBox.Text = folder.Path;
                await TryOpenLibraryAsync(folder.Path, initialize: false);
            }
        }
        catch (Exception ex)
        {
            ShowBanner($"Folder picker unavailable: {ex.Message}", InfoBarSeverity.Warning);
        }
    }

    private async void OnOpenLibraryClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null)
        {
            return;
        }
        var path = LibraryPathBox.Text?.Trim();
        if (string.IsNullOrWhiteSpace(path))
        {
            ShowBanner("Choose a library directory first.", InfoBarSeverity.Warning);
            return;
        }
        await TryOpenLibraryAsync(path, initialize: true);
    }

    private async Task TryOpenLibraryAsync(string path, bool initialize)
    {
        var rpc = _rpc;
        if (rpc is null) return;
        var attempt = ++_openAttempt;
        bool Current() => !_closed && attempt == _openAttempt && ReferenceEquals(rpc, _rpc);
        try
        {
            var root = Path.TrimEndingDirectorySeparator(Path.GetFullPath(path));
            var state = await rpc.CallAsync<LibraryState>("library.status", new { library = root });
            if (!Current()) return;
            if (initialize && state.Root == root && (state.Status is "not_initialized" or "initialization_pending"))
            {
                state = await rpc.CallAsync<LibraryState>("library.init", new { library = root });
                if (!Current()) return;
            }
            if (state.Status != "initialized" || state.Root != root || string.IsNullOrWhiteSpace(state.LibraryId))
            {
                ShowBanner("Library not opened. Check the folder or select Open to initialize it.", InfoBarSeverity.Warning);
                return;
            }
            _libraryPath = root;
            _libraryId = state.LibraryId;
            ResetLibraryScopedState();
            SavePreferences();
            ShowBanner($"Library ready ({state.Status}).", InfoBarSeverity.Success);
            await RefreshLibraryOverviewAsync();
        }
        catch (Exception ex)
        {
            if (Current()) ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnEnableBookmarksClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        try
        {
            await _rpc.CallAsync<BookmarkState>("bookmarks.enable", new { library = _libraryPath });
            await RefreshBookmarksAsync();
            ShowBanner("Explicit bookmarks enabled for this library.", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private void OnBookmarkSelectionChanged(object sender, SelectionChangedEventArgs e)
    {
        _selectedBookmark = BookmarksList.SelectedItem as BookmarkEntry;
        var hasSelection = _selectedBookmark is not null;
        ResumeBookmarkButton.IsEnabled = hasSelection;
        DeleteBookmarkButton.IsEnabled = hasSelection;
    }

    private async void OnBookmarkClick(object sender, ItemClickEventArgs e)
    {
        if (e.ClickedItem is not BookmarkEntry bm)
        {
            return;
        }
        await ResumeBookmarkAsync(bm.AssetId);
    }

    private async void OnResumeSelectedBookmarkClick(object sender, RoutedEventArgs e)
    {
        if (_selectedBookmark is null)
        {
            return;
        }
        await ResumeBookmarkAsync(_selectedBookmark.AssetId);
    }

    private static string ReaderNavigationRepresentation(string? representation) =>
        !string.IsNullOrWhiteSpace(representation) &&
        representation.StartsWith("epub-", StringComparison.OrdinalIgnoreCase)
            ? "epub-text/2"
            : (!string.IsNullOrWhiteSpace(representation) ? representation : "epub-text/2");

    private async Task ResumeBookmarkAsync(string assetId)
    {
        var epoch = _libraryEpoch;
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath) || string.IsNullOrWhiteSpace(assetId))
        {
            return;
        }
        var generation = ++_loadGeneration;
        try
        {
            var resumed = await _rpc.CallAsync<BookmarkResumeResult>("bookmarks.resume", new
            {
                library = _libraryPath,
                asset_id = assetId,
            });
            if (_closed || epoch != _libraryEpoch || generation != _loadGeneration || resumed.Bookmark?.AssetId != assetId) return;
            if (!string.Equals(resumed.Status, "restored", StringComparison.OrdinalIgnoreCase))
            {
                ShowBanner(resumed.Detail ?? $"Bookmark could not be restored ({resumed.Status}).", InfoBarSeverity.Warning);
                return;
            }
            var bm = resumed.Bookmark;
            var normalizeEpub = !string.IsNullOrWhiteSpace(bm.Representation) &&
                bm.Representation.StartsWith("epub-", StringComparison.OrdinalIgnoreCase) &&
                !string.Equals(bm.Representation, "epub-text/2", StringComparison.OrdinalIgnoreCase);
            await OpenReaderChunkAsync(
                bm.AssetId,
                bm.Unit,
                bm.Offset,
                cursor: normalizeEpub ? null : bm.Cursor,
                representation: normalizeEpub ? "epub-text/2" : bm.Representation, openBook: true);
        }
        catch (Exception ex)
        {
            if (!_closed && epoch == _libraryEpoch && generation == _loadGeneration)
            {
                ShowBanner($"Cannot resume bookmark: {ex.Message}", InfoBarSeverity.Warning);
            }
        }
    }

    private async void OnDeleteSelectedBookmarkClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || _selectedBookmark is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        try
        {
            await _rpc.CallAsync<BookmarkState>("bookmarks.delete", new
            {
                library = _libraryPath,
                asset_id = _selectedBookmark.AssetId,
            });
            await RefreshBookmarksAsync();
            ShowBanner("Deleted explicit bookmark.", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnFilterLibraryClick(object sender, RoutedEventArgs e)
    {
        PassagesCard.Visibility = Visibility.Collapsed;
        try
        {
            await LoadHoldingsAsync();
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnSearchPassagesClick(object sender, RoutedEventArgs e)
    {
        var epoch = _libraryEpoch;
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        var q = LibraryQueryBox.Text?.Trim();
        if (string.IsNullOrWhiteSpace(q))
        {
            ShowBanner("Enter search words to search passages offline.", InfoBarSeverity.Informational);
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<PassageResult>("content.search", new
            {
                library = _libraryPath,
                query = q,
                limit = 25,
            });
            if (_closed || epoch != _libraryEpoch) return;
            PassagesHeader.Text = $"Passage Matches ({res.Hits.Count}, {res.Status})";
            PassagesList.ItemsSource = res.Hits;
            PassagesCard.Visibility = Visibility.Visible;
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnHoldingSelectionChanged(object sender, SelectionChangedEventArgs e)
    {
        var coverReq = ++_coverRequestId;
        _selectedHolding = HoldingsList.SelectedItem as ManagedHolding;
        CoverImage.Visibility = Visibility.Collapsed;
        CoverImage.Source = null;

        if (_selectedHolding is null)
        {
            DetailTitle.Text = "Select a holding";
            DetailMeta.Text = string.Empty;
            DetailId.Text = string.Empty;
            DetailAccessibilityText.Visibility = Visibility.Collapsed;
            DetailAccessibilityText.Text = string.Empty;
            ReadHoldingButton.Content = "Open in Reader";
            ReadHoldingButton.IsEnabled = false;
            OpenExternalButton.IsEnabled = false;
            ExportVerifiedButton.IsEnabled = false;
            CopyCitationButton.IsEnabled = false;
            return;
        }

        DetailTitle.Text = _selectedHolding.DisplayTitle;
        var formatHint = _selectedHolding.IsBuiltInReadable
            ? string.Empty
            : "\nExternal/audio format: open verified copy externally or export a verified copy.";
        DetailMeta.Text = _selectedHolding.DisplayMeta
            + (!string.IsNullOrWhiteSpace(_selectedHolding.Reason) ? $"\nReason: {_selectedHolding.Reason}" : string.Empty)
            + formatHint;
        DetailId.Text = $"Asset ID: {_selectedHolding.Id}";
        DetailAccessibilityText.Visibility = Visibility.Collapsed;
        DetailAccessibilityText.Text = string.Empty;
        ReadHoldingButton.Content = _selectedHolding.IsBuiltInReadable ? "Open in Reader" : "Open in Reader (EPUB/PDF only)";
        ReadHoldingButton.IsEnabled = _selectedHolding.IsBuiltInReadable;
        OpenExternalButton.IsEnabled = true;
        ExportVerifiedButton.IsEnabled = true;
        CopyCitationButton.IsEnabled = true;

        var selectedId = _selectedHolding.Id;
        if (_rpc is not null && !string.IsNullOrWhiteSpace(_libraryPath) && _selectedHolding.Format.Equals("epub", StringComparison.OrdinalIgnoreCase))
        {
            try
            {
                var cover = await _rpc.CallAsync<CoverResult>("content.cover", new
                {
                    catalog = _libraryPath,
                    asset_id = selectedId,
                });
                if (coverReq != _coverRequestId || _selectedHolding?.Id != selectedId)
                {
                    return;
                }
                if (!string.IsNullOrWhiteSpace(cover.DataBase64))
                {
                    var bytes = Convert.FromBase64String(cover.DataBase64);
                    using var stream = new InMemoryRandomAccessStream();
                    using (var writer = new DataWriter(stream.GetOutputStreamAt(0)))
                    {
                        writer.WriteBytes(bytes);
                        await writer.StoreAsync();
                    }
                    stream.Seek(0);
                    var bmp = new BitmapImage();
                    await bmp.SetSourceAsync(stream);
                    if (coverReq != _coverRequestId || _selectedHolding?.Id != selectedId)
                    {
                        return;
                    }
                    CoverImage.Source = bmp;
                    CoverImage.Visibility = Visibility.Visible;
                }
            }
            catch
            {
                // Missing or unreadable covers are silently omitted without failing inspection.
            }
        }
    }

    private async void OnReadSelectedHoldingClick(object sender, RoutedEventArgs e)
    {
        if (_selectedHolding is null)
        {
            return;
        }
        await OpenReaderChunkAsync(_selectedHolding.Id, unit: 0, offset: 0, cursor: null, openBook: true);
    }

    private async void OnPassageHitClick(object sender, ItemClickEventArgs e)
    {
        if (e.ClickedItem is not PassageHit hit)
        {
            return;
        }
        await OpenReaderChunkAsync(hit.AssetId, hit.Unit, hit.Start, cursor: hit.Cursor, openBook: true);
    }

    private async Task<bool> OpenReaderChunkAsync(
        string assetId,
        int unit,
        int offset,
        string? cursor,
        bool resumePlaybackAfter = false,
        string? representation = null,
        CancellationToken cancellationToken = default,
        bool openBook = false)
    {
        var rpc = _rpc;
        var root = _libraryPath;
        var id = _libraryId;
        if (rpc is null || string.IsNullOrWhiteSpace(root) || string.IsNullOrWhiteSpace(id))
        {
            return false;
        }
        if (!resumePlaybackAfter)
        {
            StopPlayback();
        }
        var expectedGen = ++_loadGeneration;
        var expectedPlaybackGen = _playbackGeneration;
        ReaderBookmarks? opening = null;
        try
        {
            if (openBook)
            {
                RetireBookmarks();
                if (_supportsBoundBookmarks)
                {
                    opening = new ReaderBookmarks(rpc, root, id, assetId);
                    _openingBookmarks = opening;
                    await opening.OpenAsync();
                    if (_closed || _loadGeneration != expectedGen || cancellationToken.IsCancellationRequested) return false;
                    if (!opening.VerifiedLibrary)
                    {
                        ShowBanner("Cannot verify the active library. Open the library again.", InfoBarSeverity.Warning);
                        return false;
                    }
                }
            }
            var chunk = await rpc.CallAsync<ReaderLoadResult>("reader.load", new
            {
                catalog = root,
                asset_id = assetId,
                representation,
                unit,
                offset,
                cursor,
                rate = _readerState.RateWpm,
            }, CancellationToken.None);
            if (cancellationToken.IsCancellationRequested || _loadGeneration != expectedGen)
            {
                return false;
            }
            if (resumePlaybackAfter && (_playbackGeneration != expectedPlaybackGen || ReaderPanel.Visibility != Visibility.Visible))
            {
                return false;
            }
            if (_closed || chunk.AssetId != assetId || _rpc != rpc || _libraryPath != root || _libraryId != id) return false;
            var previousAssetId = _readerState.Chunk?.AssetId;
            if (openBook)
            {
                SwitchBookmarkDraft((root, id, assetId));
                _readerBookmarks = opening;
                _openingBookmarks = null;
                opening = null;
            }
            _readerState.Load(chunk);
            UpdateBookmarkControl();
            if (!string.Equals(previousAssetId, chunk.AssetId, StringComparison.Ordinal))
            {
                _locateMatches = Array.Empty<LocateMatch>();
                _locateIndex = -1;
                FindStatusText.Text = string.Empty;
                PrevMatchButton.IsEnabled = false;
                NextMatchButton.IsEnabled = false;
            }
            if (chunk.Unit == unit && offset > 0)
            {
                _readerState.JumpToOffset(unit, offset);
                _pendingScrollToActive = true;
            }
            else
            {
                _pendingScrollToActive = false;
            }

            if (chunk.Representation.StartsWith("epub-", StringComparison.OrdinalIgnoreCase))
            {
                if (!string.Equals(_tocAssetId, chunk.AssetId, StringComparison.Ordinal))
                {
                    ContentNavigationResult? nav = null;
                    try
                    {
                        nav = await rpc.CallAsync<ContentNavigationResult>("content.navigation", new
                        {
                            catalog = root,
                            asset_id = chunk.AssetId,
                        }, CancellationToken.None);
                        if (cancellationToken.IsCancellationRequested || _loadGeneration != expectedGen)
                        {
                            return false;
                        }
                    }
                    catch (OperationCanceledException)
                    {
                        return false;
                    }
                    catch
                    {
                        // Gracefully fall back to spine units when navigation is absent or unsupported.
                    }
                    if (cancellationToken.IsCancellationRequested || _loadGeneration != expectedGen)
                    {
                        return false;
                    }
                    _tocAssetId = chunk.AssetId;
                    _tocNavigation = nav;
                }
            }
            else
            {
                _tocAssetId = null;
                _tocNavigation = null;
            }

            _navChoices = NavigationChoice.BuildList(chunk.Units, _tocNavigation);
            var activeOffset = (chunk.Unit == unit && offset > 0) ? offset : chunk.Offset;
            var activeUnitIdx = NavigationChoice.FindActiveIndex(_navChoices, chunk.Unit, activeOffset);
            _suppressUnitEvent = true;
            UnitPicker.ItemsSource = _navChoices;
            UnitPicker.DisplayMemberPath = nameof(NavigationChoice.DisplayLabel);
            if (_navChoices.Count > 0)
            {
                UnitPicker.SelectedIndex = activeUnitIdx;
            }
            PrevChapterButton.IsEnabled = activeUnitIdx > 0;
            NextChapterButton.IsEnabled = activeUnitIdx + 1 < _navChoices.Count;
            _suppressUnitEvent = false;

            if (!resumePlaybackAfter)
            {
                NavView.SelectedItem = NavView.MenuItems[2];
            }
            else if (ReaderPanel.Visibility != Visibility.Visible || _playbackGeneration != expectedPlaybackGen)
            {
                return false;
            }
            if (resumePlaybackAfter)
            {
                _readerState.TogglePlay();
            }
            RenderReader();
            return true;
        }
        catch (OperationCanceledException)
        {
            return false;
        }
        catch (Exception ex)
        {
            if (!_closed && _loadGeneration == expectedGen)
            {
                StopPlayback();
                ShowBanner($"Cannot open in reader: {ex.Message}", InfoBarSeverity.Error);
            }
            return false;
        }
        finally
        {
            if (opening != null)
            {
                opening.Close();
                if (_openingBookmarks == opening) _openingBookmarks = null;
            }
        }
    }

    private async void OnPrevChapterClick(object sender, RoutedEventArgs e)
    {
        var chunk = _readerState.Chunk;
        if (chunk is null || UnitPicker.SelectedIndex <= 0 || UnitPicker.SelectedIndex >= _navChoices.Count)
        {
            return;
        }
        var target = _navChoices[UnitPicker.SelectedIndex - 1];
        await OpenReaderChunkAsync(chunk.AssetId, target.Unit, offset: target.Offset, cursor: null, representation: ReaderNavigationRepresentation(chunk.Representation));
    }

    private async void OnNextChapterClick(object sender, RoutedEventArgs e)
    {
        var chunk = _readerState.Chunk;
        if (chunk is null || UnitPicker.SelectedIndex < 0 || UnitPicker.SelectedIndex + 1 >= _navChoices.Count)
        {
            return;
        }
        var target = _navChoices[UnitPicker.SelectedIndex + 1];
        await OpenReaderChunkAsync(chunk.AssetId, target.Unit, offset: target.Offset, cursor: null, representation: ReaderNavigationRepresentation(chunk.Representation));
    }

    private void OnToggleFindBarClick(object sender, RoutedEventArgs e) => ToggleFindBar();

    private void OnFindInBookShortcut(KeyboardAccelerator sender, KeyboardAcceleratorInvokedEventArgs args)
    {
        if (ReaderPanel.Visibility == Visibility.Visible)
        {
            args.Handled = true;
            ToggleFindBar(forceOpen: true);
        }
    }

    private void ToggleFindBar(bool forceOpen = false)
    {
        var show = forceOpen || FindBarCard.Visibility != Visibility.Visible;
        FindBarCard.Visibility = show ? Visibility.Visible : Visibility.Collapsed;
        if (show)
        {
            FindInBookBox.Focus(FocusState.Programmatic);
        }
    }

    private void OnCloseFindBarClick(object sender, RoutedEventArgs e)
    {
        FindBarCard.Visibility = Visibility.Collapsed;
    }

    private async void OnRunFindInBookClick(object sender, RoutedEventArgs e)
    {
        var chunk = _readerState.Chunk;
        var text = FindInBookBox.Text;
        if (_rpc is null || chunk is null || string.IsNullOrWhiteSpace(_libraryPath) || string.IsNullOrEmpty(text))
        {
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<LocateResult>("content.locate", new
            {
                catalog = _libraryPath,
                asset_id = chunk.AssetId,
                representation = ReaderNavigationRepresentation(chunk.Representation),
                text,
            });
            _locateMatches = res.Matches ?? Array.Empty<LocateMatch>();
            _locateIndex = _locateMatches.Count > 0 ? 0 : -1;
            PrevMatchButton.IsEnabled = _locateMatches.Count > 1;
            NextMatchButton.IsEnabled = _locateMatches.Count > 1;
            if (_locateIndex >= 0)
            {
                await JumpToLocateMatchAsync(_locateIndex);
            }
            else
            {
                FindStatusText.Text = "No exact matches";
            }
        }
        catch (Exception ex)
        {
            _locateMatches = Array.Empty<LocateMatch>();
            _locateIndex = -1;
            PrevMatchButton.IsEnabled = false;
            NextMatchButton.IsEnabled = false;
            FindStatusText.Text = ex.Message;
        }
    }

    private async void OnPrevMatchClick(object sender, RoutedEventArgs e)
    {
        if (_locateMatches.Count == 0)
        {
            return;
        }
        _locateIndex = (_locateIndex - 1 + _locateMatches.Count) % _locateMatches.Count;
        await JumpToLocateMatchAsync(_locateIndex);
    }

    private async void OnNextMatchClick(object sender, RoutedEventArgs e)
    {
        if (_locateMatches.Count == 0)
        {
            return;
        }
        _locateIndex = (_locateIndex + 1) % _locateMatches.Count;
        await JumpToLocateMatchAsync(_locateIndex);
    }

    private async Task JumpToLocateMatchAsync(int index)
    {
        var chunk = _readerState.Chunk;
        if (chunk is null || index < 0 || index >= _locateMatches.Count)
        {
            return;
        }
        var m = _locateMatches[index];
        FindStatusText.Text = $"Match {index + 1}/{_locateMatches.Count} ({m.DisplaySummary})";
        await OpenReaderChunkAsync(chunk.AssetId, m.Unit, m.Start, cursor: m.Cursor);
    }

    private async void OnOpenExternalClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || _selectedHolding is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<ExportResult>("library.open", new
            {
                library = _libraryPath,
                asset_id = _selectedHolding.Id,
            });
            ShowBanner($"Opened verified read-only handoff copy: {res.Path}", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnExportVerifiedClick(object sender, RoutedEventArgs e)
    {
        var holding = _selectedHolding;
        var libraryPath = _libraryPath;
        if (_rpc is null || holding is null || string.IsNullOrWhiteSpace(libraryPath))
        {
            return;
        }
        global::Windows.Storage.StorageFolder? folder;
        try
        {
            var picker = new FolderPicker();
            picker.FileTypeFilter.Add("*");
            InitializeWithWindow.Initialize(picker, WindowNative.GetWindowHandle(this));
            folder = await picker.PickSingleFolderAsync();
        }
        catch (Exception ex)
        {
            ShowBanner($"Folder picker unavailable: {ex.Message}", InfoBarSeverity.Warning);
            return;
        }
        if (folder is null || _rpc is null)
        {
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<ExportResult>("library.export", new
            {
                library = libraryPath,
                asset_id = holding.Id,
                directory = folder.Path,
            });
            var digest = !string.IsNullOrWhiteSpace(res.Sha256) && res.Sha256.Length >= 12 ? res.Sha256[..12] : res.Sha256 ?? "verified";
            ShowBanner($"Exported verified copy ({res.Bytes} bytes, sha256 {digest}...): {res.Path}", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnCopySelectedCitationClick(object sender, RoutedEventArgs e)
    {
        await CopyCitationForAssetAsync(_selectedHolding?.Id);
    }

    private async void OnCopyReaderCitationClick(object sender, RoutedEventArgs e)
    {
        await CopyCitationForAssetAsync(_readerState.Chunk?.AssetId ?? _selectedHolding?.Id);
    }

    private async Task CopyCitationForAssetAsync(string? assetId)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(assetId) || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        var includePackage = VerifyPackageCheckBox.IsChecked == true;
        var format = (CitationFormatBox.SelectedItem as ComboBoxItem)?.Tag?.ToString() ?? "csl";
        try
        {
            var exported = await _rpc.CallAsync<CitationExportResult>("library.citation_export", new
            {
                library = _libraryPath,
                asset_id = assetId,
                include_package = includePackage,
                format,
            });
            var pkg = new DataPackage();
            pkg.SetText(exported.Text);
            Clipboard.SetContent(pkg);

            var a11yNote = string.Empty;
            if (exported.Result.Accessibility is { } a11y)
            {
                var parts = new List<string>();
                if (a11y.ConformsTo is { Count: > 0 }) parts.Add("conforms_to: " + string.Join(", ", a11y.ConformsTo));
                if (a11y.AccessModes is { Count: > 0 }) parts.Add("modes: " + string.Join(", ", a11y.AccessModes));
                if (a11y.Features is { Count: > 0 }) parts.Add("features: " + string.Join(", ", a11y.Features));
                if (parts.Count > 0) a11yNote = "Accessibility declarations: " + string.Join("  |  ", parts);
            }
            if (!string.IsNullOrWhiteSpace(exported.Result.PackageStatus) || !string.IsNullOrWhiteSpace(a11yNote))
            {
                DetailAccessibilityText.Text =
                    (!string.IsNullOrWhiteSpace(exported.Result.PackageStatus) ? $"Package status: {exported.Result.PackageStatus}" : string.Empty) +
                    (!string.IsNullOrWhiteSpace(a11yNote) ? $"\n{a11yNote}" : string.Empty);
                DetailAccessibilityText.Visibility = Visibility.Visible;
            }
            ShowBanner($"Copied {exported.Format.ToUpperInvariant()} citation to clipboard.", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnSaveBookmarkClick(object sender, RoutedEventArgs e)
    {
        await SaveCurrentBookmarkAsync();
    }

    private async void OnBookmarkShortcut(KeyboardAccelerator sender, KeyboardAcceleratorInvokedEventArgs args)
    {
        args.Handled = true;
        await SaveCurrentBookmarkAsync();
    }

    private void RetireBookmarks()
    {
        _openingBookmarks?.Close();
        _openingBookmarks = null;
        _readerBookmarks?.Close();
        _readerBookmarks = null;
        UpdateBookmarkControl();
    }

    private void SwitchBookmarkDraft((string Root, string Id, string Asset)? next)
    {
        if (_draftKey == next) return;
        if (_draftKey is { } old && !string.IsNullOrWhiteSpace(BookmarkNoteBox.Text))
        {
            _drafts[old] = BookmarkNoteBox.Text;
        }
        _draftKey = next;
        BookmarkNoteBox.Text = next is { } key && _drafts.Remove(key, out var draft) ? draft : "";
    }

    private void UpdateBookmarkControl()
    {
        if (_closed) return;
        var session = _readerBookmarks;
        var chunk = _readerState.Chunk;
        var reason = !_supportsBoundBookmarks ? "Bookmark saving requires a core with all four bound bookmark methods."
            : session == null || chunk == null || !session.Matches(_rpc, _libraryPath, _libraryId, chunk.AssetId)
                ? "Open a book to verify the bookmark destination."
            : string.IsNullOrEmpty(chunk.RepresentationId) ? "This reading position has no representation identity."
            : session.Saving ? "Saving bookmark..."
            : session.Ready ? "" : session.Reason;
        SaveBookmarkButton.IsEnabled = reason.Length == 0;
        BookmarkNoteBox.IsEnabled = _draftKey != null;
        BookmarkStatusText.Text = reason;
        BookmarkStatusText.Visibility = reason.Length == 0 ? Visibility.Collapsed : Visibility.Visible;
    }

    private async Task SaveCurrentBookmarkAsync()
    {
        var chunk = _readerState.Chunk;
        var session = _readerBookmarks;
        if (chunk == null || session == null || !session.Ready ||
            !session.Matches(_rpc, _libraryPath, _libraryId, chunk.AssetId) || !SaveBookmarkButton.IsEnabled)
        {
            UpdateBookmarkControl();
            return;
        }
        var tok = _readerState.CurrentToken;
        var revision = _draftGeneration;
        var draft = BookmarkNoteBox.Text;
        var save = session.SaveAsync(chunk, tok?.Unit ?? chunk.Unit, tok?.Offset ?? chunk.Offset, draft);
        UpdateBookmarkControl();
        var result = await save;
        if (_closed) return;
        if (_readerBookmarks != session)
        {
            PreviousBookmarkText.Text = result switch
            {
                BookmarkOutcome.SavedWithNote => "Previous book: location and note saved.",
                BookmarkOutcome.Saved => "Previous book: location saved.",
                BookmarkOutcome.SavedReviewNote or BookmarkOutcome.NoteUnconfirmed =>
                    "Previous book: location saved. Review its note in the original library.",
                _ => "Previous book: check the original library before saving again.",
            };
            PreviousBookmarkText.Visibility = Visibility.Visible;
            return;
        }
        if (result == BookmarkOutcome.SavedWithNote && revision == _draftGeneration && BookmarkNoteBox.Text == draft)
        {
            BookmarkNoteBox.Text = "";
        }
        UpdateBookmarkControl();
        var message = result switch
        {
            BookmarkOutcome.SavedWithNote => "Location and note saved.",
            BookmarkOutcome.Saved => "Location saved. Existing note unchanged.",
            BookmarkOutcome.SavedReviewNote => "Location saved. Note not sent. Review the bookmark on Home.",
            BookmarkOutcome.NoteUnconfirmed => "Location saved. Note unconfirmed. Check the original library before saving again.",
            _ => "Save unconfirmed. Check the original library before saving again.",
        };
        ShowBanner(message, result is BookmarkOutcome.Saved or BookmarkOutcome.SavedWithNote
            ? InfoBarSeverity.Success : InfoBarSeverity.Warning);
        await RefreshBookmarksAsync();
    }

    private async void OnUnitSelectionChanged(object sender, SelectionChangedEventArgs e)
    {
        if (_suppressUnitEvent || _readerState.Chunk is null || UnitPicker.SelectedItem is not NavigationChoice choice)
        {
            return;
        }
        await OpenReaderChunkAsync(_readerState.Chunk.AssetId, choice.Unit, offset: choice.Offset, cursor: null, representation: ReaderNavigationRepresentation(_readerState.Chunk.Representation));
    }

    private async void OnNextChunkClick(object sender, RoutedEventArgs e)
    {
        var chunk = _readerState.Chunk;
        if (chunk is null || string.IsNullOrWhiteSpace(chunk.Continuation))
        {
            return;
        }
        await OpenReaderChunkAsync(chunk.AssetId, chunk.Unit, chunk.EndOffset, cursor: chunk.Continuation);
    }

    private void OnReaderModeChanged(object sender, SelectionChangedEventArgs e)
    {
        if (ProseScrollViewer is null || RsvpStage is null)
        {
            return;
        }
        StopPlayback();
        var mode = ReaderModePicker.SelectedIndex switch
        {
            1 => ReaderMode.GuidedHighlight,
            2 => ReaderMode.SpeedRsvp,
            3 => ReaderMode.ReadAloud,
            _ => ReaderMode.Pages,
        };
        _readerState.SetMode(mode);
        RenderReader();
    }

    private void OnPlayPauseClick(object sender, RoutedEventArgs e)
    {
        if (_readerState.Mode == ReaderMode.Pages)
        {
            ShowBanner("Switch to Guided Highlight, Speed RSVP, or Read Aloud to start paced playback.", InfoBarSeverity.Informational);
            return;
        }
        if (_readerState.IsPlaying || _autoContinuing)
        {
            StopPlayback();
        }
        else
        {
            StartPlayback();
        }
        RenderReader();
    }

    private void StartPlayback()
    {
        _playbackGeneration++;
        _openingBookmarks?.Close();
        _openingBookmarks = null;
        _autoContinuing = false;
        _readerState.TogglePlay();
        if (!_readerState.IsPlaying)
        {
            return;
        }
        if (_readerState.Mode == ReaderMode.ReadAloud)
        {
            _ = RunReadAloudLoopAsync();
            return;
        }
        ScheduleNextTick();
    }

    private void StopPlayback()
    {
        _playbackGeneration++;
        _autoContinuing = false;
        _loadGeneration++;
        _pacingTimer.Stop();
        _readerState.Pause();
        var oldCts = _speechCts;
        _speechCts = null;
        try
        {
            oldCts?.Cancel();
        }
        catch
        {
            // Ignore cancellation race; RunReadAloudLoopAsync disposes its own CTS.
        }
        _speechEngine.Stop();
    }

    private void ScheduleNextTick()
    {
        _pacingTimer.Stop();
        if (!_readerState.IsPlaying || _readerState.Mode is not (ReaderMode.GuidedHighlight or ReaderMode.SpeedRsvp))
        {
            return;
        }
        _pacingTimer.Interval = _readerState.CurrentDwell();
        _pacingTimer.Start();
    }

    private async void OnPacingTick(object? sender, object e)
    {
        _pacingTimer.Stop();
        if (!_readerState.IsPlaying)
        {
            return;
        }
        if (_readerState.AdvanceToken())
        {
            RenderReader();
            ScheduleNextTick();
            return;
        }

        // Seamless auto-continuation across chunk boundaries within a chapter.
        var chunk = _readerState.Chunk;
        var expectedPlaybackGen = _playbackGeneration;
        if (chunk is not null && !string.IsNullOrWhiteSpace(chunk.Continuation))
        {
            _autoContinuing = true;
            var continued = await OpenReaderChunkAsync(chunk.AssetId, chunk.Unit, chunk.EndOffset, cursor: chunk.Continuation, resumePlaybackAfter: true);
            if (_playbackGeneration == expectedPlaybackGen)
            {
                _autoContinuing = false;
            }
            if (continued && _playbackGeneration == expectedPlaybackGen && _readerState.IsPlaying)
            {
                ScheduleNextTick();
                return;
            }
        }
        RenderReader();
    }

    private async Task RunReadAloudLoopAsync()
    {
        var expectedPlaybackGen = _playbackGeneration;
        var prev = _speechCts;
        var cts = new CancellationTokenSource();
        _speechCts = cts;
        try
        {
            prev?.Cancel();
        }
        catch
        {
            // Ignore cancellation race.
        }
        var token = cts.Token;

        try
        {
            while (_readerState.IsPlaying && _playbackGeneration == expectedPlaybackGen && !token.IsCancellationRequested)
            {
                var utt = _readerState.CurrentUtterance;
                if (utt is null)
                {
                    break;
                }
                DispatcherQueue.TryEnqueue(() =>
                {
                    if (!_closed)
                    {
                        RenderReader();
                    }
                });

                var completed = await _speechEngine.SpeakUtteranceAsync(utt.Text, _readerState.RateWpm, token);
                if (!completed || token.IsCancellationRequested || _playbackGeneration != expectedPlaybackGen || !_readerState.IsPlaying)
                {
                    break;
                }
                if (!_readerState.NextSentence())
                {
                    var chunk = _readerState.Chunk;
                    if (chunk is not null && !string.IsNullOrWhiteSpace(chunk.Continuation))
                    {
                        var loaded = new TaskCompletionSource<bool>(TaskCreationOptions.RunContinuationsAsynchronously);
                        var enqueued = DispatcherQueue.TryEnqueue(async () =>
                        {
                            try
                            {
                                if (_closed || token.IsCancellationRequested || !ReferenceEquals(_speechCts, cts) || _playbackGeneration != expectedPlaybackGen)
                                {
                                    loaded.TrySetResult(false);
                                    return;
                                }
                                _autoContinuing = true;
                                var ok = await OpenReaderChunkAsync(
                                    chunk.AssetId,
                                    chunk.Unit,
                                    chunk.EndOffset,
                                    cursor: chunk.Continuation,
                                    resumePlaybackAfter: true,
                                    cancellationToken: token);
                                if (_playbackGeneration == expectedPlaybackGen)
                                {
                                    _autoContinuing = false;
                                }
                                loaded.TrySetResult(ok);
                            }
                            catch
                            {
                                if (_playbackGeneration == expectedPlaybackGen)
                                {
                                    _autoContinuing = false;
                                }
                                loaded.TrySetResult(false);
                            }
                        });
                        if (!enqueued)
                        {
                            loaded.TrySetResult(false);
                        }
                        if (await loaded.Task && _readerState.IsPlaying && _playbackGeneration == expectedPlaybackGen && !token.IsCancellationRequested)
                        {
                            continue;
                        }
                    }
                    break;
                }
            }
        }
        catch (OperationCanceledException)
        {
            // Expected on pause, navigation, or close.
        }
        catch (Exception ex)
        {
            DispatcherQueue.TryEnqueue(() =>
            {
                if (!_closed)
                {
                    ShowBanner($"Read Aloud stopped: {ex.Message}", InfoBarSeverity.Warning);
                }
            });
        }
        finally
        {
            DispatcherQueue.TryEnqueue(() =>
            {
                if (!_closed && ReferenceEquals(_speechCts, cts))
                {
                    _speechCts = null;
                    _readerState.Pause();
                    RenderReader();
                }
            });
            cts.Dispose();
        }
    }

    private void OnSpeechWordBoundary(int start, int length, string sanitizedText)
    {
        DispatcherQueue.TryEnqueue(() =>
        {
            if (_closed)
            {
                return;
            }
            if (_readerState.Mode == ReaderMode.ReadAloud && _readerState.IsPlaying)
            {
                if (!string.IsNullOrEmpty(sanitizedText) && start >= 0 && start < sanitizedText.Length)
                {
                    var len = Math.Min(length, sanitizedText.Length - start);
                    ReaderNoticeText.Text = $"Read Aloud (synthesized): \"{sanitizedText.Substring(start, len)}\"";
                }
            }
        });
    }

    private void OnPrevSentenceClick(object sender, RoutedEventArgs e)
    {
        StopPlayback();
        _readerState.PreviousSentence();
        RenderReader();
    }

    private void OnNextSentenceClick(object sender, RoutedEventArgs e)
    {
        StopPlayback();
        _readerState.NextSentence();
        RenderReader();
    }

    private void OnRateCoarseDownClick(object sender, RoutedEventArgs e) => AdjustReaderRate(-ReaderSessionState.CoarseStep);
    private void OnRateFineDownClick(object sender, RoutedEventArgs e) => AdjustReaderRate(-ReaderSessionState.FineStep);
    private void OnRateFineUpClick(object sender, RoutedEventArgs e) => AdjustReaderRate(ReaderSessionState.FineStep);
    private void OnRateCoarseUpClick(object sender, RoutedEventArgs e) => AdjustReaderRate(ReaderSessionState.CoarseStep);

    private void AdjustReaderRate(int delta)
    {
        _readerState.AdjustRate(delta);
        SavePreferences();
        RenderReader();
    }

    private void OnFontSmallerClick(object sender, RoutedEventArgs e)
    {
        ProseTextBlock.FontSize = Math.Max(14, ProseTextBlock.FontSize - 2);
        ProseTextBlock.LineHeight = ProseTextBlock.FontSize * 1.65;
        SavePreferences();
    }

    private void OnFontLargerClick(object sender, RoutedEventArgs e)
    {
        ProseTextBlock.FontSize = Math.Min(34, ProseTextBlock.FontSize + 2);
        ProseTextBlock.LineHeight = ProseTextBlock.FontSize * 1.65;
        SavePreferences();
    }

    private void OnMeasureChanged(object sender, SelectionChangedEventArgs e)
    {
        if (ProseColumn is null)
        {
            return;
        }
        ProseColumn.MaxWidth = MeasurePicker.SelectedIndex switch
        {
            0 => 560,
            2 => 820,
            _ => 680,
        };
        SavePreferences();
    }

    private void OnToggleFocusModeClick(object sender, RoutedEventArgs e) => ToggleFocusMode();

    private void OnFocusModeShortcut(KeyboardAccelerator sender, KeyboardAcceleratorInvokedEventArgs args)
    {
        args.Handled = true;
        ToggleFocusMode();
    }

    private void OnEscapeShortcut(KeyboardAccelerator sender, KeyboardAcceleratorInvokedEventArgs args)
    {
        if (FindBarCard.Visibility == Visibility.Visible)
        {
            args.Handled = true;
            FindBarCard.Visibility = Visibility.Collapsed;
        }
        else if (ReaderPanel.Visibility == Visibility.Visible && _readerState.IsPlaying)
        {
            args.Handled = true;
            StopPlayback();
            RenderReader();
        }
        else if (_focusMode)
        {
            args.Handled = true;
            ToggleFocusMode();
        }
    }

    private void OnLibraryPathKeyDown(object sender, KeyRoutedEventArgs e)
    {
        if (e.Key == VirtualKey.Enter)
        {
            e.Handled = true;
            OnOpenLibraryClick(sender, e);
        }
    }

    private void OnLibraryQueryKeyDown(object sender, KeyRoutedEventArgs e)
    {
        if (e.Key == VirtualKey.Enter)
        {
            e.Handled = true;
            OnFilterLibraryClick(sender, e);
        }
    }

    private void OnFindInBookKeyDown(object sender, KeyRoutedEventArgs e)
    {
        if (e.Key == VirtualKey.Enter)
        {
            e.Handled = true;
            OnRunFindInBookClick(sender, e);
        }
    }

    private void OnDiscoverQueryKeyDown(object sender, KeyRoutedEventArgs e)
    {
        if (e.Key == VirtualKey.Enter)
        {
            e.Handled = true;
            OnDiscoverSearchClick(sender, e);
        }
    }

    private void OnEvaluateIdKeyDown(object sender, KeyRoutedEventArgs e)
    {
        if (e.Key == VirtualKey.Enter)
        {
            e.Handled = true;
            OnEvaluateSourceClick(sender, e);
        }
    }

    private void OnRootKeyDown(object sender, KeyRoutedEventArgs e)
    {
        if (ReaderPanel.Visibility != Visibility.Visible || _readerState.Chunk is null)
        {
            return;
        }
        var focused = FocusManager.GetFocusedElement(RootGrid.XamlRoot);
        if (focused is TextBox or PasswordBox or RichEditBox or Button or ComboBox or NavigationViewItem or ListViewItem or CheckBox or ToggleSwitch or MenuFlyoutItem)
        {
            return;
        }
        var ctrlDown = (global::Microsoft.UI.Input.InputKeyboardSource.GetKeyStateForCurrentThread(VirtualKey.Control) & global::Windows.UI.Core.CoreVirtualKeyStates.Down) != 0;
        var altDown = (global::Microsoft.UI.Input.InputKeyboardSource.GetKeyStateForCurrentThread(VirtualKey.Menu) & global::Windows.UI.Core.CoreVirtualKeyStates.Down) != 0;
        var shiftDown = (global::Microsoft.UI.Input.InputKeyboardSource.GetKeyStateForCurrentThread(VirtualKey.Shift) & global::Windows.UI.Core.CoreVirtualKeyStates.Down) != 0;
        if (ctrlDown || altDown || shiftDown)
        {
            return;
        }
        switch (e.Key)
        {
            case VirtualKey.Space when _readerState.Mode != ReaderMode.Pages:
                e.Handled = true;
                OnPlayPauseClick(sender, e);
                break;
            case VirtualKey.Left:
                e.Handled = true;
                OnPrevSentenceClick(sender, e);
                break;
            case VirtualKey.Right:
                e.Handled = true;
                OnNextSentenceClick(sender, e);
                break;
            case (VirtualKey)219: // '['
                if (PrevChapterButton.IsEnabled)
                {
                    e.Handled = true;
                    OnPrevChapterClick(sender, e);
                }
                break;
            case (VirtualKey)221: // ']'
                if (NextChapterButton.IsEnabled)
                {
                    e.Handled = true;
                    OnNextChapterClick(sender, e);
                }
                break;
        }
    }

    private void ToggleFocusMode()
    {
        _focusMode = !_focusMode;
        NavView.IsPaneVisible = !_focusMode;
        FocusModeButton.Content = _focusMode ? "Exit Focus" : "Focus";
    }

    private void RenderReader()
    {
        var palette = ActivePalette();
        var accentBrush = BrushFromHex(palette.ReaderAccent);
        var mutedBrush = BrushFromHex(palette.Muted);
        var inkBrush = BrushFromHex(palette.Ink);

        PlayPauseButton.Content = _readerState.IsPlaying ? "Pause" : "Play";
        RateBadgeText.Text = $"{_readerState.RateWpm} WPM";

        if (_readerState.Mode == ReaderMode.ReadAloud)
        {
            ReaderNoticeText.Text = _readerState.IsPlaying
                ? "Read Aloud (synthesized, offline)"
                : "Read Aloud paused (synthesized voice, offline)";
        }
        else if (_readerState.IsSkimming)
        {
            ReaderNoticeText.Text = "Skimming pace (>350 WPM): comprehension drops at high speeds.";
        }
        else
        {
            ReaderNoticeText.Text = string.Empty;
        }

        var chunk = _readerState.Chunk;
        if (chunk is null)
        {
            ProseScrollViewer.Visibility = Visibility.Visible;
            RsvpStage.Visibility = Visibility.Collapsed;
            ProseTextBlock.Blocks.Clear();
            NextChunkButton.IsEnabled = false;
            return;
        }

        NextChunkButton.IsEnabled = !string.IsNullOrWhiteSpace(chunk.Continuation);
        var tok = _readerState.CurrentToken;
        var shownTok = chunk.Tokens.Count == 0 ? 0 : Math.Min(_readerState.TokenIndex + 1, chunk.Tokens.Count);
        ReaderFooterText.Text =
            $"{chunk.UnitLabel}  |  token {shownTok}/{chunk.Tokens.Count}" +
            (tok is not null ? $"  |  unit {tok.Unit + 1}, offset {tok.Offset}" : string.Empty);

        if (_readerState.Mode == ReaderMode.SpeedRsvp)
        {
            ProseScrollViewer.Visibility = Visibility.Collapsed;
            RsvpStage.Visibility = Visibility.Visible;
            RenderRsvpStage(tok, accentBrush, inkBrush, mutedBrush);
            return;
        }

        ProseScrollViewer.Visibility = Visibility.Visible;
        RsvpStage.Visibility = Visibility.Collapsed;
        RenderProseSurface(chunk, accentBrush, inkBrush, mutedBrush);
    }

    private void RenderRsvpStage(ReaderToken? tok, SolidColorBrush accentBrush, SolidColorBrush inkBrush, SolidColorBrush mutedBrush)
    {
        RsvpGuideTop.Foreground = mutedBrush;
        RsvpGuideBottom.Foreground = mutedBrush;
        RsvpBeforeBlock.Foreground = inkBrush;
        RsvpFocusBlock.Foreground = accentBrush;
        RsvpAfterBlock.Foreground = inkBrush;

        if (tok is null)
        {
            AutomationProperties.SetName(RsvpWordGrid, "Current RSVP word: End of chunk");
            RsvpBeforeBlock.Text = string.Empty;
            RsvpFocusBlock.Text = "End of chunk";
            RsvpAfterBlock.Text = string.Empty;
            RsvpContextHint.Text = "Load next chunk or switch back to Pages.";
            return;
        }

        AutomationProperties.SetName(RsvpWordGrid, $"Current RSVP word: {tok.Text}");

        if (tok.Kind == "word" && !string.IsNullOrEmpty(tok.Focus))
        {
            RsvpBeforeBlock.Text = tok.Before ?? string.Empty;
            RsvpFocusBlock.Text = tok.Focus;
            RsvpAfterBlock.Text = tok.After ?? string.Empty;
        }
        else
        {
            RsvpBeforeBlock.Text = string.Empty;
            RsvpFocusBlock.Text = tok.Text;
            RsvpAfterBlock.Text = string.Empty;
        }

        RsvpContextHint.Text = _readerState.IsPlaying
            ? $"{_readerState.RateWpm} WPM  |  Press Pause to hold position"
            : "Paused  |  Press Play to resume with gentle ramp-up";
    }

    private void RenderProseSurface(ReaderLoadResult chunk, SolidColorBrush accentBrush, SolidColorBrush inkBrush, SolidColorBrush mutedBrush)
    {
        var themeKey = $"{_themeMode}:{ActivePalette().Name}";
        if (!ReferenceEquals(_renderedChunk, chunk) || !string.Equals(_renderedThemeKey, themeKey, StringComparison.Ordinal))
        {
            RebuildProseBlocks(chunk, inkBrush, mutedBrush);
            _renderedChunk = chunk;
            _renderedThemeKey = themeKey;
        }

        // Restore previously highlighted runs in O(k) before applying the new highlight.
        foreach (var prevIdx in _highlightedTokens)
        {
            if (_tokenRuns.TryGetValue(prevIdx, out var entry))
            {
                ApplyBaseRunStyle(entry.Run, entry.Kind, inkBrush, mutedBrush);
            }
        }
        _highlightedTokens.Clear();

        if (_readerState.Mode == ReaderMode.GuidedHighlight)
        {
            var idx = _readerState.TokenIndex;
            if (_tokenRuns.TryGetValue(idx, out var entry))
            {
                entry.Run.FontWeight = FontWeights.SemiBold;
                entry.Run.Foreground = accentBrush;
                _highlightedTokens.Add(idx);
            }
        }
        else if (_readerState.Mode == ReaderMode.ReadAloud)
        {
            var activeUtterance = _readerState.CurrentUtterance;
            if (activeUtterance is not null)
            {
                for (var i = activeUtterance.StartIndex; i < activeUtterance.EndIndex; i++)
                {
                    if (_tokenRuns.TryGetValue(i, out var entry))
                    {
                        entry.Run.FontWeight = FontWeights.SemiBold;
                        entry.Run.Foreground = accentBrush;
                        _highlightedTokens.Add(i);
                    }
                }
            }
        }

        // Keep active paragraph comfortably in view during Guided Highlight,
        // Read Aloud, and explicit offset/match/bookmark jumps in Pages mode.
        var shouldScroll = (_readerState.Mode is ReaderMode.GuidedHighlight or ReaderMode.ReadAloud || _pendingScrollToActive)
            && _readerState.TotalParagraphs > 1;
        if (shouldScroll)
        {
            _pendingScrollToActive = false;
            var ratio = (double)_readerState.ActiveParagraphIndex / Math.Max(1, _readerState.TotalParagraphs - 1);
            DispatcherQueue.TryEnqueue(Microsoft.UI.Dispatching.DispatcherQueuePriority.Low, () =>
            {
                if (_closed)
                {
                    return;
                }
                var targetOffset = Math.Clamp(ratio * ProseScrollViewer.ScrollableHeight, 0, ProseScrollViewer.ScrollableHeight);
                ProseScrollViewer.ChangeView(null, targetOffset, null, disableAnimation: false);
            });
        }
    }

    private void RebuildProseBlocks(ReaderLoadResult chunk, SolidColorBrush inkBrush, SolidColorBrush mutedBrush)
    {
        ProseTextBlock.Blocks.Clear();
        _tokenRuns.Clear();
        _highlightedTokens.Clear();

        var para = new Paragraph { Margin = new Thickness(0, 0, 0, 14) };
        for (var i = 0; i < chunk.Tokens.Count; i++)
        {
            var tok = chunk.Tokens[i];
            if (tok.Kind == "break")
            {
                if (tok.Soft)
                {
                    if (para.Inlines.Count > 0)
                    {
                        para.Inlines.Add(new LineBreak());
                    }
                    continue;
                }
                if (para.Inlines.Count > 0)
                {
                    ProseTextBlock.Blocks.Add(para);
                    para = new Paragraph { Margin = new Thickness(0, 0, 0, 14) };
                }
                continue;
            }

            if (para.Inlines.Count > 0 && !tok.Join)
            {
                para.Inlines.Add(new Run { Text = " ", Foreground = inkBrush });
            }

            var run = new Run { Text = tok.Text };
            ApplyBaseRunStyle(run, tok.Kind, inkBrush, mutedBrush);
            _tokenRuns[i] = (run, tok.Kind);
            para.Inlines.Add(run);
        }

        if (para.Inlines.Count > 0)
        {
            ProseTextBlock.Blocks.Add(para);
        }
    }

    private static void ApplyBaseRunStyle(Run run, string kind, SolidColorBrush inkBrush, SolidColorBrush mutedBrush)
    {
        switch (kind)
        {
            case "heading":
                run.FontWeight = FontWeights.SemiBold;
                run.FontStyle = global::Windows.UI.Text.FontStyle.Normal;
                run.Foreground = inkBrush;
                break;
            case "gap":
                run.FontWeight = FontWeights.Normal;
                run.FontStyle = global::Windows.UI.Text.FontStyle.Italic;
                run.Foreground = mutedBrush;
                break;
            default:
                run.FontWeight = FontWeights.Normal;
                run.FontStyle = global::Windows.UI.Text.FontStyle.Normal;
                run.Foreground = inkBrush;
                break;
        }
    }

    private async void OnPickImportFileClick(object sender, RoutedEventArgs e)
    {
        try
        {
            var picker = new FileOpenPicker();
            picker.FileTypeFilter.Add(".epub");
            picker.FileTypeFilter.Add(".pdf");
            picker.FileTypeFilter.Add(".mp3");
            picker.FileTypeFilter.Add(".m4b");
            picker.FileTypeFilter.Add(".m4a");
            picker.FileTypeFilter.Add("*");
            InitializeWithWindow.Initialize(picker, WindowNative.GetWindowHandle(this));
            var file = await picker.PickSingleFileAsync();
            if (file is not null)
            {
                ImportSourceBox.Text = file.Path;
                _pendingImportPlan = null;
                _pendingImportSource = null;
                ApplyImportButton.IsEnabled = false;
            }
        }
        catch (Exception ex)
        {
            ShowBanner($"File picker unavailable: {ex.Message}", InfoBarSeverity.Warning);
        }
    }

    private async void OnPreviewImportClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            ShowBanner("Open an initialized library on Home first.", InfoBarSeverity.Warning);
            return;
        }
        var source = ImportSourceBox.Text?.Trim();
        if (string.IsNullOrWhiteSpace(source))
        {
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<ImportResult>("library.import", new
            {
                library = _libraryPath,
                source,
                apply = false,
            });
            _pendingImportPlan = res.Plan;
            _pendingImportSource = source;
            ApplyImportButton.IsEnabled = !string.IsNullOrWhiteSpace(res.Plan) && !res.AlreadyHeld;
            ImportPreviewText.Text =
                $"Status: {res.Status ?? "unknown"}  |  Format: {res.Format ?? "unknown"}  |  Outcome: {res.WriteOutcome ?? "preview"}  |  Antivirus: {res.Antivirus ?? "not_run"}\n" +
                $"Plan digest: {res.Plan ?? "none"}\n" +
                (res.AlreadyHeld ? "Already held in this library." : "Review plan and press Apply Plan to import (original file is preserved).");
        }
        catch (Exception ex)
        {
            ImportPreviewText.Text = $"Preview failed: {ex.Message}";
            ApplyImportButton.IsEnabled = false;
        }
    }

    private async void OnApplyImportClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath) || string.IsNullOrWhiteSpace(_pendingImportSource) || string.IsNullOrWhiteSpace(_pendingImportPlan))
        {
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<ImportResult>("library.import", new
            {
                library = _libraryPath,
                source = _pendingImportSource,
                apply = true,
                plan = _pendingImportPlan,
            });
            ApplyImportButton.IsEnabled = false;
            _pendingImportPlan = null;
            ImportPreviewText.Text = $"Imported asset {res.AssetId} ({res.Status}, write_outcome={res.WriteOutcome ?? "written"}). Original source preserved.";
            ShowBanner("Import applied cleanly.", InfoBarSeverity.Success);
            await RefreshLibraryOverviewAsync();
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnNetworkToggled(object sender, RoutedEventArgs e)
    {
        if (_suppressNetworkEvent)
        {
            return;
        }
        await InitializeCoreAsync(allowNetwork: NetworkToggle.IsOn);
    }

    private async void OnDiscoverSearchClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null)
        {
            return;
        }
        var query = DiscoverQueryBox.Text?.Trim();
        if (string.IsNullOrWhiteSpace(query))
        {
            return;
        }
        var source = (DiscoverSourcePicker.SelectedItem as ComboBoxItem)?.Tag?.ToString() ?? "openlibrary";
        try
        {
            var page = await _rpc.CallAsync<DiscoveryPage>("discovery.search", new
            {
                source,
                query,
                limit = 20,
            });
            DiscoverResultsList.ItemsSource = page.Results;
        }
        catch (RpcException ex) when (ex.Code == -32003)
        {
            ShowBanner("Network is disabled. Turn on Allow Network above to query online catalogs.", InfoBarSeverity.Informational);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private void OnDiscoverResultSelected(object sender, SelectionChangedEventArgs e)
    {
        if (DiscoverResultsList.SelectedItem is DiscoveryRecord rec)
        {
            EvaluateIdBox.Text = rec.Id;
        }
    }

    private async void OnEvaluateSourceClick(object sender, RoutedEventArgs e)
    {
        await EvaluateSourceAsync(EvaluateIdBox.Text?.Trim());
    }

    private async void OnEditionClicked(object sender, ItemClickEventArgs e)
    {
        if (e.ClickedItem is not DiscoveryEdition ed)
        {
            return;
        }
        EvaluateIdBox.Text = ed.TargetId;
        await EvaluateSourceAsync(ed.TargetId);
    }

    private async Task EvaluateSourceAsync(string? id)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(id))
        {
            return;
        }
        try
        {
            var isGutenberg = id.StartsWith("gutenberg:", StringComparison.OrdinalIgnoreCase);
            var isOlWork = id.StartsWith("openlibrary:OL", StringComparison.OrdinalIgnoreCase) &&
                id.EndsWith("W", StringComparison.OrdinalIgnoreCase);
            var eval = await _rpc.CallAsync<DiscoveryEvaluation>("discovery.evaluate", new
            {
                id,
                files = isGutenberg && _networkAllowed,
                editions = isOlWork,
            });
            _currentEvaluation = eval;
            _selectedOfferedFile = null;
            AcquireFileButton.IsEnabled = false;

            var title = eval.Titles is { Count: > 0 } ? eval.Titles[0] : eval.Id;
            var rights = eval.RightsStatements is { Count: > 0 } ? string.Join("; ", eval.RightsStatements) : "none declared";
            var editionNote = eval.EditionCount > 0 ? $"\nEditions: {eval.EditionCount} declared (click an edition below to inspect)" : string.Empty;
            EvaluationSummaryText.Text =
                $"{title} ({eval.Source})  |  Access: {eval.AccessStatus ?? "unknown"}\n" +
                $"Rights: {rights}\n" +
                $"Landing page: {eval.LandingPage ?? "none"}{editionNote}";

            var editions = eval.Editions ?? Array.Empty<DiscoveryEdition>();
            EditionsList.ItemsSource = editions;
            EditionsList.Visibility = editions.Count > 0 ? Visibility.Visible : Visibility.Collapsed;

            var files = eval.Files ?? Array.Empty<OfferedFile>();
            OfferedFilesList.ItemsSource = files;
            OfferedFilesList.Visibility = files.Count > 0 ? Visibility.Visible : Visibility.Collapsed;
            AcquireRow.Visibility = files.Any(f => f.CanAcquire) ? Visibility.Visible : Visibility.Collapsed;
        }
        catch (RpcException ex) when (ex.Code == -32003)
        {
            ShowBanner("Network is disabled. Turn on Allow Network above to evaluate remote items.", InfoBarSeverity.Informational);
        }
        catch (Exception ex)
        {
            EvaluationSummaryText.Text = $"Evaluation failed: {ex.Message}";
        }
    }

    private void OnOfferedFileSelected(object sender, SelectionChangedEventArgs e)
    {
        _selectedOfferedFile = OfferedFilesList.SelectedItem as OfferedFile;
        AcquireFileButton.IsEnabled = _selectedOfferedFile is { CanAcquire: true };
    }

    private async void OnPickAcquireFolderClick(object sender, RoutedEventArgs e)
    {
        try
        {
            var picker = new FolderPicker();
            picker.FileTypeFilter.Add("*");
            InitializeWithWindow.Initialize(picker, WindowNative.GetWindowHandle(this));
            var folder = await picker.PickSingleFolderAsync();
            if (folder is not null)
            {
                AcquireOutputBox.Text = folder.Path;
            }
        }
        catch (Exception ex)
        {
            ShowBanner($"Folder picker unavailable: {ex.Message}", InfoBarSeverity.Warning);
        }
    }

    private async void OnAcquireSelectedFileClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || _currentEvaluation is null || _selectedOfferedFile is null)
        {
            return;
        }
        var output = AcquireOutputBox.Text?.Trim();
        if (string.IsNullOrWhiteSpace(output))
        {
            ShowBanner("Choose an explicit destination intake folder first.", InfoBarSeverity.Warning);
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<AcquisitionResult>("acquisition.start", new
            {
                source_id = _currentEvaluation.Id,
                source_file = _selectedOfferedFile.Name,
                output,
            });
            var packetPath = !string.IsNullOrWhiteSpace(res.Output) ? res.Output : output;
            ImportSourceBox.Text = packetPath;
            _pendingImportPlan = null;
            _pendingImportSource = null;
            ApplyImportButton.IsEnabled = false;
            ShowBanner($"Acquired into intake packet ({res.Status}, antivirus: {res.Antivirus ?? "unknown"}). Preview Plan above to import.", InfoBarSeverity.Success);
        }
        catch (RpcException ex) when (ex.Code == -32003)
        {
            ShowBanner("Network is disabled. Turn on Allow Network to acquire selected files.", InfoBarSeverity.Informational);
        }
        catch (Exception ex)
        {
            ShowBanner($"Acquisition failed: {ex.Message}", InfoBarSeverity.Error);
        }
    }

    private async void OnRunLibraryCheckClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<LibraryCheckResult>("library.check", new { library = _libraryPath });
            LibraryCheckOutput.Text =
                $"Healthy: {res.Healthy}  |  Holdings: {res.Holdings}  |  Verified: {res.Verified}  |  Unverified: {res.Unverified}  |  Cleanups: {res.Cleanups}";
        }
        catch (Exception ex)
        {
            LibraryCheckOutput.Text = $"Check failed: {ex.Message}";
        }
    }

    private async void OnRefreshJobsClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        try
        {
            var snap = await _rpc.CallAsync<JobSnapshotResult>("jobs.snapshot", new { library = _libraryPath, limit = 50 });
            JobsList.ItemsSource = snap.Jobs;
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnRefreshDiagnosticsClick(object sender, RoutedEventArgs e)
    {
        try
        {
            await RefreshDoctorAsync();
            ShowBanner("Refreshed tool and security diagnostics.", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async Task RefreshReadingListAsync()
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(ReadingListPathBox.Text))
        {
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<ReadingListStatusResult>("reading_list.status", new
            {
                path = ReadingListPathBox.Text.Trim(),
                library = _libraryPath ?? string.Empty,
            });
            ReadingListListView.ItemsSource = res.Entries;
            _selectedReadingListEntry = null;
            PreviewOpenReadingListButton.IsEnabled = false;
            ConfirmOpenReadingListButton.IsEnabled = false;
            RemoveReadingListButton.IsEnabled = false;
        }
        catch (Exception ex)
        {
            ShowBanner($"Reading list error: {ex.Message}", InfoBarSeverity.Warning);
        }
    }

    private async void OnRefreshReadingListClick(object sender, RoutedEventArgs e) => await RefreshReadingListAsync();

    private async void OnAddReadingListClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null) return;
        var listPath = ReadingListPathBox.Text?.Trim();
        var title = ReadingListTitleBox.Text?.Trim();
        var providerItem = ReadingListProviderBox.SelectedItem as ComboBoxItem;
        var provider = providerItem?.Tag?.ToString() ?? providerItem?.Content?.ToString() ?? "libby";
        var url = ReadingListUrlBox.Text?.Trim();
        if (string.IsNullOrWhiteSpace(listPath) || string.IsNullOrWhiteSpace(title) || string.IsNullOrWhiteSpace(url))
        {
            ShowBanner("Enter a reading list path, title, and provider HTTPS URL.", InfoBarSeverity.Warning);
            return;
        }
        try
        {
            await _rpc.CallAsync<ReadingListChangeResult>("reading_list.add", new
            {
                path = listPath,
                library = _libraryPath ?? string.Empty,
                title,
                provider,
                url,
            });
            ReadingListTitleBox.Text = string.Empty;
            ReadingListUrlBox.Text = string.Empty;
            await RefreshReadingListAsync();
            ShowBanner("Added entry to external reading list.", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private void OnReadingListSelectionChanged(object sender, SelectionChangedEventArgs e)
    {
        _readingListPreviewGen++;
        _previewedReadingListPath = null;
        _previewedReadingListEntryId = null;
        _selectedReadingListEntry = ReadingListListView.SelectedItem as ReadingListEntryStatus;
        var has = _selectedReadingListEntry is not null;
        PreviewOpenReadingListButton.IsEnabled = has;
        ConfirmOpenReadingListButton.IsEnabled = false;
        RemoveReadingListButton.IsEnabled = has;
        ReadingListOpenPreviewText.Text = string.Empty;
    }

    private async void OnPreviewOpenReadingListClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || _selectedReadingListEntry is null || string.IsNullOrWhiteSpace(ReadingListPathBox.Text)) return;
        var previewPath = ReadingListPathBox.Text.Trim();
        var previewId = _selectedReadingListEntry.Entry.Id;
        var previewTitle = _selectedReadingListEntry.Entry.Title;
        var previewGen = ++_readingListPreviewGen;
        try
        {
            var res = await _rpc.CallAsync<ReadingListOpenResult>("reading_list.open", new
            {
                path = previewPath,
                library = _libraryPath ?? string.Empty,
                id = previewId,
                apply = false,
            });
            if (_closed || _readingListPreviewGen != previewGen ||
                !string.Equals(ReadingListPathBox.Text.Trim(), previewPath, StringComparison.Ordinal) ||
                _selectedReadingListEntry?.Entry.Id != previewId)
            {
                return;
            }
            _previewedReadingListPath = previewPath;
            _previewedReadingListEntryId = previewId;
            ReadingListOpenPreviewText.Text = $"Preview target ({res.Entry.ActionState}): {res.Target ?? "none"} ({previewTitle}). Click Confirm Open to launch.";
            ConfirmOpenReadingListButton.IsEnabled = true;
        }
        catch (Exception ex)
        {
            if (!_closed && _readingListPreviewGen == previewGen)
            {
                _previewedReadingListPath = null;
                _previewedReadingListEntryId = null;
                ReadingListOpenPreviewText.Text = $"Preview failed: {ex.Message}";
                ConfirmOpenReadingListButton.IsEnabled = false;
            }
        }
    }

    private async void OnConfirmOpenReadingListClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_previewedReadingListPath) || string.IsNullOrWhiteSpace(_previewedReadingListEntryId)) return;
        var targetPath = _previewedReadingListPath;
        var targetId = _previewedReadingListEntryId;
        try
        {
            var res = await _rpc.CallAsync<ReadingListOpenResult>("reading_list.open", new
            {
                path = targetPath,
                library = _libraryPath ?? string.Empty,
                id = targetId,
                apply = true,
            });
            _previewedReadingListPath = null;
            _previewedReadingListEntryId = null;
            ConfirmOpenReadingListButton.IsEnabled = false;
            ReadingListOpenPreviewText.Text = $"Opened via {res.Launched ?? "system launcher"}: {res.Target}";
            ShowBanner("Opened reading-list item.", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnRemoveReadingListClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || _selectedReadingListEntry is null || string.IsNullOrWhiteSpace(ReadingListPathBox.Text)) return;
        try
        {
            await _rpc.CallAsync<ReadingListChangeResult>("reading_list.remove", new
            {
                path = ReadingListPathBox.Text.Trim(),
                library = _libraryPath ?? string.Empty,
                id = _selectedReadingListEntry.Entry.Id,
            });
            await RefreshReadingListAsync();
            ShowBanner("Removed entry from reading list.", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async Task RefreshNotesAsync()
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(NotesStorePathBox.Text)) return;
        try
        {
            var res = await _rpc.CallAsync<NotesListResult>("notes.list", new
            {
                path = NotesStorePathBox.Text.Trim(),
                library = _libraryPath ?? string.Empty,
            });
            NotesBatchesList.ItemsSource = res.Batches;
            _selectedNotesBatch = null;
            RemoveNotesBatchButton.IsEnabled = false;
        }
        catch (Exception ex)
        {
            ShowBanner($"Reading notes error: {ex.Message}", InfoBarSeverity.Warning);
        }
    }

    private async void OnRefreshNotesClick(object sender, RoutedEventArgs e) => await RefreshNotesAsync();

    private async void OnPickNotesFileClick(object sender, RoutedEventArgs e)
    {
        try
        {
            var picker = new FileOpenPicker();
            picker.FileTypeFilter.Add(".json");
            picker.FileTypeFilter.Add("*");
            InitializeWithWindow.Initialize(picker, WindowNative.GetWindowHandle(this));
            var file = await picker.PickSingleFileAsync();
            if (file is not null)
            {
                NotesInputPathBox.Text = file.Path;
                _pendingNotesImportPlan = null;
                _pendingNotesImportInput = null;
                ApplyNotesImportButton.IsEnabled = false;
            }
        }
        catch (Exception ex)
        {
            ShowBanner($"File picker unavailable: {ex.Message}", InfoBarSeverity.Warning);
        }
    }

    private async void OnPreviewImportNotesClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null) return;
        var input = NotesInputPathBox.Text?.Trim();
        var output = NotesStorePathBox.Text?.Trim();
        if (string.IsNullOrWhiteSpace(input) || string.IsNullOrWhiteSpace(output))
        {
            ShowBanner("Choose an export input file and an external notes store path.", InfoBarSeverity.Warning);
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<NotesImportResult>("notes.import", new
            {
                input,
                output,
                library = _libraryPath ?? string.Empty,
                apply = false,
            });
            _pendingNotesImportPlan = res.Plan;
            _pendingNotesImportInput = input;
            ApplyNotesImportButton.IsEnabled = !res.AlreadyRecorded && !string.IsNullOrWhiteSpace(res.Plan);
            NotesPreviewText.Text =
                $"Preview: {res.Batch.WorkTitle} ({res.Batch.SourceFormat}, {res.Batch.Entries?.Count ?? 0} notes)  |  Link: {res.Batch.LinkConfidence}\n" +
                $"Plan: {res.Plan ?? "none"}";
        }
        catch (Exception ex)
        {
            NotesPreviewText.Text = $"Preview failed: {ex.Message}";
            ApplyNotesImportButton.IsEnabled = false;
        }
    }

    private async void OnApplyImportNotesClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_pendingNotesImportInput) || string.IsNullOrWhiteSpace(_pendingNotesImportPlan) || string.IsNullOrWhiteSpace(NotesStorePathBox.Text)) return;
        try
        {
            var res = await _rpc.CallAsync<NotesImportResult>("notes.import", new
            {
                input = _pendingNotesImportInput,
                output = NotesStorePathBox.Text.Trim(),
                library = _libraryPath ?? string.Empty,
                apply = true,
                plan = _pendingNotesImportPlan,
            });
            ApplyNotesImportButton.IsEnabled = false;
            _pendingNotesImportPlan = null;
            NotesPreviewText.Text = $"Imported batch {res.Batch.BatchId} ({res.TotalBatches} batches total).";
            await RefreshNotesAsync();
            ShowBanner("Imported reading notes cleanly.", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private void OnNotesBatchSelectionChanged(object sender, SelectionChangedEventArgs e)
    {
        _selectedNotesBatch = NotesBatchesList.SelectedItem as ReadingNoteBatchView;
        RemoveNotesBatchButton.IsEnabled = _selectedNotesBatch is not null;
    }

    private async void OnRemoveNotesBatchClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || _selectedNotesBatch is null || string.IsNullOrWhiteSpace(NotesStorePathBox.Text)) return;
        try
        {
            await _rpc.CallAsync<NotesRemoveResult>("notes.remove", new
            {
                path = NotesStorePathBox.Text.Trim(),
                library = _libraryPath ?? string.Empty,
                batch_id = _selectedNotesBatch.Batch.BatchId,
            });
            await RefreshNotesAsync();
            ShowBanner("Removed notes batch (undo complete).", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnPreviewCompactClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath)) return;
        try
        {
            var res = await _rpc.CallAsync<CompactResult>("library.compact", new
            {
                library = _libraryPath,
                apply = false,
            });
            _pendingCompactPlan = res.Plan;
            ApplyCompactButton.IsEnabled = !res.AlreadyCompacted && !string.IsNullOrWhiteSpace(res.Plan);
            CompactPreviewText.Text = res.AlreadyCompacted
                ? $"Already compacted on schema v{res.JournalSchemaAfter} ({res.HoldingsCount} holdings)."
                : $"Preview: v{res.JournalSchemaBefore} -> v{res.JournalSchemaAfter}, {res.HoldingsCount} holdings, checkpoint seq {res.CheckpointSequence}. Plan {res.Plan}";
        }
        catch (Exception ex)
        {
            CompactPreviewText.Text = $"Preview failed: {ex.Message}";
            ApplyCompactButton.IsEnabled = false;
        }
    }

    private async void OnApplyCompactClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath) || string.IsNullOrWhiteSpace(_pendingCompactPlan)) return;
        try
        {
            var res = await _rpc.CallAsync<CompactResult>("library.compact", new
            {
                library = _libraryPath,
                apply = true,
                plan = _pendingCompactPlan,
            });
            _pendingCompactPlan = null;
            ApplyCompactButton.IsEnabled = false;
            CompactPreviewText.Text = $"Compacted to schema v{res.JournalSchemaAfter} ({res.HoldingsCount} holdings, checkpoint seq {res.CheckpointSequence}).";
            await RefreshLibraryOverviewAsync();
            ShowBanner("Compacted library journals to schema v2.", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnVerifyEvidenceClick(object sender, RoutedEventArgs e)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath)) return;
        var token = EvidenceTokenBox.Text?.Trim();
        if (string.IsNullOrWhiteSpace(token))
        {
            ShowBanner("Paste an evidence token first.", InfoBarSeverity.Warning);
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<EvidenceCheckResult>("evidence.check", new
            {
                library = _libraryPath,
                references = new[] { token },
            });
            if (res.Items.Count == 0)
            {
                EvidenceCheckOutput.Text = "No items returned.";
                return;
            }
            EvidenceCheckOutput.Text = $"{res.Items[0].DisplaySummary}  |  ops seq {res.OperationsSequence} ({res.ByteStatus})";
        }
        catch (Exception ex)
        {
            EvidenceCheckOutput.Text = $"Evidence check failed: {ex.Message}";
        }
    }

    private void OnCycleThemeClick(object sender, RoutedEventArgs e) => CycleTheme();

    private void OnThemeShortcut(KeyboardAccelerator sender, KeyboardAcceleratorInvokedEventArgs args)
    {
        args.Handled = true;
        CycleTheme();
    }

    private void CycleTheme()
    {
        _themeMode = ThemePaletteResolver.NextMode(_themeMode);
        SavePreferences();
        ApplyTheme();
        RenderReader();
    }

    private void OnSystemColorValuesChanged(UISettings sender, object args)
    {
        DispatcherQueue.TryEnqueue(() =>
        {
            if (!_closed && _themeMode == "system")
            {
                ApplyTheme();
                RenderReader();
            }
        });
    }

    private bool SystemPrefersDark()
    {
        var bg = _uiSettings.GetColorValue(UIColorType.Background);
        return (bg.R + bg.G + bg.B) < 384;
    }

    private ThemePalette ActivePalette() => ThemePaletteResolver.Resolve(_themeSpec, _themeMode, SystemPrefersDark());

    private void ApplyTheme()
    {
        var palette = ActivePalette();
        RootGrid.RequestedTheme = _themeMode switch
        {
            "light" => ElementTheme.Light,
            "dark" => ElementTheme.Dark,
            _ => ElementTheme.Default,
        };

        var surface = BrushFromHex(palette.Surface);
        var surfaceAlt = BrushFromHex(palette.SurfaceAlt);
        var border = BrushFromHex(palette.Border);

        RootGrid.Background = surface;
        foreach (var card in new[]
        {
            LibraryCard, DoctorCard, BookmarksCard, HoldingsCard, PassagesCard, DetailCard,
            ReaderToolbarCard, FindBarCard, RsvpCard, LocalIntakeCard, NetworkDiscoverCard,
            ReadingListCard, NotesCard, CheckCard, JournalsCard, EvidenceCard, DiagnosticsCard, JobsCard,
        })
        {
            if (card is not null)
            {
                card.Background = surfaceAlt;
                card.BorderBrush = border;
            }
        }

        if (SpeechBadge is not null)
        {
            SpeechBadge.BorderBrush = border;
        }
        ThemeButtonText.Text = $"Theme: {char.ToUpperInvariant(_themeMode[0])}{_themeMode[1..]}";
        UpdateNetworkBadge();
    }

    private void UpdateNetworkBadge()
    {
        var palette = ActivePalette();
        OfflineBadgeText.Text = _networkAllowed ? "Network: Enabled (Explicit)" : "Network: Offline";
        OfflineBadge.BorderBrush = BrushFromHex(_networkAllowed ? palette.Network : palette.Border);
    }

    private static SolidColorBrush BrushFromHex(string hex)
    {
        if (!string.IsNullOrWhiteSpace(hex) && hex.Length == 7 && hex[0] == '#' &&
            byte.TryParse(hex.AsSpan(1, 2), System.Globalization.NumberStyles.HexNumber, System.Globalization.CultureInfo.InvariantCulture, out var r) &&
            byte.TryParse(hex.AsSpan(3, 2), System.Globalization.NumberStyles.HexNumber, System.Globalization.CultureInfo.InvariantCulture, out var g) &&
            byte.TryParse(hex.AsSpan(5, 2), System.Globalization.NumberStyles.HexNumber, System.Globalization.CultureInfo.InvariantCulture, out var b))
        {
            return new SolidColorBrush(Color.FromArgb(255, r, g, b));
        }
        var fallback = ThemePaletteResolver.ParseHex(ThemePaletteResolver.FallbackLight.Muted);
        return new SolidColorBrush(Color.FromArgb(255, fallback.R, fallback.G, fallback.B));
    }

    private void ShowBanner(string message, InfoBarSeverity severity)
    {
        StatusBanner.Message = message;
        StatusBanner.Severity = severity;
        StatusBanner.IsOpen = true;
    }

    private void OnWindowClosed(object sender, WindowEventArgs args)
    {
        _closed = true;
        RetireBookmarks();
        _coreGeneration++;
        StopPlayback();
        SavePreferences();
        _speechEngine.WordBoundaryReached -= OnSpeechWordBoundary;
        _uiSettings.ColorValuesChanged -= OnSystemColorValuesChanged;
        _speechEngine.Dispose();
        _rpc?.Close();
        _rpc = null;
    }
}
