# 0017: Storage layout and query strategy

Status: Accepted

## Context

Disk use should stay low and selects fast. At 150k files no special engine is needed:

| Data                         | Size at 150k images                                              |
|------------------------------|------------------------------------------------------------------|
| Thumbnails                   | 1.5 to 2 GB                                                      |
| Embeddings                   | about 450 MB at full precision for 768 numbers; 690 MB for 1,152 |
| Tag evidence                 | 100 to 150 MB                                                    |
| Captions and full-text index | 100 to 150 MB                                                    |
| File index                   | under 50 MB                                                      |

## Decision

**Small:**

- Two WebP thumbnail sizes, normal for every file and large on demand ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)); size and quality are settings.
- Embeddings at half or 8-bit precision, in `vectors.db` ([0027](0027-embeddings-in-their-own-file.md)).
- Tag names and folder paths stored once; only tagger output above a threshold kept.
- Caption and source text stored once; the full-text index is contentless.

**Fast:**

- **IDs first, rows later.** The app fetches the ordered file IDs for the filter and sort (about 1 MB for 150k) and full rows only for what is on screen.
- **Indexes that match the sort**: newest-first reads an index on created time. A folder's order is up to three keys ([0035](0035-sorting-by-several-keys.md)); only the first can use an index.
- A two-way tag index; a narrow main table; embeddings in memory as one array; batched writes.
- **Plans from the schema alone.** No file keeps statistics (`ANALYZE`), so SQLite plans from the indexes and the shape of a statement, the same on every library. Where it would pick wrongly the statement says so: a read of one file's rows keeps other columns off an index with a unary `+` (`+kind`), a paged scan by file ID keeps the folders' test off theirs, and a set is named as `id IN (subquery)` where `EXISTS` would test every file. Every column that points at another table's key has an index, for its `ON DELETE`; `model_roles` alone has none, a table of a few rows. The plans of the hot statements are held by tests (`sqlitelib/plan_test.go`).

**Where it lives:**

- A data-folder setting, separate from the image folders, default `%LOCALAPPDATA%\reflib` (usually an SSD); a separate models folder ([0014](0014-model-management.md)).
- **The bootstrap file** `data-folder.json` in the default folder names the folder in use; without it the default is used and made on first start. `REFLIB_DATA` replaces the default for development.
- **A chosen folder is never made.** When it or its `library.db` is missing, a start-up window opens instead (board "Start-up"): Try again, Choose another data folder, Quit. A chosen folder without a library asks "Start a new library in this folder?" first, the only way a second, empty library comes about but for the new library in the place of a damaged one ([0046](0046-phase-3b-views-undo-export-and-update-path.md)). The window makes that library itself, whole under a temporary name first, before the app starts again: a chosen folder without a library is never opened, whatever led to it.
- **The start-up window is a copy of the app** with one service and the page `/?startup`, which opens a database only to check, update, restore or make it. It comes up only while no other copy of the app runs on the folder. Once settled, the bootstrap file is written through a temporary file and the app restarts with the same arguments.
- The settings show the data folder, its databases' size and a button that opens it.

**Moving the data folder; the old one is kept.**

- **Move** opens the folder dialog and refuses the folder in use, one inside it, one already holding database files, one inside a library folder or above one (`move_in_library`, `move_holds_library`, board 160), one where the library's copies go (`move_copies`), one that is not empty but for copies a failed move set aside (`move_not_empty`), and a drive without room for the databases plus a tenth. It asks, Cancel the default; agreeing records `moveTo` in the bootstrap file and restarts once every part has stopped in time (otherwise the app ends and the move waits for the next start).
- **At that start, before any database opens**, the start-up window copies each `*.db` with its journals, shows progress, runs SQLite's quick check on each copy, then records the new folder and logs the move in the old folder.
- **On a failed copy or check** the copies are renamed `.failed-copy`, nothing is deleted, the app starts on the old folder and the settings say why.
- **The old folder is never deleted, emptied or binned.** The bootstrap file names it `keptCopy`; the settings show its path, size and Open until "Hide this note", which only forgets the name, or until it holds no databases. The first start after a move says so in a toast. Logs and other files stay in the old folder.

**Hard disks: deferred.** Thumbnails are in one file ([0004](0004-thumbnail-cache-and-asset-handler.md)), written in read order on the first fill. A pre-allocated or packed file is a later `ThumbStore`, only after measuring on an HDD-only machine. SQLite's chunked growth is not exposed by the pure-Go driver; a large placeholder row written and deleted is the substitute.

## Consequences

- Index and cache total a few gigabytes against a collection likely over a hundred.
- An HDD-only machine works, slower on a cold start and far jumps.
- Past about a million files, search and tag filtering need upgrading ([0003](0003-sqlite-single-store.md)).
- The contentless full-text index cannot return matched text and needs care on deletes; text is read from evidence.
- OFFSET paging and full-precision embeddings were rejected: slower with depth; two to four times the space.
