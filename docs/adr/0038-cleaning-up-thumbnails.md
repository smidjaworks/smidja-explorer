# 0038: Cleaning up the thumbnails of files that are gone

Status: Accepted (2026-11-25). The owner asked for a clean-up job for files deleted outside the app, run on a schedule, and decided that how often it runs is a setting in the app itself, not a fixed value. Gathers what the amendment of 2026-11-25 to [0031](0031-stores-for-thumbnails-and-vectors.md) built; that amendment keeps the storage details.

## Context

Thumbnails live in `thumbs.db`, the files in `library.db` ([0031](0031-stores-for-thumbnails-and-vectors.md)). Two files cannot share a foreign key, so when a file's row goes, nothing in SQLite takes its thumbnails and preview with it. Files deleted, moved or renamed outside the app, folders pruned after 30 days ([0020](0020-explorer-navigation.md)), a crash between two writes: each can leave thumbnails nobody shows. At 150,000 images a thumbnail is 2.6 KB to 10 KB, so orphans are not dangerous, only wasted room, but they grow without bound over years.

| Option | For | Against |
|---|---|---|
| Delete thumbnails only where file rows are deleted | Exact, immediate | Misses crashes and a `library.db` made anew |
| A sweep on a fixed schedule | Catches everything | The right interval depends on how much the owner tidies outside the app |
| A sweep whose interval is a setting, plus deletion where rows go | Both | One more setting |

## Decision

**Both: thumbnails are deleted where file rows are deleted, and a sweep catches the rest, on an interval the owner sets in the app.**

- Every path that deletes file rows deletes their thumbnails and preview at once (the missing-files list, pruning visited folders).
- The sweep compares the file IDs of `thumbs.db` with the rows of `library.db` and deletes thumbnails of IDs with no row. File IDs are never reused, so a sweep can never take a live file's thumbnail.
- **The interval is a setting:** Settings › Data and thumbnails › "Clean up thumbnails": every day, every week (default), every month. It is checked in Go, stored in the settings of `library.db`, and a machine that was off catches up at its next start.
- **"Clean up now"** runs one at once, whatever the interval.
- The settings show the last run: its date, the thumbnails removed and the room they took.
- The sweep is background work: it rests between pages, and waits while background work is held (the owner's pause, the governor, a failed write) ([0021](0021-activity-aware-background-work.md)).
- Freed room goes back to the disk in short incremental steps, never a full `VACUUM` while the app runs (details in [0031](0031-stores-for-thumbnails-and-vectors.md), amended 2026-11-25).
- The sweep deletes rows in the app's own databases only. It never touches the owner's files ([0033](0033-deleting-is-an-option-with-guards.md)).

## Consequences

- The default, weekly, keeps the waste small with one short run a week; an owner who tidies a lot in Explorer can choose daily, one who rarely does, monthly.
- A new interval is a new value of the setting, checked in Go; the UI only offers the values Go accepts.
- `vectors.db` gets the same treatment when it exists (phase 4): its rows are keyed by file ID the same way.
