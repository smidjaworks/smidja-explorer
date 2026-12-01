# 0054: Which tags show where

Status: Accepted. Adds to [0049](0049-tag-identity-aliases-and-relations.md) §10 (where tags are shown) and [0053](0053-a-tag-says-which-files-it-is-for.md).

## Context

The owner's items 3 and 8 of 2026-12-01 ([next phase](../next-phase.md), part 2b): the sidebar's "Tags in this view" lists every kind, which is long once taggers have run; the tiles show no tags at all; the viewer shows the suggested tags of every kind next to the confirmed ones. The owner wants to choose, per kind, where tags show, and to keep a few tags at the top of the sidebar.

The screens are drawn in design round A. This decision is the data the screens will read, so that the boards can be drawn against settings that already exist.

## Decision

**Three settings, held in Go, validated there, and read with the others in `SettingsDTO`. Until the owner changes them, everything shows as it did before.**

### 1. Per kind: `tagDisplay`

One entry per kind of `contracts.TagKinds`, keyed by the kind:

| Field | Values | Default | What it says |
|---|---|---|---|
| `sidebar` | on, off | on | the kind's tags are listed in "Tags in this view" |
| `tiles` | `none`, `confirmed`, `suggested` | `none` | the tags drawn on a file's tile: none, the confirmed ones, or the suggested ones too |
| `viewer` | `confirmed`, `suggested` | `suggested` | the tags in the viewer's panel: the confirmed ones, or the suggested ones too |

- `Get` always returns every kind, the defaults filling those never stored; a stored entry of a kind no longer known, or with a value no longer offered, reads as the default.
- `Set` stores it with the other settings. A key that is not a kind is refused with `tag_kind_unknown`, a value not offered with `tag_display_setting` (values: kind, tiles, viewer), before anything is stored; a kind left out takes its default; a missing `tagDisplay` (null) leaves the stored one as it is.

### 2. Pinned tags: `sidebarTags`

The tags pinned to the top of "Tags in this view", by ID, in the owner's order. `SettingsAPI.SaveSidebarTags(tags)` stores them with a call of its own, like the folds, so a save of the other settings never writes an older copy. An unknown tag is refused with `tag_unknown`; one given twice is kept once. `Get` leaves out a tag the library no longer has (merged or deleted). None until the owner pins one.

### 3. Hidden kinds: `sidebarHiddenKinds`

The kinds the sidebar's own menu hides from "Tags in this view", by kind, in the kind order. `SettingsAPI.SaveSidebarHiddenKinds(kinds)` stores them with a call of its own; an unknown kind is refused with `tag_kind_unknown`. None until the owner hides one.

`tagDisplay[kind].sidebar` is the choice made in Settings; `sidebarHiddenKinds` is the quick one made in the sidebar. A kind is listed in the sidebar when its `sidebar` is on and it is not hidden there. The boards of round A may fold the two into one; the data then keeps the one they use.

### 4. Where it lives

`internal/app/tagdisplay.go`; the keys `tagDisplay`, `sidebarTags` and `sidebarHiddenKinds` in `library.db`'s settings, as JSON. No migration.

## Consequences

- The boards of round A can draw the choices against settings that exist and are tested.
- The settings are read once with the rest; the UI applies them, Go only stores and checks them.
- A pinned tag that is merged away drops out of the list rather than following its new tag; the owner pins the kept one again.
