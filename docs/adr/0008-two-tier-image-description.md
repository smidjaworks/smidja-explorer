# 0008: Two tiers of image description

Status: Proposed

## Context

The owner wants images described automatically, with Qwen as the captioning model. A vision-language model takes a second or more per image, so captioning 150k images is days of GPU time; embedding and tagging take milliseconds.

## Decision

**Tier 1, every image:**

- Embedding (SigLIP or CLIP): text search without tags, "find similar", character suggestions.
- Tagger (WD tagger): consistent tags from a fixed vocabulary, including known characters and series.
- Perceptual hash: exact and near-duplicate detection.

**Tier 2, selective:** Qwen VL captions as a resumable, pausable, newest-first background queue, or on demand for a selection.

- **Qwen is the owner's server.** The app does not start, stop or download it: it sends a downscaled image (512 to 768 pixels on the long side) and a prompt, and reads a caption back from an OpenAI-style endpoint (a small adapter if the API differs). Address and model name are set on the Models screen, which shows the state: not set up, not running, wrong model, connected.
- Captions run when the tagger is idle, since both need the graphics card. Output is short and structured; requests run in parallel where VRAM allows; new downloads are captioned automatically, the backlog is an opt-in overnight job.

All model output is stored as evidence with its origin (model name and version) and scores, separate from manual tags, and turned into tags by the merge step ([0012](0012-evidence-and-merge-pipeline.md)). The same embeddings drive categorisation ([0013](0013-categorisation.md)).

A tag can carry a description; on the owner's request images are matched to it, first by comparing the description's vector with the image vectors, then by asking Qwen to choose from the plausible tags. The result is evidence from the producer `matcher` and becomes a suggestion; a category's describing phrases are its description ([0036](0036-tags-with-a-description-matched-on-demand.md)).

## Alternatives considered

Qwen for everything (days of backlog; free text filters worse), tags only (no similarity search), a cloud vision API (cost, uploads a private collection).

## Consequences

- The whole collection is searchable after an hour or two of GPU time, long before captions finish.
- Re-running a better model replaces that model's output without touching manual work.
- Which embedding model and which Qwen size are still open and depend on the GPU.
- The WD tagger only knows characters with enough fan art before its training; recent ones need [0010](0010-typed-tags-and-character-identification.md).
