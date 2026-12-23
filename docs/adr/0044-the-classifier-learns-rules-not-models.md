# 0044: The classifier learns a small rule per tag; the embedding model is frozen

Status: Accepted; agreed with the owner on 2026-11-26. Settles how [0010](0010-typed-tags-and-character-identification.md) learns from examples and how [0013](0013-categorisation.md) uses the owner's examples.

Diagram: [how the classifier learns, find similar and look-alikes](../diagrams/classifier.svg).

## Context

The owner wants the app to suggest characters and categories from the images it has been given as examples, including characters released last week that no model knows by name. The library holds about 150,000 images on one RTX 3080 Ti, and suggestions must keep up with every confirm and reject in review, without a training stack or hours of GPU time per change. Every image already gets one embedding from the image model ([0027](0027-embeddings-in-their-own-file.md), [0031](0031-stores-for-thumbnails-and-vectors.md)).

## Decision

**The embedding model is frozen.** The embedding model, SigLIP 2 So400m/16 at 384 ([0047](0047-phase-4-fast-models.md)), is downloaded once ([0014](0014-model-management.md)) and never trained or fine-tuned. It computes one embedding per image, 1,152 numbers, stored in `vectors.db` at half precision. Learning happens only in what is computed from those vectors.

**A small rule per tag, learned from the owner's examples.** For a tag of any type (a character, a series, a category of the medium or subject facet), the images the owner confirmed for it are its positives and those rejected for it are its negatives. From their stored embeddings Go computes a tiny model:

| Examples                       | Rule                                                                      | Score                                                       |
|--------------------------------|---------------------------------------------------------------------------|-------------------------------------------------------------|
| Positives, few or no negatives | Centroid: the mean of the positives, normalised                           | Cosine similarity to the centroid                           |
| Enough negatives as well       | Linear classifier: logistic regression or a linear SVM over the embedding | The classifier's margin, mapped to a calibrated probability |

