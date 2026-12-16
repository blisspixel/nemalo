#include "theme.h"

#include <ctype.h>
#include <math.h>
#include <stdio.h>
#include <string.h>

static void copy_str(char *dst, size_t dst_size, const char *src) {
    if (!dst || dst_size == 0) {
        return;
    }
    if (!src) {
        dst[0] = '\0';
        return;
    }
    g_strlcpy(dst, src, dst_size);
}

void nemalo_theme_default_spec(NemaloThemeSpec *spec) {
    if (!spec) {
        return;
    }
    memset(spec, 0, sizeof(*spec));

    copy_str(spec->light.name, sizeof(spec->light.name), "light");
    copy_str(spec->light.surface, sizeof(spec->light.surface), "#FAF8F4");
    copy_str(spec->light.surface_alt, sizeof(spec->light.surface_alt), "#F1EDE4");
    copy_str(spec->light.border, sizeof(spec->light.border), "#D6CFC2");
    copy_str(spec->light.border_focus, sizeof(spec->light.border_focus), "#1D4ED8");
    copy_str(spec->light.ink, sizeof(spec->light.ink), "#1C1917");
    copy_str(spec->light.muted, sizeof(spec->light.muted), "#57534E");
    copy_str(spec->light.accent, sizeof(spec->light.accent), "#1D4ED8");
    copy_str(spec->light.success, sizeof(spec->light.success), "#166534");
    copy_str(spec->light.warning, sizeof(spec->light.warning), "#92400E");
    copy_str(spec->light.danger, sizeof(spec->light.danger), "#B91C1C");
    copy_str(spec->light.network, sizeof(spec->light.network), "#0E7490");
    copy_str(spec->light.reader_accent, sizeof(spec->light.reader_accent), "#A63408");
    copy_str(spec->light.highlight_bg, sizeof(spec->light.highlight_bg), "#EFE6D5");

    copy_str(spec->dark.name, sizeof(spec->dark.name), "dark");
    copy_str(spec->dark.surface, sizeof(spec->dark.surface), "#16181D");
    copy_str(spec->dark.surface_alt, sizeof(spec->dark.surface_alt), "#1E2128");
    copy_str(spec->dark.border, sizeof(spec->dark.border), "#313641");
    copy_str(spec->dark.border_focus, sizeof(spec->dark.border_focus), "#60A5FA");
    copy_str(spec->dark.ink, sizeof(spec->dark.ink), "#E7E5E4");
    copy_str(spec->dark.muted, sizeof(spec->dark.muted), "#A1A1AA");
    copy_str(spec->dark.accent, sizeof(spec->dark.accent), "#60A5FA");
    copy_str(spec->dark.success, sizeof(spec->dark.success), "#4ADE80");
    copy_str(spec->dark.warning, sizeof(spec->dark.warning), "#FBBF24");
    copy_str(spec->dark.danger, sizeof(spec->dark.danger), "#F87171");
    copy_str(spec->dark.network, sizeof(spec->dark.network), "#22D3EE");
    copy_str(spec->dark.reader_accent, sizeof(spec->dark.reader_accent), "#FB923C");
    copy_str(spec->dark.highlight_bg, sizeof(spec->dark.highlight_bg), "#2A2F3A");

    spec->loaded = true;
}

static bool matches_trimmed_word(const char *s, const char *word) {
    size_t n = strlen(word);
    if (g_ascii_strncasecmp(s, word, n) != 0) {
        return false;
    }
    const char *tail = s + n;
    while (*tail && isspace((unsigned char)*tail)) {
        tail++;
    }
    return *tail == '\0';
}

const char *nemalo_theme_normalize_mode(const char *mode) {
    if (!mode) {
        return "system";
    }
    while (*mode && isspace((unsigned char)*mode)) {
        mode++;
    }
    if (matches_trimmed_word(mode, "light")) {
        return "light";
    }
    if (matches_trimmed_word(mode, "dark")) {
        return "dark";
    }
    return "system";
}

const char *nemalo_theme_next_mode(const char *mode) {
    const char *norm = nemalo_theme_normalize_mode(mode);
    if (strcmp(norm, "system") == 0) {
        return "light";
    }
    if (strcmp(norm, "light") == 0) {
        return "dark";
    }
    return "system";
}

