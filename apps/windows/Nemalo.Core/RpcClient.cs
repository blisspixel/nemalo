using System.Diagnostics;
using System.Text;
using System.Text.Json;
using System.Text.Json.Serialization;

namespace Nemalo.Core;

public sealed class RpcException : Exception
{
    public int Code { get; }

    public RpcException(int code, string message) : base(message)
    {
        Code = code;
    }
}

/// <summary>
/// Newline-delimited JSON-RPC 2.0 client over local stdin/stdout pipes to
/// <c>nemalo rpc --transport stdio</c>. Opens zero network sockets and closes
/// cleanly by closing stdin EOF.
/// </summary>
public sealed class RpcClient : IAsyncDisposable
{
    private static readonly JsonSerializerOptions JsonOptions = new()
    {
        PropertyNameCaseInsensitive = true,
        DefaultIgnoreCondition = JsonIgnoreCondition.WhenWritingNull,
    };

    private const int MaxResponseChars = 16 * 1024 * 1024;
    private readonly Process? _process;
    private readonly TextReader _reader;
    private readonly TextWriter _writer;
    private readonly SemaphoreSlim _gate = new(1, 1);
    private readonly StringBuilder _leftover = new();
    private readonly char[] _readChunk = new char[4096];
    private int _nextId;
    private int _streamClosed;
    private int _disposed;

    public RpcClient(TextReader reader, TextWriter writer)
    {
        _reader = reader ?? throw new ArgumentNullException(nameof(reader));
        _writer = writer ?? throw new ArgumentNullException(nameof(writer));
    }

    private RpcClient(Process process)
    {
        _process = process;
        _reader = process.StandardOutput;
        _writer = process.StandardInput;
    }

    public static RpcClient Start(string binaryPath, string? libraryPath = null, bool allowNetwork = false, string? theme = null)
    {
        if (string.IsNullOrWhiteSpace(binaryPath))
        {
            throw new ArgumentException("Nemalo core binary path is required.", nameof(binaryPath));
        }

        var psi = new ProcessStartInfo
        {
            FileName = binaryPath,
            UseShellExecute = false,
            RedirectStandardInput = true,
            RedirectStandardOutput = true,
            RedirectStandardError = true,
            CreateNoWindow = true,
            StandardInputEncoding = new UTF8Encoding(false),
            StandardOutputEncoding = new UTF8Encoding(false),
            StandardErrorEncoding = new UTF8Encoding(false),
        };
        psi.ArgumentList.Add("rpc");
        psi.ArgumentList.Add("--transport");
        psi.ArgumentList.Add("stdio");
        psi.ArgumentList.Add(allowNetwork ? "--allow-network" : "--no-network");
        if (!string.IsNullOrWhiteSpace(libraryPath))
        {
            psi.ArgumentList.Add("--library");
            psi.ArgumentList.Add(libraryPath);
        }
        if (!string.IsNullOrWhiteSpace(theme))
        {
            psi.ArgumentList.Add("--theme");
            psi.ArgumentList.Add(theme);
        }

        var proc = Process.Start(psi) ?? throw new InvalidOperationException("Failed to start Nemalo core process.");
        // Drain stderr asynchronously so diagnostics never stall the pipe buffer.
        proc.ErrorDataReceived += (_, _) => { };
        proc.BeginErrorReadLine();
        return new RpcClient(proc);
    }

    public async Task<T> CallAsync<T>(string method, object? parameters = null, CancellationToken cancellationToken = default)
    {
        var raw = await CallRawAsync(method, parameters, cancellationToken).ConfigureAwait(false);
        var result = JsonSerializer.Deserialize<T>(raw.GetRawText(), JsonOptions);
        if (result is null)
        {
            throw new InvalidOperationException($"RPC method '{method}' returned null result.");
        }
        return result;
    }

    public Task<JsonElement> CallRawAsync(string method, object? parameters = null, CancellationToken cancellationToken = default) =>
        ExchangeAsync(method, parameters, cancellationToken, cancellationToken);

