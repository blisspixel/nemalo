#include "window.h"

#include "bookmark_session.h"
#include "core_locator.h"
#include "holdings_page.h"
#include "prefs.h"
#include "reader_state.h"
#include "rpc_client.h"
#include "theme.h"

#include <gdk/gdkkeysyms.h>
#include <json-glib/json-glib.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

typedef struct {
    char *id;
    char *format;
    char *title;
    char *meta;
    char *reason;
} HoldingItem;

typedef struct {
    char *asset_id;
    int unit;
    int offset;
    char *cursor;
} JumpTarget;

typedef struct {
    char *name;
    char *summary;
    bool can_acquire;
} OfferedFileItem;

typedef struct {
    gatomicrefcount ref_count;
    bool destroyed;
    GCancellable *window_cancel;
    gulong dark_notify_id;

    AdwApplicationWindow *window;
    GtkCssProvider *css_provider;
    AdwNavigationSplitView *split_view;
    GtkListBox *nav_list;
    bool suppress_nav_signal;
    AdwBanner *banner;
    GtkStack *content_stack;

    GtkLabel *core_status_label;
    GtkButton *theme_button;

    /* Home */
    GtkEntry *library_entry;
    GtkLabel *library_state_label;
    GtkLabel *doctor_label;
    GtkLabel *network_badge;
    GtkLabel *speech_badge;
    GtkButton *enable_bookmarks_button;
    GtkListBox *bookmarks_list;
    GtkButton *resume_bookmark_button;
    GtkButton *delete_bookmark_button;
    GPtrArray *bookmark_targets; /* JumpTarget* */
    int selected_bookmark_idx;

    /* Library */
    GtkEntry *library_query_entry;
    GtkDropDown *format_dropdown;
    GtkListBox *holdings_list;
    GtkScrolledWindow *holdings_scroll;
    GtkButton *previous_holdings;
    GtkButton *next_holdings;
    GtkLabel *holdings_range;
    HoldingsPage holdings_page;
    GPtrArray *holdings; /* HoldingItem* */
    HoldingItem *selected_holding;
    GtkWidget *passages_card;
    GtkLabel *passages_header;
    GtkListBox *passages_list;
    GPtrArray *passage_targets; /* JumpTarget* */
    GtkWidget *cover_picture_placeholder_unused;
    GtkPicture *cover_picture;
    GtkLabel *detail_title;
    GtkLabel *detail_meta;
    GtkLabel *detail_id;
    GtkLabel *detail_accessibility_label;
    GtkCheckButton *verify_package_check;
    GtkDropDown *citation_format_dropdown;
    GtkButton *read_holding_button;
    GtkButton *open_external_button;
    GtkButton *export_verified_button;
    GtkButton *copy_citation_button;

    /* Reader */
    GtkButton *prev_chapter_button;
    GtkDropDown *unit_dropdown;
    GtkButton *next_chapter_button;
    char *toc_asset_id;
    JsonNode *toc_nav_node;
    GPtrArray *nav_choices; /* NemaloNavChoice* */
    GtkDropDown *mode_dropdown;
    GtkButton *play_pause_button;
    GtkLabel *rate_label;
    GtkDropDown *measure_dropdown;
    GtkEntry *bookmark_note_entry;
    GtkWidget *bookmark_button;
    GtkLabel *bookmark_reason;
    bool bookmark_supported;
    bool previous_draft;
    NemaloBookmarkSession *bookmark_session;
    char *library_id;
    guint folder_generation;
    GtkLabel *reader_notice_label;
    GtkButton *focus_button;
    GtkWidget *find_bar_card;
    GtkEntry *find_entry;
    GtkButton *prev_match_button;
    GtkButton *next_match_button;
    GtkLabel *find_status_label;
    GPtrArray *locate_matches; /* JumpTarget* */
    int locate_idx;
    GtkWidget *prose_scroll;
    GtkWidget *prose_column;
    GtkTextView *prose_view;
    const NemaloReaderChunk *rendered_chunk;
    int *token_char_starts;
    int *token_char_ends;
    size_t token_span_count;
    bool pending_scroll_to_active;
    GtkWidget *rsvp_stage;
    GtkWidget *rsvp_word_row;
    GtkSizeGroup *rsvp_wing_group;
    GtkLabel *rsvp_before_label;
    GtkLabel *rsvp_focus_label;
    GtkLabel *rsvp_after_label;
    GtkLabel *rsvp_hint_label;
    GtkLabel *reader_footer_label;
    GtkButton *next_chunk_button;
    bool suppress_unit_signal;
    bool suppress_mode_signal;
    bool suppress_measure_signal;
    int font_size_pt;
    int measure_index;
    int measure_px;
    bool focus_mode;

    /* Discover & Intake */
    GtkEntry *import_source_entry;
    GtkButton *apply_import_button;
    GtkLabel *import_preview_label;
    char *pending_import_plan;
    char *pending_import_source;
    GtkSwitch *network_switch;
    bool suppress_network_signal;
    GtkDropDown *discover_source_dropdown;
    GtkEntry *discover_query_entry;
    GtkListBox *discover_results_list;
    GPtrArray *discover_ids; /* char* */
    GtkEntry *evaluate_id_entry;
    GtkLabel *evaluation_summary_label;
    GtkListBox *editions_list;
    GPtrArray *edition_targets; /* char* */
    GtkListBox *offered_files_list;
    GPtrArray *offered_files; /* OfferedFileItem* */
    char *evaluated_source_id;
    int selected_offered_idx;
    GtkWidget *acquire_row;
    GtkEntry *acquire_output_entry;
    GtkButton *acquire_file_button;

    /* Lists & Notes */
    GtkEntry *reading_list_path_entry;
    GtkEntry *rl_title_entry;
    GtkDropDown *rl_provider_dropdown;
    GtkEntry *rl_url_entry;
    GtkListBox *reading_list_box;
    GPtrArray *reading_list_ids; /* char* */
    int selected_rl_idx;
    GtkButton *rl_preview_open_btn;
    GtkButton *rl_confirm_open_btn;
    GtkButton *rl_remove_btn;
    GtkLabel *rl_open_preview_label;
    char *pending_rl_open_id;

    GtkEntry *notes_store_path_entry;
    GtkEntry *notes_input_entry;
    GtkButton *notes_apply_import_btn;
    GtkLabel *notes_preview_label;
    GtkListBox *notes_batches_box;
    GPtrArray *notes_batch_ids; /* char* */
    int selected_notes_idx;
    GtkButton *notes_remove_btn;
    char *pending_notes_plan;
    char *pending_notes_input;

    /* Jobs & Health */
    GtkLabel *library_check_label;
    GtkListBox *journals_list;
    GtkButton *preview_compact_button;
    GtkButton *apply_compact_button;
    GtkLabel *compact_preview_label;
    char *pending_compact_plan;
    GtkEntry *evidence_token_entry;
    GtkLabel *evidence_output_label;
    GtkLabel *doctor_signatures_label;
    GtkListBox *capabilities_list;
    GtkListBox *jobs_list;

    /* Core state */
    NemaloRpcClient *rpc;
    NemaloThemeSpec theme_spec;
    char theme_mode[16];
    char *core_binary_path;
    char *library_path;
    bool network_allowed;

    NemaloReaderState reader_state;
    guint pacing_source_id;
    GSubprocess *speech_proc;
    GCancellable *speech_cancel;
    char *speech_engine_bin;
    bool speech_use_espeak;
} NemaloAppState;

static void holding_item_free(gpointer p) {
    HoldingItem *h = (HoldingItem *)p;
    if (!h) return;
    g_free(h->id);
    g_free(h->format);
    g_free(h->title);
    g_free(h->meta);
    g_free(h->reason);
    g_free(h);
}

static void jump_target_free(gpointer p) {
    JumpTarget *t = (JumpTarget *)p;
    if (!t) return;
    g_free(t->asset_id);
    g_free(t->cursor);
    g_free(t);
}

static void offered_file_free(gpointer p) {
    OfferedFileItem *f = (OfferedFileItem *)p;
    if (!f) return;
    g_free(f->name);
    g_free(f->summary);
    g_free(f);
}

static JsonArray *get_array_member_safe(JsonObject *obj, const char *name) {
    if (!obj || !json_object_has_member(obj, name)) {
        return NULL;
    }
    JsonNode *n = json_object_get_member(obj, name);
    if (!n || !JSON_NODE_HOLDS_ARRAY(n)) {
        return NULL;
    }
    return json_node_get_array(n);
}

static NemaloAppState *app_state_ref(NemaloAppState *st) {
    if (st) {
        g_atomic_ref_count_inc(&st->ref_count);
    }
    return st;
}

static void app_state_unref(NemaloAppState *st) {
    if (!st) return;
    if (!g_atomic_ref_count_dec(&st->ref_count)) {
        return;
    }
    nemalo_reader_state_clear(&st->reader_state);
    g_clear_pointer(&st->bookmark_session, nemalo_bookmark_discard);
    g_free(st->library_id);
    g_clear_pointer(&st->token_char_starts, g_free);
    g_clear_pointer(&st->token_char_ends, g_free);
    g_clear_pointer(&st->rpc, nemalo_rpc_client_free);
    g_clear_pointer(&st->core_binary_path, g_free);
    g_clear_pointer(&st->library_path, g_free);
    g_clear_pointer(&st->pending_import_plan, g_free);
    g_clear_pointer(&st->pending_import_source, g_free);
    g_clear_pointer(&st->pending_rl_open_id, g_free);
    g_clear_pointer(&st->pending_notes_plan, g_free);
    g_clear_pointer(&st->pending_notes_input, g_free);
    g_clear_pointer(&st->pending_compact_plan, g_free);
    g_clear_pointer(&st->reading_list_ids, g_ptr_array_unref);
    g_clear_pointer(&st->notes_batch_ids, g_ptr_array_unref);
    g_clear_pointer(&st->evaluated_source_id, g_free);
    g_clear_pointer(&st->speech_engine_bin, g_free);
    g_clear_pointer(&st->toc_asset_id, g_free);
    g_clear_pointer(&st->toc_nav_node, json_node_unref);
    g_clear_pointer(&st->nav_choices, g_ptr_array_unref);
    g_clear_pointer(&st->holdings, g_ptr_array_unref);
    g_clear_pointer(&st->bookmark_targets, g_ptr_array_unref);
    g_clear_pointer(&st->passage_targets, g_ptr_array_unref);
    g_clear_pointer(&st->locate_matches, g_ptr_array_unref);
    g_clear_pointer(&st->discover_ids, g_ptr_array_unref);
    g_clear_pointer(&st->edition_targets, g_ptr_array_unref);
    g_clear_pointer(&st->offered_files, g_ptr_array_unref);
    g_clear_object(&st->window_cancel);
    g_clear_object(&st->rsvp_wing_group);
    g_clear_object(&st->css_provider);
    g_free(st);
}

static const char *get_string_member_safe(JsonObject *obj, const char *name) {
    if (!obj || !json_object_has_member(obj, name)) {
        return NULL;
    }
    JsonNode *n = json_object_get_member(obj, name);
    if (!n || !JSON_NODE_HOLDS_VALUE(n) || json_node_get_value_type(n) != G_TYPE_STRING) {
        return NULL;
    }
    return json_node_get_string(n);
}

static gint64 get_int_member_safe(JsonObject *obj, const char *name, gint64 fallback) {
    if (!obj || !json_object_has_member(obj, name)) {
        return fallback;
    }
    JsonNode *n = json_object_get_member(obj, name);
    if (!n || !JSON_NODE_HOLDS_VALUE(n) || json_node_get_value_type(n) != G_TYPE_INT64) {
        return fallback;
    }
    return json_node_get_int(n);
}

static bool get_bool_member_safe(JsonObject *obj, const char *name) {
    if (!obj || !json_object_has_member(obj, name)) {
        return false;
    }
    JsonNode *n = json_object_get_member(obj, name);
    if (!n || !JSON_NODE_HOLDS_VALUE(n) || json_node_get_value_type(n) != G_TYPE_BOOLEAN) {
        return false;
    }
    return json_node_get_boolean(n);
}

static JsonObject *get_array_object_safe(JsonArray *arr, guint idx) {
    if (!arr || idx >= json_array_get_length(arr)) {
        return NULL;
    }
    JsonNode *n = json_array_get_element(arr, idx);
    if (!n || !JSON_NODE_HOLDS_OBJECT(n)) {
        return NULL;
    }
    return json_node_get_object(n);
}

static const char *get_array_string_safe(JsonArray *arr, guint idx) {
    if (!arr || idx >= json_array_get_length(arr)) {
        return NULL;
    }
    JsonNode *n = json_array_get_element(arr, idx);
    if (!n || !JSON_NODE_HOLDS_VALUE(n) || json_node_get_value_type(n) != G_TYPE_STRING) {
        return NULL;
    }
    return json_node_get_string(n);
}

static JsonObject *get_object_member_safe(JsonObject *obj, const char *name) {
    if (!obj || !json_object_has_member(obj, name)) {
        return NULL;
    }
    JsonNode *n = json_object_get_member(obj, name);
    if (!n || !JSON_NODE_HOLDS_OBJECT(n)) {
        return NULL;
    }
    return json_node_get_object(n);
}

static void parse_palette_field(char *dst, size_t dst_size, JsonObject *obj, const char *name) {
    const char *v = get_string_member_safe(obj, name);
    if (!v || v[0] == '\0') {
        return;
    }
    if (strcmp(name, "name") != 0) {
        uint8_t r = 0, g = 0, b = 0;
        if (!nemalo_theme_parse_hex(v, &r, &g, &b)) {
            return;
        }
    }
    g_strlcpy(dst, v, dst_size);
}

static void parse_palette_object(NemaloPalette *pal, JsonObject *obj) {
    if (!pal || !obj) return;
    parse_palette_field(pal->name, sizeof(pal->name), obj, "name");
    parse_palette_field(pal->surface, sizeof(pal->surface), obj, "surface");
    parse_palette_field(pal->surface_alt, sizeof(pal->surface_alt), obj, "surface_alt");
    parse_palette_field(pal->border, sizeof(pal->border), obj, "border");
    parse_palette_field(pal->border_focus, sizeof(pal->border_focus), obj, "border_focus");
    parse_palette_field(pal->ink, sizeof(pal->ink), obj, "ink");
    parse_palette_field(pal->muted, sizeof(pal->muted), obj, "muted");
    parse_palette_field(pal->accent, sizeof(pal->accent), obj, "accent");
    parse_palette_field(pal->success, sizeof(pal->success), obj, "success");
    parse_palette_field(pal->warning, sizeof(pal->warning), obj, "warning");
    parse_palette_field(pal->danger, sizeof(pal->danger), obj, "danger");
    parse_palette_field(pal->network, sizeof(pal->network), obj, "network");
    parse_palette_field(pal->reader_accent, sizeof(pal->reader_accent), obj, "reader_accent");
    parse_palette_field(pal->highlight_bg, sizeof(pal->highlight_bg), obj, "highlight_bg");
}

/* Strip control/directional characters, neutralize "[[" and leading "!-!"
 * speech commands, and truncate cleanly on a UTF-8 character boundary. */
static char *sanitize_speech_text(const char *raw) {
    if (!raw) return g_strdup("");
    GString *out = g_string_sized_new(256);
    bool pending_space = false;
    char last_ascii = '\0';
    const char *p = raw;

    while (*p != '\0') {
        gunichar ch = g_utf8_get_char_validated(p, -1);
        if (ch == (gunichar)-1 || ch == (gunichar)-2) {
            p++;
            continue;
        }
        const char *next = g_utf8_next_char(p);
        size_t clen = (size_t)(next - p);
        p = next;

        if (ch == 0 || (ch < 0x20 && ch != '\t' && ch != '\n' && ch != '\r') || ch == 0x7F ||
            (ch >= 0x80 && ch <= 0x9F) ||
            ch == 0x200E || ch == 0x200F || ch == 0x061C || ch == 0xFEFF ||
            (ch >= 0x202A && ch <= 0x202E) || (ch >= 0x2066 && ch <= 0x2069)) {
            continue;
        }
        if (ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == 0x2028 || ch == 0x2029) {
            if (out->len > 0) {
                pending_space = true;
            }
            continue;
        }
        if (!pending_space && ch == '[' && last_ascii == '[') {
            pending_space = true;
        }
        if (!pending_space && ch == '!' && out->len == 2 && memcmp(out->str, "!-", 2) == 0) {
            pending_space = true;
        }

        size_t add = clen + (pending_space ? 1 : 0);
        if (out->len + add > 4096) {
            break;
        }
        if (pending_space) {
            g_string_append_c(out, ' ');
            pending_space = false;
        }
        g_string_append_unichar(out, ch);
        last_ascii = (ch < 0x80) ? (char)ch : '\0';
    }
    return g_string_free(out, FALSE);
}

static void save_preferences(NemaloAppState *st) {
    NemaloDesktopPrefs prefs;
    nemalo_prefs_defaults(&prefs);
    g_strlcpy(prefs.theme_mode, st->theme_mode, sizeof(prefs.theme_mode));
    prefs.font_size_pt = st->font_size_pt;
    prefs.measure_index = st->measure_index;
    prefs.rate_wpm = st->reader_state.rate_wpm;
    prefs.last_library_path = st->library_path ? g_strdup(st->library_path) : NULL;
    nemalo_prefs_save(&prefs, NULL);
    nemalo_prefs_clear(&prefs);
}

static void show_banner(NemaloAppState *st, const char *msg) {
    adw_banner_set_title(st->banner, msg ? msg : "");
    adw_banner_set_revealed(st->banner, msg && msg[0] != '\0');
}

static const NemaloPalette *active_palette(NemaloAppState *st) {
    AdwStyleManager *mgr = adw_style_manager_get_default();
    bool os_dark = adw_style_manager_get_dark(mgr) ? true : false;
    return nemalo_theme_resolve(&st->theme_spec, st->theme_mode, os_dark);
}

static void render_reader(NemaloAppState *st);

static void apply_theme(NemaloAppState *st) {
    AdwStyleManager *mgr = adw_style_manager_get_default();
    if (strcmp(st->theme_mode, "light") == 0) {
        adw_style_manager_set_color_scheme(mgr, ADW_COLOR_SCHEME_FORCE_LIGHT);
    } else if (strcmp(st->theme_mode, "dark") == 0) {
        adw_style_manager_set_color_scheme(mgr, ADW_COLOR_SCHEME_FORCE_DARK);
    } else {
        adw_style_manager_set_color_scheme(mgr, ADW_COLOR_SCHEME_DEFAULT);
    }

    const NemaloPalette *pal = active_palette(st);
    char *css = nemalo_theme_build_css(pal);
    gtk_css_provider_load_from_string(st->css_provider, css);
    g_free(css);

    char *label = g_strdup_printf("Theme: %c%s", g_ascii_toupper(st->theme_mode[0]), st->theme_mode + 1);
    gtk_button_set_label(st->theme_button, label);
    g_free(label);

    if (st->network_badge) {
        gtk_label_set_text(st->network_badge, st->network_allowed ? "Network: Enabled (Explicit)" : "Network: Offline");
        gtk_widget_remove_css_class(GTK_WIDGET(st->network_badge), "nemalo-badge");
        gtk_widget_remove_css_class(GTK_WIDGET(st->network_badge), "nemalo-network-on");
        gtk_widget_add_css_class(GTK_WIDGET(st->network_badge), st->network_allowed ? "nemalo-network-on" : "nemalo-badge");
    }

    render_reader(st);
}

static void stop_playback(NemaloAppState *st) {
    if (st->pacing_source_id != 0) {
        g_source_remove(st->pacing_source_id);
        st->pacing_source_id = 0;
    }
    nemalo_reader_state_pause(&st->reader_state);
    if (st->speech_cancel) {
        g_cancellable_cancel(st->speech_cancel);
        g_clear_object(&st->speech_cancel);
    }
    bool had_spd = (st->speech_proc != NULL && !st->speech_use_espeak && st->speech_engine_bin != NULL);
    if (st->speech_proc) {
        g_subprocess_force_exit(st->speech_proc);
        g_clear_object(&st->speech_proc);
    }
    if (had_spd) {
        GError *stop_err = NULL;
        GSubprocess *stop_proc = g_subprocess_new(
            G_SUBPROCESS_FLAGS_STDOUT_SILENCE | G_SUBPROCESS_FLAGS_STDERR_SILENCE,
            &stop_err,
            st->speech_engine_bin, "-S", NULL
        );
        g_clear_error(&stop_err);
        g_clear_object(&stop_proc);
    }
}

static void detect_speech_engine(NemaloAppState *st) {
    g_clear_pointer(&st->speech_engine_bin, g_free);
    st->speech_use_espeak = false;

    char *spd = g_find_program_in_path("spd-say");
    if (spd) {
        st->speech_engine_bin = spd;
        st->speech_use_espeak = false;
        return;
    }
    char *espeak = g_find_program_in_path("espeak-ng");
    if (espeak) {
        st->speech_engine_bin = espeak;
        st->speech_use_espeak = true;
        return;
    }
    char *espeak_legacy = g_find_program_in_path("espeak");
    if (espeak_legacy) {
        st->speech_engine_bin = espeak_legacy;
        st->speech_use_espeak = true;
    }
}

static void refresh_bookmarks(NemaloAppState *st) {
    if (!st->rpc || !st->library_path || st->library_path[0] == '\0') {
        return;
    }
    gtk_list_box_remove_all(st->bookmarks_list);
    g_ptr_array_set_size(st->bookmark_targets, 0);
    st->selected_bookmark_idx = -1;
    gtk_widget_set_sensitive(GTK_WIDGET(st->resume_bookmark_button), FALSE);
    gtk_widget_set_sensitive(GTK_WIDGET(st->delete_bookmark_button), FALSE);
    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "bookmarks.list", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        g_clear_error(&err);
        gtk_button_set_label(st->enable_bookmarks_button, "Enable Bookmarks");
        gtk_widget_set_sensitive(GTK_WIDGET(st->enable_bookmarks_button), TRUE);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    if (st->library_id && (g_strcmp0(get_string_member_safe(obj, "library"), st->library_path) ||
        g_strcmp0(get_string_member_safe(obj, "library_id"), st->library_id))) {
        gtk_button_set_label(st->enable_bookmarks_button, "Reload Original Library");
        gtk_widget_set_sensitive(GTK_WIDGET(st->enable_bookmarks_button), FALSE);
        json_node_unref(res);
        return;
    }
    bool enabled = get_bool_member_safe(obj, "enabled");
    gtk_button_set_label(st->enable_bookmarks_button, enabled ? "Bookmarks Enabled" : "Enable Bookmarks");
    gtk_widget_set_sensitive(GTK_WIDGET(st->enable_bookmarks_button), !enabled);

    JsonArray *arr = get_array_member_safe(obj, "bookmarks");
    if (arr) {
        guint len = json_array_get_length(arr);
        for (guint i = 0; i < len; i++) {
            JsonObject *bm = get_array_object_safe(arr, i);
            if (!bm) continue;
            const char *aid = get_string_member_safe(bm, "asset_id");
            int unit = (int)get_int_member_safe(bm, "unit", 0);
            int offset = (int)get_int_member_safe(bm, "offset", 0);
            const char *cursor = get_string_member_safe(bm, "cursor");
            const char *note = get_string_member_safe(bm, "note");

            JumpTarget *t = g_new0(JumpTarget, 1);
            t->asset_id = g_strdup(aid ? aid : "");
            t->unit = unit;
            t->offset = offset;
            t->cursor = cursor ? g_strdup(cursor) : NULL;
            g_ptr_array_add(st->bookmark_targets, t);

            char *summary = (note && note[0] != '\0')
                ? g_strdup_printf("%s  |  unit %d, offset %d  |  %s", aid ? aid : "", unit + 1, offset, note)
                : g_strdup_printf("%s  |  unit %d, offset %d", aid ? aid : "", unit + 1, offset);
            GtkWidget *lbl = gtk_label_new(summary);
            gtk_label_set_xalign(GTK_LABEL(lbl), 0.0f);
            gtk_label_set_wrap(GTK_LABEL(lbl), TRUE);
            gtk_widget_set_margin_top(lbl, 6);
            gtk_widget_set_margin_bottom(lbl, 6);
            gtk_widget_set_margin_start(lbl, 8);
            gtk_widget_set_margin_end(lbl, 8);
            gtk_list_box_append(st->bookmarks_list, lbl);
            g_free(summary);
        }
    }
    json_node_unref(res);
}

static char *format_bytes(gint64 bytes) {
    if (bytes >= 1024 * 1024) {
        return g_strdup_printf("%.1f MiB", (double)bytes / (1024.0 * 1024.0));
    }
    if (bytes >= 1024) {
        return g_strdup_printf("%.0f KiB", (double)bytes / 1024.0);
    }
    return g_strdup_printf("%" G_GINT64_FORMAT " B", bytes);
}

static void reset_holdings_page(NemaloAppState *st, const char *label) {
    st->holdings_page = holdings_page(0, 0, 0);
    gtk_widget_set_sensitive(GTK_WIDGET(st->previous_holdings), FALSE);
    gtk_widget_set_sensitive(GTK_WIDGET(st->next_holdings), FALSE);
    gtk_label_set_text(st->holdings_range, label);
}

static void load_holdings_at(NemaloAppState *st, int offset) {
    if (!st->rpc || !st->library_path || st->library_path[0] == '\0') {
        return;
    }
    gtk_widget_set_visible(st->passages_card, FALSE);

    const char *formats[] = {"all", "epub", "pdf", "mp3", "m4b", "m4a"};
    guint fmt_idx = gtk_drop_down_get_selected(st->format_dropdown);
    const char *fmt = (fmt_idx < G_N_ELEMENTS(formats)) ? formats[fmt_idx] : "all";
    const char *query = gtk_editable_get_text(GTK_EDITABLE(st->library_query_entry));

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_string_member(params, "query", query ? query : "");
    json_object_set_string_member(params, "format", fmt);
    json_object_set_int_member(params, "limit", HOLDINGS_PAGE_SIZE);
    json_object_set_int_member(params, "offset", offset);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "library.holdings", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Unable to load library holdings");
        g_clear_error(&err);
        return;
    }

    gtk_list_box_unselect_all(st->holdings_list);
    gtk_list_box_remove_all(st->holdings_list);
    g_ptr_array_set_size(st->holdings, 0);
    st->selected_holding = NULL;

    JsonObject *page = json_node_get_object(res);
    JsonArray *arr = get_array_member_safe(page, "holdings");
    if (arr) {
        guint len = json_array_get_length(arr);
        for (guint i = 0; i < len; i++) {
            JsonObject *h = get_array_object_safe(arr, i);
            if (!h) continue;
            HoldingItem *item = g_new0(HoldingItem, 1);
            const char *hid = get_string_member_safe(h, "id");
            const char *hfmt = get_string_member_safe(h, "format");
            item->id = g_strdup(hid ? hid : "");
            item->format = g_strdup(hfmt ? hfmt : "");
            const char *status = get_string_member_safe(h, "status");
            const char *reason = get_string_member_safe(h, "reason");
            item->reason = reason ? g_strdup(reason) : NULL;
            gint64 bytes = get_int_member_safe(h, "bytes", 0);

            const char *title = NULL;
            char *declared_label = NULL;
            JsonArray *tarr = get_array_member_safe(h, "titles");
            if (tarr && json_array_get_length(tarr) > 0) {
                title = get_array_string_safe(tarr, 0);
            }
            if (!title || title[0] == '\0') {
                JsonArray *sarr = get_array_member_safe(h, "sources");
                if (sarr) {
                    guint slen = json_array_get_length(sarr);
                    for (guint si = 0; si < slen && !declared_label; si++) {
                        JsonNode *sn = json_array_get_element(sarr, si);
                        if (!sn || !JSON_NODE_HOLDS_OBJECT(sn)) continue;
                        JsonArray *dtarr = get_array_member_safe(json_node_get_object(sn), "declared_titles");
                        if (dtarr && json_array_get_length(dtarr) > 0) {
                            const char *dt = get_array_string_safe(dtarr, 0);
                            if (dt && dt[0] != '\0') {
                                declared_label = g_strdup_printf("%s (declared by source)", dt);
                            }
                        }
                    }
                }
            }
            if (title && title[0] != '\0') {
                item->title = g_strdup(title);
            } else if (declared_label) {
                item->title = declared_label;
            } else {
                item->title = g_strdup(item->id);
            }
            char *upper_fmt = g_ascii_strup(item->format, -1);
            char *sz = format_bytes(bytes);
            item->meta = g_strdup_printf("%s  |  %s  |  %s", upper_fmt, status ? status : "", sz);
            g_free(upper_fmt);
            g_free(sz);

            g_ptr_array_add(st->holdings, item);

            GtkWidget *row_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
            gtk_widget_set_margin_top(row_box, 6);
            gtk_widget_set_margin_bottom(row_box, 6);
            gtk_widget_set_margin_start(row_box, 8);
            gtk_widget_set_margin_end(row_box, 8);

            GtkWidget *t_lbl = gtk_label_new(item->title);
            gtk_label_set_xalign(GTK_LABEL(t_lbl), 0.0f);
            gtk_label_set_wrap(GTK_LABEL(t_lbl), TRUE);

            GtkWidget *m_lbl = gtk_label_new(item->meta);
            gtk_label_set_xalign(GTK_LABEL(m_lbl), 0.0f);
            gtk_widget_add_css_class(m_lbl, "nemalo-muted");

            gtk_box_append(GTK_BOX(row_box), t_lbl);
            gtk_box_append(GTK_BOX(row_box), m_lbl);
            gtk_list_box_append(st->holdings_list, row_box);
        }
    }
    guint count = st->holdings->len;
    gint64 total = get_int_member_safe(page, "total_holdings", count);
    st->holdings_page = holdings_page(offset, count, total);
    gtk_widget_set_sensitive(GTK_WIDGET(st->previous_holdings), st->holdings_page.previous >= 0);
    gtk_widget_set_sensitive(GTK_WIDGET(st->next_holdings), st->holdings_page.next >= 0);
    if (count == 0) {
        gtk_label_set_text(st->holdings_range, offset ? "Page empty. Go back or filter again." : "No holdings found");
    } else {
        char *range = g_strdup_printf("%d to %u of %" G_GINT64_FORMAT "%s",
                                      offset + 1, offset + count, total,
                                      st->holdings_page.refine ? ". Refine the filter to see more." : "");
        gtk_label_set_text(st->holdings_range, range);
        g_free(range);
    }
    GtkAdjustment *scroll = gtk_scrolled_window_get_vadjustment(st->holdings_scroll);
    gtk_adjustment_set_value(scroll, gtk_adjustment_get_lower(scroll));
    json_node_unref(res);
}

