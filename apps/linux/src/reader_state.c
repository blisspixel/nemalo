#include "reader_state.h"

#include <limits.h>
#include <math.h>
#include <string.h>

static const double RAMP_FACTORS[4] = {1.40, 1.25, 1.12, 1.05};

static char *dup_str_member(JsonObject *obj, const char *name) {
    if (!obj || !json_object_has_member(obj, name)) {
        return NULL;
    }
    JsonNode *node = json_object_get_member(obj, name);
    if (!node || !JSON_NODE_HOLDS_VALUE(node) || json_node_get_value_type(node) != G_TYPE_STRING) {
        return NULL;
    }
    const char *s = json_node_get_string(node);
    return s ? g_strdup(s) : NULL;
}

static int64_t int_member(JsonObject *obj, const char *name, int64_t def) {
    if (!obj || !json_object_has_member(obj, name)) {
        return def;
    }
    JsonNode *node = json_object_get_member(obj, name);
    if (!node || !JSON_NODE_HOLDS_VALUE(node) || json_node_get_value_type(node) != G_TYPE_INT64) {
        return def;
    }
    return json_node_get_int(node);
}

static bool bool_member(JsonObject *obj, const char *name, bool def) {
    if (!obj || !json_object_has_member(obj, name)) {
        return def;
    }
    JsonNode *node = json_object_get_member(obj, name);
    if (!node || !JSON_NODE_HOLDS_VALUE(node) || json_node_get_value_type(node) != G_TYPE_BOOLEAN) {
        return def;
    }
    return json_node_get_boolean(node) ? true : false;
}

static JsonObject *array_object_safe(JsonArray *arr, guint idx) {
    if (!arr || idx >= json_array_get_length(arr)) {
        return NULL;
    }
    JsonNode *node = json_array_get_element(arr, idx);
    if (!node || !JSON_NODE_HOLDS_OBJECT(node)) {
        return NULL;
    }
    return json_node_get_object(node);
}

NemaloReaderChunk *nemalo_reader_chunk_from_json(JsonObject *obj) {
    if (!obj) {
        return NULL;
    }
    NemaloReaderChunk *c = g_new0(NemaloReaderChunk, 1);
    c->asset_id = dup_str_member(obj, "asset_id");
    c->representation = dup_str_member(obj, "representation");
    c->representation_id = dup_str_member(obj, "representation_id");
    c->unit = (int)int_member(obj, "unit", 0);
    c->unit_label = dup_str_member(obj, "unit_label");
    c->offset = (int)int_member(obj, "offset", 0);
    c->end_offset = (int)int_member(obj, "end_offset", 0);
    c->continuation = dup_str_member(obj, "continuation");
    c->end_of_unit = bool_member(obj, "end_of_unit", false);
    c->rate = (int)int_member(obj, "rate", NEMALO_DEFAULT_RATE);
    c->text = dup_str_member(obj, "text");

    if (json_object_has_member(obj, "units")) {
        JsonNode *u_node = json_object_get_member(obj, "units");
        if (u_node && JSON_NODE_HOLDS_ARRAY(u_node)) {
            JsonArray *arr = json_node_get_array(u_node);
            guint len = json_array_get_length(arr);
            if (len > 0) {
                c->units = g_new0(NemaloContentUnit, len);
                c->unit_count = len;
                for (guint i = 0; i < len; i++) {
                    JsonObject *u = array_object_safe(arr, i);
                    if (!u) continue;
                    c->units[i].index = (int)int_member(u, "index", (int64_t)i);
                    c->units[i].kind = dup_str_member(u, "kind");
                    c->units[i].member = dup_str_member(u, "member");
                    c->units[i].page_label = dup_str_member(u, "page_label");
                    c->units[i].text_bytes = (int)int_member(u, "text_bytes", 0);
                }
            }
        }
    }

    if (json_object_has_member(obj, "tokens")) {
        JsonNode *t_node = json_object_get_member(obj, "tokens");
        if (t_node && JSON_NODE_HOLDS_ARRAY(t_node)) {
            JsonArray *arr = json_node_get_array(t_node);
            guint len = json_array_get_length(arr);
            if (len > 0) {
                c->tokens = g_new0(NemaloReaderToken, len);
                c->token_count = len;
                for (guint i = 0; i < len; i++) {
                    JsonObject *t = array_object_safe(arr, i);
                    if (!t) continue;
                    c->tokens[i].index = (int)int_member(t, "index", (int64_t)i);
                    c->tokens[i].kind = dup_str_member(t, "kind");
                    c->tokens[i].text = dup_str_member(t, "text");
                    c->tokens[i].before = dup_str_member(t, "before");
                    c->tokens[i].focus = dup_str_member(t, "focus");
                    c->tokens[i].after = dup_str_member(t, "after");
                    c->tokens[i].unit = (int)int_member(t, "unit", 0);
                    c->tokens[i].offset = (int)int_member(t, "offset", 0);
                    c->tokens[i].pause = dup_str_member(t, "pause");
                    c->tokens[i].dwell_ms = int_member(t, "dwell_ms", 240);
                    c->tokens[i].join = bool_member(t, "join", false);
                    c->tokens[i].soft = bool_member(t, "soft", false);
                }
            }
        }
    }

    if (json_object_has_member(obj, "utterances")) {
        JsonNode *ut_node = json_object_get_member(obj, "utterances");
        if (ut_node && JSON_NODE_HOLDS_ARRAY(ut_node)) {
            JsonArray *arr = json_node_get_array(ut_node);
            guint len = json_array_get_length(arr);
            if (len > 0) {
                c->utterances = g_new0(NemaloReaderUtterance, len);
                c->utterance_count = len;
                for (guint i = 0; i < len; i++) {
                    JsonObject *u = array_object_safe(arr, i);
                    if (!u) continue;
                    c->utterances[i].start_index = (int)int_member(u, "start_index", 0);
                    c->utterances[i].end_index = (int)int_member(u, "end_index", 0);
                    c->utterances[i].start_unit = (int)int_member(u, "start_unit", 0);
                    c->utterances[i].start_offset = (int)int_member(u, "start_offset", 0);
                    c->utterances[i].end_unit = (int)int_member(u, "end_unit", 0);
                    c->utterances[i].end_offset = (int)int_member(u, "end_offset", 0);
                    c->utterances[i].kind = dup_str_member(u, "kind");
                    c->utterances[i].text = dup_str_member(u, "text");
                }
            }
        }
    }

    return c;
}

