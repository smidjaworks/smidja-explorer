# 0017: Storage layout and query strategy

Status: Proposed (2026-11-22); the data-folder setting and the HDD deferral are accepted

## Context

The owner asked whether a special storage structure is needed to keep disk use low and selects over many items fast, and suggested pre-allocating a 1 to 4 GB block so that on a hard disk the head moves less.

At 150k files no special engine is needed. Estimated sizes:

| Data | Size at 150k images |
|---|---|
| Thumbnails | 1.5 to 2 GB |
| Embeddings | about 450 MB at full precision for a 768-number model; about 690 MB for a 1,152-number one |
| Tag evidence | 100 to 150 MB |
| Captions and full-text index | 100 to 150 MB |
| File index | under 50 MB |

## Decision

**Keep it small:**

- Two thumbnail sizes, WebP, moderate quality: normal for every file, large on demand ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)). The size and quality are settings; changing them regenerates.
- Embeddings stored at reduced precision (half precision or 8-bit), cutting them to a half or a quarter.
- Tag names stored once and referenced by number; only tagger output above a threshold is kept.
- Folder paths stored once; only the file name per file.
- Caption and source text is stored once, in evidence and sources. The full-text index is contentless: it holds the search index but not a second copy of the text.

**Keep selects fast:**

- **IDs first, rows later.** For the current filter and sort, the app fetches only the ordered list of file IDs (about 1 MB for 150k). The grid knows its length and can jump anywhere; full rows are fetched only for what is on screen. Scrolling cost is independent of collection size.
- **Indexes that match the sort.** Newest-first reads an index on created time in order.
- **Two-way tag index:** tags of a file, and files with a tag.
- **A narrow main table.** Embeddings, captions and evidence live in their own tables.
- **Embeddings in memory** as one contiguous array.
- **Batched writes** in large transactions.

**Where it lives:**

- A data-folder setting, separate from the image folders, defaulting to the app data folder on the system drive. That is usually an SSD, which removes the seek problem without any tuning.
- A separate models-folder setting ([0014](0014-model-management.md)).

**Hard disks: deferred.** The first version does nothing HDD-specific beyond what falls out of the design: thumbnails in one file ([0004](0004-thumbnail-cache-and-asset-handler.md)), written in read order on the first fill. A pre-allocated block or packed file is a later `ThumbStore` implementation, to be built only after measuring on an HDD-only machine.

## Alternatives considered

- **Pre-allocate a fixed block now**: real but narrow benefit (hard disks only), and the filesystem gives a contiguous run only if one is free.
- **SQLite's chunked file growth**: would get most of the benefit cheaply, but the pure-Go driver does not expose it. Writing a large placeholder row and deleting it reserves space inside the file and is the cheap substitute if it is ever needed.
- **A custom storage engine or key-value store**: more control, far more code, no need at this size.
- **OFFSET-based paging**: gets slower the further the grid scrolls.
- **Full-precision embeddings**: twice to four times the space for no visible gain in search quality.

## Consequences

- Total index and cache size is a few gigabytes, against a collection likely over a hundred.
- An HDD-only machine works, with a slower first screen after a cold start and some lag when jumping far in the collection.
- Past roughly a million files, similarity search and tag filtering need upgrading ([0003](0003-sqlite-single-store.md)).
- A contentless full-text index cannot return the text it matched and needs care on deletes; the app reads the text from evidence when it shows a result.
- SQLite's own measurements put small-blob reads at or above filesystem speed, with caveats: they are from 2017, vary by system, and weaken with a cold cache.

## Amended 2026-11-23

The `vectors` table moves out of `library.db` into `vectors.db` ([0027](0027-embeddings-in-their-own-file.md)). Where this record lists it among the tables of `library.db`, read it as that separate file.

## Amended 2026-11-24 (sorting)

[0035](0035-sorting-by-several-keys.md) makes the order of a folder a list of up to three keys, each with its own direction, with Kind and File type as new keys. One key stays the default. Only the first key can use an index.

## Amended 2026-11-25 (where the data folder is, and a folder that is away)

- **The bootstrap file** `data-folder.json` in the default data folder (on Windows `%LOCALAPPDATA%
eflib`) names the data folder in use. Without it the default folder is the data folder, and it is made on the first start. `REFLIB_DATA`, for development, takes the place of the default folder.
- **A chosen folder is never made.** When the folder the bootstrap file names, or its `library.db`, is not there, the app does not start an empty library. It opens a start-up window in place of itself (board "Start-up"): Try again, Choose another data folder, or Quit. A chosen folder with a library is used at once; one without asks "Start a new library in this folder?" first, the only way a second, empty library comes about.
- **The start-up window is a copy of the app of its own**, with one service and the page `/?startup`, and opens no database. Once the owner has settled it, the bootstrap file is written through a temporary file and the app starts again with the same arguments. Later start-up dialogs (a database newer than the app, an update of the database) can take the same way.
- The settings show the data folder, the size of its databases and a button that opens it. Moving it is the next amendment.

## Amended 2026-11-25 (moving the data folder; the old one is kept)

The owner's decision: **the old data folder is kept, and the app says so** until the owner hides the note.

- **Move** in the settings opens the folder dialog. It refuses the folder in use, a folder inside it, a folder that already holds database files, and a drive without room for the databases and a tenth more. Then it asks, with Cancel the default. Agreeing records `moveTo` in the bootstrap file and restarts the app, but only after every part has stopped in time, so no database is open. If a part does not stop in time, the app ends without restarting, and the move waits for the next start.
- **At that start, before any database is opened,** the start-up window copies each `*.db` with its journals into the new folder. It shows the progress, runs SQLite's quick check on every copy, and only then records the new folder. The move is written in the old folder's log.
- **A copy that fails or does not pass its check:** the copies made are renamed with `.failed-copy`, so the new folder holds no library, and nothing is deleted. The app starts on the old folder, and the settings say why.
- **The old folder is never deleted, emptied or sent to the recycle bin.** After a move, the bootstrap file names it as `keptCopy`. The settings show a note with its path, its size and Open until the owner chooses "Hide this note", which forgets the name and does not touch the folder. The note also goes once the folder holds no databases. The first start after a move says in a toast that it moved and that the old one was kept.
- The logs, the window's place and other files in the old folder stay there; the new folder starts its own.

