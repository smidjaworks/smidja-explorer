# 0013: Categorisation as two facets, from embeddings

Status: Accepted in principle (2026-11-22); the facet values are examples

## Context

The owner wants broad categories such as photo versus art, and within them cosplay, photography, nature. A single tree is awkward: cosplay is a photo, a subject and often a character at once.

## Decision

**Two independent facets, stored as tag types:**

| Facet | Example values | Rule |
|---|---|---|
| Medium | photo, illustration, sketch, 3D render, screenshot, pixel art | Exactly one per file |
| Subject | cosplay, portrait, nature, architecture, character art, environment, creature, prop | Several allowed |

"Photo, then cosplay" is the combination medium = photo and subject = cosplay. The sidebar can still present it as a tree, and subjects can be limited to certain media.

**How files get categorised:**

1. **Zero-shot from embeddings.** Each category has one or more describing phrases. The phrases are embedded once with the text half of the image embedding model, and each image goes to the nearest. No extra model run per image.
2. **The owner's examples.** About 20 marked images per category train a simple boundary on the embeddings, which replaces the text-only guess for that category.
3. **Other evidence.** Tagger tags such as `photo (medium)`, `cosplay`, `3d`; hashtags; the source site.
4. **The caption model for close calls only.** When the top two categories score close together, ask it to choose from the list.
5. **An "unsure" state** below a confidence threshold, shown in review instead of filed wrongly.

Scores are written as evidence and merged like everything else ([0012](0012-evidence-and-merge-pipeline.md)).

## Alternatives considered

- **One category tree**: cannot place cosplay without duplicating branches.
- **The caption model on every image**: accurate but days of GPU time, and re-categorising means running it again.
- **A dedicated trained classifier**: needs labelled data up front and retraining when categories change.

## Consequences

- Adding, renaming or splitting a category re-scores stored vectors in milliseconds, so the scheme can be changed freely.
- Depends on the text tokenizer for the embedding model ([0007](0007-ml-runtime-without-python.md)). Until that exists, category phrase vectors can be precomputed and shipped in the model manifest.
- Categories are tied to the embedding model; switching it recomputes them ([0014](0014-model-management.md)).
- Close calls (photorealistic renders, cosplay versus ordinary portraits) will be wrong some of the time without examples.
- Clusters that fit no category point at a missing one.
- The same mechanism extends to video and documents once they have embeddings ([0015](0015-extractors-and-describers.md)).

## Amended 2026-11-24 (tags with a description)

[0036](0036-tags-with-a-description-matched-on-demand.md): a tag can carry a description of what it entails. When the owner asks, images are matched to it, first by comparing the description's vector with the stored image vectors, then by asking Qwen to choose from the plausible tags. The result is evidence from the producer `matcher` and becomes a suggestion. The describing phrases of a category are its description.
