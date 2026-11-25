# 0038: Cleaning up the thumbnails of files that are gone

Status: Accepted. The storage details are in [0031](0031-stores-for-thumbnails-and-vectors.md).

## Context

Thumbnails live in `thumbs.db`, files in `library.db`, with no foreign key between them. Files changed outside the app, folders pruned after 30 days ([0020](0020-explorer-navigation.md)) and crashes between two writes leave orphans that grow without bound.

## Decision

**Thumbnails are deleted where file rows are deleted, and a sweep catches the rest on an interval the owner sets in the app.**

- Every path that deletes file rows deletes their thumbnails and preview at once (the missing-files list, pruning visited folders).
- The sweep compares the file IDs of `thumbs.db` with the rows of `library.db` and deletes thumbnails of IDs with no row. File IDs are never reused, so it never takes a live file's thumbnail.
- **The interval is a setting**: Settings › Data and thumbnails › "Clean up thumbnails": every day, every week (default), every month. Stored in the settings of `library.db` and checked in Go (`cleanup_setting`); the UI offers only values Go accepts.
- **When it runs**: the app looks two minutes after the first screen is ready, then every three hours. A run is due when the last one is older than the interval or the clock was set back before it, so a machine that was off catches up at its next start. **"Clean up now"** runs one at once.
- The settings (board 7) show the last run, stored with its time, files and bytes: "Last cleaned Nov 25, 2026: 1,204 thumbnails, 84 MB", the bytes being the room the deleted rows took. The event `thumbs.cleanup` says when a run starts and ends.
- The sweep is background work: it rests between pages and waits while background work is held (the owner's pause, the governor, a failed write) ([0021](0021-activity-aware-background-work.md)).
- Freed room goes back to the disk in short incremental steps, never a full `VACUUM` while the app runs.
- The sweep deletes rows in the app's own databases only, never the owner's files ([0033](0033-deleting-is-an-option-with-guards.md)).
- `vectors.db` gets the same treatment when embeddings arrive (phase 4); its rows are keyed by file ID the same way.

## Alternatives considered

Rejected: deleting only where rows go (misses crashes and a `library.db` made anew), a fixed schedule (the right interval depends on the owner's tidying).

## Consequences

- Weekly keeps the waste small with one short run; daily or monthly suit more or less tidying in Explorer.