static void load_holdings(NemaloAppState *st) {
    load_holdings_at(st, 0);
}

static void on_holdings_page(GtkButton *button, gpointer user_data) {
    NemaloAppState *st = user_data;
    int offset = button == st->previous_holdings ? st->holdings_page.previous : st->holdings_page.next;
    if (offset >= 0) load_holdings_at(st, offset);
}

static void on_holdings_filter_changed(GObject *obj, GParamSpec *pspec, gpointer user_data) {
    (void)obj;
    (void)pspec;
    reset_holdings_page(user_data, "Apply filter to update");
}

static void refresh_library_overview(NemaloAppState *st) {
    if (!st->rpc || !st->library_path || st->library_path[0] == '\0') {
        return;
    }
    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "library.status", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        char *msg = g_strdup_printf("Unable to inspect library: %s", err ? err->message : "error");
        gtk_label_set_text(st->library_state_label, msg);
        g_free(msg);
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    const char *status = get_string_member_safe(obj, "status");
    const char *lib_id = get_string_member_safe(obj, "library_id");
    gint64 records = get_int_member_safe(obj, "journal_records", 0);

    if (st->journals_list) {
        gtk_list_box_remove_all(st->journals_list);
    }
    gint64 max_pct = 0;
    bool any_warn = false;
    JsonArray *journals = get_array_member_safe(obj, "journals");
    if (journals) {
        guint len = json_array_get_length(journals);
        for (guint i = 0; i < len; i++) {
            JsonObject *j = get_array_object_safe(journals, i);
            if (!j) continue;
            const char *name = get_string_member_safe(j, "name");
            gint64 bytes = get_int_member_safe(j, "bytes", 0);
            gint64 limit = get_int_member_safe(j, "limit_bytes", 0);
            gint64 pct = get_int_member_safe(j, "percent", 0);
            gint64 rem = get_int_member_safe(j, "estimated_remaining", 0);
            bool warn = get_bool_member_safe(j, "warning");
            if (pct > max_pct) max_pct = pct;
            if (warn) any_warn = true;
            if (st->journals_list) {
                char *jline = g_strdup_printf(
                    "%s: %" G_GINT64_FORMAT " / %" G_GINT64_FORMAT " bytes (%" G_GINT64_FORMAT "%%)%s%s",
                    name ? name : "",
                    bytes,
                    limit,
                    pct,
                    rem > 0 ? "  |  remaining headroom" : "",
                    warn ? "  |  WARNING >= 90%" : ""
                );
                GtkWidget *lbl = gtk_label_new(jline);
                gtk_label_set_xalign(GTK_LABEL(lbl), 0.0f);
                gtk_label_set_wrap(GTK_LABEL(lbl), TRUE);
                gtk_list_box_append(st->journals_list, lbl);
                g_free(jline);
            }
        }
    }

    char *jnote = (journals && json_array_get_length(journals) > 0)
        ? g_strdup_printf("  |  Journals: max %" G_GINT64_FORMAT "%%%s", max_pct, any_warn ? " (WARNING >= 90%)" : "")
        : g_strdup("");
    char *summary = g_strdup_printf(
        "Status: %s  |  Library ID: %s  |  Journal records: %" G_GINT64_FORMAT "%s",
        status ? status : "unknown", lib_id ? lib_id : "none", records, jnote
    );
    gtk_label_set_text(st->library_state_label, summary);
    g_free(summary);
    g_free(jnote);

    bool initialized = status && strcmp(status, "initialized") == 0;
    if (initialized && !st->library_id && lib_id && *lib_id &&
        g_strcmp0(get_string_member_safe(obj, "root"), st->library_path) == 0) {
        st->library_id = g_strdup(lib_id);
    }
    json_node_unref(res);

    if (initialized) {
        save_preferences(st);
        load_holdings(st);
        refresh_bookmarks(st);
    }
}

static void refresh_doctor(NemaloAppState *st) {
    if (!st->rpc) return;
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "doctor.report", NULL, NULL, &err);
    if (!res) {
        g_autofree gchar *msg = g_strdup_printf("Doctor report failed: %s", err ? err->message : "error");
        g_clear_error(&err);
        gtk_label_set_text(st->doctor_label, msg);
        if (st->capabilities_list) {
            gtk_list_box_remove_all(st->capabilities_list);
        }
        return;
    }
    JsonObject *obj = json_node_get_object(res);
    const char *plat = get_string_member_safe(obj, "platform");
    const char *go_ver = get_string_member_safe(obj, "go");
    const char *sec = get_string_member_safe(obj, "security_status");
    const char *rec = get_string_member_safe(obj, "scanner_recommendation");
    const char *setup = get_string_member_safe(obj, "scanner_setup");

    GString *caps = g_string_new("");
    if (st->capabilities_list) {
        gtk_list_box_remove_all(st->capabilities_list);
    }
    JsonArray *arr = get_array_member_safe(obj, "capabilities");
    if (arr) {
        guint len = json_array_get_length(arr);
        for (guint i = 0; i < len; i++) {
            JsonObject *c = get_array_object_safe(arr, i);
            if (!c) continue;
            gboolean avail = get_bool_member_safe(c, "available");
            gboolean is_rec = get_bool_member_safe(c, "recommended");
            const char *cname = get_string_member_safe(c, "name");
            const char *cuse = get_string_member_safe(c, "use");
            if (avail && cname) {
                if (caps->len > 0) g_string_append(caps, ", ");
                g_string_append(caps, cname);
            }
            if (st->capabilities_list) {
                char *cap_line = g_strdup_printf(
                    "[%s] %s%s - %s",
                    avail ? "Available" : "Unavailable",
                    cname ? cname : "",
                    is_rec ? " (recommended)" : "",
                    cuse ? cuse : ""
                );
                GtkWidget *cl = gtk_label_new(cap_line);
                gtk_label_set_xalign(GTK_LABEL(cl), 0.0f);
                gtk_label_set_wrap(GTK_LABEL(cl), TRUE);
                gtk_widget_set_margin_top(cl, 4);
                gtk_widget_set_margin_bottom(cl, 4);
                gtk_list_box_append(st->capabilities_list, cl);
                g_free(cap_line);
            }
        }
    }

    char *text = g_strdup_printf(
        "Platform: %s  |  Security: %s\nScanner guidance: %s\nAvailable capabilities: %s",
        plat ? plat : "", sec ? sec : "", rec ? rec : "", caps->str
    );
    gtk_label_set_text(st->doctor_label, text);
    g_free(text);

    if (st->doctor_signatures_label) {
        GString *sig_line = g_string_new("");
        g_string_append_printf(sig_line, "%s  |  Go %s\n", plat ? plat : "", go_ver ? go_ver : "");
        JsonNode *sig_node = json_object_has_member(obj, "signatures") ? json_object_get_member(obj, "signatures") : NULL;
        if (sig_node && JSON_NODE_HOLDS_OBJECT(sig_node)) {
            JsonObject *sig_obj = json_node_get_object(sig_node);
            const char *stool = get_string_member_safe(sig_obj, "tool");
            const char *sstat = get_string_member_safe(sig_obj, "status");
            const char *sver = get_string_member_safe(sig_obj, "version");
            const char *sadv = get_string_member_safe(sig_obj, "advice");
            g_string_append_printf(sig_line, "Signatures (%s): %s", stool ? stool : "scanner", sstat ? sstat : "unknown");
            if (sver && sver[0] != '\0') {
                g_string_append_printf(sig_line, "  |  version %s", sver);
            }
            if (json_object_has_member(sig_obj, "age_days")) {
                JsonNode *age_node = json_object_get_member(sig_obj, "age_days");
                if (age_node && JSON_NODE_HOLDS_VALUE(age_node) && json_node_get_value_type(age_node) == G_TYPE_INT64) {
                    g_string_append_printf(sig_line, "  |  age %" G_GINT64_FORMAT "d", json_node_get_int(age_node));
                }
            }
            if (sadv && sadv[0] != '\0') {
                g_string_append_printf(sig_line, "  |  %s", sadv);
            }
        } else if (setup && setup[0] != '\0') {
            g_string_append_printf(sig_line, "Scanner setup: %s", setup);
        } else {
            g_string_append_printf(sig_line, "Security status: %s", sec ? sec : "unknown");
        }
        gtk_label_set_text(st->doctor_signatures_label, sig_line->str);
        g_string_free(sig_line, TRUE);
    }

    g_string_free(caps, TRUE);
    json_node_unref(res);

    if (st->speech_engine_bin) {
        char *sp_name = g_path_get_basename(st->speech_engine_bin);
        char *sp = g_strdup_printf("Read Aloud: Offline (%s)", sp_name ? sp_name : "speech");
        gtk_label_set_text(st->speech_badge, sp);
        g_free(sp);
        g_free(sp_name);
    } else {
        gtk_label_set_text(st->speech_badge, "Read Aloud: Install speech-dispatcher (spd-say) or espeak-ng");
    }
}

static void sync_network_switch(NemaloAppState *st) {
    if (!st || !st->network_switch) return;
    st->suppress_network_signal = true;
    gtk_switch_set_active(st->network_switch, st->network_allowed ? TRUE : FALSE);
    gtk_switch_set_state(st->network_switch, st->network_allowed ? TRUE : FALSE);
    st->suppress_network_signal = false;
}

static const char *bookmark_disabled_reason(NemaloAppState *st) {
    if (!st->rpc) return "Bookmark saving needs a connected core.";
    if (!st->bookmark_supported) return "Update the core to save bookmarks securely.";
    if (st->previous_draft) return "Copy and clear the previous reader's note before saving here.";
    if (!st->bookmark_session) return "Enable bookmarks on Home and reopen the book to save.";
    return NULL;
}

static void update_bookmark_controls(NemaloAppState *st) {
    const char *reason = bookmark_disabled_reason(st);
    gtk_widget_set_sensitive(st->bookmark_button, !reason);
    gtk_label_set_text(st->bookmark_reason, reason ? reason : "");
    gtk_widget_set_visible(GTK_WIDGET(st->bookmark_reason), reason != NULL);
}

static void on_bookmark_draft_changed(GtkEditable *entry, gpointer user_data) {
    NemaloAppState *st = user_data;
    if (st->previous_draft && !*gtk_editable_get_text(entry)) {
        st->previous_draft = false;
        update_bookmark_controls(st);
    }
}

static void retire_bookmark(NemaloAppState *st) {
    g_clear_pointer(&st->bookmark_session, nemalo_bookmark_close);
    st->previous_draft = nemalo_bookmark_has_note(gtk_editable_get_text(GTK_EDITABLE(st->bookmark_note_entry)));
    update_bookmark_controls(st);
}

static void start_core(NemaloAppState *st, bool allow_network) {
    st->folder_generation++;
    stop_playback(st);
    g_clear_pointer(&st->bookmark_session, nemalo_bookmark_discard);
    st->previous_draft = nemalo_bookmark_has_note(gtk_editable_get_text(GTK_EDITABLE(st->bookmark_note_entry)));
    st->bookmark_supported = false;
    g_clear_pointer(&st->toc_asset_id, g_free);
    g_clear_pointer(&st->toc_nav_node, json_node_unref);
    g_clear_pointer(&st->rpc, nemalo_rpc_client_free);

    update_bookmark_controls(st);
    if (!st->core_binary_path) {
        st->core_binary_path = nemalo_locate_core_binary(NULL, NULL);
    }
    if (!st->core_binary_path) {
        st->network_allowed = false;
        sync_network_switch(st);
        apply_theme(st);
        gtk_label_set_text(st->core_status_label, "nemalo binary not found (set NEMALO_CORE_BIN or place on PATH)");
        show_banner(st, "Nemalo core binary not found. Place nemalo on PATH or set NEMALO_CORE_BIN.");
        return;
    }

    GError *err = NULL;
    st->rpc = nemalo_rpc_client_start(st->core_binary_path, st->library_path, allow_network, st->theme_mode, &err);
    if (!st->rpc) {
        st->network_allowed = false;
        sync_network_switch(st);
        apply_theme(st);
        gtk_label_set_text(st->core_status_label, "Core failed to start");
        show_banner(st, err ? err->message : "Unable to start Nemalo core");
        g_clear_error(&err);
        return;
    }

    JsonNode *hello = nemalo_rpc_client_call(st->rpc, "system.hello", NULL, NULL, &err);
    if (!hello) {
        g_clear_pointer(&st->rpc, nemalo_rpc_client_free);
        st->network_allowed = false;
        sync_network_switch(st);
        apply_theme(st);
        gtk_label_set_text(st->core_status_label, "Core handshake failed");
        show_banner(st, err ? err->message : "Nemalo core exited before responding to system.hello");
        g_clear_error(&err);
        return;
    }
    {
        JsonObject *hobj = json_node_get_object(hello);
        st->bookmark_supported = nemalo_bookmark_supported(hobj);
        update_bookmark_controls(st);
        const char *proto = get_string_member_safe(hobj, "protocol");
        JsonNode *rel_node = json_object_has_member(hobj, "release") ? json_object_get_member(hobj, "release") : NULL;
        JsonObject *rel = (rel_node && JSON_NODE_HOLDS_OBJECT(rel_node)) ? json_node_get_object(rel_node) : NULL;
        const char *ver = rel ? get_string_member_safe(rel, "version") : "unknown";
        char *status = g_strdup_printf("Core %s (%s)", ver ? ver : "", proto ? proto : "");
        gtk_label_set_text(st->core_status_label, status);
        g_free(status);

        if (!st->library_path || st->library_path[0] == '\0') {
            const char *cl = get_string_member_safe(hobj, "configured_library");
            if (cl && cl[0] != '\0') {
                st->library_path = g_strdup(cl);
                gtk_editable_set_text(GTK_EDITABLE(st->library_entry), cl);
            }
        }
        json_node_unref(hello);
    }
    st->network_allowed = allow_network;
    sync_network_switch(st);
    apply_theme(st);

    JsonNode *theme_res = nemalo_rpc_client_call(st->rpc, "theme.spec", NULL, NULL, &err);
    if (theme_res) {
        JsonObject *tobj = json_node_get_object(theme_res);
        const char *cm = get_string_member_safe(tobj, "configured_mode");
        if (strcmp(st->theme_mode, "system") == 0 && cm && cm[0] != '\0') {
            g_strlcpy(st->theme_mode, nemalo_theme_normalize_mode(cm), sizeof(st->theme_mode));
        }
        if (json_object_has_member(tobj, "spec")) {
            JsonNode *spec_node = json_object_get_member(tobj, "spec");
            if (spec_node && JSON_NODE_HOLDS_OBJECT(spec_node)) {
                JsonObject *spec_obj = json_node_get_object(spec_node);
                if (json_object_has_member(spec_obj, "light")) {
                    JsonNode *ln = json_object_get_member(spec_obj, "light");
                    if (ln && JSON_NODE_HOLDS_OBJECT(ln)) {
                        parse_palette_object(&st->theme_spec.light, json_node_get_object(ln));
                    }
                }
                if (json_object_has_member(spec_obj, "dark")) {
                    JsonNode *dn = json_object_get_member(spec_obj, "dark");
                    if (dn && JSON_NODE_HOLDS_OBJECT(dn)) {
                        parse_palette_object(&st->theme_spec.dark, json_node_get_object(dn));
                    }
                }
                st->theme_spec.loaded = true;
            }
        }
        json_node_unref(theme_res);
    } else {
        g_clear_error(&err);
    }

    apply_theme(st);
    refresh_doctor(st);
    if (st->library_path && st->library_path[0] != '\0') {
        refresh_library_overview(st);
    }
}

/* ---- Reader rendering & playback ---- */

static bool open_reader_chunk(
    NemaloAppState *st,
    const char *asset_id,
    int unit,
    int offset,
    const char *cursor,
    bool resume_playback_after,
    const char *representation_or_null
);

static void render_reader(NemaloAppState *st) {
    if (!st->prose_view) return;

    const NemaloPalette *pal = active_palette(st);
    gtk_button_set_label(st->play_pause_button, st->reader_state.is_playing ? "Pause" : "Play");

    char *rate_txt = g_strdup_printf("%d WPM", st->reader_state.rate_wpm);
    gtk_label_set_text(st->rate_label, rate_txt);
    g_free(rate_txt);

    if (st->reader_state.mode == NEMALO_MODE_READ_ALOUD) {
        gtk_label_set_text(
            st->reader_notice_label,
            st->reader_state.is_playing
                ? "Read Aloud (synthesized, offline)"
                : "Read Aloud paused (synthesized voice, offline)"
        );
    } else if (nemalo_reader_state_is_skimming(&st->reader_state)) {
        gtk_label_set_text(st->reader_notice_label, "Skimming pace (>350 WPM): comprehension drops at high speeds.");
    } else {
        gtk_label_set_text(st->reader_notice_label, "");
    }

    const NemaloReaderChunk *chunk = st->reader_state.chunk;
    if (!chunk) {
        gtk_widget_set_visible(st->prose_scroll, TRUE);
        gtk_widget_set_visible(st->rsvp_stage, FALSE);
        gtk_widget_set_sensitive(GTK_WIDGET(st->next_chunk_button), FALSE);
        gtk_widget_set_sensitive(GTK_WIDGET(st->prev_chapter_button), FALSE);
        gtk_widget_set_sensitive(GTK_WIDGET(st->next_chapter_button), FALSE);
        gtk_label_set_text(st->reader_footer_label, "Open a holding from Library to start reading.");
        return;
    }

    gtk_widget_set_sensitive(GTK_WIDGET(st->next_chunk_button), chunk->continuation && chunk->continuation[0] != '\0');
    const NemaloReaderToken *tok = nemalo_reader_state_current_token(&st->reader_state);
    size_t shown_tok = chunk->token_count > 0
        ? MIN(st->reader_state.token_index + 1, chunk->token_count)
        : 0;
    char *footer = g_strdup_printf(
        "%s  |  token %zu/%zu  |  unit %d, offset %d",
        chunk->unit_label ? chunk->unit_label : "Section",
        shown_tok,
        chunk->token_count,
        tok ? tok->unit + 1 : chunk->unit + 1,
        tok ? tok->offset : chunk->offset
    );
    gtk_label_set_text(st->reader_footer_label, footer);
    g_free(footer);

    if (st->reader_state.mode == NEMALO_MODE_RSVP) {
        gtk_widget_set_visible(st->prose_scroll, FALSE);
        gtk_widget_set_visible(st->rsvp_stage, TRUE);
        if (!tok) {
            gtk_label_set_text(st->rsvp_before_label, "");
            gtk_label_set_text(st->rsvp_focus_label, "End of chunk");
            gtk_label_set_text(st->rsvp_after_label, "");
            gtk_label_set_text(st->rsvp_hint_label, "Load next chunk or switch back to Pages.");
            if (st->rsvp_word_row) {
                gtk_accessible_update_property(GTK_ACCESSIBLE(st->rsvp_word_row), GTK_ACCESSIBLE_PROPERTY_LABEL, "Current RSVP word: End of chunk", -1);
            }
            return;
        }
        if (st->rsvp_word_row) {
            g_autofree gchar *rsvp_a11y = g_strdup_printf("Current RSVP word: %s", tok->text ? tok->text : "");
            gtk_accessible_update_property(GTK_ACCESSIBLE(st->rsvp_word_row), GTK_ACCESSIBLE_PROPERTY_LABEL, rsvp_a11y, -1);
        }
        if (tok->kind && strcmp(tok->kind, "word") == 0 && tok->focus && tok->focus[0] != '\0') {
            char *eb = g_markup_escape_text(tok->before ? tok->before : "", -1);
            char *ef = g_markup_escape_text(tok->focus, -1);
            char *ea = g_markup_escape_text(tok->after ? tok->after : "", -1);

            char *mb = g_strdup_printf("<span font_family='Georgia' size='36000' foreground='%s'>%s</span>", pal->ink, eb);
            char *mf = g_strdup_printf("<span font_family='Georgia' size='36000' foreground='%s' weight='bold'>%s</span>", pal->reader_accent, ef);
            char *ma = g_strdup_printf("<span font_family='Georgia' size='36000' foreground='%s'>%s</span>", pal->ink, ea);

            gtk_label_set_markup(st->rsvp_before_label, mb);
            gtk_label_set_markup(st->rsvp_focus_label, mf);
            gtk_label_set_markup(st->rsvp_after_label, ma);

            g_free(mb);
            g_free(mf);
            g_free(ma);
            g_free(eb);
            g_free(ef);
            g_free(ea);
        } else {
            char *et = g_markup_escape_text(tok->text ? tok->text : "", -1);
            char *mf = g_strdup_printf("<span font_family='Georgia' size='32000' foreground='%s' weight='bold'>%s</span>", pal->reader_accent, et);
            gtk_label_set_text(st->rsvp_before_label, "");
            gtk_label_set_markup(st->rsvp_focus_label, mf);
            gtk_label_set_text(st->rsvp_after_label, "");
            g_free(mf);
            g_free(et);
        }
        char *hint = st->reader_state.is_playing
            ? g_strdup_printf("%d WPM  |  Press Pause to hold position", st->reader_state.rate_wpm)
            : g_strdup("Paused  |  Press Play to resume with a gentle 4-word ramp-up");
        gtk_label_set_text(st->rsvp_hint_label, hint);
        g_free(hint);
        return;
    }

    gtk_widget_set_visible(st->prose_scroll, TRUE);
    gtk_widget_set_visible(st->rsvp_stage, FALSE);
    gtk_widget_set_size_request(st->prose_column, st->measure_px, -1);

    GtkTextBuffer *buf = gtk_text_view_get_buffer(st->prose_view);
    GtkTextTagTable *table = gtk_text_buffer_get_tag_table(buf);
    GtkTextTag *base_tag = gtk_text_tag_table_lookup(table, "base");
    if (!base_tag) base_tag = gtk_text_buffer_create_tag(buf, "base", NULL);
    g_object_set(base_tag, "foreground", pal->ink, "size-points", (double)st->font_size_pt, NULL);

    GtkTextTag *head_tag = gtk_text_tag_table_lookup(table, "heading");
    if (!head_tag) head_tag = gtk_text_buffer_create_tag(buf, "heading", NULL);
    g_object_set(head_tag, "foreground", pal->ink, "weight", PANGO_WEIGHT_SEMIBOLD, "size-points", (double)st->font_size_pt * 1.15, NULL);

    GtkTextTag *gap_tag = gtk_text_tag_table_lookup(table, "gap");
    if (!gap_tag) gap_tag = gtk_text_buffer_create_tag(buf, "gap", NULL);
    g_object_set(gap_tag, "foreground", pal->muted, "style", PANGO_STYLE_ITALIC, "size-points", (double)st->font_size_pt * 0.95, NULL);

    GtkTextTag *hi_tag = gtk_text_tag_table_lookup(table, "highlight");
    if (!hi_tag) hi_tag = gtk_text_buffer_create_tag(buf, "highlight", NULL);
    g_object_set(
        hi_tag,
        "foreground", pal->reader_accent,
        "background", pal->highlight_bg,
        "weight", PANGO_WEIGHT_SEMIBOLD,
        "size-points", (double)st->font_size_pt,
        NULL
    );

    if (st->rendered_chunk != chunk) {
        gtk_text_buffer_set_text(buf, "", 0);
        g_clear_pointer(&st->token_char_starts, g_free);
        g_clear_pointer(&st->token_char_ends, g_free);
        st->token_span_count = chunk->token_count;
        if (chunk->token_count > 0) {
            st->token_char_starts = g_new(int, chunk->token_count);
            st->token_char_ends = g_new(int, chunk->token_count);
            for (size_t i = 0; i < chunk->token_count; i++) {
                st->token_char_starts[i] = -1;
                st->token_char_ends[i] = -1;
            }
        }

        GtkTextIter iter;
        gtk_text_buffer_get_end_iter(buf, &iter);
        bool at_para_start = true;
        for (size_t i = 0; i < chunk->token_count; i++) {
            const NemaloReaderToken *t = &chunk->tokens[i];
            if (t->kind && strcmp(t->kind, "break") == 0) {
                if (!at_para_start) {
                    const char *nl = t->soft ? "\n" : "\n\n";
                    gtk_text_buffer_insert_with_tags(buf, &iter, nl, t->soft ? 1 : 2, base_tag, NULL);
                    at_para_start = true;
                }
                continue;
            }
            if (!at_para_start && !t->join) {
                gtk_text_buffer_insert_with_tags(buf, &iter, " ", 1, base_tag, NULL);
            }
            at_para_start = false;

            GtkTextTag *tag = base_tag;
            if (t->kind && strcmp(t->kind, "heading") == 0) {
                tag = head_tag;
            } else if (t->kind && strcmp(t->kind, "gap") == 0) {
                tag = gap_tag;
            }
            int s_off = gtk_text_iter_get_offset(&iter);
            const char *txt = t->text ? t->text : "";
            gtk_text_buffer_insert_with_tags(buf, &iter, txt, -1, tag, NULL);
            int e_off = gtk_text_iter_get_offset(&iter);
            st->token_char_starts[i] = s_off;
            st->token_char_ends[i] = e_off;
        }
        st->rendered_chunk = chunk;
    }

    GtkTextIter doc_start, doc_end;
    gtk_text_buffer_get_bounds(buf, &doc_start, &doc_end);
    gtk_text_buffer_remove_tag(buf, hi_tag, &doc_start, &doc_end);

    int active_char_offset = -1;
    if (st->reader_state.mode == NEMALO_MODE_GUIDED &&
        st->reader_state.token_index < st->token_span_count &&
        st->token_char_starts[st->reader_state.token_index] >= 0) {
        int s = st->token_char_starts[st->reader_state.token_index];
        int e = st->token_char_ends[st->reader_state.token_index];
        GtkTextIter si, ei;
        gtk_text_buffer_get_iter_at_offset(buf, &si, s);
        gtk_text_buffer_get_iter_at_offset(buf, &ei, e);
        gtk_text_buffer_apply_tag(buf, hi_tag, &si, &ei);
        active_char_offset = s;
    } else if (st->reader_state.mode == NEMALO_MODE_READ_ALOUD) {
        const NemaloReaderUtterance *active_utt = nemalo_reader_state_current_utterance(&st->reader_state);
        if (active_utt && active_utt->start_index >= 0 && active_utt->end_index > active_utt->start_index) {
            int first_s = -1;
            int last_e = -1;
            size_t end_lim = ((size_t)active_utt->end_index < st->token_span_count)
                ? (size_t)active_utt->end_index
                : st->token_span_count;
            for (size_t i = (size_t)active_utt->start_index; i < end_lim; i++) {
                if (st->token_char_starts[i] >= 0) {
                    if (first_s < 0) first_s = st->token_char_starts[i];
                    last_e = st->token_char_ends[i];
                }
            }
            if (first_s >= 0 && last_e >= first_s) {
                GtkTextIter si, ei;
                gtk_text_buffer_get_iter_at_offset(buf, &si, first_s);
                gtk_text_buffer_get_iter_at_offset(buf, &ei, last_e);
                gtk_text_buffer_apply_tag(buf, hi_tag, &si, &ei);
                active_char_offset = first_s;
            }
        }
    } else if (st->pending_scroll_to_active &&
               st->reader_state.token_index < st->token_span_count &&
               st->token_char_starts[st->reader_state.token_index] >= 0) {
        active_char_offset = st->token_char_starts[st->reader_state.token_index];
    }
    st->pending_scroll_to_active = false;

    if (active_char_offset >= 0) {
        GtkTextIter active_iter;
        gtk_text_buffer_get_iter_at_offset(buf, &active_iter, active_char_offset);
        GtkTextMark *mark = gtk_text_buffer_get_mark(buf, "nemalo-active");
        if (mark) {
            gtk_text_buffer_move_mark(buf, mark, &active_iter);
        } else {
            mark = gtk_text_buffer_create_mark(buf, "nemalo-active", &active_iter, FALSE);
        }
        gtk_text_view_scroll_to_mark(st->prose_view, mark, 0.20, TRUE, 0.0, 0.40);
    }
}

