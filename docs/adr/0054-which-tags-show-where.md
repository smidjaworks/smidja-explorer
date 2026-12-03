# 0054: Which tags show where

Status: Accepted. Adds to [0049](0049-tag-identity-aliases-and-relations.md) §10 (where tags are shown) and [0053](0053-a-tag-says-which-files-it-is-for.md).

## Context

The owner's items 3 and 8 of 2026-12-01: the sidebar's "Tags in this view" lists every kind, which is long once taggers have run; the tiles show no tags at all; the viewer shows the suggested tags of every kind next to the confirmed ones. The owner wants to choose, per kind, where tags show, and to keep a few tags at the top of the sidebar. The owner's feedback of 2026-12-03, item 3: the section should be simpler, and the owner picks the tags to see there.

The screens are drawn in design round A. This decision is the data the screens will read, so that the boards can be drawn against settings that already exist.

## Decision

**Four settings, held in Go, validated there, and read with the others in `Settings`. "Tags in this view" is one flat list (board 89, agreed with the owner 2026-12-03).**

### 1. Per kind: `tagDisplay`

One entry per kind of `contracts.TagKinds`, keyed by the kind:

| Field     | Values                           | Default                   | What it says                                                                         |
|-----------|----------------------------------|---------------------------|--------------------------------------------------------------------------------------|
| `sidebar` | `all`, `off`                     | `all`, but `off` for meta | whether the kind's tags are among the most used of "Tags in this view"               |
| `tiles`   | `none`, `confirmed`, `suggested` | `none`                    | the tags drawn on a file's tile: none, the confirmed ones, or the suggested ones too |
| `viewer`  | `confirmed`, `suggested`         | `suggested`               | the tags in the viewer's panel: the confirmed ones, or the suggested ones too        |

- `Get` always returns every kind, the defaults filling those never stored; a stored entry of a kind no longer known, or with a value no longer offered, reads as the default. `sidebar` was a switch, then three values: a stored `true` reads as `all`, a stored `false` and the old `pinned` (Pinned only) as `off`. No migration rewrites it; the next save stores the text.
- `Set` stores it with the other settings. A key that is not a kind is refused with `tag_kind_unknown`, a value not offered (`pinned` included) with `tag_display_setting` (values: kind, sidebar, tiles, viewer), before anything is stored; a kind left out takes its default; a missing `tagDisplay` (null) leaves the stored one as it is.
- The medium kind's `sidebar` is never read: the media are never in "Tags in this view", the Medium section is their place (board 58). Settings › Tags and Choose tags do not offer it.

### 2. The tags chosen to come first: `sidebarTags`

The tags the owner chose to come first in "Tags in this view", by ID, in the owner's order, whatever their kind's `sidebar`, whenever a file here has them. `SettingsAPI.SaveSidebarTags(tags)` stores them with a call of its own, like the folds, so a save of the other settings never writes an older copy. An unknown tag is refused with `tag_unknown`; one given twice is kept once. `Get` leaves out a tag the library no longer has (merged or deleted). None until the owner chooses one: in Choose tags (found by name, unticked, dragged into order), "Show first in the sidebar" in a tag's menu, or Settings › Tags.

### 3. What follows them, and the tags left out

- `sidebarTagsFill`: `top` (the default), the most used tags here up to 10 rows in all, from the kinds whose `sidebar` is `all`; or `none`, the chosen tags alone ("Only my tags"). Stored by `Set`; a value not offered stores the default.
- `sidebarTagsOut`: tags never among the most used ("Leave out of the most used" in a tag's menu; taken back in Settings › Tags). `SettingsAPI.SaveSidebarTagsOut(tags)`, checked and kept as `sidebarTags` is.

### 4. The list

- One flat list, no kind headings: each tag a `SidebarRow` with its kind's icon (character mask, series book, person user, artist pencil, subject target, general tag, meta info), its name and one count, the files here a press shows (confirmed or suggested); the tooltip names the kind and splits the count ("Character · 676 files here confirmed, 1,271 only suggested"), the whole name first when it is cut short.
- The chosen tags first; an 8px gap; then what `sidebarTagsFill` says. "Show all N" lists every tag here but the media, most used first; "Show fewer" folds back. With Only my tags and none of them here: "None of your tags is in this view".
- The section's heading counts the tags here ("4 of 52" with Only my tags); its menu holds Choose tags…, the two fills, Manage tags and Tags in Settings. No rows at the foot.
- `TagsInView` already gives each tag its kind and its two counts; the UI adds them, leaves out the media and keeps the first ten (`frontend/src/tagdisplay.ts`). No new call.

### 5. Where it lives

`internal/app/tagdisplay.go`; the keys `tagDisplay`, `sidebarTags`, `sidebarTagsFill` and `sidebarTagsOut` in `library.db`'s settings, as JSON. No migration; the old values are read as above. The tiles read a file's tags from its row: the confirmed ones in `FileRow.Tags`, the suggested ones in `FileRow.Suggested` (`Library.SuggestedTagsOf`). The UI works out what each place shows in `frontend/src/tagdisplay.ts`.

## Consequences

- The boards of round A can draw the choices against settings that exist and are tested.
- The settings are read once with the rest; the UI applies them, Go only stores and checks them.
- A kind is left out of the most used in one place only, so the sidebar never hides a kind that Settings shows; a tag the owner chose shows whatever its kind.
- An owner who had set a kind to Pinned only or Off keeps seeing the tags pinned then, now first in the flat list.
- A chosen tag that is merged away drops out of the list rather than following its new tag; the owner chooses the kept one again.
- The media are said once, in the Medium section, whose counts follow the same rule as the tags' (board 58, rule 4).
