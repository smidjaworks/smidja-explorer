# 0015: Extractors per file type, describers per kind of content

Status: Accepted (2026-11-22); only images are implemented at first

## Context

Categorisation and description start with images only. The owner wants the design to stay generic: later, video by sampling frames and describing them, and text or PDF files by reading some of their content.

## Decision

Split the work into two stages, and add a third for multi-part files.

1. **Extractors**, one per file type, turn a file into *views* and embedded metadata. A view is either an image or a piece of text.
2. **Describers**, one per kind of content, look at a view and return tags, a caption or an embedding. They never see the original file.
3. **Aggregation** combines per-view results into per-file evidence: tags by vote, embeddings by average, with the per-view ones kept.

| File type | Extractor produces | Describers used |
|---|---|---|
| Image | The image itself | Image embedding, tagger, captioner |
| Video (later) | Frames picked at scene changes, a poster frame, optionally a transcript | The same image describers, per frame |
| PDF (later) | Text per page; a rendered page image for scans | Text describers; image describers for scans |
| Text (later) | Chunks of text | Text embedding, a local language model for summary and topics |

**Generic from the first version**, because these are painful to retrofit:

- The main table is *files* with a media kind. The scanner records every file type.
- Evidence is keyed by view: whole file, frame time, or page number.
- Embeddings are labelled by model and kind. Image and text vectors get separate indexes.
- A thumbnail is "the preview for this file".
- Jobs are keyed by extractor and describer, not by hard-coded image steps.

The Go shapes are in [internal/contracts](../../internal/contracts): `Extractor`, `View`, `Describer`, `Aggregator`.

## Alternatives considered

- **One describer per file type**: video would need its own embedder, tagger and captioner wrappers, duplicating the image ones.
- **Images only, generalise later**: saves a little now; costs a schema migration and a rewrite of the job model later.

## Consequences

- Video support becomes mostly one new extractor (an ffmpeg executable run as a subprocess), since everything downstream exists.
- Per-frame embeddings allow jumping to the matching moment in a video, at the cost of several vectors per file.
- Documents need a text embedding model, a separate model from the image one.
- Reading document content makes privacy a design concern ([0016](0016-privacy-local-and-remote-producers.md)).
- Slightly more structure in the first version than images alone would need.
