using System.Text.Json;
using System.Text.Json.Serialization;

namespace Nemalo.Core;

/// <summary>
/// Stores explicit user UI preferences locally (theme mode, typography size,
/// column measure, preferred WPM, and last selected library folder). Never
/// stores reading history, open book state, or playback progress.
/// </summary>
public sealed record DesktopPreferences(
    [property: JsonPropertyName("theme_mode")] string ThemeMode = "system",
    [property: JsonPropertyName("font_size")] double FontSize = 20.0,
    [property: JsonPropertyName("measure_index")] int MeasureIndex = 1,
    [property: JsonPropertyName("rate_wpm")] int RateWpm = ReaderSessionState.DefaultRate,
    [property: JsonPropertyName("last_library_path")] string? LastLibraryPath = null)
{
    private static readonly JsonSerializerOptions JsonOptions = new()
    {
        WriteIndented = true,
        PropertyNameCaseInsensitive = true,
    };

    public DesktopPreferences Sanitized() => new(
        ThemeMode: ThemePaletteResolver.NormalizeMode(ThemeMode),
        FontSize: Math.Clamp(FontSize, 14.0, 34.0),
        MeasureIndex: Math.Clamp(MeasureIndex, 0, 2),
        RateWpm: Math.Clamp(RateWpm, ReaderSessionState.MinRate, ReaderSessionState.MaxRate),
        LastLibraryPath: string.IsNullOrWhiteSpace(LastLibraryPath) ? null : LastLibraryPath.Trim());

    public static string DefaultPath()
    {
        var appData = Environment.GetFolderPath(Environment.SpecialFolder.ApplicationData);
        return Path.Combine(appData, "Nemalo", "desktop-prefs.json");
    }

    public static DesktopPreferences Load(string? path = null)
    {
        var file = path ?? DefaultPath();
        try
        {
            if (!File.Exists(file))
            {
                return new DesktopPreferences();
            }
            var raw = File.ReadAllText(file);
            var parsed = JsonSerializer.Deserialize<DesktopPreferences>(raw, JsonOptions);
            return parsed is null ? new DesktopPreferences() : parsed.Sanitized();
        }
        catch
        {
            return new DesktopPreferences();
        }
    }

    public void Save(string? path = null)
    {
        var file = path ?? DefaultPath();
        var clean = Sanitized();
        try
        {
            var dir = Path.GetDirectoryName(file);
            if (!string.IsNullOrWhiteSpace(dir))
            {
                Directory.CreateDirectory(dir);
            }
            var tmp = file + "." + Guid.NewGuid().ToString("N") + ".tmp";
            var content = System.Text.Encoding.UTF8.GetBytes(JsonSerializer.Serialize(clean, JsonOptions));
            try
            {
                using (var fs = new FileStream(tmp, FileMode.CreateNew, FileAccess.Write, FileShare.None))
                {
                    fs.Write(content, 0, content.Length);
                }
                File.Move(tmp, file, overwrite: true);
            }
            catch
            {
                try { File.Delete(tmp); } catch { }
                throw;
            }
        }
        catch
        {
            // Preference persistence is best-effort and never blocks reading.
        }
    }
}
