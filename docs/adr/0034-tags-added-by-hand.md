# 0034: Tags added by hand

Status: Accepted; built in phase 1c, with a first tag manager (board 32) built before phase 3. Adds to [0010](0010-typed-tags-and-character-identification.md) and [0012](0012-evidence-and-merge-pipeline.md).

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
- The field lists tags containing what was typed, most used first, and finds a tag by its other names (aliases). Its last line makes a new tag ("New tag "rim"", General).

**A kind prefix** ([0049](0049-tag-identity-aliases-and-relations.md) §6): the field takes the keys search takes (`character:`, `series:` or `copyright:`, `person:` or `cosplayer:` or `model:`, `artist:`, `medium:`, `subject:`, `general:`, `meta:`), read without regard to case, the name after it trimmed and maybe quoted. The keys are one table in Go (`search.TagKind`); the field asks Go what was typed (`TagAPI.Complete`), and `TagAPI.AddNew` puts it on. With a prefix: the tag of that kind by name, then by an other name of a tag of that kind, else **a new tag of that kind**, even when another kind has the name. Without one: the tag of the name in any kind, General first, else **a new General tag**. An unknown prefix is part of the name (`wip:coat` is a General tag of that name); a key with nothing after it adds nothing. Name, kind, other names and series are changed in the tag manager.

**Any file can be tagged**, in a library folder or not. A folder holding a tagged file is not pruned.

**Filtering by tag** (board 53). "Tags in this view" in the sidebar lists every tag on the files the open folder shows, **confirmed or suggested**, its own tag filters left out (`InView`, one query over the files of the view, `CountTagUsesIn`). Each tag has two counts in two columns under a small header: Files (confirmed) and Suggested, the second in the lighter style; a count of 0 is left blank. A suggestion counts as the tag manager's Suggested column counts it, suggested and not answered, and a Not sure item counts as suggested too; a rejected tag counts on no file. The tags are grouped by kind in the kind order, the most files first within a kind, confirmed and suggested together; each kind shows its first 8, then "and N more" unfolds the rest. While a search is shown the list is "Tags in the results", the same over the results. A click adds the tag to the filter as **confirmed or suggested** (`Filter.SuggestedTags`): the view keeps the files that have it confirmed, suggested or Not sure, not rejected. Its chip in the search field says so ("hatsune miku, confirmed or suggested"); the chip's menu switches between "Confirmed or suggested" and "Confirmed only", which reads as the tag's name alone, and its cross takes it out, as a second click in the list does. Several tags narrow the view, each by itself. A typed `tag:` keeps its meaning: confirmed tags only ([0045](0045-phase-3-merge-review-and-search.md)). The filter's tags and text are dropped when another folder opens; the kind stays.

**The details view** has a Tags column, the owner's tags A to Z, not sortable; a row carries its tag IDs (`FileRow.tags`), named from the vocabulary.

**A tag's menu** (right click in the sidebar or on a tag in the viewer's panel): "Show files with this tag" (or "Stop filtering by this tag") and "Edit description" (board 27, [0036](0036-tags-with-a-description-matched-on-demand.md)). The description is stored in `tags.description` (migration `20261124000004_tag_description`).

**The first tag manager** ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 32) is built before phase 3, for the tags made by hand. It is a tab of its own, like Settings. Its rules, in `TagAPI` and the `TagStore` methods under it:

| Change | Rule |
|---|---|
| The list | Every tag with its kind, series, other names (each with where it came from), description and the files that carry it confirmed, counted over every file, hidden ones too; a tag on no file is listed with 0 |
| Rename, change of kind | A name is unique within its kind, in any case (`UNIQUE (type, name_key)`). A name another tag of the kind has is refused with `tag_name_taken`, naming that tag, and the screen offers to merge into it instead |
| A character's series | Only a character has series, any number, each a series tag; `SetSeries` replaces them all. A tag that stops being a character loses its series; a series that stops being one loses its characters |
| Other names (aliases) | Stored normalised (`tagkey.Alias`: NFKC and lower case, no leading `#`, spaces for `_`, one space between words), with how it was made (typed, Review, a merge, an import, a split). An other name names the same thing as its tag ([0049](0049-tag-identity-aliases-and-relations.md) §3). It belongs to one tag; one of another tag is refused with `alias_taken`, never moved. The name of a tag of another kind is refused with `alias_is_tag` (a person's and an artist's of one name excepted); a text the library's sources state as another kind is refused with `alias_kind_stated` and its count, unless the owner says "Add it anyway" |
| Merge A into B | Only two tags of one kind (`tag_merge_kind`); Possible duplicates' "Change the kind and merge" does both in one step. One transaction. A's files get B. A file that has both keeps the stronger state, confirmed, then rejected, then suggested, so a choice to keep wins and an owner's choice wins over a suggestion; when equal, B's row stays. A's name and aliases become aliases of B; A's description goes to B only if B has none; two characters keep the series of both; A's characters follow it if B is a series. A is deleted |
| Delete | The tag goes with its aliases and its assignments; the files are not touched; its characters lose their series. "Delete them all" deletes every tag no file carries confirmed |

Every change sends `tags.changed` with `reset`: a tag's name or kind shows wherever the tag does, so every view reads its tags again. A merge or a delete is not asked first: each is one step of undo, and its toast has Undo ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §3).

| In 1c, and the first tag manager | In phases 3 and 3b |
|---|---|
| Add and take off tags on one file and a selection | Merge of evidence, suggestions, the review screen |
| Tags in the viewer's panel | In the tag manager: suggested counts, possible duplicates, site-tag mapping |
| Filter by tag; tags in the sidebar | Full-text search (3); saved views, collections (3b) |
| Tag manager: rename, kind, series, aliases, merge, delete | Undo for tag changes (3b); other names checked, split and related tags (4b, [0049](0049-tag-identity-aliases-and-relations.md)) |

## Consequences

- The first tags in the library are all confirmed, which is what the classifier of phase 4 learns from.
- Until undo, a tag put on 500 files by mistake is taken off the same way: select, open the editor, remove.
- A misspelt tag is renamed, or merged into the right one, in the tag manager; empty tags are deleted there.
- A saved view or a review item that names a merged or deleted tag by ID no longer finds it; review items come in phase 3 and saved views in 3b, which handle it.
