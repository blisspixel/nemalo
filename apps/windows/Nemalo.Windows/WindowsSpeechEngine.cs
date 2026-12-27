using System.Text;
using Windows.Foundation.Collections;
using Windows.Media.Core;
using Windows.Media.Playback;
using Windows.Media.SpeechSynthesis;

namespace Nemalo.Windows;

/// <summary>
/// Offline Windows Read Aloud synthesizer backed by WinRT SpeechSynthesizer
/// with live SpeechCue word-boundary callbacks. Never calls network APIs,
/// never records playback history, and stops immediately on cancellation.
/// </summary>
public sealed class WindowsSpeechEngine : IDisposable
{
    private readonly SpeechSynthesizer _synthesizer = new();
    private readonly MediaPlayer _player = new();
    private readonly object _gate = new();
    private readonly SemaphoreSlim _speakGate = new(1, 1);
    private TaskCompletionSource<bool>? _activeCompletion;
    private MediaSource? _activeSource;
    private MediaPlaybackItem? _activeItem;
    private List<TimedMetadataTrack>? _activeTracks;
    private string _activeSanitizedText = string.Empty;
    private int _disposed;
    private readonly CancellationTokenSource _disposeCts = new();

    public event Action<int, int, string>? WordBoundaryReached;

    public WindowsSpeechEngine()
    {
        _synthesizer.Options.IncludeWordBoundaryMetadata = true;
        _player.MediaEnded += OnMediaEnded;
        _player.MediaFailed += OnMediaFailed;
    }

    public bool IsAvailable => SpeechSynthesizer.AllVoices.Count > 0;

    public string ActiveVoiceName => _synthesizer.Voice?.DisplayName ?? "System default";

    public async Task<bool> SpeakUtteranceAsync(string text, int rateWpm, CancellationToken cancellationToken)
    {
        ObjectDisposedException.ThrowIf(Volatile.Read(ref _disposed) != 0, this);
        Stop();

        CancellationTokenSource? linkedCts = null;
        lock (_gate)
        {
            ObjectDisposedException.ThrowIf(Volatile.Read(ref _disposed) != 0, this);
            linkedCts = CancellationTokenSource.CreateLinkedTokenSource(cancellationToken, _disposeCts.Token);
        }
        using var ownedLinkedCts = linkedCts;
        var linkedToken = ownedLinkedCts.Token;

        await _speakGate.WaitAsync(linkedToken).ConfigureAwait(false);
        try
        {
            ObjectDisposedException.ThrowIf(Volatile.Read(ref _disposed) != 0, this);
            Stop();

            var sanitized = Sanitize(text);
            if (string.IsNullOrWhiteSpace(sanitized))
            {
                return true;
            }

            // Map Nemalo WPM (100-1000, baseline 200 WPM for spoken narration) to
            // WinRT SpeakingRate (0.5x to 3.0x).
            var speakingRate = Math.Clamp(rateWpm / 200.0, 0.5, 3.0);
            _synthesizer.Options.SpeakingRate = speakingRate;

            using var stream = await _synthesizer.SynthesizeTextToStreamAsync(sanitized).AsTask(linkedToken).ConfigureAwait(false);
            linkedToken.ThrowIfCancellationRequested();

            var tcs = new TaskCompletionSource<bool>(TaskCreationOptions.RunContinuationsAsynchronously);
            var source = MediaSource.CreateFromStream(stream, stream.ContentType);
            await source.OpenAsync().AsTask(linkedToken).ConfigureAwait(false);
            linkedToken.ThrowIfCancellationRequested();

            var item = new MediaPlaybackItem(source);
            var tracks = new List<TimedMetadataTrack>();

            lock (_gate)
            {
                if (Volatile.Read(ref _disposed) != 0 || linkedToken.IsCancellationRequested)
                {
                    source.Dispose();
                    return false;
                }
                _activeCompletion = tcs;
                _activeSource = source;
                _activeItem = item;
                _activeTracks = tracks;
                _activeSanitizedText = sanitized;
            }

            item.TimedMetadataTracksChanged += OnTimedMetadataTracksChanged;
            AttachSpeechTracks(item, tracks);

            using var reg = linkedToken.Register(Stop);
            lock (_gate)
            {
                if (!ReferenceEquals(_activeCompletion, tcs) || Volatile.Read(ref _disposed) != 0 || linkedToken.IsCancellationRequested)
                {
                    return false;
                }
                _player.Source = item;
                _player.Play();
            }

            return await tcs.Task.ConfigureAwait(false);
        }
        finally
        {
            try
            {
                _speakGate.Release();
            }
            catch (ObjectDisposedException)
            {
                // Disposed while unwinding.
            }
        }
    }

    public void Stop()
    {
        TaskCompletionSource<bool>? tcs;
        MediaSource? source;
        MediaPlaybackItem? item;
        List<TimedMetadataTrack>? tracks;
        lock (_gate)
        {
            tcs = _activeCompletion;
            _activeCompletion = null;
            source = _activeSource;
            _activeSource = null;
            item = _activeItem;
            _activeItem = null;
            tracks = _activeTracks;
            _activeTracks = null;
            _activeSanitizedText = string.Empty;
        }

        DetachItem(item);
        DetachTracks(tracks);

        try
        {
            _player.Pause();
            _player.Source = null;
        }
        catch
        {
            // Ignore shutdown races from WinRT MediaPlayer.
        }

        source?.Dispose();
        tcs?.TrySetResult(false);
    }

