# 0008: Two tiers of image description

Status: Proposed (2026-11-22)

## Context

The owner wants images described automatically, with Qwen as the captioning model. A vision-language model takes roughly a second or more per image, so captioning 150k images is days of GPU time. Embedding and tagging models take milliseconds per image.

## Decision

**Tier 1, run on every image:**

- Embedding (SigLIP or CLIP): text search without tags, "find similar", character suggestions.
- Tagger (WD tagger): consistent tags from a fixed vocabulary, including known characters and series.
- Perceptual hash: exact and near-duplicate detection.

**Tier 2, run selectively:**

- Qwen VL captions as a background queue that is resumable, pausable and ordered newest-first, or on demand for a selection.

All model output is stored as raw evidence with its origin (model name and version) and scores, separate from manual tags, and turned into tags by the merge step ([0012](0012-evidence-and-merge-pipeline.md)). The same embeddings drive categorisation ([0013](0013-categorisation.md)).

Captioning is cheap to keep cheap: short structured output, a downscaled input (512 to 768 pixels on the long side), parallel requests where VRAM allows, and new downloads captioned automatically while the backlog is an opt-in overnight job.

## Alternatives considered

- **Qwen for everything**: richest output, but the backlog takes days and free-text captions filter worse than a fixed tag vocabulary.
- **Tags only, no embeddings**: loses similarity search and example-based character suggestions.
- **A cloud vision API**: cost at 150k images, and it uploads a private collection.

## Consequences

- The whole collection becomes searchable within an hour or two of GPU time, long before captions finish.
- Re-running a better model later replaces that model's output without touching manual work.
- Model choices (which embedding model, which Qwen size) are still open and depend on the GPU.
- The WD tagger only knows characters that had enough fan art before it was trained; recent characters need [0010](0010-typed-tags-and-character-identification.md).

## Amended 2026-11-23

The owner runs Qwen and exposes it through an API. The app does not start, stop or download it: it sends a downscaled image and a prompt, and reads a caption back. The assumption is an OpenAI-style endpoint; if the owner's API differs, the caption client gets a small adapter. The address and the model name are set on the Models screen, which shows whether the server answers: not set up, not running, wrong model, connected. Captions run when the tagger is idle, since both need the graphics card.

## Amended 2026-11-24 (tags with a description)

[0036](0036-tags-with-a-description-matched-on-demand.md): a tag can carry a description of what it entails. When the owner asks, images are matched to it, first by comparing the description's vector with the stored image vectors, then by asking Qwen to choose from the plausible tags. The result is evidence from the producer `matcher` and becomes a suggestion. The describing phrases of a category are its description.
