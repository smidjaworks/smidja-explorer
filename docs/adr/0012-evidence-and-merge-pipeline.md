# 0012: Raw evidence, then a re-runnable merge into tags

Status: Accepted in principle (2026-11-22); the trust order and resolver details are proposed

## Context

Many things can say something about a file: its embedded metadata, its name, where it was downloaded from, the post it came from, a tagger, a caption model, a classifier, and the owner. They disagree, they use different spellings and languages for the same thing, and the rules for combining them will keep improving. The owner asked for "smart post-processing" that joins tags from all of these.

## Decision

Two separate steps.

**1. Collect raw evidence.** Every producer writes what it found, untouched, as an evidence record. A record is identified by file, view, producer, model, kind and, where it belongs to one particular post, that post. Writing the same identity again replaces the record, so a producer can write both tags and a caption, and a file found in two posts keeps both.

| Producer | Evidence |
|---|---|
| Manual | Tags and notes the owner adds by hand |
| Embedded metadata | EXIF, XMP keywords, PNG text chunks (for AI-generated images, the prompt) |
| Sidecar files | A file next to the image with the same name: tag `.txt`, metadata `.json` or `.yaml` |
| Filename | Site and post recovered from name patterns |
| Recorded origin | Host and referrer URL |
| Source post | Author, caption, hashtags, site tags |
| Embedder | Vector (stored in the vector table) |
| Tagger | Raw tags with scores |
| Captioner | Caption text and any structured fields |
| Classifier | Category and character scores ([0013](0013-categorisation.md), [0010](0010-typed-tags-and-character-identification.md)) |

**2. Merge into tag suggestions.** A deterministic step that reads all evidence for a file:

1. **Normalise.** Each raw tag goes through the alias table to a canonical typed tag.
2. **Merge by trust.** This is the one trust order; other records refer to it:

   | Rank | Producers | Why |
   |---|---|---|
   | 1 | Manual | The owner said so |
   | 2 | Source post, sidecar files | Written by the artist or curated by people |
   | 3 | Embedded metadata, filename, recorded origin | Factual but narrow |
   | 4 | Tagger | Trained on curated tags; blind to anything newer than its training |
   | 5 | Classifier | Built from the owner's examples and category phrases |
   | 6 | Captioner, leftover resolver | Free text from a language model |

   Agreement between producers raises confidence. Disagreement on a single-valued type (medium, artist) becomes a conflict for review. A best candidate below the confidence threshold becomes an "unsure" item for review instead of a suggestion.
3. **Resolve leftovers.** Raw tags that no alias matched, together with captions, go to a local language model that maps them to tags. It may only choose from a candidate list (the existing vocabulary plus names found in the evidence). Anything new comes back as a proposal for the owner.

The merge writes two things per file and replaces what it wrote last time: tag suggestions, and review items (conflicts, unsure picks, unresolved raw tags, proposed new tags). Replacing matters: a suggestion that has lost its support disappears. It never changes a tag the owner confirmed or rejected.

Embeddings are stored in the vector table, not in the evidence payload; the classifier reads them from there.

## Alternatives considered

- **Write tags directly from each producer**: simple, but improving a rule or an alias means re-running models and re-fetching posts, and conflicting writes overwrite each other.
- **Let the language model do the whole merge**: flexible, but it invents names confidently, is slow at 150k files, and is not reproducible.
- **Keep only the merged result**: saves space, loses the ability to re-derive.

## Consequences

- The merge can be re-run for the whole library in minutes whenever the alias table, the trust order or the thresholds change.
- Evidence costs space: an estimated 100 to 150 MB for tagger output at 150k images. Only tagger tags above a threshold are kept.
- Every suggestion can show why it exists (which producers support it), which makes the review screen explainable.
- A new producer is an addition: it writes evidence, and the merge picks it up through the trust order.
- The leftover resolver needs a local text-capable model; without one, leftovers simply stay unresolved.

## Amended 2026-11-24

The booru lookup producer is dropped ([0032](0032-no-reverse-lookup.md)). Trust rank 2 is the source post and sidecar files.

## Amended 2026-11-24 (tags by hand)

[0034](0034-tags-added-by-hand.md) settles what a tag added by hand is: it is stored as confirmed at once and does not pass through the merge, and a tag taken off by hand is stored as rejected. Tagging by hand is built before phase 2, as phase 1c; the tag manager, the merge and the review screen stay in phase 3.

## Amended 2026-11-24 (tags with a description)

[0036](0036-tags-with-a-description-matched-on-demand.md): a tag can carry a description of what it entails. When the owner asks, images are matched to it, first by comparing the description's vector with the stored image vectors, then by asking Qwen to choose from the plausible tags. The result is evidence from the producer `matcher` and becomes a suggestion. The describing phrases of a category are its description.

## Amended 2026-11-24 (a file whose content changes)

Evidence read from a file's bytes is stale once they change. When a listing finds a stored file with another size or modified time, the library, in the same transaction as the listing, clears the file's probe (size, hashes, format) and drops the evidence of the producers that read its content: embedded metadata, the embedder, the tagger, the captioner and the classifier, and the matcher when it is built. Evidence from beside the file stays: tags the owner added or took off, sidecar files, the name, the recorded origin and source posts. The backlog then reads the file again, and the merge re-derives its tags from what is left. The vectors of such a file are replaced when it is embedded again (phase 4). A rename or a move is not a change of content.