static gboolean on_pacing_tick(gpointer user_data) {
    NemaloAppState *st = (NemaloAppState *)user_data;
    st->pacing_source_id = 0;
    if (st->destroyed || !st->reader_state.is_playing) {
        return G_SOURCE_REMOVE;
    }
    if (nemalo_reader_state_advance_token(&st->reader_state)) {
        render_reader(st);
        guint ms = nemalo_reader_state_current_dwell_ms(&st->reader_state);
        st->pacing_source_id = g_timeout_add(ms, on_pacing_tick, st);
        return G_SOURCE_REMOVE;
    }

    if (st->reader_state.chunk && st->reader_state.chunk->continuation && st->reader_state.chunk->continuation[0] != '\0') {
        char *aid = g_strdup(st->reader_state.chunk->asset_id);
        char *cont = g_strdup(st->reader_state.chunk->continuation);
        int u = st->reader_state.chunk->unit;
        int end_off = st->reader_state.chunk->end_offset;
        bool ok = open_reader_chunk(st, aid, u, end_off, cont, true, NULL);
        g_free(aid);
        g_free(cont);
        if (ok && st->reader_state.is_playing) {
            guint ms = nemalo_reader_state_current_dwell_ms(&st->reader_state);
            st->pacing_source_id = g_timeout_add(ms, on_pacing_tick, st);
            return G_SOURCE_REMOVE;
        }
    }

    render_reader(st);
    return G_SOURCE_REMOVE;
}

static void start_next_read_aloud_utterance(NemaloAppState *st);

static void on_speech_finished(GObject *source, GAsyncResult *res, gpointer user_data) {
    NemaloAppState *st = (NemaloAppState *)user_data;
    GError *err = NULL;
    gboolean ok = g_subprocess_wait_check_finish(G_SUBPROCESS(source), res, &err);

    if (st->destroyed) {
        g_clear_error(&err);
        app_state_unref(st);
        return;
    }
    if (st->speech_proc != G_SUBPROCESS(source)) {
        /* Stale completion from a previously canceled utterance: ignore. */
        g_clear_error(&err);
        app_state_unref(st);
        return;
    }
    g_clear_object(&st->speech_proc);

    if (!ok || !st->reader_state.is_playing || st->reader_state.mode != NEMALO_MODE_READ_ALOUD) {
        if (!ok && !(err && g_error_matches(err, G_IO_ERROR, G_IO_ERROR_CANCELLED))) {
            show_banner(st, err ? err->message : "Offline speech engine exited with an error");
        }
        g_clear_error(&err);
        nemalo_reader_state_pause(&st->reader_state);
        render_reader(st);
        app_state_unref(st);
        return;
    }
    g_clear_error(&err);
    if (nemalo_reader_state_next_sentence(&st->reader_state)) {
        render_reader(st);
        start_next_read_aloud_utterance(st);
        app_state_unref(st);
        return;
    }
    if (st->reader_state.chunk && st->reader_state.chunk->continuation && st->reader_state.chunk->continuation[0] != '\0') {
        char *aid = g_strdup(st->reader_state.chunk->asset_id);
        char *cont = g_strdup(st->reader_state.chunk->continuation);
        int u = st->reader_state.chunk->unit;
        int end_off = st->reader_state.chunk->end_offset;
        bool loaded = open_reader_chunk(st, aid, u, end_off, cont, true, NULL);
        g_free(aid);
        g_free(cont);
        if (loaded && st->reader_state.is_playing) {
            start_next_read_aloud_utterance(st);
            app_state_unref(st);
            return;
        }
    }
    nemalo_reader_state_pause(&st->reader_state);
    render_reader(st);
    app_state_unref(st);
}

static void start_next_read_aloud_utterance(NemaloAppState *st) {
    const NemaloReaderUtterance *utt = nemalo_reader_state_current_utterance(&st->reader_state);
    if (!utt || !utt->text || utt->text[0] == '\0') {
        nemalo_reader_state_pause(&st->reader_state);
        render_reader(st);
        return;
    }
    if (!st->speech_engine_bin) {
        show_banner(st, "Offline Read Aloud requires spd-say (speech-dispatcher) or espeak-ng installed locally.");
        nemalo_reader_state_pause(&st->reader_state);
        render_reader(st);
        return;
    }

    char *clean_text = sanitize_speech_text(utt->text);
    if (!clean_text || clean_text[0] == '\0') {
        g_free(clean_text);
        if (nemalo_reader_state_next_sentence(&st->reader_state)) {
            render_reader(st);
            start_next_read_aloud_utterance(st);
        } else {
            nemalo_reader_state_pause(&st->reader_state);
            render_reader(st);
        }
        return;
    }

    GError *err = NULL;
    GSubprocess *proc = NULL;
    if (st->speech_use_espeak) {
        int clamped = CLAMP(st->reader_state.rate_wpm, 80, 450);
        char *wpm_arg = g_strdup_printf("%d", clamped);
        proc = g_subprocess_new(
            G_SUBPROCESS_FLAGS_STDIN_PIPE | G_SUBPROCESS_FLAGS_STDOUT_SILENCE | G_SUBPROCESS_FLAGS_STDERR_SILENCE,
            &err,
            st->speech_engine_bin, "--stdin", "-s", wpm_arg, NULL
        );
        g_free(wpm_arg);
    } else {
        int rel = CLAMP(((st->reader_state.rate_wpm - 200) * 100) / 200, -100, 100);
        char *rel_arg = g_strdup_printf("%d", rel);
        proc = g_subprocess_new(
            G_SUBPROCESS_FLAGS_STDIN_PIPE | G_SUBPROCESS_FLAGS_STDOUT_SILENCE | G_SUBPROCESS_FLAGS_STDERR_SILENCE,
            &err,
            st->speech_engine_bin, "-w", "-e", "-r", rel_arg, NULL
        );
        g_free(rel_arg);
    }

    if (!proc) {
        g_free(clean_text);
        show_banner(st, err ? err->message : "Unable to start offline speech engine");
        g_clear_error(&err);
        nemalo_reader_state_pause(&st->reader_state);
        render_reader(st);
        return;
    }

    GOutputStream *stdin_pipe = g_subprocess_get_stdin_pipe(proc);
    g_output_stream_write_all(stdin_pipe, clean_text, strlen(clean_text), NULL, NULL, NULL);
    g_output_stream_write_all(stdin_pipe, "\n", 1, NULL, NULL, NULL);
    g_output_stream_close(stdin_pipe, NULL, NULL);
    g_free(clean_text);

    g_clear_object(&st->speech_cancel);
    st->speech_cancel = g_cancellable_new();
    st->speech_proc = proc;
    g_subprocess_wait_check_async(proc, st->speech_cancel, on_speech_finished, app_state_ref(st));
}

static bool open_reader_chunk(
    NemaloAppState *st,
    const char *asset_id,
    int unit,
    int offset,
    const char *cursor,
    bool resume_playback_after,
    const char *representation_or_null
) {
    if (!st->rpc || !st->library_path || !asset_id || asset_id[0] == '\0') {
        return false;
    }
    if (!resume_playback_after) {
        stop_playback(st);
    }

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "catalog", st->library_path);
    json_object_set_string_member(params, "asset_id", asset_id);
    if (representation_or_null && representation_or_null[0] != '\0') {
        json_object_set_string_member(params, "representation", representation_or_null);
    }
    json_object_set_int_member(params, "unit", unit);
    json_object_set_int_member(params, "offset", offset);
    json_object_set_int_member(params, "rate", st->reader_state.rate_wpm);
    if (cursor && cursor[0] != '\0') {
        json_object_set_string_member(params, "cursor", cursor);
    }

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "reader.load", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        stop_playback(st);
        show_banner(st, err ? err->message : "Cannot open holding in reader");
        g_clear_error(&err);
        return false;
    }

    NemaloReaderChunk *chunk = nemalo_reader_chunk_from_json(json_node_get_object(res));
    json_node_unref(res);
    if (!chunk || g_strcmp0(chunk->asset_id, asset_id) != 0) {
        if (chunk) nemalo_reader_chunk_free(chunk);
        stop_playback(st);
        show_banner(st, "Received invalid reader chunk from core.");
        return false;
    }
    const char *prev_asset = (st->reader_state.chunk && st->reader_state.chunk->asset_id) ? st->reader_state.chunk->asset_id : "";
    const char *next_asset = chunk->asset_id ? chunk->asset_id : "";
    if (prev_asset[0] != '\0' && strcmp(prev_asset, next_asset) != 0) {
        if (st->locate_matches) {
            g_ptr_array_set_size(st->locate_matches, 0);
        }
        st->locate_idx = -1;
        if (st->find_status_label) {
            gtk_label_set_text(st->find_status_label, "");
        }
        if (st->prev_match_button) {
            gtk_widget_set_sensitive(GTK_WIDGET(st->prev_match_button), FALSE);
        }
        if (st->next_match_button) {
            gtk_widget_set_sensitive(GTK_WIDGET(st->next_match_button), FALSE);
        }
    }
    st->rendered_chunk = NULL;
    nemalo_reader_state_load(&st->reader_state, chunk);
    if (chunk->unit == unit && offset > 0) {
        nemalo_reader_state_jump_to_offset(&st->reader_state, unit, offset);
        st->pending_scroll_to_active = true;
    } else {
        st->pending_scroll_to_active = false;
    }

    if (chunk->representation && g_ascii_strncasecmp(chunk->representation, "epub-", 5) == 0) {
        if (!st->toc_asset_id || strcmp(st->toc_asset_id, chunk->asset_id ? chunk->asset_id : "") != 0) {
            g_clear_pointer(&st->toc_asset_id, g_free);
            g_clear_pointer(&st->toc_nav_node, json_node_unref);
            st->toc_asset_id = g_strdup(chunk->asset_id ? chunk->asset_id : "");

            JsonObject *nav_params = json_object_new();
            json_object_set_string_member(nav_params, "catalog", st->library_path);
            json_object_set_string_member(nav_params, "asset_id", st->toc_asset_id);
            GError *nav_err = NULL;
            JsonNode *nav_res = nemalo_rpc_client_call(st->rpc, "content.navigation", nav_params, NULL, &nav_err);
            json_object_unref(nav_params);
            if (nav_res) {
                st->toc_nav_node = nav_res;
            } else {
                g_clear_error(&nav_err);
            }
        }
    } else {
        g_clear_pointer(&st->toc_asset_id, g_free);
        g_clear_pointer(&st->toc_nav_node, json_node_unref);
    }

    JsonObject *nav_obj = (st->toc_nav_node && JSON_NODE_HOLDS_OBJECT(st->toc_nav_node))
        ? json_node_get_object(st->toc_nav_node)
        : NULL;
    g_clear_pointer(&st->nav_choices, g_ptr_array_unref);
    st->nav_choices = nemalo_nav_choices_build(chunk, nav_obj);
    int active_offset = (chunk->unit == unit && offset > 0) ? offset : chunk->offset;
    guint active_idx = nemalo_nav_choices_find_active(st->nav_choices, chunk->unit, active_offset);

    st->suppress_unit_signal = true;
    GtkStringList *unit_strings = gtk_string_list_new(NULL);
    for (guint i = 0; i < st->nav_choices->len; i++) {
        const NemaloNavChoice *c = (const NemaloNavChoice *)g_ptr_array_index(st->nav_choices, i);
        gtk_string_list_append(unit_strings, c->label ? c->label : "Section");
    }
    gtk_drop_down_set_model(st->unit_dropdown, G_LIST_MODEL(unit_strings));
    g_object_unref(unit_strings);
    if (st->nav_choices->len > 0) {
        gtk_drop_down_set_selected(st->unit_dropdown, active_idx);
    }
    gtk_widget_set_sensitive(GTK_WIDGET(st->prev_chapter_button), active_idx > 0);
    gtk_widget_set_sensitive(GTK_WIDGET(st->next_chapter_button), active_idx + 1 < st->nav_choices->len);
    st->suppress_unit_signal = false;

    if (!resume_playback_after) {
        if (st->nav_list) {
            st->suppress_nav_signal = true;
            GtkListBoxRow *reader_row = gtk_list_box_get_row_at_index(st->nav_list, 2);
            if (reader_row) {
                gtk_list_box_select_row(st->nav_list, reader_row);
            }
            st->suppress_nav_signal = false;
        }
        gtk_stack_set_visible_child_name(st->content_stack, "reader");
    } else {
        const char *vis = gtk_stack_get_visible_child_name(st->content_stack);
        if (!vis || strcmp(vis, "reader") != 0) {
            return false;
        }
        nemalo_reader_state_toggle_play(&st->reader_state);
    }
    render_reader(st);
    return true;
}

/* Only explicit opens may acquire a target. Navigation and playback keep
 * the original prior note and cannot silently renew an expired session. */
static void open_reader_book(NemaloAppState *st, const char *asset_id, int unit,
                             int offset, const char *cursor, const char *representation) {
    retire_bookmark(st);
    NemaloBookmarkSession *candidate = NULL;
    if (!nemalo_bookmark_open(st->rpc, st->library_path, st->library_id, asset_id,
                              st->bookmark_supported, &candidate)) {
        show_banner(st, "Cannot verify this library. Reload the original library on Home before opening the book.");
        return;
    }
    if (open_reader_chunk(st, asset_id, unit, offset, cursor, false, representation)) {
        st->bookmark_session = candidate;
    } else {
        nemalo_bookmark_close(candidate);
    }
    update_bookmark_controls(st);
}

/* ---- Callbacks ---- */

static void refresh_reading_list(NemaloAppState *st);
static void refresh_notes(NemaloAppState *st);

static void on_sidebar_row_selected(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    (void)box;
    if (!row) return;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (st->suppress_nav_signal) return;
    static const char *pages[] = {"home", "library", "reader", "discover", "lists", "health"};
    int idx = gtk_list_box_row_get_index(row);
    if (idx >= 0 && (size_t)idx < G_N_ELEMENTS(pages)) {
        if (idx != 2) {
            stop_playback(st);
        }
        gtk_stack_set_visible_child_name(st->content_stack, pages[idx]);
        if (strcmp(pages[idx], "lists") == 0) {
            refresh_reading_list(st);
            refresh_notes(st);
        }
    }
}

static void on_cycle_theme(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    const char *next = nemalo_theme_next_mode(st->theme_mode);
    g_strlcpy(st->theme_mode, next, sizeof(st->theme_mode));
    save_preferences(st);
    apply_theme(st);
}

static void on_system_dark_changed(GObject *obj, GParamSpec *pspec, gpointer user_data) {
    (void)obj;
    (void)pspec;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (st->destroyed) return;
    if (strcmp(st->theme_mode, "system") == 0) {
        apply_theme(st);
    }
}

static void reset_library_scoped_state(NemaloAppState *st) {
    stop_playback(st);
    retire_bookmark(st);
    g_clear_pointer(&st->library_id, g_free);
    st->rendered_chunk = NULL;
    nemalo_reader_state_clear(&st->reader_state);
    g_clear_pointer(&st->toc_asset_id, g_free);
    g_clear_pointer(&st->toc_nav_node, json_node_unref);
    g_clear_pointer(&st->nav_choices, g_ptr_array_unref);
    if (st->unit_dropdown) {
        st->suppress_unit_signal = true;
        GtkStringList *empty_units = gtk_string_list_new(NULL);
        gtk_drop_down_set_model(st->unit_dropdown, G_LIST_MODEL(empty_units));
        g_object_unref(empty_units);
        st->suppress_unit_signal = false;
    }
    if (st->prev_chapter_button) gtk_widget_set_sensitive(GTK_WIDGET(st->prev_chapter_button), FALSE);
    if (st->next_chapter_button) gtk_widget_set_sensitive(GTK_WIDGET(st->next_chapter_button), FALSE);
    if (st->prose_view) {
        gtk_text_buffer_set_text(gtk_text_view_get_buffer(st->prose_view), "", 0);
    }
    if (st->locate_matches) g_ptr_array_set_size(st->locate_matches, 0);
    st->locate_idx = -1;
    if (st->find_status_label) gtk_label_set_text(st->find_status_label, "");
    if (st->prev_match_button) gtk_widget_set_sensitive(GTK_WIDGET(st->prev_match_button), FALSE);
    if (st->next_match_button) gtk_widget_set_sensitive(GTK_WIDGET(st->next_match_button), FALSE);
    if (st->holdings_list) gtk_list_box_remove_all(st->holdings_list);
    if (st->holdings_range) reset_holdings_page(st, "");
    if (st->holdings) g_ptr_array_set_size(st->holdings, 0);
    st->selected_holding = NULL;
    if (st->detail_title) gtk_label_set_text(st->detail_title, "");
    if (st->detail_meta) gtk_label_set_text(st->detail_meta, "");
    if (st->detail_id) gtk_label_set_text(st->detail_id, "");
    if (st->detail_accessibility_label) {
        gtk_label_set_text(st->detail_accessibility_label, "");
        gtk_widget_set_visible(GTK_WIDGET(st->detail_accessibility_label), FALSE);
    }
    if (st->bookmarks_list) gtk_list_box_remove_all(st->bookmarks_list);
    if (st->bookmark_targets) g_ptr_array_set_size(st->bookmark_targets, 0);
    st->selected_bookmark_idx = -1;
    if (st->enable_bookmarks_button) {
        gtk_button_set_label(st->enable_bookmarks_button, "Enable Bookmarks");
        gtk_widget_set_sensitive(GTK_WIDGET(st->enable_bookmarks_button), TRUE);
    }
    if (st->resume_bookmark_button) gtk_widget_set_sensitive(GTK_WIDGET(st->resume_bookmark_button), FALSE);
    if (st->delete_bookmark_button) gtk_widget_set_sensitive(GTK_WIDGET(st->delete_bookmark_button), FALSE);
    if (st->passages_list) gtk_list_box_remove_all(st->passages_list);
    if (st->passage_targets) g_ptr_array_set_size(st->passage_targets, 0);
    if (st->passages_card) gtk_widget_set_visible(st->passages_card, FALSE);
    if (st->journals_list) gtk_list_box_remove_all(st->journals_list);
    if (st->jobs_list) gtk_list_box_remove_all(st->jobs_list);
    if (st->library_check_label) gtk_label_set_text(st->library_check_label, "");
    if (st->evidence_output_label) gtk_label_set_text(st->evidence_output_label, "");
    g_clear_pointer(&st->pending_compact_plan, g_free);
    if (st->apply_compact_button) gtk_widget_set_sensitive(GTK_WIDGET(st->apply_compact_button), FALSE);
    g_clear_pointer(&st->pending_import_plan, g_free);
    g_clear_pointer(&st->pending_import_source, g_free);
    if (st->apply_import_button) gtk_widget_set_sensitive(GTK_WIDGET(st->apply_import_button), FALSE);
    g_clear_pointer(&st->pending_rl_open_id, g_free);
    if (st->rl_confirm_open_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->rl_confirm_open_btn), FALSE);
    g_clear_pointer(&st->pending_notes_plan, g_free);
    g_clear_pointer(&st->pending_notes_input, g_free);
    if (st->notes_apply_import_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->notes_apply_import_btn), FALSE);
    render_reader(st);
}

static void commit_library(NemaloAppState *st, const char *path, bool allow_init) {
    st->folder_generation++;
    if (!st->rpc) return;
    if (!path || !g_path_is_absolute(path)) {
        show_banner(st, "Choose an absolute library directory first.");
        return;
    }
    g_autoptr(JsonObject) params = json_object_new();
    json_object_set_string_member(params, "library", path);
    g_autoptr(GError) error = NULL;
    g_autoptr(JsonNode) res = nemalo_rpc_client_call(st->rpc, "library.status", params, NULL, &error);
    if (!res) {
        show_banner(st, error ? error->message : "Unable to inspect library.");
        return;
    }
    JsonObject *obj = json_node_get_object(res);
    if (g_strcmp0(get_string_member_safe(obj, "root"), path)) {
        show_banner(st, "Choose the exact library folder before opening.");
        return;
    }
    const char *status = get_string_member_safe(obj, "status");
    if (allow_init && (!g_strcmp0(status, "not_initialized") || !g_strcmp0(status, "initialization_pending"))) {
        g_clear_pointer(&res, json_node_unref);
        res = nemalo_rpc_client_call(st->rpc, "library.init", params, NULL, &error);
        if (!res) {
            show_banner(st, error ? error->message : "Unable to initialize library.");
            return;
        }
        obj = json_node_get_object(res);
    }
    const char *id = get_string_member_safe(obj, "library_id");
    if (g_strcmp0(get_string_member_safe(obj, "root"), path) ||
        g_strcmp0(get_string_member_safe(obj, "status"), "initialized") || !id || !*id) {
        show_banner(st, "Library unchanged. Use Open / Initialize to initialize the selected folder.");
        return;
    }
    reset_library_scoped_state(st);
    g_free(st->library_path);
    st->library_path = g_strdup(path);
    st->library_id = g_strdup(id);
    save_preferences(st);
    show_banner(st, "Library ready.");
    refresh_library_overview(st);
}

static void on_folder_picked(GObject *source, GAsyncResult *res, gpointer user_data) {
    NemaloAppState *st = (NemaloAppState *)user_data;
    GError *err = NULL;
    GFile *folder = gtk_file_dialog_select_folder_finish(GTK_FILE_DIALOG(source), res, &err);
    if (folder) {
        if (!st->destroyed && GPOINTER_TO_UINT(g_object_get_data(source, "library-generation")) == st->folder_generation) {
            char *path = g_file_get_path(folder);
            if (path) {
                gtk_editable_set_text(GTK_EDITABLE(st->library_entry), path);
                commit_library(st, path, false);
                g_free(path);
            }
        }
        g_object_unref(folder);
    }
    g_clear_error(&err);
    app_state_unref(st);
}

static void on_browse_library(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    GtkFileDialog *dlg = gtk_file_dialog_new();
    st->folder_generation++;
    g_object_set_data(G_OBJECT(dlg), "library-generation", GUINT_TO_POINTER(st->folder_generation));
    gtk_file_dialog_set_title(dlg, "Choose Nemalo Library Folder");
    gtk_file_dialog_select_folder(dlg, GTK_WINDOW(st->window), st->window_cancel, on_folder_picked, app_state_ref(st));
    g_object_unref(dlg);
}

static void on_library_draft_changed(GtkEditable *entry, gpointer user_data) {
    (void)entry;
    NemaloAppState *st = user_data;
    st->folder_generation++;
}

static void on_open_or_init_library(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = user_data;
    commit_library(st, gtk_editable_get_text(GTK_EDITABLE(st->library_entry)), true);
}

static void on_enable_bookmarks(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path) return;
    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "bookmarks.enable", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Unable to enable bookmarks");
        g_clear_error(&err);
        return;
    }
    json_node_unref(res);
    refresh_bookmarks(st);
    show_banner(st, "Explicit bookmarks enabled for this library.");
}

static void on_bookmark_selected(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    (void)box;
    NemaloAppState *st = (NemaloAppState *)user_data;
    st->selected_bookmark_idx = row ? gtk_list_box_row_get_index(row) : -1;
    bool valid = (st->selected_bookmark_idx >= 0 && (guint)st->selected_bookmark_idx < st->bookmark_targets->len);
    gtk_widget_set_sensitive(GTK_WIDGET(st->resume_bookmark_button), valid);
    gtk_widget_set_sensitive(GTK_WIDGET(st->delete_bookmark_button), valid);
}

static const char *reader_nav_representation(const char *rep) {
    if (rep && g_ascii_strncasecmp(rep, "epub-", 5) == 0) {
        return "epub-text/2";
    }
    return (rep && rep[0] != '\0') ? rep : "epub-text/2";
}

static void resume_bookmark_by_asset(NemaloAppState *st, const char *asset_id) {
    if (!st->rpc || !st->library_path || !asset_id || asset_id[0] == '\0') return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_string_member(params, "asset_id", asset_id);
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "bookmarks.resume", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Cannot resume bookmark");
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    const char *status = get_string_member_safe(obj, "status");
    const char *detail = get_string_member_safe(obj, "detail");
    if (!status || g_ascii_strcasecmp(status, "restored") != 0) {
        show_banner(st, detail ? detail : "Bookmark could not be restored.");
        json_node_unref(res);
        return;
    }

    JsonNode *bm_node = json_object_has_member(obj, "bookmark") ? json_object_get_member(obj, "bookmark") : NULL;
    if (!bm_node || !JSON_NODE_HOLDS_OBJECT(bm_node)) {
        json_node_unref(res);
        show_banner(st, "Bookmark payload missing.");
        return;
    }
    JsonObject *bm = json_node_get_object(bm_node);
    const char *aid = get_string_member_safe(bm, "asset_id");
    const char *rep = get_string_member_safe(bm, "representation");
    const char *cur = get_string_member_safe(bm, "cursor");
    int unit = (int)get_int_member_safe(bm, "unit", 0);
    int offset = (int)get_int_member_safe(bm, "offset", 0);

    char *aid_dup = g_strdup(aid ? aid : asset_id);
    bool normalize_epub = rep && g_ascii_strncasecmp(rep, "epub-", 5) == 0 && g_ascii_strcasecmp(rep, "epub-text/2") != 0;
    char *rep_dup = normalize_epub ? g_strdup("epub-text/2") : (rep ? g_strdup(rep) : NULL);
    char *cur_dup = normalize_epub ? NULL : (cur ? g_strdup(cur) : NULL);
    json_node_unref(res);

    open_reader_book(st, aid_dup, unit, offset, cur_dup, rep_dup);
    g_free(aid_dup);
    g_free(rep_dup);
    g_free(cur_dup);
}

static void on_bookmark_activated(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    (void)box;
    if (!row) return;
    NemaloAppState *st = (NemaloAppState *)user_data;
    int idx = gtk_list_box_row_get_index(row);
    if (idx >= 0 && (guint)idx < st->bookmark_targets->len) {
        JumpTarget *t = (JumpTarget *)g_ptr_array_index(st->bookmark_targets, (guint)idx);
        resume_bookmark_by_asset(st, t->asset_id);
    }
}

static void on_resume_selected_bookmark(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (st->selected_bookmark_idx >= 0 && (guint)st->selected_bookmark_idx < st->bookmark_targets->len) {
        JumpTarget *t = (JumpTarget *)g_ptr_array_index(st->bookmark_targets, (guint)st->selected_bookmark_idx);
        resume_bookmark_by_asset(st, t->asset_id);
    }
}

static void on_delete_selected_bookmark(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path) return;
    if (st->selected_bookmark_idx < 0 || (guint)st->selected_bookmark_idx >= st->bookmark_targets->len) return;
    JumpTarget *t = (JumpTarget *)g_ptr_array_index(st->bookmark_targets, (guint)st->selected_bookmark_idx);

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_string_member(params, "asset_id", t->asset_id);
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "bookmarks.delete", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Unable to delete bookmark");
        g_clear_error(&err);
        return;
    }
    json_node_unref(res);
    refresh_bookmarks(st);
    show_banner(st, "Deleted explicit bookmark.");
}

static void on_filter_library(GtkButton *btn, gpointer user_data) {
    (void)btn;
    load_holdings((NemaloAppState *)user_data);
}

