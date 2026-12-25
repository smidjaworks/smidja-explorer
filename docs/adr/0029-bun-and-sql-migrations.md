# 0029: Bun over SQLite, with the schema as SQL migrations

Status: Accepted. Adds to [0003](0003-sqlite-single-store.md).

## Context

The `Library` interface has many methods; on `database/sql` alone each repeats its scanning code. The owner asked for a mapper and proper migration scripts, which must not get in the way of a filter of a dozen optional parts, 150,000 IDs read at once, recursive folder walks and full-text search.

## Decision

`library.db` is read and written through **Bun** (`github.com/uptrace/bun`) over `modernc.org/sqlite`, in `internal/library/sqlitelib`. `thumbs.db` and `vectors.db` use the same driver and scheme ([0031](0031-stores-for-thumbnails-and-vectors.md)).

- **Models stay inside the package**: one struct per table, converted to and from its `contracts` type. Nothing outside sees a model or a Bun type, so the store can be swapped or faked behind `contracts.Library`.
- **Queries use Bun's builder.** Hand-written SQL only where it has no form or hides it: the recursive folder walks, the upserts and marks that select what they write, the full-text index, the joins whose order matters. It stands in the method that runs it or in a constant beside it.
- **Every multi-statement write is a transaction**, taking the write lock at the start; the file is in WAL mode, so the grid reads while the scanner writes and writers queue.
- **Stored forms.** Times are Unix nanoseconds in `INTEGER` (0 for not set). Names and paths have a lower-case `*_key` column for comparisons and unique indexes. Lists and structured values are JSON in `TEXT`. Tables are `STRICT`, but for `pins` in `library.db`: it was made without it, and changing that means rebuilding the table for little gain. Foreign keys are on and delete a file's rows with the file.
- **The schema is SQL migrations**: `internal/library/sqlitelib/migrations` holds pairs `<timestamp>_<name>.tx.up.sql` and `.tx.down.sql`, compiled in, each run in a transaction, pending ones applied when the library opens. A merged migration is never edited.
- **Each store starts from a baseline**, `20261201000000_baseline`: the whole schema and its seeded rows in one pair, made from the migrations before it (the app has one user, so the chain was folded into one). The up script is SQLite's own text of the schema the old chain left, so a file made either way is the same. Later changes are new pairs after it.
- **A file from before the baseline is adopted**: when `bun_migrations` holds every migration the baseline replaced (`Schema.Replaces`, listed in each store's `replaced.go`), opening it records the baseline in their place, after the copy, keeps the later ones it holds, and leaves the schema alone; `Schema.State` already reports it so. A file that holds only some of them is from a build older than the last of them and is refused (`ErrTooOld`): a build from before the baseline brings it up to date first. Copies of `library.db` restored later are adopted the same way.
- **The schema version** is the last name in `bun_migrations`.
- **Opening and migrating** any file is done by `internal/sqlitedb`, which every store uses.
- **Safeguards**: a migration is recorded only when it ran to the end; `library.db` (only) is copied to `library.db.before-migration-<UTC time>.bak` before a migration or rollback touches an existing schema, written under a temporary name and renamed only when whole, and the last three copies are kept (after a failed update the start-up window puts back the one that update made); a file holding a migration this build does not know is not opened.
- **The lock of the migrations** is Bun's, a row in the file, which a process killed during an update leaves behind. Opening a file that holds one clears it once no other connection has the file open, shown by the file leaving WAL mode, and refuses the file otherwise. The copy before a change is written without the row; copies of earlier builds hold it, and are cleared the same way.
- **Start-up dialogs.** Before the main window opens, the app reads each file's schema without changing it (`Schema.State`). A file from a newer app is not opened: the start-up window names it and the app's version and offers another data folder or Quit. A file needing migrations is migrated in the start-up window, one step per file, and the app starts again. When a migration of `library.db` fails, the file is set aside as `library.db.failed-update-<UTC time>` (with its `-wal` and `-shm`; a second later when that name is taken, so an earlier one is never replaced), the copy this update made is put back, and the window shows the reason and the log folder; the app stays closed. The copy is written whole beside the file before the file moves, so a full disk leaves the file in its place. An update that failed before it had made its copy changed nothing: the file stays as it is, the window says so, and the copy of an earlier update is never put in its place. The window does not close while a database is updated. Nothing is deleted. `thumbs.db` has no copy, since it can be made again; a failure is shown the same way.
- **`cmd/dbtool`** for development, behind the tasks `db:status`, `db:migrate`, `db:rollback` and `db:new`. `db:new` numbers a new pair by the time in UTC, or right after the newest pair in the folder when that one is numbered later, so a new migration never runs before one already there.
- **One set of tests** in `internal/library/libtest`, run by the in-memory and SQLite libraries, so the fake cannot drift.
- **Shared errors**: `contracts.ErrNoRow` for a missing row, `contracts.ErrNotSupported` for an unsupported query.

Text search reads the full-text index `search` (FTS5, [0045](0045-phase-3-merge-review-and-search.md)).

## Alternatives considered

Rejected: sqlc (cannot build `QueryIDs`'s filter at run time, weak on FTS5), GORM (hidden behaviour, slow, cgo driver), ent (much generated code), `database/sql` alone, and automatic migration from models (no down path, no review).

## Consequences

- Bun and its SQLite dialect are pure Go; the app builds without cgo.
- Bun writes quoted values into the SQL text; no SQL is built by joining strings with input.
- A new store method needs its SQLite version, in-memory version and a `libtest` test in the same change; a schema change needs up and down scripts, the down run in the tests.
- Measured with 150,000 files in one folder: first listing 0.8 s, again 0.9 s, full ID list 50 to 90 ms, text search 100 ms, 100 rows for the screen 1 ms.
