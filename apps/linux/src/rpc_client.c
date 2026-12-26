#include "rpc_client.h"

#include <signal.h>
#include <string.h>

struct NemaloRpcClient {
    GSubprocess *proc;
    GInputStream *reader;
    GByteArray *read_buf;
    GOutputStream *writer;
    GMutex mutex;
    gint64 next_id;
    bool closed;
};

#define NEMALO_RPC_ERROR (nemalo_rpc_error_quark())
static GQuark nemalo_rpc_error_quark(void) {
    return g_quark_from_static_string("nemalo-rpc-error-quark");
}

NemaloRpcClient *nemalo_rpc_client_new_streams(GInputStream *stdout_stream, GOutputStream *stdin_stream) {
    g_return_val_if_fail(stdout_stream != NULL && stdin_stream != NULL, NULL);

    NemaloRpcClient *c = g_new0(NemaloRpcClient, 1);
    c->proc = NULL;
    c->reader = g_object_ref(stdout_stream);
    c->read_buf = g_byte_array_new();
    c->writer = g_object_ref(stdin_stream);
    g_mutex_init(&c->mutex);
    return c;
}

NemaloRpcClient *nemalo_rpc_client_start(
    const char *binary_path,
    const char *library_path,
    bool allow_network,
    const char *theme,
    GError **error
) {
    if (!binary_path || binary_path[0] == '\0') {
        g_set_error(error, NEMALO_RPC_ERROR, 1, "Nemalo core binary path is required");
        return NULL;
    }
    signal(SIGPIPE, SIG_IGN);

    GPtrArray *argv = g_ptr_array_new();
    g_ptr_array_add(argv, (gpointer)binary_path);
    g_ptr_array_add(argv, (gpointer)"rpc");
    g_ptr_array_add(argv, (gpointer)"--transport");
    g_ptr_array_add(argv, (gpointer)"stdio");
    g_ptr_array_add(argv, (gpointer)(allow_network ? "--allow-network" : "--no-network"));
    if (library_path && library_path[0] != '\0') {
        g_ptr_array_add(argv, (gpointer)"--library");
        g_ptr_array_add(argv, (gpointer)library_path);
    }
    if (theme && theme[0] != '\0') {
        g_ptr_array_add(argv, (gpointer)"--theme");
        g_ptr_array_add(argv, (gpointer)theme);
    }
    g_ptr_array_add(argv, NULL);

    GSubprocessLauncher *launcher = g_subprocess_launcher_new(
        G_SUBPROCESS_FLAGS_STDIN_PIPE | G_SUBPROCESS_FLAGS_STDOUT_PIPE | G_SUBPROCESS_FLAGS_STDERR_SILENCE
    );
    GSubprocess *proc = g_subprocess_launcher_spawnv(launcher, (const char *const *)argv->pdata, error);
    g_object_unref(launcher);
    g_ptr_array_free(argv, TRUE);

    if (!proc) {
        return NULL;
    }

    NemaloRpcClient *c = g_new0(NemaloRpcClient, 1);
    c->proc = proc;
    c->reader = g_object_ref(g_subprocess_get_stdout_pipe(proc));
    c->read_buf = g_byte_array_new();
    c->writer = g_object_ref(g_subprocess_get_stdin_pipe(proc));
    g_mutex_init(&c->mutex);
    return c;
}

