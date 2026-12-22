# 0031: The stores of `thumbs.db` and `vectors.db`

Status: Accepted. Adds to [0004](0004-thumbnail-cache-and-asset-handler.md), [0017](0017-storage-layout-and-query-strategy.md), [0027](0027-embeddings-in-their-own-file.md) and [0029](0029-bun-and-sql-migrations.md).

## Context

`thumbs.db` and `vectors.db` use the driver and migration scheme of [0029](0029-bun-and-sql-migrations.md); this record covers what differs and their tables.

## Decision

### One package opens and migrates every file

`internal/sqlitedb` holds the connection (WAL, `synchronous=NORMAL`, foreign keys on, busy timeout 10 s, transactions that take the write lock at once, reads through a memory map of up to 1 GiB shared by the connections) and the migration steps. A store's file (`sqlitedb.Open`) copies its write-ahead log into the file in the background every 5 seconds (`wal_autocheckpoint` 0 and a passive checkpoint), so no writer waits for the copy and the flush of the whole file; the store closes it with `sqlitedb.Close`, which stops that and lets the last connection copy the rest. `REFLIB_SLOW_QUERY_MS` logs every query slower than that many milliseconds, for finding what is slow on a large library. A store gives it a `Schema`: its embedded `migrations/` folder, that folder's place in the repository, and its options: the copy before a change, and the page size and incremental vacuum (below). `sqlitelib`, `sqlitethumbs` and `sqlitevec` each export `Schema`, `FileName` and `Open(ctx, path)` (`sqlitevec` also `TextFileName`, `textvectors.db`, the descriptions' vectors in the same schema, [0027](0027-embeddings-in-their-own-file.md)); `sqlitelib` also keeps `ErrNewerSchema` and `MigrationsDir`; the names of the copies are `sqlitedb.BackupName`, `Backups` and `NewestBackup`. `cmd/dbtool` takes `-store library|thumbs|vectors`; its `status` opens the file read only, refuses one that is not there and creates no table; a new pair of scripts is made with `wails3 task db:new CLI_ARGS="-store <name> <migration>"`.

Each file has its own `bun_migrations` table. The file form (`<timestamp>_<name>.tx.up.sql`, `.tx.down.sql`, `--bun:split`) is 0029's.

### A file that can be made again is not copied before a migration

Every file: a migration is recorded only when it ran to the end, and a file holding a migration this build does not know is not opened (`sqlitedb.ErrNewerSchema`, "the file"). The copy to `<file>.before-migration-<UTC time>.bak` (the last three kept) is the option `Schema.CopyBeforeChange`: on for `library.db`, off for `thumbs.db` and `vectors.db`, which hold nothing that cannot be made again and would double gigabytes on the system drive at each schema change. Each migration runs in a transaction anyway.

So a migration of these two files may drop and recreate a table instead of converting rows; the app refills it (thumbnails on a miss, vectors by the repair at start of 0027).

The store never deletes a file. A newer or unreadable file is an error from `Open`; the caller decides whether to remove and refill it, which is cheap for thumbnails and costs GPU time for vectors.

### `thumbs.db`

```sql
CREATE TABLE thumbs (
    file_id INTEGER NOT NULL,
    size    TEXT    NOT NULL,   -- 'n' or 'l'
    version TEXT    NOT NULL,
    webp    BLOB    NOT NULL,
    PRIMARY KEY (file_id, size)
) STRICT;

CREATE TABLE previews (
    file_id INTEGER PRIMARY KEY,
    version TEXT    NOT NULL,
    bytes   INTEGER NOT NULL,   -- the length of the picture, so a sum reads no picture
    used    INTEGER NOT NULL    -- the last use; the highest is the most recent
) STRICT;
CREATE INDEX previews_used ON previews (used);
CREATE TABLE preview_pictures (
    file_id INTEGER PRIMARY KEY REFERENCES previews (file_id) ON DELETE CASCADE,
    jpeg    BLOB    NOT NULL
) STRICT;
-- animations and animation_pictures (webp) are the same, for 0068.
```

- **Ordinary tables, not `WITHOUT ROWID`**: rows of 10 to 60 KB lie in write order, the read order 0004 asks for.
- **A read with another version is a miss** and loads no bytes: the version is in the `WHERE`.
- **No foreign key into `library.db`**, since `file_id` points into another file; the only ones are a picture's to its cache row.
- **Page size** 4,096 bytes; overhead over the raw bytes is under 3 %.
- **Previews** (the table `previews`) are the viewer's cache ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)); animations the tiles' ([0068](0068-animated-previews-in-the-grid.md)), kept the same way. `used` is a counter (highest plus one), not a time, so uses in one millisecond keep an order and a clock set back does not reorder. `TrimPreviews(maxBytes)` keeps the most recently used rows whose bytes fit the cap, and always the last used.
- **A cache's picture is apart from its row**: `previews` and `animations` hold the small row that a use, the sum and the trim read and write, and `preview_pictures` and `animation_pictures` the picture, written once and deleted with its row by the foreign key. With the picture in the same row, its `bytes` and `used` lay after it, at the end of its overflow pages, so a sum or a trim read every picture's chain, and marking a hit used rewrote the whole picture.
- `ThumbStore` has `Put`, `Get`, `Delete` (thumbnails, previews and animations of the files), `PutPreview`, `GetPreview` (a hit marks the row used) and `TrimPreviews`, the same three for animations, `StoredVersion` (for the refill), `Bytes`, and what the sweep of either file uses (`contracts.Swept`: `FileIDs`, `Space`, `Compact`), each tested in `thumbtest`.

### Clean-up of `thumbs.db`

The decision is [0038](0038-cleaning-up-thumbnails.md); this is how it is stored and run.

- **Where rows go.** Every path that deletes file rows returns their IDs and deletes their thumbnails and preview at once: `RemoveMissing` (the missing-files list) and `PruneVisited`, which returns the files of the folders it drops. Marking a file missing or deleted keeps its row and its thumbnails ([0024](0024-deleted-and-missing-files.md)). A failed delete in `thumbs.db` is only logged.
- **The sweep** pages through the file IDs of all its tables (`ThumbStore.FileIDs(after, limit)`, 5,000 at a time), asks `library.db` which still have a row of any state (`FileStore.ExistingFiles`, tested in `libtest`), and deletes the rest. File IDs are `AUTOINCREMENT` and never reused, so orphans only waste room. It rests between pages and waits while background work is held.
- **Room goes back in short steps.** A full `VACUUM` would hold the write lock for about half a minute on 2 GB (2.5 s per 150 MB measured), write the whole file through the log and need a second copy's room. Instead `thumbs.db` has `auto_vacuum = INCREMENTAL` (the schema's `IncrementalVacuum`, set before the first migration and checked at every open, as for `vectors.db`), and the sweep returns free pages with `PRAGMA incremental_vacuum`, 16 MB per step (`sqlitedb.Shrink`, through `ThumbStore.Compact`): 75 MB in 5 steps took under 1 s. The last step empties the write-ahead log. It runs only when more than 64 MB, or more than a fifth of the file, is free.
- Switching an existing file to INCREMENTAL takes one `VACUUM`: the migration runs outside a transaction (`.up.sql` without `.tx`), with the pragma and the `VACUUM` in one statement list on one connection, in the start-up window that brings databases up to date. The down script switches back the same way. Pointer maps cost one page in about a thousand.

