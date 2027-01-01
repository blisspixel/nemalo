#include "../src/bookmark_session.h"
#include "../src/core_locator.h"
#include "../src/holdings_page.h"
#include "../src/prefs.h"
#include "../src/reader_state.h"
#include "../src/rpc_client.h"
#include "../src/theme.h"

#include <glib/gstdio.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>

static uint32_t crc32_bytes(const uint8_t *data, size_t len) {
    uint32_t crc = 0xFFFFFFFFu;
    for (size_t i = 0; i < len; i++) {
        crc ^= data[i];
        for (int b = 0; b < 8; b++) {
            crc = (crc & 1u) ? ((crc >> 1) ^ 0xEDB88320u) : (crc >> 1);
        }
    }
    return crc ^ 0xFFFFFFFFu;
}

static void append_u16_le(GByteArray *buf, uint16_t v) {
    uint8_t b[2] = {(uint8_t)(v & 0xFFu), (uint8_t)((v >> 8) & 0xFFu)};
    g_byte_array_append(buf, b, 2);
}

static void append_u32_le(GByteArray *buf, uint32_t v) {
    uint8_t b[4] = {
        (uint8_t)(v & 0xFFu),
        (uint8_t)((v >> 8) & 0xFFu),
        (uint8_t)((v >> 16) & 0xFFu),
        (uint8_t)((v >> 24) & 0xFFu),
    };
    g_byte_array_append(buf, b, 4);
}

static void write_synthetic_epub(const char *path, const char *title, const char *body) {
    char *opf = g_strdup_printf(
        "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"
        "<package xmlns=\"http://www.idpf.org/2007/opf\" version=\"3.0\" unique-identifier=\"uid\">\n"
        "  <metadata xmlns:dc=\"http://purl.org/dc/elements/1.1/\">\n"
        "    <dc:identifier id=\"uid\">urn:uuid:11111111-2222-3333-4444-555555555557</dc:identifier>\n"
        "    <dc:title>%s</dc:title>\n"
        "    <dc:language>en</dc:language>\n"
        "  </metadata>\n"
        "  <manifest><item id=\"c1\" href=\"ch1.xhtml\" media-type=\"application/xhtml+xml\"/></manifest>\n"
        "  <spine><itemref idref=\"c1\"/></spine>\n"
        "</package>\n",
        title
    );
    char *xhtml = g_strdup_printf(
        "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"
        "<html xmlns=\"http://www.w3.org/1999/xhtml\">\n"
        "  <head><title>%s</title></head>\n"
        "  <body><h1>%s</h1><p>%s</p></body>\n"
        "</html>\n",
        title, title, body
    );
    const char *container =
        "<?xml version=\"1.0\" encoding=\"UTF-8\"?>\n"
        "<container version=\"1.0\" xmlns=\"urn:oasis:names:tc:opendocument:xmlns:container\">\n"
        "  <rootfiles><rootfile full-path=\"OEBPS/content.opf\" media-type=\"application/oebps-package+xml\"/></rootfiles>\n"
        "</container>\n";

    const char *names[4] = {"mimetype", "META-INF/container.xml", "OEBPS/content.opf", "OEBPS/ch1.xhtml"};
    const char *contents[4] = {"application/epub+zip", container, opf, xhtml};

    GByteArray *archive = g_byte_array_new();
    GByteArray *cdir = g_byte_array_new();

    for (int i = 0; i < 4; i++) {
        size_t nlen = strlen(names[i]);
        size_t clen = strlen(contents[i]);
        uint32_t crc = crc32_bytes((const uint8_t *)contents[i], clen);
        uint32_t offset = (uint32_t)archive->len;

        append_u32_le(archive, 0x04034B50u);
        append_u16_le(archive, 20);
        append_u16_le(archive, 0);
        append_u16_le(archive, 0);
        append_u16_le(archive, 0);
        append_u16_le(archive, 0);
        append_u32_le(archive, crc);
        append_u32_le(archive, (uint32_t)clen);
        append_u32_le(archive, (uint32_t)clen);
        append_u16_le(archive, (uint16_t)nlen);
        append_u16_le(archive, 0);
        g_byte_array_append(archive, (const uint8_t *)names[i], (guint)nlen);
        g_byte_array_append(archive, (const uint8_t *)contents[i], (guint)clen);

        append_u32_le(cdir, 0x02014B50u);
        append_u16_le(cdir, 20);
        append_u16_le(cdir, 20);
        append_u16_le(cdir, 0);
        append_u16_le(cdir, 0);
        append_u16_le(cdir, 0);
        append_u16_le(cdir, 0);
        append_u32_le(cdir, crc);
        append_u32_le(cdir, (uint32_t)clen);
        append_u32_le(cdir, (uint32_t)clen);
        append_u16_le(cdir, (uint16_t)nlen);
        append_u16_le(cdir, 0);
        append_u16_le(cdir, 0);
        append_u16_le(cdir, 0);
        append_u16_le(cdir, 0);
        append_u32_le(cdir, 0);
        append_u32_le(cdir, offset);
        g_byte_array_append(cdir, (const uint8_t *)names[i], (guint)nlen);
    }

    uint32_t cd_offset = (uint32_t)archive->len;
    uint32_t cd_size = (uint32_t)cdir->len;
    g_byte_array_append(archive, cdir->data, cdir->len);

    append_u32_le(archive, 0x06054B50u);
    append_u16_le(archive, 0);
    append_u16_le(archive, 0);
    append_u16_le(archive, 4);
    append_u16_le(archive, 4);
    append_u32_le(archive, cd_size);
    append_u32_le(archive, cd_offset);
    append_u16_le(archive, 0);

    GError *err = NULL;
    g_assert_true(g_file_set_contents(path, (const char *)archive->data, (gssize)archive->len, &err));
    g_assert_no_error(err);

    g_byte_array_free(archive, TRUE);
    g_byte_array_free(cdir, TRUE);
    g_free(opf);
    g_free(xhtml);
}

static void test_theme_wcag_and_cycling(void) {
    NemaloThemeSpec spec;
    nemalo_theme_default_spec(&spec);

    g_assert_cmpfloat(nemalo_theme_contrast_ratio(spec.light.ink, spec.light.surface), >=, 12.0);
    g_assert_cmpfloat(nemalo_theme_contrast_ratio(spec.light.muted, spec.light.surface), >=, 4.5);
    g_assert_cmpfloat(nemalo_theme_contrast_ratio(spec.light.reader_accent, spec.light.surface), >=, 4.5);
    g_assert_cmpfloat(nemalo_theme_contrast_ratio(spec.light.accent, spec.light.surface), >=, 4.5);

    g_assert_cmpfloat(nemalo_theme_contrast_ratio(spec.dark.ink, spec.dark.surface), >=, 12.0);
    g_assert_cmpfloat(nemalo_theme_contrast_ratio(spec.dark.muted, spec.dark.surface), >=, 4.5);
    g_assert_cmpfloat(nemalo_theme_contrast_ratio(spec.dark.reader_accent, spec.dark.surface), >=, 4.5);
    g_assert_cmpfloat(nemalo_theme_contrast_ratio(spec.dark.accent, spec.dark.surface), >=, 4.5);

    g_assert_cmpstr(nemalo_theme_normalize_mode(NULL), ==, "system");
    g_assert_cmpstr(nemalo_theme_normalize_mode(" LIGHT "), ==, "light");
    g_assert_cmpstr(nemalo_theme_normalize_mode("dark"), ==, "dark");
    g_assert_cmpstr(nemalo_theme_normalize_mode("light evil"), ==, "system");
    g_assert_cmpstr(nemalo_theme_normalize_mode("darkness"), ==, "system");

    g_assert_cmpstr(nemalo_theme_next_mode("system"), ==, "light");
    g_assert_cmpstr(nemalo_theme_next_mode("light"), ==, "dark");
    g_assert_cmpstr(nemalo_theme_next_mode("dark"), ==, "system");

    g_assert_cmpstr(nemalo_theme_resolve(&spec, "system", true)->name, ==, "dark");
    g_assert_cmpstr(nemalo_theme_resolve(&spec, "system", false)->name, ==, "light");

    char *css = nemalo_theme_build_css(&spec.light);
    g_assert_nonnull(strstr(css, "#FAF8F4"));
    g_assert_nonnull(strstr(css, "#A63408"));
    g_free(css);
}

