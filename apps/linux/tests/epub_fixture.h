#ifndef NEMALO_TEST_EPUB_H
#define NEMALO_TEST_EPUB_H

#include <glib.h>
#include <stdint.h>
#include <string.h>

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

#endif
