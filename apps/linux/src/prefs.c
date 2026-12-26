#include "prefs.h"

#include "reader_state.h"
#include "theme.h"

#include <errno.h>
#include <glib/gstdio.h>
#include <json-glib/json-glib.h>
#include <limits.h>
#include <string.h>
#include <sys/stat.h>
#include <unistd.h>

void nemalo_prefs_defaults(NemaloDesktopPrefs *prefs) {
    if (!prefs) return;
    memset(prefs, 0, sizeof(*prefs));
    g_strlcpy(prefs->theme_mode, "system", sizeof(prefs->theme_mode));
    prefs->font_size_pt = 16;
    prefs->measure_index = 1;
    prefs->rate_wpm = NEMALO_DEFAULT_RATE;
    prefs->last_library_path = NULL;
}

void nemalo_prefs_sanitize(NemaloDesktopPrefs *prefs) {
    if (!prefs) return;
    const char *norm = nemalo_theme_normalize_mode(prefs->theme_mode);
    g_strlcpy(prefs->theme_mode, norm, sizeof(prefs->theme_mode));
    prefs->font_size_pt = CLAMP(prefs->font_size_pt, 14, 34);
    prefs->measure_index = CLAMP(prefs->measure_index, 0, 2);
    prefs->rate_wpm = CLAMP(prefs->rate_wpm, NEMALO_MIN_RATE, NEMALO_MAX_RATE);
    if (prefs->last_library_path) {
        g_strstrip(prefs->last_library_path);
        if (prefs->last_library_path[0] == '\0') {
            g_clear_pointer(&prefs->last_library_path, g_free);
        }
    }
}

void nemalo_prefs_clear(NemaloDesktopPrefs *prefs) {
    if (!prefs) return;
    g_clear_pointer(&prefs->last_library_path, g_free);
}

char *nemalo_prefs_default_path(void) {
    return g_build_filename(g_get_user_config_dir(), "nemalo", "desktop-prefs.json", NULL);
}

void nemalo_prefs_load(NemaloDesktopPrefs *prefs, const char *path_or_null) {
    if (!prefs) return;
    nemalo_prefs_defaults(prefs);

    char *owned = path_or_null ? NULL : nemalo_prefs_default_path();
    const char *path = path_or_null ? path_or_null : owned;
    if (!path || !g_file_test(path, G_FILE_TEST_IS_REGULAR)) {
        g_free(owned);
        return;
    }

    JsonParser *parser = json_parser_new();
    GError *err = NULL;
    if (json_parser_load_from_file(parser, path, &err)) {
        JsonNode *root = json_parser_get_root(parser);
        if (root && JSON_NODE_HOLDS_OBJECT(root)) {
            JsonObject *obj = json_node_get_object(root);
            if (json_object_has_member(obj, "theme_mode")) {
                JsonNode *n = json_object_get_member(obj, "theme_mode");
                if (n && JSON_NODE_HOLDS_VALUE(n) && json_node_get_value_type(n) == G_TYPE_STRING) {
                    const char *s = json_node_get_string(n);
                    if (s) {
                        g_strlcpy(prefs->theme_mode, s, sizeof(prefs->theme_mode));
                    }
                }
            }
            if (json_object_has_member(obj, "font_size")) {
                JsonNode *n = json_object_get_member(obj, "font_size");
                if (n && JSON_NODE_HOLDS_VALUE(n)) {
                    GType vt = json_node_get_value_type(n);
                    if (vt == G_TYPE_INT64 || vt == G_TYPE_DOUBLE) {
                        gint64 v = json_node_get_int(n);
                        prefs->font_size_pt = (int)CLAMP(v, 14, 34);
                    }
                }
            }
            if (json_object_has_member(obj, "measure_index")) {
                JsonNode *n = json_object_get_member(obj, "measure_index");
                if (n && JSON_NODE_HOLDS_VALUE(n)) {
                    GType vt = json_node_get_value_type(n);
                    if (vt == G_TYPE_INT64 || vt == G_TYPE_DOUBLE) {
                        gint64 v = json_node_get_int(n);
                        prefs->measure_index = (int)CLAMP(v, 0, 2);
                    }
                }
            }
            if (json_object_has_member(obj, "rate_wpm")) {
                JsonNode *n = json_object_get_member(obj, "rate_wpm");
                if (n && JSON_NODE_HOLDS_VALUE(n)) {
                    GType vt = json_node_get_value_type(n);
                    if (vt == G_TYPE_INT64 || vt == G_TYPE_DOUBLE) {
                        gint64 v = json_node_get_int(n);
                        prefs->rate_wpm = (int)CLAMP(v, NEMALO_MIN_RATE, NEMALO_MAX_RATE);
                    }
                }
            }
            if (json_object_has_member(obj, "last_library_path")) {
                JsonNode *n = json_object_get_member(obj, "last_library_path");
                if (n && JSON_NODE_HOLDS_VALUE(n) && json_node_get_value_type(n) == G_TYPE_STRING) {
                    const char *s = json_node_get_string(n);
                    if (s && s[0] != '\0') {
                        prefs->last_library_path = g_strdup(s);
                    }
                }
            }
        }
    }
    g_clear_error(&err);
    g_object_unref(parser);
    g_free(owned);
    nemalo_prefs_sanitize(prefs);
}

