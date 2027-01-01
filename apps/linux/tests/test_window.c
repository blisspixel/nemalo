// Drive the real GTK window over a dedicated Xvfb display. Use only the
// synthetic EPUB and the disposable HOME created by the window-test target.
#include "../src/window.h"
#include "epub_fixture.h"

#include <glib/gstdio.h>
#include <signal.h>

static void pump(void) {
    for (int i = 0; i < 32 && g_main_context_pending(NULL); i++) {
        g_main_context_iteration(NULL, FALSE);
    }
}

static GtkWidget *find_widget(GtkWidget *w, GType type, const char *text) {
    if (g_type_is_a(G_OBJECT_TYPE(w), type)) {
        if (type == GTK_TYPE_BUTTON && !g_strcmp0(gtk_button_get_label(GTK_BUTTON(w)), text)) return w;
        if (type == GTK_TYPE_LABEL && g_str_has_prefix(gtk_label_get_text(GTK_LABEL(w)), text)) return w;
        if (type == GTK_TYPE_ENTRY) {
            const char *hint = gtk_entry_get_placeholder_text(GTK_ENTRY(w));
            if (hint && g_str_has_prefix(hint, text)) return w;
        }
        if (type == GTK_TYPE_LIST_BOX && gtk_widget_has_css_class(w, text)) return w;
    }
    for (GtkWidget *child = gtk_widget_get_first_child(w); child; child = gtk_widget_get_next_sibling(child)) {
        GtkWidget *match = find_widget(child, type, text);
        if (match) return match;
    }
    return NULL;
}

static GtkWidget *control(GtkWidget *win, GType type, const char *text) {
    GtkWidget *w = find_widget(win, type, text);
    if (!w) g_error("Missing %s: %s", g_type_name(type), text);
    return w;
}

static void click(GtkWidget *win, const char *name) {
    GtkWidget *button = control(win, GTK_TYPE_BUTTON, name);
    if (!gtk_widget_is_sensitive(button) || !gtk_widget_get_mapped(button))
        g_error("Cannot activate %s", name);
    g_signal_emit_by_name(button, "clicked");
    pump();
}

static void page(GtkWidget *win, int index) {
    GtkListBox *nav = GTK_LIST_BOX(control(win, GTK_TYPE_LIST_BOX, "navigation-sidebar"));
    GtkListBoxRow *row = gtk_list_box_get_row_at_index(nav, index);
    g_assert_nonnull(row);
    gtk_list_box_select_row(nav, row);
    pump();
}

static GtkEditable *field(GtkWidget *win, const char *hint) {
    return GTK_EDITABLE(control(win, GTK_TYPE_ENTRY, hint));
}

static void open_fixture(GtkWidget *win, const char *root, const char *epub) {
    g_assert_cmpint(g_mkdir(root, 0700), ==, 0);
    page(win, 0);
    gtk_editable_set_text(field(win, "Choose or enter a local library"), root);
    click(win, "Open / Initialize");
    click(win, "Enable Bookmarks");
    page(win, 3);
    gtk_editable_set_text(field(win, "Select a local EPUB"), epub);
    click(win, "Preview Plan");
    click(win, "Apply Plan");
    page(win, 1);
    GtkWidget *meta = control(win, GTK_TYPE_LABEL, "EPUB  |");
    GtkListBoxRow *row = GTK_LIST_BOX_ROW(gtk_widget_get_ancestor(meta, GTK_TYPE_LIST_BOX_ROW));
    g_assert_nonnull(row);
    GtkListBox *list = GTK_LIST_BOX(gtk_widget_get_ancestor(meta, GTK_TYPE_LIST_BOX));
    gtk_list_box_select_row(list, row);
    click(win, "Open in Reader");
    g_assert_true(gtk_widget_get_mapped(control(win, GTK_TYPE_BUTTON, "Bookmark")));
}

static char *journal(const char *root) {
    g_autofree char *path = g_build_filename(root, ".nemalo", "bookmarks.jsonl", NULL);
    char *data = NULL;
    g_assert_true(g_file_get_contents(path, &data, NULL, NULL));
    return data;
}

