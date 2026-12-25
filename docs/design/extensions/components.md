# Extensions: the components

The detailed design of every component an extension's view is made of: what it is for, its fields with their types, defaults and limits, the design-system component that draws it, its states, how it behaves under the pointer and the keys, what it sends back, how a patch changes it, what the app checks, and an example. Part of [the extensions design](../extensions.md) (§8 to §10) and of [ADR 0072](../../adr/0072-extensions-hooks-and-blocks.md), accepted; the explorer profile's schema (smidja-extensions, `schema/explorer-1.json`; the core's blocks in `docs/core/components.md`, the profile's in `docs/profiles/explorer.md` §6, which win where they differ from this file; a copy here in [internal/extensions/schema](../../../internal/extensions/schema/SOURCE)) holds every field written here, and [the page](https://claude.ai/artifact/3QN7WSP6eN7N6arxHyCcBv) draws each one beside its JSON.

## Contents

1. [Principles](#1-principles)
2. [The view and the frame](#2-the-view-and-the-frame)
3. [Shared parts](#3-shared-parts)
4. [Text and headings](#4-text-and-headings): `heading`, `text`, `snippet`
5. [Facts and states](#5-facts-and-states): `fields`, `facts`, `status`, `notice`, `progress`, `empty`
6. [The library's things](#6-the-librarys-things): `files`, `tags`, `swatches`
7. [Lists and tables](#7-lists-and-tables): `list`, `table`
8. [Input and actions](#8-input-and-actions): `form` and its field kinds, `actions`
9. [Grouping](#9-grouping): `section`, `card`
10. [Pictures](#10-pictures): `image`, `chart`, `canvas`
11. [Changing a view](#11-changing-a-view): replies, patches, what is kept
12. [Places and widths](#12-places-and-widths)
13. [Limits](#13-limits)
14. [What the design system needs](#14-what-the-design-system-needs)
15. [A new component](#15-a-new-component)

## 1. Principles

- **The tool says what, the app says how.** A block is data; the app draws it with one of the design system's components, so an extension looks and behaves like the app, in both themes, at every width, with the app's keys and focus. No block takes a colour, a size, a font or a class.
- **One pattern, one component.** Every block maps to a component the app already has (or one the design system gains first, [§14](#14-what-the-design-system-needs)). A block never draws a one-off copy of something the system has.
- **Text is the tool's, shown as written**, in the request's `language`: never markup, never interpreted, except the Markdown subset of `text`. The app's own words (the frame, the states, Copy, Try again) come from its i18n.
- **Every value is checked in Go** before anything is drawn: types, limits, references to files and tags, icon names. What fails is left out and logged ([§13](#13-limits)); the rest is drawn.
- **Reachable by the keyboard** in the order of the blocks; every picture has words (`alt`, `label`).
- **Newer tools never break older apps**: a block type the app does not know is drawn as a `notice` "This extension needs a newer smidja explorer", and logged. The schema lists the types of its protocol version and refuses others, so an author's typo is caught in the editor; the app holds only a view's frame (`id`, `state`, that `blocks` is a list, no field it does not know) to the schema and checks each block on its own ([§13](#13-limits)), so an unknown `type` is newer, not an error, and a value past its limit costs that value or its block, never the view. `smidja extension check` holds the whole view to the schema.

## 2. The view and the frame

A view is the answer to `view` and the body of an action's `view` reply:

| Field | Type | Default | Limits | Meaning |
|---|---|---|---|---|
| `id` | id | required | 40 characters | The tool's name for it, sent back with each action |
| `title` | text | none | 500 | Shown in the frame's head after the place's title |
| `state` | string | none | 8 KiB | Opaque; sent back with the next `view` and every action of the place, so a tool may keep no state |
| `refresh` | integer | none | ≥ 5 s | `view` called again this often while the place is shown and the window is in view |
| `blocks` | block[] | required | 200, counting nested ones | Drawn top to bottom, `space-3` apart |

**The frame** is the app's, around every view, the same in every place:

| Part | Drawn by | Holds |
|---|---|---|
| Head | `Heading` (level 3 in the viewer's panel, level 2 in a tab, the `Dialog`'s title) | The extension's icon (its manifest's `icon`), the place's title, the view's `title` in mute; at its end a `MenuButton` with Refresh, Open log, Settings of this extension |
| Body | The blocks | — |
| Attribution | In a dialog's foot and in every toast | "From <extension>" in mute |

**States of the frame**, the app's own words:

| State | When | Shows |
|---|---|---|
| Loading | `view` has not answered after the wait-slow token (150 ms) | `TabState` loading; the last view stays under it while a refresh loads |
| Failed | The call failed, timed out or the reply was invalid | `LoadFailed`: "Source lookup could not answer", the reason in mute, Try again |
| Not reachable | The tool is not answering | `LoadFailed` with Start again (for a tool the app starts) or Try again |
| Needs something | The handshake said what is missing ([design §4.4](../extensions.md#44-runtimes-and-what-the-app-checks)) | A `Banner` with the tool's message and each `how` as a `Snippet` |
| Off | The extension or all extensions are off | `EmptyState` "Source lookup is switched off" with Switch on, for the owner |
| Busy | An action is waiting | The control pressed shows the busy state and is disabled; the rest stays usable; Escape does not cancel (the call runs out its time) |

## 3. Shared parts

### Text

| Kind | Type | Limits | Rule |
|---|---|---|---|
| `text` | string | 500 characters unless a field says more | Plain; control characters dropped; a line break only where a field says so |
| `id` | string | `^[a-z0-9][a-z0-9-]{0,39}$` | The tool's names of views, blocks, actions, items, fields |
| `ref` | integer | — | A file of the library, as the public shape names it; a ref the place may not show is left out |
| `icon` | string | an icon of the design system by name | An unknown name is left out (the control stays, without the icon) |
| `tone` | `info`, `success`, `warning`, `error` | — | The four tones of `Banner` and `Status`: `info` and `success` neutral and `ok`, `warning` the `warn` colour, `error` the `danger` colour |

### An action item

Used by `actions`, a `list`'s and a `table`'s rows, a `form`'s submit and a `card`'s foot.

| Field | Type | Default | Meaning |
|---|---|---|---|
| `id` | id | required | Sent as the action's `action` |
| `label` | text, 60 | required | The button's words, sentence case, a verb first |
| `variant` | `primary`, `secondary`, `danger`, `plain` | `secondary` | `Button`'s looks; one `primary` a view (a second is drawn `secondary`, logged) |
| `icon` | icon | none | Before the label; with `iconOnly`, the label becomes its tooltip and name |
| `iconOnly` | boolean | false | Only in a row's actions |
| `disabled` | boolean | false | Drawn and not pressable |
| `why` | text, 200 | none | Why it is disabled, shown as `Button`'s why |
| `confirm` | `{text, title?, confirmLabel?}` or text | none | A `Dialog` first: the title (or the label), the text, Cancel and the confirm label (or the label); a `danger` action keeps its colour there |
| `keys` | `"Enter"`, `"Delete"` | none | Only in a `list` and a `table`: the key on a chosen row that presses it |

### What an action sends

Every press sends `action` ([design §9](../extensions.md#9-actions)) with `place`, `view`, `action`, `refs`, `state` and `values`:

| Pressed | `values` |
|---|---|
| The view's `primary` button, in an `actions` block | Every field of every `form` in the view whose `submit` is absent, by `<form>.<field>` (none when there is no such form) |
| Another button of `actions` | No form's field; the ticks only |
| A form's submit | That form's fields by name |
| A row's action in `list` or `table` | `{"item": <row id>}` |
| A chip of `tags` | `{"tag": <name>}` |
| A swatch of `swatches` | `{"colour": "#rrggbb"}` |
| A hotspot | `{"spot": <hotspot index>}` and its `action` as the action |
| A chart's point | `{"series": <name>, "x", "y"}` |
| A `canvas` | What the component gives (`smidja.action(id, values)`) |

## 4. Text and headings

### `heading`

A title over the blocks that follow.

| Field | Type | Default | Meaning |
|---|---|---|---|
| `text` | text | required | |
| `level` | 1, 2 | 1 | 1: a group's title (`Heading` level 3 in a panel, level 2 in a tab); 2: under it (level 4) |
| `count` | text, 20 | none | `Heading`'s count at its end, formatted by the tool |

Drawn by `Heading`, its level set by the place so a part of the viewer never shouts. No actions; for a folding group, `section`.

```json
{ "type": "heading", "text": "Possible sources", "count": "2" }
```

### `text`

Words, a few lines or a few paragraphs.

| Field | Type | Default | Limits |
|---|---|---|---|
| `text` | string | required | 20,000 characters |
| `markdown` | boolean | false | |
| `muted` | boolean | false | In `mute`, for a note under something |

Drawn in the article's type (`type-body` in a panel, `type-reading` in a tab). Plain text keeps its line breaks. Markdown is a subset, parsed in Go and drawn as elements, never as HTML: paragraphs, **bold**, *italic*, `code`, lists (one level, bullets or numbers), links whose address is `https://` or `http://` (opened in the default browser, the address shown on hover), and nothing else (headings, images, tables, HTML are shown as their plain text).

```json
{ "type": "text", "markdown": true, "text": "Found on **pixiv**.\n- The best match is `91 %`.\n- [See the post](https://www.pixiv.net/artworks/9789035)" }
```

### `snippet`

Text to copy as it is: an address, an ID, a command, a hash.

| Field | Type | Default | Limits |
|---|---|---|---|
| `text` | string | required | 20,000; kept whole, line breaks kept |
| `label` | text | none | Over it |

Drawn by `Snippet`: mono on `raised`, scrolling in itself past its width, focusable, with Copy that says Copied. Copying goes through the app (the clipboard is the app's, not the tool's).

```json
{ "type": "snippet", "label": "Post address", "text": "https://www.pixiv.net/artworks/9789035" }
```

## 5. Facts and states

### `fields`

Labels and their values, one pair a row.

| Field | Type | Default | Limits |
|---|---|---|---|
| `items` | `[{label, value, copy?, mono?, link?}]` | required | 100 |
| `items[].copy` | boolean | false | Copy after the value |
| `items[].mono` | boolean | false | The value in mono (IDs, hashes) |
| `items[].link` | `https://` address | none | The value opens it in the default browser |

Drawn by `PropertyList`: a long value clamped to three lines with Show all.

```json
{ "type": "fields", "items": [{ "label": "Artist", "value": "example_artist" }, { "label": "Post", "value": "9789035", "mono": true, "copy": true, "link": "https://www.pixiv.net/artworks/9789035" }] }
```

### `facts`

A few numbers or short facts side by side, each in a raised box.

| Field | Type | Default | Limits |
|---|---|---|---|
| `items` | `[{label, value, note?, tone?}]` | required | 12 |
| `columns` | 1 to 4 | 3 | Fewer where a column would be narrower than `column-xs` |
| `items[].tone` | `success`, `warning`, `error` | none | The value's colour (`ok`, `warn`, `danger`) |

Drawn by `Facts`.

```json
{ "type": "facts", "items": [{ "label": "Looked up", "value": "1,204" }, { "label": "Found", "value": "887", "note": "74 %" }, { "label": "Failed", "value": "12", "tone": "warning" }] }
```

### `status`

One state in words: a dot or an icon in the tone's colour, a word, a detail.

| Field | Type | Default | Limits |
|---|---|---|---|
| `tone` | tone, or `idle` | `info` | |
| `text` | text, 60 | required | The state, one or two words |
| `detail` | text | none | In mute after it |
| `action` | action item | none | One small plain button after it |

Drawn by `Status`. For a message that needs reading, `notice`; for a state, `status`.

```json
{ "type": "status", "tone": "success", "text": "Signed in", "detail": "as example_artist" }
```

### `notice`

A message that belongs to the view and stays until it changes.

| Field | Type | Default | Limits |
|---|---|---|---|
| `tone` | tone | `info` | |
| `text` | text | required | |
| `action` | action item | none | One button at its end |

Drawn by `Banner` (an `error` one with `role=alert`, the others `status`). At most three a view; more are drawn as one with "and N more" and logged.

```json
{ "type": "notice", "tone": "warning", "text": "SauceNAO's daily limit is reached; the rest wait until tomorrow.", "action": { "id": "limits", "label": "See the limits", "variant": "plain" } }
```

### `progress`

How far something is.

| Field | Type | Default | Meaning |
|---|---|---|---|
| `value` | 0 to 1, or null | required | null: going, length unknown |
| `text` | text | none | Under the bar ("21 of 50 pictures") |
| `tone` | `info`, `warning` | `info` | `warning`: going slowly or held |
| `cancel` | action item | none | A plain button beside it |

Drawn by `Progress`. Use with the view's `refresh` (at least 5 s), or let the tool's background work be the app's Queue line ([design §6](../extensions.md#6-hook-points)).

```json
{ "type": "progress", "value": 0.42, "text": "21 of 50 pictures looked up", "cancel": { "id": "stop", "label": "Stop" } }
```

### `empty`

What the view shows when it has nothing.

| Field | Type | Default | Limits |
|---|---|---|---|
| `title` | text, 120 | required | |
| `text` | text | none | |
| `icon` | icon | `search` | |
| `action` | action item | none | One button under it |

Drawn by `EmptyState` (plain in a viewer part, raised elsewhere).

```json
{ "type": "empty", "title": "Not looked up yet", "text": "Without an API key the matches are made up.", "action": { "id": "find", "label": "Find source", "variant": "primary" } }
```

## 6. The library's things

### `files`

Files of the library, as tiles.

| Field | Type | Default | Limits |
|---|---|---|---|
| `refs` | ref[] | required | 200 |
| `size` | `small`, `medium` | `small` | `small`: `thumb-sm` tiles without names; `medium`: `thumb-md` with names |
| `select` | `none`, `many` | `none` | `many`: a tick on each tile; the ticked refs are sent with every action as `values.files` |
| `open` | boolean | true | A click opens the viewer, as everywhere; false only with `select: many` |

Drawn by `GridTile` in a wrapping grid, the app's thumbnails and its animation rules. Refs not in the library, outside the extension's folders or hidden from the owner's view are left out, with a line "3 files are not shown" in mute. A tile's menu is the app's own (Open, Show in folder, Copy path), never the tool's.

```json
{ "type": "files", "refs": [101, 102, 103], "size": "medium" }
```

### `tags`

Tag names, as chips.

| Field | Type | Default | Limits |
|---|---|---|---|
| `names` | text[] | required | 200, each 200 |
| `action` | id | none | Each chip a press sending `{"tag": name}` |
| `confidence` | number[] | none | Parallel to `names`, 0 to 1, shown as `Chip`'s confidence |

Drawn by `Chip`. A name the library has is drawn as its tag (its kind's word and icon, its colour); another as a plain chip. Without `action`, a library tag's chip does what it does everywhere (opens the files with it); a plain chip does nothing.

```json
{ "type": "tags", "names": ["cat", "sleeping", "watercolour"], "confidence": [0.94, 0.81, 0.62], "action": "add-tag" }
```

### `swatches`

Colours.

| Field | Type | Default | Limits |
|---|---|---|---|
| `colours` | `[{hex, share?, label?}]` | required | 24; `hex` `#rrggbb` |
| `size` | `sm`, `md` | `md` | |
| `strip` | boolean | false | The colours also as one bar, each as wide as its share (`PaletteStrip`) |
| `action` | id | none | Each swatch a press sending `{"colour": hex}` |

Drawn by `Swatch` (and `PaletteStrip` with `strip`), the one place a colour comes from data. Without `action`, a swatch does what it does in the viewer: search by this colour.

```json
{ "type": "swatches", "strip": true, "colours": [{ "hex": "#6b7f93", "share": 0.52 }, { "hex": "#8c7767", "share": 0.31 }, { "hex": "#e9e4dc", "share": 0.17 }] }
```

## 7. Lists and tables

### `list`

Rows of one thing each: a title, a line under it, a few actions.

| Field | Type | Default | Limits |
|---|---|---|---|
| `items` | `[{id, title, detail?, ref?, icon?, status?, actions?}]` | required | 100 |
| `items[].ref` | ref | none | Its thumbnail at the start (`thumb-xs`), a click on it opens the viewer |
| `items[].icon` | icon | none | At the start when there is no file |
| `items[].status` | `{tone, text}` | none | A `Status` at the end, before the actions |
| `items[].actions` | action item[] | none | 3; the first `primary` at most |
| `choose` | action id | none | A row's click (or Enter) sends it with `{"item"}` |

Drawn as a grid of `ListRow`s (role `grid`, named by the heading or the section's title over it): the row focused last is its one Tab stop (at first the first), Up and Down move between rows, Tab into a row's actions. More than 100 rows: a `table`.

```json
{ "type": "list", "id": "matches", "items": [{ "id": "m1", "title": "Sleeping cat study", "detail": "example_artist · 91 %", "actions": [{ "id": "use", "label": "Use this source", "variant": "primary" }, { "id": "compare", "label": "Compare" }] }] }
```

### `table`

Rows with columns, sortable, for many rows.

| Field | Type | Default | Limits |
|---|---|---|---|
| `columns` | `[{id, label, kind?, align?, sort?, width?}]` | required | 8 |
| `columns[].kind` | `text`, `number`, `date`, `ref`, `tags`, `status` | `text` | How a cell of it is drawn |
| `columns[].sort` | boolean | true | The header sorts by it; the app sorts, the tool is not called |
| `columns[].width` | `short`, `word`, `sm`, `md`, `fill` | `fill` | The design system's column widths |
| `rows` | `[{id, cells: {<column id>: value}, actions?}]` | required | 1,000 |
| `sortBy` | `{column, descending?}` | first column | The starting sort |
| `choose` | action id | none | A row's double click or Enter sends it with `{"item"}` |
| `select` | `none`, `many` | `none` | `many`: rows picked as the app's tables pick them (a click, Ctrl and a click, Shift and the keys), no tick boxes; the picked rows' ids sent as `values.items` |
| `menu` | action item[] | none | 6; a row's context menu (right click, menu key, Shift+F10), each sending `{"item"}` |

A cell's value by its column's kind: `text`, a text; `number`, a number (formatted by the app in the owner's language) or `{value, text}`; `date`, Unix milliseconds (formatted by the app); `ref`, a ref (its thumbnail and name; a click opens the viewer); `tags`, names (chips, as `tags`); `status`, `{tone, text}`.

Drawn by `Table` (`ListRow`s, sortable headers with `aria-sort`, the chosen row, the keys of the app's tables: Up, Down, Page Up, Page Down, Home, End), windowed past 200 rows. A row's `actions` are drawn at its end as plain icon buttons when `iconOnly`, else in the menu.

```json
{ "type": "table", "id": "found", "columns": [{ "id": "file", "label": "Picture", "kind": "ref", "width": "sm" }, { "id": "site", "label": "Site", "width": "word" }, { "id": "score", "label": "Similarity", "kind": "number", "align": "end", "width": "short" }], "rows": [{ "id": "r1", "cells": { "file": 101, "site": "pixiv", "score": { "value": 0.91, "text": "91 %" } } }], "sortBy": { "column": "score", "descending": true }, "menu": [{ "id": "use", "label": "Use this source" }] }
```

## 8. Input and actions

### `form`

Fields and one submit.

| Field | Type | Default | Limits |
|---|---|---|---|
| `id` | id | required | |
| `fields` | field[] | required | 30 |
| `submit` | action item | none | Without it, the form's values go with the view's `primary` button in an `actions` block, and with no other |
| `cancel` | action item | none | Beside the submit |

**A field:**

| Field | Type | Default | Meaning |
|---|---|---|---|
| `name` | id | required | Its key in `values` |
| `kind` | below | required | |
| `label` | text, 120 | required | Over it, or beside a `checkbox` and `switch` |
| `hint` | text | none | Under it, in mute |
| `value` | by kind | none | The starting value; a patch keeps what the owner typed unless the block's `id` changes |
| `required` | boolean | false | |
| `disabled` | boolean | false | |
| `placeholder` | text, 120 | none | `text`, `textarea`, `number` |

**Field kinds:**

| Kind | Value | More fields | Drawn by |
|---|---|---|---|
| `text` | string | `maxLength` (≤ 2,000), `pattern` (the whole text, checked in Go as RE2, so no lookaround or backreference; one Go cannot read is dropped and logged) | `Field` |
| `textarea` | string | `maxLength` (≤ 20,000), `rows` (2 to 12) | `Field`'s multi-line well |
| `number` | number | `min`, `max`, `step` | `Field`, numbers only |
| `select` | string | `options: [{value, label}]` (100) | `MenuButton` with `value`, which looks like a `Picker` |
| `segmented` | string | `options` (2 to 4) | `SegmentedControl` |
| `checkbox` | boolean | — | `Checkbox`; applies when the form is sent |
| `switch` | boolean | `sends` (boolean): the switch sends the form's submit at once | `Switch` |
| `slider` | number | `min`, `max`, `step`, `unit` (text, 10) | `Slider` with its value and unit |
| `tag` | string[] | `max` (≤ 50), `create` (boolean, default false) | The app's tag field: names the library has; new ones only with `create`, made only when the action's reply `tags` adds them |
| `folder` | string | — | `Picker` opening the app's folder chooser, limited to the extension's folders; the value is the path from its library folder's name down; the chooser is board 205's |
| `file` | ref | — | `Picker` opening the app's file chooser of the library (never the system's dialog); the value is a ref; the chooser is board 205's |

**Checks**: Go checks every value before the action is sent, also those the interface checked as they were typed (required, kinds, `min`, `max`, `step`, `maxLength`, `pattern`, an option's membership, a tag's and a folder's existence); a field that fails shows `Field`'s error ("Enter a number from 50 to 100") and nothing is sent. The tool may answer an action with `errors` ([§11](#11-changing-a-view)): `{"<form>.<field>": "<text>"}`, shown the same way.

**Keys**: Enter in a single-line field sends the submit; Ctrl+Enter in a `textarea`.

```json
{ "type": "form", "id": "lookup", "fields": [{ "name": "service", "kind": "segmented", "label": "Service", "value": "sauce", "options": [{ "value": "sauce", "label": "SauceNAO" }, { "value": "iqdb", "label": "IQDB" }] }, { "name": "min", "kind": "slider", "label": "Least similarity", "min": 50, "max": 100, "step": 5, "unit": "%", "value": 80 }, { "name": "tags", "kind": "tag", "label": "Tag what is found with", "value": ["to check"] }], "submit": { "id": "search", "label": "Look up", "variant": "primary" } }
```

### `actions`

A row of buttons.

| Field | Type | Default | Limits |
|---|---|---|---|
| `items` | action item[] | required | 6; past what fits, they wrap onto more lines |
| `align` | `start`, `end` | `start` | `end` in a dialog's foot |

Drawn by `Button`s in a wrapping row, `space-2` apart, the primary first when `start`, last when `end`.

```json
{ "type": "actions", "items": [{ "id": "find", "label": "Find source", "variant": "primary", "icon": "search" }, { "id": "forget", "label": "Forget what was found", "variant": "danger", "confirm": { "text": "Forget the matches of this picture?", "confirmLabel": "Forget" } }] }
```

## 9. Grouping

The only blocks that hold blocks; one level deep (a `section` or `card` inside another is drawn as its blocks, and logged).

### `section`

A group that folds.

| Field | Type | Default | Limits |
|---|---|---|---|
| `id` | id | required | Keeps its fold across patches and views |
| `title` | text, 120 | required | |
| `count` | text, 20 | none | |
| `open` | boolean | true | The starting fold; the owner's fold is kept by `id` for the place |
| `blocks` | block[] | required | Counted in the view's 200 |

Drawn by `Disclosure` at level 2 in every place, as boards 196 and 197 draw it; its blocks are drawn only while open.

```json
{ "type": "section", "id": "more", "title": "Other matches", "count": "4", "open": false, "blocks": [{ "type": "list", "items": [{ "id": "m3", "title": "twitter post", "detail": "38 %" }] }] }
```

### `card`

A raised box of one thing: a title, its blocks, its actions at the foot.

| Field | Type | Default | Limits |
|---|---|---|---|
| `title` | text, 120 | none | `Card`'s heading |
| `note` | text | none | Beside the title, in mute |
| `blocks` | block[] | required | |
| `actions` | action item[] | none | 3, at the foot |

Drawn by `Card`. Cards next to each other stay one under another in a viewer part and wrap into columns in a tab (`column-md` at least).

```json
{ "type": "card", "title": "pixiv", "note": "91 %", "blocks": [{ "type": "fields", "items": [{ "label": "Artist", "value": "example_artist" }] }], "actions": [{ "id": "use", "label": "Use this source", "variant": "primary" }] }
```

## 10. Pictures

### `image`

A picture the tool made, with places on it that do something.

| Field | Type | Default | Limits |
|---|---|---|---|
| `mime` | `image/png`, `image/jpeg`, `image/webp`, `image/svg+xml` | required | Checked by sniffing the bytes, never by `mime` alone |
| `data` | base64 | required | 4 MiB decoded |
| `width`, `height` | integer | required | 4,096 |
| `alt` | text | required | |
| `caption` | text | none | Under it (`Figure`'s caption) |
| `hotspots` | `[{shape, coords, label, action?, ref?}]` | none | 500 |
| `clickable` | action id | none | A click outside the hotspots sends it with `point: {x, y}` in image pixels |
| `zoom` | boolean | false | A click opens it whole over the window, as the site's screenshots do |

`shape` is `rect` (`[x1, y1, x2, y2]`) or `poly` (`[x, y, …]`, 3 to 32 points), in image pixels. Drawn scaled to the place's width, its shape kept; an SVG in an `<img>`, so it runs no script and loads nothing; served from `/ext/<id>/image/<token>`, from the view the app keeps, so the address is gone with the view. At rest a hotspot is a fine edge (the design system's `ImageMap`); under the pointer or with the focus it takes the accent edge and its label as a tooltip; Tab moves through them in their order, Enter, Space or a click presses: a hotspot with an `action` sends it (`{"spot"}` is its place in the list the tool sent), one with only a `ref` opens the viewer; a `ref` shows the tile's preview in the tooltip. With `zoom` a button at its top right opens it whole in a `Lightbox`, as a press on the picture does unless it is `clickable`.

### `chart`

Numbers drawn.

| Field | Type | Default | Limits |
|---|---|---|---|
| `kind` | `bar`, `line`, `scatter`, `heatmap` | required | |
| `title` | text | none | |
| `x`, `y` | `{label?, type?: number, time, category}` | `category` for `bar`, else `number` | |
| `series` | `[{name, points: [{x, y, ref?, action?}]}]` | required | 10 series, 5,000 points in all |
| `stacked` | boolean | false | `bar` only |

Drawn by the design system's `Chart` ([§14](#14-what-the-design-system-needs)) in its own colours, light and dark: axes in `line`, marks in the series' colours from one validated categorical palette, the values formatted by the app. A point with an `action` sends it, one with only a `ref` opens the viewer; Tab stops on one point, every point is reachable by the keys (Left and Right along a series, Up and Down between series) and read out as "<series>, <x>: <y>"; a table of the points is one press away (Show as table), drawn as a `table`. A `time` axis takes Unix milliseconds, written as dates; a line or a scatter whose every `x` is a number stands on a scale of numbers, any other chart on bands in the order the points come. A `heatmap` takes each series as a row and its points as the row's cells by `x`, shaded by `y`.

### `canvas`

The extension's own component, in a closed frame ([design §10.3](../extensions.md#103-canvas)).

| Field | Type | Default | Limits |
|---|---|---|---|
| `component` | id | one of | One of the manifest's `components` |
| `html` | string | one of | 1 MiB, inline, only for a tool added by address |
| `height` | integer | the component's | 40 to 2,000; the component may ask for another within the place's limit |
| `data` | any JSON | none | Handed to it on load |

Drawn in the design system's `CanvasFrame`: the place's width, a fine edge, the extension's name in its corner on hover. The app adds the design system's tokens as CSS variables; everything else is the component's. Keys stay in the frame while it has the focus; Escape gives the focus back to the place.

## 11. Changing a view

The reply to an action changes the view in one of three ways ([design §9](../extensions.md#9-actions)), and may also write, toast or open:

| Reply | What changes | What is kept |
|---|---|---|
| `view` | The whole view | The scroll when the new view's `id` is the old one's; sections' folds by `id` |
| `patch: [{id, block}]` | The blocks named, each replaced whole | Everything else: form values, folds, a table's sort and chosen row, the scroll |
| `errors: {"<form>.<field>": text}` | The fields' error lines | Everything, the typed values above all |
| nothing of these | — | Everything |

A patch naming an `id` the view does not have fails the reply ("The extension's answer did not fit its view"), and the view stays as it was; so does a block its check leaves out. The view's limits ([§13](#13-limits)) count over the patched view: blocks past its 200 are left out, a second `primary` is drawn `secondary`, and with three notices kept a fourth is not taken. A block given an `id` keeps its form values only while its `id` and its fields' `name`s stay the same.

## 12. Places and widths

| Place | Width | Heading levels | What changes |
|---|---|---|---|
| Viewer part | The panel, `panel-side` (360 px) | `heading` 1 → level 3, 2 → level 4 | `files` small only; `table` scrolls sideways past its width; `card`s one under another; `facts` 1 or 2 columns; `chart` at its narrowest drops ticks, keeps the labels |
| Tab | The tab's measure, up to `measure` (820 px) | 1 → level 2, 2 → level 3 | Everything at its full size |
| Dialog | `dialog-wide` (620 px) | 1 → level 3 | `actions` with `align: end` form the dialog's foot |
| Settings page | `measure-text` (680 px), under "Its settings" below Permissions and scope | 1 → level 2 | Only `heading`, `text`, `fields`, `form`, `actions`, `notice`, `status`, `snippet`, `section`; the others are drawn as a notice and logged |

## 13. Limits

| What | Limit | Past it |
|---|---|---|
| A view's JSON | 256 KiB (images and inline canvas `html` apart) | The view is refused: Failed |
| Blocks in a view, nested counted | 200 | The rest left out, logged |
| Nesting | One level (`section`, `card`) | Inner groups drawn as their blocks, logged |
| A text | 500 characters unless the field says more | Cut with "…", logged |
| Images | 4 MiB each, 16 MiB a view | Left out with their `alt` as a notice |
| A reply's time | `view` 5 s, `action` 15 s | Failed with Try again |

Every limit that leaves something out is named in the extension's log with the block's path (`blocks[3].items[2].label`); `smidja extension check` draws the views a tool answers as the app does, and fails one that leaves something out.

## 14. What the design system needs

The design system gained these, on its Components page, and the canvas draws each place (page Extensions, boards 189 to 201). Building added `Prose` (the `text` block), a `Progress` without a value, and `Field`'s `disabled`, `numeric`, `rows`, `maxLength` and `control`, `Slider`'s `disabled` and `fill`, `Picker`'s `disabled`, and `actionState` on `Banner`, `Status` and `EmptyState`.

| Component | New or changed | For |
|---|---|---|
| `BlockFrame`, `ExtensionIcon` | New: the head with the extension's icon, title and menu; the states of [§2](#2-the-view-and-the-frame) | Every place |
| `ImageMap` | New: the hover and focus of a hotspot, its tooltip, the zoom | `image` |
| `Chart` | New: bar, line, scatter, heatmap; a categorical palette for series, checked in both themes; Show as table | `chart` |
| `CanvasFrame` | New: the edge, the corner name, the focus inside | `canvas` |
| `PermissionList`, `TrustMark` | New: a permission with its line, ticked or not, and a warning look; past 12 rows a summary, groups folded, find; the trust of a package | Adding an extension |
| `from` on `Toast` and `Dialog` | New: "From <extension>" in a toast and a dialog's foot | The frame |
| `Field` | Changed: `pattern` and `maxLength` errors' look already exist; a `file` kind's `Picker` over the library chooser | `form` |
| `Table` | Changed: a cell of kind `tags` and `status` | `table` |

Every other block maps to a component the system has: `Heading`, `Snippet`, `PropertyList`, `Facts`, `Status`, `Banner`, `Progress`, `EmptyState`, `GridTile`, `Chip`, `Swatch`, `PaletteStrip`, `ListRow`, `Table`, `Field`, `MenuButton`, `SegmentedControl`, `Checkbox`, `Switch`, `Slider`, `Picker`, `Button`, `Disclosure`, `Card`, `Dialog`.

## 15. A new component

A component every extension may use is added by the app, never by an extension:

1. A need two extensions share, or one the sample cannot meet with a `canvas`.
2. The design system first: the component, its states, its preview; a board in the canvas.
3. The schema: a new block type, fields with limits; the protocol's minor version raised (a tool learns the app's version from `app.version` and the manifest's `protocol`).
4. The renderer, its checks in Go, its tests: the component's own, the block's validation, golden views.
5. This file, the page's catalogue and `smidja extension check`.

A tool that sends the new type to an older app gets it drawn as "This extension needs a newer smidja explorer"; a tool may check `app.version` and send something older instead.