void nemalo_reader_chunk_free(NemaloReaderChunk *c) {
    if (!c) {
        return;
    }
    g_free(c->asset_id);
    g_free(c->representation);
    g_free(c->representation_id);
    g_free(c->unit_label);
    g_free(c->continuation);
    g_free(c->text);

    for (size_t i = 0; i < c->unit_count; i++) {
        g_free(c->units[i].kind);
        g_free(c->units[i].member);
        g_free(c->units[i].page_label);
    }
    g_free(c->units);

    for (size_t i = 0; i < c->token_count; i++) {
        g_free(c->tokens[i].kind);
        g_free(c->tokens[i].text);
        g_free(c->tokens[i].before);
        g_free(c->tokens[i].focus);
        g_free(c->tokens[i].after);
        g_free(c->tokens[i].pause);
    }
    g_free(c->tokens);

    for (size_t i = 0; i < c->utterance_count; i++) {
        g_free(c->utterances[i].kind);
        g_free(c->utterances[i].text);
    }
    g_free(c->utterances);
    g_free(c);
}

static size_t next_displayable_index(const NemaloReaderChunk *chunk, size_t from) {
    if (!chunk) {
        return 0;
    }
    size_t idx = from;
    while (idx < chunk->token_count && chunk->tokens[idx].kind && strcmp(chunk->tokens[idx].kind, "break") == 0) {
        idx++;
    }
    return idx;
}

static int clamp_rate(int v) {
    if (v < NEMALO_MIN_RATE) return NEMALO_MIN_RATE;
    if (v > NEMALO_MAX_RATE) return NEMALO_MAX_RATE;
    return v;
}

void nemalo_reader_state_init(NemaloReaderState *state) {
    if (!state) return;
    memset(state, 0, sizeof(*state));
    state->mode = NEMALO_MODE_PAGES;
    state->rate_wpm = NEMALO_DEFAULT_RATE;
}

void nemalo_reader_state_clear(NemaloReaderState *state) {
    if (!state) return;
    nemalo_reader_chunk_free(state->chunk);
    state->chunk = NULL;
    state->token_index = 0;
    state->is_playing = false;
    state->ramp_step = 0;
}

