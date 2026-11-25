# 0015: Extractors per file type, describers per kind of content

Status: Accepted; only images are implemented at first

## Context

Categorisation and description start with images, but the design stays generic: later video (sampled frames) and text or PDF files (some of their content).

## Decision

Three stages:

1. **Extractors**, one per file type, turn a file into *views* and embedded metadata. A view is an image or a piece of text.
2. **Describers**, one per kind of content, look at a view and return tags, a caption or an embedding. They never see the original file.
3. **Aggregation** combines per-view results into per-file evidence: tags by vote, embeddings by average, with the per-view ones kept.

| File type | Extractor produces | Describers used |
|---|---|---|
| Image | The image itself | Image embedding, tagger, captioner |
| Video (later) | Frames at scene changes, a poster frame, optionally a transcript | The image describers, per frame |
| PDF (later) | Text per page; a rendered page image for scans | Text describers; image describers for scans |
| Text (later) | Chunks of text | Text embedding, a local language model for summary and topics |

**Generic from the first version**, because these are painful to retrofit:

- The main table is *files* with a media kind; the scanner records every file type.
- Evidence is keyed by view: whole file, frame time or page number.
- Embeddings are labelled by model and kind; image and text vectors get separate indexes.
- A thumbnail is "the preview for this file".
- Jobs are keyed by extractor and describer, not hard-coded image steps.

The Go shapes are in [internal/contracts](../../internal/contracts): `Extractor`, `View`, `Describer`, `Aggregator`.

## Alternatives considered

One describer per file type (duplicates the image wrappers), images only and generalise later (a migration and job rewrite later).

## Consequences

- Video becomes mostly one new extractor (an ffmpeg executable as a subprocess).
- Per-frame embeddings allow jumping to the matching moment, at several vectors per file.
- Documents need a separate text embedding model.
- Reading document content makes privacy a design concern ([0016](0016-privacy-local-and-remote-producers.md)).
