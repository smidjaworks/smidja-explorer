# 0031: The stores of `thumbs.db` and `vectors.db`

Status: Accepted (2026-11-23). Adds to [0004](0004-thumbnail-cache-and-asset-handler.md), [0017](0017-storage-layout-and-query-strategy.md), [0027](0027-embeddings-in-their-own-file.md) and [0029](0029-bun-and-sql-migrations.md).

## Context

0029 built the store of `library.db` and left the other two files for later, expecting "the same driver and migration scheme". Building them raised four questions the earlier records do not answer:

- where the code that opens and migrates a file lives, now that three packages need it;
- whether the copy made before a migration applies to a file of gigabytes that can be made again;
- which reduced precision the vectors are stored at (0017 says "half precision or 8-bit");
- what exactly the key of a vector is, and how each table is laid out.

## Decision

### One package opens and migrates every file

`internal/sqlitedb` holds what the three files share: the connection (WAL, `synchronous=NORMAL`, foreign keys on, a busy timeout of 10 s, transactions that take the write lock at once) and the migration steps. A store package gives it a `Schema`: its embedded `migrations/` folder, where that folder is in the repository, and one option. `sqlitelib`, `sqlitethumbs` and `sqlitevec` each export `Schema`, `FileName` and `Open(ctx, path)`; `cmd/dbtool` takes `-store library|thumbs|vectors`.

Each file has its own `bun_migrations` table and its own migration names. The file form (`<timestamp>_<name>.tx.up.sql`, `.tx.down.sql`, `--bun:split`) is the one of 0029.

### A file that can be made again is not copied before a migration

Of the three safeguards of 0029, two hold for every file: a migration is recorded only when it has run to the end, and a file holding a migration this build does not know is not opened (`sqlitedb.ErrNewerSchema`). The third, the copy to `<file>.before-migration.bak`, is the option `Schema.CopyBeforeChange`. It is on for `library.db` and off for `thumbs.db` and `vectors.db`.