static void on_search_passages(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path) return;
    const char *q = gtk_editable_get_text(GTK_EDITABLE(st->library_query_entry));
    if (!q || q[0] == '\0') {
        show_banner(st, "Enter search words to search passages offline.");
        return;
    }

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_string_member(params, "query", q);
    json_object_set_int_member(params, "limit", 25);
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "content.search", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Passage search failed");
        g_clear_error(&err);
        return;
    }

    gtk_list_box_remove_all(st->passages_list);
    g_ptr_array_set_size(st->passage_targets, 0);

    JsonObject *obj = json_node_get_object(res);
    const char *status = get_string_member_safe(obj, "status");
    JsonArray *hits = get_array_member_safe(obj, "hits");
    guint count = hits ? json_array_get_length(hits) : 0;

    char *hdr = g_strdup_printf("Passage Matches (%u, %s)", count, status ? status : "");
    gtk_label_set_text(st->passages_header, hdr);
    g_free(hdr);

    for (guint i = 0; i < count; i++) {
        JsonObject *hit = get_array_object_safe(hits, i);
        if (!hit) continue;
        const char *aid = get_string_member_safe(hit, "asset_id");
        const char *title = get_string_member_safe(hit, "title");
        const char *fmt = get_string_member_safe(hit, "format");
        int unit = (int)get_int_member_safe(hit, "unit", 0);
        int start = (int)get_int_member_safe(hit, "start", 0);
        const char *excerpt = get_string_member_safe(hit, "excerpt");
        const char *cursor = get_string_member_safe(hit, "cursor");

        JumpTarget *t = g_new0(JumpTarget, 1);
        t->asset_id = g_strdup(aid ? aid : "");
        t->unit = unit;
        t->offset = start;
        t->cursor = cursor ? g_strdup(cursor) : NULL;
        g_ptr_array_add(st->passage_targets, t);

        GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
        gtk_widget_set_margin_top(box, 6);
        gtk_widget_set_margin_bottom(box, 6);
        char *h_line = g_strdup_printf("%s (%s, unit %d)", (title && title[0] != '\0') ? title : (aid ? aid : ""), fmt ? fmt : "", unit + 1);
        GtkWidget *hl = gtk_label_new(h_line);
        gtk_label_set_xalign(GTK_LABEL(hl), 0.0f);
        GtkWidget *el = gtk_label_new(excerpt ? excerpt : "");
        gtk_label_set_xalign(GTK_LABEL(el), 0.0f);
        gtk_label_set_wrap(GTK_LABEL(el), TRUE);
        gtk_widget_add_css_class(el, "nemalo-muted");
        gtk_box_append(GTK_BOX(box), hl);
        gtk_box_append(GTK_BOX(box), el);
        gtk_list_box_append(st->passages_list, box);
        g_free(h_line);
    }

    gtk_widget_set_visible(st->passages_card, TRUE);
    json_node_unref(res);
}

static void on_passage_activated(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    (void)box;
    if (!row) return;
    NemaloAppState *st = (NemaloAppState *)user_data;
    int idx = gtk_list_box_row_get_index(row);
    if (idx >= 0 && (guint)idx < st->passage_targets->len) {
        JumpTarget *t = (JumpTarget *)g_ptr_array_index(st->passage_targets, (guint)idx);
        open_reader_book(st, t->asset_id, t->unit, t->offset, t->cursor, NULL);
    }
}

static bool is_built_in_readable(const char *fmt) {
    return fmt && (g_ascii_strcasecmp(fmt, "epub") == 0 || g_ascii_strcasecmp(fmt, "pdf") == 0);
}

static void on_holding_selected(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    (void)box;
    NemaloAppState *st = (NemaloAppState *)user_data;
    gtk_picture_set_paintable(st->cover_picture, NULL);
    gtk_widget_set_visible(GTK_WIDGET(st->cover_picture), FALSE);

    if (!row) {
        st->selected_holding = NULL;
        gtk_label_set_text(st->detail_title, "");
        gtk_label_set_text(st->detail_meta, "");
        gtk_label_set_text(st->detail_id, "");
        gtk_label_set_text(st->detail_accessibility_label, "");
        gtk_widget_set_visible(GTK_WIDGET(st->detail_accessibility_label), FALSE);
        gtk_button_set_label(st->read_holding_button, "Open in Reader");
        gtk_widget_set_sensitive(GTK_WIDGET(st->read_holding_button), FALSE);
        gtk_widget_set_sensitive(GTK_WIDGET(st->open_external_button), FALSE);
        gtk_widget_set_sensitive(GTK_WIDGET(st->export_verified_button), FALSE);
        gtk_widget_set_sensitive(GTK_WIDGET(st->copy_citation_button), FALSE);
        return;
    }

    int idx = gtk_list_box_row_get_index(row);
    if (idx < 0 || (guint)idx >= st->holdings->len) return;
    HoldingItem *h = (HoldingItem *)g_ptr_array_index(st->holdings, (guint)idx);
    st->selected_holding = h;

    bool readable = is_built_in_readable(h->format);
    gtk_label_set_text(st->detail_title, h->title);
    GString *meta_str = g_string_new(h->meta);
    if (h->reason && h->reason[0] != '\0') {
        g_string_append_printf(meta_str, "\nReason: %s", h->reason);
    }
    if (!readable) {
        g_string_append(meta_str, "\nExternal/audio format: open verified copy externally or export a verified copy.");
    }
    gtk_label_set_text(st->detail_meta, meta_str->str);
    g_string_free(meta_str, TRUE);
    char *id_str = g_strdup_printf("Asset ID: %s", h->id);
    gtk_label_set_text(st->detail_id, id_str);
    g_free(id_str);
    gtk_label_set_text(st->detail_accessibility_label, "");
    gtk_widget_set_visible(GTK_WIDGET(st->detail_accessibility_label), FALSE);

    gtk_button_set_label(st->read_holding_button, readable ? "Open in Reader" : "Open in Reader (EPUB/PDF only)");
    gtk_widget_set_sensitive(GTK_WIDGET(st->read_holding_button), readable);
    gtk_widget_set_sensitive(GTK_WIDGET(st->open_external_button), TRUE);
    gtk_widget_set_sensitive(GTK_WIDGET(st->export_verified_button), TRUE);
    gtk_widget_set_sensitive(GTK_WIDGET(st->copy_citation_button), TRUE);

    if (st->rpc && st->library_path && h->format && g_ascii_strcasecmp(h->format, "epub") == 0) {
        JsonObject *params = json_object_new();
        json_object_set_string_member(params, "catalog", st->library_path);
        json_object_set_string_member(params, "asset_id", h->id);
        GError *err = NULL;
        JsonNode *cov = nemalo_rpc_client_call(st->rpc, "content.cover", params, NULL, &err);
        json_object_unref(params);
        if (cov) {
            JsonObject *cobj = json_node_get_object(cov);
            const char *b64 = get_string_member_safe(cobj, "data_base64");
            if (b64 && b64[0] != '\0') {
                gsize out_len = 0;
                guchar *raw = g_base64_decode(b64, &out_len);
                GBytes *bytes = g_bytes_new_take(raw, out_len);
                GdkTexture *tex = gdk_texture_new_from_bytes(bytes, &err);
                g_bytes_unref(bytes);
                if (tex) {
                    gtk_picture_set_paintable(st->cover_picture, GDK_PAINTABLE(tex));
                    gtk_widget_set_visible(GTK_WIDGET(st->cover_picture), TRUE);
                    g_object_unref(tex);
                }
                g_clear_error(&err);
            }
            json_node_unref(cov);
        } else {
            g_clear_error(&err);
        }
    }
}

static void on_read_selected_holding(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (st->selected_holding) {
        open_reader_book(st, st->selected_holding->id, 0, 0, NULL, NULL);
    }
}

static void on_open_external(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path || !st->selected_holding) return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_string_member(params, "asset_id", st->selected_holding->id);
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "library.open", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Unable to open verified copy");
        g_clear_error(&err);
        return;
    }
    const char *path = get_string_member_safe(json_node_get_object(res), "path");
    char *msg = g_strdup_printf("Opened verified read-only handoff copy: %s", path ? path : "");
    show_banner(st, msg);
    g_free(msg);
    json_node_unref(res);
}

typedef struct {
    NemaloAppState *st;
    char *asset_id;
} ExportDialogCtx;

static void export_dialog_ctx_free(ExportDialogCtx *ctx) {
    if (!ctx) return;
    if (ctx->st) app_state_unref(ctx->st);
    g_free(ctx->asset_id);
    g_free(ctx);
}

static void on_export_folder_picked(GObject *source, GAsyncResult *res, gpointer user_data) {
    ExportDialogCtx *ctx = (ExportDialogCtx *)user_data;
    NemaloAppState *st = ctx->st;
    GError *err = NULL;
    GFile *folder = gtk_file_dialog_select_folder_finish(GTK_FILE_DIALOG(source), res, &err);
    if (!folder) {
        g_clear_error(&err);
        export_dialog_ctx_free(ctx);
        return;
    }
    if (st->destroyed) {
        g_object_unref(folder);
        export_dialog_ctx_free(ctx);
        return;
    }
    char *dir_path = g_file_get_path(folder);
    g_object_unref(folder);
    if (!dir_path || !st->rpc || !st->library_path || !ctx->asset_id) {
        g_free(dir_path);
        export_dialog_ctx_free(ctx);
        return;
    }

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_string_member(params, "asset_id", ctx->asset_id);
    json_object_set_string_member(params, "directory", dir_path);
    g_free(dir_path);

    JsonNode *rpc_res = nemalo_rpc_client_call(st->rpc, "library.export", params, NULL, &err);
    json_object_unref(params);
    if (!rpc_res) {
        show_banner(st, err ? err->message : "Unable to export verified copy");
        g_clear_error(&err);
        export_dialog_ctx_free(ctx);
        return;
    }

    JsonObject *obj = json_node_get_object(rpc_res);
    const char *path = get_string_member_safe(obj, "path");
    const char *sha = get_string_member_safe(obj, "sha256");
    gint64 bytes = get_int_member_safe(obj, "bytes", 0);
    char *digest = (sha && sha[0] != '\0') ? g_strndup(sha, 12) : g_strdup("verified");
    char *msg = g_strdup_printf(
        "Exported verified copy (%" G_GINT64_FORMAT " bytes, sha256 %s...): %s",
        bytes, digest, path ? path : ""
    );
    show_banner(st, msg);
    g_free(msg);
    g_free(digest);
    json_node_unref(rpc_res);
    export_dialog_ctx_free(ctx);
}

static void on_export_verified(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path || !st->selected_holding) return;
    ExportDialogCtx *ctx = g_new0(ExportDialogCtx, 1);
    ctx->st = app_state_ref(st);
    ctx->asset_id = g_strdup(st->selected_holding->id);
    GtkFileDialog *dlg = gtk_file_dialog_new();
    gtk_file_dialog_set_title(dlg, "Choose Destination Folder for Verified Export");
    gtk_file_dialog_select_folder(dlg, GTK_WINDOW(st->window), st->window_cancel, on_export_folder_picked, ctx);
    g_object_unref(dlg);
}

static void copy_citation_for_asset(NemaloAppState *st, const char *aid) {
    if (!st->rpc || !st->library_path || !aid) return;
    if (st->detail_accessibility_label) {
        gtk_label_set_text(st->detail_accessibility_label, "");
        gtk_widget_set_visible(GTK_WIDGET(st->detail_accessibility_label), FALSE);
    }

    static const char *formats[] = {"csl", "bibtex", "ris", "summary"};
    guint fidx = st->citation_format_dropdown ? gtk_drop_down_get_selected(st->citation_format_dropdown) : 0;
    const char *fmt = fidx < G_N_ELEMENTS(formats) ? formats[fidx] : "csl";
    bool include_pkg = st->verify_package_check && gtk_check_button_get_active(st->verify_package_check);

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_string_member(params, "asset_id", aid);
    json_object_set_boolean_member(params, "include_package", include_pkg ? TRUE : FALSE);
    json_object_set_string_member(params, "format", fmt);
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "library.citation_export", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Unable to export citation");
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    const char *text = get_string_member_safe(obj, "text");
    if (text) {
        GdkClipboard *cb = gtk_widget_get_clipboard(GTK_WIDGET(st->window));
        gdk_clipboard_set_text(cb, text);
    }
    JsonObject *inner = get_object_member_safe(obj, "result");
    if (inner && st->detail_accessibility_label) {
        const char *pkg_status = get_string_member_safe(inner, "package_status");
        JsonObject *a11y = get_object_member_safe(inner, "accessibility");
        GString *note = g_string_new("");
        if (pkg_status && pkg_status[0] != '\0') {
            g_string_append_printf(note, "Package status: %s", pkg_status);
        }
        if (a11y) {
            JsonArray *modes = get_array_member_safe(a11y, "access_modes");
            if (modes && json_array_get_length(modes) > 0) {
                if (note->len > 0) g_string_append(note, "\n");
                g_string_append(note, "Accessibility modes: ");
                for (guint i = 0; i < json_array_get_length(modes); i++) {
                    if (i > 0) g_string_append(note, ", ");
                    const char *m = get_array_string_safe(modes, i);
                    if (m) g_string_append(note, m);
                }
            }
        }
        if (note->len > 0) {
            gtk_label_set_text(st->detail_accessibility_label, note->str);
            gtk_widget_set_visible(GTK_WIDGET(st->detail_accessibility_label), TRUE);
        }
        g_string_free(note, TRUE);
    }
    json_node_unref(res);
    char *msg = g_strdup_printf("Copied %s citation to clipboard.", fmt);
    show_banner(st, msg);
    g_free(msg);
}

static void on_copy_selected_citation(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    copy_citation_for_asset(st, st->selected_holding ? st->selected_holding->id : NULL);
}

static void on_copy_reader_citation(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    const char *aid = st->reader_state.chunk ? st->reader_state.chunk->asset_id : (st->selected_holding ? st->selected_holding->id : NULL);
    copy_citation_for_asset(st, aid);
}

static void on_save_bookmark(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = user_data;
    const char *reason = bookmark_disabled_reason(st);
    if (reason) {
        show_banner(st, reason);
        return;
    }

    /* The RPC calls block without pumping GTK events. No selection change,
     * new click or draft edit can interleave the save and note requests. */
    GtkEditable *entry = GTK_EDITABLE(st->bookmark_note_entry);
    g_autofree char *draft = g_strdup(gtk_editable_get_text(entry));
    NemaloBookmarkOutcome outcome = nemalo_bookmark_save(
        st->bookmark_session, st->rpc, st->library_path, st->library_id, &st->reader_state, draft);
    if (outcome != NEMALO_BOOKMARK_SAVED) {
        retire_bookmark(st);
        refresh_bookmarks(st);
        const char *message = "Bookmark unavailable. Reopen this book before saving.";
        if (outcome == NEMALO_BOOKMARK_UNKNOWN) {
            message = "Save unconfirmed. Reload the original library and verify its ID and bookmark before saving again.";
        } else if (outcome == NEMALO_BOOKMARK_LOCATION_ONLY) {
            message = "Location saved. Note unchanged. Reload the original library and verify its ID and note.";
        } else if (outcome == NEMALO_BOOKMARK_NOTE_UNKNOWN) {
            message = "Location saved. Note unconfirmed. Reload the original library and verify its ID and note.";
        }
        show_banner(st, message);
        return;
    }
    if (nemalo_bookmark_has_note(draft) && g_strcmp0(draft, gtk_editable_get_text(entry)) == 0) {
        gtk_editable_set_text(entry, "");
    }
    refresh_bookmarks(st);
    show_banner(st, nemalo_bookmark_has_note(draft) ? "Bookmark and note saved." : "Bookmark saved.");
}

static void on_prev_chapter(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->reader_state.chunk || !st->nav_choices) return;
    guint sel = gtk_drop_down_get_selected(st->unit_dropdown);
    if (sel > 0 && sel < st->nav_choices->len) {
        const NemaloNavChoice *target = (const NemaloNavChoice *)g_ptr_array_index(st->nav_choices, sel - 1);
        int unit_index = target->unit;
        int target_offset = target->offset;
        char *aid = g_strdup(st->reader_state.chunk->asset_id);
        const char *rep = reader_nav_representation(st->reader_state.chunk->representation);
        open_reader_chunk(st, aid, unit_index, target_offset, NULL, false, rep);
        g_free(aid);
    }
}

static void on_next_chapter(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->reader_state.chunk || !st->nav_choices) return;
    guint sel = gtk_drop_down_get_selected(st->unit_dropdown);
    if (sel != GTK_INVALID_LIST_POSITION && sel + 1 < st->nav_choices->len) {
        const NemaloNavChoice *target = (const NemaloNavChoice *)g_ptr_array_index(st->nav_choices, sel + 1);
        int unit_index = target->unit;
        int target_offset = target->offset;
        char *aid = g_strdup(st->reader_state.chunk->asset_id);
        const char *rep = reader_nav_representation(st->reader_state.chunk->representation);
        open_reader_chunk(st, aid, unit_index, target_offset, NULL, false, rep);
        g_free(aid);
    }
}

static void on_unit_changed(GObject *obj, GParamSpec *pspec, gpointer user_data) {
    (void)obj;
    (void)pspec;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (st->suppress_unit_signal || !st->reader_state.chunk || !st->nav_choices) return;
    guint sel = gtk_drop_down_get_selected(st->unit_dropdown);
    if (sel < st->nav_choices->len) {
        const NemaloNavChoice *target = (const NemaloNavChoice *)g_ptr_array_index(st->nav_choices, sel);
        int unit_index = target->unit;
        int target_offset = target->offset;
        char *aid = g_strdup(st->reader_state.chunk->asset_id);
        const char *rep = reader_nav_representation(st->reader_state.chunk->representation);
        open_reader_chunk(st, aid, unit_index, target_offset, NULL, false, rep);
        g_free(aid);
    }
}

static void on_toggle_find_bar(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    gboolean show = !gtk_widget_get_visible(st->find_bar_card);
    gtk_widget_set_visible(st->find_bar_card, show);
    if (show) {
        gtk_widget_grab_focus(GTK_WIDGET(st->find_entry));
    }
}

static void on_close_find_bar(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    gtk_widget_set_visible(st->find_bar_card, FALSE);
}

static void jump_to_locate_match(NemaloAppState *st, int index) {
    if (!st->reader_state.chunk || index < 0 || (guint)index >= st->locate_matches->len) return;
    JumpTarget *m = (JumpTarget *)g_ptr_array_index(st->locate_matches, (guint)index);
    char *status = g_strdup_printf("Match %d/%u (unit %d, offset %d)", index + 1, st->locate_matches->len, m->unit + 1, m->offset);
    gtk_label_set_text(st->find_status_label, status);
    g_free(status);
    char *aid = g_strdup(st->reader_state.chunk->asset_id);
    open_reader_chunk(st, aid, m->unit, m->offset, m->cursor, false, NULL);
    g_free(aid);
}

static void on_run_find_in_book(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path || !st->reader_state.chunk || !st->reader_state.chunk->asset_id || !st->reader_state.chunk->representation) return;
    const char *text = gtk_editable_get_text(GTK_EDITABLE(st->find_entry));
    if (!text || text[0] == '\0') return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "catalog", st->library_path);
    json_object_set_string_member(params, "asset_id", st->reader_state.chunk->asset_id);
    json_object_set_string_member(params, "representation", reader_nav_representation(st->reader_state.chunk->representation));
    json_object_set_string_member(params, "text", text);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "content.locate", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        g_ptr_array_set_size(st->locate_matches, 0);
        st->locate_idx = -1;
        gtk_widget_set_sensitive(GTK_WIDGET(st->prev_match_button), FALSE);
        gtk_widget_set_sensitive(GTK_WIDGET(st->next_match_button), FALSE);
        gtk_label_set_text(st->find_status_label, err ? err->message : "Locate failed");
        g_clear_error(&err);
        return;
    }

    g_ptr_array_set_size(st->locate_matches, 0);
    st->locate_idx = -1;
    JsonArray *matches = get_array_member_safe(json_node_get_object(res), "matches");
    if (matches) {
        guint len = json_array_get_length(matches);
        for (guint i = 0; i < len; i++) {
            JsonObject *m = get_array_object_safe(matches, i);
            if (!m) continue;
            JumpTarget *t = g_new0(JumpTarget, 1);
            t->asset_id = g_strdup(st->reader_state.chunk->asset_id);
            t->unit = (int)get_int_member_safe(m, "unit", 0);
            t->offset = (int)get_int_member_safe(m, "start", 0);
            const char *cur = get_string_member_safe(m, "cursor");
            t->cursor = cur ? g_strdup(cur) : NULL;
            g_ptr_array_add(st->locate_matches, t);
        }
    }
    json_node_unref(res);

    gtk_widget_set_sensitive(GTK_WIDGET(st->prev_match_button), st->locate_matches->len > 1);
    gtk_widget_set_sensitive(GTK_WIDGET(st->next_match_button), st->locate_matches->len > 1);
    if (st->locate_matches->len > 0) {
        st->locate_idx = 0;
        jump_to_locate_match(st, 0);
    } else {
        gtk_label_set_text(st->find_status_label, "No exact matches");
    }
}

static void on_prev_match(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (st->locate_matches->len == 0) return;
    st->locate_idx = (st->locate_idx - 1 + (int)st->locate_matches->len) % (int)st->locate_matches->len;
    jump_to_locate_match(st, st->locate_idx);
}

static void on_next_match(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (st->locate_matches->len == 0) return;
    st->locate_idx = (st->locate_idx + 1) % (int)st->locate_matches->len;
    jump_to_locate_match(st, st->locate_idx);
}

static void on_mode_changed(GObject *obj, GParamSpec *pspec, gpointer user_data) {
    (void)obj;
    (void)pspec;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (st->suppress_mode_signal) return;
    stop_playback(st);
    guint sel = gtk_drop_down_get_selected(st->mode_dropdown);
    NemaloReaderMode mode = (sel <= 3) ? (NemaloReaderMode)sel : NEMALO_MODE_PAGES;
    nemalo_reader_state_set_mode(&st->reader_state, mode);
    render_reader(st);
}

static void on_play_pause(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (st->reader_state.mode == NEMALO_MODE_PAGES) {
        show_banner(st, "Switch to Guided Highlight, Speed RSVP, or Read Aloud to start paced playback.");
        return;
    }
    if (st->reader_state.is_playing) {
        stop_playback(st);
        render_reader(st);
        return;
    }
    nemalo_reader_state_toggle_play(&st->reader_state);
    render_reader(st);
    if (!st->reader_state.is_playing) return;
    if (st->reader_state.mode == NEMALO_MODE_READ_ALOUD) {
        start_next_read_aloud_utterance(st);
    } else {
        guint ms = nemalo_reader_state_current_dwell_ms(&st->reader_state);
        st->pacing_source_id = g_timeout_add(ms, on_pacing_tick, st);
    }
}

static void on_prev_sentence(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    stop_playback(st);
    nemalo_reader_state_prev_sentence(&st->reader_state);
    render_reader(st);
}

static void on_next_sentence(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    stop_playback(st);
    nemalo_reader_state_next_sentence(&st->reader_state);
    render_reader(st);
}

static void on_rate_delta(GtkButton *btn, gpointer user_data) {
    NemaloAppState *st = (NemaloAppState *)user_data;
    int delta = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(btn), "delta"));
    nemalo_reader_state_adjust_rate(&st->reader_state, delta);
    save_preferences(st);
    render_reader(st);
}

static void on_font_delta(GtkButton *btn, gpointer user_data) {
    NemaloAppState *st = (NemaloAppState *)user_data;
    int delta = GPOINTER_TO_INT(g_object_get_data(G_OBJECT(btn), "delta"));
    st->font_size_pt = CLAMP(st->font_size_pt + delta, 14, 34);
    save_preferences(st);
    render_reader(st);
}

static void on_measure_changed(GObject *obj, GParamSpec *pspec, gpointer user_data) {
    (void)pspec;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (st->suppress_measure_signal) return;
    static const int widths[] = {560, 680, 820};
    guint sel = gtk_drop_down_get_selected(GTK_DROP_DOWN(obj));
    st->measure_index = (sel < G_N_ELEMENTS(widths)) ? (int)sel : 1;
    st->measure_px = widths[st->measure_index];
    save_preferences(st);
    render_reader(st);
}

static void on_toggle_focus(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    st->focus_mode = !st->focus_mode;
    adw_navigation_split_view_set_collapsed(st->split_view, st->focus_mode);
    adw_navigation_split_view_set_show_content(st->split_view, TRUE);
    gtk_button_set_label(st->focus_button, st->focus_mode ? "Exit Focus" : "Focus");
}

static void on_next_chunk(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->reader_state.chunk || !st->reader_state.chunk->continuation) return;
    char *aid = g_strdup(st->reader_state.chunk->asset_id);
    char *cont = g_strdup(st->reader_state.chunk->continuation);
    int u = st->reader_state.chunk->unit;
    int end_off = st->reader_state.chunk->end_offset;
    open_reader_chunk(st, aid, u, end_off, cont, false, NULL);
    g_free(aid);
    g_free(cont);
}

/* ---- Discover, Evaluate & Acquire callbacks ---- */

static void on_import_file_picked(GObject *source, GAsyncResult *res, gpointer user_data) {
    NemaloAppState *st = (NemaloAppState *)user_data;
    GError *err = NULL;
    GFile *f = gtk_file_dialog_open_finish(GTK_FILE_DIALOG(source), res, &err);
    if (f) {
        if (!st->destroyed) {
            char *path = g_file_get_path(f);
            if (path) {
                gtk_editable_set_text(GTK_EDITABLE(st->import_source_entry), path);
                g_clear_pointer(&st->pending_import_plan, g_free);
                g_clear_pointer(&st->pending_import_source, g_free);
                gtk_widget_set_sensitive(GTK_WIDGET(st->apply_import_button), FALSE);
                g_free(path);
            }
        }
        g_object_unref(f);
    }
    g_clear_error(&err);
    app_state_unref(st);
}

static void on_pick_import_file(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    GtkFileDialog *dlg = gtk_file_dialog_new();
    gtk_file_dialog_set_title(dlg, "Select Local Book or Audiobook");
    gtk_file_dialog_open(dlg, GTK_WINDOW(st->window), st->window_cancel, on_import_file_picked, app_state_ref(st));
    g_object_unref(dlg);
}

static void on_preview_import(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path || st->library_path[0] == '\0') {
        show_banner(st, "Open an initialized library on Home first.");
        return;
    }
    const char *src = gtk_editable_get_text(GTK_EDITABLE(st->import_source_entry));
    if (!src || src[0] == '\0') return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_string_member(params, "source", src);
    json_object_set_boolean_member(params, "apply", FALSE);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "library.import", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        char *msg = g_strdup_printf("Preview failed: %s", err ? err->message : "error");
        gtk_label_set_text(st->import_preview_label, msg);
        g_free(msg);
        g_clear_error(&err);
        gtk_widget_set_sensitive(GTK_WIDGET(st->apply_import_button), FALSE);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    const char *status = get_string_member_safe(obj, "status");
    const char *fmt = get_string_member_safe(obj, "format");
    const char *av = get_string_member_safe(obj, "antivirus");
    const char *plan = get_string_member_safe(obj, "plan");
    const char *outcome = get_string_member_safe(obj, "write_outcome");
    bool already = get_bool_member_safe(obj, "already_held");

    g_free(st->pending_import_plan);
    g_free(st->pending_import_source);
    st->pending_import_plan = (plan && !already) ? g_strdup(plan) : NULL;
    st->pending_import_source = g_strdup(src);
    gtk_widget_set_sensitive(GTK_WIDGET(st->apply_import_button), st->pending_import_plan != NULL);

    char *summary = g_strdup_printf(
        "Status: %s  |  Format: %s  |  Antivirus: %s  |  Outcome: %s\nPlan digest: %s\n%s",
        status ? status : "unknown",
        fmt ? fmt : "unknown",
        av ? av : "not_run",
        (outcome && outcome[0]) ? outcome : "preview",
        plan ? plan : "none",
        already ? "Already held in this library." : "Review plan and click Apply Plan to import (original file is preserved)."
    );
    gtk_label_set_text(st->import_preview_label, summary);
    g_free(summary);
    json_node_unref(res);
}

static void on_apply_import(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path || !st->pending_import_source || !st->pending_import_plan) return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_string_member(params, "source", st->pending_import_source);
    json_object_set_boolean_member(params, "apply", TRUE);
    json_object_set_string_member(params, "plan", st->pending_import_plan);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "library.import", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Import apply failed");
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    const char *aid = get_string_member_safe(obj, "asset_id");
    const char *status = get_string_member_safe(obj, "status");
    const char *outcome = get_string_member_safe(obj, "write_outcome");
    char *msg = g_strdup_printf(
        "Imported asset %s (%s, outcome: %s). Original source preserved.",
        aid ? aid : "unknown",
        status ? status : "ok",
        (outcome && outcome[0]) ? outcome : "recorded"
    );
    gtk_label_set_text(st->import_preview_label, msg);
    g_free(msg);
    json_node_unref(res);

    g_clear_pointer(&st->pending_import_plan, g_free);
    gtk_widget_set_sensitive(GTK_WIDGET(st->apply_import_button), FALSE);
    show_banner(st, "Import applied cleanly.");
    refresh_library_overview(st);
}

