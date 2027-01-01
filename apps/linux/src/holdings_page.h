#ifndef NEMALO_HOLDINGS_PAGE_H
#define NEMALO_HOLDINGS_PAGE_H

#include <glib.h>

/* Match the library.holdings request bounds. The core validates every query. */
enum { HOLDINGS_PAGE_SIZE = 100, HOLDINGS_LAST_OFFSET = 100000 };

typedef struct {
    int previous;
    int next;
    gboolean refine;
} HoldingsPage;

static inline HoldingsPage holdings_page(int offset, guint count, gint64 total) {
    HoldingsPage page = { .previous = -1, .next = -1 };
    if (offset > 0) page.previous = MAX(0, offset - HOLDINGS_PAGE_SIZE);
    if (count == HOLDINGS_PAGE_SIZE && total > (gint64)offset + count) {
        if (offset <= HOLDINGS_LAST_OFFSET - HOLDINGS_PAGE_SIZE)
            page.next = offset + HOLDINGS_PAGE_SIZE;
        else
            page.refine = TRUE;
    }
    return page;
}

#endif
