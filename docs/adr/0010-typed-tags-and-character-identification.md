# 0010: Typed tags and character identification

Status: Proposed

## Context

The owner wants to find all art of one character across many artists, including recently released characters. General models do not know recent characters by name.

## Decision

**Tag model.** Tags have a type: character, series, artist or general, plus the category facets medium and subject ([0013](0013-categorisation.md)). A character belongs to a series. An alias table maps other-language names and misspellings to one tag. Every tag on a file has a state (suggested, confirmed, rejected), a confidence and the producers that support it. Suggestions come from the merge step ([0012](0012-evidence-and-merge-pipeline.md)).

**Tags by hand** ([0034](0034-tags-added-by-hand.md)): a tag added by hand is stored as confirmed at once, without the merge; one taken off by hand is stored as rejected. Tagging by hand is phase 1c; the tag manager, the merge and the review screen are phase 3.

**Character identification**, by expected share of the work (conflicts follow the trust order in [0012](0012-evidence-and-merge-pipeline.md)):

1. **Hashtags and captions** from the source post, through the alias table.
2. **Learning from examples.** The owner tags 10 to 20 images; the app suggests matches by embedding similarity; the owner confirms or rejects. No retraining, so it works on release day.
3. **WD tagger** character and series tags, for established characters.
4. **Clustering** of the untagged backlog: name a cluster once, tag all of it.

A tag can also carry a description that images are matched to on request ([0036](0036-tags-with-a-description-matched-on-demand.md)); the result is evidence from the producer `matcher` and becomes a suggestion. A category's describing phrases are its description.

Suggestions never become confirmed tags without the owner's action. There is no reverse image lookup: no image or hash of one is sent to a service ([0032](0032-no-reverse-lookup.md)).

## Alternatives considered

A flat tag list (no series, artists mixed with characters), the VLM for names (does not know recent characters), reverse lookup (dropped, [0032](0032-no-reverse-lookup.md)), a classifier per character (retraining each time).

## Consequences

- A review screen for confirming and rejecting suggestions is a core part of the UI.
- Embedding choice matters: an anime-specific model may separate characters better than general CLIP; to be compared on real data.
- The alias table needs seeding and upkeep.
