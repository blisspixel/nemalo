namespace Nemalo.Core;

public enum ReaderMode
{
    Pages,
    GuidedHighlight,
    SpeedRsvp,
    ReadAloud,
}

/// <summary>
/// Pure reader pacing and mode state machine shared by the Windows shell and
/// its automated tests. Mirrors internal/reader invariants: paused start,
/// 4-word gentle unpause ramp-up, fine 10-WPM and coarse 25-WPM steps, honest
/// skimming notice above 350 WPM, and zero covert reading history.
/// </summary>
public sealed class ReaderSessionState
{
    public const int DefaultRate = 250;
    public const int MinRate = 100;
    public const int MaxRate = 1000;
    public const int CoarseStep = 25;
    public const int FineStep = 10;
    public const int SkimRate = 350;

    private static readonly double[] RampFactors = [1.40, 1.25, 1.12, 1.05];

    public ReaderLoadResult? Chunk { get; private set; }
    public ReaderMode Mode { get; private set; } = ReaderMode.Pages;
    public int TokenIndex { get; private set; }
    public int RateWpm { get; private set; } = DefaultRate;
    public bool IsPlaying { get; private set; }
    public int RampStep { get; private set; }

    public bool IsSkimming => RateWpm > SkimRate && Mode is ReaderMode.GuidedHighlight or ReaderMode.SpeedRsvp;

    public void Clear()
    {
        Chunk = null;
        TokenIndex = 0;
        IsPlaying = false;
        RampStep = 0;
    }

    public int TotalParagraphs
    {
        get
        {
            if (Chunk is null || Chunk.Tokens.Count == 0)
            {
                return 0;
            }
            var count = 0;
            var hasTokens = false;
            foreach (var tok in Chunk.Tokens)
            {
                if (tok.Kind == "break" && tok.Soft != true)
                {
                    if (hasTokens)
                    {
                        count++;
                        hasTokens = false;
                    }
                }
                else if (tok.Kind != "break")
                {
                    hasTokens = true;
                }
            }
            return hasTokens ? count + 1 : count;
        }
    }

    public int ActiveParagraphIndex
    {
        get
        {
            if (Chunk is null || Chunk.Tokens.Count == 0)
            {
                return 0;
            }
            var para = 0;
            var hasTokens = false;
            var limit = Math.Min(TokenIndex, Chunk.Tokens.Count - 1);
            for (var i = 0; i <= limit; i++)
            {
                if (Chunk.Tokens[i].Kind == "break" && Chunk.Tokens[i].Soft != true)
                {
                    if (hasTokens)
                    {
                        para++;
                        hasTokens = false;
                    }
                }
                else if (Chunk.Tokens[i].Kind != "break")
                {
                    hasTokens = true;
                }
            }
            return para;
        }
    }

    public void JumpToOffset(int unit, int offset)
    {
        if (Chunk is null || Chunk.Tokens.Count == 0)
        {
            return;
        }
        var fallback = -1;
        for (var i = 0; i < Chunk.Tokens.Count; i++)
        {
            var tok = Chunk.Tokens[i];
            if (tok.Kind == "break" || tok.Unit != unit || tok.Offset < offset)
            {
                continue;
            }
            if (tok.Kind == "word")
            {
                TokenIndex = i;
                return;
            }
            if (fallback < 0)
            {
                fallback = i;
            }
        }
        if (fallback >= 0)
        {
            TokenIndex = fallback;
        }
    }

    public ReaderToken? CurrentToken =>
        Chunk is not null && TokenIndex >= 0 && TokenIndex < Chunk.Tokens.Count
            ? Chunk.Tokens[TokenIndex]
            : null;

    public ReaderUtterance? CurrentUtterance
    {
        get
        {
            if (Chunk is null || Chunk.Utterances.Count == 0)
            {
                return null;
            }
            foreach (var u in Chunk.Utterances)
            {
                if (TokenIndex >= u.StartIndex && TokenIndex < u.EndIndex)
                {
                    return u;
                }
            }
            return null;
        }
    }

