#ifndef NEMALO_BOOKMARK_SESSION_H
#define NEMALO_BOOKMARK_SESSION_H

#include "reader_state.h"
#include "rpc_client.h"

typedef struct NemaloBookmarkSession NemaloBookmarkSession;

typedef enum {
    NEMALO_BOOKMARK_INACTIVE,
    NEMALO_BOOKMARK_UNKNOWN,
    NEMALO_BOOKMARK_LOCATION_ONLY,
    NEMALO_BOOKMARK_NOTE_UNKNOWN,
    NEMALO_BOOKMARK_SAVED
} NemaloBookmarkOutcome;

bool nemalo_bookmark_has_note(const char *draft);
bool nemalo_bookmark_supported(JsonObject *hello);
/* True permits reader.load. A verified library can still be read when
 * bookmarks are unavailable, in which case *session is NULL. */
bool nemalo_bookmark_open(NemaloRpcClient *rpc, const char *root, const char *library_id,
                          const char *asset_id, bool supported, NemaloBookmarkSession **session);
void nemalo_bookmark_close(NemaloBookmarkSession *session);
void nemalo_bookmark_discard(NemaloBookmarkSession *session);
NemaloBookmarkOutcome nemalo_bookmark_save(
    NemaloBookmarkSession *session, NemaloRpcClient *rpc,
    const char *root, const char *library_id, const NemaloReaderState *reader, const char *draft);

#endif
