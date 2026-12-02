# 0036: Tags with a description, matched on demand

Status: Accepted in principle; the description is stored from phase 1c. The numbers and prompt wording are a proposal. Adds to [0008](0008-two-tier-image-description.md), [0010](0010-typed-tags-and-character-identification.md), [0012](0012-evidence-and-merge-pipeline.md) and [0013](0013-categorisation.md).

## Context

Categories are scored by embedding their describing phrases ([0013](0013-categorisation.md)). The owner wants any tag to say in words what it entails, images checked against it by the vision model of phase 5 ([0008](0008-two-tier-image-description.md)), only when asked: over 150,000 images for every tag that model would take days of GPU time.

## Decision

**A tag can carry a description**: optional free text, one or two sentences on what an image with the tag shows, shown where the tag is edited and given to the models. It is the column `tags.description`, edited by "Edit description" in a tag's menu (board 27), stored as typed without surrounding blanks, and changed only by `SetTagDescription`: putting a tag again (a rename) keeps it.

**Matching is one more producer of evidence**, in two steps:

| Step | What runs | Cost |
|---|---|---|
| 1. Shortlist | The description is embedded once and compared with the stored image vectors | Milliseconds for the library |
| 2. Check | The phase 5 vision model gets the image and the tags step 1 found plausible, each with its description, and answers which apply | Seconds per image, one request per image |

- The model chooses only from the list it is given; it cannot invent a tag.
- Step 2's answers are evidence of the producer `matcher`, go through the merge ([0012](0012-evidence-and-merge-pipeline.md)) and become **suggestions**. Step 1 writes no evidence of its own: in phase 4 a described tag is scored in the background by the classifier's phrase rule, producer `classifier` ([0047](0047-phase-4-fast-models.md) §8), so a description never makes two kinds of evidence for the same thing. A model never confirms a tag; a tag set or taken off by hand is never touched ([0034](0034-tags-added-by-hand.md)).
- A per-tag "add without asking above a score" is left until the scores have been seen.

**It runs when asked** ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 27):

| Asked from | Action | What happens |
|---|---|---|
| A file, a selection, a folder | "Suggest tags" | The files go to the front of the queue; suggestions appear on them: in phase 4 from the classifier's rules, phrase and example; in phase 5 also from step 2 |
| A tag with a description | "Find images for this tag" | Step 1 ranks the library into a tab, writing nothing; in phase 5, step 2 checks the best few hundred |

- A run of more than a few files shows the count and a time estimate first, and can be paused and stopped like any job.
- Running over the backlog while idle is a separate switch, off by default.
- Without the description server it works on step 1 alone and says so; without an embedding model it is not offered.

**Categories use the same field**: a medium's or subject's describing phrases ([0013](0013-categorisation.md)) are its description.

**Not for characters**: a description cannot tell a model who a named character is; that stays with the tagger, examples and clusters ([0010](0010-typed-tags-and-character-identification.md)).

| Part | Phase |
|---|---|
| `tags.description` and the field to edit it | 1c |
| Step 1, "Find images for this tag", "Suggest tags" on embeddings alone | 4 (needs the text half of the embedding model, so the tokenizer decision of [0007](0007-ml-runtime-without-python.md)) |
| Step 2 with the vision model, and the estimate before a run | 5, with the local `llama-server` |

## Alternatives considered

Rejected as the method: comparing the caption with the description (kept as extra evidence), asking the vision model about every tag for every image (far too slow), embeddings alone (weak on fine distinctions; kept as shortlist and fallback).

## Consequences

- A tag's description goes with the image to the local `llama-server` the app starts; no other producer sees it, and nothing leaves the machine ([0016](0016-privacy-local-and-remote-producers.md)).
- A changed description makes that tag's `matcher` evidence stale; it is dropped and made again when asked. Its phrase rule is fitted again at once (0047 §8).
- Quality depends on the wording, so the field needs a hint and an example.
- To measure when built: how many tags fit in one request, and where step 1's band between clear match and clear miss lies.
