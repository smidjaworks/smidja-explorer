# 0003: SQLite as the store, in two files

Status: Proposed (2026-11-22, revised the same day)

## Context

Explorer is slow because it enumerates and reads files every time. The app needs sorting, filtering and search over 150k records in milliseconds, plus durable state for sources, evidence, tags, jobs and embeddings. Disk use should stay small next to the collection itself.

## Decision

Two SQLite files in the data folder ([0017](0017-storage-layout-and-query-strategy.md)):

- **`library.db`**: everything except image bytes. File index, folders, sources, batches, evidence, tags, aliases, captions, jobs, embeddings, and the full-text index (FTS5).
- **`thumbs.db`**: thumbnails only ([0004](0004-thumbnail-cache-and-asset-handler.md)). Disposable.

Rules:

- The pure-Go driver (`modernc.org/sqlite`), so the app needs no cgo.
- One component (the Library) opens `library.db`. Everything else goes through its interfaces.
- WAL mode; bulk writes in large transactions.
- Similarity search is a brute-force scan in Go over vectors held in memory, not a database feature.

Schema principles are in [0017](0017-storage-layout-and-query-strategy.md); the table list is in the [plan](../plan.md#data-model).

## Alternatives considered

- **No index, read the folder each time**: the Explorer approach; too slow.
- **A vector database or approximate index (HNSW)**: unnecessary at this size. Comparing one vector against 150k takes a few milliseconds.
- **cgo SQLite driver with the `sqlite-vec` extension**: faster and offers in-database vector search, but brings cgo into the app.
- **Sidecar metadata files next to images**: portable, but slow to query and clutters the folder. Offered as an export only ([0009](0009-source-capture.md)).
- **One file for everything including thumbnails**: simpler, but the main database grows to gigabytes and can no longer be backed up or copied cheaply.

## Consequences

- Sorting newest-first is a single indexed query.
- The originals folder stays untouched. `thumbs.db` can be deleted at any time and refills on demand.
- `library.db` needs backing up. Three kinds of content in it cannot be recreated: the owner's work (manual tags, confirmations, rejections, labels, notes, aliases), captured source posts (the post may be gone later), and reverse-lookup results (quota-limited). The file index, embeddings, tagger output and captions can be recomputed, at the cost of GPU time.
- The pure-Go driver is somewhat slower than the C one. Acceptable at this scale; revisit if profiling says otherwise.
- Past roughly a million files, or once video frames multiply the vector count, brute-force search needs an approximate index and tag filtering needs in-memory bitmaps. Neither changes the schema.

## Amended 2026-11-23

Embeddings no longer live in `library.db`. They have their own file, `vectors.db`, so there are three database files ([0027](0027-embeddings-in-their-own-file.md)). The in-memory scan described above is unchanged.