static void test_reader_state_machine(void) {
    const char *json =
        "{"
        "\"asset_id\":\"sha256:test\",\"representation\":\"epub-text/2\",\"unit\":0,\"unit_label\":\"Section 1\","
        "\"offset\":0,\"end_offset\":42,\"end_of_unit\":true,\"rate\":250,\"text\":\"Chapter One\\n\\nCalm reading works.\","
        "\"units\":[{\"index\":0,\"kind\":\"xhtml\",\"member\":\"ch1.xhtml\",\"text_bytes\":42}],"
        "\"tokens\":["
        "  {\"index\":0,\"kind\":\"heading\",\"text\":\"Chapter One\",\"unit\":0,\"offset\":0,\"dwell_ms\":1000},"
        "  {\"index\":1,\"kind\":\"break\",\"text\":\"\",\"unit\":0,\"offset\":12,\"dwell_ms\":480},"
        "  {\"index\":2,\"kind\":\"word\",\"text\":\"Calm\",\"before\":\"C\",\"focus\":\"a\",\"after\":\"lm\",\"unit\":0,\"offset\":13,\"dwell_ms\":240},"
        "  {\"index\":3,\"kind\":\"word\",\"text\":\"reading\",\"before\":\"re\",\"focus\":\"a\",\"after\":\"ding\",\"unit\":0,\"offset\":18,\"dwell_ms\":260},"
        "  {\"index\":4,\"kind\":\"word\",\"text\":\"works.\",\"before\":\"wo\",\"focus\":\"r\",\"after\":\"ks.\",\"unit\":0,\"offset\":26,\"dwell_ms\":480}"
        "],"
        "\"utterances\":["
        "  {\"start_index\":0,\"end_index\":1,\"start_unit\":0,\"start_offset\":0,\"end_unit\":0,\"end_offset\":11,\"kind\":\"heading\",\"text\":\"Chapter One\"},"
        "  {\"start_index\":2,\"end_index\":5,\"start_unit\":0,\"start_offset\":13,\"end_unit\":0,\"end_offset\":32,\"kind\":\"word\",\"text\":\"Calm reading works.\"}"
        "]"
        "}";

    JsonParser *p = json_parser_new();
    GError *err = NULL;
    g_assert_true(json_parser_load_from_data(p, json, -1, &err));
    g_assert_no_error(err);

    NemaloReaderChunk *chunk = nemalo_reader_chunk_from_json(json_node_get_object(json_parser_get_root(p)));
    g_object_unref(p);
    g_assert_nonnull(chunk);

    NemaloReaderState st;
    nemalo_reader_state_init(&st);
    nemalo_reader_state_load(&st, chunk);
    g_assert_false(st.is_playing);
    g_assert_cmpint(st.mode, ==, NEMALO_MODE_PAGES);
    g_assert_cmpuint(st.token_index, ==, 0);

    nemalo_reader_state_toggle_play(&st);
    g_assert_false(st.is_playing);

    nemalo_reader_state_set_mode(&st, NEMALO_MODE_GUIDED);
    g_assert_false(st.is_playing);
    nemalo_reader_state_toggle_play(&st);
    g_assert_true(st.is_playing);

    g_assert_true(nemalo_reader_state_advance_token(&st));
    g_assert_cmpuint(st.token_index, ==, 2);
    g_assert_cmpstr(nemalo_reader_state_current_token(&st)->text, ==, "Calm");
    g_assert_cmpuint(nemalo_reader_state_current_dwell_ms(&st), ==, 336);

    nemalo_reader_state_set_mode(&st, NEMALO_MODE_RSVP);
    g_assert_false(st.is_playing);
    nemalo_reader_state_adjust_rate(&st, 125);
    g_assert_cmpint(st.rate_wpm, ==, 375);
    g_assert_true(nemalo_reader_state_is_skimming(&st));

    nemalo_reader_state_adjust_rate(&st, -1000);
    g_assert_cmpint(st.rate_wpm, ==, NEMALO_MIN_RATE);
    g_assert_false(nemalo_reader_state_is_skimming(&st));

    g_assert_true(nemalo_reader_state_prev_sentence(&st));
    g_assert_cmpuint(st.token_index, ==, 0);
    g_assert_true(nemalo_reader_state_next_sentence(&st));
    g_assert_cmpuint(st.token_index, ==, 2);
    g_assert_cmpstr(nemalo_reader_state_current_utterance(&st)->text, ==, "Calm reading works.");

    nemalo_reader_state_jump_to_offset(&st, 0, 26);
    g_assert_cmpuint(st.token_index, ==, 4);
    g_assert_cmpstr(nemalo_reader_state_current_token(&st)->text, ==, "works.");

    // JumpToOffset prefers word tokens over headings sharing offset 0, and
    // current_utterance returns NULL when token_index is past all utterances.
    const char *shared_json =
        "{"
        "\"asset_id\":\"sha256:test\",\"representation\":\"epub-text/2\",\"unit\":0,\"unit_label\":\"Section 1\","
        "\"offset\":0,\"end_offset\":10,\"end_of_unit\":true,\"rate\":250,\"text\":\"Calm\","
        "\"units\":[{\"index\":0,\"kind\":\"xhtml\",\"member\":\"ch1.xhtml\",\"text_bytes\":10}],"
        "\"tokens\":["
        "  {\"index\":0,\"kind\":\"heading\",\"text\":\"Chapter One\",\"unit\":0,\"offset\":0,\"dwell_ms\":1000},"
        "  {\"index\":1,\"kind\":\"word\",\"text\":\"Calm\",\"before\":\"C\",\"focus\":\"a\",\"after\":\"lm\",\"unit\":0,\"offset\":0,\"dwell_ms\":240}"
        "],"
        "\"utterances\":["
        "  {\"start_index\":0,\"end_index\":1,\"start_unit\":0,\"start_offset\":0,\"end_unit\":0,\"end_offset\":11,\"kind\":\"heading\",\"text\":\"Chapter One\"}"
        "]"
        "}";
    JsonParser *p2 = json_parser_new();
    g_assert_true(json_parser_load_from_data(p2, shared_json, -1, &err));
    g_assert_no_error(err);
    NemaloReaderChunk *c2 = nemalo_reader_chunk_from_json(json_node_get_object(json_parser_get_root(p2)));
    g_object_unref(p2);
    nemalo_reader_state_load(&st, c2);
    nemalo_reader_state_jump_to_offset(&st, 0, 0);
    g_assert_cmpuint(st.token_index, ==, 1);
    g_assert_cmpstr(nemalo_reader_state_current_token(&st)->text, ==, "Calm");
    g_assert_null(nemalo_reader_state_current_utterance(&st));

    nemalo_reader_state_clear(&st);
}

static void test_desktop_prefs_round_trip(void) {
    GError *err = NULL;
    char *tmp = g_dir_make_tmp("nemalo-prefs-XXXXXX", &err);
    g_assert_no_error(err);
    char *path = g_build_filename(tmp, "desktop-prefs.json", NULL);

    NemaloDesktopPrefs p;
    nemalo_prefs_load(&p, path);
    g_assert_cmpstr(p.theme_mode, ==, "system");
    nemalo_prefs_clear(&p);

    nemalo_prefs_defaults(&p);
    g_strlcpy(p.theme_mode, " DARK ", sizeof(p.theme_mode));
    p.font_size_pt = 99;
    p.measure_index = 5;
    p.rate_wpm = 2000;
    p.last_library_path = g_strdup("  /home/reader/books  ");
    nemalo_prefs_save(&p, path);
    nemalo_prefs_clear(&p);

    nemalo_prefs_load(&p, path);
    g_assert_cmpstr(p.theme_mode, ==, "dark");
    g_assert_cmpint(p.font_size_pt, ==, 34);
    g_assert_cmpint(p.measure_index, ==, 2);
    g_assert_cmpint(p.rate_wpm, ==, NEMALO_MAX_RATE);
    g_assert_cmpstr(p.last_library_path, ==, "/home/reader/books");
    nemalo_prefs_clear(&p);

    g_assert_true(g_file_set_contents(path, "{corrupt", -1, &err));
    g_assert_no_error(err);
    nemalo_prefs_load(&p, path);
    g_assert_cmpstr(p.theme_mode, ==, "system");
    g_assert_cmpint(p.rate_wpm, ==, NEMALO_DEFAULT_RATE);
    nemalo_prefs_clear(&p);

    // Non-string/wrong-typed JSON values must never crash or corrupt defaults.
    g_assert_true(g_file_set_contents(
        path,
        "{\"theme_mode\":123,\"font_size\":\"bad\",\"measure_index\":[],\"rate_wpm\":{},\"last_library_path\":true}",
        -1,
        &err
    ));
    g_assert_no_error(err);
    nemalo_prefs_load(&p, path);
    g_assert_cmpstr(p.theme_mode, ==, "system");
    g_assert_cmpint(p.font_size_pt, ==, 16);
    g_assert_cmpint(p.measure_index, ==, 1);
    g_assert_cmpint(p.rate_wpm, ==, NEMALO_DEFAULT_RATE);
    g_assert_null(p.last_library_path);
    nemalo_prefs_clear(&p);

    g_unlink(path);
    g_rmdir(tmp);
    g_free(path);
    g_free(tmp);
}