### `vectors.db`

```sql
CREATE TABLE vectors (
    model_id   TEXT    NOT NULL,
    file_id    INTEGER NOT NULL,
    view_kind  TEXT    NOT NULL,   -- 'image' or 'text'
    view_index INTEGER NOT NULL,   -- 0 = the whole file
    time_ms    INTEGER NOT NULL DEFAULT 0,
    vec        BLOB    NOT NULL,
    PRIMARY KEY (model_id, file_id, view_kind, view_index)
) STRICT;
CREATE INDEX vectors_file ON vectors (file_id);
```

The other tables are those of the features built on the vectors: `cells`, `neighbours` and `lookalike_groups` ([0047](0047-phase-4-fast-models.md)), `faces`, `faces_seen`, `face_neighbours` and `face_groups` ([0065](0065-recognising-a-person-by-face.md), [0070](0070-the-faces-view-and-groups-of-unnamed-faces.md)), `tag_vectors` ([0036](0036-tags-with-a-description-matched-on-demand.md)) and `layouts` ([0077](0077-alike-by-layout.md)).

- **Half precision**: IEEE 754 binary16, little endian, rounded to nearest with ties to even. A number of a unit vector moves by at most 2^-12; dot products of 768 or 1,152 numbers stayed within 0.00005 in tests. 8-bit stays open as a later migration. The conversion is `internal/vectors` (`ToHalf`, `FromHalf`, `Encode`, `Decode`), plain Go.
- **A view's key is its kind and index**; `time_ms` is stored but not in the key, so the same frame number at another time replaces the row.
- **An ordinary table**: in a key tree a 1.5 KB row would take an overflow page.
- **32 KB pages and incremental vacuum**, options of the schema (`sqlitedb.Schema.PageSize` and `IncrementalVacuum`), not a migration: SQLite cannot change the page size of a file in WAL mode. `sqlitedb.Open` reads both before the first migration and, when either differs, switches its one connection to `journal_mode = DELETE`, sets them, runs `VACUUM` and switches back to WAL. A row of 1,152 halves is about 2,350 bytes: 13 fit a 32 KB page and one a 4 KB page, 378 MB against 614 MB for 150,000 ([0047](0047-phase-4-fast-models.md) §6).
- **Room after a model's rows go**: after a re-embed, `DeleteModelData` deletes the old model's rows in steps and the sweep gives free pages back with `sqlitedb.Shrink`, as for `thumbs.db`.
- **The index on `file_id`** serves the sweep of deleted files across models.
- **A look-alike group's members** are read from `lookalike_groups_group (model_id, group_id, file_id)` alone, in order.
- **Reading a model is a stream**: `EachVector` reads from an open cursor, one slice per vector; memory does not grow with the table.
- **`vectors.Memory` rounds too**, so tests against the fake see the real store's numbers.

