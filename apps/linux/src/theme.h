#ifndef NEMALO_THEME_H
#define NEMALO_THEME_H

#include <glib.h>
#include <stdbool.h>
#include <stdint.h>

typedef struct {
    char name[16];
    char surface[16];
    char surface_alt[16];
    char border[16];
    char border_focus[16];
    char ink[16];
    char muted[16];
    char accent[16];
    char success[16];
    char warning[16];
    char danger[16];
    char network[16];
    char reader_accent[16];
    char highlight_bg[16];
} NemaloPalette;

typedef struct {
    NemaloPalette light;
    NemaloPalette dark;
    bool loaded;
} NemaloThemeSpec;

void nemalo_theme_default_spec(NemaloThemeSpec *spec);
const char *nemalo_theme_normalize_mode(const char *mode);
const char *nemalo_theme_next_mode(const char *mode);
const NemaloPalette *nemalo_theme_resolve(const NemaloThemeSpec *spec, const char *mode, bool os_prefers_dark);
bool nemalo_theme_parse_hex(const char *hex, uint8_t *r, uint8_t *g, uint8_t *b);
double nemalo_theme_contrast_ratio(const char *hex_a, const char *hex_b);
char *nemalo_theme_build_css(const NemaloPalette *palette);

#endif