- The linear classifier is fitted in Go on the CPU: a few hundred examples of 1,152 numbers take milliseconds.
- **The rule is stored in `library.db`**, one row per tag and embedding model: its kind, its weights (the centroid or the classifier's weights and bias), its calibration, the counts of examples it was fitted on, and when. A rule is a few kilobytes; the media's trained rule ([0085](0085-scoring-methods-and-tags-put-on-by-a-rule.md) §2b) is the exception, a file of 240 KB. The embedding model's file never changes.
- **A confirm or a reject refits the tag's rule.** Each answer in review, and each tag added or taken off by hand ([0034](0034-tags-added-by-hand.md)), is a new example; the rule is fitted again in the background and the library re-scored for that tag.

**Scoring needs no model run.** Every image's stored embedding is scored against each rule: a dot product per image and rule, a little more for the media's trained rule ([0085](0085-scoring-methods-and-tags-put-on-by-a-rule.md) §2b). A changed rule re-scores the 150,000 images in a fraction of a second, as a background job. The vector index in memory answers "find images like these" from a selection's embeddings in the same way, by their centroid.

**Zero-shot first.** A category or tag with describing phrases ([0013](0013-categorisation.md), [0036](0036-tags-with-a-description-matched-on-demand.md)) gets a rule from the phrases' text embedding (`embed` of tokens), several phrases as the middle of their vectors, so it scores images before it has any example; an embedding model may bring a ready-made rule for a tag instead ([0085](0085-scoring-methods-and-tags-put-on-by-a-rule.md)). Once it has enough examples, the example-based rule takes over; a medium's keeps its phrase, adjusted by the examples, at a weight learned next to them, so a noisy description holds back less of what the examples teach ([0047](0047-phase-4-fast-models.md) §8).

**Scores are evidence.** The classifier writes them as evidence of the producer `classifier` ([0012](0012-evidence-and-merge-pipeline.md)), rank 5 in the trust order. The merge turns them into suggestions; the owner confirms or rejects them in review; each answer is a new example, which refits the rule. That is the feedback loop. A score confirms a tag only by a rule of the owner's for that tag, and what a rule put on is no example ([0085](0085-scoring-methods-and-tags-put-on-by-a-rule.md)).

**Minimums and thresholds**:

- At least **5 positives** before example-based scoring is used for a tag; below that only the zero-shot rule scores it, and a tag with neither is not scored.
- At least **5 negatives**, and as many as a fifth of the positives, before the linear classifier replaces the centroid.
- A **calibrated threshold** per rule: scores are mapped to a probability on the tag's own examples (Platt scaling, held-out by cross-validation), and only a probability of 0.5 or more is written as evidence. Below it nothing is written, so the merge makes no "unsure" item from noise. A phrase rule, which has no examples, is written from 0.3 ([0047](0047-phase-4-fast-models.md) §8).
- **A medium's phrase gets a third Platt parameter**: its weight next to the examples, from a quarter to 2, learned on the owner's examples (§8 of 0047). The examples' slope and bias are fitted at each weight, and the weight kept is the one that best predicts the confirms and rejections against the library as weak negatives; 1, the phrase as the model gives it, unless another does better.

**Changing the embedding model** re-embeds the library in the background ([0014](0014-model-management.md)) and refits every rule from the confirmed and rejected tags, which are kept in `file_tags` independent of any model. The phrase rules are recomputed from their text. No owner data is lost, only GPU time.

**Where it lives:**

| Part   | Does                                                                                                               |
|--------|--------------------------------------------------------------------------------------------------------------------|
| Go     | Choosing the examples, fitting the rules, storing them, scoring every stored vector, calibration, writing evidence |
| Worker | `embed` of images and tokens only; it never sees a tag or an example                                               |

### Limits

- **A character drawn in very different styles scatters** in embedding space: one centroid lies between the styles and scores none of them well. It needs more examples, and the linear classifier copes better than the centroid; the tagger's character tags and the source post's tags add evidence the embeddings lack.
- **Similar-looking characters overlap.** Their centroids lie close; rejections are the negatives that move the boundary between them, so each rejection in review tightens it.
- **A person tag follows the costume and the shoot** as much as the person, on the vector of the whole picture. A person tag the owner switches it on for gets a second rule on the faces of its pictures ([0065](0065-recognising-a-person-by-face.md)).
- **The facets of [0013](0013-categorisation.md) hold.** Medium has exactly one value per file: its rules compete in one softmax and the merge keeps the best, a close second becoming a conflict for review. A medium's examples adjust its phrase's logit in that softmax rather than replace it, the phrase at a weight learned from the examples, calibrated against the other media and not against a background full of the medium's own images ([0047](0047-phase-4-fast-models.md) §8). "Find images for this tag" ranks a medium by its share of that softmax, the probability its evidence is written at, not by its rule's own probability. Subject allows several: each rule scores on its own.

## Alternatives considered

- **Fine-tuning SigLIP.** Needs labelled data up front, GPU hours for every change, a copy of the model per change, and a Python training stack, against [0007](0007-ml-runtime-without-python.md). A new character would wait for the next training run.
- **k-NN voting over all examples.** Each score compares an image with every example instead of one rule: slower at 150,000 images times every tag, and noisy with few or mislabelled examples. Possible later as a variant for scattered characters.
- **The caption model on each image.** Days of GPU time for the library; it stays for close calls only ([0013](0013-categorisation.md)).

## Consequences

- A new character can be suggested on the day the owner tags the first five images of it.
- The rules are a table of `library.db`.
- The classifier's quality is bounded by how well the frozen embedding separates the owner's tags.
- Every rule is tied to one embedding model; rules of different models are never compared.
- Confirmed and rejected tags are the training data; keeping them is already a rule of the merge ([0012](0012-evidence-and-merge-pipeline.md)).
