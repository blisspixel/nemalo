# 0121: path containment uses file identity

Status: accepted with this implementation, 2026-12-05. Issues 105 and 112.

## Decision

One comparison, `safeio.Contains`, reports whether a path is a directory or
lies inside it. It uses the path as given, the longest existing prefix
resolved through links, case-insensitive comparison on Windows and macOS,
and file identity of an existing ancestor. The directory itself is inside.
A parent reached with `..` is not.

Import uses that comparison for the source. A file reached through a link
into the library is refused, and nothing is journaled.

Export and bookmark export use it for the library control directory. A
destination that is `.nemalo`, or a link to it, is refused before any file
is created. Acquire and catalog fetch refuse an output path that has a
`.nemalo` element on the given path or on that resolved prefix, so a packet
or catalog file is not created there. A snapshot destination already had to
lie outside the inventoried root; that check now uses the same comparison.

The read-only MCP path gate still refuses a lexically out-of-scope path
before any filesystem access. After a path is inside a scope lexically, the
resolved path must pass `Contains`. Listing a job still uses the lexical
check, because those paths were admitted by the gate.

The MP4 sample helper that was also named `within` is `locationInside`. It
is a byte-range check, not a directory check. Configuration overlap and the
native-check layout stay on their existing lexical checks. Configuration
paths need not exist, and the native check compares paths for a named OS
rather than the OS running the test.

## Consequences

An unknown file is not written into `.nemalo` by these commands, so the
library is not left `needs_review` by its own export, bookmark export, or
acquire. A source that is only inside the library once links are resolved
is not imported. Directory locations can still change. A hostile mount or
another process running as the same user is outside this comparison
([decision 0008](0008-filesystem-and-display-boundaries.md)).