static void test_in_memory_rpc_streams(void) {
    const char *server_reply =
        "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"available\":true,\"engine\":\"spd-say\",\"detail\":\"ready\"}}\n"
        "{\"jsonrpc\":\"2.0\",\"id\":2,\"error\":{\"code\":-32003,\"message\":\"network disabled\"}}\n";

    GInputStream *in = g_memory_input_stream_new_from_data(server_reply, (gssize)strlen(server_reply), NULL);
    GOutputStream *out = g_memory_output_stream_new_resizable();
    NemaloRpcClient *client = nemalo_rpc_client_new_streams(in, out);

    int rpc_code = 0;
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(client, "speech.status", NULL, &rpc_code, &err);
    g_assert_no_error(err);
    g_assert_nonnull(res);
    g_assert_true(json_object_get_boolean_member(json_node_get_object(res), "available"));
    json_node_unref(res);

    JsonObject *params = json_object_new();
    json_object_set_string_member(params, "query", "test");
    JsonNode *fail_res = nemalo_rpc_client_call(client, "discovery.search", params, &rpc_code, &err);
    json_object_unref(params);
    g_assert_null(fail_res);
    g_assert_cmpint(rpc_code, ==, -32003);
    g_assert_nonnull(err);
    g_clear_error(&err);

    nemalo_rpc_client_free(client);
    g_object_unref(in);
    g_object_unref(out);

    // Mismatched response id must fail closed.
    const char *bad_id_reply = "{\"jsonrpc\":\"2.0\",\"id\":99,\"result\":{\"available\":true,\"detail\":\"ok\"}}\n";
    GInputStream *in2 = g_memory_input_stream_new_from_data(bad_id_reply, (gssize)strlen(bad_id_reply), NULL);
    GOutputStream *out2 = g_memory_output_stream_new_resizable();
    NemaloRpcClient *client2 = nemalo_rpc_client_new_streams(in2, out2);
    JsonNode *bad_res = nemalo_rpc_client_call(client2, "speech.status", NULL, &rpc_code, &err);
    g_assert_null(bad_res);
    g_assert_nonnull(err);
    g_assert_nonnull(strstr(err->message, "id mismatch"));
    g_clear_error(&err);
    nemalo_rpc_client_free(client2);
    g_object_unref(in2);
    g_object_unref(out2);

    // Server frame/parse errors with id: null must preserve the server error message.
    const char *null_id_err = "{\"jsonrpc\":\"2.0\",\"id\":null,\"error\":{\"code\":-32700,\"message\":\"request exceeds 2 MiB\"}}\n";
    GInputStream *in3 = g_memory_input_stream_new_from_data(null_id_err, (gssize)strlen(null_id_err), NULL);
    GOutputStream *out3 = g_memory_output_stream_new_resizable();
    NemaloRpcClient *client3 = nemalo_rpc_client_new_streams(in3, out3);
    rpc_code = 0;
    JsonNode *null_res = nemalo_rpc_client_call(client3, "speech.status", NULL, &rpc_code, &err);
    g_assert_null(null_res);
    g_assert_cmpint(rpc_code, ==, -32700);
    g_assert_nonnull(err);
    g_assert_nonnull(strstr(err->message, "exceeds 2 MiB"));
    g_clear_error(&err);
    nemalo_rpc_client_free(client3);
    g_object_unref(in3);
    g_object_unref(out3);
}

static void test_core_locator(void) {
    GError *err = NULL;
    char *tmp = g_dir_make_tmp("nemalo-loc-XXXXXX", &err);
    g_assert_no_error(err);

    char *sibling = g_build_filename(tmp, "nemalo", NULL);
    g_assert_true(g_file_set_contents(sibling, "#!/bin/sh\n", -1, &err));
    g_assert_no_error(err);
    g_assert_cmpint(g_chmod(sibling, 0755), ==, 0);

    char *found = nemalo_locate_core_binary(NULL, tmp);
    g_assert_nonnull(found);
    g_assert_true(g_str_has_suffix(found, "/nemalo"));
    g_free(found);

    // Directories must never be returned as executable core binaries.
    char *sub = g_build_filename(tmp, "dir_env", NULL);
    g_assert_cmpint(g_mkdir_with_parents(sub, 0755), ==, 0);
    char *dir_sibling = g_build_filename(sub, "nemalo", NULL);
    g_assert_cmpint(g_mkdir_with_parents(dir_sibling, 0755), ==, 0);
    char *bad_found = nemalo_locate_core_binary(sub, sub);
    if (bad_found) {
        g_assert_false(g_file_test(bad_found, G_FILE_TEST_IS_DIR));
        g_free(bad_found);
    }

    g_rmdir(dir_sibling);
    g_rmdir(sub);
    g_unlink(sibling);
    g_rmdir(tmp);
    g_free(dir_sibling);
    g_free(sub);
    g_free(sibling);
    g_free(tmp);
}

static void test_holdings_pages(void) {
    HoldingsPage first = holdings_page(0, 100, 101);
    g_assert_cmpint(first.previous, ==, -1);
    g_assert_cmpint(first.next, ==, 100);
    HoldingsPage last = holdings_page(first.next, 1, 101);
    g_assert_cmpint(last.previous, ==, 0);
    g_assert_cmpint(last.next, ==, -1);
    g_assert_cmpint(holdings_page(0, 100, 100).next, ==, -1);
    g_assert_cmpint(holdings_page(0, 0, 0).next, ==, -1);
    g_assert_cmpint(holdings_page(200, 0, 199).previous, ==, 100);
    HoldingsPage capped = holdings_page(100000, 100, 100101);
    g_assert_cmpint(capped.next, ==, -1);
    g_assert_true(capped.refine);
    g_assert_false(holdings_page(100000, 100, 100100).refine);
}