- The copy protects what cannot be made again. Neither file holds any of that (0027's table).
- `thumbs.db` is 1.5 to 2 GB, more with large sizes. A copy doubles it on the system drive at every schema change, takes long enough to be noticed at start, and would be kept until the next one.
- Each migration runs in a transaction, so one that fails leaves the file as it was, copy or not.

What follows for the scripts of these two files: a migration may drop a table and create it again instead of converting its rows, when converting is not worth writing. The app then refills it: thumbnails on a miss (0004), vectors by the repair at start (0027).

The store does not delete a file on its own. A file from a newer app, or one that cannot be read, is reported as an error by `Open`; the component that opens it decides whether to remove and refill it. That decision is cheap for thumbnails and costs GPU time for vectors, so it belongs with the caller, and is made when the stores are wired in.

### `thumbs.db`

```sql
CREATE TABLE thumbs (
    file_id INTEGER NOT NULL,
    size    TEXT    NOT NULL,   -- 'n' or 'l'
    version TEXT    NOT NULL,
    webp    BLOB    NOT NULL,
    PRIMARY KEY (file_id, size)
) STRICT;
```

- **An ordinary table, not `WITHOUT ROWID`.** A `WITHOUT ROWID` table keeps whole rows in the key's tree and suits rows well under a twentieth of a page; these are 10 to 60 KB. With a rowid the rows lie in the order they were written, which is the read order 0004 asks for, and the key is a small index beside them.
- **A read with another version is a miss** and does not load the bytes: the version is in the `WHERE`.
- **No foreign key**: `file_id` points into another file. Rows of deleted files are removed by `Delete`, called by the sweep.
- **The page size stays at SQLite's 4,096 bytes.** 0004 and 0017 name none. Measured overhead over the raw bytes is under 3 %.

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

- **Half precision.** A vector is stored as IEEE 754 binary16 numbers, little endian, two bytes each, rounded to nearest with ties to even. A half keeps 11 significant bits: a number of a unit vector moves by at most 2^-12 (0.00025), and the dot product of two stored unit vectors of 768 or 1,152 numbers was within 0.00005 of the original in tests. 8-bit would halve the file again but needs a scale per model or per vector and loses visibly more; it stays open as a later migration if the file size ever matters. The conversion is `internal/vectors` (`ToHalf`, `FromHalf`, `Encode`, `Decode`), in plain Go.
- **The key of a view is its kind and index.** `time_ms`, where a video frame is, is stored but is not part of the key: the same frame number found at another time replaces the row.
- **An ordinary table, not `WITHOUT ROWID`**, for the reason above: a row of 1.5 KB would go to an overflow page each.
- **The index on `file_id`** serves the sweep of deleted files, which is across models.
- **Reading a model is a stream.** `EachVector` reads from an open cursor and hands each vector over in a slice of its own; memory does not grow with the table.
- **The in-memory store rounds too.** `vectors.Memory` returns vectors at half precision, so a test against the fake sees the numbers of the real store.

### Tests

Each store has one set of tests that its in-memory and its SQLite form both run, as `libtest` does for the library: `internal/thumbs/thumbtest` and `internal/vectors/vectest`. `internal/sqlitedb/dbtest` holds the tests of a schema (up, down, up again, a newer file refused, a copy exactly when asked) and each SQLite store runs it over its own.

## Measured

On the development machine (i7-12700K), 2026-11-23, by the tests `TestAWholeLibraryOfVectors` and `TestManyThumbnails`. The write times varied by a factor of three between runs, and are slowest when the three stores are tested at once; the read times were steady.

| What | Result |
|---|---|
| 150,000 vectors of 768 numbers, one `PutVector` each | 15 to 50 s (0.1 to 0.34 ms each) |
| Reading them all with `EachVector` | 0.7 to 1.0 s; no memory held beyond one row |
| `CountVectors`; `HasVectors` for 150,000 files | 12 ms; 0.22 s |
| `vectors.db` with those rows | 303 MB |
| 5,000 thumbnails of 30 KB, one `Put` each | 2.2 to 5.7 s (0.4 to 1.1 ms each) |
| Reading them, in written order; in random order | 41 to 52 µs each; 45 to 76 µs each (warm cache) |
| A miss by version | 12 to 15 µs |
| `thumbs.db` with those rows | 147 MB for 143 MB of bytes |

## Not decided here

- **The page size of `vectors.db`.** 303 MB is above the 110 to 230 MB of 0027: a row of 1,536 bytes plus its key fits a 4 KB page twice, with a quarter of the page left over. Pages of 8 KB or more would hold five or more rows and bring the file to about 235 MB (calculated, not measured). The right size depends on the vector length of the model chosen in phase 4, and has to be set before the file's first table is made, so it is settled then, as an option of `sqlitedb`.
- **Writing vectors in batches.** `VectorStore` writes one vector per call. At 0.1 to 0.34 ms each this is far below the cost of making the vector.
- **Compaction** after a model's rows are deleted (0027) and after many thumbnails are deleted (0004). Deleting frees pages inside the file; neither store shrinks it yet.
- **When a damaged or newer file is thrown away**: see above.

## Alternatives considered

- **Copy every file before a migration**, as for the library: uniform, but gigabytes copied to protect what a background job makes again.
- **No migrations for the two files: delete and recreate on any schema change.** The simplest, and it would be acceptable for thumbnails, but it makes every change to `vectors.db` cost a full embedding run, and leaves three files with two ways of versioning.
- **The connection and migration code repeated in each store package**: no shared package, three copies of the safeguards to keep in step.
- **Bytes passed outside Bun, as bound parameters.** Bun writes values into the statement, so a thumbnail travels as a hexadecimal literal. Measured, a 30 KB write takes 0.4 to 1.1 ms and a 4 MB one works; how much of that is the literal and how much the commit was not measured; not worth a second way of talking to the database.

## Consequences

- `sqlitelib` keeps its public names (`Open`, `Connect`, `Migrate`, `Rollback`, `Migrator`, `ErrNewerSchema`, `FileName`, `BackupSuffix`, `MigrationsDir`) and gains `Schema`. `ErrNewerSchema` is now the error of `sqlitedb`, and its text says "the file" instead of "the library".
- Nothing opens the two new files yet. The thumbnail route and pipeline (phase 1a) and the vector index (phase 4) do, each with one call to `Open`.
- A schema change to any of the three files is a pair of scripts in that store's `migrations/`, made with `wails3 task db:new -- -store <name> <migration>`.

## Amended 2026-11-25 (the preview cache)

`thumbs.db` gains a second table, by migration `20261125120001_previews`, for the viewer's previews ([0026](0026-thumbnail-sizes-and-on-screen-priority.md), amended the same day):

```sql
CREATE TABLE previews (
    file_id INTEGER PRIMARY KEY,
    version TEXT    NOT NULL,
    jpeg    BLOB    NOT NULL,
    bytes   INTEGER NOT NULL,   -- the length of jpeg, so a sum reads no picture
    used    INTEGER NOT NULL    -- the last use; the highest is the most recent
) STRICT;
CREATE INDEX previews_used ON previews (used);
```

- `ThumbStore` gains `PutPreview`, `GetPreview` (a hit marks the row used), `TrimPreviews(maxBytes)` and, for the refill, `StoredVersion`. `Delete` takes the previews of the files too. `thumbtest` holds a test of each.
- `used` is a counter, the highest value plus one, not a time: two uses in the same millisecond still have an order, and a clock set back does not reorder the cache.
- The trim keeps the most recently used rows whose bytes add up to the cap, and always the last one used.
