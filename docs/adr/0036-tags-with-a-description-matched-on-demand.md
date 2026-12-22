# 0036: Tags with a description, matched on demand

Status: Accepted. The prompt's wording and the estimate's starting pace are proposals until measured. Adds to [0008](0008-two-tier-image-description.md), [0010](0010-typed-tags-and-character-identification.md), [0012](0012-evidence-and-merge-pipeline.md) and [0013](0013-categorisation.md).

## Context

Categories are scored by embedding their describing phrases ([0013](0013-categorisation.md)). The owner wants any tag to say in words what it entails, images checked against it by the description model ([0008](0008-two-tier-image-description.md)), only when asked: over 150,000 images for every tag that model would take days of GPU time.

## Decision

**A tag can carry a description**: optional free text, one or two sentences on what an image with the tag shows, shown where the tag is edited and given to the models. It is the column `tags.description`, edited by "Edit description" in a tag's menu (board 27), stored as typed without surrounding blanks, and changed only by `SetTagDescription`: putting a tag again (a rename) keeps it.

**Matching is one more producer of evidence**, in two steps:

| Step         | What runs                                                                                                                          | Cost                                     |
|--------------|------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------|
| 1. Shortlist | The description is embedded once and compared with the stored image vectors                                                        | Milliseconds for the library             |
| 2. Check     | The description model gets the image       and the tags step 1 found plausible, each with its description, and answers which apply | Seconds per image, one request per image |

- The model chooses only from the list it is given; it cannot invent a tag.
- Step 2's answers are evidence of the producer `matcher`, go through the merge ([0012](0012-evidence-and-merge-pipeline.md)) and become **suggestions**. Step 1 writes no evidence of its own: a described tag is scored in the background by the classifier's phrase rule, producer `classifier` ([0047](0047-phase-4-fast-models.md) §8), so a description never makes two kinds of evidence for the same thing. A model never confirms a tag; a tag set or taken off by hand is never touched ([0034](0034-tags-added-by-hand.md)).
- A per-tag "add without asking above a score" is left until the scores have been seen.

**Step 2 in detail:**

- **The shortlist** of a file (`Classifier.Shortlist`) is its hits under the embedding model's rules, each above its floor, from its stored vectors; of those, the described tags the owner did not decide on the file and did not have checked against the same description, the likeliest first, at most `c.MaxMatchTags` = 8. "Find images for this tag" checks its one tag on its best `api.SuggestTagFiles` = 300 matches not answered.
- **The check** is a match job per image in the describe lane, at the selection's priority, on the description model's server (`ServerMatcher`, prompt version 1): one chat with the image and the tags, each with its name and description; the answer's schema is a boolean per tag. It is held and paused with the description model and waits for the server with its codes; a file fails alone on `cut`, `unreadable` or `refused`.
- **The evidence** is one `tag_scores` row per file and model, producer `matcher`: every tag checked, 1000 for yes, 0 for no, and the hash of the description it was checked against. A yes counts as trust 0.75 at rank 6, so alone it is a suggestion at 60%; a no is not evidence against the tag. A check whose description has changed since is left out by the merge, and changing a description has the tag's files merged again.
- **The API** (`api.SuggestAPI`): `Plan(files)` and `PlanForTag(tag)` give the files, the checks to make (files with a tag to check), the seconds, whether to ask first (over `api.SuggestAskOver` = 20 files), and `no_description_model` when step 2 cannot run; `Run` and `RunForTag` start them; `Status` and the event `suggest.progress` give Done, Failed and Total since the checks last ran out, and the line's state and reason. Without an image similarity model `Plan` and `Run` are refused.
- **The estimate** is the checks × the pace the checks were seen to keep (a moving mean), else the descriptions', else 4 seconds; plus 30 seconds when the app's server is not running and must load the model.

**It runs when asked** ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 27):

| Asked from                    | Action                     | What happens                                                                                                                        |
|-------------------------------|----------------------------|-------------------------------------------------------------------------------------------------------------------------------------|
| A file, a selection, a folder | "Suggest tags"             | The files go to the front of the queue; suggestions appear on them from the classifier's rules, phrase and example, and from step 2 |
| A tag with a description      | "Find images for this tag" | Step 1 ranks the library into a tab, writing nothing; step 2 on its best few hundred is 'Suggest "tag" for these' in the tab        |

- **One path per job** (board 134): a tag's pictures are answered in two places only, both keeping the answer the same way (`ReviewService.Confirm` and `Reject`): **Review** for what the background work suggested, and **Images for a tag** on demand, its tiles ticked as Review's and answered with Confirm and Reject ticked (A and R), so a rejected picture is not offered for the tag again and the classifier counts it as a negative. Asking the description model is one name, **Suggest**, in three scopes of the same work: Suggest tags on pictures, Suggest "tag" for these on a tag's best matches, Suggest tags for the whole library in the background in Settings; the Queue's card is Suggesting tags. Tags from descriptions has no entry point: its suggestions arrive in Review. The tag manager has no "Find descriptions like this tag": Review by tag, From descriptions, and the search line cover it.
- A run of more than 20 files with checks to make shows the count and a time estimate first (board 91); it pauses with the models' one pause. Find images for this tag offers the check of its best matches beside the count and the time, and starts it on the click. One pill and one toast follow the checks; the results are suggestions in Review, by the description model.
- Running over the library while nothing else waits is a separate switch in Settings › Tags, off by default (board 93, named on board 134, placed by board 162): while on, the library is walked from a cursor once the descriptions are done, a file with a described tag to check getting a match job at the backlog's priority, and walked again at most an hour after it reached the end. The Queue shows a card each for the checks ("Suggesting tags", saying what asked for them) and for the leftover resolver ("New names"), their failures under `match:<model>` and `resolve:<model>`.
- The description model's evidence is named in Review as one source, the description model, by what it did: checked a tag, or read a new name; a new name's panel offers the tag it read the name as on the most of its files as another name for that tag (board 92).
- Without the description server it works on step 1 alone and says so; without an embedding model it is not offered.