### Tests

`internal/thumbs/thumbtest` and `internal/vectors/vectest` run against both forms of each store; `internal/sqlitedb/dbtest` (up, down, up again, a newer file refused, a copy exactly when asked) runs against each SQLite store.

## Measured

i7-12700K, by `TestAWholeLibraryOfVectors` and `TestManyThumbnails`; write times vary up to threefold between runs.

| What                                                 | Result                               |
|------------------------------------------------------|--------------------------------------|
| 150,000 vectors of 768 numbers, one `PutVector` each | 15 to 50 s (0.1 to 0.34 ms each)     |
| Reading them all with `EachVector`                   | 0.7 to 1.0 s, one row in memory      |
| `CountVectors`; `HasVectors` for 150,000 files       | 12 ms; 0.22 s                        |
| `vectors.db` with those rows                         | 303 MB                               |
| 5,000 thumbnails of 30 KB, one `Put` each            | 2.2 to 5.7 s (0.4 to 1.1 ms each)    |
| Reading them in written order; random order          | 41 to 52 µs; 45 to 76 µs each (warm) |
| A miss by version                                    | 12 to 15 µs                          |
| `thumbs.db` with those rows                          | 147 MB for 143 MB of bytes           |

## Alternatives considered

Rejected: deleting and recreating these files on any schema change (a full embedding run for every `vectors.db` change), and passing bytes outside Bun as bound parameters (a 30 KB write already takes 0.4 to 1.1 ms; not worth a second way to the database).
