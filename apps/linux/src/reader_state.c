#include "reader_state.h"

#include <math.h>
#include <string.h>

static const double RAMP_FACTORS[4] = {1.40, 1.25, 1.12, 1.05};

static char *dup_str_member(JsonObject *obj, const char *name) {
    if (!obj || !json_object_has_member(obj, name)) {
        return NULL;
    }
    JsonNode *node = json_object_get_member(obj, name);
    if (!node || JSON_NODE_HOLDS_NULL(node)) {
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
    if (!node || JSON_NODE_HOLDS_NULL(node)) {
        return def;
    }
    return json_node_get_int(node);
}

static bool bool_member(JsonObject *obj, const char *name, bool def) {
    if (!obj || !json_object_has_member(obj, name)) {
        return def;
    }
    JsonNode *node = json_object_get_member(obj, name);
    if (!node || JSON_NODE_HOLDS_NULL(node)) {
        return def;
    }
    return json_node_get_boolean(node) ? true : false;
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
                    JsonObject *u = json_array_get_object_element(arr, i);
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
                    JsonObject *t = json_array_get_object_element(arr, i);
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
                    JsonObject *u = json_array_get_object_element(arr, i);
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
    double ms = (double)tok->dwell_ms * (double)loaded_rate / (double)state->rate_wpm;
    if (tok->kind && (strcmp(tok->kind, "heading") == 0 || strcmp(tok->kind, "gap") == 0)) {
        if (ms < 750.0) ms = 750.0;
    } else if (ms < 10.0) {
        ms = 10.0;
    }
    if (tok->kind && strcmp(tok->kind, "word") == 0 && state->ramp_step >= 0 && state->ramp_step < 4) {
        ms *= RAMP_FACTORS[state->ramp_step];
    }
    double rounded = floor(ms + 0.5);
    return (guint)(rounded < 1.0 ? 1.0 : rounded);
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
