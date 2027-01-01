#include "bookmark_session.h"

#include <string.h>

/* The GTK owner loop calls these synchronously. A session owns one target,
 * never survives its borrowed client, and never retains a note receipt. */
struct NemaloBookmarkSession {
    NemaloRpcClient *rpc;
    char *root;
    char *library_id;
    char *asset_id;
    char *target;
    char *prior;
};

static const char *str_field(JsonObject *object, const char *key) {
    JsonNode *node = object ? json_object_get_member(object, key) : NULL;
    return node && JSON_NODE_HOLDS_VALUE(node) && json_node_get_value_type(node) == G_TYPE_STRING
        ? json_node_get_string(node) : NULL;
}

bool nemalo_bookmark_has_note(const char *draft) {
    for (const char *p = draft; p && *p; p = g_utf8_next_char(p)) {
        if (!g_unichar_isspace(g_utf8_get_char(p))) return true;
    }
    return false;
}

bool nemalo_bookmark_supported(JsonObject *hello) {
    static const char *required[] = {
        "bookmarks.bound.bind", "bookmarks.bound.save", "bookmarks.bound.note", "bookmarks.bound.release"
    };
    JsonNode *node = hello ? json_object_get_member(hello, "methods") : NULL;
    if (!node || !JSON_NODE_HOLDS_ARRAY(node)) return false;
    JsonArray *methods = json_node_get_array(node);
    for (guint i = 0; i < G_N_ELEMENTS(required); i++) {
        bool found = false;
        for (guint j = 0; j < json_array_get_length(methods); j++) {
            JsonNode *item = json_array_get_element(methods, j);
            if (JSON_NODE_HOLDS_VALUE(item) && json_node_get_value_type(item) == G_TYPE_STRING &&
                g_strcmp0(json_node_get_string(item), required[i]) == 0) {
                found = true;
                break;
            }
        }
        if (!found) return false;
    }
    return true;
}

static JsonNode *call(NemaloRpcClient *rpc, const char *method, JsonObject *params) {
    JsonNode *reply = nemalo_rpc_client_call(rpc, method, params, NULL, NULL);
    json_object_unref(params);
    return reply;
}

static JsonObject *at_root(const char *root) {
    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", root);
    return params;
}

bool nemalo_bookmark_open(NemaloRpcClient *rpc, const char *root, const char *library_id,
                          const char *asset_id, bool supported, NemaloBookmarkSession **session) {
    *session = NULL;
    if (!rpc || !root || !g_path_is_absolute(root) || !library_id || !*library_id || !asset_id || !*asset_id)
        return false;
    g_autoptr(JsonNode) status = call(rpc, "library.status", at_root(root));
    JsonObject *lib = status ? json_node_get_object(status) : NULL;
    if (g_strcmp0(str_field(lib, "status"), "initialized") ||
        g_strcmp0(str_field(lib, "root"), root) || g_strcmp0(str_field(lib, "library_id"), library_id))
        return false;
    if (!supported) return true;

    g_autoptr(JsonNode) list = call(rpc, "bookmarks.list", at_root(root));
    if (!list) return true; /* Never-enabled libraries have no journal. */
    JsonObject *state = json_node_get_object(list);
    if (g_strcmp0(str_field(state, "library"), root) || g_strcmp0(str_field(state, "library_id"), library_id))
        return false;
    JsonNode *enabled = json_object_get_member(state, "enabled");
    JsonNode *rows = json_object_get_member(state, "bookmarks");
    if (!enabled || !JSON_NODE_HOLDS_VALUE(enabled) || json_node_get_value_type(enabled) != G_TYPE_BOOLEAN ||
        !json_node_get_boolean(enabled) || !rows || !JSON_NODE_HOLDS_ARRAY(rows)) return true;

    JsonArray *marks = json_node_get_array(rows);
    const char *prior = NULL;
    for (guint i = 0; i < json_array_get_length(marks); i++) {
        JsonNode *entry = json_array_get_element(marks, i);
        if (!JSON_NODE_HOLDS_OBJECT(entry)) return true;
        JsonObject *mark = json_node_get_object(entry);
        const char *asset = str_field(mark, "asset_id");
        if (!asset || !*asset) return true;
        if (strcmp(asset, asset_id) == 0) {
            if (prior) return true;
            prior = str_field(mark, "note");
            if (!prior) return true;
        }
    }

    JsonObject *params = at_root(root);
    json_object_set_string_member(params, "library_id", library_id);
    g_autoptr(JsonNode) bound = call(rpc, "bookmarks.bound.bind", params);
    const char *target = bound ? str_field(json_node_get_object(bound), "target") : NULL;
    if (!target || !*target) return false;
    NemaloBookmarkSession *s = g_new0(NemaloBookmarkSession, 1);
    s->rpc = rpc;
    s->root = g_strdup(root);
    s->library_id = g_strdup(library_id);
    s->asset_id = g_strdup(asset_id);
    s->prior = g_strdup(prior ? prior : "");
    s->target = g_strdup(target);
    *session = s;
    return true;
}

