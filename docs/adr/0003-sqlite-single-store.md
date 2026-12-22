# 0003: SQLite as the store

Status: Accepted

Diagram: [what is kept and what is made again](../diagrams/data-folder.svg).

## Context

Explorer is slow because it enumerates and reads files every time. The app needs sorting, filtering and search over 150k records in milliseconds, plus durable state for sources, evidence, tags, jobs and embeddings, with small disk use.

## Decision

Four SQLite files in the data folder ([0017](0017-storage-layout-and-query-strategy.md)):

- **`library.db`**: everything except image bytes and embeddings: file index, folders, sources, batches, evidence, tags, aliases, captions, jobs and the full-text index (FTS5).
- **`thumbs.db`**: thumbnails, the viewer's previews and the tiles' animations ([0004](0004-thumbnail-cache-and-asset-handler.md), [0031](0031-stores-for-thumbnails-and-vectors.md)). Disposable.
- **`vectors.db`**: the images' embeddings, the look-alike groups, the faces and the layouts ([0027](0027-embeddings-in-their-own-file.md)).
- **`textvectors.db`**: the descriptions' and the tags' embeddings by the text model, same schema ([0027](0027-embeddings-in-their-own-file.md), [0059](0059-model-contracts-and-search-by-meaning.md)).

Rules:

- The pure-Go driver (`modernc.org/sqlite`), so no cgo.
- One component (the Library) opens `library.db`; everything else goes through its interfaces.
- WAL mode; bulk writes in large transactions.
- Similarity search is a brute-force scan in Go over vectors held in memory.

Schema principles are in [0017](0017-storage-layout-and-query-strategy.md); the table list is in [build.md](../build.md#the-databases).

## Alternatives considered

Reading the folder each time (too slow), a vector database or HNSW (unneeded: one vector against 150k takes milliseconds), the cgo driver with `sqlite-vec` (cgo), sidecar metadata files (export only, [0009](0009-source-capture.md)), one file including thumbnails (gigabytes to back up).

## Consequences

- Newest-first is a single indexed query.
- The originals folder stays untouched. `thumbs.db` can be deleted at any time and refills on demand.
- `library.db` needs backing up: the owner's work (manual tags, confirmations, rejections, labels, notes, aliases) and the source posts read from local records cannot be recreated. The file index, embeddings, tagger output and descriptions can, at the cost of GPU time.
- The pure-Go driver is somewhat slower than the C one; acceptable at this scale.
- Past about a million files, or once video frames multiply the vectors, search needs an approximate index and tag filtering in-memory bitmaps. Neither changes the schema.