static void test_live_go_core_round_trip(void) {
    const char *binary = g_getenv("NEMALO_TEST_BINARY");
    if (!binary || binary[0] == '\0' || !g_file_test(binary, G_FILE_TEST_IS_EXECUTABLE)) {
        return;
    }

    GError *err = NULL;
    char *tmp = g_dir_make_tmp("nemalo-linux-rpc-XXXXXX", &err);
    g_assert_no_error(err);

    char *lib_dir = g_build_filename(tmp, "library", NULL);
    g_assert_cmpint(g_mkdir_with_parents(lib_dir, 0700), ==, 0);
    char *epub_path = g_build_filename(tmp, "sample.epub", NULL);
    write_synthetic_epub(epub_path, "Linux Shell Fixture", "Quiet typography keeps attention on the text.");

    NemaloRpcClient *client = nemalo_rpc_client_start(binary, lib_dir, false, "system", &err);
    g_assert_no_error(err);
    g_assert_nonnull(client);

    int code = 0;
    JsonNode *hello = nemalo_rpc_client_call(client, "system.hello", NULL, &code, &err);
    g_assert_no_error(err);
    JsonObject *hello_obj = json_node_get_object(hello);
    g_assert_cmpstr(json_object_get_string_member(hello_obj, "protocol"), ==, "nemalo-rpc/1");
    g_assert_cmpint(json_object_get_int_member(hello_obj, "protocol_version"), ==, 1);
    g_assert_false(json_object_get_boolean_member(hello_obj, "network_enabled"));
    g_assert_true(nemalo_bookmark_supported(hello_obj));
    json_node_unref(hello);

    // Offline refusal test (-32003).
    JsonObject *net_params = json_object_new();
    json_object_set_string_member(net_params, "source", "openlibrary");
    json_object_set_string_member(net_params, "query", "typography");
    JsonNode *net_res = nemalo_rpc_client_call(client, "discovery.search", net_params, &code, &err);
    json_object_unref(net_params);
    g_assert_null(net_res);
    g_assert_cmpint(code, ==, -32003);
    g_clear_error(&err);

    // Initialize library.
    JsonObject *init_params = json_object_new();
    json_object_set_string_member(init_params, "library", lib_dir);
    JsonNode *init_res = nemalo_rpc_client_call(client, "library.init", init_params, &code, &err);
    json_object_unref(init_params);
    g_assert_no_error(err);
    g_assert_cmpstr(json_object_get_string_member(json_node_get_object(init_res), "status"), ==, "initialized");
    g_autofree char *bound_id = g_strdup(json_object_get_string_member(json_node_get_object(init_res), "library_id"));
    json_node_unref(init_res);

    // Preview + apply import.
    JsonObject *prev_params = json_object_new();
    json_object_set_string_member(prev_params, "library", lib_dir);
    json_object_set_string_member(prev_params, "source", epub_path);
    json_object_set_boolean_member(prev_params, "apply", FALSE);
    JsonNode *prev_res = nemalo_rpc_client_call(client, "library.import", prev_params, &code, &err);
    json_object_unref(prev_params);
    g_assert_no_error(err);
    const char *plan = json_object_get_string_member(json_node_get_object(prev_res), "plan");
    g_assert_nonnull(plan);
    char *plan_copy = g_strdup(plan);
    json_node_unref(prev_res);

    JsonObject *apply_params = json_object_new();
    json_object_set_string_member(apply_params, "library", lib_dir);
    json_object_set_string_member(apply_params, "source", epub_path);
    json_object_set_boolean_member(apply_params, "apply", TRUE);
    json_object_set_string_member(apply_params, "plan", plan_copy);
    JsonNode *apply_res = nemalo_rpc_client_call(client, "library.import", apply_params, &code, &err);
    json_object_unref(apply_params);
    g_free(plan_copy);
    g_assert_no_error(err);
    g_assert_true(json_object_get_boolean_member(json_node_get_object(apply_res), "applied"));
    char *asset_id = g_strdup(json_object_get_string_member(json_node_get_object(apply_res), "asset_id"));
    json_node_unref(apply_res);

    // Moving past the last row still returns the filtered total.
    for (int offset = 0; offset <= 1; offset++) {
        JsonObject *params = json_object_new();
        json_object_set_string_member(params, "library", lib_dir);
        json_object_set_string_member(params, "format", "epub");
        json_object_set_int_member(params, "offset", offset);
        json_object_set_int_member(params, "limit", HOLDINGS_PAGE_SIZE);
        JsonNode *res = nemalo_rpc_client_call(client, "library.holdings", params, &code, &err);
        json_object_unref(params);
        g_assert_no_error(err);
        JsonObject *page = json_node_get_object(res);
        g_assert_cmpint(json_object_get_int_member(page, "offset"), ==, offset);
        g_assert_cmpint(json_object_get_int_member(page, "total_holdings"), ==, 1);
        JsonArray *rows = json_object_get_array_member(page, "holdings");
        g_assert_cmpuint(json_array_get_length(rows), ==, 1 - offset);
        if (!offset)
            g_assert_cmpstr(json_object_get_string_member(json_array_get_object_element(rows, 0), "id"), ==, asset_id);
        json_node_unref(res);
    }

    // Load reader chunk and verify tokens + utterances.
    JsonObject *reader_params = json_object_new();
    json_object_set_string_member(reader_params, "catalog", lib_dir);
    json_object_set_string_member(reader_params, "asset_id", asset_id);
    json_object_set_int_member(reader_params, "rate", 260);
    JsonNode *reader_res = nemalo_rpc_client_call(client, "reader.load", reader_params, &code, &err);
    json_object_unref(reader_params);
    g_assert_no_error(err);

    NemaloReaderChunk *chunk = nemalo_reader_chunk_from_json(json_node_get_object(reader_res));
    json_node_unref(reader_res);
    g_assert_nonnull(chunk);
    g_assert_nonnull(strstr(chunk->text, "Quiet typography"));
    g_assert_cmpuint(chunk->token_count, >, 0);
    g_assert_cmpuint(chunk->utterance_count, >, 0);
    char *rep_id = g_strdup(chunk->representation_id ? chunk->representation_id : "");

    NemaloReaderState st;
    nemalo_reader_state_init(&st);
    nemalo_reader_state_load(&st, chunk);
    g_assert_cmpint(st.rate_wpm, ==, 260);
    g_assert_false(st.is_playing);
    nemalo_reader_state_clear(&st);

    // Offline passage search.
    JsonObject *search_params = json_object_new();
    json_object_set_string_member(search_params, "library", lib_dir);
    json_object_set_string_member(search_params, "query", "typography");
    JsonNode *search_res = nemalo_rpc_client_call(client, "content.search", search_params, &code, &err);
    json_object_unref(search_params);
    g_assert_no_error(err);
    JsonArray *hits = json_object_get_array_member(json_node_get_object(search_res), "hits");
    g_assert_cmpuint(json_array_get_length(hits), >, 0);
    json_node_unref(search_res);

    // Exact in-book locate.
    JsonObject *loc_params = json_object_new();
    json_object_set_string_member(loc_params, "catalog", lib_dir);
    json_object_set_string_member(loc_params, "asset_id", asset_id);
    json_object_set_string_member(loc_params, "representation", "epub-text/2");
    json_object_set_string_member(loc_params, "text", "Quiet typography");
    JsonNode *loc_res = nemalo_rpc_client_call(client, "content.locate", loc_params, &code, &err);
    json_object_unref(loc_params);
    g_assert_no_error(err);
    JsonArray *matches = json_object_get_array_member(json_node_get_object(loc_res), "matches");
    g_assert_cmpuint(json_array_get_length(matches), >, 0);
    json_node_unref(loc_res);

    // Explicit bookmark enable -> save -> note -> delete.
    JsonObject *bm_en_p = json_object_new();
    json_object_set_string_member(bm_en_p, "library", lib_dir);
    JsonNode *bm_en_r = nemalo_rpc_client_call(client, "bookmarks.enable", bm_en_p, &code, &err);
    json_object_unref(bm_en_p);
    g_assert_no_error(err);
    g_assert_true(json_object_get_boolean_member(json_node_get_object(bm_en_r), "enabled"));
    json_node_unref(bm_en_r);

    JsonObject *bm_sv_p = json_object_new();
    json_object_set_string_member(bm_sv_p, "library", lib_dir);
    json_object_set_string_member(bm_sv_p, "asset_id", asset_id);
    json_object_set_string_member(bm_sv_p, "representation", "epub-text/2");
    if (rep_id[0] != '\0') {
        json_object_set_string_member(bm_sv_p, "representation_id", rep_id);
    }
    json_object_set_int_member(bm_sv_p, "unit", 0);
    json_object_set_int_member(bm_sv_p, "offset", 0);
    JsonNode *bm_sv_r = nemalo_rpc_client_call(client, "bookmarks.save", bm_sv_p, &code, &err);
    json_object_unref(bm_sv_p);
    g_assert_no_error(err);
    json_node_unref(bm_sv_r);

    JsonObject *bm_nt_p = json_object_new();
    json_object_set_string_member(bm_nt_p, "library", lib_dir);
    json_object_set_string_member(bm_nt_p, "asset_id", asset_id);
    json_object_set_string_member(bm_nt_p, "text", "Opening note");
    JsonNode *bm_nt_r = nemalo_rpc_client_call(client, "bookmarks.note", bm_nt_p, &code, &err);
    json_object_unref(bm_nt_p);
    g_assert_no_error(err);
    g_assert_cmpstr(json_object_get_string_member(json_node_get_object(bm_nt_r), "note"), ==, "Opening note");
    json_node_unref(bm_nt_r);

    // Use the GTK session implementation against the live synthetic library.
    NemaloBookmarkSession *session = NULL;
    g_assert_true(nemalo_bookmark_open(client, lib_dir, bound_id, asset_id, true, &session));
    g_assert_nonnull(session);
    NemaloReaderChunk location = {
        .asset_id = asset_id, .representation = "epub-text/2", .representation_id = rep_id
    };
    NemaloReaderState reader = {.chunk = &location};
    g_assert_cmpint(nemalo_bookmark_save(session, client, lib_dir, bound_id, &reader, "  reviewed  "),
                    ==, NEMALO_BOOKMARK_SAVED);
    g_assert_cmpint(nemalo_bookmark_save(session, client, lib_dir, bound_id, &reader, "  "),
                    ==, NEMALO_BOOKMARK_SAVED);
    nemalo_bookmark_close(session);
    JsonObject *check_params = json_object_new();
    json_object_set_string_member(check_params, "library", lib_dir);
    JsonNode *checked = nemalo_rpc_client_call(client, "bookmarks.list", check_params, &code, &err);
    json_object_unref(check_params);
    g_assert_no_error(err);
    JsonArray *marks = json_object_get_array_member(json_node_get_object(checked), "bookmarks");
    g_assert_cmpuint(json_array_get_length(marks), ==, 1);
    g_assert_cmpstr(json_object_get_string_member(json_array_get_object_element(marks, 0), "note"), ==, "  reviewed  ");
    json_node_unref(checked);

    JsonObject *bm_dl_p = json_object_new();
    json_object_set_string_member(bm_dl_p, "library", lib_dir);
    json_object_set_string_member(bm_dl_p, "asset_id", asset_id);
    JsonNode *bm_dl_r = nemalo_rpc_client_call(client, "bookmarks.delete", bm_dl_p, &code, &err);
    json_object_unref(bm_dl_p);
    g_assert_no_error(err);
    json_node_unref(bm_dl_r);

    // Doctor capability report.
    JsonNode *doc_r = nemalo_rpc_client_call(client, "doctor.report", NULL, &code, &err);
    g_assert_no_error(err);
    JsonArray *caps = json_object_get_array_member(json_node_get_object(doc_r), "capabilities");
    g_assert_cmpuint(json_array_get_length(caps), >, 0);
    json_node_unref(doc_r);

    // Library citation export (BibTeX with include_package).
    JsonObject *cite_p = json_object_new();
    json_object_set_string_member(cite_p, "library", lib_dir);
    json_object_set_string_member(cite_p, "asset_id", asset_id);
    JsonNode *cite_r = nemalo_rpc_client_call(client, "library.citation", cite_p, &code, &err);
    json_object_unref(cite_p);
    g_assert_no_error(err);
    g_assert_cmpstr(json_object_get_string_member(json_node_get_object(cite_r), "status"), ==, "declared_metadata");
    json_node_unref(cite_r);

    JsonObject *cexp_p = json_object_new();
    json_object_set_string_member(cexp_p, "library", lib_dir);
    json_object_set_string_member(cexp_p, "asset_id", asset_id);
    json_object_set_boolean_member(cexp_p, "include_package", TRUE);
    json_object_set_string_member(cexp_p, "format", "bibtex");
    JsonNode *cexp_r = nemalo_rpc_client_call(client, "library.citation_export", cexp_p, &code, &err);
    json_object_unref(cexp_p);
    g_assert_no_error(err);
    JsonObject *cexp_o = json_node_get_object(cexp_r);
    g_assert_cmpstr(json_object_get_string_member(cexp_o, "format"), ==, "bibtex");
    const char *bib_txt = json_object_get_string_member(cexp_o, "text");
    g_assert_nonnull(bib_txt);
    g_assert_true(strstr(bib_txt, "@misc{") != NULL);
    json_node_unref(cexp_r);

    // Journal headroom in library.status.
    JsonObject *st_p = json_object_new();
    json_object_set_string_member(st_p, "library", lib_dir);
    JsonNode *st_r = nemalo_rpc_client_call(client, "library.status", st_p, &code, &err);
    json_object_unref(st_p);
    g_assert_no_error(err);
    JsonObject *st_o = json_node_get_object(st_r);
    JsonArray *journals = json_object_get_array_member(st_o, "journals");
    g_assert_nonnull(journals);
    g_assert_cmpuint(json_array_get_length(journals), >=, 2);
    json_node_unref(st_r);

    // Portable evidence token + batch evidence.check.
    JsonObject *ev_p = json_object_new();
    json_object_set_string_member(ev_p, "catalog", lib_dir);
    json_object_set_string_member(ev_p, "asset_id", asset_id);
    json_object_set_string_member(ev_p, "representation", "epub-text/2");
    json_object_set_int_member(ev_p, "unit", 0);
    json_object_set_int_member(ev_p, "max_bytes", 64);
    json_object_set_boolean_member(ev_p, "evidence", TRUE);
    JsonNode *ev_r = nemalo_rpc_client_call(client, "content.read", ev_p, &code, &err);
    json_object_unref(ev_p);
    g_assert_no_error(err);
    JsonObject *ev_obj = json_object_get_object_member(json_node_get_object(ev_r), "evidence");
    g_assert_nonnull(ev_obj);
    const char *ev_tok = json_object_get_string_member(ev_obj, "reference");
    g_assert_nonnull(ev_tok);
    g_assert_true(g_str_has_prefix(ev_tok, "nemaloevidence2:"));

    JsonObject *echk_p = json_object_new();
    json_object_set_string_member(echk_p, "library", lib_dir);
    JsonArray *refs_arr = json_array_new();
    json_array_add_string_element(refs_arr, ev_tok);
    json_object_set_array_member(echk_p, "references", refs_arr);
    JsonNode *echk_r = nemalo_rpc_client_call(client, "evidence.check", echk_p, &code, &err);
    json_object_unref(echk_p);
    json_node_unref(ev_r);
    g_assert_no_error(err);
    JsonArray *echk_items = json_object_get_array_member(json_node_get_object(echk_r), "items");
    g_assert_cmpuint(json_array_get_length(echk_items), ==, 1);
    g_assert_cmpstr(json_object_get_string_member(json_array_get_object_element(echk_items, 0), "status"), ==, "current");
    json_node_unref(echk_r);

    // External reading list add / open(apply=false) / remove.
    char *rl_path = g_build_filename(tmp, "reading-list.json", NULL);
    JsonObject *rla_p = json_object_new();
    json_object_set_string_member(rla_p, "path", rl_path);
    json_object_set_string_member(rla_p, "library", lib_dir);
    json_object_set_string_member(rla_p, "title", "Linux External Libby");
    json_object_set_string_member(rla_p, "provider", "libby");
    json_object_set_string_member(rla_p, "url", "https://share.libbyapp.com/title/12345");
    JsonNode *rla_r = nemalo_rpc_client_call(client, "reading_list.add", rla_p, &code, &err);
    json_object_unref(rla_p);
    g_assert_no_error(err);
    char *rl_id = g_strdup(json_object_get_string_member(json_object_get_object_member(json_node_get_object(rla_r), "entry"), "id"));
    g_assert_nonnull(rl_id);
    json_node_unref(rla_r);

    JsonObject *rlo_p = json_object_new();
    json_object_set_string_member(rlo_p, "path", rl_path);
    json_object_set_string_member(rlo_p, "library", lib_dir);
    json_object_set_string_member(rlo_p, "id", rl_id);
    json_object_set_boolean_member(rlo_p, "apply", FALSE);
    JsonNode *rlo_r = nemalo_rpc_client_call(client, "reading_list.open", rlo_p, &code, &err);
    json_object_unref(rlo_p);
    g_assert_no_error(err);
    JsonObject *rlo_o = json_node_get_object(rlo_r);
    g_assert_false(json_object_get_boolean_member(rlo_o, "applied"));
    g_assert_cmpstr(json_object_get_string_member(rlo_o, "target"), ==, "https://share.libbyapp.com/title/12345");
    json_node_unref(rlo_r);

    JsonObject *rlrm_p = json_object_new();
    json_object_set_string_member(rlrm_p, "path", rl_path);
    json_object_set_string_member(rlrm_p, "library", lib_dir);
    json_object_set_string_member(rlrm_p, "id", rl_id);
    JsonNode *rlrm_r = nemalo_rpc_client_call(client, "reading_list.remove", rlrm_p, &code, &err);
    json_object_unref(rlrm_p);
    g_assert_no_error(err);
    g_assert_cmpint(json_object_get_int_member(json_node_get_object(rlrm_r), "total"), ==, 0);
    json_node_unref(rlrm_r);
    g_free(rl_id);
    g_free(rl_path);

    // Exported KOReader JSON notes import preview / apply / remove.
    char *notes_in = g_build_filename(tmp, "koreader.json", NULL);
    char *notes_store = g_build_filename(tmp, "reading-notes.json", NULL);
    g_assert_true(g_file_set_contents(notes_in, "{\"title\":\"Linux Notes\",\"author\":\"Fixture\",\"entries\":[{\"chapter\":\"Ch 1\",\"text\":\"Highlighted phrase.\",\"time\":1700000000}]}", -1, &err));
    g_assert_no_error(err);

    JsonObject *np_p = json_object_new();
    json_object_set_string_member(np_p, "input", notes_in);
    json_object_set_string_member(np_p, "output", notes_store);
    json_object_set_string_member(np_p, "library", lib_dir);
    json_object_set_boolean_member(np_p, "apply", FALSE);
    JsonNode *np_r = nemalo_rpc_client_call(client, "notes.import", np_p, &code, &err);
    json_object_unref(np_p);
    g_assert_no_error(err);
    JsonObject *np_o = json_node_get_object(np_r);
    g_assert_false(json_object_get_boolean_member(np_o, "applied"));
    char *nplan = g_strdup(json_object_get_string_member(np_o, "plan"));
    json_node_unref(np_r);

    JsonObject *na_p = json_object_new();
    json_object_set_string_member(na_p, "input", notes_in);
    json_object_set_string_member(na_p, "output", notes_store);
    json_object_set_string_member(na_p, "library", lib_dir);
    json_object_set_boolean_member(na_p, "apply", TRUE);
    json_object_set_string_member(na_p, "plan", nplan);
    JsonNode *na_r = nemalo_rpc_client_call(client, "notes.import", na_p, &code, &err);
    json_object_unref(na_p);
    g_free(nplan);
    g_assert_no_error(err);
    JsonObject *na_o = json_node_get_object(na_r);
    g_assert_true(json_object_get_boolean_member(na_o, "applied"));
    char *batch_id = g_strdup(json_object_get_string_member(json_object_get_object_member(na_o, "batch"), "batch_id"));
    json_node_unref(na_r);

    JsonObject *nrm_p = json_object_new();
    json_object_set_string_member(nrm_p, "path", notes_store);
    json_object_set_string_member(nrm_p, "library", lib_dir);
    json_object_set_string_member(nrm_p, "batch_id", batch_id);
    JsonNode *nrm_r = nemalo_rpc_client_call(client, "notes.remove", nrm_p, &code, &err);
    json_object_unref(nrm_p);
    g_free(batch_id);
    g_assert_no_error(err);
    g_assert_cmpint(json_object_get_int_member(json_node_get_object(nrm_r), "total_batches"), ==, 0);
    json_node_unref(nrm_r);
    g_free(notes_in);
    g_free(notes_store);

    // Lossless compaction preview / apply -> schema_version 2.
    JsonObject *cp_p = json_object_new();
    json_object_set_string_member(cp_p, "library", lib_dir);
    json_object_set_boolean_member(cp_p, "apply", FALSE);
    JsonNode *cp_r = nemalo_rpc_client_call(client, "library.compact", cp_p, &code, &err);
    json_object_unref(cp_p);
    g_assert_no_error(err);
    JsonObject *cp_o = json_node_get_object(cp_r);
    g_assert_false(json_object_get_boolean_member(cp_o, "applied"));
    char *cplan = g_strdup(json_object_get_string_member(cp_o, "plan"));
    json_node_unref(cp_r);

    JsonObject *ca_p = json_object_new();
    json_object_set_string_member(ca_p, "library", lib_dir);
    json_object_set_boolean_member(ca_p, "apply", TRUE);
    json_object_set_string_member(ca_p, "plan", cplan);
    JsonNode *ca_r = nemalo_rpc_client_call(client, "library.compact", ca_p, &code, &err);
    json_object_unref(ca_p);
    g_free(cplan);
    g_assert_no_error(err);
    JsonObject *ca_o = json_node_get_object(ca_r);
    g_assert_true(json_object_get_boolean_member(ca_o, "applied"));
    g_assert_cmpint(json_object_get_int_member(ca_o, "journal_schema_after"), ==, 2);
    json_node_unref(ca_r);

    // Verified copy export.
    char *exp_dir = g_build_filename(tmp, "exported", NULL);
    g_assert_cmpint(g_mkdir_with_parents(exp_dir, 0700), ==, 0);
    JsonObject *exp_p = json_object_new();
    json_object_set_string_member(exp_p, "library", lib_dir);
    json_object_set_string_member(exp_p, "asset_id", asset_id);
    json_object_set_string_member(exp_p, "directory", exp_dir);
    JsonNode *exp_r = nemalo_rpc_client_call(client, "library.export", exp_p, &code, &err);
    json_object_unref(exp_p);
    g_assert_no_error(err);
    JsonObject *exp_obj = json_node_get_object(exp_r);
    const char *exp_path = json_object_get_string_member(exp_obj, "path");
    g_assert_nonnull(exp_path);
    g_assert_true(g_file_test(exp_path, G_FILE_TEST_EXISTS));
    g_assert_cmpint(json_object_get_int_member(exp_obj, "bytes"), >, 0);
    const char *exp_sha = json_object_get_string_member(exp_obj, "sha256");
    g_assert_nonnull(exp_sha);
    g_assert_cmpuint(strlen(exp_sha), ==, 64);
    json_node_unref(exp_r);

    nemalo_rpc_client_free(client);
    g_free(exp_dir);
    g_free(rep_id);
    g_free(asset_id);
    g_free(epub_path);
    g_free(lib_dir);
    g_free(tmp);
}