    // A stale reader may cancel while queued. Once sent, always drain this reply
    // before the next request can use the pipe.
    internal Task<JsonElement> CallForReaderAsync(string method, object parameters, CancellationToken admission) =>
        ExchangeAsync(method, parameters, admission, CancellationToken.None);

    private async Task<JsonElement> ExchangeAsync(string method, object? parameters, CancellationToken admission, CancellationToken cancellationToken)
    {
        ObjectDisposedException.ThrowIf(Volatile.Read(ref _disposed) != 0 || Volatile.Read(ref _streamClosed) != 0, this);
        await _gate.WaitAsync(admission).ConfigureAwait(false);
        try
        {
            ObjectDisposedException.ThrowIf(Volatile.Read(ref _disposed) != 0 || Volatile.Read(ref _streamClosed) != 0, this);
            admission.ThrowIfCancellationRequested();
            var id = Interlocked.Increment(ref _nextId);
            var payload = parameters is null
                ? JsonSerializer.Serialize(new { jsonrpc = "2.0", id, method }, JsonOptions)
                : JsonSerializer.Serialize(new { jsonrpc = "2.0", id, method, @params = parameters }, JsonOptions);

            await _writer.WriteLineAsync(payload.AsMemory(), CancellationToken.None).ConfigureAwait(false);
            await _writer.FlushAsync(CancellationToken.None).ConfigureAwait(false);

            var readTask = ReadLineBoundedAsync();
            string? line;
            if (cancellationToken.CanBeCanceled)
            {
                try
                {
                    line = await readTask.WaitAsync(cancellationToken).ConfigureAwait(false);
                }
                catch (OperationCanceledException) when (cancellationToken.IsCancellationRequested)
                {
                    // Stream now has an unread reply in flight; close stream so no later call desynchronizes.
                    // Keep _disposed clear so Close()/DisposeAsync() still stop the process and release _gate.
                    _ = readTask.ContinueWith(static t => _ = t.Exception, TaskContinuationOptions.OnlyOnFaulted);
                    Interlocked.Exchange(ref _streamClosed, 1);
                    CloseWriterBestEffort();
                    throw;
                }
            }
            else
            {
                line = await readTask.ConfigureAwait(false);
            }
            if (line is null)
            {
                Interlocked.Exchange(ref _streamClosed, 1);
                throw new EndOfStreamException($"Nemalo core closed stdout before replying to '{method}'.");
            }

            JsonDocument doc;
            try
            {
                doc = JsonDocument.Parse(line);
            }
            catch
            {
                Interlocked.Exchange(ref _streamClosed, 1);
                throw;
            }
            using var _doc = doc;
            var root = doc.RootElement;
            var idIsNull = root.TryGetProperty("id", out var idElem) && idElem.ValueKind == JsonValueKind.Null;
            var idOk = root.TryGetProperty("id", out idElem) &&
                       idElem.ValueKind == JsonValueKind.Number &&
                       idElem.TryGetInt32(out var respId) &&
                       respId == id;
            if ((idOk || idIsNull) && root.TryGetProperty("error", out var errElem) && errElem.ValueKind == JsonValueKind.Object)
            {
                var code = errElem.TryGetProperty("code", out var c) && c.TryGetInt32(out var ci) ? ci : -32001;
                var msg = errElem.TryGetProperty("message", out var m) && m.ValueKind == JsonValueKind.String ? m.GetString() ?? "RPC error" : "RPC error";
                throw new RpcException(code, msg);
            }
            if (!idOk)
            {
                Interlocked.Exchange(ref _streamClosed, 1);
                throw new InvalidOperationException($"RPC response id mismatch for '{method}': expected {id}.");
            }
            if (!root.TryGetProperty("result", out var resElem))
            {
                throw new InvalidOperationException($"RPC response for '{method}' had neither result nor error.");
            }
            return resElem.Clone();
        }
        finally
        {
            try
            {
                _gate.Release();
            }
            catch (ObjectDisposedException)
            {
                // Shutdown raced with an active request.
            }
        }
    }

