# 0036: Tags with a description, matched on demand

Status: Accepted in principle (2026-11-24). The owner proposed it and asked for it to be planned; the numbers and the wording of the prompts are a proposal. Adds to [0008](0008-two-tier-image-description.md), [0010](0010-typed-tags-and-character-identification.md), [0012](0012-evidence-and-merge-pipeline.md) and [0013](0013-categorisation.md).

## Context

Categories are already scored from text: each has describing phrases that the text half of the embedding model turns into a vector, and every stored image vector is compared with it ([0013](0013-categorisation.md)). The owner's idea of 2026-11-24 widens that: any tag can say in words what it entails, an image can be run through Qwen and the answer compared with that description, and a good match adds the tag. The owner also wants this asked for, not run over everything: "on demand require image to be categorized if we want".

A vision-language model takes seconds per image. Run for every tag over 150,000 images it is days of GPU time, again after each changed description. Asked for a selection, it is affordable.

## Decision

**A tag can carry a description**: free text, one or two sentences on what an image with this tag shows. It is optional, it is shown where the tag is edited, and it is what the models are given.

**Matching is one more producer of evidence**, in two steps:

| Step | What runs | Cost |
|---|---|---|
| 1. Shortlist | The description is embedded once. Its vector is compared with the stored image vectors | Milliseconds for the whole library; no model run per image |
| 2. Check | Qwen gets the image and a list of the tags that step 1 found plausible, each with its description, and answers which of them apply | Seconds per image, one request per image |

- Step 2 asks one question per image, not one per tag, and Qwen chooses only from the list it is given. It cannot invent a tag.
- The answers are written as evidence by the producer `matcher` and go through the merge ([0012](0012-evidence-and-merge-pipeline.md)). They become **suggestions**. Nothing is added as a confirmed tag by a model; a tag set or taken off by hand is never touched ([0034](0034-tags-added-by-hand.md)).
- A switch per tag, "add without asking above a score", is left for later, once the owner has seen how good the scores are.

**It runs when asked** ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 27):

| Asked from | Action | What happens |
|---|---|---|
| A file, a selection, a folder | "Suggest tags" | The files go to the front of the queue. The suggestions appear on them |
| A tag with a description | "Find images for this tag" | Step 1 ranks the library; step 2 checks the best few hundred |

- Before a run of more than a few files the app shows the count and an estimate of the time, and the run can be paused and stopped like any job.
- Running it over the backlog while the machine is idle is a separate switch, off by default.
- Without the Qwen server the action still works on step 1 alone and says so. Without an embedding model it is not offered.

**Categories use the same field.** The describing phrases of a medium or a subject ([0013](0013-categorisation.md)) are its description; there is one mechanism, not two.

**What it is not for:** a description cannot tell a model who a named character is. Characters stay with the tagger, the owner's examples and the clusters ([0010](0010-typed-tags-and-character-identification.md)).

**When each part is built:**

| Part | Phase |
|---|---|
| The `description` column on tags, and a field to edit it | 1c, with tags by hand |
| Step 1, "Find images for this tag", "Suggest tags" on embeddings alone | 4 (needs the text half of the embedding model, so the tokenizer decision of [0007](0007-ml-runtime-without-python.md)) |
| Step 2 with Qwen, and the estimate before a run | 5, with the caption client |

## Alternatives considered

- **Compare the caption's text with the description.** Free once captions exist, but a caption leaves out whatever the model did not think to mention. Kept as extra evidence, not as the method.
- **Ask Qwen about every tag for every image.** Too slow by orders of magnitude.
- **Embeddings alone.** Fast, but weak on fine distinctions; it stays as the shortlist and as the fallback.

## Consequences

- A tag's description is sent to the owner's Qwen server with the image. It is the owner's server; no other producer sees it ([0016](0016-privacy-local-and-remote-producers.md)).
- A changed description makes that tag's `matcher` evidence stale; it is dropped and made again when asked.
- The quality depends on how the description is written. The field needs a hint and an example, and "Find images for this tag" is the quick way to see what a description catches.
- To measure when built: how many tags fit in one Qwen request before the answers get worse, and where the band between "clear match" and "clear miss" of step 1 lies.

## Amendment of 2026-11-24: the description is stored from phase 1c

The `description` column of `tags` and "Edit description" in a tag's menu (board 27) are built in phase 1c. The description is stored as typed, without the blanks around it, and is changed only by `SetTagDescription`: putting a tag again (a rename in the tag manager) keeps it. Matching images to it stays in phase 4.
