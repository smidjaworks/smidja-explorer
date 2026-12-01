# 0013: Categorisation as two facets, from embeddings

Status: Accepted in principle; the facet values are examples

## Context

The owner wants broad categories such as photo versus art, and within them cosplay, photography, nature. A single tree is awkward: cosplay is a photo, a subject and often a character at once.

## Decision

**Two independent facets, stored as tag kinds**, two of the descriptive kinds beside general and meta ([0049](0049-tag-identity-aliases-and-relations.md) §1); a name a source states as general may find a subject or a medium of that name:

| Facet | Example values | Rule |
|---|---|---|
| Medium | photo, illustration, sketch, 3D render, screenshot, pixel art | Exactly one per file: the only kind of which a file has one, so the only kind with conflicts in review |
| Subject | cosplay, portrait, nature, architecture, character art, environment, creature, prop | Several allowed |

"Photo, then cosplay" is medium = photo and subject = cosplay. The sidebar can still show it as a tree, and subjects can be limited to certain media.

**How files get categorised:**

1. **Zero-shot from embeddings.** Each category has describing phrases (its description, [0036](0036-tags-with-a-description-matched-on-demand.md)), embedded once with the text half of the image embedding model. A medium, which a file has exactly one of, is chosen by a softmax across the media: each medium's probability is the softmax of the model's scale times the image's best cosine to its phrases, so they add up to 1 ([0047](0047-phase-4-fast-models.md) §8). A subject is scored alone, by the model's own sigmoid. No extra model run per image.
2. **The owner's examples** ([0044](0044-the-classifier-learns-rules-not-models.md)). Images confirmed for a category are positives, those rejected negatives. From 5 positives on, a small rule fitted in Go on their stored embeddings (a centroid, then a linear classifier once there are enough negatives) replaces the text-only guess for that category. The embedding model itself is never trained.
3. **Other evidence.** Tagger tags such as `photo (medium)`, `cosplay`, `3d`; hashtags; the source site.
4. **The caption model for close calls only**, choosing from the list when the top two score close.
5. **An "unsure" state** below a confidence threshold, shown in review.

Scores are evidence, merged like everything else ([0012](0012-evidence-and-merge-pipeline.md)).

## Alternatives considered

One category tree (cosplay needs duplicated branches), the caption model on every image (days of GPU time), fine-tuning the embedding model on categories (labelled data up front, GPU hours per change; [0044](0044-the-classifier-learns-rules-not-models.md)).

## Consequences

- Adding, renaming or splitting a category re-scores stored vectors in milliseconds.
- Needs the embedding model's text tokenizer, in Go ([0007](0007-ml-runtime-without-python.md)).
- The medium values above exist from the start: a migration seeds them as tags of kind medium, each with a description as its phrase, where the library has no medium of that name; the owner renames or removes them like any tag ([0047](0047-phase-4-fast-models.md) §8). Subjects are not seeded.
- Categories are tied to the embedding model; switching it re-embeds the library and refits every rule from the confirmed and rejected tags ([0014](0014-model-management.md), [0044](0044-the-classifier-learns-rules-not-models.md)).
- Close calls (photorealistic renders, cosplay versus portraits) will sometimes be wrong without examples.
- Clusters that fit no category point at a missing one.
- The mechanism extends to video and documents once they have embeddings ([0015](0015-extractors-and-describers.md)).