void nemalo_bookmark_close(NemaloBookmarkSession *s) {
    if (!s) return;
    if (s->target) {
        JsonObject *params = json_object_new();
        json_object_set_string_member(params, "target", s->target);
        JsonNode *released = call(s->rpc, "bookmarks.bound.release", params);
        g_clear_pointer(&released, json_node_unref);
    }
    nemalo_bookmark_discard(s);
}

/* Pipe shutdown invalidates both handles. Never block the close watchdog
 * on a release round trip to an unresponsive core. */
void nemalo_bookmark_discard(NemaloBookmarkSession *s) {
    if (!s) return;
    g_free(s->root);
    g_free(s->library_id);
    g_free(s->asset_id);
    g_free(s->target);
    g_free(s->prior);
    g_free(s);
}

NemaloBookmarkOutcome nemalo_bookmark_save(
    NemaloBookmarkSession *s, NemaloRpcClient *rpc,
    const char *root, const char *library_id, const NemaloReaderState *reader, const char *draft
) {
    const NemaloReaderChunk *chunk = reader ? reader->chunk : NULL;
    if (!s || !s->target || s->rpc != rpc || g_strcmp0(root, s->root) ||
        g_strcmp0(library_id, s->library_id) || !chunk || g_strcmp0(chunk->asset_id, s->asset_id) ||
        !chunk->representation || !*chunk->representation ||
        !chunk->representation_id || !*chunk->representation_id) return NEMALO_BOOKMARK_INACTIVE;

    const NemaloReaderToken *tok = nemalo_reader_state_current_token(reader);
    JsonObject *params = at_root(s->root);
    json_object_set_string_member(params, "library_id", s->library_id);
    json_object_set_string_member(params, "target", s->target);
    json_object_set_string_member(params, "asset_id", s->asset_id);
    json_object_set_string_member(params, "representation", chunk->representation);
    json_object_set_string_member(params, "representation_id", chunk->representation_id);
    json_object_set_int_member(params, "unit", tok ? tok->unit : chunk->unit);
    json_object_set_int_member(params, "offset", tok ? tok->offset : chunk->offset);
    json_object_set_string_member(params, "cursor", "");
    json_object_set_string_member(params, "prior_note", s->prior);
    g_autofree char *old = g_steal_pointer(&s->target);
    g_autoptr(JsonNode) saved = call(rpc, "bookmarks.bound.save", params);
    JsonObject *result = saved ? json_node_get_object(saved) : NULL;
    const char *id = str_field(result, "bookmark_id");
    if (!id || !*id) return NEMALO_BOOKMARK_UNKNOWN;

    const char *target = str_field(result, "target");
    const char *receipt = str_field(result, "receipt");
    if (!target || !*target || !receipt || !*receipt || !strcmp(target, old))
        return NEMALO_BOOKMARK_LOCATION_ONLY;

    if (nemalo_bookmark_has_note(draft)) {
        JsonObject *np = json_object_new();
        json_object_set_string_member(np, "receipt", receipt);
        json_object_set_string_member(np, "text", draft);
        g_autoptr(JsonNode) noted = call(rpc, "bookmarks.bound.note", np);
        if (!noted || g_strcmp0(str_field(json_node_get_object(noted), "bookmark_id"), id))
            return NEMALO_BOOKMARK_NOTE_UNKNOWN;
        g_free(s->prior);
        s->prior = g_strdup(draft);
    }
    s->target = g_strdup(target);
    return NEMALO_BOOKMARK_SAVED;
}
