using System.Text.Json;
using Microsoft.UI.Dispatching;
using Microsoft.UI.Text;
using Microsoft.UI.Xaml;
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
    private bool _networkAllowed;
    private bool _focusMode;
    private bool _suppressUnitEvent;
    private bool _loadingChunk;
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

    public MainWindow()
    {
        InitializeComponent();

        _prefs = DesktopPreferences.Load();
        _themeMode = _prefs.ThemeMode;
        _libraryPath = _prefs.LastLibraryPath;
        if (!string.IsNullOrWhiteSpace(_libraryPath))
        {
            LibraryPathBox.Text = _libraryPath;
        }
        ProseTextBlock.FontSize = _prefs.FontSize;
        ProseTextBlock.LineHeight = _prefs.FontSize * 1.65;
        MeasurePicker.SelectedIndex = _prefs.MeasureIndex;
        _readerState.AdjustRate(_prefs.RateWpm - ReaderSessionState.DefaultRate);

        _pacingTimer.Tick += OnPacingTick;
        _speechEngine.WordBoundaryReached += OnSpeechWordBoundary;
        _uiSettings.ColorValuesChanged += OnSystemColorValuesChanged;
        Closed += OnWindowClosed;

        ApplyTheme();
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
        StopPlayback();
        _tocAssetId = null;
        _tocNavigation = null;
        if (_rpc is not null)
        {
            await _rpc.DisposeAsync();
            _rpc = null;
        }

        _networkAllowed = allowNetwork;
        UpdateNetworkBadge();

        _coreBinaryPath ??= CoreLocator.ResolveBinary();
        if (string.IsNullOrWhiteSpace(_coreBinaryPath))
        {
            CoreStatusText.Text = "nemalo.exe not found (set NEMALO_CORE_BIN or place next to app)";
            ShowBanner("Nemalo core binary not found. Place nemalo.exe beside Nemalo.Windows.exe or set NEMALO_CORE_BIN.", InfoBarSeverity.Warning);
            return;
        }

        try
        {
            _rpc = RpcClient.Start(_coreBinaryPath, _libraryPath, allowNetwork, _themeMode);
            var hello = await _rpc.CallAsync<HelloResult>("system.hello");
            CoreStatusText.Text = $"Core {hello.Release.Version} ({hello.Protocol})";

            var themeRes = await _rpc.CallAsync<ThemeResult>("theme.spec");
            _themeSpec = themeRes.Spec;
            if (_themeMode == "system" && !string.IsNullOrWhiteSpace(themeRes.ConfiguredMode))
            {
                _themeMode = ThemePaletteResolver.NormalizeMode(themeRes.ConfiguredMode);
            }
            ApplyTheme();

            if (string.IsNullOrWhiteSpace(_libraryPath) && !string.IsNullOrWhiteSpace(hello.ConfiguredLibrary))
            {
                _libraryPath = hello.ConfiguredLibrary;
                LibraryPathBox.Text = _libraryPath;
            }

            await RefreshDoctorAsync();
            if (!string.IsNullOrWhiteSpace(_libraryPath))
            {
                await RefreshLibraryOverviewAsync();
            }
        }
        catch (Exception ex)
        {
            CoreStatusText.Text = "Core failed to start";
            ShowBanner($"Unable to start Nemalo core: {ex.Message}", InfoBarSeverity.Error);
        }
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
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        try
        {
            var state = await _rpc.CallAsync<LibraryState>("library.status", new { library = _libraryPath });
            LibraryStateSummary.Text = $"Status: {state.Status}  |  Library ID: {state.LibraryId ?? "none"}  |  Journal records: {state.JournalRecords}";

            if (state.Status == "initialized")
            {
                SavePreferences();
                await LoadHoldingsAsync();
                await RefreshBookmarksAsync();
            }
        }
        catch (Exception ex)
        {
            LibraryStateSummary.Text = $"Unable to inspect library: {ex.Message}";
        }
    }

    private async Task RefreshBookmarksAsync()
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        var state = await _rpc.CallAsync<BookmarkState>("bookmarks.list", new { library = _libraryPath });
        EnableBookmarksButton.Content = state.Enabled ? "Bookmarks Enabled" : "Enable Bookmarks";
        EnableBookmarksButton.IsEnabled = !state.Enabled;
        BookmarksList.ItemsSource = state.Bookmarks ?? Array.Empty<BookmarkEntry>();
        _selectedBookmark = null;
        ResumeBookmarkButton.IsEnabled = false;
        DeleteBookmarkButton.IsEnabled = false;
    }

    private async Task LoadHoldingsAsync()
    {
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
        HealthPanel.Visibility = tag == "health" ? Visibility.Visible : Visibility.Collapsed;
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
                _libraryPath = folder.Path;
                SavePreferences();
                await RefreshLibraryOverviewAsync();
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
        _libraryPath = path;
        SavePreferences();
        try
        {
            var state = await _rpc.CallAsync<LibraryState>("library.status", new { library = _libraryPath });
            if (state.Status != "initialized")
            {
                state = await _rpc.CallAsync<LibraryState>("library.init", new { library = _libraryPath });
            }
            ShowBanner($"Library ready ({state.Status}).", InfoBarSeverity.Success);
            await RefreshLibraryOverviewAsync();
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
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

    private async Task ResumeBookmarkAsync(string assetId)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath) || string.IsNullOrWhiteSpace(assetId))
        {
            return;
        }
        try
        {
            var resumed = await _rpc.CallAsync<BookmarkResumeResult>("bookmarks.resume", new
            {
                library = _libraryPath,
                asset_id = assetId,
            });
            if (!string.Equals(resumed.Status, "restored", StringComparison.OrdinalIgnoreCase))
            {
                ShowBanner(resumed.Detail ?? $"Bookmark could not be restored ({resumed.Status}).", InfoBarSeverity.Warning);
                return;
            }
            var bm = resumed.Bookmark;
            await OpenReaderChunkAsync(bm.AssetId, bm.Unit, bm.Offset, cursor: bm.Cursor, representation: bm.Representation);
        }
        catch (Exception ex)
        {
            ShowBanner($"Cannot resume bookmark: {ex.Message}", InfoBarSeverity.Warning);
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
        await OpenReaderChunkAsync(_selectedHolding.Id, unit: 0, offset: 0, cursor: null);
    }

    private async void OnPassageHitClick(object sender, ItemClickEventArgs e)
    {
        if (e.ClickedItem is not PassageHit hit)
        {
            return;
        }
        await OpenReaderChunkAsync(hit.AssetId, hit.Unit, hit.Start, cursor: hit.Cursor);
    }

    private async Task<bool> OpenReaderChunkAsync(
        string assetId,
        int unit,
        int offset,
        string? cursor,
        bool resumePlaybackAfter = false,
        string? representation = null,
        CancellationToken cancellationToken = default)
    {
        if (_rpc is null || string.IsNullOrWhiteSpace(_libraryPath) || _loadingChunk)
        {
            return false;
        }
        _loadingChunk = true;
        if (!resumePlaybackAfter)
        {
            StopPlayback();
        }
        try
        {
            var chunk = await _rpc.CallAsync<ReaderLoadResult>("reader.load", new
            {
                catalog = _libraryPath,
                asset_id = assetId,
                representation,
                unit,
                offset,
                cursor,
                rate = _readerState.RateWpm,
            }, cancellationToken);
            if (cancellationToken.IsCancellationRequested)
            {
                return false;
            }
            _readerState.Load(chunk);
            if (offset > 0)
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
                        nav = await _rpc.CallAsync<ContentNavigationResult>("content.navigation", new
                        {
                            catalog = _libraryPath,
                            asset_id = chunk.AssetId,
                        }, cancellationToken);
                    }
                    catch (OperationCanceledException)
                    {
                        return false;
                    }
                    catch
                    {
                        // Gracefully fall back to spine units when navigation is absent or unsupported.
                    }
                    if (cancellationToken.IsCancellationRequested)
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
            var activeOffset = offset > 0 ? offset : chunk.Offset;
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
            else if (ReaderPanel.Visibility != Visibility.Visible)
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
            StopPlayback();
            ShowBanner($"Cannot open in reader: {ex.Message}", InfoBarSeverity.Error);
            return false;
        }
        finally
        {
            _loadingChunk = false;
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
        await OpenReaderChunkAsync(chunk.AssetId, target.Unit, offset: target.Offset, cursor: null);
    }

    private async void OnNextChapterClick(object sender, RoutedEventArgs e)
    {
        var chunk = _readerState.Chunk;
        if (chunk is null || UnitPicker.SelectedIndex < 0 || UnitPicker.SelectedIndex + 1 >= _navChoices.Count)
        {
            return;
        }
        var target = _navChoices[UnitPicker.SelectedIndex + 1];
        await OpenReaderChunkAsync(chunk.AssetId, target.Unit, offset: target.Offset, cursor: null);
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
                representation = chunk.Representation,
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
        if (_rpc is null || _selectedHolding is null || string.IsNullOrWhiteSpace(_libraryPath))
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
        if (folder is null)
        {
            return;
        }
        try
        {
            var res = await _rpc.CallAsync<ExportResult>("library.export", new
            {
                library = _libraryPath,
                asset_id = _selectedHolding.Id,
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
        try
        {
            var cite = await _rpc.CallAsync<CitationResult>("library.citation", new
            {
                library = _libraryPath,
                asset_id = assetId,
            });
            var json = JsonSerializer.Serialize(cite.CslJson ?? Array.Empty<CslItem>(), new JsonSerializerOptions { WriteIndented = true });
            var pkg = new DataPackage();
            pkg.SetText(json);
            Clipboard.SetContent(pkg);
            ShowBanner("Copied CSL-JSON citation to clipboard.", InfoBarSeverity.Success);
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

    private async Task SaveCurrentBookmarkAsync()
    {
        var chunk = _readerState.Chunk;
        if (_rpc is null || chunk is null || string.IsNullOrWhiteSpace(_libraryPath))
        {
            return;
        }
        var tok = _readerState.CurrentToken;
        var unit = tok?.Unit ?? chunk.Unit;
        var offset = tok?.Offset ?? chunk.Offset;
        try
        {
            await _rpc.CallAsync<BookmarkEntry>("bookmarks.save", new
            {
                library = _libraryPath,
                asset_id = chunk.AssetId,
                representation = chunk.Representation,
                representation_id = chunk.RepresentationId,
                unit,
                offset,
            });
            var note = BookmarkNoteBox.Text?.Trim();
            if (!string.IsNullOrEmpty(note))
            {
                await _rpc.CallAsync<BookmarkEntry>("bookmarks.note", new
                {
                    library = _libraryPath,
                    asset_id = chunk.AssetId,
                    text = note,
                });
                BookmarkNoteBox.Text = string.Empty;
            }
            await RefreshBookmarksAsync();
            ShowBanner($"Saved explicit bookmark at {chunk.UnitLabel} (offset {offset}).", InfoBarSeverity.Success);
        }
        catch (Exception ex)
        {
            ShowBanner($"Enable bookmarks on Home first or check library state: {ex.Message}", InfoBarSeverity.Warning);
        }
    }

    private async void OnUnitSelectionChanged(object sender, SelectionChangedEventArgs e)
    {
        if (_suppressUnitEvent || _readerState.Chunk is null || UnitPicker.SelectedItem is not NavigationChoice choice)
        {
            return;
        }
        await OpenReaderChunkAsync(_readerState.Chunk.AssetId, choice.Unit, offset: choice.Offset, cursor: null);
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
        if (_readerState.IsPlaying)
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
        _pacingTimer.Stop();
        _readerState.Pause();
        try
        {
            _speechCts?.Cancel();
            _speechCts?.Dispose();
        }
        catch
        {
            // Ignore cancellation race.
        }
        _speechCts = null;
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
        if (chunk is not null && !string.IsNullOrWhiteSpace(chunk.Continuation))
        {
            var continued = await OpenReaderChunkAsync(chunk.AssetId, chunk.Unit, chunk.EndOffset, cursor: chunk.Continuation, resumePlaybackAfter: true);
            if (continued && _readerState.IsPlaying)
            {
                ScheduleNextTick();
                return;
            }
        }
        RenderReader();
    }

    private async Task RunReadAloudLoopAsync()
    {
        _speechCts?.Cancel();
        _speechCts?.Dispose();
        var cts = new CancellationTokenSource();
        _speechCts = cts;
        var token = cts.Token;

        try
        {
            while (_readerState.IsPlaying && !token.IsCancellationRequested)
            {
                var utt = _readerState.CurrentUtterance;
                if (utt is null)
                {
                    break;
                }
                DispatcherQueue.TryEnqueue(RenderReader);

                var completed = await _speechEngine.SpeakUtteranceAsync(utt.Text, _readerState.RateWpm, token);
                if (!completed || token.IsCancellationRequested || !_readerState.IsPlaying)
                {
                    break;
                }
                if (!_readerState.NextSentence())
                {
                    var chunk = _readerState.Chunk;
                    if (chunk is not null && !string.IsNullOrWhiteSpace(chunk.Continuation))
                    {
                        var loaded = new TaskCompletionSource<bool>(TaskCreationOptions.RunContinuationsAsynchronously);
                        DispatcherQueue.TryEnqueue(async () =>
                        {
                            if (token.IsCancellationRequested || !ReferenceEquals(_speechCts, cts))
                            {
                                loaded.TrySetResult(false);
                                return;
                            }
                            var ok = await OpenReaderChunkAsync(
                                chunk.AssetId,
                                chunk.Unit,
                                chunk.EndOffset,
                                cursor: chunk.Continuation,
                                resumePlaybackAfter: true,
                                cancellationToken: token);
                            loaded.TrySetResult(ok);
                        });
                        if (await loaded.Task && _readerState.IsPlaying && !token.IsCancellationRequested)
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
            DispatcherQueue.TryEnqueue(() => ShowBanner($"Read Aloud stopped: {ex.Message}", InfoBarSeverity.Warning));
        }
        finally
        {
            DispatcherQueue.TryEnqueue(() =>
            {
                if (ReferenceEquals(_speechCts, cts))
                {
                    _speechCts = null;
                    _readerState.Pause();
                    RenderReader();
                }
            });
        }
    }

    private void OnSpeechWordBoundary(int start, int length)
    {
        DispatcherQueue.TryEnqueue(() =>
        {
            if (_readerState.Mode == ReaderMode.ReadAloud && _readerState.IsPlaying)
            {
                var utt = _readerState.CurrentUtterance;
                if (utt is not null && start >= 0 && start < utt.Text.Length)
                {
                    var len = Math.Min(length, utt.Text.Length - start);
                    ReaderNoticeText.Text = $"Read Aloud (synthesized): \"{utt.Text.Substring(start, len)}\"";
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
        if (FocusManager.GetFocusedElement(RootGrid.XamlRoot) is TextBox)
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
        ReaderFooterText.Text =
            $"{chunk.UnitLabel}  |  token {_readerState.TokenIndex + 1}/{Math.Max(1, chunk.Tokens.Count)}" +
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
            RsvpBeforeBlock.Text = string.Empty;
            RsvpFocusBlock.Text = "End of chunk";
            RsvpAfterBlock.Text = string.Empty;
            RsvpContextHint.Text = "Load next chunk or switch back to Pages.";
            return;
        }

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
                $"Status: {res.Status ?? "unknown"}  |  Format: {res.Format ?? "unknown"}  |  Antivirus: {res.Antivirus ?? "not_run"}\n" +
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
            ImportPreviewText.Text = $"Imported asset {res.AssetId} ({res.Status}). Original source preserved.";
            ShowBanner("Import applied cleanly.", InfoBarSeverity.Success);
            await LoadHoldingsAsync();
        }
        catch (Exception ex)
        {
            ShowBanner(ex.Message, InfoBarSeverity.Error);
        }
    }

    private async void OnNetworkToggled(object sender, RoutedEventArgs e)
    {
        if (_rpc is null)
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
        var source = (DiscoverSourcePicker.SelectedItem as ComboBoxItem)?.Content?.ToString() ?? "openlibrary";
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
            if (_themeMode == "system")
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
            ReaderToolbarCard, FindBarCard, RsvpCard, LocalIntakeCard, NetworkDiscoverCard, CheckCard, DiagnosticsCard, JobsCard,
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
        var c = ThemePaletteResolver.ParseHex(hex);
        return new SolidColorBrush(Color.FromArgb(255, c.R, c.G, c.B));
    }

    private void ShowBanner(string message, InfoBarSeverity severity)
    {
        StatusBanner.Message = message;
        StatusBanner.Severity = severity;
        StatusBanner.IsOpen = true;
    }

    private void OnWindowClosed(object sender, WindowEventArgs args)
    {
        StopPlayback();
        SavePreferences();
        _speechEngine.WordBoundaryReached -= OnSpeechWordBoundary;
        _uiSettings.ColorValuesChanged -= OnSystemColorValuesChanged;
        _speechEngine.Dispose();
        _rpc?.Close();
        _rpc = null;
    }
}
