# 0010: Typed tags and character identification

Status: Accepted

## Context

The owner wants to find all art of one character across many artists, including recently released characters. General models do not know recent characters by name.

## Decision

**Tag model** ([0049](0049-tag-identity-aliases-and-relations.md)). A tag names one thing of one kind. The kinds, in the order every list of them follows:

- **identity kinds**, each tag one particular named thing: character, series, person (a real person shown, such as a cosplayer or a model) and artist (who made the image: illustrator, photographer, circle); a file has any number of each;
- **descriptive kinds**: the category facets medium (one per file) and subject ([0013](0013-categorisation.md)), general, and meta (about the file: official art, a scan).

A name is unique within its kind. A character belongs to any number of series (a crossover, a franchise of several games), stored by the owner. **Other names** (aliases) map other languages, scripts, a site's spelling, an account of the same artist and misspellings to one tag: an other name names the same thing as its tag and has its kind, one text belongs to one tag, and only the owner makes one, by an answer that says so, never silently. An artist is never an other name of a character it drew: who drew a character, who cosplays it and which characters appear with it are worked out from the files' confirmed tags when shown, never stored. Every tag on a file has a state (suggested, confirmed, rejected), a confidence and the producers that support it. Suggestions come from the merge step ([0012](0012-evidence-and-merge-pipeline.md)).

**Tags by hand** ([0034](0034-tags-added-by-hand.md)): a tag added by hand is stored as confirmed at once, without the merge; one taken off by hand is stored as rejected.

**Character identification**, by expected share of the work (conflicts follow the trust order in [0012](0012-evidence-and-merge-pipeline.md)):

1. **Hashtags and captions** from the source post, through the other names.
2. **Learning from examples** ([0044](0044-the-classifier-learns-rules-not-models.md)). The images the owner confirmed for a character are its positives, those rejected its negatives; from their stored embeddings Go fits a small rule for the tag (a centroid, then a linear classifier), stored in `library.db`, and scores every image's embedding against it. The embedding model is never trained, so it works on release day; each answer in review refits the rule.
3. **The tagger's** character tags and its series map ([0047](0047-phase-4-fast-models.md) §3), for established characters; a character proposes each of its series.
4. **Clustering** of the untagged backlog: name a cluster once, tag all of it.

A tag can also carry a description that images are matched to on request ([0036](0036-tags-with-a-description-matched-on-demand.md)); the result is evidence from the producer `matcher` and becomes a suggestion. A category's describing phrases are its description.

Suggestions become confirmed tags only by the owner's answer, or by a rule the owner made for the tag ([0085](0085-scoring-methods-and-tags-put-on-by-a-rule.md)). There is no reverse image lookup: no image or hash of one is sent to a service ([0032](0032-no-reverse-lookup.md)).

## Alternatives considered

A flat tag list (no series, artists mixed with characters), an artist kept as an other name of the characters it draws (the wrong suggestions of [0049](0049-tag-identity-aliases-and-relations.md)), the VLM for names (does not know recent characters), reverse lookup (dropped, [0032](0032-no-reverse-lookup.md)), fine-tuning the embedding model per character (labelled data up front, GPU hours per change; [0044](0044-the-classifier-learns-rules-not-models.md)).

## Consequences

- A review screen for confirming and rejecting suggestions is a core part of the UI.
- Embedding choice matters: an anime-specific model may separate characters better than general SigLIP, and can be a second catalogue entry ([0047](0047-phase-4-fast-models.md)).
- A character drawn in very different styles needs more examples, and similar-looking characters are told apart by the owner's rejections ([0044](0044-the-classifier-learns-rules-not-models.md)).
- Other names need upkeep: Review's answers and pixiv's translated tags bring most, and the tag manager's "Other names to look at" lists those the sources contradict ([0049](0049-tag-identity-aliases-and-relations.md) §7).