JsonNode *nemalo_rpc_client_call(
    NemaloRpcClient *client,
    const char *method,
    JsonObject *params_or_null,
    int *rpc_error_code_out,
    GError **error
) {
    if (rpc_error_code_out) {
        *rpc_error_code_out = 0;
    }
    g_return_val_if_fail(client != NULL && method != NULL, NULL);

    g_mutex_lock(&client->mutex);
    if (client->closed) {
        g_mutex_unlock(&client->mutex);
        g_set_error(error, NEMALO_RPC_ERROR, 2, "RPC client is closed");
        return NULL;
    }

    client->next_id++;
    gint64 req_id = client->next_id;
    JsonObject *req_obj = json_object_new();
    json_object_set_string_member(req_obj, "jsonrpc", "2.0");
    json_object_set_int_member(req_obj, "id", req_id);
    json_object_set_string_member(req_obj, "method", method);
    if (params_or_null) {
        json_object_ref(params_or_null);
        json_object_set_object_member(req_obj, "params", params_or_null);
    }

    JsonNode *req_node = json_node_new(JSON_NODE_OBJECT);
    json_node_take_object(req_node, req_obj);

    JsonGenerator *gen = json_generator_new();
    json_generator_set_root(gen, req_node);
    gsize payload_len = 0;
    char *payload = json_generator_to_data(gen, &payload_len);
    g_object_unref(gen);
    json_node_unref(req_node);

    GString *line_out = g_string_sized_new(payload_len + 2);
    g_string_append_len(line_out, payload, (gssize)payload_len);
    g_string_append_c(line_out, '\n');
    g_free(payload);

    gsize written = 0;
    gboolean write_ok = g_output_stream_write_all(
        client->writer, line_out->str, line_out->len, &written, NULL, error
    );
    g_string_free(line_out, TRUE);
    if (!write_ok) {
        client->closed = true;
        g_mutex_unlock(&client->mutex);
        return NULL;
    }
    if (!g_output_stream_flush(client->writer, NULL, error)) {
        client->closed = true;
        g_mutex_unlock(&client->mutex);
        return NULL;
    }

    const gsize max_resp_bytes = 16 * 1024 * 1024;
    GError *read_err = NULL;
    char *resp_line = NULL;
    gsize line_len = 0;
    bool line_too_long = false;
    bool embedded_nul = false;
    gsize scanned = 0;
    while (true) {
        guint8 *nl = NULL;
        if (client->read_buf->len > scanned) {
            nl = (guint8 *)memchr(client->read_buf->data + scanned, '\n', client->read_buf->len - scanned);
        }
        if (nl) {
            gsize idx = (gsize)(nl - client->read_buf->data);
            gsize take = idx;
            if (take > 0 && client->read_buf->data[take - 1] == '\r') {
                take--;
            }
            if (take > max_resp_bytes) {
                client->closed = true;
                line_too_long = true;
                break;
            }
            if (take > 0 && memchr(client->read_buf->data, '\0', take) != NULL) {
                client->closed = true;
                embedded_nul = true;
                break;
            }
            resp_line = g_malloc(take + 1);
            if (take > 0) {
                memcpy(resp_line, client->read_buf->data, take);
            }
            resp_line[take] = '\0';
            line_len = take;
            g_byte_array_remove_range(client->read_buf, 0, (guint)(idx + 1));
            break;
        }
        scanned = client->read_buf->len;
        if (client->read_buf->len > max_resp_bytes) {
            client->closed = true;
            line_too_long = true;
            break;
        }
        guint8 tmp[4096];
        gssize n = g_input_stream_read(client->reader, tmp, sizeof(tmp), NULL, &read_err);
        if (n < 0) {
            client->closed = true;
            break;
        }
        if (n == 0) {
            if (client->read_buf->len > 0) {
                gsize take = client->read_buf->len;
                if (client->read_buf->data[take - 1] == '\r') {
                    take--;
                }
                if (take > max_resp_bytes) {
                    line_too_long = true;
                } else if (take > 0 && memchr(client->read_buf->data, '\0', take) != NULL) {
                    embedded_nul = true;
                } else {
                    resp_line = g_malloc(take + 1);
                    if (take > 0) {
                        memcpy(resp_line, client->read_buf->data, take);
                    }
                    resp_line[take] = '\0';
                    line_len = take;
                }
                g_byte_array_set_size(client->read_buf, 0);
            }
            client->closed = true;
            break;
        }
        if ((gsize)n > max_resp_bytes - client->read_buf->len) {
            guint8 *chunk_nl = (guint8 *)memchr(tmp, '\n', (gsize)n);
            gsize add = chunk_nl ? (gsize)(chunk_nl - tmp) : (gsize)n;
            if (add > 0 && chunk_nl && tmp[add - 1] == '\r') {
                add--;
            }
            if (add > max_resp_bytes - client->read_buf->len) {
                client->closed = true;
                line_too_long = true;
                break;
            }
        }
        g_byte_array_append(client->read_buf, tmp, (guint)n);
    }
    JsonNode *res_copy = NULL;
    JsonParser *parser = NULL;

    if (line_too_long) {
        g_clear_error(&read_err);
        g_set_error(error, NEMALO_RPC_ERROR, 7, "RPC response exceeded 16 MiB limit for '%s'", method);
        goto unlock;
    }
    if (embedded_nul) {
        g_clear_error(&read_err);
        g_set_error(error, NEMALO_RPC_ERROR, 4, "RPC response contained embedded NUL byte for '%s'", method);
        goto unlock;
    }

    if (!resp_line) {
        if (read_err) {
            g_propagate_error(error, read_err);
        } else {
            g_set_error(error, NEMALO_RPC_ERROR, 3, "Nemalo core closed stdout before replying to '%s'", method);
        }
        goto unlock;
    }

    parser = json_parser_new();
    if (!json_parser_load_from_data(parser, resp_line, (gssize)line_len, error)) {
        client->closed = true;
        g_free(resp_line);
        g_object_unref(parser);
        goto unlock;
    }
    g_free(resp_line);

    JsonNode *root = json_parser_get_root(parser);
    if (!root || !JSON_NODE_HOLDS_OBJECT(root)) {
        client->closed = true;
        g_object_unref(parser);
        g_set_error(error, NEMALO_RPC_ERROR, 4, "RPC response was not a JSON object");
        goto unlock;
    }

    JsonObject *root_obj = json_node_get_object(root);
    bool id_ok = false;
    bool id_is_null = false;
    if (json_object_has_member(root_obj, "id")) {
        JsonNode *id_node = json_object_get_member(root_obj, "id");
        if (!id_node || JSON_NODE_HOLDS_NULL(id_node)) {
            id_is_null = true;
        } else if (JSON_NODE_HOLDS_VALUE(id_node) && json_node_get_value_type(id_node) == G_TYPE_INT64) {
            id_ok = (json_node_get_int(id_node) == req_id);
        }
    }

    if ((id_ok || id_is_null) && json_object_has_member(root_obj, "error")) {
        JsonNode *err_node = json_object_get_member(root_obj, "error");
        if (err_node && JSON_NODE_HOLDS_OBJECT(err_node)) {
            JsonObject *err_obj = json_node_get_object(err_node);
            int code = -32001;
            if (json_object_has_member(err_obj, "code")) {
                JsonNode *cn = json_object_get_member(err_obj, "code");
                if (cn && JSON_NODE_HOLDS_VALUE(cn) && json_node_get_value_type(cn) == G_TYPE_INT64) {
                    code = (int)json_node_get_int(cn);
                }
            }
            const char *msg = "RPC error";
            if (json_object_has_member(err_obj, "message")) {
                JsonNode *mn = json_object_get_member(err_obj, "message");
                if (mn && JSON_NODE_HOLDS_VALUE(mn) && json_node_get_value_type(mn) == G_TYPE_STRING) {
                    const char *s = json_node_get_string(mn);
                    if (s) msg = s;
                }
            }
            if (rpc_error_code_out) {
                *rpc_error_code_out = code;
            }
            g_set_error(error, NEMALO_RPC_ERROR, code, "%s", msg ? msg : "RPC error");
            g_object_unref(parser);
            goto unlock;
        }
    }

    if (!id_ok) {
        client->closed = true;
        g_object_unref(parser);
        g_set_error(error, NEMALO_RPC_ERROR, 6, "RPC response id mismatch for '%s'", method);
        goto unlock;
    }

    if (!json_object_has_member(root_obj, "result")) {
        g_object_unref(parser);
        g_set_error(error, NEMALO_RPC_ERROR, 5, "RPC response had neither result nor error");
        goto unlock;
    }

    JsonNode *res_node = json_object_get_member(root_obj, "result");
    if (!res_node || !JSON_NODE_HOLDS_OBJECT(res_node)) {
        g_object_unref(parser);
        g_set_error(error, NEMALO_RPC_ERROR, 4, "RPC response result was not a JSON object");
        goto unlock;
    }

    res_copy = json_node_copy(res_node);
    g_object_unref(parser);

unlock:
    g_mutex_unlock(&client->mutex);
    return res_copy;
}

