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
    private TaskCompletionSource<bool>? _activeCompletion;
    private MediaSource? _activeSource;
    private MediaPlaybackItem? _activeItem;
    private bool _disposed;

    public event Action<int, int>? WordBoundaryReached;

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
        ObjectDisposedException.ThrowIf(_disposed, this);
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

        using var stream = await _synthesizer.SynthesizeTextToStreamAsync(sanitized).AsTask(cancellationToken).ConfigureAwait(false);
        cancellationToken.ThrowIfCancellationRequested();

        var tcs = new TaskCompletionSource<bool>(TaskCreationOptions.RunContinuationsAsynchronously);
        var source = MediaSource.CreateFromStream(stream, stream.ContentType);
        var item = new MediaPlaybackItem(source);

        for (var i = 0; i < item.TimedMetadataTracks.Count; i++)
        {
            var track = item.TimedMetadataTracks[i];
            if (track.TimedMetadataKind == TimedMetadataKind.Speech)
            {
                track.CueEntered += OnSpeechCueEntered;
                item.TimedMetadataTracks.SetPresentationMode((uint)i, TimedMetadataTrackPresentationMode.ApplicationPresented);
            }
        }

        lock (_gate)
        {
            _activeCompletion = tcs;
            _activeSource = source;
            _activeItem = item;
        }

        using var reg = cancellationToken.Register(Stop);
        _player.Source = item;
        _player.Play();

        return await tcs.Task.ConfigureAwait(false);
    }

    public void Stop()
    {
        TaskCompletionSource<bool>? tcs;
        MediaSource? source;
        lock (_gate)
        {
            tcs = _activeCompletion;
            _activeCompletion = null;
            source = _activeSource;
            _activeSource = null;
            _activeItem = null;
        }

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
            var start = cue.StartPositionInInput.Value;
            var length = Math.Max(1, cue.EndPositionInInput.Value - start + 1);
            WordBoundaryReached?.Invoke(start, length);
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
        lock (_gate)
        {
            tcs = _activeCompletion;
            _activeCompletion = null;
            source = _activeSource;
            _activeSource = null;
            _activeItem = null;
        }
        source?.Dispose();
        tcs?.TrySetResult(finishedNormally);
    }

    private static string Sanitize(string input)
    {
        var trimmed = (input ?? string.Empty).Trim();
        if (trimmed.Length > 4096)
        {
            trimmed = trimmed[..4096];
        }
        return trimmed;
    }

    public void Dispose()
    {
        if (_disposed)
        {
            return;
        }
        _disposed = true;
        Stop();
        _player.MediaEnded -= OnMediaEnded;
        _player.MediaFailed -= OnMediaFailed;
        _player.Dispose();
        _synthesizer.Dispose();
    }
}
