# 0027: Embeddings in their own database file

Status: Accepted (2026-11-23), at the owner's decision. Amends [0003](0003-sqlite-single-store.md) and [0017](0017-storage-layout-and-query-strategy.md).

## Context

0003 put embeddings in a `vectors` table inside `library.db`. At 150,000 images that table is 110 to 230 MB at reduced precision, and it is rewritten in full whenever the embedding model changes.

`library.db` is the file that gets backed up, because it holds what cannot be made again: the owner's tags, notes and confirmations, captured source posts and lookup results. Embeddings are the opposite kind of data. They are large, they are made by a model from the image, and they can be made again at the cost of GPU time. The thumbnails were moved out of `library.db` for the same reason ([0004](0004-thumbnail-cache-and-asset-handler.md)).

## Decision

Embeddings move to a third SQLite file, `vectors.db`, in the data folder beside the other two.

| File | Holds | Can be made again | Backed up |
|---|---|---|---|
| `library.db` | Files, tags, evidence, notes, sources, jobs, settings | Partly | Yes |
| `thumbs.db` | Thumbnail bytes | Yes | No |
| `vectors.db` | Embeddings | Yes, with GPU time | No |

- **One table**: model ID, file ID, view, and the vector as a blob at reduced precision. The key is the model, the file and the view.
- **Who opens it**: a `VectorStore` of its own. The `Library` no longer includes it; `library.db` and `vectors.db` are opened by different components, as `thumbs.db` already is.
- **What stays in `library.db`**: the marker row in `evidence` that says a file was embedded, by which model. It is how the pipeline knows what is done.
- **Order of writes**: the vector is written to `vectors.db` first, then the marker to `library.db`. No transaction spans the two files. A crash between the two leaves a vector without a marker, which the next run overwrites.
- **Repair at start**: the app compares, per model, the markers with the vectors that exist. A file with a marker and no vector gets its embed job queued again. A missing or damaged `vectors.db` is therefore not an error: the file is made anew, search by similarity is unavailable until it refills, and everything else works.
- **Deleted files**: a sweep removes vectors whose file is gone, the same way thumbnails are swept.
- **Changing the model**: the new model's vectors are written beside the old ones under their own model ID. When the swap is done, the old model's rows are deleted and the file is compacted. `library.db` is not touched by any of this.
- **In memory**: unchanged. All vectors of the active model are loaded at start and searched by a plain scan in Go.
- **Moving the data folder** moves all three files.

## Alternatives considered

- **Keep the table in `library.db`** (0003 as written). One file and one transaction, but every backup carries 110 to 230 MB that can be made again, and a model change churns the file that matters most.
- **Put the vectors in `thumbs.db`.** Both can be made again, but they are thrown away on different occasions: thumbnails when the size or quality setting changes, vectors when the model changes. Sharing a file ties those together and makes "delete the thumbnails" cost days of GPU time.
- **A flat binary file per model.** The fastest to load and the smallest on disk, but it needs its own format, its own crash safety and its own tooling. Worth revisiting only if loading at start turns out to be slow.
- **A vector database or an approximate index.** Still unnecessary at this size, as 0003 found.

## Consequences

- The backup shrinks by the size of the vectors and no longer changes when a model does.
- "Has a vector" is now a fact spread over two files, so the repair at start is required, not optional. It must be cheap: one count per model in the usual case, a full comparison only when the counts differ.
- Three files to open, move, measure and describe in the diagnostics screen instead of two.
- Deleting `vectors.db` by hand is safe and is the way to force a full re-embed.
- Nothing is built yet, so nothing has to be migrated. The first schema is written this way in phase 4, when embeddings arrive.
- The architecture diagram shows the three files.
