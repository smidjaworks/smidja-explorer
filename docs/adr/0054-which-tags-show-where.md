# 0054: Which tags show where

Status: Accepted. Adds to [0049](0049-tag-identity-aliases-and-relations.md) §10 (where tags are shown) and [0053](0053-a-tag-says-which-files-it-is-for.md).

## Context

The owner's items 3 and 8 of 2026-12-01: the sidebar's "Tags in this view" lists every kind, which is long once taggers have run; the tiles show no tags at all; the viewer shows the suggested tags of every kind next to the confirmed ones. The owner wants to choose, per kind, where tags show, and to keep a few tags at the top of the sidebar.

The screens are drawn in design round A. This decision is the data the screens will read, so that the boards can be drawn against settings that already exist.

## Decision

**Two settings, held in Go, validated there, and read with the others in `SettingsDTO`. Until the owner changes them, everything shows as it did before.**

### 1. Per kind: `tagDisplay`

One entry per kind of `contracts.TagKinds`, keyed by the kind:

| Field | Values | Default | What it says |
|---|---|---|---|
| `sidebar` | `all`, `pinned`, `off` | `all` | what "Tags in this view" lists of the kind: its heading with every tag, its heading with only its pinned tags, or nothing of it, its pinned tags left out too |
| `tiles` | `none`, `confirmed`, `suggested` | `none` | the tags drawn on a file's tile: none, the confirmed ones, or the suggested ones too |
| `viewer` | `confirmed`, `suggested` | `suggested` | the tags in the viewer's panel: the confirmed ones, or the suggested ones too |

- `Get` always returns every kind, the defaults filling those never stored; a stored entry of a kind no longer known, or with a value no longer offered, reads as the default. `sidebar` was a switch before it had three values: a stored `true` reads as `all`, a stored `false` as `pinned`. No migration rewrites it; the next save stores the text.
- `Set` stores it with the other settings. A key that is not a kind is refused with `tag_kind_unknown`, a value not offered with `tag_display_setting` (values: kind, sidebar, tiles, viewer), before anything is stored; a kind left out takes its default; a missing `tagDisplay` (null) leaves the stored one as it is.

### 2. Pinned tags: `sidebarTags`

The tags pinned to the top of "Tags in this view", by ID, in the owner's order. Those of a kind set to `all` come first; those of a kind set to `pinned` stay under their kind's heading, in the same order; those of a kind set to `off` are not shown. `SettingsAPI.SaveSidebarTags(tags)` stores them with a call of its own, like the folds, so a save of the other settings never writes an older copy. An unknown tag is refused with `tag_unknown`; one given twice is kept once. `Get` leaves out a tag the library no longer has (merged or deleted). None until the owner pins one.

### 3. One choice per kind

`tagDisplay[kind].sidebar` is the one choice of what "Tags in this view" lists of a kind: All, Pinned only or Off, a SegmentedControl in Settings › Tags and in the sidebar's "Choose tags" popover (board 59, decided 2026-12-02). All lists the kind under its heading; Pinned only keeps the heading with only the kind's pinned tags under it; Off shows nothing of the kind, its pinned tags hidden too, and names it on the folded "Hidden here" line, which shows it for now. The sidebar has no hide of its own: a kind's menu and the "Hidden here" line open Settings › Tags at that kind's row (variant 2, agreed 2026-12-01). The setting `sidebarHiddenKinds` and `SettingsAPI.SaveSidebarHiddenKinds` go.

### 4. Where it lives

`internal/app/tagdisplay.go`; the keys `tagDisplay` and `sidebarTags` in `library.db`'s settings, as JSON. No migration; the old switch is read as above. The tiles read a file's tags from its row: the confirmed ones in `FileRow.Tags`, the suggested ones in `FileRow.Suggested` (`Library.SuggestedTagsOf`). The UI works out what each place shows in `frontend/src/tagdisplay.ts`.

### 5. Proposed, not agreed yet: one flat list (board 89)

The owner's feedback of 2026-12-03: "Tags in this view" without the kinds' headings, each tag with its kind's icon, the tags the owner picks first.

- One flat list: the tags in `sidebarTags` first, in the owner's order, whenever a file here has them, whatever their kind's setting; then, unless the owner chose "Only my tags" (a new setting, `sidebarTagsFill`: `top` or `none`, default `top`), the most used tags here up to 10 rows in all, from the kinds that are on. "Show all" lists every tag here.
- `tagDisplay[kind].sidebar` becomes whether the kind is among the most used: `all` reads as on, `pinned` and `off` as off. Meta is off by default.
- One count per tag: the files here a press shows (confirmed or suggested); the tooltip names the kind and splits the count.
- The medium kind is never listed: the Medium section is its place.
- Choose tags and Manage tags move into the section's menu.

## Consequences

- The boards of round A can draw the choices against settings that exist and are tested.
- The settings are read once with the rest; the UI applies them, Go only stores and checks them.
- A kind is hidden in one place only, so the sidebar never hides a kind that Settings shows.
- An owner who had turned a kind's switch off keeps seeing its pinned tags, now under its heading, since Pinned only is the nearest choice to what the off did.
- A pinned tag that is merged away drops out of the list rather than following its new tag; the owner pins the kept one again.
