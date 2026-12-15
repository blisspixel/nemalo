#ifndef NEMALO_PREFS_H
#define NEMALO_PREFS_H

#include <glib.h>

typedef struct {
    char theme_mode[16];
    int font_size_pt;
    int measure_index;
    int rate_wpm;
    char *last_library_path;
} NemaloDesktopPrefs;

void nemalo_prefs_defaults(NemaloDesktopPrefs *prefs);
void nemalo_prefs_sanitize(NemaloDesktopPrefs *prefs);
void nemalo_prefs_clear(NemaloDesktopPrefs *prefs);
char *nemalo_prefs_default_path(void);
void nemalo_prefs_load(NemaloDesktopPrefs *prefs, const char *path_or_null);
void nemalo_prefs_save(const NemaloDesktopPrefs *prefs, const char *path_or_null);

#endif
