# 0029: Bun over SQLite, with the schema as SQL migrations

Status: Accepted (2026-11-23), at the owner's decision. Adds to [0003](0003-sqlite-single-store.md).

## Context

0003 chose SQLite with the pure-Go driver and said nothing about how Go code talks to it or how the schema changes over time. The `Library` interface has about fifty methods; written against `database/sql` alone, each one repeats the same scanning and argument code. The owner asked for the store to follow good Go practice for an object-relational mapper, and for proper migration scripts.

The store also has needs a mapper must not get in the way of: a filter built from a dozen optional parts, a list of 150,000 IDs read in one go, recursive walks over the folder tree, and later a full-text index.

## Decision

`library.db` is read and written through **Bun** (`github.com/uptrace/bun`) over `modernc.org/sqlite`. The code is in `internal/library/sqlitelib`.

- **Models stay inside the package.** One struct per table, with a function to and from the matching `contracts` type. Nothing outside `sqlitelib` sees a model or a Bun type, so the store can still be swapped or faked behind `contracts.Library`.
- **Queries go through Bun's builder.** SQL is written by hand only where the builder has no form for it: the recursive folder walks, kept as named constants in one file.
- **Every write of more than one statement is a transaction.** Transactions take the write lock when they start, and the file is in WAL mode, so the grid reads while the scanner writes and two writers queue instead of failing.
- **Stored forms.** Times are Unix nanoseconds in `INTEGER` columns (0 for "not set"), which keeps the file times exact and sorts without parsing. Names and paths have a lower-case `*_key` column that comparisons and unique indexes use. Lists and structured values are JSON in `TEXT`. Tables are `STRICT`. Foreign keys are on and delete a file's rows with the file.
- **The schema is SQL migrations.** `internal/library/sqlitelib/migrations` holds pairs of files, `<timestamp>_<name>.tx.up.sql` and `.tx.down.sql`, compiled into the app and run in a transaction each. The app applies what is pending when it opens the library. A migration that has been merged is never edited; a change is a new pair.
- **The schema version** is the last name in the table `bun_migrations`.
- **Three safeguards** (plan, phase 1a): a migration is recorded only when it has run to the end; the file is copied to `library.db.before-migration.bak` before a migration or a rollback touches a library that already has a schema; and a library holding a migration this build does not know is not opened.
- **A tool for development**, `cmd/dbtool`, behind the tasks `db:status`, `db:migrate`, `db:rollback` and `db:new`.
- **One set of tests for every store.** `internal/library/libtest` holds the tests of the `Library` rules. The in-memory library and the SQLite one both run them, so the fake cannot drift from the real store.
- **Shared errors.** A store reports a missing row with `contracts.ErrNoRow` and an unsupported query with `contracts.ErrNotSupported`, whichever store it is.

## Not decided here

- Text search is a substring match on the file name, the note and tag names for now. The FTS5 index over captions and source text comes with search in phase 3, as a migration.
- `thumbs.db` and `vectors.db` get their own stores when they are built. They are expected to use the same driver and migration scheme.

## Amendment, 2026-11-23: the rest of the data model

At the owner's request the second migration adds every remaining table of the plan's data model, so the schema is whole before the features are built: `settings`, `models`, `model_roles`, the contentless FTS5 table `search`, `saved_views`, `collections` and `collection_files`, and an index on the content hash for duplicates. They have no store methods yet. Text search stays a substring match until phase 3 fills `search`; the index can be made again from the other tables, so its columns can still change by a later migration. Undo, clusters and favourites get tables when their shape is decided.

## Alternatives

- **sqlc** (typed Go generated from SQL): the most explicit and the fastest, but the filter of `QueryIDs` is built at run time, which sqlc does not do, and its SQLite parser handles FTS5 poorly. It also adds a generation step to the build.
- **GORM**: the best known, but the most hidden behaviour (hooks, automatic migration, reflection on every row), slow on large reads, and its usual SQLite driver needs cgo.
- **ent**: strong typing from a schema written in Go, but a large amount of generated code, and awkward for hand-tuned queries and FTS5.
- **`database/sql` alone**: no dependency, but every method repeats its own scanning code.
- **Automatic migration from the models**: no scripts to write, but no down path, no review of what will run against the owner's data, and no record of how the schema got to where it is.

## Consequences

- Two new Go modules in the app: Bun and its SQLite dialect. Both are pure Go; the app still builds without cgo.
- Bun writes values into the SQL text itself instead of passing them as parameters. It quotes them, and no SQL in the package is built by joining strings with input.
- A new store method needs three things in the same change: the SQLite version, the in-memory version, and a test in `libtest`.
- A schema change needs an up and a down script, and the down script is run in the tests.
- Measured on the development machine with 150,000 files in one folder: first listing 0.8 s, listing again 0.9 s, the full ID list in 50 to 90 ms, a text search in 100 ms, 100 rows for the screen in 1 ms.

## Amended 2026-11-23

`thumbs.db` and `vectors.db` have their stores ([0031](0031-stores-for-thumbnails-and-vectors.md)). The code that opens a file and runs its migrations moved from `sqlitelib` to `internal/sqlitedb`, which all three stores use; `sqlitelib` keeps its names. The copy before a migration is made for `library.db` only.

## Amended 2026-11-25: the start-up dialogs

Before the main window opens, the app reads the schema of each database file without changing it (`Schema.State`). A file from a newer app is not opened: the start-up window names it and the app's version, and offers another data folder or Quit. A file that needs migrations after an update of the app is migrated in the start-up window, one step per file, and the app starts again. When a migration of `library.db` fails, the file is set aside as `library.db.failed-update` (with its `-wal` and `-shm`), the copy made before the migration is copied back in its place, and the window shows the reason and the log folder; the app stays closed. Nothing is deleted. `thumbs.db` has no copy, since it can be made again; a failure there is shown the same way.