static void shortcut(GtkWidget *win, GtkEditable *draft) {
    GtkWidget *button = control(win, GTK_TYPE_BUTTON, "Bookmark");
    g_assert_true(gtk_widget_is_sensitive(button));
    g_assert_true(gtk_widget_grab_focus(button));
    pump();
    // XTEST sends real key events only to this isolated virtual display.
    g_autoptr(GError) error = NULL;
    g_autoptr(GSubprocess) focus = g_subprocess_new(G_SUBPROCESS_FLAGS_NONE, &error,
        "/usr/bin/xdotool", "search", "--onlyvisible", "--name", "^Nemalo$",
        "windowfocus", "--sync", NULL);
    g_assert_no_error(error);
    g_assert_true(g_subprocess_wait_check(focus, NULL, &error));
    pump();
    g_autoptr(GSubprocess) keys = g_subprocess_new(G_SUBPROCESS_FLAGS_NONE, &error,
        "/usr/bin/xdotool", "key", "ctrl+b", NULL);
    g_assert_no_error(error);
    g_assert_true(g_subprocess_wait_check(keys, NULL, &error));
    gint64 deadline = g_get_monotonic_time() + 5 * G_TIME_SPAN_SECOND;
    while (*gtk_editable_get_text(draft) && g_get_monotonic_time() < deadline) {
        pump();
        g_usleep(10000);
    }
    g_assert_cmpstr(gtk_editable_get_text(draft), ==, "");
}

int main(void) {
    signal(SIGPIPE, SIG_IGN);
    const char *home = g_getenv("NEMALO_WINDOW_HOME");
    g_assert_nonnull(home);
    g_assert_cmpstr(home, ==, g_getenv("HOME"));
    g_assert_nonnull(g_getenv("NEMALO_CORE_BIN"));
    g_assert_true(g_file_test(g_getenv("NEMALO_CORE_BIN"), G_FILE_TEST_IS_EXECUTABLE));
    g_autofree char *epub = g_build_filename(home, "sample.epub", NULL);
    g_autofree char *a = g_build_filename(home, "library-a", NULL);
    g_autofree char *b = g_build_filename(home, "library-b", NULL);
    write_synthetic_epub(epub, "Two library fixture", "The original text remains in both libraries.");

    adw_init();
    g_autoptr(AdwApplication) app = adw_application_new("dev.nemalo.WindowTest", G_APPLICATION_NON_UNIQUE);
    g_assert_true(g_application_register(G_APPLICATION(app), NULL, NULL));
    GtkWidget *win = nemalo_window_new(app);
    gtk_window_present(GTK_WINDOW(win));
    gtk_test_widget_wait_for_draw(win);
    open_fixture(win, a, epub);
    GtkEditable *draft = field(win, "Optional bookmark note");
    gtk_editable_set_text(draft, "Alpha draft");
    shortcut(win, draft);
    g_autofree char *first = journal(a);
    g_assert_nonnull(strstr(first, "Alpha draft"));
    g_print("GTK: imported A, opened the reader and saved with Ctrl+B\n");

    gtk_editable_set_text(draft, "Unsaved in A");
    open_fixture(win, b, epub);
    GtkWidget *button = control(win, GTK_TYPE_BUTTON, "Bookmark");
    g_assert_false(gtk_widget_is_sensitive(button));
    g_assert_cmpstr(gtk_editable_get_text(draft), ==, "Unsaved in A");
    gtk_editable_set_text(draft, "");
    gtk_editable_set_text(draft, "Beta draft");
    click(win, "Bookmark");
    g_assert_cmpstr(gtk_editable_get_text(draft), ==, "");
    g_autofree char *second = journal(b);
    g_assert_nonnull(strstr(second, "Beta draft"));
    g_assert_null(strstr(second, "Alpha draft"));
    g_assert_null(strstr(second, "Unsaved in A"));
    gtk_editable_set_text(draft, "   ");
    click(win, "Bookmark");
    g_autofree char *unchanged = journal(b);
    g_autofree char *original = journal(a);
    g_assert_cmpstr(unchanged, ==, second);
    g_assert_cmpstr(original, ==, first);
    g_print("GTK: same EPUB in B, previous draft blocked, button save and blank note verified\n");
    gtk_window_destroy(GTK_WINDOW(win));
    pump();
    return 0;
}
