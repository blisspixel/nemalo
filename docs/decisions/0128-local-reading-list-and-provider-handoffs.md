# 0128: Local reading list with Libby and Palace title handoffs

Date: 2026-12-21
Status: Accepted

## Context

Users who read across personal holdings and public-library lending catalogs
need a way to track titles they want to read, distinguish books available
locally offline from external lending titles, and deliberately open an external
title in its provider reader without turning over library card numbers, PINs, or
reading history to Nemalo.

## Decision

Add a first bounded, strictly offline reading-list slice (`nemalo reading-list`):

1. **User-owned file outside `.nemalo/`:**
   - Reading lists live in explicit user-chosen JSON files
     (`nemalo-reading-list/1`), never inside `.nemalo/`, library `assets/`, or
     `cleanup/`. Path checks via `internal/safeio` refuse both lexical and
     symlink/junction paths resolving into those protected directories, and
     writes use exclusive temporary files with sync and atomic rename.
   - Because reading lists are personal user state like bookmarks, MCP tools do
     not read or modify them.

2. **Explicit external handoffs versus local holdings:**
   - An entry is either `external_handoff` (with a validated `https://` URL and
     explicit provider `libby`, `palace`, or `library_catalog`) or
     `local_holding` (with an explicit `sha256:` asset ID).
   - Provider URL rules require `https://`, no embedded credentials, no
     whitespace or control characters, at most 2048 bytes, and public-network
     hosts (refusing `localhost`, `.localhost`, `.local`, loopback, private,
     link-local, multicast, and unspecified IP addresses). `libby` permits
     `share.libbyapp.com`, `libbyapp.com`, and `www.libbyapp.com`; `palace`
     permits `thepalaceproject.org` and `*.thepalaceproject.org`;
     `library_catalog` permits any public HTTPS library catalog host.
   - `reading-list status` resolves strictly offline. External handoffs always
     report `action_state: "open_in_provider"` and
     `availability: "availability_unknown"`. They are never matched to local
     holdings by title or author strings. Only `local_holding` entries whose
     exact `asset_id` exists in an initialized library report
     `action_state: "read_offline"` (`availability: "local_held"`).

3. **Zero network requests, credentials, or implicit opening:**
   - Adding, removing, inspecting, or previewing a reading-list entry makes zero
     network requests, follows no redirects, and stores no patron account
     credentials or tokens.
   - `reading-list open` previews by default without `--apply`. With `--apply`,
     an external handoff revalidates the `https://` URL and delegates to
     `internal/launch` (`URL` / `WithURL`) via argument arrays or native open
     calls without a shell; a local holding delegates to verified-copy
     `library open`.

## Consequences

- External lending references sit cleanly beside local offline books with clear
  provenance and no guessed availability or inferred ownership.
- Ordinary offline reading, search, and bookmarks stay unaffected if external
  providers change or network connectivity is absent.
- Any future patron-account integration remains out of scope without a separate
  approved decision.