static void on_import_source_changed(GtkEditable *editable, gpointer user_data) {
    (void)editable;
    NemaloAppState *st = (NemaloAppState *)user_data;
    g_clear_pointer(&st->pending_import_plan, g_free);
    g_clear_pointer(&st->pending_import_source, g_free);
    if (st->apply_import_button) {
        gtk_widget_set_sensitive(GTK_WIDGET(st->apply_import_button), FALSE);
    }
}

static void on_reading_list_path_changed(GtkEditable *editable, gpointer user_data) {
    (void)editable;
    NemaloAppState *st = (NemaloAppState *)user_data;
    g_clear_pointer(&st->pending_rl_open_id, g_free);
    st->selected_rl_idx = -1;
    if (st->reading_list_ids) {
        g_ptr_array_set_size(st->reading_list_ids, 0);
    }
    if (st->reading_list_box) {
        gtk_list_box_remove_all(st->reading_list_box);
    }
    if (st->rl_preview_open_btn) {
        gtk_widget_set_sensitive(GTK_WIDGET(st->rl_preview_open_btn), FALSE);
    }
    if (st->rl_confirm_open_btn) {
        gtk_widget_set_sensitive(GTK_WIDGET(st->rl_confirm_open_btn), FALSE);
    }
    if (st->rl_remove_btn) {
        gtk_widget_set_sensitive(GTK_WIDGET(st->rl_remove_btn), FALSE);
    }
}

static void on_notes_input_changed(GtkEditable *editable, gpointer user_data) {
    (void)editable;
    NemaloAppState *st = (NemaloAppState *)user_data;
    g_clear_pointer(&st->pending_notes_plan, g_free);
    g_clear_pointer(&st->pending_notes_input, g_free);
    if (st->notes_apply_import_btn) {
        gtk_widget_set_sensitive(GTK_WIDGET(st->notes_apply_import_btn), FALSE);
    }
}

static void on_notes_store_path_changed(GtkEditable *editable, gpointer user_data) {
    on_notes_input_changed(editable, user_data);
    NemaloAppState *st = (NemaloAppState *)user_data;
    st->selected_notes_idx = -1;
    if (st->notes_batch_ids) {
        g_ptr_array_set_size(st->notes_batch_ids, 0);
    }
    if (st->notes_batches_box) {
        gtk_list_box_remove_all(st->notes_batches_box);
    }
    if (st->notes_remove_btn) {
        gtk_widget_set_sensitive(GTK_WIDGET(st->notes_remove_btn), FALSE);
    }
}

static gboolean on_network_switch_set(GtkSwitch *sw, gboolean state, gpointer user_data) {
    (void)sw;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (st->suppress_network_signal) return FALSE;
    start_core(st, state ? true : false);
    return TRUE;
}

static void on_discover_search(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc) return;
    const char *q = gtk_editable_get_text(GTK_EDITABLE(st->discover_query_entry));
    if (!q || q[0] == '\0') return;

    /* Same order as the discovery menu labels. */
    const char *sources[] = {"openlibrary", "archive", "openalex", "librivox", "europepmc", "gutenberg"};
    guint sel = gtk_drop_down_get_selected(st->discover_source_dropdown);
    const char *src = (sel < G_N_ELEMENTS(sources)) ? sources[sel] : "openlibrary";

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "source", src);
    json_object_set_string_member(params, "query", q);
    json_object_set_int_member(params, "limit", 20);

    int rpc_code = 0;
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "discovery.search", params, &rpc_code, &err);
    json_object_unref(params);
    if (!res) {
        if (rpc_code == -32003) {
            show_banner(st, "Network is disabled. Turn on Allow Network above to query online catalogs.");
        } else {
            show_banner(st, err ? err->message : "Discovery search failed");
        }
        g_clear_error(&err);
        return;
    }

    gtk_list_box_remove_all(st->discover_results_list);
    g_ptr_array_set_size(st->discover_ids, 0);

    JsonObject *obj = json_node_get_object(res);
    JsonArray *arr = get_array_member_safe(obj, "results");
    if (arr) {
        guint len = json_array_get_length(arr);
        for (guint i = 0; i < len; i++) {
            JsonObject *rec = get_array_object_safe(arr, i);
            if (!rec) continue;
            const char *title = get_string_member_safe(rec, "title");
            const char *id = get_string_member_safe(rec, "id");
            const char *acc = get_string_member_safe(rec, "access_type");
            g_ptr_array_add(st->discover_ids, g_strdup(id ? id : ""));

            GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 2);
            gtk_widget_set_margin_top(box, 6);
            gtk_widget_set_margin_bottom(box, 6);
            GtkWidget *tl = gtk_label_new(title ? title : "");
            gtk_label_set_xalign(GTK_LABEL(tl), 0.0f);
            gtk_label_set_wrap(GTK_LABEL(tl), TRUE);
            char *sub = g_strdup_printf("%s  |  %s", id ? id : "", acc ? acc : "");
            GtkWidget *sl = gtk_label_new(sub);
            gtk_label_set_xalign(GTK_LABEL(sl), 0.0f);
            gtk_widget_add_css_class(sl, "nemalo-muted");
            gtk_box_append(GTK_BOX(box), tl);
            gtk_box_append(GTK_BOX(box), sl);
            gtk_list_box_append(st->discover_results_list, box);
            g_free(sub);
        }
    }
    json_node_unref(res);
}

static void on_discover_result_selected(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    (void)box;
    if (!row) return;
    NemaloAppState *st = (NemaloAppState *)user_data;
    int idx = gtk_list_box_row_get_index(row);
    if (idx >= 0 && (guint)idx < st->discover_ids->len) {
        const char *id = (const char *)g_ptr_array_index(st->discover_ids, (guint)idx);
        gtk_editable_set_text(GTK_EDITABLE(st->evaluate_id_entry), id);
    }
}

static bool is_openlibrary_work_id(const char *id) {
    if (!id) return false;
    size_t n = strlen(id);
    return n > 15 && g_ascii_strncasecmp(id, "openlibrary:OL", 14) == 0 && (id[n - 1] == 'W' || id[n - 1] == 'w');
}

static void evaluate_source_id(NemaloAppState *st, const char *id) {
    if (!st->rpc || !id || id[0] == '\0') return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "id", id);
    if (g_ascii_strncasecmp(id, "gutenberg:", 10) == 0 && st->network_allowed) {
        json_object_set_boolean_member(params, "files", TRUE);
    }
    if (is_openlibrary_work_id(id)) {
        json_object_set_boolean_member(params, "editions", TRUE);
    }

    int rpc_code = 0;
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "discovery.evaluate", params, &rpc_code, &err);
    json_object_unref(params);
    if (!res) {
        if (rpc_code == -32003) {
            show_banner(st, "Network is disabled. Turn on Allow Network above to evaluate remote items.");
        } else {
            char *msg = g_strdup_printf("Evaluation failed: %s", err ? err->message : "error");
            gtk_label_set_text(st->evaluation_summary_label, msg);
            g_free(msg);
        }
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    g_free(st->evaluated_source_id);
    const char *eid = get_string_member_safe(obj, "id");
    st->evaluated_source_id = g_strdup(eid ? eid : id);
    const char *src = get_string_member_safe(obj, "source");
    const char *acc = get_string_member_safe(obj, "access_status");
    const char *lp = get_string_member_safe(obj, "landing_page");
    gint64 ed_count = get_int_member_safe(obj, "edition_count", 0);

    const char *title = st->evaluated_source_id;
    JsonArray *titles = get_array_member_safe(obj, "titles");
    if (titles && json_array_get_length(titles) > 0) {
        const char *t0 = get_array_string_safe(titles, 0);
        if (t0 && t0[0] != '\0') title = t0;
    }

    char *summary = (ed_count > 0)
        ? g_strdup_printf(
            "%s (%s)  |  Access: %s\nLanding page: %s\nEditions: %" G_GINT64_FORMAT " declared (click an edition below to inspect)",
            title, src ? src : "", acc ? acc : "unknown", lp ? lp : "none", ed_count)
        : g_strdup_printf(
            "%s (%s)  |  Access: %s\nLanding page: %s",
            title, src ? src : "", acc ? acc : "unknown", lp ? lp : "none");
    gtk_label_set_text(st->evaluation_summary_label, summary);
    g_free(summary);

    gtk_list_box_remove_all(st->editions_list);
    g_ptr_array_set_size(st->edition_targets, 0);
    JsonArray *editions = get_array_member_safe(obj, "editions");
    if (editions) {
        guint elen = json_array_get_length(editions);
        for (guint i = 0; i < elen; i++) {
            JsonObject *ed = get_array_object_safe(editions, i);
            if (!ed) continue;
            const char *ed_id = get_string_member_safe(ed, "id");
            const char *ed_title = get_string_member_safe(ed, "title");
            const char *ed_arch = get_string_member_safe(ed, "archive_id");
            const char *target = (ed_arch && ed_arch[0] != '\0') ? ed_arch : (ed_id ? ed_id : "");
            g_ptr_array_add(st->edition_targets, g_strdup(target));

            char *line = g_strdup_printf("%s  |  %s", (ed_title && ed_title[0] != '\0') ? ed_title : target, target);
            GtkWidget *el = gtk_label_new(line);
            gtk_label_set_xalign(GTK_LABEL(el), 0.0f);
            gtk_label_set_wrap(GTK_LABEL(el), TRUE);
            gtk_widget_set_margin_top(el, 4);
            gtk_widget_set_margin_bottom(el, 4);
            gtk_list_box_append(st->editions_list, el);
            g_free(line);
        }
    }
    gtk_widget_set_visible(GTK_WIDGET(st->editions_list), st->edition_targets->len > 0);

    gtk_list_box_remove_all(st->offered_files_list);
    g_ptr_array_set_size(st->offered_files, 0);
    st->selected_offered_idx = -1;
    gtk_widget_set_sensitive(GTK_WIDGET(st->acquire_file_button), FALSE);

    bool any_acquirable = false;
    JsonArray *files = get_array_member_safe(obj, "files");
    if (files) {
        guint len = json_array_get_length(files);
        for (guint i = 0; i < len; i++) {
            JsonObject *f = get_array_object_safe(files, i);
            if (!f) continue;
            const char *fname = get_string_member_safe(f, "name");
            const char *ffmt = get_string_member_safe(f, "source_format");
            const char *facc = get_string_member_safe(f, "access_status");
            const char *furl = get_string_member_safe(f, "download_url");
            bool can = (furl && furl[0] != '\0');
            if (can) any_acquirable = true;

            OfferedFileItem *item = g_new0(OfferedFileItem, 1);
            item->name = g_strdup(fname ? fname : "");
            item->can_acquire = can;
            item->summary = g_strdup_printf(
                "%s  |  %s  |  %s  |  %s",
                item->name, ffmt ? ffmt : "unknown", facc ? facc : "unknown", can ? "acquirable" : "metadata only"
            );
            g_ptr_array_add(st->offered_files, item);

            GtkWidget *lbl = gtk_label_new(item->summary);
            gtk_label_set_xalign(GTK_LABEL(lbl), 0.0f);
            gtk_label_set_wrap(GTK_LABEL(lbl), TRUE);
            gtk_widget_set_margin_top(lbl, 4);
            gtk_widget_set_margin_bottom(lbl, 4);
            gtk_list_box_append(st->offered_files_list, lbl);
        }
    }
    gtk_widget_set_visible(GTK_WIDGET(st->offered_files_list), st->offered_files->len > 0);
    gtk_widget_set_visible(st->acquire_row, any_acquirable);
    json_node_unref(res);
}

static void on_evaluate_source(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    const char *id = gtk_editable_get_text(GTK_EDITABLE(st->evaluate_id_entry));
    evaluate_source_id(st, id);
}

static void on_edition_activated(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    (void)box;
    if (!row) return;
    NemaloAppState *st = (NemaloAppState *)user_data;
    int idx = gtk_list_box_row_get_index(row);
    if (idx >= 0 && (guint)idx < st->edition_targets->len) {
        char *target = g_strdup((const char *)g_ptr_array_index(st->edition_targets, (guint)idx));
        gtk_editable_set_text(GTK_EDITABLE(st->evaluate_id_entry), target);
        evaluate_source_id(st, target);
        g_free(target);
    }
}

static void on_offered_file_selected(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    (void)box;
    NemaloAppState *st = (NemaloAppState *)user_data;
    st->selected_offered_idx = row ? gtk_list_box_row_get_index(row) : -1;
    bool can = false;
    if (st->selected_offered_idx >= 0 && (guint)st->selected_offered_idx < st->offered_files->len) {
        OfferedFileItem *f = (OfferedFileItem *)g_ptr_array_index(st->offered_files, (guint)st->selected_offered_idx);
        can = f->can_acquire;
    }
    gtk_widget_set_sensitive(GTK_WIDGET(st->acquire_file_button), can);
}

static void on_acquire_folder_picked(GObject *source, GAsyncResult *res, gpointer user_data) {
    NemaloAppState *st = (NemaloAppState *)user_data;
    GError *err = NULL;
    GFile *folder = gtk_file_dialog_select_folder_finish(GTK_FILE_DIALOG(source), res, &err);
    if (folder) {
        if (!st->destroyed) {
            char *path = g_file_get_path(folder);
            if (path) {
                gtk_editable_set_text(GTK_EDITABLE(st->acquire_output_entry), path);
                g_free(path);
            }
        }
        g_object_unref(folder);
    }
    g_clear_error(&err);
    app_state_unref(st);
}

static void on_pick_acquire_folder(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    GtkFileDialog *dlg = gtk_file_dialog_new();
    gtk_file_dialog_set_title(dlg, "Choose Intake Destination Folder");
    gtk_file_dialog_select_folder(dlg, GTK_WINDOW(st->window), st->window_cancel, on_acquire_folder_picked, app_state_ref(st));
    g_object_unref(dlg);
}

static void on_acquire_selected_file(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->evaluated_source_id) return;
    if (st->selected_offered_idx < 0 || (guint)st->selected_offered_idx >= st->offered_files->len) return;
    OfferedFileItem *f = (OfferedFileItem *)g_ptr_array_index(st->offered_files, (guint)st->selected_offered_idx);
    if (!f->can_acquire) return;

    const char *out_dir = gtk_editable_get_text(GTK_EDITABLE(st->acquire_output_entry));
    if (!out_dir || out_dir[0] == '\0') {
        show_banner(st, "Choose an explicit destination intake folder first.");
        return;
    }

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "source_id", st->evaluated_source_id);
    json_object_set_string_member(params, "source_file", f->name);
    json_object_set_string_member(params, "output", out_dir);

    int rpc_code = 0;
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "acquisition.start", params, &rpc_code, &err);
    json_object_unref(params);
    if (!res) {
        if (rpc_code == -32003) {
            show_banner(st, "Network is disabled. Turn on Allow Network to acquire selected files.");
        } else {
            show_banner(st, err ? err->message : "Acquisition failed");
        }
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    const char *pkt = get_string_member_safe(obj, "output");
    const char *status = get_string_member_safe(obj, "status");
    const char *av = get_string_member_safe(obj, "antivirus");
    gtk_editable_set_text(GTK_EDITABLE(st->import_source_entry), (pkt && pkt[0] != '\0') ? pkt : out_dir);
    g_clear_pointer(&st->pending_import_plan, g_free);
    gtk_widget_set_sensitive(GTK_WIDGET(st->apply_import_button), FALSE);

    char *msg = g_strdup_printf(
        "Acquired into intake packet (%s, antivirus: %s). Click Preview Plan above to import.",
        status ? status : "ok", av ? av : "unknown"
    );
    show_banner(st, msg);
    g_free(msg);
    json_node_unref(res);
}

/* ---- Reading List, Notes, Compaction & Evidence callbacks ---- */

static void refresh_reading_list(NemaloAppState *st) {
    if (!st || !st->rpc || !st->reading_list_path_entry || !st->reading_list_box) return;
    const char *rl_path = gtk_editable_get_text(GTK_EDITABLE(st->reading_list_path_entry));
    if (!rl_path || rl_path[0] == '\0') return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "path", rl_path);
    if (st->library_path && st->library_path[0] != '\0') {
        json_object_set_string_member(params, "library", st->library_path);
    }
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "reading_list.status", params, NULL, &err);
    json_object_unref(params);

    gtk_list_box_remove_all(st->reading_list_box);
    if (st->reading_list_ids) g_ptr_array_set_size(st->reading_list_ids, 0);
    st->selected_rl_idx = -1;
    g_clear_pointer(&st->pending_rl_open_id, g_free);
    if (st->rl_preview_open_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->rl_preview_open_btn), FALSE);
    if (st->rl_confirm_open_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->rl_confirm_open_btn), FALSE);
    if (st->rl_remove_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->rl_remove_btn), FALSE);

    if (!res) {
        if (st->rl_open_preview_label) {
            char *msg = g_strdup_printf("Reading list status failed: %s", err ? err->message : "error");
            gtk_label_set_text(st->rl_open_preview_label, msg);
            g_free(msg);
        }
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    JsonArray *entries = get_array_member_safe(obj, "entries");
    if (entries) {
        guint len = json_array_get_length(entries);
        for (guint i = 0; i < len; i++) {
            JsonObject *item = get_array_object_safe(entries, i);
            if (!item) continue;
            JsonObject *entry = get_object_member_safe(item, "entry");
            const char *id = get_string_member_safe(entry, "id");
            const char *title = get_string_member_safe(entry, "title");
            const char *kind = get_string_member_safe(entry, "kind");
            const char *provider = get_string_member_safe(entry, "provider");
            const char *action = get_string_member_safe(item, "action_state");
            const char *avail = get_string_member_safe(item, "availability");

            g_ptr_array_add(st->reading_list_ids, g_strdup(id ? id : ""));
            char *row_text = g_strdup_printf(
                "%s  [%s%s%s]\nAction: %s  |  Availability: %s",
                (title && title[0]) ? title : "(untitled)",
                kind ? kind : "item",
                (provider && provider[0]) ? " / " : "",
                (provider && provider[0]) ? provider : "",
                action ? action : "unknown",
                avail ? avail : "unknown"
            );
            GtkWidget *lbl = gtk_label_new(row_text);
            gtk_label_set_xalign(GTK_LABEL(lbl), 0.0f);
            gtk_label_set_wrap(GTK_LABEL(lbl), TRUE);
            gtk_widget_set_margin_top(lbl, 6);
            gtk_widget_set_margin_bottom(lbl, 6);
            gtk_list_box_append(st->reading_list_box, lbl);
            g_free(row_text);
        }
    }
    if (st->rl_open_preview_label) {
        gtk_label_set_text(
            st->rl_open_preview_label,
            (st->reading_list_ids && st->reading_list_ids->len > 0)
                ? "Select an item to preview opening or remove it."
                : "Reading list is empty."
        );
    }
    json_node_unref(res);
}

static void on_reading_list_row_selected(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    (void)box;
    NemaloAppState *st = (NemaloAppState *)user_data;
    st->selected_rl_idx = row ? gtk_list_box_row_get_index(row) : -1;
    bool valid = st->selected_rl_idx >= 0 && st->reading_list_ids &&
                 (guint)st->selected_rl_idx < st->reading_list_ids->len;
    g_clear_pointer(&st->pending_rl_open_id, g_free);
    if (st->rl_confirm_open_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->rl_confirm_open_btn), FALSE);
    if (st->rl_preview_open_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->rl_preview_open_btn), valid);
    if (st->rl_remove_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->rl_remove_btn), valid);
}

static void on_reading_list_refresh(GtkButton *btn, gpointer user_data) {
    (void)btn;
    refresh_reading_list((NemaloAppState *)user_data);
}

static void on_reading_list_add(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->reading_list_path_entry) return;
    const char *rl_path = gtk_editable_get_text(GTK_EDITABLE(st->reading_list_path_entry));
    const char *title = st->rl_title_entry ? gtk_editable_get_text(GTK_EDITABLE(st->rl_title_entry)) : "";
    const char *url = st->rl_url_entry ? gtk_editable_get_text(GTK_EDITABLE(st->rl_url_entry)) : "";
    if (!rl_path || rl_path[0] == '\0' || !title || title[0] == '\0' || !url || url[0] == '\0') {
        show_banner(st, "Provide list path, title, and explicit URL (or use Add Selected Holding).");
        return;
    }

    static const char *providers[] = {"libby", "palace", "library_catalog"};
    guint pidx = st->rl_provider_dropdown ? gtk_drop_down_get_selected(st->rl_provider_dropdown) : 0;
    const char *provider = pidx < G_N_ELEMENTS(providers) ? providers[pidx] : "libby";

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "path", rl_path);
    if (st->library_path && st->library_path[0] != '\0') {
        json_object_set_string_member(params, "library", st->library_path);
    }
    json_object_set_string_member(params, "title", title);
    json_object_set_string_member(params, "provider", provider);
    json_object_set_string_member(params, "url", url);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "reading_list.add", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Unable to add reading-list item");
        g_clear_error(&err);
        return;
    }
    json_node_unref(res);
    gtk_editable_set_text(GTK_EDITABLE(st->rl_title_entry), "");
    gtk_editable_set_text(GTK_EDITABLE(st->rl_url_entry), "");
    show_banner(st, "Added external item to reading list.");
    refresh_reading_list(st);
}

static void on_reading_list_add_holding(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->reading_list_path_entry) return;
    if (!st->library_path || !st->selected_holding || !st->selected_holding->id) {
        show_banner(st, "Open a library and select a holding on Library first.");
        return;
    }
    const char *rl_path = gtk_editable_get_text(GTK_EDITABLE(st->reading_list_path_entry));
    if (!rl_path || rl_path[0] == '\0') return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "path", rl_path);
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_string_member(params, "asset_id", st->selected_holding->id);
    if (st->selected_holding->title && st->selected_holding->title[0]) {
        json_object_set_string_member(params, "title", st->selected_holding->title);
    }

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "reading_list.add", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Unable to bookmark holding to reading list");
        g_clear_error(&err);
        return;
    }
    json_node_unref(res);
    show_banner(st, "Saved selected holding pointer to reading list.");
    refresh_reading_list(st);
}

static void run_reading_list_open(NemaloAppState *st, bool apply) {
    if (!st->rpc || !st->reading_list_path_entry) return;
    if (st->selected_rl_idx < 0 || !st->reading_list_ids ||
        (guint)st->selected_rl_idx >= st->reading_list_ids->len) {
        return;
    }
    const char *rl_path = gtk_editable_get_text(GTK_EDITABLE(st->reading_list_path_entry));
    const char *id = (const char *)g_ptr_array_index(st->reading_list_ids, (guint)st->selected_rl_idx);
    if (!rl_path || rl_path[0] == '\0' || !id || id[0] == '\0') return;
    if (apply && (!st->pending_rl_open_id || strcmp(st->pending_rl_open_id, id) != 0)) {
        show_banner(st, "Preview opening this item before confirming.");
        return;
    }

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "path", rl_path);
    if (st->library_path && st->library_path[0] != '\0') {
        json_object_set_string_member(params, "library", st->library_path);
    }
    json_object_set_string_member(params, "id", id);
    json_object_set_boolean_member(params, "apply", apply ? TRUE : FALSE);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "reading_list.open", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        char *msg = g_strdup_printf("Open %s failed: %s", apply ? "apply" : "preview", err ? err->message : "error");
        if (st->rl_open_preview_label) gtk_label_set_text(st->rl_open_preview_label, msg);
        g_free(msg);
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    const char *target = get_string_member_safe(obj, "target");
    const char *launched = get_string_member_safe(obj, "launched");
    bool applied = get_bool_member_safe(obj, "applied");
    if (!apply) {
        g_free(st->pending_rl_open_id);
        st->pending_rl_open_id = g_strdup(id);
        gtk_widget_set_sensitive(GTK_WIDGET(st->rl_confirm_open_btn), TRUE);
        char *msg = g_strdup_printf("Preview target: %s", target ? target : "(none)");
        if (st->rl_open_preview_label) gtk_label_set_text(st->rl_open_preview_label, msg);
        g_free(msg);
    } else {
        g_clear_pointer(&st->pending_rl_open_id, g_free);
        gtk_widget_set_sensitive(GTK_WIDGET(st->rl_confirm_open_btn), FALSE);
        char *msg = g_strdup_printf(
            "%s: %s%s%s",
            applied ? "Opened" : "Previewed",
            target ? target : "(none)",
            (launched && launched[0]) ? " via " : "",
            (launched && launched[0]) ? launched : ""
        );
        if (st->rl_open_preview_label) gtk_label_set_text(st->rl_open_preview_label, msg);
        g_free(msg);
    }
    json_node_unref(res);
}

static void on_reading_list_preview_open(GtkButton *btn, gpointer user_data) {
    (void)btn;
    run_reading_list_open((NemaloAppState *)user_data, false);
}

static void on_reading_list_confirm_open(GtkButton *btn, gpointer user_data) {
    (void)btn;
    run_reading_list_open((NemaloAppState *)user_data, true);
}

static void on_reading_list_remove(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->reading_list_path_entry || st->selected_rl_idx < 0 || !st->reading_list_ids ||
        (guint)st->selected_rl_idx >= st->reading_list_ids->len) {
        return;
    }
    const char *rl_path = gtk_editable_get_text(GTK_EDITABLE(st->reading_list_path_entry));
    const char *id = (const char *)g_ptr_array_index(st->reading_list_ids, (guint)st->selected_rl_idx);
    if (!rl_path || rl_path[0] == '\0' || !id || id[0] == '\0') return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "path", rl_path);
    if (st->library_path && st->library_path[0] != '\0') {
        json_object_set_string_member(params, "library", st->library_path);
    }
    json_object_set_string_member(params, "id", id);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "reading_list.remove", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Unable to remove item");
        g_clear_error(&err);
        return;
    }
    json_node_unref(res);
    show_banner(st, "Removed item from reading list.");
    refresh_reading_list(st);
}

static void refresh_notes(NemaloAppState *st) {
    if (!st || !st->rpc || !st->notes_store_path_entry || !st->notes_batches_box) return;
    const char *notes_path = gtk_editable_get_text(GTK_EDITABLE(st->notes_store_path_entry));
    if (!notes_path || notes_path[0] == '\0') return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "path", notes_path);
    if (st->library_path && st->library_path[0] != '\0') {
        json_object_set_string_member(params, "library", st->library_path);
    }
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "notes.list", params, NULL, &err);
    json_object_unref(params);

    gtk_list_box_remove_all(st->notes_batches_box);
    if (st->notes_batch_ids) g_ptr_array_set_size(st->notes_batch_ids, 0);
    st->selected_notes_idx = -1;
    if (st->notes_remove_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->notes_remove_btn), FALSE);

    if (!res) {
        if (st->notes_preview_label) {
            char *msg = g_strdup_printf("Notes list failed: %s", err ? err->message : "error");
            gtk_label_set_text(st->notes_preview_label, msg);
            g_free(msg);
        }
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    JsonArray *batches = get_array_member_safe(obj, "batches");
    if (batches) {
        guint len = json_array_get_length(batches);
        for (guint i = 0; i < len; i++) {
            JsonObject *view = get_array_object_safe(batches, i);
            if (!view) continue;
            JsonObject *batch = get_object_member_safe(view, "batch");
            const char *bid = get_string_member_safe(batch, "batch_id");
            const char *title = get_string_member_safe(batch, "work_title");
            const char *src_fmt = get_string_member_safe(batch, "source_format");
            const char *conf = get_string_member_safe(batch, "link_confidence");
            const char *aid = get_string_member_safe(batch, "asset_id");
            bool present = get_bool_member_safe(view, "holding_present");
            JsonArray *entries = get_array_member_safe(batch, "entries");
            guint n_entries = entries ? json_array_get_length(entries) : 0;

            g_ptr_array_add(st->notes_batch_ids, g_strdup(bid ? bid : ""));
            char *row_text = g_strdup_printf(
                "%s (%s)  |  %u entries  |  link: %s%s",
                (title && title[0]) ? title : "(untitled)",
                src_fmt ? src_fmt : "notes",
                n_entries,
                conf ? conf : "unlinked",
                (aid && aid[0]) ? (present ? "  |  holding present" : "  |  holding missing") : ""
            );
            GtkWidget *lbl = gtk_label_new(row_text);
            gtk_label_set_xalign(GTK_LABEL(lbl), 0.0f);
            gtk_label_set_wrap(GTK_LABEL(lbl), TRUE);
            gtk_widget_set_margin_top(lbl, 6);
            gtk_widget_set_margin_bottom(lbl, 6);
            gtk_list_box_append(st->notes_batches_box, lbl);
            g_free(row_text);
        }
    }
    json_node_unref(res);
}

