# 0085: Scoring methods, ready-made rules and tags put on by a rule

Status: Accepted (the owner, 2026-12-22). The screen is board 262.

## Context

Photo or illustration should be told on a fresh library, before the owner taught anything, and a tag the classifier is sure of should not need a click. The classifier of [0044](0044-the-classifier-learns-rules-not-models.md) had one phrase per tag, one list of rule kinds written into its code in several places, and no way for a score to put a tag on.

What was measured, on 2,142 openly licensed pictures the methods had never seen (1,594 photos, 548 drawings; the scripts and results are in the sister repository `smidja-explorer-research`, `medium/`), with SigLIP 2 So400m:

| Photo against drawing                                 | Right  |
|-------------------------------------------------------|--------|
| One phrase each                                       | 85.3 % |
| 5 and 6 general phrases, each scored apart            | 95.8 % |
| The same phrases, the middle of their vectors         | 97.9 % |
| The middle, with a linear rule learned beside it      | 98.3 % |
| A small neural network                                | 97.0 % |

Among all seven media it is another matter: today's phrases rank photo first for 14 % of the photos, "AI-generated" for 82 %. Better phrases for photo and illustration alone do not mend that (11 %); with "AI-generated" held back they reach 78 %.

## Decision

**1. A description is one phrase a line.** A rule of words is the normalised middle of its phrases' vectors (`classify.Middle`), one phrase its own vector as before. It stays one list of weights, so nothing changes in what is stored. "Find images for this tag" ranks by the same middle. This holds for any tag.

**2. An embedding model may bring ready-made rules.** Its catalogue entry lists them (`ready_rules`): a tag's kind and name, phrases, the phrases it is told apart from, and a slope and bias measured for them. The rule is the middle of the phrases less the middle of those against, a kind of its own (`ready`), trusted as an example rule since its calibration was measured. The app reads them from its built-in catalogue, so an installed model gets a change of them. The order is: the owner's examples, the owner's own words, the ready-made rule, the description the tag came with. A ready-made rule names the description it stands for, so a tag the owner describes in other words is scored by those.

**No model brings any yet.** Photo and illustration need rules that hold against the other five media, which are not measured (renders, screenshots and the base model are missing from the pictures).

**3. A way to score is one row of a table** (`internal/classify/methods.go`): its kind, when it has examples enough, its fit, its log-odds for a vector, its floor and its trust. The evidence, the merge's trust, Review's filter and the media's softmax follow the table. A small network would be a row whose fit packs its layers into the weights. None is added: it scored no better than the linear rule.

**4. A rule of the owner's puts a tag on** (`contracts.AutoRule`): a tag, a percentage from 50 to 99, on or off. Any tag the classifier scores may have one; none exists until the owner makes it.

- **The percentage is the classifier's own probability**, not the merge's confidence. The merge multiplies it by a trust and caps it, so evidence can be added up; a rule at 95 % would never fire on it. Taggers' scores are not probabilities and faces have their own answers, so neither fires a rule.
- **The merge carries it out** (`merge.Automatic`), on what it would propose: never a tag the owner confirmed or rejected, never a medium when the owner chose another or when anything else speaks for another (the file's own AI data, a tagger, a sidecar).
- **The tag is confirmed, with the producer `auto_tag`** and without `manual`, until the owner answers for it (`contracts.RuleMade`). Search, filters and counts treat it as any tag of the file.
- **It teaches nothing.** The classifier, the match by face, the comparison of taggers and the fit of the descriptions' scale read the owner's own answers only (`Query.OwnersOnly`). A rule that learned from itself would grow sure of its mistakes. Confirming such a tag by hand makes it an example, and taking it off makes a rejection.
- **A run can be taken back whole** (`TakeBackAutoRun`), but for the tags the owner has answered for since. A run is one pass of the merge, kept in `auto_tagged`. Runs are not steps of undo, which keeps 50 and would fill with them; taking one back is a step.
- **A file is tagged by a rule once.** What the owner took back is not put on again by the next pass.
- **Another medium chosen by hand takes off the one a rule put on**, never one the owner put on.
- **The rule sits with its tag** in the tag manager and starts at 95 %. One that would tag files at once asks first, with how many and those it is least sure of; the count is the merge's own reading of the same files (`Core.autoWould`), so it is what the rule then does.
- **Hidden files are left out of what the window is told** (the count, the samples, the runs), as everywhere ([0079](0079-files-and-folders-marked-nsfw.md)); the rule tags them all the same, and a run taken back takes them too.

## Alternatives considered

- **Each phrase scored apart**, the best or their log-mean: worse on the pictures measured, and not one list of weights.
- **A third state beside suggested and confirmed.** Every reader of confirmed tags would have to learn it, and one that did not would hide the tag; the few readers that learn from answers are easier to name.
- **A small neural network now**: no better, and it needs far more examples than an owner gives.
- **Rules on the merge's confidence**: a number the owner cannot read as "right so many times in a hundred".

## Consequences

- The classifier's version goes to 3, and the merge counts a new kind: at the first start every rule is fitted again and the library merged again, in the background, with the same results for a description of one line. A description of several lines is scored by its lines from then on.
- A tag a rule put on is exported as a confirmed tag, so an import elsewhere takes it as the owner's answer.
- Rolling the library's schema back makes the tags the rules put on suggestions again.
- Open: ready-made rules for photo and illustration.