**A tag's context** (board 111): beside its description a tag keeps up to 10 **links**, each an http or https address and a title in the owner's words, in the owner's order (`tag_links` in `library.db`, one step of undo per change). A link opens in the system browser on a press through `SourceAPI.OpenURL`, which takes only http and https; the app never fetches one: no title, preview or icon is read. The tag manager edits them (a ReorderList with Address, Title and Add), "About this tag" in every tag's menu shows the kind, the files, the other names, the description and the links, and a tag chip's tooltip, and an item's of the tag field's list, is the description's first sentence. Links go with the tag into an export and come back on an import only onto a tag with none; a merge keeps both tags' links, the kept tag's first, one of each address, at most 10; MCP's `get_tag` gives them ([0028](0028-command-line-and-mcp-server.md)).

**Tags from the pictures' descriptions** (board 111), the third way a description is used, besides step 1 and step 2:

- Only the describing kinds (medium, subject, general, meta) are matched; a character, series, person or artist never is.
- A tag's **passage** is `name (other names): description`, or its names alone without a description. Whenever the text model holds its role (`embedder:text`, [0059](0059-model-contracts-and-search-by-meaning.md) §4) the job "Tags from descriptions" (`internal/app/captionmatch*.go`, the Queue's line `caption_match`) has it read each passage with the model's query instruction and keeps one vector per tag and model in `textvectors.db`'s `tag_vectors`, with the passage's hash; a tag whose hash changed is read again. It has no switch of its own; it is heavy work, held as the other model work is and paused on its own line.
- Each description is matched two ways, written as `tag_scores` evidence of the producer `caption_match` with each tag's description hash: **the vectors** (model `vectors:<text model>`): its vector against the tags', the estimate from the scale fitted on the owner's answers (below), else the model's calibration, else the cosine kept to 0 to 1, the best 20 at 0.3 or more kept, of which the merge counts the best 5; and **the words** (model `words`, 1000 each): the tag's name, other names and the phrases in quotes in its description found in the description shown as whole words in order, folded as search folds them, a plural `s` off (`internal/tags/tagtext`).
- A file is matched when the text model has read its description; a tag whose passage changed, came or went is matched again over every description with a vector, from a cursor kept in the settings. A change of the text model or of `tagtext.Version` matches everything again.
- In the merge `caption_match` is rank 6, trust 0.5 per signal, sharing rank 6's cap of 60% with the description model's check and the resolver: one signal alone is Not sure, both together a suggestion at 60%. It is evidence only, never a tag put on. An entry whose tag's description has changed since is left out, as the check's are. Review names it "Its description", by its words or as read by the text model, and "Found from" has a line for it.
- **Scored by the owner's answers** (board 134): the match's suggestions the owner confirmed or rejected (`Library.AnsweredBy("caption_match")`: the tag on the file still names the producer), each with the cosine of its description's vector and its tag's, fit the scale by Platt scaling (`classify.FitScale`) from 50 answers with at least 5 of each; until then the model's own scale from its catalogue entry, else the cosine. The answers are counted every 10 minutes at most; the scale is fitted again when they moved by a tenth, and is kept in the setting `captionmatch.fit` with its model, count and time. The scale in use is part of the matching's state: a new one matches every description again, on the processor. Tags added by hand are not answers: they would make the match sure of everything. Settings › Background work › Tags with a description says which in one row, "Using your answers" with the count and the date, else what is used until how many answers.
- The tag manager's panel says why to write a description (the hint under the field), "How it is suggested" (the text model, whether it read the tag as it is now, the words found), and "Used often, no description" under Needs attention (a describing kind on 20 files or more without a description, not an alert). The Descriptions tab shows "Tags like this sentence" (the 5 nearest by the text model) over a search by meaning, and "Tags it suggests" beside the chosen description, its words marked, a press confirming and the cross rejecting.
- **Known limits**: the words signal does not read a negation ("there is no fog" has fog); the vectors' floor of 0.3 and the trust of 0.5 are starting values from a toy embedder; the fit sees only what the match suggested, so it learns how sure a suggestion is, not where a miss lies below the floor.

**Categories use the same field**: a medium's or subject's describing phrases ([0013](0013-categorisation.md)) are its description.

**Not for characters**: a description cannot tell a model who a named character is; that stays with the tagger, examples and clusters ([0010](0010-typed-tags-and-character-identification.md)).

## Alternatives considered

Rejected as the method: comparing the caption with the description (kept as extra evidence), asking the vision model about every tag for every image (far too slow), embeddings alone (weak on fine distinctions; kept as shortlist and fallback).

## Consequences

- A tag's description goes with the image to the local `llama-server` the app starts; no other producer sees it, and nothing leaves the machine ([0016](0016-privacy-local-and-remote-producers.md)).
- A changed description makes that tag's `matcher` evidence stale; it is dropped and made again when asked. Its phrase rule is fitted again at once (0047 §8). Its `caption_match` entries are left out until the text model has read it again and matched it again.
- A link is the owner's words and stays on the machine unless the owner clicks it; it goes into an export and to an assistant through `get_tag`.
- Quality depends on the wording, so the field needs a hint and an example.
- To measure with the real model: how many tags fit in one request (8 for now), the pace of a check, and where step 1's band between clear match and clear miss lies.