static void on_notes_file_picked(GObject *source, GAsyncResult *res, gpointer user_data) {
    NemaloAppState *st = (NemaloAppState *)user_data;
    GError *err = NULL;
    GFile *f = gtk_file_dialog_open_finish(GTK_FILE_DIALOG(source), res, &err);
    if (f) {
        if (!st->destroyed && st->notes_input_entry) {
            char *path = g_file_get_path(f);
            if (path) {
                gtk_editable_set_text(GTK_EDITABLE(st->notes_input_entry), path);
                g_clear_pointer(&st->pending_notes_plan, g_free);
                g_clear_pointer(&st->pending_notes_input, g_free);
                if (st->notes_apply_import_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->notes_apply_import_btn), FALSE);
                g_free(path);
            }
        }
        g_object_unref(f);
    }
    g_clear_error(&err);
    app_state_unref(st);
}

static void on_notes_pick_file(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    GtkFileDialog *dlg = gtk_file_dialog_new();
    gtk_file_dialog_set_title(dlg, "Select Libby, KOReader, or Portable Reading Notes JSON");
    gtk_file_dialog_open(dlg, GTK_WINDOW(st->window), st->window_cancel, on_notes_file_picked, app_state_ref(st));
    g_object_unref(dlg);
}

static void on_notes_row_selected(GtkListBox *box, GtkListBoxRow *row, gpointer user_data) {
    (void)box;
    NemaloAppState *st = (NemaloAppState *)user_data;
    st->selected_notes_idx = row ? gtk_list_box_row_get_index(row) : -1;
    bool valid = st->selected_notes_idx >= 0 && st->notes_batch_ids &&
                 (guint)st->selected_notes_idx < st->notes_batch_ids->len;
    if (st->notes_remove_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->notes_remove_btn), valid);
}

static void on_notes_refresh(GtkButton *btn, gpointer user_data) {
    (void)btn;
    refresh_notes((NemaloAppState *)user_data);
}

static void on_notes_preview_import(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->notes_store_path_entry || !st->notes_input_entry) return;
    const char *input = gtk_editable_get_text(GTK_EDITABLE(st->notes_input_entry));
    const char *output = gtk_editable_get_text(GTK_EDITABLE(st->notes_store_path_entry));
    if (!input || input[0] == '\0' || !output || output[0] == '\0') {
        show_banner(st, "Select both an input export file and a notes store path.");
        return;
    }

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "input", input);
    json_object_set_string_member(params, "output", output);
    if (st->library_path && st->library_path[0] != '\0') {
        json_object_set_string_member(params, "library", st->library_path);
    }
    json_object_set_boolean_member(params, "apply", FALSE);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "notes.import", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        char *msg = g_strdup_printf("Preview failed: %s", err ? err->message : "error");
        if (st->notes_preview_label) gtk_label_set_text(st->notes_preview_label, msg);
        g_free(msg);
        g_clear_error(&err);
        if (st->notes_apply_import_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->notes_apply_import_btn), FALSE);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    const char *plan = get_string_member_safe(obj, "plan");
    bool already = get_bool_member_safe(obj, "already_recorded");
    JsonObject *batch = get_object_member_safe(obj, "batch");
    const char *title = get_string_member_safe(batch, "work_title");
    const char *src_fmt = get_string_member_safe(batch, "source_format");
    const char *conf = get_string_member_safe(batch, "link_confidence");
    JsonArray *entries = get_array_member_safe(batch, "entries");
    guint n_entries = entries ? json_array_get_length(entries) : 0;

    g_free(st->pending_notes_plan);
    g_free(st->pending_notes_input);
    st->pending_notes_plan = (plan && plan[0] && !already) ? g_strdup(plan) : NULL;
    st->pending_notes_input = g_strdup(input);
    if (st->notes_apply_import_btn) {
        gtk_widget_set_sensitive(GTK_WIDGET(st->notes_apply_import_btn), st->pending_notes_plan != NULL);
    }

    char *msg = g_strdup_printf(
        "Work: %s (%s, %u entries)  |  Link: %s\nPlan: %s%s",
        (title && title[0]) ? title : "(untitled)",
        src_fmt ? src_fmt : "notes",
        n_entries,
        conf ? conf : "unlinked",
        (plan && plan[0]) ? plan : "none",
        already ? "  |  Already recorded in notes store." : ""
    );
    if (st->notes_preview_label) gtk_label_set_text(st->notes_preview_label, msg);
    g_free(msg);
    json_node_unref(res);
}

static void on_notes_apply_import(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->notes_store_path_entry || !st->pending_notes_plan || !st->pending_notes_input) return;
    const char *output = gtk_editable_get_text(GTK_EDITABLE(st->notes_store_path_entry));
    if (!output || output[0] == '\0') return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "input", st->pending_notes_input);
    json_object_set_string_member(params, "output", output);
    if (st->library_path && st->library_path[0] != '\0') {
        json_object_set_string_member(params, "library", st->library_path);
    }
    json_object_set_boolean_member(params, "apply", TRUE);
    json_object_set_string_member(params, "plan", st->pending_notes_plan);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "notes.import", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Notes import apply failed");
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    gint64 total = get_int_member_safe(obj, "total_batches", 0);
    json_node_unref(res);
    g_clear_pointer(&st->pending_notes_plan, g_free);
    if (st->notes_apply_import_btn) gtk_widget_set_sensitive(GTK_WIDGET(st->notes_apply_import_btn), FALSE);
    char *msg = g_strdup_printf("Imported notes batch. Store now has %" G_GINT64_FORMAT " batch(es).", total);
    if (st->notes_preview_label) gtk_label_set_text(st->notes_preview_label, msg);
    g_free(msg);
    show_banner(st, "Notes batch imported cleanly.");
    refresh_notes(st);
}

static void on_notes_remove(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->notes_store_path_entry || st->selected_notes_idx < 0 || !st->notes_batch_ids ||
        (guint)st->selected_notes_idx >= st->notes_batch_ids->len) {
        return;
    }
    const char *notes_path = gtk_editable_get_text(GTK_EDITABLE(st->notes_store_path_entry));
    const char *bid = (const char *)g_ptr_array_index(st->notes_batch_ids, (guint)st->selected_notes_idx);
    if (!notes_path || notes_path[0] == '\0' || !bid || bid[0] == '\0') return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "path", notes_path);
    if (st->library_path && st->library_path[0] != '\0') {
        json_object_set_string_member(params, "library", st->library_path);
    }
    json_object_set_string_member(params, "batch_id", bid);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "notes.remove", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Unable to remove batch");
        g_clear_error(&err);
        return;
    }
    json_node_unref(res);
    show_banner(st, "Removed imported notes batch.");
    refresh_notes(st);
}

static void on_preview_compact(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path || st->library_path[0] == '\0') {
        show_banner(st, "Open an initialized library on Home first.");
        return;
    }

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_boolean_member(params, "apply", FALSE);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "library.compact", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        char *msg = g_strdup_printf("Compaction preview failed: %s", err ? err->message : "error");
        if (st->compact_preview_label) gtk_label_set_text(st->compact_preview_label, msg);
        g_free(msg);
        g_clear_error(&err);
        if (st->apply_compact_button) gtk_widget_set_sensitive(GTK_WIDGET(st->apply_compact_button), FALSE);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    bool already = get_bool_member_safe(obj, "already_compacted");
    const char *plan = get_string_member_safe(obj, "plan");
    gint64 schema_before = get_int_member_safe(obj, "journal_schema_before", 0);
    gint64 schema_after = get_int_member_safe(obj, "journal_schema_after", 0);
    gint64 ops_before = get_int_member_safe(obj, "operations_bytes_before", 0);
    gint64 ops_after = get_int_member_safe(obj, "operations_bytes_after", 0);
    gint64 hcount = get_int_member_safe(obj, "holdings_count", 0);

    g_free(st->pending_compact_plan);
    st->pending_compact_plan = (plan && plan[0] && !already) ? g_strdup(plan) : NULL;
    if (st->apply_compact_button) {
        gtk_widget_set_sensitive(GTK_WIDGET(st->apply_compact_button), st->pending_compact_plan != NULL);
    }

    char *msg = g_strdup_printf(
        "Schema v%" G_GINT64_FORMAT " -> v%" G_GINT64_FORMAT
        "  |  Operations %" G_GINT64_FORMAT " -> %" G_GINT64_FORMAT " bytes  |  Holdings: %" G_GINT64_FORMAT
        "\nPlan: %s%s",
        schema_before, schema_after, ops_before, ops_after, hcount,
        (plan && plan[0]) ? plan : "none",
        already ? "  |  Already compacted." : ""
    );
    if (st->compact_preview_label) gtk_label_set_text(st->compact_preview_label, msg);
    g_free(msg);
    json_node_unref(res);
}

static void on_apply_compact(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path || !st->pending_compact_plan) return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_boolean_member(params, "apply", TRUE);
    json_object_set_string_member(params, "plan", st->pending_compact_plan);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "library.compact", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Compaction apply failed");
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    gint64 schema_after = get_int_member_safe(obj, "journal_schema_after", 2);
    gint64 seq = get_int_member_safe(obj, "checkpoint_sequence", 0);
    json_node_unref(res);

    g_clear_pointer(&st->pending_compact_plan, g_free);
    if (st->apply_compact_button) gtk_widget_set_sensitive(GTK_WIDGET(st->apply_compact_button), FALSE);
    char *msg = g_strdup_printf(
        "Compaction applied cleanly (journal schema v%" G_GINT64_FORMAT ", checkpoint sequence %" G_GINT64_FORMAT ").",
        schema_after, seq
    );
    if (st->compact_preview_label) gtk_label_set_text(st->compact_preview_label, msg);
    g_free(msg);
    show_banner(st, "Journal compaction applied cleanly.");
    refresh_library_overview(st);
}

static void on_verify_evidence(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path || !st->evidence_token_entry) {
        show_banner(st, "Open an initialized library on Home first.");
        return;
    }
    const char *raw = gtk_editable_get_text(GTK_EDITABLE(st->evidence_token_entry));
    char *token = g_strdup(raw ? raw : "");
    g_strstrip(token);
    if (token[0] == '\0') {
        g_free(token);
        show_banner(st, "Paste an evidence reference to verify.");
        return;
    }

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    JsonArray *refs = json_array_new();
    json_array_add_string_element(refs, token);
    json_object_set_array_member(params, "references", refs);
    g_free(token);

    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "evidence.check", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        char *msg = g_strdup_printf("Evidence check failed: %s", err ? err->message : "error");
        if (st->evidence_output_label) gtk_label_set_text(st->evidence_output_label, msg);
        g_free(msg);
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    const char *byte_status = get_string_member_safe(obj, "byte_status");
    JsonArray *items = get_array_member_safe(obj, "items");
    const char *item_status = "none";
    const char *aid = "";
    const char *stale = "";
    if (items && json_array_get_length(items) > 0) {
        JsonObject *first = get_array_object_safe(items, 0);
        if (first) {
            const char *st_str = get_string_member_safe(first, "status");
            const char *aid_str = get_string_member_safe(first, "asset_id");
            const char *stale_str = get_string_member_safe(first, "stale_binding");
            if (st_str) item_status = st_str;
            if (aid_str) aid = aid_str;
            if (stale_str) stale = stale_str;
        }
    }
    char *msg = g_strdup_printf(
        "Item status: %s  |  Byte check: %s%s%s%s%s",
        item_status,
        byte_status ? byte_status : "unknown",
        (aid && aid[0]) ? "  |  Asset: " : "",
        (aid && aid[0]) ? aid : "",
        (stale && stale[0]) ? "  |  Stale: " : "",
        (stale && stale[0]) ? stale : ""
    );
    if (st->evidence_output_label) gtk_label_set_text(st->evidence_output_label, msg);
    g_free(msg);
    json_node_unref(res);
}

static void on_run_library_check(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path) return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "library.check", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        char *msg = g_strdup_printf("Check failed: %s", err ? err->message : "error");
        gtk_label_set_text(st->library_check_label, msg);
        g_free(msg);
        g_clear_error(&err);
        return;
    }

    JsonObject *obj = json_node_get_object(res);
    char *msg = g_strdup_printf(
        "Healthy: %s  |  Holdings: %" G_GINT64_FORMAT "  |  Verified: %" G_GINT64_FORMAT
        "  |  Unverified: %" G_GINT64_FORMAT "  |  Cleanups: %" G_GINT64_FORMAT,
        get_bool_member_safe(obj, "healthy") ? "true" : "false",
        get_int_member_safe(obj, "holdings", 0),
        get_int_member_safe(obj, "verified", 0),
        get_int_member_safe(obj, "unverified", 0),
        get_int_member_safe(obj, "cleanups", 0)
    );
    gtk_label_set_text(st->library_check_label, msg);
    g_free(msg);
    json_node_unref(res);
}

static void on_refresh_jobs(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    if (!st->rpc || !st->library_path) return;

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "library", st->library_path);
    json_object_set_int_member(params, "limit", 50);
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(st->rpc, "jobs.snapshot", params, NULL, &err);
    json_object_unref(params);
    if (!res) {
        show_banner(st, err ? err->message : "Unable to load jobs snapshot");
        g_clear_error(&err);
        return;
    }

    gtk_list_box_remove_all(st->jobs_list);
    JsonObject *obj = json_node_get_object(res);
    JsonArray *arr = get_array_member_safe(obj, "jobs");
    if (arr) {
        guint len = json_array_get_length(arr);
        for (guint i = 0; i < len; i++) {
            JsonObject *j = get_array_object_safe(arr, i);
            if (!j) continue;
            const char *kind = get_string_member_safe(j, "kind");
            const char *rstat = get_string_member_safe(j, "recorded_status");
            const char *jint = get_string_member_safe(j, "journal_integrity");
            const char *rel = get_string_member_safe(j, "relationship");
            char *line = g_strdup_printf(
                "%s (%s)  |  %s  |  %s",
                kind ? kind : "",
                rstat ? rstat : "",
                jint ? jint : "",
                rel ? rel : ""
            );
            GtkWidget *l = gtk_label_new(line);
            gtk_label_set_xalign(GTK_LABEL(l), 0.0f);
            gtk_label_set_wrap(GTK_LABEL(l), TRUE);
            gtk_widget_set_margin_top(l, 6);
            gtk_widget_set_margin_bottom(l, 6);
            gtk_list_box_append(st->jobs_list, l);
            g_free(line);
        }
    }
    json_node_unref(res);
}

static void on_refresh_diagnostics(GtkButton *btn, gpointer user_data) {
    (void)btn;
    NemaloAppState *st = (NemaloAppState *)user_data;
    refresh_doctor(st);
    show_banner(st, "Refreshed tool and security diagnostics.");
}

static void on_library_entry_activate(GtkEntry *entry, gpointer user_data) {
    (void)entry;
    on_open_or_init_library(NULL, user_data);
}

static void on_library_query_activate(GtkEntry *entry, gpointer user_data) {
    (void)entry;
    on_filter_library(NULL, user_data);
}

static void on_find_entry_activate(GtkEntry *entry, gpointer user_data) {
    (void)entry;
    on_run_find_in_book(NULL, user_data);
}

static void on_discover_query_activate(GtkEntry *entry, gpointer user_data) {
    (void)entry;
    on_discover_search(NULL, user_data);
}

static void on_evaluate_id_activate(GtkEntry *entry, gpointer user_data) {
    (void)entry;
    on_evaluate_source(NULL, user_data);
}

static gboolean on_key_pressed(
    GtkEventControllerKey *ctrl,
    guint keyval,
    guint keycode,
    GdkModifierType mods,
    gpointer user_data
) {
    (void)ctrl;
    (void)keycode;
    NemaloAppState *st = (NemaloAppState *)user_data;
    const char *vis = gtk_stack_get_visible_child_name(st->content_stack);
    bool in_reader = (vis && strcmp(vis, "reader") == 0);

    if ((mods & GDK_CONTROL_MASK) && (keyval == GDK_KEY_t || keyval == GDK_KEY_T)) {
        on_cycle_theme(NULL, st);
        return TRUE;
    }
    if ((mods & GDK_CONTROL_MASK) && (keyval == GDK_KEY_b || keyval == GDK_KEY_B)) {
        on_save_bookmark(NULL, st);
        return TRUE;
    }
    if ((mods & GDK_CONTROL_MASK) && (keyval == GDK_KEY_f || keyval == GDK_KEY_F)) {
        if (in_reader) {
            gtk_widget_set_visible(st->find_bar_card, TRUE);
            gtk_widget_grab_focus(GTK_WIDGET(st->find_entry));
            return TRUE;
        }
    }
    if (keyval == GDK_KEY_F11) {
        on_toggle_focus(NULL, st);
        return TRUE;
    }
    if (keyval == GDK_KEY_Escape) {
        if (gtk_widget_get_visible(st->find_bar_card)) {
            gtk_widget_set_visible(st->find_bar_card, FALSE);
            return TRUE;
        }
        if (in_reader && st->reader_state.is_playing) {
            stop_playback(st);
            render_reader(st);
            return TRUE;
        }
        if (st->focus_mode) {
            on_toggle_focus(NULL, st);
            return TRUE;
        }
    }

    if (in_reader && st->reader_state.chunk && (mods & (GDK_CONTROL_MASK | GDK_ALT_MASK | GDK_SUPER_MASK | GDK_SHIFT_MASK)) == 0) {
        GtkWidget *focus = gtk_window_get_focus(GTK_WINDOW(st->window));
        bool in_text_entry = (focus && (GTK_IS_EDITABLE(focus) || GTK_IS_TEXT(focus)));
        bool on_interactive_control = (focus && (GTK_IS_BUTTON(focus) || GTK_IS_TOGGLE_BUTTON(focus) || GTK_IS_DROP_DOWN(focus) || GTK_IS_LIST_BOX_ROW(focus) || GTK_IS_LIST_BOX(focus) || GTK_IS_CHECK_BUTTON(focus) || GTK_IS_SWITCH(focus)));
        if (!in_text_entry) {
            if (keyval == GDK_KEY_space && !on_interactive_control && st->reader_state.mode != NEMALO_MODE_PAGES) {
                on_play_pause(NULL, st);
                return TRUE;
            }
            if (keyval == GDK_KEY_Left && !on_interactive_control) {
                on_prev_sentence(NULL, st);
                return TRUE;
            }
            if (keyval == GDK_KEY_Right && !on_interactive_control) {
                on_next_sentence(NULL, st);
                return TRUE;
            }
            if (keyval == GDK_KEY_bracketleft && gtk_widget_get_sensitive(GTK_WIDGET(st->prev_chapter_button))) {
                on_prev_chapter(NULL, st);
                return TRUE;
            }
            if (keyval == GDK_KEY_bracketright && gtk_widget_get_sensitive(GTK_WIDGET(st->next_chapter_button))) {
                on_next_chapter(NULL, st);
                return TRUE;
            }
        }
    }
    return FALSE;
}

static void on_window_destroy(GtkWidget *widget, gpointer user_data) {
    (void)widget;
    NemaloAppState *st = (NemaloAppState *)user_data;
    st->destroyed = true;
    if (st->window_cancel) {
        g_cancellable_cancel(st->window_cancel);
    }
    if (st->dark_notify_id != 0) {
        AdwStyleManager *style_mgr = adw_style_manager_get_default();
        g_signal_handler_disconnect(style_mgr, st->dark_notify_id);
        st->dark_notify_id = 0;
    }
    GdkDisplay *display = gdk_display_get_default();
    if (display && st->css_provider) {
        gtk_style_context_remove_provider_for_display(display, GTK_STYLE_PROVIDER(st->css_provider));
    }
    stop_playback(st);
    save_preferences(st);
    g_clear_pointer(&st->bookmark_session, nemalo_bookmark_discard);
    g_clear_pointer(&st->rpc, nemalo_rpc_client_free);
    app_state_unref(st);
}

static GtkWidget *make_card(void) {
    GtkWidget *box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 10);
    gtk_widget_add_css_class(box, "nemalo-card");
    return box;
}

static GtkWidget *make_rate_button(const char *label, int delta, const char *accessible_label, NemaloAppState *st) {
    GtkWidget *btn = gtk_button_new_with_label(label);
    gtk_accessible_update_property(GTK_ACCESSIBLE(btn), GTK_ACCESSIBLE_PROPERTY_LABEL, accessible_label, -1);
    g_object_set_data(G_OBJECT(btn), "delta", GINT_TO_POINTER(delta));
    g_signal_connect(btn, "clicked", G_CALLBACK(on_rate_delta), st);
    return btn;
}

static GtkWidget *make_font_button(const char *label, int delta, const char *accessible_label, NemaloAppState *st) {
    GtkWidget *btn = gtk_button_new_with_label(label);
    gtk_accessible_update_property(GTK_ACCESSIBLE(btn), GTK_ACCESSIBLE_PROPERTY_LABEL, accessible_label, -1);
    g_object_set_data(G_OBJECT(btn), "delta", GINT_TO_POINTER(delta));
    g_signal_connect(btn, "clicked", G_CALLBACK(on_font_delta), st);
    return btn;
}

static GtkWidget *build_home_page(NemaloAppState *st) {
    GtkWidget *scroll = gtk_scrolled_window_new();
    GtkWidget *outer = gtk_box_new(GTK_ORIENTATION_VERTICAL, 16);
    gtk_widget_set_margin_top(outer, 24);
    gtk_widget_set_margin_bottom(outer, 24);
    gtk_widget_set_margin_start(outer, 24);
    gtk_widget_set_margin_end(outer, 24);

    GtkWidget *title = gtk_label_new("Nemalo");
    gtk_label_set_xalign(GTK_LABEL(title), 0.0f);
    gtk_widget_add_css_class(title, "title-1");
    gtk_box_append(GTK_BOX(outer), title);

    GtkWidget *sub = gtk_label_new("Local-first library and calm distraction-free reader. Offline by default.");
    gtk_label_set_xalign(GTK_LABEL(sub), 0.0f);
    gtk_widget_add_css_class(sub, "nemalo-muted");
    gtk_box_append(GTK_BOX(outer), sub);

    /* Library card */
    GtkWidget *lib_card = make_card();
    GtkWidget *lib_h = gtk_label_new("Active Library");
    gtk_label_set_xalign(GTK_LABEL(lib_h), 0.0f);
    gtk_widget_add_css_class(lib_h, "heading");
    gtk_box_append(GTK_BOX(lib_card), lib_h);

    GtkWidget *lib_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->library_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->library_entry, "Choose or enter a local library folder...");
    gtk_widget_set_hexpand(GTK_WIDGET(st->library_entry), TRUE);
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->library_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Library directory path", -1);
    g_signal_connect(st->library_entry, "activate", G_CALLBACK(on_library_entry_activate), st);
    g_signal_connect(st->library_entry, "changed", G_CALLBACK(on_library_draft_changed), st);
    if (st->library_path && st->library_path[0] != '\0') {
        gtk_editable_set_text(GTK_EDITABLE(st->library_entry), st->library_path);
    }
    GtkWidget *browse_btn = gtk_button_new_with_label("Browse...");
    g_signal_connect(browse_btn, "clicked", G_CALLBACK(on_browse_library), st);
    GtkWidget *open_btn = gtk_button_new_with_label("Open / Initialize");
    g_signal_connect(open_btn, "clicked", G_CALLBACK(on_open_or_init_library), st);
    gtk_box_append(GTK_BOX(lib_row), GTK_WIDGET(st->library_entry));
    gtk_box_append(GTK_BOX(lib_row), browse_btn);
    gtk_box_append(GTK_BOX(lib_row), open_btn);
    gtk_box_append(GTK_BOX(lib_card), lib_row);

    st->library_state_label = GTK_LABEL(gtk_label_new("No library selected yet."));
    gtk_label_set_xalign(st->library_state_label, 0.0f);
    gtk_widget_add_css_class(GTK_WIDGET(st->library_state_label), "nemalo-muted");
    gtk_box_append(GTK_BOX(lib_card), GTK_WIDGET(st->library_state_label));
    gtk_box_append(GTK_BOX(outer), lib_card);

    /* Doctor card */
    GtkWidget *doc_card = make_card();
    GtkWidget *doc_h = gtk_label_new("Environment & Protection");
    gtk_label_set_xalign(GTK_LABEL(doc_h), 0.0f);
    gtk_widget_add_css_class(doc_h, "heading");
    gtk_box_append(GTK_BOX(doc_card), doc_h);

    st->doctor_label = GTK_LABEL(gtk_label_new("Checking local capabilities..."));
    gtk_label_set_xalign(st->doctor_label, 0.0f);
    gtk_label_set_wrap(st->doctor_label, TRUE);
    gtk_box_append(GTK_BOX(doc_card), GTK_WIDGET(st->doctor_label));

    GtkWidget *badges = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
    st->network_badge = GTK_LABEL(gtk_label_new("Network: Offline"));
    gtk_widget_add_css_class(GTK_WIDGET(st->network_badge), "nemalo-badge");
    st->speech_badge = GTK_LABEL(gtk_label_new("Read Aloud: Checking..."));
    gtk_widget_add_css_class(GTK_WIDGET(st->speech_badge), "nemalo-badge");
    gtk_box_append(GTK_BOX(badges), GTK_WIDGET(st->network_badge));
    gtk_box_append(GTK_BOX(badges), GTK_WIDGET(st->speech_badge));
    gtk_box_append(GTK_BOX(doc_card), badges);
    gtk_box_append(GTK_BOX(outer), doc_card);

    /* Explicit Bookmarks card */
    GtkWidget *bm_card = make_card();
    GtkWidget *bm_hdr = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
    GtkWidget *bm_t = gtk_label_new("Explicit Bookmarks (no covert reading history)");
    gtk_label_set_xalign(GTK_LABEL(bm_t), 0.0f);
    gtk_widget_set_hexpand(bm_t, TRUE);
    gtk_widget_add_css_class(bm_t, "heading");
    st->enable_bookmarks_button = GTK_BUTTON(gtk_button_new_with_label("Enable Bookmarks"));
    g_signal_connect(st->enable_bookmarks_button, "clicked", G_CALLBACK(on_enable_bookmarks), st);
    gtk_box_append(GTK_BOX(bm_hdr), bm_t);
    gtk_box_append(GTK_BOX(bm_hdr), GTK_WIDGET(st->enable_bookmarks_button));
    gtk_box_append(GTK_BOX(bm_card), bm_hdr);

    st->bookmarks_list = GTK_LIST_BOX(gtk_list_box_new());
    g_signal_connect(st->bookmarks_list, "row-selected", G_CALLBACK(on_bookmark_selected), st);
    g_signal_connect(st->bookmarks_list, "row-activated", G_CALLBACK(on_bookmark_activated), st);
    gtk_box_append(GTK_BOX(bm_card), GTK_WIDGET(st->bookmarks_list));

    GtkWidget *bm_actions = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->resume_bookmark_button = GTK_BUTTON(gtk_button_new_with_label("Resume Selected"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->resume_bookmark_button), FALSE);
    g_signal_connect(st->resume_bookmark_button, "clicked", G_CALLBACK(on_resume_selected_bookmark), st);
    st->delete_bookmark_button = GTK_BUTTON(gtk_button_new_with_label("Delete Selected"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->delete_bookmark_button), FALSE);
    g_signal_connect(st->delete_bookmark_button, "clicked", G_CALLBACK(on_delete_selected_bookmark), st);
    gtk_box_append(GTK_BOX(bm_actions), GTK_WIDGET(st->resume_bookmark_button));
    gtk_box_append(GTK_BOX(bm_actions), GTK_WIDGET(st->delete_bookmark_button));
    gtk_box_append(GTK_BOX(bm_card), bm_actions);
    gtk_box_append(GTK_BOX(outer), bm_card);

    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(scroll), outer);
    return scroll;
}