typedef struct {
    GCancellable *cancel;
    GMutex mutex;
    GCond cond;
    bool done;
    guint timeout_ms;
} ExitWatchdog;

static gpointer exit_watchdog_thread(gpointer data) {
    ExitWatchdog *w = (ExitWatchdog *)data;
    gint64 deadline = g_get_monotonic_time() + (gint64)w->timeout_ms * G_TIME_SPAN_MILLISECOND;
    g_mutex_lock(&w->mutex);
    while (!w->done) {
        if (!g_cond_wait_until(&w->cond, &w->mutex, deadline)) {
            break;
        }
    }
    bool timed_out = !w->done;
    g_mutex_unlock(&w->mutex);
    if (timed_out) {
        g_cancellable_cancel(w->cancel);
    }
    return NULL;
}

void nemalo_rpc_client_free(NemaloRpcClient *client) {
    if (!client) {
        return;
    }
    g_mutex_lock(&client->mutex);
    client->closed = true;
    g_mutex_unlock(&client->mutex);

    if (client->writer) {
        g_output_stream_close(client->writer, NULL, NULL);
        g_object_unref(client->writer);
    }
    if (client->reader) {
        g_input_stream_close(client->reader, NULL, NULL);
        g_object_unref(client->reader);
    }
    if (client->read_buf) {
        g_byte_array_free(client->read_buf, TRUE);
        client->read_buf = NULL;
    }
    if (client->proc) {
        ExitWatchdog wd;
        wd.cancel = g_cancellable_new();
        g_mutex_init(&wd.mutex);
        g_cond_init(&wd.cond);
        wd.done = false;
        wd.timeout_ms = 1500;
        GThread *th = g_thread_new("nemalo-rpc-exit", exit_watchdog_thread, &wd);

        GError *wait_err = NULL;
        gboolean exited = g_subprocess_wait(client->proc, wd.cancel, &wait_err);
        g_clear_error(&wait_err);

        g_mutex_lock(&wd.mutex);
        wd.done = true;
        g_cond_signal(&wd.cond);
        g_mutex_unlock(&wd.mutex);
        if (th) {
            g_thread_join(th);
        }
        g_cond_clear(&wd.cond);
        g_mutex_clear(&wd.mutex);
        g_object_unref(wd.cancel);

        if (!exited) {
            g_subprocess_force_exit(client->proc);
            g_subprocess_wait(client->proc, NULL, NULL);
        }
        g_object_unref(client->proc);
    }
    g_mutex_clear(&client->mutex);
    g_free(client);
}