void nemalo_reader_state_load(NemaloReaderState *state, NemaloReaderChunk *chunk) {
    if (!state) return;
    nemalo_reader_chunk_free(state->chunk);
    state->chunk = chunk;
    int desired = (chunk && chunk->rate > 0) ? chunk->rate : NEMALO_DEFAULT_RATE;
    state->rate_wpm = clamp_rate(desired);
    state->is_playing = false;
    state->ramp_step = 0;
    state->token_index = next_displayable_index(chunk, 0);
}

void nemalo_reader_state_set_mode(NemaloReaderState *state, NemaloReaderMode mode) {
    if (!state || state->mode == mode) return;
    state->mode = mode;
    state->is_playing = false;
    state->ramp_step = 0;
    if (state->chunk) {
        state->token_index = next_displayable_index(state->chunk, state->token_index);
    }
}

void nemalo_reader_state_toggle_play(NemaloReaderState *state) {
    if (!state) return;
    if (state->mode == NEMALO_MODE_PAGES || !state->chunk || state->chunk->token_count == 0) {
        state->is_playing = false;
        return;
    }
    state->is_playing = !state->is_playing;
    if (state->is_playing) {
        state->ramp_step = 0;
    }
}

void nemalo_reader_state_pause(NemaloReaderState *state) {
    if (!state) return;
    state->is_playing = false;
}

void nemalo_reader_state_adjust_rate(NemaloReaderState *state, int delta) {
    if (!state) return;
    state->rate_wpm = clamp_rate(state->rate_wpm + delta);
}

bool nemalo_reader_state_is_skimming(const NemaloReaderState *state) {
    if (!state) return false;
    return state->rate_wpm > NEMALO_SKIM_RATE &&
           (state->mode == NEMALO_MODE_GUIDED || state->mode == NEMALO_MODE_RSVP);
}

const NemaloReaderToken *nemalo_reader_state_current_token(const NemaloReaderState *state) {
    if (!state || !state->chunk || state->token_index >= state->chunk->token_count) {
        return NULL;
    }
    return &state->chunk->tokens[state->token_index];
}

const NemaloReaderUtterance *nemalo_reader_state_current_utterance(const NemaloReaderState *state) {
    if (!state || !state->chunk || state->chunk->utterance_count == 0) {
        return NULL;
    }
    int idx = (int)state->token_index;
    for (size_t i = 0; i < state->chunk->utterance_count; i++) {
        const NemaloReaderUtterance *u = &state->chunk->utterances[i];
        if (idx >= u->start_index && idx < u->end_index) {
            return u;
        }
    }
    return NULL;
}

guint nemalo_reader_state_current_dwell_ms(const NemaloReaderState *state) {
    const NemaloReaderToken *tok = nemalo_reader_state_current_token(state);
    if (!tok) {
        return 240;
    }
    int loaded_rate = (state->chunk && state->chunk->rate > 0) ? state->chunk->rate : NEMALO_DEFAULT_RATE;
    int rate = state->rate_wpm > 0 ? state->rate_wpm : NEMALO_DEFAULT_RATE;
    double ms = (double)tok->dwell_ms * (double)loaded_rate / (double)rate;
    if (tok->kind && (strcmp(tok->kind, "heading") == 0 || strcmp(tok->kind, "gap") == 0)) {
        if (ms < 750.0) ms = 750.0;
    } else if (ms < 10.0) {
        ms = 10.0;
    }
    if (tok->kind && strcmp(tok->kind, "word") == 0 && state->ramp_step >= 0 && state->ramp_step < 4) {
        ms *= RAMP_FACTORS[state->ramp_step];
    }
    double rounded = floor(ms + 0.5);
    if (rounded < 1.0) rounded = 1.0;
    if (rounded > (double)G_MAXUINT) rounded = (double)G_MAXUINT;
    return (guint)rounded;
}

bool nemalo_reader_state_advance_token(NemaloReaderState *state) {
    if (!state || !state->chunk || state->token_index >= state->chunk->token_count) {
        if (state) state->is_playing = false;
        return false;
    }
    const NemaloReaderToken *cur = &state->chunk->tokens[state->token_index];
    if (cur->kind && strcmp(cur->kind, "word") == 0 && state->ramp_step < 4) {
        state->ramp_step++;
    }
    size_t next = next_displayable_index(state->chunk, state->token_index + 1);
    if (next >= state->chunk->token_count) {
        state->is_playing = false;
        return false;
    }
    state->token_index = next;
    return true;
}