static void test_nav_choices_build_and_active_index(void) {
    const char *chunk_json =
        "{"
        "\"asset_id\":\"sha256:test\",\"representation\":\"epub-text/2\",\"unit\":0,\"unit_label\":\"Section 1\","
        "\"offset\":0,\"end_offset\":200,\"end_of_unit\":true,\"rate\":250,\"text\":\"Body\","
        "\"units\":["
        "  {\"index\":0,\"kind\":\"xhtml\",\"member\":\"ch1.xhtml\",\"text_bytes\":200},"
        "  {\"index\":1,\"kind\":\"xhtml\",\"member\":\"ch2.xhtml\",\"text_bytes\":200}"
        "],"
        "\"tokens\":[],\"utterances\":[]"
        "}";
    const char *nav_json =
        "{"
        "\"status\":\"extracted\","
        "\"navigation\":["
        "  {\"evidence\":\"ncx\",\"entries\":[{\"label\":\"NCX Ch\",\"order\":0,\"level\":1,\"evidence\":\"ncx\",\"status\":\"resolved\",\"unit\":0,\"offset\":0}]},"
        "  {\"evidence\":\"nav-doc\",\"entries\":["
        "    {\"label\":\"Chapter One\",\"order\":0,\"level\":1,\"evidence\":\"nav-doc\",\"status\":\"resolved\",\"unit\":0,\"offset\":0},"
        "    {\"label\":\"Section 1.2\",\"order\":1,\"level\":2,\"evidence\":\"nav-doc\",\"status\":\"resolved\",\"unit\":0,\"offset\":120},"
        "    {\"label\":\"Broken Link\",\"order\":2,\"level\":1,\"evidence\":\"nav-doc\",\"status\":\"unresolved\"},"
        "    {\"label\":\"Chapter Two\",\"order\":3,\"level\":1,\"evidence\":\"nav-doc\",\"status\":\"resolved\",\"unit\":1,\"offset\":0}"
        "  ]}"
        "]"
        "}";

    JsonParser *cp = json_parser_new();
    GError *err = NULL;
    g_assert_true(json_parser_load_from_data(cp, chunk_json, -1, &err));
    g_assert_no_error(err);
    NemaloReaderChunk *chunk = nemalo_reader_chunk_from_json(json_node_get_object(json_parser_get_root(cp)));
    g_object_unref(cp);

    JsonParser *np = json_parser_new();
    g_assert_true(json_parser_load_from_data(np, nav_json, -1, &err));
    g_assert_no_error(err);
    GPtrArray *choices = nemalo_nav_choices_build(chunk, json_node_get_object(json_parser_get_root(np)));
    g_object_unref(np);

    g_assert_cmpuint(choices->len, ==, 3);
    const NemaloNavChoice *c0 = (const NemaloNavChoice *)g_ptr_array_index(choices, 0);
    const NemaloNavChoice *c1 = (const NemaloNavChoice *)g_ptr_array_index(choices, 1);
    const NemaloNavChoice *c2 = (const NemaloNavChoice *)g_ptr_array_index(choices, 2);
    g_assert_cmpstr(c0->label, ==, "Chapter One");
    g_assert_cmpint(c0->unit, ==, 0);
    g_assert_cmpint(c0->offset, ==, 0);
    g_assert_cmpstr(c1->label, ==, "  Section 1.2");
    g_assert_cmpint(c1->unit, ==, 0);
    g_assert_cmpint(c1->offset, ==, 120);
    g_assert_cmpstr(c2->label, ==, "Chapter Two");
    g_assert_cmpint(c2->unit, ==, 1);

    g_assert_cmpuint(nemalo_nav_choices_find_active(choices, 0, 40), ==, 0);
    g_assert_cmpuint(nemalo_nav_choices_find_active(choices, 0, 120), ==, 1);
    g_assert_cmpuint(nemalo_nav_choices_find_active(choices, 1, 15), ==, 2);
    g_ptr_array_unref(choices);

    GPtrArray *fallback = nemalo_nav_choices_build(chunk, NULL);
    g_assert_cmpuint(fallback->len, ==, 2);
    g_assert_cmpstr(((const NemaloNavChoice *)g_ptr_array_index(fallback, 0))->label, ==, "1. ch1.xhtml");
    g_assert_cmpstr(((const NemaloNavChoice *)g_ptr_array_index(fallback, 1))->label, ==, "2. ch2.xhtml");
    g_ptr_array_unref(fallback);
    nemalo_reader_chunk_free(chunk);
}