void nemalo_prefs_save(const NemaloDesktopPrefs *prefs, const char *path_or_null) {
    if (!prefs) return;
    NemaloDesktopPrefs clean;
    nemalo_prefs_defaults(&clean);
    g_strlcpy(clean.theme_mode, prefs->theme_mode, sizeof(clean.theme_mode));
    clean.font_size_pt = prefs->font_size_pt;
    clean.measure_index = prefs->measure_index;
    clean.rate_wpm = prefs->rate_wpm;
    clean.last_library_path = prefs->last_library_path ? g_strdup(prefs->last_library_path) : NULL;
    nemalo_prefs_sanitize(&clean);

    char *owned = path_or_null ? NULL : nemalo_prefs_default_path();
    const char *path = path_or_null ? path_or_null : owned;
    if (!path) {
        nemalo_prefs_clear(&clean);
        return;
    }

    char *dir = g_path_get_dirname(path);
    g_mkdir_with_parents(dir, 0700);
    g_free(dir);

    JsonObject *obj = json_object_new();
    json_object_set_string_member(obj, "theme_mode", clean.theme_mode);
    json_object_set_int_member(obj, "font_size", clean.font_size_pt);
    json_object_set_int_member(obj, "measure_index", clean.measure_index);
    json_object_set_int_member(obj, "rate_wpm", clean.rate_wpm);
    if (clean.last_library_path) {
        json_object_set_string_member(obj, "last_library_path", clean.last_library_path);
    }

    JsonNode *root = json_node_new(JSON_NODE_OBJECT);
    json_node_take_object(root, obj);
    JsonGenerator *gen = json_generator_new();
    json_generator_set_pretty(gen, TRUE);
    json_generator_set_root(gen, root);
    gsize len = 0;
    char *data = json_generator_to_data(gen, &len);
    char *dir_name = g_path_get_dirname(path);
    char *tmpl = g_build_filename(dir_name, ".desktop-prefs.XXXXXX", NULL);
    g_free(dir_name);
    int fd = g_mkstemp(tmpl);
    if (fd >= 0) {
        (void)fchmod(fd, 0600);
        gsize off = 0;
        bool ok = true;
        while (off < len) {
            ssize_t w = write(fd, data + off, len - off);
            if (w < 0) {
                if (errno == EINTR) continue;
                ok = false;
                break;
            }
            off += (gsize)w;
        }
        if (close(fd) != 0) ok = false;
        if (!ok || g_rename(tmpl, path) != 0) {
            g_unlink(tmpl);
        }
    }
    g_free(tmpl);
    g_free(data);
    g_object_unref(gen);
    json_node_unref(root);
    g_free(owned);
    nemalo_prefs_clear(&clean);
}
