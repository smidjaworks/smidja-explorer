# 0080: Description groups

Status: Accepted (by recommendation, board 241, 2026-12-13). Built.

## Context

The owner asked whether the Descriptions tab could look more like Look-alikes: a side of groups at the left, the descriptions grouped by how alike they are, "we have those vectors right?" They do: each description has a vector by the text model (role `embedder:text`) in `textvectors.db` (ADR 0027, 0059 §4), the vectors search by meaning reads. Look-alikes already groups the image model's vectors in `vectors.db` (ADR 0047 §7): cells by k-means, each file's ten nearest, mutual pairs at τ or more, connected sets of three or more, split when too large or too loose, named by the medoid, kept beside the vectors under their model, with Tighter and Looser.

## Decision

- **The look-alikes' method and code for the descriptions** (Q1): groups that hold only descriptions alike, not topics that hold every one. `internal/lookalike` is used unchanged. The feature `internal/app/feature/lookalikes` keeps the groups of a *space* (`Space`, `space.go`): the store and the vectors held, the model in its role, the settings it keeps τ and the last full build in, its τ before the owner moved it, whether the owner's "Not alike" answers shape it, its job and its event. The pictures' space is what look-alikes always was; the descriptions' (`NewDescriptionGroups`) is:
  - `textvectors.db` and its vectors held in memory, under the text model in use; a new text model makes them again.
  - Kept there beside the vectors, in the same cells, neighbour lists and groups tables the look-alikes use in `vectors.db`: no new table, no migration.
  - τ from 80 % (`DescriptionTau`): descriptions of one subject by one model share their words and form, so a text model's cosines run lower between pictures alike than the image model's do. Tighter and Looser move it 3 points, kept in `descgroups.tau`, apart from the pictures' τ.
  - Copies of one picture (one duplicates group) count once, as in look-alikes, so the same picture twice makes no group.
  - No "Not alike" or "Take out" (Q4): a group is a way into the list, not a set to tidy, and nothing changes by being in one.
- **A background line of its own**, Description groups (`description_groups`), heavy work as Look-alike groups is, stopped among the readers before `textvectors.db`. It runs a minute after the text model last wrote description vectors, and when the models in their roles change; a full build when there are no cells, the model changed or the descriptions grew by a fifth, else the new ones find their neighbours.
- **Where it shows** (Q2): a side at the left of the Descriptions tab, Look-alikes' side, one component for both (`GroupSide`): the heading with how many groups and pictures, Tighter and Looser, the order, the groups 20 at a time with Show more. Its first row is All descriptions. A group's row shows three of its pictures, how many and how alike, and the first words of its medoid's description (Q3, at most 160 characters).
- **A group chosen is a filter of the list**: `DescriptionQuery.Group`, the medoid, keeps its files; search, Words or Meaning, the other filters, the order, Lines, Cards and Reading work inside it. Its chip above the list takes it off. It is not kept after a restart. A group gone after the groups were made again is refused with `lookalike_group`, and the list goes back to all descriptions.
- **The calls** are on `DescriptionsService`: `Groups` (a page as the look-alikes', with the medoids' descriptions), `GroupsTighter`, `GroupsLooser`; `no_text_model` without the text model; the event `descgroups.changed`.
- **NSFW** (ADR 0079): the groups leave the hidden files out as the look-alikes do; the walk of every service calls `Groups`.

## Consequences

- No new store and no new dependency; the cost is a second set of cells and lists, in `textvectors.db`, and one more heavy line in the Queue.
- Groups by topic, every description in one, are left for later; they could be read from the same cells.
