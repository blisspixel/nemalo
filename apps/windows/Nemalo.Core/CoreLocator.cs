namespace Nemalo.Core;

/// <summary>
/// Locates the local cgo-free Nemalo Go executable without downloading or
/// executing untrusted files.
/// </summary>
public static class CoreLocator
{
    public static string? ResolveBinary(string? explicitEnv = null, string? appBaseDirectory = null)
    {
        var envPath = explicitEnv ?? Environment.GetEnvironmentVariable("NEMALO_CORE_BIN");
        if (!string.IsNullOrWhiteSpace(envPath) && File.Exists(envPath))
        {
            return Path.GetFullPath(envPath);
        }

        var baseDir = appBaseDirectory ?? AppContext.BaseDirectory;
        var exeName = OperatingSystem.IsWindows() ? "nemalo.exe" : "nemalo";
        var sibling = Path.Combine(baseDir, exeName);
        if (File.Exists(sibling))
        {
            return Path.GetFullPath(sibling);
        }

        var pathEnv = Environment.GetEnvironmentVariable("PATH") ?? string.Empty;
        foreach (var dir in pathEnv.Split(Path.PathSeparator, StringSplitOptions.RemoveEmptyEntries | StringSplitOptions.TrimEntries))
        {
            var cleanDir = dir.Trim().Trim('"');
            if (string.IsNullOrEmpty(cleanDir))
            {
                continue;
            }
            var candidate = Path.Combine(cleanDir, exeName);
            if (File.Exists(candidate))
            {
                return Path.GetFullPath(candidate);
            }
        }
        return null;
    }
}
