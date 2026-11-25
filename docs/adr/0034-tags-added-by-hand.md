# 0034: Tags added by hand

Status: Accepted (2026-11-24; fully accepted by the owner on 2026-11-25, as built). The owner asked for tags by hand and agreed that they are built first, before phase 2. The rules for what is stored are a proposal the owner can overturn. Adds to [0010](0010-typed-tags-and-character-identification.md) and [0012](0012-evidence-and-merge-pipeline.md).

## Context

Tagging by hand was one line of phase 3 ("manual tagging for a selection"), behind sources (phase 2) and next to the merge, the review screen and search. The owner asked on 2026-11-24 for a way to add tags to files by hand. It needs none of what phase 2 and the rest of phase 3 build: the `tags`, `aliases` and `file_tags` tables exist, and the store already puts a tag, sets its state on files and filters by it.

The plan also left a question open: is a tag typed by the owner one more piece of evidence for the merge, or does it go around the merge?

## Decision

Diagram, as built: [tags by hand](../diagrams/tags.svg).

**A tag added by hand goes around the merge.** It is the owner's decision, not a statement to be weighed:

| Action by hand | What is stored |
|---|---|
| Add a tag to a file | The assignment in state "confirmed", at once |
| Take a tag off a file | State "rejected", so no model suggests it for that file again. If nothing but the owner ever supported the tag, the row is simply removed |
| Add a tag that was rejected before | Back to "confirmed" |

The merge never changes a confirmed or a rejected assignment ([0012](0012-evidence-and-merge-pipeline.md)); that rule already holds in the store, so nothing a model does later can undo a tag set by hand.

**Where tags are added** ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 26):

- On one file: the "Tags" part of the viewer's panel, with the field "Add a tag" (key `T`).
- On a selection: "Tags" on the selection bar and in the file menu, and `T`. It opens the tag editor of board 24: the tags on all of the selection, the tags on some of it, and the field to add one to all.
- The field lists the tags that hold what was typed, most used first, and finds a tag by its aliases. Its last line makes a new tag.

**A new tag made in the field is of the kind "General".** Kind, name and aliases are changed in the tag manager, which stays in phase 3. Until then every tag made by hand is General.

**Any file can be tagged**, in a library folder or not, as any file can have a note. A folder that holds a tagged file is not pruned (the store's rule already).

**It is built before phase 2**, as phase 1c:

| In 1c | Stays in phase 3 |
|---|---|
| Add and take off tags on one file and on a selection | The merge of evidence, suggestions, the review screen |
| Tags shown in the viewer's panel | Tag manager: rename, merge, retype, aliases |
| Filter the open folder by tag; tags in the sidebar | Full-text search, saved views, collections |
| | Undo for tag changes |

## Consequences

- Tags by hand arrive without sources or models. The first tags in the library are all confirmed ones, which is what the classifier of phase 4 learns from.
- Until undo exists (phase 3), a tag put on 500 files by mistake is taken off the same way it was put on: select, open the editor, remove.
- With no tag manager in 1c, a misspelt tag cannot be renamed; it can only be taken off its files. Empty tags stay in the table until phase 3.
- Still to settle when 1c starts: how tags that are on only some of a large selection are counted quickly, and whether the field offers the kinds (character, series, artist) before the tag manager exists.

## Amendment of 2026-11-24: the two questions left open, as built

- **Counting the tags of a large selection.** The store counts in one SQL statement: the confirmed rows of `file_tags` whose file is in the selection, grouped by tag (`CountTags`). The editor splits the result into the tags on all the files and those on some; nothing is counted file by file in Go or in the UI. The same count over a query (`CountTagsIn`) gives each tag's use in the library, which orders the field's list.
- **Kinds in the field.** The field does not offer kinds. Every tag made in it is General, as decided above; the line that makes it says so ("New tag "rim"", General). The kinds come with the tag manager.
- **What the viewer shows.** The "Tags" part shows the confirmed tags only. Suggestions are drawn there from phase 3, when something makes them.
- **Taking a tag off.** `TakeOff` removes a row that only the hand supported (`producers` is `["manual"]`), and rejects any other.
- **The editor** is a dialog over the folder, titled with the count, with the field first and the cursor in it (board 24, updated). The vocabulary is read whole into the UI and matched there as the owner types; it is read again after every change.
- **Filtering by tag.** "Tags in this view" in the sidebar lists the tags of the files the open folder shows, with their counts, its own tag filter left out so another tag can still be added (`InView`). A click adds the tag to the filter, which shows only the files that carry every tag in it; each is a chip in the search field, whose cross takes it out. The tags of the filter, like its text, are dropped when another folder is opened; the kind stays.
- **The details view** has a Tags column, the owner's tags A to Z. It does not sort; a row carries the IDs of its tags (`FileRow.tags`), named from the vocabulary.
- **A tag's menu**, on a right click in the sidebar or on a tag in the viewer's panel: "Show files with this tag" (or "Stop filtering by this tag") and "Edit description" (board 27, [0036](0036-tags-with-a-description-matched-on-demand.md)). The description is stored in `tags.description` (migration `20261124000004_tag_description`); nothing reads it until phase 4.