static void test_wave50_defensive_reader_and_rpc_guards(void) {
    // Verify reader chunk parsing survives mismatched JSON field types and non-object elements.
    JsonParser *parser = json_parser_new();
    GError *err = NULL;
    const char *bad_json = "{\"asset_id\":123,\"rate\":\"fast\",\"units\":[null,42,{\"index\":\"x\"}],\"tokens\":[null,{\"index\":0,\"kind\":\"word\",\"text\":\"ok\",\"dwell_ms\":\"bad\"}],\"utterances\":[null]}";
    g_assert_true(json_parser_load_from_data(parser, bad_json, -1, &err));
    g_assert_no_error(err);
    NemaloReaderChunk *chunk = nemalo_reader_chunk_from_json(json_node_get_object(json_parser_get_root(parser)));
    g_assert_nonnull(chunk);
    g_assert_null(chunk->asset_id);
    g_assert_cmpint(chunk->rate, ==, NEMALO_DEFAULT_RATE);
    g_object_unref(parser);

    // Zero rate_wpm must not divide by zero or yield Inf/NaN.
    NemaloReaderState state;
    nemalo_reader_state_init(&state);
    nemalo_reader_state_load(&state, chunk);
    state.rate_wpm = 0;
    guint dwell = nemalo_reader_state_current_dwell_ms(&state);
    g_assert_cmpuint(dwell, >=, 1);
    nemalo_reader_state_clear(&state);
}