    private void OnSpeechCueEntered(TimedMetadataTrack sender, MediaCueEventArgs args)
    {
        if (args.Cue is SpeechCue cue && cue.StartPositionInInput.HasValue && cue.EndPositionInInput.HasValue)
        {
            string text;
            lock (_gate)
            {
                if (_activeTracks is null || !_activeTracks.Contains(sender))
                {
                    return;
                }
                text = _activeSanitizedText;
            }
            var start = cue.StartPositionInInput.Value;
            var length = Math.Max(1, cue.EndPositionInInput.Value - start + 1);
            WordBoundaryReached?.Invoke(start, length, text);
        }
    }

    private void OnMediaEnded(MediaPlayer sender, object args)
    {
        CompleteActive(true);
    }

    private void OnMediaFailed(MediaPlayer sender, MediaPlayerFailedEventArgs args)
    {
        CompleteActive(false);
    }

    private void CompleteActive(bool finishedNormally)
    {
        TaskCompletionSource<bool>? tcs;
        MediaSource? source;
        MediaPlaybackItem? item;
        List<TimedMetadataTrack>? tracks;
        lock (_gate)
        {
            tcs = _activeCompletion;
            _activeCompletion = null;
            source = _activeSource;
            _activeSource = null;
            item = _activeItem;
            _activeItem = null;
            tracks = _activeTracks;
            _activeTracks = null;
            _activeSanitizedText = string.Empty;
        }
        DetachItem(item);
        DetachTracks(tracks);
        try
        {
            _player.Pause();
            _player.Source = null;
        }
        catch
        {
            // Ignore shutdown races from WinRT MediaPlayer.
        }
        source?.Dispose();
        tcs?.TrySetResult(finishedNormally);
    }

    private void OnTimedMetadataTracksChanged(MediaPlaybackItem sender, IVectorChangedEventArgs args)
    {
        List<TimedMetadataTrack>? tracks;
        lock (_gate)
        {
            if (!ReferenceEquals(_activeItem, sender) || _activeTracks is null)
            {
                return;
            }
            tracks = _activeTracks;
        }
        AttachSpeechTracks(sender, tracks);
    }

    private void AttachSpeechTracks(MediaPlaybackItem item, List<TimedMetadataTrack> tracks)
    {
        try
        {
            for (var i = 0; i < item.TimedMetadataTracks.Count; i++)
            {
                var track = item.TimedMetadataTracks[i];
                if (track.TimedMetadataKind != TimedMetadataKind.Speech)
                {
                    continue;
                }
                lock (_gate)
                {
                    if (!ReferenceEquals(_activeItem, item) || tracks.Contains(track))
                    {
                        continue;
                    }
                    tracks.Add(track);
                }
                track.CueEntered += OnSpeechCueEntered;
                item.TimedMetadataTracks.SetPresentationMode((uint)i, TimedMetadataTrackPresentationMode.ApplicationPresented);
            }
        }
        catch
        {
            // Ignore track collection mutation races during shutdown/stop.
        }
    }

    private void DetachItem(MediaPlaybackItem? item)
    {
        if (item is null)
        {
            return;
        }
        try
        {
            item.TimedMetadataTracksChanged -= OnTimedMetadataTracksChanged;
        }
        catch
        {
            // Ignore item detach races during disposal.
        }
    }

    private void DetachTracks(List<TimedMetadataTrack>? tracks)
    {
        if (tracks is null)
        {
            return;
        }
        foreach (var track in tracks)
        {
            try
            {
                track.CueEntered -= OnSpeechCueEntered;
            }
            catch
            {
                // Ignore track detach races during disposal.
            }
        }
    }

    private static string Sanitize(string input)
    {
        if (string.IsNullOrEmpty(input))
        {
            return string.Empty;
        }
        var sb = new System.Text.StringBuilder(Math.Min(input.Length, 4096));
        var pendingSpace = false;
        foreach (var rune in input.EnumerateRunes())
        {
            var val = rune.Value;
            if (val == 0 || (val < 0x20 && val != '\t' && val != '\n' && val != '\r') || val == 0x7f ||
                (val >= 0x80 && val <= 0x9f) ||
                val is 0x200e or 0x200f or 0x061c or 0xfeff or (>= 0x202a and <= 0x202e) or (>= 0x2066 and <= 0x2069))
            {
                continue;
            }
            if (val is ' ' or '\t' or '\n' or '\r' or 0x2028 or 0x2029)
            {
                if (sb.Length > 0)
                {
                    pendingSpace = true;
                }
                continue;
            }
            var add = (pendingSpace ? 1 : 0) + rune.Utf16SequenceLength;
            if (sb.Length + add > 4096)
            {
                break;
            }
            if (pendingSpace)
            {
                sb.Append(' ');
                pendingSpace = false;
            }
            sb.Append(rune);
        }
        return sb.ToString();
    }

    public void Dispose()
    {
        if (Interlocked.Exchange(ref _disposed, 1) != 0)
        {
            return;
        }
        _disposeCts.Cancel();
        Stop();
        var acquiredGate = false;
        try
        {
            acquiredGate = _speakGate.Wait(TimeSpan.FromSeconds(2));
        }
        catch (ObjectDisposedException)
        {
        }
        _player.MediaEnded -= OnMediaEnded;
        _player.MediaFailed -= OnMediaFailed;
        _player.Dispose();
        _synthesizer.Dispose();
        lock (_gate)
        {
            _disposeCts.Dispose();
        }
        if (acquiredGate)
        {
            try
            {
                _speakGate.Release();
            }
            catch (ObjectDisposedException)
            {
            }
            _speakGate.Dispose();
        }
    }
}
