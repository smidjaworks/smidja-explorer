# 0010: Typed tags and character identification

Status: Proposed (2026-11-22)

## Context

The owner wants to find all art of one character across many artists, for example a recently released game character. General models do not know recent characters by name, and reverse-image services have small free quotas.

## Decision

**Tag model.** Tags have a type: character, series, artist or general, plus the two category facets medium and subject ([0013](0013-categorisation.md)). A character belongs to a series. An alias table maps other-language names and misspellings to one tag. Every tag on a file has a state (suggested, confirmed, rejected), a confidence, and the list of producers that support it. Suggestions come from the merge step ([0012](0012-evidence-and-merge-pipeline.md)).

**Character identification** draws on four signals, listed by how much of the work each is expected to do. How they are ranked against each other when they disagree is the trust order in [0012](0012-evidence-and-merge-pipeline.md).

1. **Hashtags and captions** from the source post, mapped through the alias table.
2. **Learning from examples.** The owner tags 10 to 20 images; the app suggests matches by embedding similarity; the owner confirms or rejects. No retraining, so it works on release day.
3. **WD tagger** character and series tags, for established characters.
4. **Clustering** of the untagged backlog: name a cluster once, tag all of it.

Suggestions never become confirmed tags without the owner's action.

**There is no reverse image lookup** ([0032](0032-no-reverse-lookup.md)). No image and no hash of one is sent to a service to identify it.

## Alternatives considered

- **A flat tag list**: cannot express "all art from this series" or separate artists from characters.
- **Relying on the VLM for names**: it describes appearance but does not know recent characters.
- **Reverse lookup**, as the main method or as an option: about 100 free lookups a day makes the backlog infeasible, it only matches art posted to those sites, and it uploads images to a third party. Dropped altogether by [0032](0032-no-reverse-lookup.md).
- **Training a classifier per character**: more accurate at scale, but needs retraining for each new character.

## Consequences

- A review screen for confirming and rejecting suggestions is a core part of the UI.
- Embedding choice matters: an anime-specific model separates characters better than general CLIP. To be compared on real data.
- The alias table needs seeding and upkeep.

## Amended 2026-11-24

Reverse lookup (SauceNAO by image, Danbooru by MD5) was an optional fourth way to name a character. It is dropped ([0032](0032-no-reverse-lookup.md)).

## Amended 2026-11-24 (tags by hand)

[0034](0034-tags-added-by-hand.md) settles what a tag added by hand is: it is stored as confirmed at once and does not pass through the merge, and a tag taken off by hand is stored as rejected. Tagging by hand is built before phase 2, as phase 1c; the tag manager, the merge and the review screen stay in phase 3.

## Amended 2026-11-24 (tags with a description)

[0036](0036-tags-with-a-description-matched-on-demand.md): a tag can carry a description of what it entails. When the owner asks, images are matched to it, first by comparing the description's vector with the stored image vectors, then by asking Qwen to choose from the plausible tags. The result is evidence from the producer `matcher` and becomes a suggestion. The describing phrases of a category are its description.