static GtkWidget *build_library_page(NemaloAppState *st) {
    GtkWidget *root = gtk_box_new(GTK_ORIENTATION_VERTICAL, 12);
    gtk_widget_set_margin_top(root, 20);
    gtk_widget_set_margin_bottom(root, 20);
    gtk_widget_set_margin_start(root, 20);
    gtk_widget_set_margin_end(root, 20);

    GtkWidget *bar = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->library_query_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->library_query_entry, "Filter holdings by title or search exact passages offline...");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->library_query_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Filter holdings or search passages", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->library_query_entry), TRUE);
    g_signal_connect(st->library_query_entry, "activate", G_CALLBACK(on_library_query_activate), st);
    const char *formats[] = {"all", "epub", "pdf", "mp3", "m4b", "m4a", NULL};
    st->format_dropdown = GTK_DROP_DOWN(gtk_drop_down_new_from_strings(formats));
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->format_dropdown), GTK_ACCESSIBLE_PROPERTY_LABEL, "Format filter", -1);
    GtkWidget *filter_btn = gtk_button_new_with_label("Filter Library");
    g_signal_connect(filter_btn, "clicked", G_CALLBACK(on_filter_library), st);
    GtkWidget *passage_btn = gtk_button_new_with_label("Search Passages");
    g_signal_connect(passage_btn, "clicked", G_CALLBACK(on_search_passages), st);
    gtk_box_append(GTK_BOX(bar), GTK_WIDGET(st->library_query_entry));
    gtk_box_append(GTK_BOX(bar), GTK_WIDGET(st->format_dropdown));
    gtk_box_append(GTK_BOX(bar), filter_btn);
    gtk_box_append(GTK_BOX(bar), passage_btn);
    gtk_box_append(GTK_BOX(root), bar);

    GtkWidget *cols = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 16);
    gtk_widget_set_vexpand(cols, TRUE);

    GtkWidget *left = gtk_box_new(GTK_ORIENTATION_VERTICAL, 12);
    gtk_widget_set_hexpand(left, TRUE);

    GtkWidget *h_scroll = gtk_scrolled_window_new();
    st->holdings_scroll = GTK_SCROLLED_WINDOW(h_scroll);
    gtk_widget_set_vexpand(h_scroll, TRUE);
    st->holdings_list = GTK_LIST_BOX(gtk_list_box_new());
    g_signal_connect(st->holdings_list, "row-selected", G_CALLBACK(on_holding_selected), st);
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(h_scroll), GTK_WIDGET(st->holdings_list));
    GtkWidget *h_card = make_card();
    gtk_widget_set_vexpand(h_card, TRUE);
    gtk_box_append(GTK_BOX(h_card), h_scroll);
    GtkWidget *pager = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    st->previous_holdings = GTK_BUTTON(gtk_button_new_with_label("Previous"));
    st->next_holdings = GTK_BUTTON(gtk_button_new_with_label("Next"));
    st->holdings_range = GTK_LABEL(gtk_label_new(""));
    gtk_label_set_wrap(st->holdings_range, TRUE);
    gtk_widget_set_hexpand(GTK_WIDGET(st->holdings_range), TRUE);
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->previous_holdings), GTK_ACCESSIBLE_PROPERTY_LABEL, "Previous holdings page", -1);
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->next_holdings), GTK_ACCESSIBLE_PROPERTY_LABEL, "Next holdings page", -1);
    gtk_box_append(GTK_BOX(pager), GTK_WIDGET(st->previous_holdings));
    gtk_box_append(GTK_BOX(pager), GTK_WIDGET(st->holdings_range));
    gtk_box_append(GTK_BOX(pager), GTK_WIDGET(st->next_holdings));
    gtk_box_append(GTK_BOX(h_card), pager);
    reset_holdings_page(st, "");
    g_signal_connect(st->previous_holdings, "clicked", G_CALLBACK(on_holdings_page), st);
    g_signal_connect(st->next_holdings, "clicked", G_CALLBACK(on_holdings_page), st);
    g_signal_connect(st->library_query_entry, "notify::text", G_CALLBACK(on_holdings_filter_changed), st);
    g_signal_connect(st->format_dropdown, "notify::selected", G_CALLBACK(on_holdings_filter_changed), st);
    gtk_box_append(GTK_BOX(left), h_card);

    st->passages_card = make_card();
    st->passages_header = GTK_LABEL(gtk_label_new("Passage Matches"));
    gtk_label_set_xalign(st->passages_header, 0.0f);
    gtk_widget_add_css_class(GTK_WIDGET(st->passages_header), "heading");
    gtk_box_append(GTK_BOX(st->passages_card), GTK_WIDGET(st->passages_header));
    GtkWidget *p_scroll = gtk_scrolled_window_new();
    gtk_widget_set_size_request(p_scroll, -1, 160);
    st->passages_list = GTK_LIST_BOX(gtk_list_box_new());
    g_signal_connect(st->passages_list, "row-activated", G_CALLBACK(on_passage_activated), st);
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(p_scroll), GTK_WIDGET(st->passages_list));
    gtk_box_append(GTK_BOX(st->passages_card), p_scroll);
    gtk_widget_set_visible(st->passages_card, FALSE);
    gtk_box_append(GTK_BOX(left), st->passages_card);

    GtkWidget *detail = make_card();
    gtk_widget_set_size_request(detail, 280, -1);
    st->cover_picture = GTK_PICTURE(gtk_picture_new());
    gtk_widget_set_size_request(GTK_WIDGET(st->cover_picture), -1, 220);
    gtk_widget_set_visible(GTK_WIDGET(st->cover_picture), FALSE);
    st->detail_title = GTK_LABEL(gtk_label_new("Select a holding"));
    gtk_label_set_xalign(st->detail_title, 0.0f);
    gtk_label_set_wrap(st->detail_title, TRUE);
    gtk_widget_add_css_class(GTK_WIDGET(st->detail_title), "title-3");
    st->detail_meta = GTK_LABEL(gtk_label_new(""));
    gtk_label_set_xalign(st->detail_meta, 0.0f);
    gtk_label_set_wrap(st->detail_meta, TRUE);
    st->detail_id = GTK_LABEL(gtk_label_new(""));
    gtk_label_set_xalign(st->detail_id, 0.0f);
    gtk_label_set_wrap(st->detail_id, TRUE);
    gtk_label_set_selectable(st->detail_id, TRUE);
    gtk_widget_add_css_class(GTK_WIDGET(st->detail_id), "nemalo-muted");

    st->read_holding_button = GTK_BUTTON(gtk_button_new_with_label("Open in Reader"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->read_holding_button), FALSE);
    g_signal_connect(st->read_holding_button, "clicked", G_CALLBACK(on_read_selected_holding), st);
    st->open_external_button = GTK_BUTTON(gtk_button_new_with_label("Open Verified Copy Externally"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->open_external_button), FALSE);
    g_signal_connect(st->open_external_button, "clicked", G_CALLBACK(on_open_external), st);
    st->export_verified_button = GTK_BUTTON(gtk_button_new_with_label("Export Verified Copy..."));
    gtk_widget_set_sensitive(GTK_WIDGET(st->export_verified_button), FALSE);
    g_signal_connect(st->export_verified_button, "clicked", G_CALLBACK(on_export_verified), st);

    st->verify_package_check = GTK_CHECK_BUTTON(gtk_check_button_new_with_label("Verify Package"));
    const char *cite_formats[] = {"CSL-JSON", "BibTeX", "RIS", "Summary", NULL};
    st->citation_format_dropdown = GTK_DROP_DOWN(gtk_drop_down_new_from_strings(cite_formats));
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->citation_format_dropdown), GTK_ACCESSIBLE_PROPERTY_LABEL, "Citation format", -1);
    st->copy_citation_button = GTK_BUTTON(gtk_button_new_with_label("Copy Citation"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->copy_citation_button), FALSE);
    g_signal_connect(st->copy_citation_button, "clicked", G_CALLBACK(on_copy_selected_citation), st);

    st->detail_accessibility_label = GTK_LABEL(gtk_label_new(""));
    gtk_label_set_xalign(st->detail_accessibility_label, 0.0f);
    gtk_label_set_wrap(st->detail_accessibility_label, TRUE);
    gtk_widget_add_css_class(GTK_WIDGET(st->detail_accessibility_label), "nemalo-muted");
    gtk_widget_set_visible(GTK_WIDGET(st->detail_accessibility_label), FALSE);

    gtk_box_append(GTK_BOX(detail), GTK_WIDGET(st->cover_picture));
    gtk_box_append(GTK_BOX(detail), GTK_WIDGET(st->detail_title));
    gtk_box_append(GTK_BOX(detail), GTK_WIDGET(st->detail_meta));
    gtk_box_append(GTK_BOX(detail), GTK_WIDGET(st->detail_id));
    gtk_box_append(GTK_BOX(detail), GTK_WIDGET(st->read_holding_button));
    gtk_box_append(GTK_BOX(detail), GTK_WIDGET(st->open_external_button));
    gtk_box_append(GTK_BOX(detail), GTK_WIDGET(st->export_verified_button));
    gtk_box_append(GTK_BOX(detail), GTK_WIDGET(st->verify_package_check));
    gtk_box_append(GTK_BOX(detail), GTK_WIDGET(st->citation_format_dropdown));
    gtk_box_append(GTK_BOX(detail), GTK_WIDGET(st->copy_citation_button));
    gtk_box_append(GTK_BOX(detail), GTK_WIDGET(st->detail_accessibility_label));

    gtk_box_append(GTK_BOX(cols), left);
    gtk_box_append(GTK_BOX(cols), detail);
    gtk_box_append(GTK_BOX(root), cols);
    return root;
}

static GtkWidget *build_reader_page(NemaloAppState *st) {
    GtkWidget *root = gtk_box_new(GTK_ORIENTATION_VERTICAL, 12);
    gtk_widget_set_margin_top(root, 18);
    gtk_widget_set_margin_bottom(root, 18);
    gtk_widget_set_margin_start(root, 20);
    gtk_widget_set_margin_end(root, 20);

    GtkWidget *toolbar = make_card();
    GtkWidget *row1 = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->prev_chapter_button = GTK_BUTTON(gtk_button_new_with_label("Prev Ch"));
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->prev_chapter_button), GTK_ACCESSIBLE_PROPERTY_LABEL, "Previous chapter", -1);
    gtk_widget_set_sensitive(GTK_WIDGET(st->prev_chapter_button), FALSE);
    g_signal_connect(st->prev_chapter_button, "clicked", G_CALLBACK(on_prev_chapter), st);

    st->unit_dropdown = GTK_DROP_DOWN(gtk_drop_down_new(NULL, NULL));
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->unit_dropdown), GTK_ACCESSIBLE_PROPERTY_LABEL, "Chapter or section", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->unit_dropdown), TRUE);
    g_signal_connect(st->unit_dropdown, "notify::selected", G_CALLBACK(on_unit_changed), st);

    st->next_chapter_button = GTK_BUTTON(gtk_button_new_with_label("Next Ch"));
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->next_chapter_button), GTK_ACCESSIBLE_PROPERTY_LABEL, "Next chapter", -1);
    gtk_widget_set_sensitive(GTK_WIDGET(st->next_chapter_button), FALSE);
    g_signal_connect(st->next_chapter_button, "clicked", G_CALLBACK(on_next_chapter), st);

    const char *modes[] = {"Pages", "Guided Highlight", "Speed RSVP", "Read Aloud", NULL};
    st->mode_dropdown = GTK_DROP_DOWN(gtk_drop_down_new_from_strings(modes));
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->mode_dropdown), GTK_ACCESSIBLE_PROPERTY_LABEL, "Reading mode", -1);
    g_signal_connect(st->mode_dropdown, "notify::selected", G_CALLBACK(on_mode_changed), st);

    GtkWidget *find_btn = gtk_button_new_with_label("Find");
    g_signal_connect(find_btn, "clicked", G_CALLBACK(on_toggle_find_bar), st);
    GtkWidget *bm_btn = gtk_button_new_with_label("Bookmark");
    st->bookmark_button = bm_btn;
    g_signal_connect(bm_btn, "clicked", G_CALLBACK(on_save_bookmark), st);
    GtkWidget *cite_btn = gtk_button_new_with_label("Cite");
    g_signal_connect(cite_btn, "clicked", G_CALLBACK(on_copy_reader_citation), st);
    st->focus_button = GTK_BUTTON(gtk_button_new_with_label("Focus"));
    g_signal_connect(st->focus_button, "clicked", G_CALLBACK(on_toggle_focus), st);

    gtk_box_append(GTK_BOX(row1), GTK_WIDGET(st->prev_chapter_button));
    gtk_box_append(GTK_BOX(row1), GTK_WIDGET(st->unit_dropdown));
    gtk_box_append(GTK_BOX(row1), GTK_WIDGET(st->next_chapter_button));
    gtk_box_append(GTK_BOX(row1), GTK_WIDGET(st->mode_dropdown));
    gtk_box_append(GTK_BOX(row1), find_btn);
    gtk_box_append(GTK_BOX(row1), bm_btn);
    gtk_box_append(GTK_BOX(row1), cite_btn);
    gtk_box_append(GTK_BOX(row1), GTK_WIDGET(st->focus_button));
    gtk_box_append(GTK_BOX(toolbar), row1);

    GtkWidget *row2 = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 6);
    st->play_pause_button = GTK_BUTTON(gtk_button_new_with_label("Play"));
    g_signal_connect(st->play_pause_button, "clicked", G_CALLBACK(on_play_pause), st);
    GtkWidget *prev_btn = gtk_button_new_with_label("Prev Sentence");
    g_signal_connect(prev_btn, "clicked", G_CALLBACK(on_prev_sentence), st);
    GtkWidget *next_btn = gtk_button_new_with_label("Next Sentence");
    g_signal_connect(next_btn, "clicked", G_CALLBACK(on_next_sentence), st);

    st->rate_label = GTK_LABEL(gtk_label_new("250 WPM"));
    const char *measures[] = {"Narrow (560)", "Standard (680)", "Wide (820)", NULL};
    st->measure_dropdown = GTK_DROP_DOWN(gtk_drop_down_new_from_strings(measures));
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->measure_dropdown), GTK_ACCESSIBLE_PROPERTY_LABEL, "Column measure", -1);
    st->suppress_measure_signal = true;
    gtk_drop_down_set_selected(st->measure_dropdown, (guint)st->measure_index);
    st->suppress_measure_signal = false;
    g_signal_connect(st->measure_dropdown, "notify::selected", G_CALLBACK(on_measure_changed), st);

    st->bookmark_note_entry = GTK_ENTRY(gtk_entry_new());
    g_signal_connect(st->bookmark_note_entry, "changed", G_CALLBACK(on_bookmark_draft_changed), st);
    gtk_entry_set_placeholder_text(st->bookmark_note_entry, "Optional bookmark note...");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->bookmark_note_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Optional bookmark note", -1);
    gtk_widget_set_size_request(GTK_WIDGET(st->bookmark_note_entry), 160, -1);

    st->reader_notice_label = GTK_LABEL(gtk_label_new(""));
    gtk_widget_add_css_class(GTK_WIDGET(st->reader_notice_label), "nemalo-accent");

    gtk_box_append(GTK_BOX(row2), GTK_WIDGET(st->play_pause_button));
    gtk_box_append(GTK_BOX(row2), prev_btn);
    gtk_box_append(GTK_BOX(row2), next_btn);
    gtk_box_append(GTK_BOX(row2), make_rate_button("-25", -NEMALO_COARSE_STEP, "Decrease reading rate by 25 WPM", st));
    gtk_box_append(GTK_BOX(row2), make_rate_button("-10", -NEMALO_FINE_STEP, "Decrease reading rate by 10 WPM", st));
    gtk_box_append(GTK_BOX(row2), GTK_WIDGET(st->rate_label));
    gtk_box_append(GTK_BOX(row2), make_rate_button("+10", NEMALO_FINE_STEP, "Increase reading rate by 10 WPM", st));
    gtk_box_append(GTK_BOX(row2), make_rate_button("+25", NEMALO_COARSE_STEP, "Increase reading rate by 25 WPM", st));
    gtk_box_append(GTK_BOX(row2), make_font_button("A-", -2, "Decrease font size", st));
    gtk_box_append(GTK_BOX(row2), make_font_button("A+", 2, "Increase font size", st));
    gtk_box_append(GTK_BOX(row2), GTK_WIDGET(st->measure_dropdown));
    gtk_box_append(GTK_BOX(row2), GTK_WIDGET(st->bookmark_note_entry));
    gtk_box_append(GTK_BOX(row2), GTK_WIDGET(st->reader_notice_label));
    gtk_box_append(GTK_BOX(toolbar), row2);
    st->bookmark_reason = GTK_LABEL(gtk_label_new(""));
    gtk_label_set_wrap(st->bookmark_reason, TRUE);
    gtk_box_append(GTK_BOX(toolbar), GTK_WIDGET(st->bookmark_reason));
    gtk_box_append(GTK_BOX(root), toolbar);

    /* Inline Find-in-Book bar (Ctrl+F) */
    st->find_bar_card = make_card();
    GtkWidget *f_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->find_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->find_entry, "Find exact case-sensitive text in this book...");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->find_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Find exact case-sensitive text in book", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->find_entry), TRUE);
    g_signal_connect(st->find_entry, "activate", G_CALLBACK(on_find_entry_activate), st);
    GtkWidget *loc_btn = gtk_button_new_with_label("Locate");
    g_signal_connect(loc_btn, "clicked", G_CALLBACK(on_run_find_in_book), st);
    st->prev_match_button = GTK_BUTTON(gtk_button_new_with_label("Prev Match"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->prev_match_button), FALSE);
    g_signal_connect(st->prev_match_button, "clicked", G_CALLBACK(on_prev_match), st);
    st->next_match_button = GTK_BUTTON(gtk_button_new_with_label("Next Match"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->next_match_button), FALSE);
    g_signal_connect(st->next_match_button, "clicked", G_CALLBACK(on_next_match), st);
    st->find_status_label = GTK_LABEL(gtk_label_new(""));
    gtk_widget_add_css_class(GTK_WIDGET(st->find_status_label), "nemalo-muted");
    GtkWidget *close_find = gtk_button_new_with_label("Close");
    g_signal_connect(close_find, "clicked", G_CALLBACK(on_close_find_bar), st);
    gtk_box_append(GTK_BOX(f_row), GTK_WIDGET(st->find_entry));
    gtk_box_append(GTK_BOX(f_row), loc_btn);
    gtk_box_append(GTK_BOX(f_row), GTK_WIDGET(st->prev_match_button));
    gtk_box_append(GTK_BOX(f_row), GTK_WIDGET(st->next_match_button));
    gtk_box_append(GTK_BOX(f_row), GTK_WIDGET(st->find_status_label));
    gtk_box_append(GTK_BOX(f_row), close_find);
    gtk_box_append(GTK_BOX(st->find_bar_card), f_row);
    gtk_widget_set_visible(st->find_bar_card, FALSE);
    gtk_box_append(GTK_BOX(root), st->find_bar_card);

    /* Prose surface */
    st->prose_scroll = gtk_scrolled_window_new();
    gtk_widget_set_vexpand(st->prose_scroll, TRUE);
    st->prose_column = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    gtk_widget_set_halign(st->prose_column, GTK_ALIGN_CENTER);
    gtk_widget_set_size_request(st->prose_column, st->measure_px, -1);
    gtk_widget_set_margin_top(st->prose_column, 20);
    gtk_widget_set_margin_bottom(st->prose_column, 20);

    st->prose_view = GTK_TEXT_VIEW(gtk_text_view_new());
    gtk_text_view_set_editable(st->prose_view, FALSE);
    gtk_text_view_set_cursor_visible(st->prose_view, FALSE);
    gtk_text_view_set_wrap_mode(st->prose_view, GTK_WRAP_WORD_CHAR);
    gtk_text_view_set_pixels_inside_wrap(st->prose_view, 10);
    gtk_text_view_set_pixels_below_lines(st->prose_view, 8);
    gtk_widget_add_css_class(GTK_WIDGET(st->prose_view), "nemalo-prose");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->prose_view), GTK_ACCESSIBLE_PROPERTY_LABEL, "Book text surface", -1);
    gtk_box_append(GTK_BOX(st->prose_column), GTK_WIDGET(st->prose_view));
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(st->prose_scroll), st->prose_column);
    gtk_box_append(GTK_BOX(root), st->prose_scroll);

    /* Pixel-Pinned True-Center RSVP focal stage */
    st->rsvp_stage = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    gtk_widget_set_vexpand(st->rsvp_stage, TRUE);
    gtk_widget_set_valign(st->rsvp_stage, GTK_ALIGN_CENTER);
    gtk_widget_set_halign(st->rsvp_stage, GTK_ALIGN_CENTER);

    GtkWidget *rsvp_card = gtk_box_new(GTK_ORIENTATION_VERTICAL, 16);
    gtk_widget_set_size_request(rsvp_card, 680, -1);
    gtk_widget_add_css_class(rsvp_card, "nemalo-rsvp-card");

    GtkWidget *g_top = g_object_new(GTK_TYPE_LABEL, "label", "|", "accessible-role", GTK_ACCESSIBLE_ROLE_PRESENTATION, NULL);
    gtk_widget_add_css_class(g_top, "nemalo-muted");

    GtkWidget *word_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 0);
    st->rsvp_word_row = word_row;
    gtk_widget_set_hexpand(word_row, TRUE);
    gtk_accessible_update_property(GTK_ACCESSIBLE(word_row), GTK_ACCESSIBLE_PROPERTY_LABEL, "Current RSVP word: Paused", -1);
    st->rsvp_before_label = GTK_LABEL(g_object_new(GTK_TYPE_LABEL, "label", "", "accessible-role", GTK_ACCESSIBLE_ROLE_PRESENTATION, NULL));
    gtk_label_set_xalign(st->rsvp_before_label, 1.0f);
    gtk_widget_set_hexpand(GTK_WIDGET(st->rsvp_before_label), TRUE);

    st->rsvp_focus_label = GTK_LABEL(g_object_new(GTK_TYPE_LABEL, "label", "Paused", "accessible-role", GTK_ACCESSIBLE_ROLE_PRESENTATION, NULL));
    gtk_label_set_xalign(st->rsvp_focus_label, 0.5f);

    st->rsvp_after_label = GTK_LABEL(g_object_new(GTK_TYPE_LABEL, "label", "", "accessible-role", GTK_ACCESSIBLE_ROLE_PRESENTATION, NULL));
    gtk_label_set_xalign(st->rsvp_after_label, 0.0f);
    gtk_widget_set_hexpand(GTK_WIDGET(st->rsvp_after_label), TRUE);

    /* Identical horizontal wing size pins the focal character at exact x = 50%. */
    st->rsvp_wing_group = gtk_size_group_new(GTK_SIZE_GROUP_HORIZONTAL);
    gtk_size_group_add_widget(st->rsvp_wing_group, GTK_WIDGET(st->rsvp_before_label));
    gtk_size_group_add_widget(st->rsvp_wing_group, GTK_WIDGET(st->rsvp_after_label));

    gtk_box_append(GTK_BOX(word_row), GTK_WIDGET(st->rsvp_before_label));
    gtk_box_append(GTK_BOX(word_row), GTK_WIDGET(st->rsvp_focus_label));
    gtk_box_append(GTK_BOX(word_row), GTK_WIDGET(st->rsvp_after_label));

    GtkWidget *g_bot = g_object_new(GTK_TYPE_LABEL, "label", "|", "accessible-role", GTK_ACCESSIBLE_ROLE_PRESENTATION, NULL);
    gtk_widget_add_css_class(g_bot, "nemalo-muted");
    st->rsvp_hint_label = GTK_LABEL(gtk_label_new("Press Play to resume with a gentle 4-word ramp-up."));
    gtk_widget_add_css_class(GTK_WIDGET(st->rsvp_hint_label), "nemalo-muted");

    gtk_box_append(GTK_BOX(rsvp_card), g_top);
    gtk_box_append(GTK_BOX(rsvp_card), word_row);
    gtk_box_append(GTK_BOX(rsvp_card), g_bot);
    gtk_box_append(GTK_BOX(rsvp_card), GTK_WIDGET(st->rsvp_hint_label));
    gtk_box_append(GTK_BOX(st->rsvp_stage), rsvp_card);
    gtk_widget_set_visible(st->rsvp_stage, FALSE);
    gtk_box_append(GTK_BOX(root), st->rsvp_stage);

    /* Footer */
    GtkWidget *foot = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
    st->reader_footer_label = GTK_LABEL(gtk_label_new("Open a holding from Library to start reading."));
    gtk_label_set_xalign(st->reader_footer_label, 0.0f);
    gtk_widget_set_hexpand(GTK_WIDGET(st->reader_footer_label), TRUE);
    gtk_widget_add_css_class(GTK_WIDGET(st->reader_footer_label), "nemalo-muted");
    st->next_chunk_button = GTK_BUTTON(gtk_button_new_with_label("Load Next Chunk"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->next_chunk_button), FALSE);
    g_signal_connect(st->next_chunk_button, "clicked", G_CALLBACK(on_next_chunk), st);
    gtk_box_append(GTK_BOX(foot), GTK_WIDGET(st->reader_footer_label));
    gtk_box_append(GTK_BOX(foot), GTK_WIDGET(st->next_chunk_button));
    gtk_box_append(GTK_BOX(root), foot);
    return root;
}

static GtkWidget *build_discover_page(NemaloAppState *st) {
    GtkWidget *scroll = gtk_scrolled_window_new();
    GtkWidget *outer = gtk_box_new(GTK_ORIENTATION_VERTICAL, 16);
    gtk_widget_set_margin_top(outer, 24);
    gtk_widget_set_margin_bottom(outer, 24);
    gtk_widget_set_margin_start(outer, 24);
    gtk_widget_set_margin_end(outer, 24);

    /* Local intake card */
    GtkWidget *in_card = make_card();
    GtkWidget *in_h = gtk_label_new("Local File Intake (Offline, Preview First)");
    gtk_label_set_xalign(GTK_LABEL(in_h), 0.0f);
    gtk_widget_add_css_class(in_h, "heading");
    gtk_box_append(GTK_BOX(in_card), in_h);

    GtkWidget *in_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->import_source_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->import_source_entry, "Select a local EPUB, PDF, MP3, M4B, M4A file or intake packet directory...");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->import_source_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Local book file or intake packet path", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->import_source_entry), TRUE);
    g_signal_connect(st->import_source_entry, "changed", G_CALLBACK(on_import_source_changed), st);
    GtkWidget *pick_btn = gtk_button_new_with_label("Pick File...");
    g_signal_connect(pick_btn, "clicked", G_CALLBACK(on_pick_import_file), st);
    GtkWidget *prev_btn = gtk_button_new_with_label("Preview Plan");
    g_signal_connect(prev_btn, "clicked", G_CALLBACK(on_preview_import), st);
    st->apply_import_button = GTK_BUTTON(gtk_button_new_with_label("Apply Plan"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->apply_import_button), FALSE);
    g_signal_connect(st->apply_import_button, "clicked", G_CALLBACK(on_apply_import), st);
    gtk_box_append(GTK_BOX(in_row), GTK_WIDGET(st->import_source_entry));
    gtk_box_append(GTK_BOX(in_row), pick_btn);
    gtk_box_append(GTK_BOX(in_row), prev_btn);
    gtk_box_append(GTK_BOX(in_row), GTK_WIDGET(st->apply_import_button));
    gtk_box_append(GTK_BOX(in_card), in_row);

    st->import_preview_label = GTK_LABEL(gtk_label_new(""));
    gtk_label_set_xalign(st->import_preview_label, 0.0f);
    gtk_label_set_wrap(st->import_preview_label, TRUE);
    gtk_box_append(GTK_BOX(in_card), GTK_WIDGET(st->import_preview_label));
    gtk_box_append(GTK_BOX(outer), in_card);

    /* Network discovery & evaluation card */
    GtkWidget *net_card = make_card();
    GtkWidget *net_hdr = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
    GtkWidget *net_t = gtk_label_new("Catalog Discovery & Evaluation (network off until toggled)");
    gtk_label_set_xalign(GTK_LABEL(net_t), 0.0f);
    gtk_widget_set_hexpand(net_t, TRUE);
    gtk_widget_add_css_class(net_t, "heading");
    GtkWidget *net_lbl = gtk_label_new("Allow Network");
    st->network_switch = GTK_SWITCH(gtk_switch_new());
    gtk_accessible_update_relation(GTK_ACCESSIBLE(st->network_switch), GTK_ACCESSIBLE_RELATION_LABELLED_BY, GTK_ACCESSIBLE(net_lbl), NULL, -1);
    g_signal_connect(st->network_switch, "state-set", G_CALLBACK(on_network_switch_set), st);
    gtk_box_append(GTK_BOX(net_hdr), net_t);
    gtk_box_append(GTK_BOX(net_hdr), net_lbl);
    gtk_box_append(GTK_BOX(net_hdr), GTK_WIDGET(st->network_switch));
    gtk_box_append(GTK_BOX(net_card), net_hdr);

    GtkWidget *s_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    const char *labels[] = {"Open Library", "Internet Archive", "OpenAlex", "LibriVox", "Europe PMC", "Project Gutenberg", NULL};
    st->discover_source_dropdown = GTK_DROP_DOWN(gtk_drop_down_new_from_strings(labels));
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->discover_source_dropdown), GTK_ACCESSIBLE_PROPERTY_LABEL, "Discovery catalog source", -1);
    st->discover_query_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->discover_query_entry, "Search title, author, or topic...");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->discover_query_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Catalog search query", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->discover_query_entry), TRUE);
    g_signal_connect(st->discover_query_entry, "activate", G_CALLBACK(on_discover_query_activate), st);
    GtkWidget *s_btn = gtk_button_new_with_label("Search");
    g_signal_connect(s_btn, "clicked", G_CALLBACK(on_discover_search), st);
    gtk_box_append(GTK_BOX(s_row), GTK_WIDGET(st->discover_source_dropdown));
    gtk_box_append(GTK_BOX(s_row), GTK_WIDGET(st->discover_query_entry));
    gtk_box_append(GTK_BOX(s_row), s_btn);
    gtk_box_append(GTK_BOX(net_card), s_row);

    st->discover_results_list = GTK_LIST_BOX(gtk_list_box_new());
    g_signal_connect(st->discover_results_list, "row-selected", G_CALLBACK(on_discover_result_selected), st);
    gtk_box_append(GTK_BOX(net_card), GTK_WIDGET(st->discover_results_list));

    GtkWidget *eval_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->evaluate_id_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->evaluate_id_entry, "Source ID to evaluate (e.g. archive:..., openlibrary:OL...W, gutenberg:1342, arxiv:..., oapen:...)");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->evaluate_id_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Source ID to evaluate", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->evaluate_id_entry), TRUE);
    g_signal_connect(st->evaluate_id_entry, "activate", G_CALLBACK(on_evaluate_id_activate), st);
    GtkWidget *eval_btn = gtk_button_new_with_label("Evaluate Source");
    g_signal_connect(eval_btn, "clicked", G_CALLBACK(on_evaluate_source), st);
    gtk_box_append(GTK_BOX(eval_row), GTK_WIDGET(st->evaluate_id_entry));
    gtk_box_append(GTK_BOX(eval_row), eval_btn);
    gtk_box_append(GTK_BOX(net_card), eval_row);

    st->evaluation_summary_label = GTK_LABEL(gtk_label_new(""));
    gtk_label_set_xalign(st->evaluation_summary_label, 0.0f);
    gtk_label_set_wrap(st->evaluation_summary_label, TRUE);
    gtk_box_append(GTK_BOX(net_card), GTK_WIDGET(st->evaluation_summary_label));

    st->editions_list = GTK_LIST_BOX(gtk_list_box_new());
    g_signal_connect(st->editions_list, "row-activated", G_CALLBACK(on_edition_activated), st);
    gtk_widget_set_visible(GTK_WIDGET(st->editions_list), FALSE);
    gtk_box_append(GTK_BOX(net_card), GTK_WIDGET(st->editions_list));

    st->offered_files_list = GTK_LIST_BOX(gtk_list_box_new());
    g_signal_connect(st->offered_files_list, "row-selected", G_CALLBACK(on_offered_file_selected), st);
    gtk_widget_set_visible(GTK_WIDGET(st->offered_files_list), FALSE);
    gtk_box_append(GTK_BOX(net_card), GTK_WIDGET(st->offered_files_list));

    st->acquire_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->acquire_output_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->acquire_output_entry, "Explicit intake destination folder...");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->acquire_output_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Explicit intake destination folder", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->acquire_output_entry), TRUE);
    GtkWidget *acq_pick = gtk_button_new_with_label("Pick Folder...");
    g_signal_connect(acq_pick, "clicked", G_CALLBACK(on_pick_acquire_folder), st);
    st->acquire_file_button = GTK_BUTTON(gtk_button_new_with_label("Acquire Selected File"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->acquire_file_button), FALSE);
    g_signal_connect(st->acquire_file_button, "clicked", G_CALLBACK(on_acquire_selected_file), st);
    gtk_box_append(GTK_BOX(st->acquire_row), GTK_WIDGET(st->acquire_output_entry));
    gtk_box_append(GTK_BOX(st->acquire_row), acq_pick);
    gtk_box_append(GTK_BOX(st->acquire_row), GTK_WIDGET(st->acquire_file_button));
    gtk_widget_set_visible(st->acquire_row, FALSE);
    gtk_box_append(GTK_BOX(net_card), st->acquire_row);

    gtk_box_append(GTK_BOX(outer), net_card);
    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(scroll), outer);
    return scroll;
}

