# 0015: Extractors per file type, taggers and embedders per kind of content

Status: Accepted. The models read images only; views of video, PDF and text are later (a video's thumbnail is [0082](0082-video-thumbnails-playing-and-hover.md)).

## Context

Categorisation and description start with images, but the design stays generic: later video (sampled frames) and text or PDF files (some of their content).

## Decision

Three stages:

1. **Extractors**, one per file type, turn a file into *views* and embedded metadata. A view is an image or a piece of text.
2. **Taggers, embedders and captioners** look at views of the kinds they read and return tags, an embedding or a description. They never see the original file. Each is a Go interface taking a batch of views, `contracts.Tagger`, `contracts.Embedder` or `contracts.Captioner` (`Describe(ctx, []Input) ([]CaptionResult, error)`, one result per input in order); one implementation per place a model runs, and what is particular to a model is its catalogue entry ([0047](0047-phase-4-fast-models.md) §15, [0059](0059-model-contracts-and-search-by-meaning.md)).
3. **Aggregation** combines per-view results into per-file evidence: tags by vote, embeddings by average, with the per-view ones kept. It comes with the first kind of file that has more than one view (video or documents, later); an image has one.

| File type     | Extractor produces                                               | Models used                                                   |
|---------------|------------------------------------------------------------------|---------------------------------------------------------------|
| Image         | The image itself                                                 | Image embedding, tagger, captioner                            |
| Video (later) | Frames at scene changes, a poster frame, optionally a transcript | The image models, per frame                                   |
| PDF (later)   | Text per page; a rendered page image for scans                   | Text models; image models for scans                           |
| Text (later)  | Chunks of text                                                   | Text embedding, a local language model for summary and topics |

**Generic from the first version**, because these are painful to retrofit:

- The main table is *files* with a media kind; the scanner records every file type.
- Evidence is keyed by view: whole file, frame time or page number.
- Embeddings are labelled by model and kind; image and text vectors get separate indexes.
- A thumbnail is "the preview for this file".
- Jobs are keyed by file and model, not hard-coded image steps; a job runs every view of its file (0047 §10).

The Go shapes are in [internal/contracts](../../internal/contracts): `Extractor`, `View`, `Input`, `Tagger`, `Embedder` and `ModelInfo`.

## Alternatives considered

One model wrapper per file type (duplicates the image wrappers), images only and generalise later (a migration and job rewrite later), one `Describer` returning tags, a caption and an embedding at once (a model rarely gives all three; replaced in 0047).

## Consequences

- Video becomes mostly one new extractor (an ffmpeg executable as a subprocess).
- Per-frame embeddings allow jumping to the matching moment, at several vectors per file.
- Documents need a separate text embedding model.
- Reading document content makes privacy a design concern ([0016](0016-privacy-local-and-remote-producers.md)).
