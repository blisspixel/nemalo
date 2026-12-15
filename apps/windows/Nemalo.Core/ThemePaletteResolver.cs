namespace Nemalo.Core;

public readonly record struct RgbColor(byte R, byte G, byte B);

/// <summary>
/// Resolves Nemalo's selective-color Light, Dark, and System themes matching
/// internal/theme (decision 0122).
/// </summary>
public static class ThemePaletteResolver
{
    public static readonly ThemePalette FallbackLight = new(
        Name: "light",
        Surface: "#FAF8F4",
        SurfaceAlt: "#F1EDE4",
        Border: "#D6CFC2",
        BorderFocus: "#1D4ED8",
        Ink: "#1C1917",
        Muted: "#57534E",
        Accent: "#1D4ED8",
        Success: "#166534",
        Warning: "#92400E",
        Danger: "#B91C1C",
        Network: "#0E7490",
        ReaderAccent: "#A63408",
        HighlightBg: "#EFE6D5");

    public static readonly ThemePalette FallbackDark = new(
        Name: "dark",
        Surface: "#16181D",
        SurfaceAlt: "#1E2128",
        Border: "#313641",
        BorderFocus: "#60A5FA",
        Ink: "#E7E5E4",
        Muted: "#A1A1AA",
        Accent: "#60A5FA",
        Success: "#4ADE80",
        Warning: "#FBBF24",
        Danger: "#F87171",
        Network: "#22D3EE",
        ReaderAccent: "#FB923C",
        HighlightBg: "#2A2F3A");

    public static string NormalizeMode(string? mode) => (mode ?? string.Empty).Trim().ToLowerInvariant() switch
    {
        "light" => "light",
        "dark" => "dark",
        _ => "system",
    };

    public static string NextMode(string? mode) => NormalizeMode(mode) switch
    {
        "system" => "light",
        "light" => "dark",
        _ => "system",
    };

    public static ThemePalette Resolve(ThemeSpec? spec, string? mode, bool osPrefersDark)
    {
        var light = spec?.Light ?? FallbackLight;
        var dark = spec?.Dark ?? FallbackDark;
        return NormalizeMode(mode) switch
        {
            "light" => light,
            "dark" => dark,
            _ => osPrefersDark ? dark : light,
        };
    }

    public static RgbColor ParseHex(string hex)
    {
        if (string.IsNullOrWhiteSpace(hex) || hex.Length != 7 || hex[0] != '#')
        {
            throw new FormatException($"Invalid hex color '{hex}'.");
        }
        return new RgbColor(
            Convert.ToByte(hex[1..3], 16),
            Convert.ToByte(hex[3..5], 16),
            Convert.ToByte(hex[5..7], 16));
    }

    public static double ContrastRatio(string hexA, string hexB)
    {
        var la = RelativeLuminance(ParseHex(hexA));
        var lb = RelativeLuminance(ParseHex(hexB));
        if (la < lb)
        {
            (la, lb) = (lb, la);
        }
        return (la + 0.05) / (lb + 0.05);
    }

    private static double RelativeLuminance(RgbColor c) =>
        0.2126 * Linear(c.R / 255.0) +
        0.7152 * Linear(c.G / 255.0) +
        0.0722 * Linear(c.B / 255.0);

    private static double Linear(double v) =>
        v <= 0.03928 ? v / 12.92 : Math.Pow((v + 0.055) / 1.055, 2.4);
}