static void test_wave56_rpc_bounded_and_object_result(void) {
    // Non-object JSON-RPC result must be rejected.
    const char *non_obj = "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":\"ok\"}\n";
    GInputStream *in = g_memory_input_stream_new_from_data(non_obj, (gssize)strlen(non_obj), NULL);
    GOutputStream *out = g_memory_output_stream_new_resizable();
    NemaloRpcClient *c = nemalo_rpc_client_new_streams(in, out);
    g_object_unref(in);
    g_object_unref(out);
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(c, "speech.status", NULL, NULL, &err);
    g_assert_null(res);
    g_assert_nonnull(err);
    g_clear_error(&err);
    nemalo_rpc_client_free(c);

    // Embedded NUL byte inside response line must be rejected instead of silently truncating.
    static const char with_nul[] = "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"a\":\"x\0y\"}\n";
    in = g_memory_input_stream_new_from_data(with_nul, (gssize)(sizeof(with_nul) - 1), NULL);
    out = g_memory_output_stream_new_resizable();
    c = nemalo_rpc_client_new_streams(in, out);
    g_object_unref(in);
    g_object_unref(out);
    res = nemalo_rpc_client_call(c, "speech.status", NULL, NULL, &err);
    g_assert_null(res);
    g_assert_nonnull(err);
    g_clear_error(&err);
    nemalo_rpc_client_free(c);

    // Oversized line exceeding 16 MiB must be refused incrementally.
    gsize big_len = (16u * 1024u * 1024u) + 64u;
    char *big = g_malloc(big_len);
    memset(big, 'a', big_len - 1);
    big[big_len - 1] = '\n';
    in = g_memory_input_stream_new_from_data(big, (gssize)big_len, g_free);
    out = g_memory_output_stream_new_resizable();
    c = nemalo_rpc_client_new_streams(in, out);
    g_object_unref(in);
    g_object_unref(out);
    res = nemalo_rpc_client_call(c, "speech.status", NULL, NULL, &err);
    g_assert_null(res);
    g_assert_nonnull(err);
    g_assert_true(strstr(err->message, "16 MiB") != NULL);
    g_clear_error(&err);
    nemalo_rpc_client_free(c);

    // Multi-line pipelined stream preserves leftover bytes after '\n'.
    const char *two =
        "{\"jsonrpc\":\"2.0\",\"id\":1,\"result\":{\"first\":true}}\n"
        "{\"jsonrpc\":\"2.0\",\"id\":2,\"result\":{\"second\":true}}\n";
    in = g_memory_input_stream_new_from_data(two, (gssize)strlen(two), NULL);
    out = g_memory_output_stream_new_resizable();
    c = nemalo_rpc_client_new_streams(in, out);
    g_object_unref(in);
    g_object_unref(out);
    res = nemalo_rpc_client_call(c, "first", NULL, NULL, &err);
    g_assert_no_error(err);
    g_assert_nonnull(res);
    json_node_unref(res);
    res = nemalo_rpc_client_call(c, "second", NULL, NULL, &err);
    g_assert_no_error(err);
    g_assert_nonnull(res);
    json_node_unref(res);
    nemalo_rpc_client_free(c);
}

static void test_wave71_prefs_mode_and_rpc_id_mismatch_close(void) {
    char *dir = g_dir_make_tmp("nemalo-wave71-XXXXXX", NULL);
    g_assert_nonnull(dir);
    char *path = g_build_filename(dir, "desktop-prefs.json", NULL);
    NemaloDesktopPrefs prefs;
    nemalo_prefs_defaults(&prefs);
    prefs.font_size_pt = 22;
    nemalo_prefs_save(&prefs, path);
    GStatBuf st;
    g_assert_cmpint(g_stat(path, &st), ==, 0);
    g_assert_cmpuint(st.st_mode & 0777, ==, 0600);
    // Overflowing int64 value must clamp safely to [14, 34] instead of wrapping.
    const char *huge = "{\"font_size\": 4294967300, \"measure_index\": -5, \"rate_wpm\": 9999999999}";
    g_assert_true(g_file_set_contents(path, huge, -1, NULL));
    nemalo_prefs_load(&prefs, path);
    g_assert_cmpint(prefs.font_size_pt, ==, 34);
    g_assert_cmpint(prefs.measure_index, ==, 0);
    g_assert_cmpint(prefs.rate_wpm, ==, NEMALO_MAX_RATE);
    nemalo_prefs_clear(&prefs);
    g_unlink(path);
    g_rmdir(dir);
    g_free(path);
    g_free(dir);

    const char *bad_id = "{\"jsonrpc\":\"2.0\",\"id\":99,\"result\":{}}\n";
    GInputStream *in = g_memory_input_stream_new_from_data(bad_id, (gssize)strlen(bad_id), NULL);
    GOutputStream *out = g_memory_output_stream_new_resizable();
    NemaloRpcClient *c = nemalo_rpc_client_new_streams(in, out);
    g_object_unref(in);
    g_object_unref(out);
    GError *err = NULL;
    g_assert_null(nemalo_rpc_client_call(c, "speech.status", NULL, NULL, &err));
    g_assert_nonnull(err);
    g_clear_error(&err);
    // Stream must now be closed after id mismatch.
    g_assert_null(nemalo_rpc_client_call(c, "speech.status", NULL, NULL, &err));
    g_assert_nonnull(err);
    g_assert_true(strstr(err->message, "closed") != NULL);
    g_clear_error(&err);
    nemalo_rpc_client_free(c);
}

static gpointer rpc_malformed_worker(gpointer data) {
    NemaloRpcClient *c = (NemaloRpcClient *)data;
    GError *err = NULL;
    JsonNode *res = nemalo_rpc_client_call(c, "speech.status", NULL, NULL, &err);
    g_assert_null(res);
    g_assert_nonnull(err);
    g_clear_error(&err);
    return NULL;
}

static void test_wave72_rpc_concurrent_malformed_close(void) {
    const char *bad_json = "not-json\n";
    GInputStream *in = g_memory_input_stream_new_from_data(bad_json, (gssize)strlen(bad_json), NULL);
    GOutputStream *out = g_memory_output_stream_new_resizable();
    NemaloRpcClient *c = nemalo_rpc_client_new_streams(in, out);
    g_object_unref(in);
    g_object_unref(out);

    GThread *t1 = g_thread_new("rpc-w1", rpc_malformed_worker, c);
    GThread *t2 = g_thread_new("rpc-w2", rpc_malformed_worker, c);
    g_thread_join(t1);
    g_thread_join(t2);

    GError *err = NULL;
    g_assert_null(nemalo_rpc_client_call(c, "speech.status", NULL, NULL, &err));
    g_assert_nonnull(err);
    g_assert_true(strstr(err->message, "closed") != NULL);
    g_clear_error(&err);
    nemalo_rpc_client_free(c);
}

#define BOUND_REPLY(id, json) "{\"jsonrpc\":\"2.0\",\"id\":" #id ",\"result\":" json "}\n"
#define BOUND_OPEN \
    BOUND_REPLY(1, "{\"status\":\"initialized\",\"root\":\"/a\",\"library_id\":\"A\"}") \
    BOUND_REPLY(2, "{\"enabled\":true,\"library\":\"/a\",\"library_id\":\"A\",\"bookmarks\":[{\"asset_id\":\"x\",\"note\":\"before\"}]}") \
    BOUND_REPLY(3, "{\"target\":\"first\"}")
#define BOUND_SAVED BOUND_REPLY(4, "{\"bookmark_id\":\"m\",\"target\":\"second\",\"receipt\":\"one\"}")