bool nemalo_reader_state_prev_sentence(NemaloReaderState *state) {
    if (!state || !state->chunk || state->chunk->utterance_count == 0) {
        return false;
    }
    int cur = (int)state->token_index;
    for (size_t i = state->chunk->utterance_count; i > 0; i--) {
        const NemaloReaderUtterance *u = &state->chunk->utterances[i - 1];
        if (u->start_index >= 0 && (size_t)u->start_index < state->chunk->token_count && u->start_index < cur) {
            state->token_index = (size_t)u->start_index;
            return true;
        }
    }
    if (state->chunk->utterances[0].start_index >= 0 &&
        (size_t)state->chunk->utterances[0].start_index < state->chunk->token_count) {
        state->token_index = (size_t)state->chunk->utterances[0].start_index;
    }
    return false;
}

bool nemalo_reader_state_next_sentence(NemaloReaderState *state) {
    if (!state || !state->chunk || state->chunk->utterance_count == 0) {
        return false;
    }
    int cur = (int)state->token_index;
    for (size_t i = 0; i < state->chunk->utterance_count; i++) {
        const NemaloReaderUtterance *u = &state->chunk->utterances[i];
        if (u->start_index >= 0 && (size_t)u->start_index < state->chunk->token_count && u->start_index > cur) {
            state->token_index = (size_t)u->start_index;
            return true;
        }
    }
    state->is_playing = false;
    return false;
}

void nemalo_reader_state_jump_to_offset(NemaloReaderState *state, int unit, int offset) {
    if (!state || !state->chunk) {
        return;
    }
    bool have_fallback = false;
    size_t fallback = 0;
    for (size_t i = 0; i < state->chunk->token_count; i++) {
        const NemaloReaderToken *t = &state->chunk->tokens[i];
        if ((t->kind && strcmp(t->kind, "break") == 0) || t->unit != unit || t->offset < offset) {
            continue;
        }
        if (t->kind && strcmp(t->kind, "word") == 0) {
            state->token_index = i;
            return;
        }
        if (!have_fallback) {
            fallback = i;
            have_fallback = true;
        }
    }
    if (have_fallback) {
        state->token_index = fallback;
    }
}

void nemalo_nav_choice_free(gpointer p) {
    NemaloNavChoice *c = (NemaloNavChoice *)p;
    if (!c) return;
    g_free(c->label);
    g_free(c);
}

static const char *str_member_safe(JsonObject *obj, const char *name) {
    if (!obj || !json_object_has_member(obj, name)) {
        return NULL;
    }
    JsonNode *node = json_object_get_member(obj, name);
    if (!node || !JSON_NODE_HOLDS_VALUE(node) || json_node_get_value_type(node) != G_TYPE_STRING) {
        return NULL;
    }
    return json_node_get_string(node);
}

static bool int_member_present(JsonObject *obj, const char *name, int *out_val) {
    if (!obj || !json_object_has_member(obj, name)) {
        return false;
    }
    JsonNode *node = json_object_get_member(obj, name);
    if (!node || !JSON_NODE_HOLDS_VALUE(node) || json_node_get_value_type(node) != G_TYPE_INT64) {
        return false;
    }
    if (out_val) {
        *out_val = (int)json_node_get_int(node);
    }
    return true;
}

