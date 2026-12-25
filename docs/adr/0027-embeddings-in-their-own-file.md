# 0027: Embeddings in their own database file

Status: Accepted. Adds to [0003](0003-sqlite-single-store.md) and [0017](0017-storage-layout-and-query-strategy.md).

## Context

Embeddings of 150,000 images take about 380 MB ([0047](0047-phase-4-fast-models.md) §1) and are rewritten when the model changes. `library.db` is backed up because it holds what cannot be made again; embeddings can be remade with GPU time, like thumbnails ([0004](0004-thumbnail-cache-and-asset-handler.md)).

## Decision

The images' embeddings live in a third SQLite file, `vectors.db`, in the data folder; the descriptions' ([0059](0059-model-contracts-and-search-by-meaning.md) §4) in a fourth, `textvectors.db`, of the same schema and store.

| File             | Holds                                                                 | Can be made again                                   | Backed up |
|------------------|-----------------------------------------------------------------------|-----------------------------------------------------|-----------|
| `library.db`     | Files, tags, evidence, notes, sources, jobs, settings                 | Partly                                              | Yes       |
| `thumbs.db`      | Thumbnails, previews and animations                                   | Yes                                                 | No        |
| `vectors.db`     | The images' embeddings, the look-alike groups, the faces, the layouts | Yes, with GPU time                                  | No        |
| `textvectors.db` | The descriptions' and the tags' embeddings by the text model          | Yes, from the descriptions and tags in `library.db` | No        |

- **One table of embeddings**, `vectors`: model ID, file ID, view, and the vector as a blob at reduced precision, keyed by model, file and view.
- **Its own `VectorStore`**, opened apart from the `Library` ([0031](0031-stores-for-thumbnails-and-vectors.md)).
- **`library.db` keeps the marker** row in `evidence` saying a file was embedded, by which model; the pipeline reads it to know what is done.
- **Order of writes**: vector first, then marker. No transaction spans the files; a crash between leaves a vector without a marker, which the repair marks. A file whose content changed loses its marker with the scan and is listed in `library.db` until its vectors are deleted ([0047](0047-phase-4-fast-models.md) §17), so an old vector is never marked.
- **Repair at start**: per model, markers are compared with vectors (one count per model; a full comparison only when counts differ). A marker without a vector re-queues the embed job. A missing or damaged `vectors.db` is not an error: it is made anew, similarity search is unavailable until it refills, everything else works.
- **Deleted files**: a sweep removes vectors whose file is gone, as for thumbnails.
- **Changing the model**: new vectors are written beside the old under their own model ID; after the swap the old rows are deleted and the file compacted. `library.db` is untouched.
- **In memory**: the vectors of the active model are loaded on first use (find similar, a classifier score, a description match, a group build), searched by a plain scan in Go, and let go after the window has been hidden 5 minutes ([0047](0047-phase-4-fast-models.md) §5). Background jobs stream them from the file when they are not loaded.
- **The descriptions' vectors apart**: at 1,024 numbers a description they take about 300 MB for 150,000 images; they are made again from the text in `library.db` without the images, cleared whole when the text model changes, and kept apart from the look-alike work and find similar on `vectors.db`. The same store code (`sqlitevec`) opens it, with its tables of look-alikes, faces and layouts unused, and the tags' vectors (`tag_vectors`, [0036](0036-tags-with-a-description-matched-on-demand.md)) only here; each file has its own repair and clean-up, each of the models whose vectors it holds.
- **Moving the data folder** moves all four files.

## Alternatives considered

Rejected: `library.db` (backups carry what can be remade; a model change churns the file that matters most), `thumbs.db` ("delete the thumbnails" would cost days of GPU time), a flat file per model (own format and crash safety; revisit if loading is slow), a vector database (unnecessary at this size).

## Consequences

- The backup is smaller and does not change when a model does.
- Deleting `vectors.db` by hand is safe and forces a full re-embed.
- Four files to open, move, measure and show in diagnostics.