    /// <summary>
    /// Synchronously closes stdin and waits briefly for the core process to exit.
    /// Safe for window shutdown handlers where async continuations may not run.
    /// </summary>
    public void Close()
    {
        if (Interlocked.Exchange(ref _disposed, 1) != 0)
        {
            return;
        }
        CloseWriterBestEffort();
        if (_process is not null)
        {
            try
            {
                if (!_process.WaitForExit(1500) && !_process.HasExited)
                {
                    _process.Kill(entireProcessTree: true);
                }
            }
            catch
            {
                // Best-effort process cleanup.
            }
            finally
            {
                _process.Dispose();
            }
        }
    }

    public async ValueTask DisposeAsync()
    {
        if (Interlocked.Exchange(ref _disposed, 1) != 0)
        {
            return;
        }
        CloseWriterBestEffort();
        if (_process is not null)
        {
            try
            {
                using var cts = new CancellationTokenSource(TimeSpan.FromSeconds(3));
                await _process.WaitForExitAsync(cts.Token).ConfigureAwait(false);
            }
            catch
            {
                try
                {
                    if (!_process.HasExited)
                    {
                        _process.Kill(entireProcessTree: true);
                    }
                }
                catch
                {
                    // Best-effort process cleanup.
                }
            }
            finally
            {
                _process.Dispose();
            }
        }
        if (await _gate.WaitAsync(TimeSpan.FromMilliseconds(500)).ConfigureAwait(false))
        {
            _gate.Dispose();
        }
    }

    private async Task<string?> ReadLineBoundedAsync()
    {
        if (_leftover.Length > 0)
        {
            for (var i = 0; i < _leftover.Length; i++)
            {
                if (_leftover[i] == '\n')
                {
                    var take = i > 0 && _leftover[i - 1] == '\r' ? i - 1 : i;
                    if (take > MaxResponseChars)
                    {
                        Interlocked.Exchange(ref _streamClosed, 1);
                        throw new InvalidDataException("RPC response exceeded 16 MiB limit.");
                    }
                    var line = _leftover.ToString(0, take);
                    _leftover.Remove(0, i + 1);
                    return line;
                }
            }
        }
        while (true)
        {
            var n = await _reader.ReadAsync(_readChunk.AsMemory(), CancellationToken.None).ConfigureAwait(false);
            if (n == 0)
            {
                if (_leftover.Length > 0)
                {
                    var take = _leftover[^1] == '\r' ? _leftover.Length - 1 : _leftover.Length;
                    if (take > MaxResponseChars)
                    {
                        Interlocked.Exchange(ref _streamClosed, 1);
                        throw new InvalidDataException("RPC response exceeded 16 MiB limit.");
                    }
                    var rem = _leftover.ToString(0, take);
                    _leftover.Clear();
                    return rem;
                }
                return null;
            }
            var nl = Array.IndexOf(_readChunk, '\n', 0, n);
            if (nl >= 0)
            {
                var hasCR = nl > 0 ? _readChunk[nl - 1] == '\r' : (_leftover.Length > 0 && _leftover[^1] == '\r');
                var take = _leftover.Length + nl - (hasCR ? 1 : 0);
                if (take > MaxResponseChars)
                {
                    Interlocked.Exchange(ref _streamClosed, 1);
                    throw new InvalidDataException("RPC response exceeded 16 MiB limit.");
                }
                _leftover.Append(_readChunk, 0, nl);
                var line = _leftover.ToString(0, take);
                _leftover.Clear();
                var rest = n - (nl + 1);
                if (rest > 0)
                {
                    _leftover.Append(_readChunk, nl + 1, rest);
                }
                return line;
            }
            if (_leftover.Length + n > MaxResponseChars + 1 || (_leftover.Length + n == MaxResponseChars + 1 && _readChunk[n - 1] != '\r'))
            {
                Interlocked.Exchange(ref _streamClosed, 1);
                throw new InvalidDataException("RPC response exceeded 16 MiB limit.");
            }
            _leftover.Append(_readChunk, 0, n);
        }
    }

    private void CloseWriterBestEffort()
    {
        try
        {
            _writer.Close();
        }
        catch
        {
            // Ignore stream close errors during shutdown.
        }
    }
}
