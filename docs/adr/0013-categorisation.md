# 0013: Categorisation as two facets, from embeddings

Status: Accepted; the facet values are examples

## Context

The owner wants broad categories such as photo versus art, AI-generated images told apart from both, and within them cosplay, photography, nature. A single tree is awkward: cosplay is a photo, a subject and often a character at once.

## Decision

**Two independent facets, stored as tag kinds**, two of the descriptive kinds beside general and meta ([0049](0049-tag-identity-aliases-and-relations.md) §1); a name a source states as general may find a subject or a medium of that name:

| Facet   | Example values                                                                      | Rule                                                                                                   |
|---------|-------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------|
| Medium  | photo, illustration, sketch, 3D render, screenshot, pixel art, AI-generated         | Exactly one per file: the only kind of which a file has one, so the only kind with conflicts in review |
| Subject | cosplay, portrait, nature, architecture, character art, environment, creature, prop | Several allowed                                                                                        |

"Photo, then cosplay" is medium = photo and subject = cosplay. AI-generated is a medium of its own, the owner's choice: an AI-generated image is neither a photo nor an illustration in this facet, whatever it imitates; its subject says what it shows. The sidebar can still show it as a tree, and subjects can be limited to certain media.

**How files get categorised:**

1. **Zero-shot from embeddings.** Each category has describing phrases (its description, [0036](0036-tags-with-a-description-matched-on-demand.md)), embedded once with the text half of the image embedding model. A medium, which a file has exactly one of, is chosen by a softmax across the media: each medium's probability is the softmax of the model's scale times the image's best cosine to its phrases, so they add up to 1; a medium the owner has taught stays in that softmax, its phrase adjusted by its examples ([0047](0047-phase-4-fast-models.md) §8). With SigLIP 2 So400m a rule taught beforehand scores the media instead of their phrases, until the owner describes a medium in other words or adds one with a description; it counts sketches as illustrations until the owner gives examples of sketch ([0085](0085-scoring-methods-and-tags-put-on-by-a-rule.md) §2b). A subject is scored alone, by the model's own sigmoid. No extra model run per image.
2. **The owner's examples** ([0044](0044-the-classifier-learns-rules-not-models.md)). Images confirmed for a category are positives, those rejected negatives. From 5 positives on, a small rule fitted in Go on their stored embeddings (a centroid, then a linear classifier once there are enough negatives) replaces the text-only guess for that category; a medium's examples adjust its phrase, or correct the rule taught beforehand, instead ([0085](0085-scoring-methods-and-tags-put-on-by-a-rule.md) §2b). The embedding model itself is never trained.
3. **Other evidence.** Tagger tags such as `photo (medium)`, `cosplay`, `3d`, `ai-generated` (a bare name, so it finds the medium of that name, [0049](0049-tag-identity-aliases-and-relations.md)); hashtags; the source site.
4. **The caption model for close calls only**, choosing from the list when the top two score close.
5. **An "unsure" state** below a confidence threshold, shown in review.

Scores are evidence, merged like everything else ([0012](0012-evidence-and-merge-pipeline.md)); a score puts a category on by itself only through a rule the owner made for it ([0085](0085-scoring-methods-and-tags-put-on-by-a-rule.md)).

## Alternatives considered

One category tree (cosplay needs duplicated branches), the caption model on every image (days of GPU time), fine-tuning the embedding model on categories (labelled data up front, GPU hours per change; [0044](0044-the-classifier-learns-rules-not-models.md)).

## Consequences

- Adding, renaming or splitting a category re-scores stored vectors in milliseconds.
- Needs the embedding model's text tokenizer, in Go ([0007](0007-ml-runtime-without-python.md)).
- The medium values above exist from the start: the baseline migration seeds them as tags of kind medium, each with a description as its phrase, where the library has no medium of that name. The owner renames or removes them like any tag ([0047](0047-phase-4-fast-models.md) §8). Subjects are not seeded.
- Categories are tied to the embedding model; switching it re-embeds the library and refits every rule from the confirmed and rejected tags ([0014](0014-model-management.md), [0044](0044-the-classifier-learns-rules-not-models.md)).
- Close calls (photorealistic renders, cosplay versus portraits, AI-generated images against illustrations and photorealistic ones against photos) will sometimes be wrong without examples. An image ranked AI-generated is not a photo, so the photo tagger's condition ([0047](0047-phase-4-fast-models.md) §3) does not hold for it unless the owner confirms photo: photo's score is its share of the one softmax over the media, AI-generated among them. An older general or meta tag `ai-generated` is not changed by the app: Possible duplicates lists it beside the medium as the same name in another kind, and "Change the kind and merge" folds it into the medium in one step of undo, its files then having the medium confirmed ([0045](0045-phase-3-merge-review-and-search.md) §9).
- Clusters that fit no category point at a missing one.
- The mechanism extends to video and documents once they have embeddings ([0015](0015-extractors-and-describers.md)).