    public void Load(ReaderLoadResult chunk)
    {
        Chunk = chunk ?? throw new ArgumentNullException(nameof(chunk));
        RateWpm = Math.Clamp(chunk.Rate > 0 ? chunk.Rate : DefaultRate, MinRate, MaxRate);
        IsPlaying = false;
        RampStep = 0;
        TokenIndex = NextDisplayableIndex(0);
    }

    public void SetMode(ReaderMode mode)
    {
        if (Mode == mode)
        {
            return;
        }
        Mode = mode;
        // Every mode transition pauses so playback never runs unexpectedly.
        IsPlaying = false;
        RampStep = 0;
        if (Chunk is not null)
        {
            TokenIndex = NextDisplayableIndex(TokenIndex);
        }
    }

    public void TogglePlay()
    {
        if (Mode == ReaderMode.Pages || Chunk is null || Chunk.Tokens.Count == 0)
        {
            IsPlaying = false;
            return;
        }
        IsPlaying = !IsPlaying;
        if (IsPlaying)
        {
            RampStep = 0;
        }
    }

    public void Pause()
    {
        IsPlaying = false;
    }

    public void AdjustRate(int delta)
    {
        RateWpm = Math.Clamp(RateWpm + delta, MinRate, MaxRate);
    }

    public TimeSpan CurrentDwell()
    {
        var tok = CurrentToken;
        if (tok is null)
        {
            return TimeSpan.FromMilliseconds(240);
        }
        var baseMs = ComputeBaseDwellMs(tok);
        if (tok.Kind == "word" && RampStep >= 0 && RampStep < RampFactors.Length)
        {
            baseMs *= RampFactors[RampStep];
        }
        return TimeSpan.FromMilliseconds(Math.Max(1, Math.Round(baseMs)));
    }

    public bool AdvanceToken()
    {
        if (Chunk is null || TokenIndex < 0 || TokenIndex >= Chunk.Tokens.Count)
        {
            IsPlaying = false;
            return false;
        }
        if (Chunk.Tokens[TokenIndex].Kind == "word" && RampStep < RampFactors.Length)
        {
            RampStep++;
        }
        var next = NextDisplayableIndex(TokenIndex + 1);
        if (next >= Chunk.Tokens.Count)
        {
            IsPlaying = false;
            return false;
        }
        TokenIndex = next;
        return true;
    }

    public bool PreviousSentence()
    {
        if (Chunk is null || Chunk.Utterances.Count == 0)
        {
            return false;
        }
        for (var i = Chunk.Utterances.Count - 1; i >= 0; i--)
        {
            var u = Chunk.Utterances[i];
            if (u.StartIndex < TokenIndex && u.StartIndex >= 0 && u.StartIndex < Chunk.Tokens.Count)
            {
                TokenIndex = u.StartIndex;
                return true;
            }
        }
        var first = Chunk.Utterances[0].StartIndex;
        if (first >= 0 && first < Chunk.Tokens.Count)
        {
            TokenIndex = first;
        }
        return false;
    }

    public bool NextSentence()
    {
        if (Chunk is null || Chunk.Utterances.Count == 0)
        {
            return false;
        }
        foreach (var u in Chunk.Utterances)
        {
            if (u.StartIndex > TokenIndex && u.StartIndex >= 0 && u.StartIndex < Chunk.Tokens.Count)
            {
                TokenIndex = u.StartIndex;
                return true;
            }
        }
        IsPlaying = false;
        return false;
    }

    private int NextDisplayableIndex(int from)
    {
        if (Chunk is null)
        {
            return 0;
        }
        var idx = Math.Max(0, from);
        while (idx < Chunk.Tokens.Count && Chunk.Tokens[idx].Kind == "break")
        {
            idx++;
        }
        return idx;
    }

    private double ComputeBaseDwellMs(ReaderToken tok)
    {
        // Scale Go core's precomputed dwell proportionally when the user
        // adjusts WPM live between RPC reloads; headings/gaps keep a >= 750ms floor.
        var loadedRate = Chunk?.Rate > 0 ? Chunk.Rate : DefaultRate;
        var scaled = tok.DwellMs * (double)loadedRate / RateWpm;
        if (tok.Kind is "heading" or "gap")
        {
            return Math.Max(750.0, scaled);
        }
        return Math.Max(10.0, scaled);
    }
}
