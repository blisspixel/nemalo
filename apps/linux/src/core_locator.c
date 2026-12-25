#include "core_locator.h"

#include <unistd.h>

char *nemalo_locate_core_binary(const char *explicit_env, const char *base_dir) {
    const char *env_bin = explicit_env ? explicit_env : g_getenv("NEMALO_CORE_BIN");
    if (env_bin && env_bin[0] != '\0' &&
        !g_file_test(env_bin, G_FILE_TEST_IS_DIR) &&
        g_file_test(env_bin, G_FILE_TEST_IS_EXECUTABLE)) {
        return g_canonicalize_filename(env_bin, NULL);
    }

    char *dir = NULL;
    if (base_dir && base_dir[0] != '\0') {
        dir = g_strdup(base_dir);
    } else {
        char self_buf[4096];
        ssize_t n = readlink("/proc/self/exe", self_buf, sizeof(self_buf) - 1);
        if (n > 0 && (size_t)n < sizeof(self_buf) - 1) {
            self_buf[n] = '\0';
            dir = g_path_get_dirname(self_buf);
        }
    }

    if (dir) {
        char *sibling = g_build_filename(dir, "nemalo", NULL);
        g_free(dir);
        if (!g_file_test(sibling, G_FILE_TEST_IS_DIR) &&
            g_file_test(sibling, G_FILE_TEST_IS_EXECUTABLE)) {
            char *canon = g_canonicalize_filename(sibling, NULL);
            g_free(sibling);
            return canon;
        }
        g_free(sibling);
    }

    return g_find_program_in_path("nemalo");
}
