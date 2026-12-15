#ifndef NEMALO_RPC_CLIENT_H
#define NEMALO_RPC_CLIENT_H

#include <gio/gio.h>
#include <json-glib/json-glib.h>
#include <stdbool.h>

typedef struct NemaloRpcClient NemaloRpcClient;

NemaloRpcClient *nemalo_rpc_client_start(
    const char *binary_path,
    const char *library_path,
    bool allow_network,
    const char *theme,
    GError **error);

NemaloRpcClient *nemalo_rpc_client_new_streams(
    GInputStream *stdout_stream,
    GOutputStream *stdin_stream);

JsonNode *nemalo_rpc_client_call(
    NemaloRpcClient *client,
    const char *method,
    JsonObject *params_or_null,
    int *rpc_error_code_out,
    GError **error);

void nemalo_rpc_client_free(NemaloRpcClient *client);

#endif