static void test_bookmark_sessions(void) {
    g_autoptr(JsonObject) hello = json_object_new();
    JsonArray *methods = json_array_new();
    json_object_set_array_member(hello, "methods", methods);
    json_array_add_string_element(methods, "bookmarks.save");
    json_array_add_string_element(methods, "bookmarks.note");
    g_assert_false(nemalo_bookmark_supported(hello));
    json_array_add_string_element(methods, "bookmarks.bound.bind");
    json_array_add_string_element(methods, "bookmarks.bound.save");
    json_array_add_string_element(methods, "bookmarks.bound.note");
    g_assert_false(nemalo_bookmark_supported(hello));
    json_array_add_string_element(methods, "bookmarks.bound.release");
    g_assert_true(nemalo_bookmark_supported(hello));

    static const struct {
        const char *responses, *draft;
        NemaloBookmarkOutcome expected;
        bool sent_note;
    } cases[] = {
        {BOUND_OPEN, "lost save", NEMALO_BOOKMARK_UNKNOWN, false},
        {BOUND_OPEN BOUND_REPLY(4, "{\"bookmark_id\":\"m\"}"), "", NEMALO_BOOKMARK_LOCATION_ONLY, false},
        {BOUND_OPEN BOUND_REPLY(4, "{\"bookmark_id\":\"m\",\"target\":\"first\",\"receipt\":\"one\"}"),
            "no rotation", NEMALO_BOOKMARK_LOCATION_ONLY, false},
        {BOUND_OPEN BOUND_SAVED, "lost note", NEMALO_BOOKMARK_NOTE_UNKNOWN, true},
        {BOUND_OPEN BOUND_SAVED "{\"jsonrpc\":\"2.0\",\"id\":5,\"error\":{\"code\":-32001,\"message\":\"stale\"}}\n",
            "stale note", NEMALO_BOOKMARK_NOTE_UNKNOWN, true},
        {BOUND_OPEN BOUND_SAVED BOUND_REPLY(5, "{\"bookmark_id\":\"other\"}"),
            "other", NEMALO_BOOKMARK_NOTE_UNKNOWN, true},
        {BOUND_OPEN BOUND_SAVED BOUND_REPLY(5, "{\"status\":\"released\"}"), "", NEMALO_BOOKMARK_SAVED, false},
        {BOUND_OPEN BOUND_SAVED BOUND_REPLY(5, "{\"status\":\"released\"}"), " \t\u3000", NEMALO_BOOKMARK_SAVED, false},
        {BOUND_OPEN BOUND_SAVED BOUND_REPLY(5, "{\"bookmark_id\":\"m\"}") BOUND_REPLY(6, "{\"status\":\"released\"}"),
            " reader draft ", NEMALO_BOOKMARK_SAVED, true}
    };
    NemaloReaderChunk chunk = {.asset_id = "x", .representation = "epub-text/2", .representation_id = "rep"};
    NemaloReaderState reader = {.chunk = &chunk};
    for (guint i = 0; i < G_N_ELEMENTS(cases); i++) {
        g_autoptr(GInputStream) in = g_memory_input_stream_new_from_data(cases[i].responses, -1, NULL);
        g_autoptr(GOutputStream) out = g_memory_output_stream_new_resizable();
        NemaloRpcClient *rpc = nemalo_rpc_client_new_streams(in, out);
        NemaloBookmarkSession *session = NULL;
        g_assert_true(nemalo_bookmark_open(rpc, "/a", "A", "x", true, &session));
        g_assert_nonnull(session);
        GMemoryOutputStream *written = G_MEMORY_OUTPUT_STREAM(out);
        gsize before = g_memory_output_stream_get_data_size(written);
        g_assert_cmpint(nemalo_bookmark_save(session, rpc, "/b", "A", &reader, ""), ==, NEMALO_BOOKMARK_INACTIVE);
        g_assert_cmpint(nemalo_bookmark_save(session, rpc, "/a", "B", &reader, ""), ==, NEMALO_BOOKMARK_INACTIVE);
        NemaloRpcClient *replacement = nemalo_rpc_client_new_streams(in, out);
        g_assert_cmpint(nemalo_bookmark_save(session, replacement, "/a", "A", &reader, ""), ==, NEMALO_BOOKMARK_INACTIVE);
        g_assert_cmpuint(g_memory_output_stream_get_data_size(written), ==, before);
        g_assert_cmpint(nemalo_bookmark_save(session, rpc, "/a", "A", &reader, cases[i].draft), ==, cases[i].expected);
        if (cases[i].expected != NEMALO_BOOKMARK_SAVED) {
            before = g_memory_output_stream_get_data_size(written);
            g_assert_cmpint(nemalo_bookmark_save(session, rpc, "/a", "A", &reader, ""), ==, NEMALO_BOOKMARK_INACTIVE);
            g_assert_cmpuint(g_memory_output_stream_get_data_size(written), ==, before);
        }
        nemalo_bookmark_close(session);
        g_autofree char *wire = g_strndup(g_memory_output_stream_get_data(written), g_memory_output_stream_get_data_size(written));
        g_assert_nonnull(strstr(wire, "\"prior_note\":\"before\""));
        g_assert_null(strstr(wire, "\"bookmarks.save\""));
        g_assert_null(strstr(wire, "\"bookmarks.note\""));
        g_assert_true((strstr(wire, "\"bookmarks.bound.note\"") != NULL) == cases[i].sent_note);
        if (cases[i].expected == NEMALO_BOOKMARK_SAVED) {
            g_assert_nonnull(strstr(wire, "\"target\":\"second\""));
        }
        nemalo_rpc_client_free(replacement);
        nemalo_rpc_client_free(rpc);
    }
}

static void test_bookmark_cancel_and_reopen(void) {
    static const char responses[] = BOUND_OPEN
        BOUND_REPLY(4, "{\"status\":\"released\"}")
        BOUND_REPLY(5, "{\"status\":\"initialized\",\"root\":\"/a\",\"library_id\":\"B\"}")
        BOUND_REPLY(6, "{\"status\":\"initialized\",\"root\":\"/a\",\"library_id\":\"A\"}")
        BOUND_REPLY(7, "{\"enabled\":true,\"library\":\"/a\",\"library_id\":\"A\",\"bookmarks\":[]}")
        BOUND_REPLY(8, "{\"target\":\"fresh\"}")
        BOUND_REPLY(9, "{\"status\":\"released\"}");
    g_autoptr(GInputStream) in = g_memory_input_stream_new_from_data(responses, -1, NULL);
    g_autoptr(GOutputStream) out = g_memory_output_stream_new_resizable();
    NemaloRpcClient *rpc = nemalo_rpc_client_new_streams(in, out);
    NemaloBookmarkSession *candidate = NULL;
    g_assert_true(nemalo_bookmark_open(rpc, "/a", "A", "x", true, &candidate));
    g_assert_nonnull(candidate);
    // Failed reader.load or a cancelled open releases the candidate without a save.
    nemalo_bookmark_close(candidate);
    g_assert_false(nemalo_bookmark_open(rpc, "/a", "A", "x", true, &candidate));
    g_assert_null(candidate);
    g_assert_true(nemalo_bookmark_open(rpc, "/a", "A", "x", true, &candidate));
    g_assert_nonnull(candidate);
    nemalo_bookmark_close(candidate);
    GMemoryOutputStream *written = G_MEMORY_OUTPUT_STREAM(out);
    g_autofree char *wire = g_strndup(g_memory_output_stream_get_data(written), g_memory_output_stream_get_data_size(written));
    g_assert_nonnull(strstr(wire, "\"target\":\"first\""));
    g_assert_nonnull(strstr(wire, "\"target\":\"fresh\""));
    g_assert_null(strstr(wire, "bookmarks.bound.save"));
    nemalo_rpc_client_free(rpc);
}

static void test_bookmark_reader_gate_and_shutdown(void) {
    static const char responses[] = BOUND_OPEN
        BOUND_REPLY(4, "{\"status\":\"initialized\",\"root\":\"/a\",\"library_id\":\"A\"}")
        BOUND_REPLY(5, "{\"enabled\":false,\"library\":\"/a\",\"library_id\":\"B\",\"bookmarks\":[]}")
        BOUND_REPLY(6, "{\"status\":\"initialized\",\"root\":\"/a\",\"library_id\":\"A\"}")
        BOUND_REPLY(7, "{\"enabled\":false,\"library\":\"/a\",\"library_id\":\"A\",\"bookmarks\":[]}")
        BOUND_REPLY(8, "{\"status\":\"initialized\",\"root\":\"/a\",\"library_id\":\"A\"}");
    g_autoptr(GInputStream) in = g_memory_input_stream_new_from_data(responses, -1, NULL);
    g_autoptr(GOutputStream) out = g_memory_output_stream_new_resizable();
    NemaloRpcClient *rpc = nemalo_rpc_client_new_streams(in, out);
    NemaloBookmarkSession *candidate = NULL;
    g_assert_true(nemalo_bookmark_open(rpc, "/a", "A", "x", true, &candidate));
    g_assert_nonnull(candidate);
    GMemoryOutputStream *written = G_MEMORY_OUTPUT_STREAM(out);
    gsize before = g_memory_output_stream_get_data_size(written);
    g_clear_pointer(&candidate, nemalo_bookmark_discard);
    g_assert_cmpuint(g_memory_output_stream_get_data_size(written), ==, before);

    // Even a disabled list must match the library identity.
    g_assert_false(nemalo_bookmark_open(rpc, "/a", "A", "x", true, &candidate));
    g_assert_null(candidate);
    g_assert_true(nemalo_bookmark_open(rpc, "/a", "A", "x", true, &candidate));
    g_assert_null(candidate);
    g_assert_true(nemalo_bookmark_open(rpc, "/a", "A", "x", false, &candidate));
    g_assert_null(candidate);
    nemalo_rpc_client_free(rpc);
}

#undef BOUND_SAVED
#undef BOUND_OPEN
#undef BOUND_REPLY

int main(int argc, char **argv) {
    g_test_init(&argc, &argv, NULL);
    g_test_add_func("/nemalo/reader/bookmark_sessions", test_bookmark_sessions);
    g_test_add_func("/nemalo/reader/bookmark_cancel_and_reopen", test_bookmark_cancel_and_reopen);
    g_test_add_func("/nemalo/reader/bookmark_reader_gate_and_shutdown", test_bookmark_reader_gate_and_shutdown);
    g_test_add_func("/nemalo/library/holdings_pages", test_holdings_pages);
    g_test_add_func("/nemalo/theme/wcag_and_cycling", test_theme_wcag_and_cycling);
    g_test_add_func("/nemalo/reader/state_machine", test_reader_state_machine);
    g_test_add_func("/nemalo/reader/nav_choices", test_nav_choices_build_and_active_index);
    g_test_add_func("/nemalo/reader/wave50_defensive_guards", test_wave50_defensive_reader_and_rpc_guards);
    g_test_add_func("/nemalo/prefs/round_trip", test_desktop_prefs_round_trip);
    g_test_add_func("/nemalo/rpc/in_memory_streams", test_in_memory_rpc_streams);
    g_test_add_func("/nemalo/rpc/wave56_bounded_and_object_result", test_wave56_rpc_bounded_and_object_result);
    g_test_add_func("/nemalo/wave71/prefs_mode_and_rpc_close", test_wave71_prefs_mode_and_rpc_id_mismatch_close);
    g_test_add_func("/nemalo/wave72/rpc_concurrent_malformed_close", test_wave72_rpc_concurrent_malformed_close);
    g_test_add_func("/nemalo/core/locator", test_core_locator);
    g_test_add_func("/nemalo/rpc/live_go_core_round_trip", test_live_go_core_round_trip);
    return g_test_run();
}