static GtkWidget *build_lists_page(NemaloAppState *st) {
    GtkWidget *scroll = gtk_scrolled_window_new();
    GtkWidget *outer = gtk_box_new(GTK_ORIENTATION_VERTICAL, 16);
    gtk_widget_set_margin_top(outer, 24);
    gtk_widget_set_margin_bottom(outer, 24);
    gtk_widget_set_margin_start(outer, 24);
    gtk_widget_set_margin_end(outer, 24);

    /* Reading list card */
    GtkWidget *rl_card = make_card();
    GtkWidget *rl_hdr = gtk_label_new("Reading List (External Handoffs & Local Holding Pointers)");
    gtk_label_set_xalign(GTK_LABEL(rl_hdr), 0.0f);
    gtk_widget_add_css_class(rl_hdr, "heading");
    gtk_box_append(GTK_BOX(rl_card), rl_hdr);

    GtkWidget *rl_path_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->reading_list_path_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->reading_list_path_entry, "External reading list JSON path...");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->reading_list_path_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "External reading list JSON path", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->reading_list_path_entry), TRUE);
    g_signal_connect(st->reading_list_path_entry, "changed", G_CALLBACK(on_reading_list_path_changed), st);
    GtkWidget *rl_refresh_btn = gtk_button_new_with_label("Refresh List");
    g_signal_connect(rl_refresh_btn, "clicked", G_CALLBACK(on_reading_list_refresh), st);
    gtk_box_append(GTK_BOX(rl_path_row), GTK_WIDGET(st->reading_list_path_entry));
    gtk_box_append(GTK_BOX(rl_path_row), rl_refresh_btn);
    gtk_box_append(GTK_BOX(rl_card), rl_path_row);

    GtkWidget *rl_add_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->rl_title_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->rl_title_entry, "Title...");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->rl_title_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Reading list item title", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->rl_title_entry), TRUE);
    const char *rl_providers[] = {"Libby", "Palace", "Library Catalog", NULL};
    st->rl_provider_dropdown = GTK_DROP_DOWN(gtk_drop_down_new_from_strings(rl_providers));
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->rl_provider_dropdown), GTK_ACCESSIBLE_PROPERTY_LABEL, "External reading list provider", -1);
    st->rl_url_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->rl_url_entry, "Explicit external URL...");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->rl_url_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Explicit external reading list URL", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->rl_url_entry), TRUE);
    GtkWidget *rl_add_btn = gtk_button_new_with_label("Add External");
    g_signal_connect(rl_add_btn, "clicked", G_CALLBACK(on_reading_list_add), st);
    GtkWidget *rl_hold_btn = gtk_button_new_with_label("Add Selected Holding");
    g_signal_connect(rl_hold_btn, "clicked", G_CALLBACK(on_reading_list_add_holding), st);
    gtk_box_append(GTK_BOX(rl_add_row), GTK_WIDGET(st->rl_title_entry));
    gtk_box_append(GTK_BOX(rl_add_row), GTK_WIDGET(st->rl_provider_dropdown));
    gtk_box_append(GTK_BOX(rl_add_row), GTK_WIDGET(st->rl_url_entry));
    gtk_box_append(GTK_BOX(rl_add_row), rl_add_btn);
    gtk_box_append(GTK_BOX(rl_add_row), rl_hold_btn);
    gtk_box_append(GTK_BOX(rl_card), rl_add_row);

    st->reading_list_box = GTK_LIST_BOX(gtk_list_box_new());
    g_signal_connect(st->reading_list_box, "row-selected", G_CALLBACK(on_reading_list_row_selected), st);
    gtk_box_append(GTK_BOX(rl_card), GTK_WIDGET(st->reading_list_box));

    GtkWidget *rl_act_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->rl_preview_open_btn = GTK_BUTTON(gtk_button_new_with_label("Preview Open"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->rl_preview_open_btn), FALSE);
    g_signal_connect(st->rl_preview_open_btn, "clicked", G_CALLBACK(on_reading_list_preview_open), st);
    st->rl_confirm_open_btn = GTK_BUTTON(gtk_button_new_with_label("Confirm Open"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->rl_confirm_open_btn), FALSE);
    g_signal_connect(st->rl_confirm_open_btn, "clicked", G_CALLBACK(on_reading_list_confirm_open), st);
    st->rl_remove_btn = GTK_BUTTON(gtk_button_new_with_label("Remove Selected"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->rl_remove_btn), FALSE);
    g_signal_connect(st->rl_remove_btn, "clicked", G_CALLBACK(on_reading_list_remove), st);
    gtk_box_append(GTK_BOX(rl_act_row), GTK_WIDGET(st->rl_preview_open_btn));
    gtk_box_append(GTK_BOX(rl_act_row), GTK_WIDGET(st->rl_confirm_open_btn));
    gtk_box_append(GTK_BOX(rl_act_row), GTK_WIDGET(st->rl_remove_btn));
    gtk_box_append(GTK_BOX(rl_card), rl_act_row);

    st->rl_open_preview_label = GTK_LABEL(gtk_label_new("Select a saved item to preview opening or remove it."));
    gtk_label_set_xalign(st->rl_open_preview_label, 0.0f);
    gtk_label_set_wrap(st->rl_open_preview_label, TRUE);
    gtk_widget_add_css_class(GTK_WIDGET(st->rl_open_preview_label), "nemalo-muted");
    gtk_box_append(GTK_BOX(rl_card), GTK_WIDGET(st->rl_open_preview_label));
    gtk_box_append(GTK_BOX(outer), rl_card);

    /* Reading notes import & batches card */
    GtkWidget *notes_card = make_card();
    GtkWidget *notes_hdr = gtk_label_new("Reading Notes Store (Libby / KOReader / Portable JSON)");
    gtk_label_set_xalign(GTK_LABEL(notes_hdr), 0.0f);
    gtk_widget_add_css_class(notes_hdr, "heading");
    gtk_box_append(GTK_BOX(notes_card), notes_hdr);

    GtkWidget *n_path_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->notes_store_path_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->notes_store_path_entry, "External notes store JSON path...");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->notes_store_path_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "External reading notes store JSON path", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->notes_store_path_entry), TRUE);
    g_signal_connect(st->notes_store_path_entry, "changed", G_CALLBACK(on_notes_store_path_changed), st);
    GtkWidget *n_refresh_btn = gtk_button_new_with_label("Refresh Batches");
    g_signal_connect(n_refresh_btn, "clicked", G_CALLBACK(on_notes_refresh), st);
    gtk_box_append(GTK_BOX(n_path_row), GTK_WIDGET(st->notes_store_path_entry));
    gtk_box_append(GTK_BOX(n_path_row), n_refresh_btn);
    gtk_box_append(GTK_BOX(notes_card), n_path_row);

    GtkWidget *n_in_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->notes_input_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->notes_input_entry, "Exported Libby Reading Journey JSON, KOReader JSON, or portable JSON...");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->notes_input_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Reading notes export file path", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->notes_input_entry), TRUE);
    g_signal_connect(st->notes_input_entry, "changed", G_CALLBACK(on_notes_input_changed), st);
    GtkWidget *n_pick_btn = gtk_button_new_with_label("Pick File...");
    g_signal_connect(n_pick_btn, "clicked", G_CALLBACK(on_notes_pick_file), st);
    GtkWidget *n_prev_btn = gtk_button_new_with_label("Preview Import");
    g_signal_connect(n_prev_btn, "clicked", G_CALLBACK(on_notes_preview_import), st);
    st->notes_apply_import_btn = GTK_BUTTON(gtk_button_new_with_label("Apply Import"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->notes_apply_import_btn), FALSE);
    g_signal_connect(st->notes_apply_import_btn, "clicked", G_CALLBACK(on_notes_apply_import), st);
    gtk_box_append(GTK_BOX(n_in_row), GTK_WIDGET(st->notes_input_entry));
    gtk_box_append(GTK_BOX(n_in_row), n_pick_btn);
    gtk_box_append(GTK_BOX(n_in_row), n_prev_btn);
    gtk_box_append(GTK_BOX(n_in_row), GTK_WIDGET(st->notes_apply_import_btn));
    gtk_box_append(GTK_BOX(notes_card), n_in_row);

    st->notes_preview_label = GTK_LABEL(gtk_label_new(""));
    gtk_label_set_xalign(st->notes_preview_label, 0.0f);
    gtk_label_set_wrap(st->notes_preview_label, TRUE);
    gtk_box_append(GTK_BOX(notes_card), GTK_WIDGET(st->notes_preview_label));

    st->notes_batches_box = GTK_LIST_BOX(gtk_list_box_new());
    g_signal_connect(st->notes_batches_box, "row-selected", G_CALLBACK(on_notes_row_selected), st);
    gtk_box_append(GTK_BOX(notes_card), GTK_WIDGET(st->notes_batches_box));

    st->notes_remove_btn = GTK_BUTTON(gtk_button_new_with_label("Remove Selected Batch"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->notes_remove_btn), FALSE);
    g_signal_connect(st->notes_remove_btn, "clicked", G_CALLBACK(on_notes_remove), st);
    gtk_box_append(GTK_BOX(notes_card), GTK_WIDGET(st->notes_remove_btn));
    gtk_box_append(GTK_BOX(outer), notes_card);

    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(scroll), outer);
    return scroll;
}

static GtkWidget *build_health_page(NemaloAppState *st) {
    GtkWidget *scroll = gtk_scrolled_window_new();
    GtkWidget *outer = gtk_box_new(GTK_ORIENTATION_VERTICAL, 16);
    gtk_widget_set_margin_top(outer, 24);
    gtk_widget_set_margin_bottom(outer, 24);
    gtk_widget_set_margin_start(outer, 24);
    gtk_widget_set_margin_end(outer, 24);

    GtkWidget *chk_card = make_card();
    GtkWidget *btns = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
    GtkWidget *chk_btn = gtk_button_new_with_label("Verify Library Integrity");
    g_signal_connect(chk_btn, "clicked", G_CALLBACK(on_run_library_check), st);
    GtkWidget *jobs_btn = gtk_button_new_with_label("Refresh Jobs Snapshot");
    g_signal_connect(jobs_btn, "clicked", G_CALLBACK(on_refresh_jobs), st);
    GtkWidget *diag_btn = gtk_button_new_with_label("Refresh Diagnostics");
    g_signal_connect(diag_btn, "clicked", G_CALLBACK(on_refresh_diagnostics), st);
    gtk_box_append(GTK_BOX(btns), chk_btn);
    gtk_box_append(GTK_BOX(btns), jobs_btn);
    gtk_box_append(GTK_BOX(btns), diag_btn);
    gtk_box_append(GTK_BOX(chk_card), btns);

    st->library_check_label = GTK_LABEL(gtk_label_new("Run an integrity check to verify recorded holdings and cleanups."));
    gtk_label_set_xalign(st->library_check_label, 0.0f);
    gtk_label_set_wrap(st->library_check_label, TRUE);
    gtk_box_append(GTK_BOX(chk_card), GTK_WIDGET(st->library_check_label));
    gtk_box_append(GTK_BOX(outer), chk_card);

    /* Journals & Compaction card */
    GtkWidget *comp_card = make_card();
    GtkWidget *comp_h = gtk_label_new("Journals & Lossless Compaction");
    gtk_label_set_xalign(GTK_LABEL(comp_h), 0.0f);
    gtk_widget_add_css_class(comp_h, "heading");
    gtk_box_append(GTK_BOX(comp_card), comp_h);

    st->journals_list = GTK_LIST_BOX(gtk_list_box_new());
    gtk_box_append(GTK_BOX(comp_card), GTK_WIDGET(st->journals_list));

    GtkWidget *comp_btns = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 10);
    st->preview_compact_button = GTK_BUTTON(gtk_button_new_with_label("Preview Compaction"));
    g_signal_connect(st->preview_compact_button, "clicked", G_CALLBACK(on_preview_compact), st);
    st->apply_compact_button = GTK_BUTTON(gtk_button_new_with_label("Apply Compaction"));
    gtk_widget_set_sensitive(GTK_WIDGET(st->apply_compact_button), FALSE);
    g_signal_connect(st->apply_compact_button, "clicked", G_CALLBACK(on_apply_compact), st);
    gtk_box_append(GTK_BOX(comp_btns), GTK_WIDGET(st->preview_compact_button));
    gtk_box_append(GTK_BOX(comp_btns), GTK_WIDGET(st->apply_compact_button));
    gtk_box_append(GTK_BOX(comp_card), comp_btns);

    st->compact_preview_label = GTK_LABEL(gtk_label_new(""));
    gtk_label_set_xalign(st->compact_preview_label, 0.0f);
    gtk_label_set_wrap(st->compact_preview_label, TRUE);
    gtk_box_append(GTK_BOX(comp_card), GTK_WIDGET(st->compact_preview_label));
    gtk_box_append(GTK_BOX(outer), comp_card);

    /* Evidence Check card */
    GtkWidget *ev_card = make_card();
    GtkWidget *ev_h = gtk_label_new("Evidence Reference Check");
    gtk_label_set_xalign(GTK_LABEL(ev_h), 0.0f);
    gtk_widget_add_css_class(ev_h, "heading");
    gtk_box_append(GTK_BOX(ev_card), ev_h);

    GtkWidget *ev_row = gtk_box_new(GTK_ORIENTATION_HORIZONTAL, 8);
    st->evidence_token_entry = GTK_ENTRY(gtk_entry_new());
    gtk_entry_set_placeholder_text(st->evidence_token_entry, "Paste an evidence reference (v1, v2 or v3)");
    gtk_accessible_update_property(GTK_ACCESSIBLE(st->evidence_token_entry), GTK_ACCESSIBLE_PROPERTY_LABEL, "Evidence reference token", -1);
    gtk_widget_set_hexpand(GTK_WIDGET(st->evidence_token_entry), TRUE);
    GtkWidget *ev_btn = gtk_button_new_with_label("Verify Reference");
    g_signal_connect(ev_btn, "clicked", G_CALLBACK(on_verify_evidence), st);
    gtk_box_append(GTK_BOX(ev_row), GTK_WIDGET(st->evidence_token_entry));
    gtk_box_append(GTK_BOX(ev_row), ev_btn);
    gtk_box_append(GTK_BOX(ev_card), ev_row);

    st->evidence_output_label = GTK_LABEL(gtk_label_new(""));
    gtk_label_set_xalign(st->evidence_output_label, 0.0f);
    gtk_label_set_wrap(st->evidence_output_label, TRUE);
    gtk_label_set_selectable(st->evidence_output_label, TRUE);
    gtk_box_append(GTK_BOX(ev_card), GTK_WIDGET(st->evidence_output_label));
    gtk_box_append(GTK_BOX(outer), ev_card);

    GtkWidget *diag_card = make_card();
    GtkWidget *dh = gtk_label_new("Tool & Security Capabilities");
    gtk_label_set_xalign(GTK_LABEL(dh), 0.0f);
    gtk_widget_add_css_class(dh, "heading");
    gtk_box_append(GTK_BOX(diag_card), dh);
    st->doctor_signatures_label = GTK_LABEL(gtk_label_new("Checking scanner signatures and installed tools..."));
    gtk_label_set_xalign(st->doctor_signatures_label, 0.0f);
    gtk_label_set_wrap(st->doctor_signatures_label, TRUE);
    gtk_widget_add_css_class(GTK_WIDGET(st->doctor_signatures_label), "nemalo-muted");
    gtk_box_append(GTK_BOX(diag_card), GTK_WIDGET(st->doctor_signatures_label));
    st->capabilities_list = GTK_LIST_BOX(gtk_list_box_new());
    gtk_box_append(GTK_BOX(diag_card), GTK_WIDGET(st->capabilities_list));
    gtk_box_append(GTK_BOX(outer), diag_card);

    GtkWidget *j_card = make_card();
    GtkWidget *jh = gtk_label_new("Recorded Jobs");
    gtk_label_set_xalign(GTK_LABEL(jh), 0.0f);
    gtk_widget_add_css_class(jh, "heading");
    gtk_box_append(GTK_BOX(j_card), jh);
    st->jobs_list = GTK_LIST_BOX(gtk_list_box_new());
    gtk_box_append(GTK_BOX(j_card), GTK_WIDGET(st->jobs_list));
    gtk_box_append(GTK_BOX(outer), j_card);

    gtk_scrolled_window_set_child(GTK_SCROLLED_WINDOW(scroll), outer);
    return scroll;
}

GtkWidget *nemalo_window_new(AdwApplication *app) {
    NemaloAppState *st = g_new0(NemaloAppState, 1);
    g_atomic_ref_count_init(&st->ref_count);
    st->window_cancel = g_cancellable_new();
    nemalo_theme_default_spec(&st->theme_spec);
    nemalo_reader_state_init(&st->reader_state);

    NemaloDesktopPrefs prefs;
    nemalo_prefs_load(&prefs, NULL);
    g_strlcpy(st->theme_mode, prefs.theme_mode, sizeof(st->theme_mode));
    st->font_size_pt = prefs.font_size_pt;
    st->measure_index = prefs.measure_index;
    static const int measure_widths[] = {560, 680, 820};
    st->measure_px = measure_widths[CLAMP(prefs.measure_index, 0, 2)];
    nemalo_reader_state_adjust_rate(&st->reader_state, prefs.rate_wpm - NEMALO_DEFAULT_RATE);
    st->library_path = prefs.last_library_path ? g_strdup(prefs.last_library_path) : NULL;
    nemalo_prefs_clear(&prefs);

    st->holdings = g_ptr_array_new_with_free_func(holding_item_free);
    st->bookmark_targets = g_ptr_array_new_with_free_func(jump_target_free);
    st->passage_targets = g_ptr_array_new_with_free_func(jump_target_free);
    st->locate_matches = g_ptr_array_new_with_free_func(jump_target_free);
    st->discover_ids = g_ptr_array_new_with_free_func(g_free);
    st->edition_targets = g_ptr_array_new_with_free_func(g_free);
    st->offered_files = g_ptr_array_new_with_free_func(offered_file_free);
    st->reading_list_ids = g_ptr_array_new_with_free_func(g_free);
    st->notes_batch_ids = g_ptr_array_new_with_free_func(g_free);
    st->selected_bookmark_idx = -1;
    st->selected_offered_idx = -1;
    st->selected_rl_idx = -1;
    st->selected_notes_idx = -1;
    st->locate_idx = -1;
    detect_speech_engine(st);

    st->window = ADW_APPLICATION_WINDOW(adw_application_window_new(GTK_APPLICATION(app)));
    gtk_window_set_title(GTK_WINDOW(st->window), "Nemalo");
    gtk_window_set_default_size(GTK_WINDOW(st->window), 1160, 760);
    g_signal_connect(st->window, "destroy", G_CALLBACK(on_window_destroy), st);

    st->css_provider = gtk_css_provider_new();
    GdkDisplay *display = gdk_display_get_default();
    if (display) {
        gtk_style_context_add_provider_for_display(
            display,
            GTK_STYLE_PROVIDER(st->css_provider),
            GTK_STYLE_PROVIDER_PRIORITY_APPLICATION
        );
    }

    GtkEventController *keys = gtk_event_controller_key_new();
    g_signal_connect(keys, "key-pressed", G_CALLBACK(on_key_pressed), st);
    gtk_widget_add_controller(GTK_WIDGET(st->window), keys);

    AdwStyleManager *style_mgr = adw_style_manager_get_default();
    st->dark_notify_id = g_signal_connect(style_mgr, "notify::dark", G_CALLBACK(on_system_dark_changed), st);

    /* Sidebar */
    GtkWidget *sidebar_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
    GtkWidget *nav_list = gtk_list_box_new();
    st->nav_list = GTK_LIST_BOX(nav_list);
    gtk_widget_add_css_class(nav_list, "navigation-sidebar");
    gtk_widget_set_vexpand(nav_list, TRUE);
    static const char *nav_labels[] = {"Home", "Library", "Reader", "Discover & Intake", "Lists & Notes", "Jobs & Health"};
    for (size_t i = 0; i < G_N_ELEMENTS(nav_labels); i++) {
        GtkWidget *lbl = gtk_label_new(nav_labels[i]);
        gtk_label_set_xalign(GTK_LABEL(lbl), 0.0f);
        gtk_widget_set_margin_top(lbl, 8);
        gtk_widget_set_margin_bottom(lbl, 8);
        gtk_widget_set_margin_start(lbl, 12);
        gtk_list_box_append(GTK_LIST_BOX(nav_list), lbl);
    }
    g_signal_connect(nav_list, "row-selected", G_CALLBACK(on_sidebar_row_selected), st);
    gtk_box_append(GTK_BOX(sidebar_box), nav_list);

    GtkWidget *footer_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 8);
    gtk_widget_set_margin_start(footer_box, 12);
    gtk_widget_set_margin_end(footer_box, 12);
    gtk_widget_set_margin_bottom(footer_box, 12);
    st->theme_button = GTK_BUTTON(gtk_button_new_with_label("Theme: System"));
    g_signal_connect(st->theme_button, "clicked", G_CALLBACK(on_cycle_theme), st);
    st->core_status_label = GTK_LABEL(gtk_label_new("Starting Nemalo core..."));
    gtk_label_set_xalign(st->core_status_label, 0.0f);
    gtk_label_set_wrap(st->core_status_label, TRUE);
    gtk_widget_add_css_class(GTK_WIDGET(st->core_status_label), "nemalo-muted");
    gtk_box_append(GTK_BOX(footer_box), GTK_WIDGET(st->theme_button));
    gtk_box_append(GTK_BOX(footer_box), GTK_WIDGET(st->core_status_label));
    gtk_box_append(GTK_BOX(sidebar_box), footer_box);

    GtkWidget *sidebar_tv = adw_toolbar_view_new();
    adw_toolbar_view_add_top_bar(ADW_TOOLBAR_VIEW(sidebar_tv), adw_header_bar_new());
    adw_toolbar_view_set_content(ADW_TOOLBAR_VIEW(sidebar_tv), sidebar_box);
    AdwNavigationPage *sidebar_page = adw_navigation_page_new(sidebar_tv, "Nemalo");

    /* Content */
    GtkWidget *content_box = gtk_box_new(GTK_ORIENTATION_VERTICAL, 0);
    gtk_widget_add_css_class(content_box, "nemalo-surface");
    st->banner = ADW_BANNER(adw_banner_new(""));
    adw_banner_set_use_markup(st->banner, FALSE);
    adw_banner_set_revealed(st->banner, FALSE);
    gtk_box_append(GTK_BOX(content_box), GTK_WIDGET(st->banner));

    st->content_stack = GTK_STACK(gtk_stack_new());
    gtk_widget_set_vexpand(GTK_WIDGET(st->content_stack), TRUE);
    gtk_stack_add_named(st->content_stack, build_home_page(st), "home");
    gtk_stack_add_named(st->content_stack, build_library_page(st), "library");
    gtk_stack_add_named(st->content_stack, build_reader_page(st), "reader");
    gtk_stack_add_named(st->content_stack, build_discover_page(st), "discover");
    gtk_stack_add_named(st->content_stack, build_lists_page(st), "lists");
    gtk_stack_add_named(st->content_stack, build_health_page(st), "health");
    gtk_box_append(GTK_BOX(content_box), GTK_WIDGET(st->content_stack));

    char *default_rl = g_build_filename(g_get_user_data_dir(), "nemalo", "reading-list.json", NULL);
    gtk_editable_set_text(GTK_EDITABLE(st->reading_list_path_entry), default_rl);
    g_free(default_rl);
    char *default_notes = g_build_filename(g_get_user_data_dir(), "nemalo", "reading-notes.json", NULL);
    gtk_editable_set_text(GTK_EDITABLE(st->notes_store_path_entry), default_notes);
    g_free(default_notes);

    GtkWidget *content_tv = adw_toolbar_view_new();
    adw_toolbar_view_add_top_bar(ADW_TOOLBAR_VIEW(content_tv), adw_header_bar_new());
    adw_toolbar_view_set_content(ADW_TOOLBAR_VIEW(content_tv), content_box);
    AdwNavigationPage *content_page = adw_navigation_page_new(content_tv, "Workspace");

    st->split_view = ADW_NAVIGATION_SPLIT_VIEW(adw_navigation_split_view_new());
    adw_navigation_split_view_set_sidebar(st->split_view, sidebar_page);
    adw_navigation_split_view_set_content(st->split_view, content_page);
    adw_application_window_set_content(st->window, GTK_WIDGET(st->split_view));

    gtk_list_box_select_row(GTK_LIST_BOX(nav_list), gtk_list_box_get_row_at_index(GTK_LIST_BOX(nav_list), 0));
    start_core(st, false);

    return GTK_WIDGET(st->window);
}
