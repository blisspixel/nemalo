#ifndef NEMALO_READER_STATE_H
#define NEMALO_READER_STATE_H

#include <glib.h>
#include <json-glib/json-glib.h>
#include <stdbool.h>
#include <stddef.h>
#include <stdint.h>

#define NEMALO_DEFAULT_RATE 250
#define NEMALO_MIN_RATE 100
#define NEMALO_MAX_RATE 1000
#define NEMALO_COARSE_STEP 25
#define NEMALO_FINE_STEP 10
#define NEMALO_SKIM_RATE 350

typedef enum {
    NEMALO_MODE_PAGES = 0,
    NEMALO_MODE_GUIDED = 1,
    NEMALO_MODE_RSVP = 2,
    NEMALO_MODE_READ_ALOUD = 3,
} NemaloReaderMode;

typedef struct {
    int index;
    char *kind;
    char *member;
    char *page_label;
    int text_bytes;
} NemaloContentUnit;

typedef struct {
    int index;
    char *kind;
    char *text;
    char *before;
    char *focus;
    char *after;
    int unit;
    int offset;
    char *pause;
    int64_t dwell_ms;
    bool join;
    bool soft;
} NemaloReaderToken;

typedef struct {
    int start_index;
    int end_index;
    int start_unit;
    int start_offset;
    int end_unit;
    int end_offset;
    char *kind;
    char *text;
} NemaloReaderUtterance;

typedef struct {
    char *asset_id;
    char *representation;
    char *representation_id;
    int unit;
    char *unit_label;
    int offset;
    int end_offset;
    char *continuation;
    bool end_of_unit;
    int rate;
    char *text;
    NemaloContentUnit *units;
    size_t unit_count;
    NemaloReaderToken *tokens;
    size_t token_count;
    NemaloReaderUtterance *utterances;
    size_t utterance_count;
} NemaloReaderChunk;

typedef struct {
    NemaloReaderChunk *chunk;
    NemaloReaderMode mode;
    size_t token_index;
    int rate_wpm;
    bool is_playing;
    int ramp_step;
} NemaloReaderState;

NemaloReaderChunk *nemalo_reader_chunk_from_json(JsonObject *obj);
void nemalo_reader_chunk_free(NemaloReaderChunk *chunk);

void nemalo_reader_state_init(NemaloReaderState *state);
void nemalo_reader_state_clear(NemaloReaderState *state);
void nemalo_reader_state_load(NemaloReaderState *state, NemaloReaderChunk *chunk);
void nemalo_reader_state_set_mode(NemaloReaderState *state, NemaloReaderMode mode);
void nemalo_reader_state_toggle_play(NemaloReaderState *state);
void nemalo_reader_state_pause(NemaloReaderState *state);
void nemalo_reader_state_adjust_rate(NemaloReaderState *state, int delta);
bool nemalo_reader_state_is_skimming(const NemaloReaderState *state);
const NemaloReaderToken *nemalo_reader_state_current_token(const NemaloReaderState *state);
const NemaloReaderUtterance *nemalo_reader_state_current_utterance(const NemaloReaderState *state);
guint nemalo_reader_state_current_dwell_ms(const NemaloReaderState *state);
bool nemalo_reader_state_advance_token(NemaloReaderState *state);
bool nemalo_reader_state_prev_sentence(NemaloReaderState *state);
bool nemalo_reader_state_next_sentence(NemaloReaderState *state);
void nemalo_reader_state_jump_to_offset(NemaloReaderState *state, int unit, int offset);

typedef struct {
    int unit;
    int offset;
    char *label;
} NemaloNavChoice;

void nemalo_nav_choice_free(gpointer p);
GPtrArray *nemalo_nav_choices_build(const NemaloReaderChunk *chunk, JsonObject *nav_result_or_null);
guint nemalo_nav_choices_find_active(GPtrArray *choices, int unit, int offset);

#endif