const NemaloPalette *nemalo_theme_resolve(const NemaloThemeSpec *spec, const char *mode, bool os_prefers_dark) {
    static NemaloThemeSpec fallback;
    static bool fallback_ready = false;
    if (!fallback_ready) {
        nemalo_theme_default_spec(&fallback);
        fallback_ready = true;
    }

    const NemaloThemeSpec *active = (spec && spec->loaded) ? spec : &fallback;
    const char *norm = nemalo_theme_normalize_mode(mode);
    if (strcmp(norm, "light") == 0) {
        return &active->light;
    }
    if (strcmp(norm, "dark") == 0) {
        return &active->dark;
    }
    return os_prefers_dark ? &active->dark : &active->light;
}

static int hex_val(char c) {
    if (c >= '0' && c <= '9') return c - '0';
    if (c >= 'a' && c <= 'f') return 10 + (c - 'a');
    if (c >= 'A' && c <= 'F') return 10 + (c - 'A');
    return -1;
}

bool nemalo_theme_parse_hex(const char *hex, uint8_t *r, uint8_t *g, uint8_t *b) {
    if (!hex || strlen(hex) != 7 || hex[0] != '#') {
        return false;
    }
    int vals[6];
    for (int i = 0; i < 6; i++) {
        vals[i] = hex_val(hex[i + 1]);
        if (vals[i] < 0) {
            return false;
        }
    }
    if (r) *r = (uint8_t)((vals[0] << 4) | vals[1]);
    if (g) *g = (uint8_t)((vals[2] << 4) | vals[3]);
    if (b) *b = (uint8_t)((vals[4] << 4) | vals[5]);
    return true;
}

static double srgb_linear(double v) {
    return (v <= 0.03928) ? (v / 12.92) : pow((v + 0.055) / 1.055, 2.4);
}

static double relative_luminance(uint8_t r, uint8_t g, uint8_t b) {
    return 0.2126 * srgb_linear(r / 255.0)
         + 0.7152 * srgb_linear(g / 255.0)
         + 0.0722 * srgb_linear(b / 255.0);
}

double nemalo_theme_contrast_ratio(const char *hex_a, const char *hex_b) {
    uint8_t ra, ga, ba, rb, gb, bb;
    if (!nemalo_theme_parse_hex(hex_a, &ra, &ga, &ba) ||
        !nemalo_theme_parse_hex(hex_b, &rb, &gb, &bb)) {
        return 0.0;
    }
    double la = relative_luminance(ra, ga, ba);
    double lb = relative_luminance(rb, gb, bb);
    if (la < lb) {
        double tmp = la;
        la = lb;
        lb = tmp;
    }
    return (la + 0.05) / (lb + 0.05);
}

char *nemalo_theme_build_css(const NemaloPalette *p) {
    if (!p) {
        return g_strdup("");
    }
    return g_strdup_printf(
        ".nemalo-surface { background-color: %s; color: %s; }\n"
        ".nemalo-card { background-color: %s; color: %s; border: 1px solid %s; border-radius: 8px; padding: 16px; }\n"
        ".nemalo-muted { color: %s; }\n"
        ".nemalo-accent { color: %s; }\n"
        ".nemalo-network-on { border: 1px solid %s; color: %s; border-radius: 6px; padding: 4px 10px; }\n"
        ".nemalo-badge { border: 1px solid %s; color: %s; border-radius: 6px; padding: 4px 10px; }\n"
        ".nemalo-prose { background-color: %s; color: %s; font-family: Georgia, serif; }\n"
        ".nemalo-prose text { background-color: %s; color: %s; }\n"
        ".nemalo-rsvp-card { background-color: %s; border: 1px solid %s; border-radius: 12px; padding: 36px 48px; }\n",
        p->surface, p->ink,
        p->surface_alt, p->ink, p->border,
        p->muted,
        p->reader_accent,
        p->network, p->network,
        p->border, p->ink,
        p->surface, p->ink,
        p->surface, p->ink,
        p->surface_alt, p->border
    );
}
