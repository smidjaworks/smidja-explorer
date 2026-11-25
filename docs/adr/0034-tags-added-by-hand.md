# 0034: Tags added by hand

Status: Accepted; built in phase 1c. Adds to [0010](0010-typed-tags-and-character-identification.md) and [0012](0012-evidence-and-merge-pipeline.md).

## Context

Tagging by hand needs nothing from phase 2 or the rest of phase 3: the `tags`, `aliases` and `file_tags` tables and their store methods exist. The question is whether a hand-typed tag is evidence for the merge or goes around it.

## Decision

Diagram: [tags by hand](../diagrams/tags.svg).

**A tag added by hand goes around the merge.** It is the owner's decision, not a statement to weigh:

| Action by hand | What is stored |
|---|---|
| Add a tag to a file | The assignment in state "confirmed", at once |
| Take a tag off a file | `TakeOff`: a row only the hand supported (`producers` is `["manual"]`) is removed; any other becomes "rejected", so no model suggests it again |
| Add a tag that was rejected | Back to "confirmed" |

The merge never changes a confirmed or rejected assignment ([0012](0012-evidence-and-merge-pipeline.md)), so no model can undo a tag set by hand.

**Where tags are added** ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 26):

- On one file: the "Tags" part of the viewer's panel, with the field "Add a tag" (key `T`). It shows confirmed tags only; suggestions are drawn there from phase 3.
- On a selection: "Tags" on the selection bar and in the file menu, and `T`. It opens the tag editor (board 24), a dialog over the folder titled with the count, field first with the cursor in it: the tags on all of the selection, the tags on some, and the field to add one to all.
- Counting is one SQL statement: confirmed rows of `file_tags` in the selection, grouped by tag (`CountTags`); the editor splits it into all and some. `CountTagsIn` over a query gives each tag's use in the library, which orders the field's list.
- The field lists tags containing what was typed, most used first, and finds a tag by its aliases. The vocabulary is read whole into the UI, matched there, and read again after every change. Its last line makes a new tag ("New tag "rim"", General).

**A new tag is of kind "General".** The field offers no kinds; kind, name and aliases are changed in the tag manager (phase 3).

**Any file can be tagged**, in a library folder or not. A folder holding a tagged file is not pruned.

**Filtering by tag.** "Tags in this view" in the sidebar lists the tags of the files the open folder shows, with counts, its own tag filter left out (`InView`). A click adds the tag to the filter, which shows only files carrying every tag in it; each is a chip in the search field whose cross takes it out. The filter's tags and text are dropped when another folder opens; the kind stays.

**The details view** has a Tags column, the owner's tags A to Z, not sortable; a row carries its tag IDs (`FileRow.tags`), named from the vocabulary.

**A tag's menu** (right click in the sidebar or on a tag in the viewer's panel): "Show files with this tag" (or "Stop filtering by this tag") and "Edit description" (board 27, [0036](0036-tags-with-a-description-matched-on-demand.md)). The description is stored in `tags.description` (migration `20261124000004_tag_description`).

| In 1c | In phase 3 |
|---|---|
| Add and take off tags on one file and a selection | Merge of evidence, suggestions, the review screen |
| Tags in the viewer's panel | Tag manager: rename, merge, retype, aliases |
| Filter by tag; tags in the sidebar | Full-text search, saved views, collections |
| | Undo for tag changes |

## Consequences

- The first tags in the library are all confirmed, which is what the classifier of phase 4 learns from.
- Until undo, a tag put on 500 files by mistake is taken off the same way: select, open the editor, remove.
- Until the tag manager, a misspelt tag can only be taken off its files; empty tags stay in the table.