GPtrArray *nemalo_nav_choices_build(const NemaloReaderChunk *chunk, JsonObject *nav_result_or_null) {
    GPtrArray *out = g_ptr_array_new_with_free_func(nemalo_nav_choice_free);
    if (nav_result_or_null && json_object_has_member(nav_result_or_null, "navigation")) {
        JsonNode *docs_node = json_object_get_member(nav_result_or_null, "navigation");
        if (docs_node && JSON_NODE_HOLDS_ARRAY(docs_node)) {
            JsonArray *docs = json_node_get_array(docs_node);
            JsonArray *preferred_entries = NULL;
            guint dlen = json_array_get_length(docs);
            for (guint i = 0; i < dlen; i++) {
                JsonNode *dn = json_array_get_element(docs, i);
                if (!dn || !JSON_NODE_HOLDS_OBJECT(dn)) continue;
                JsonObject *doc = json_node_get_object(dn);
                if (!json_object_has_member(doc, "entries")) continue;
                JsonNode *en = json_object_get_member(doc, "entries");
                if (!en || !JSON_NODE_HOLDS_ARRAY(en)) continue;
                JsonArray *entries = json_node_get_array(en);
                if (json_array_get_length(entries) == 0) continue;
                const char *ev = str_member_safe(doc, "evidence");
                if (ev && g_ascii_strcasecmp(ev, "nav-doc") == 0) {
                    preferred_entries = entries;
                    break;
                }
                if (!preferred_entries) {
                    preferred_entries = entries;
                }
            }
            if (preferred_entries) {
                guint elen = json_array_get_length(preferred_entries);
                for (guint i = 0; i < elen; i++) {
                    JsonNode *en = json_array_get_element(preferred_entries, i);
                    if (!en || !JSON_NODE_HOLDS_OBJECT(en)) continue;
                    JsonObject *e = json_node_get_object(en);
                    const char *status = str_member_safe(e, "status");
                    int target_unit = 0;
                    if (!status || g_ascii_strcasecmp(status, "resolved") != 0 || !int_member_present(e, "unit", &target_unit)) {
                        continue;
                    }
                    int target_offset = 0;
                    if (!int_member_present(e, "offset", &target_offset) || target_offset < 0) {
                        target_offset = 0;
                    }
                    int level = 1;
                    int_member_present(e, "level", &level);
                    int depth = CLAMP(level - 1, 0, 4);

                    const char *raw_label = str_member_safe(e, "label");
                    char *trimmed = raw_label ? g_strstrip(g_strdup(raw_label)) : NULL;
                    char *base_label = NULL;
                    if (trimmed && trimmed[0] != '\0') {
                        base_label = trimmed;
                    } else {
                        g_free(trimmed);
                        base_label = g_strdup_printf("Section %d", target_unit + 1);
                    }

                    GString *display = g_string_new("");
                    for (int s = 0; s < depth * 2; s++) {
                        g_string_append_c(display, ' ');
                    }
                    g_string_append(display, base_label);
                    g_free(base_label);

                    NemaloNavChoice *choice = g_new0(NemaloNavChoice, 1);
                    choice->unit = target_unit;
                    choice->offset = target_offset;
                    choice->label = g_string_free(display, FALSE);
                    g_ptr_array_add(out, choice);
                }
                if (out->len > 0) {
                    return out;
                }
            }
        }
    }

    if (chunk) {
        for (size_t i = 0; i < chunk->unit_count; i++) {
            const NemaloContentUnit *u = &chunk->units[i];
            NemaloNavChoice *choice = g_new0(NemaloNavChoice, 1);
            choice->unit = u->index;
            choice->offset = 0;
            choice->label = (u->page_label && u->page_label[0] != '\0')
                ? g_strdup_printf("Page %s", u->page_label)
                : (u->member && u->member[0] != '\0')
                    ? g_strdup_printf("%d. %s", u->index + 1, u->member)
                    : g_strdup_printf("Section %d", u->index + 1);
            g_ptr_array_add(out, choice);
        }
    }
    return out;
}

guint nemalo_nav_choices_find_active(GPtrArray *choices, int unit, int offset) {
    if (!choices || choices->len == 0) {
        return 0;
    }
    int best = -1;
    int best_unit = INT_MIN;
    int best_offset = INT_MIN;
    for (guint i = 0; i < choices->len; i++) {
        const NemaloNavChoice *c = (const NemaloNavChoice *)g_ptr_array_index(choices, i);
        if (c->unit < unit || (c->unit == unit && c->offset <= offset)) {
            if (best < 0 || c->unit > best_unit || (c->unit == best_unit && c->offset >= best_offset)) {
                best = (int)i;
                best_unit = c->unit;
                best_offset = c->offset;
            }
        }
    }
    if (best >= 0) {
        return (guint)best;
    }
    for (guint i = 0; i < choices->len; i++) {
        const NemaloNavChoice *c = (const NemaloNavChoice *)g_ptr_array_index(choices, i);
        if (c->unit == unit) {
            return i;
        }
    }
    return 0;
}
