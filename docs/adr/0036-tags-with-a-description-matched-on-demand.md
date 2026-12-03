# 0036: Tags with a description, matched on demand

Status: Accepted; built in phases 1c, 4 and 5. The prompt's wording and the estimate's starting pace are proposals until measured. Adds to [0008](0008-two-tier-image-description.md), [0010](0010-typed-tags-and-character-identification.md), [0012](0012-evidence-and-merge-pipeline.md) and [0013](0013-categorisation.md).

## Context

Categories are scored by embedding their describing phrases ([0013](0013-categorisation.md)). The owner wants any tag to say in words what it entails, images checked against it by the vision model of phase 5 ([0008](0008-two-tier-image-description.md)), only when asked: over 150,000 images for every tag that model would take days of GPU time.

## Decision

**A tag can carry a description**: optional free text, one or two sentences on what an image with the tag shows, shown where the tag is edited and given to the models. It is the column `tags.description`, edited by "Edit description" in a tag's menu (board 27), stored as typed without surrounding blanks, and changed only by `SetTagDescription`: putting a tag again (a rename) keeps it.

**Matching is one more producer of evidence**, in two steps:

| Step         | What runs                                                                                                                       | Cost                                     |
|--------------|---------------------------------------------------------------------------------------------------------------------------------|------------------------------------------|
| 1. Shortlist | The description is embedded once and compared with the stored image vectors                                                     | Milliseconds for the library             |
| 2. Check     | The phase 5 vision model gets the image and the tags step 1 found plausible, each with its description, and answers which apply | Seconds per image, one request per image |

- The model chooses only from the list it is given; it cannot invent a tag.
- Step 2's answers are evidence of the producer `matcher`, go through the merge ([0012](0012-evidence-and-merge-pipeline.md)) and become **suggestions**. Step 1 writes no evidence of its own: in phase 4 a described tag is scored in the background by the classifier's phrase rule, producer `classifier` ([0047](0047-phase-4-fast-models.md) §8), so a description never makes two kinds of evidence for the same thing. A model never confirms a tag; a tag set or taken off by hand is never touched ([0034](0034-tags-added-by-hand.md)).
- A per-tag "add without asking above a score" is left until the scores have been seen.

**Step 2 as built** (phase 5):

- **The shortlist** of a file (`Classifier.Shortlist`) is its hits under the embedding model's rules, each above its floor, from its stored vectors; of those, the described tags the owner did not decide on the file and did not have checked against the same description, the likeliest first, at most `c.MaxMatchTags` = 8. "Find images for this tag" checks its one tag on its best `api.SuggestTagFiles` = 300 matches not answered.
- **The check** is a match job per image in the describe lane, at the selection's priority, on the description model's server (`ServerMatcher`, prompt version 1): one chat with the image and the tags, each with its name and description; the answer's schema is a boolean per tag. It is held and paused with the description model and waits for the server with its codes; a file fails alone on `cut`, `unreadable` or `refused`.
- **The evidence** is one `tag_scores` row per file and model, producer `matcher`: every tag checked, 1000 for yes, 0 for no, and the hash of the description it was checked against. A yes counts as trust 0.75 at rank 6, so alone it is a suggestion at 60%; a no is not evidence against the tag. A check whose description has changed since is left out by the merge, and changing a description has the tag's files merged again.
- **The API** (`api.SuggestAPI`): `Plan(files)` and `PlanForTag(tag)` give the files, the checks to make (files with a tag to check), the seconds, whether to ask first (over `api.SuggestAskOver` = 20 files), and `no_description_model` when step 2 cannot run; `Run` and `RunForTag` start them; `Status` and the event `suggest.progress` give Done, Failed and Total since the checks last ran out, and the line's state and reason. Without an image similarity model `Plan` and `Run` are refused.
- **The estimate** is the checks × the pace the checks were seen to keep (a moving mean), else the descriptions', else 4 seconds; plus 30 seconds when the app's server is not running and must load the model.

**It runs when asked** ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 27):

| Asked from                    | Action                     | What happens                                                                                                                                                |
|-------------------------------|----------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------|
| A file, a selection, a folder | "Suggest tags"             | The files go to the front of the queue; suggestions appear on them: in phase 4 from the classifier's rules, phrase and example; in phase 5 also from step 2 |
| A tag with a description      | "Find images for this tag" | Step 1 ranks the library into a tab, writing nothing; in phase 5, step 2 checks the best few hundred                                                        |

- A run of more than 20 files with checks to make shows the count and a time estimate first (board 91); it pauses with the models' one pause. Find images for this tag offers the check of its best matches beside the count and the time, and starts it on the click. One pill and one toast follow the checks; the results are suggestions in Review, by the description model.
- Running over the library while nothing else waits is a separate switch in Settings › Background work, off by default (board 93): while on, the library is walked from a cursor once the descriptions are done, a file with a described tag to check getting a match job at the backlog's priority, and walked again at most an hour after it reached the end. The Queue shows a card each for the checks ("Tag checks", saying what asked for them) and for the leftover resolver ("New names"), their failures under `match:<model>` and `resolve:<model>`.
- The description model's evidence is named in Review as one source, the description model, by what it did: checked a tag, or read a new name; a new name's panel offers the tag it read the name as on the most of its files as another name for that tag (board 92).
- Without the description server it works on step 1 alone and says so; without an embedding model it is not offered.

**Categories use the same field**: a medium's or subject's describing phrases ([0013](0013-categorisation.md)) are its description.

**Not for characters**: a description cannot tell a model who a named character is; that stays with the tagger, examples and clusters ([0010](0010-typed-tags-and-character-identification.md)).

| Part                                                                   | Phase                                                                                                                                                                                                  |
|------------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `tags.description` and the field to edit it                            | 1c                                                                                                                                                                                                     |
| Step 1, "Find images for this tag", "Suggest tags" on embeddings alone | 4 (needs the text half of the embedding model, so the tokenizer decision of [0007](0007-ml-runtime-without-python.md))                                                                                 |
| Step 2 with the description model, and the estimate before a run       | 5, with the local `llama-server` (built, with the UI of boards 91 to 93: the question, the pill and the toasts, the check in Find images for this tag, the Queue's cards and the whole-library switch) |

## Alternatives considered

Rejected as the method: comparing the caption with the description (kept as extra evidence), asking the vision model about every tag for every image (far too slow), embeddings alone (weak on fine distinctions; kept as shortlist and fallback).

## Consequences

- A tag's description goes with the image to the local `llama-server` the app starts; no other producer sees it, and nothing leaves the machine ([0016](0016-privacy-local-and-remote-producers.md)).
- A changed description makes that tag's `matcher` evidence stale; it is dropped and made again when asked. Its phrase rule is fitted again at once (0047 §8).
- Quality depends on the wording, so the field needs a hint and an example.
- To measure with the real model: how many tags fit in one request (8 for now), the pace of a check, and where step 1's band between clear match and clear miss lies.
