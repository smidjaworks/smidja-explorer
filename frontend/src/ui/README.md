# UI components

The design system "Atelier Paper" ported to Preact ([ADR 0023](../../../docs/adr/0023-ui-foundation-and-design-system.md)). The source is `design/system/project/` (version 1 of `tokens.json`; the 39 components and 48 icons of design rounds A, B and 4c). A component keeps the design system's name, props and class names, so its stylesheet applies unchanged.

## Files

| File | Holds |
|---|---|
| `tokens.json` | The design system's tokens, copied |
| `tokens.css` | The tokens as CSS variables for both themes. Generated: run `npm run tokens` in `frontend/` after replacing `tokens.json` |
| `components.css` | The design system's `bundle.css`, copied unchanged (prettier skips it) |
| `ui.css` | The one stylesheet to import. It pulls in the two above and adds only what the design system has no stylesheet for |
| `extra.css` | The rules `Checkbox` (checked and mixed) and `Dialog` (a wide one kept inside the window) need because they use native elements where the design system does not, the ground of a `GridTile` whose picture is still loading, the layer `Floating` puts over the window (a floating `Menu` without submenus scrolling when longer than the window), and a `MenuButton` with `fill` |
| `keys.ts` | Arrow-key movement of focus, shared by `Tabs` and `Menu` |
| `windowKey.ts` | `useWindowKey`: a handler for the keys of the whole window while a component is mounted |
| `focus.ts` | `useTakeFocus`: focus moved into an element when it appears and given back when it goes, unless taken since |
| `place.ts` | `placeInside`: where something that floats goes so that all of it is on screen; `Point` and `Size`. An internal helper, not a design-system component |
| `fold.ts` | `useFold`: the fold of `Heading` and `Disclosure`, the parent's with `open`, else its own from `defaultOpen` |
| `<Name>.tsx` | One component each |
| `fonts/` | Geist and Geist Mono, shipped with the app and never loaded from the network, with `OFL.txt` |
| `index.ts` | Exports every component and its props type. Import from here |

The theme follows the system; `data-theme="paper"` or `data-theme="graphite"` on the root element forces one (a setting).

## Components

| Name | Purpose | Key props |
|---|---|---|
| `Badge` | A number beside a name, a number that needs attention, or a key hint. Never a state: that is a `Status` | `variant` (`count`, `alert`, `key`) |
| `Banner` | A message that belongs to one panel and stays until dealt with | `tone`, `title`, `action`, `primary`, `onAction` |
| `Breadcrumbs` | The path of the current folder, each part a button | `items`, `badge`, `onNavigate(index)` |
| `Button` | Starts an action. With `icon` and `iconOnly` it is the icon button; with `pressed` a toggle that says `aria-pressed` (the favourites heart: `heart`, then `heart-filled`) | `variant`, `size`, `icon`, `iconOnly`, `pressed`, `disabled`, `aria-label`, `onClick` |
| `Checkbox` | A choice that applies when a button is pressed. A native checkbox; `"mixed"` (some of what it stands for ticked, such as "All 38") is drawn with a dash and says `aria-checked="mixed"`; a click or Space on it asks for `true` | `checked` (`true`, `false`, `"mixed"`), `onChange(checked)`, `label`, `aria-label`, `disabled` |
| `Chip` | A tag, or a filter built from one; with `onClick` its name is a press (Enter, Space; Backspace does what the cross does; Shift+F10 or the menu key opens its menu). Its kind in words before the name where kinds are mixed, a warning mark (`alert` in `warn`) named by what it means, a menu button (a chevron) | `variant`, `count`, `confidence` (formatted), `muted`, `onClick`, `pressLabel`, `onRemove`, `onContextMenu`, `kind`, `warning`, `warningLabel`, `title`, `onMenu`, `menuLabel`, `menuOpen` |
| `Dialog` | A question that must be answered before going on. A native modal `dialog`: focus stays inside. With `width` a wide dialog holds a reference rather than a question, such as the keyboard help: its body in text, `Close` its one button, never wider or taller than the window | `title`, `confirm`, `cancel`, `onConfirm`, `onCancel`, `onClose` (Escape; default `onCancel`), `width` |
| `Disclosure` | A section that folds: a folding `Heading` (level 2 in a panel, 3 in a sidebar) and its body, drawn only while open; the section is named by its title. The one way to fold a section with its body. At level 3 a section of a sidebar (board 65): 16px above the heading, 2px below, rows 1px apart and indented 12px, a level 3 `Heading` in the body 8px below what is above it. Keeps its own state, closed at first, unless given `open` | `title`, `level`, `meta`, `count`, `open`, `defaultOpen`, `onToggle(open)`, `summary` (while closed), `action`, `onAction`, `end`, `toggleLabel` |
| `DownloadRow` | One download in a list: name and sizes, the state as a `Status`, a `Progress` while it downloads, is paused (`warn`) or is checked, Pause or Resume, one more button, a line under it (`danger` when failed). Writes no text of its own | `name`, `detail`, `state` (`DownloadState`), `status`, `value`, `max`, `progress`, `pauseLabel`, `onPause`, `resumeLabel`, `onResume`, `action`, `primary`, `onAction`, `children` |
| `EmptyState` | What a panel shows when it has nothing to list | `title`, `action`, `icon`, `plain`, `onAction` |
| `Field` | A text field: form field, search, address or note, with a hint or an error under it | `label`, `value`, `onChange(text)`, `placeholder`, `hint`, `error`, `search`, `rounded`, `multiline` |
| `FolderTile` | A folder in the grid view; a button of its own only with `onClick` | `name`, `count`, `selected`, `onClick` |
| `GridTile` | One image or file in the grid; `corner` holds one control bottom right (the favourites heart), shown on hover or focus or with `cornerShown`, its presses, clicks and Enter or Space kept from the grid; `medium` a `MediumBadge` top right, not on a flat tile; `state` `gone` for a file no longer there or out of reach, grey under a veil, `reason` saying where it went at the top left | `src`, `kind`, `name`, `label` (text or a `Marked`), `state`, `reason`, `height` or `ratio`, `badge`, `corner`, `cornerShown`, `medium`, `mediumState`, `mediumStateLabel`, `mediumTitle`, `onDblClick` |
| `Heading` | One heading, four levels, the tags `h1` to `h4`. 1: the title of a tab's page (a section of Settings). 2: what a panel shows, with a line under it. 3: the label over a group of a sidebar or a panel. 4: the header over a group of items in a grid or a list, a count badge and a line under it, sticky, or a button as a whole with `onClick` (the click event is handed on). Any level folds given `open`, `defaultOpen` or `onToggle`: the chevron and the title are one button with `aria-expanded`; the screen draws the group only while open | `level`, `title`, `meta`, `count`, `note`, `open`, `defaultOpen`, `onToggle(open)`, `toggleLabel` (tooltip), `summary`, `action`, `onAction`, `end`, `sticky`, `onClick(event)`, `tooltip`, `children` |
| `Icon` | The 48 icons: the interface's own, the 24 a pin can take, the viewer's tools, `alert` (the warning mark beside words), `file` (a page, for a `SourceChip`) and `heart-filled`, the one filled icon (a pressed favourites toggle) | `name`, `size`, `label` |
| `IconPicker` | A choice of an icon and its colour, for a pin. Arrow keys move among the icons (Up and Down by a row of six), Home and End; Escape closes; its keys stay in it | `icons`, `value`, `onChange(name)`, `iconLabel(name)`, `tints` (`TintOption`), `tint`, `onTint(tint)`, `onClose`, `autoFocus`, `aria-label` |
| `JobCard` | One kind of background work on the Queue: its name and a few words beside it, its state as a `Status` (`working` ok, `waiting` and `idle` idle, `held` warn, `paused` warn with the pause icon, `failed` danger with the alert icon) and since when, a count, a `Progress` while it has a total and is not idle or failed (`warn` unless working), what it does now, at most three small buttons of its own. Paused and failed carry a bar at the left. A `section` named by `name`; writes no text of its own | `name`, `detail`, `state` (`JobState`), `status`, `reason`, `count`, `value`, `max`, `now`, `actions` (`JobAction`: `label`, `onClick`, `variant`, `icon`), `children` |
| `LicenceBlock` | The terms of a download, before it starts and in About › Licences: the licence's ID in a chip, a plain line, the source in mono, a `warn` note, the date accepted in `ok`, plain buttons for the text and the model card; the text in a focusable scrolling `pre` while `open`. A `section` named by `name` | `name`, `licence`, `summary`, `source`, `note`, `accepted`, `readLabel`, `onRead`, `cardLabel`, `onCard`, `open`, `children` |
| `ListRow` | One row of the details view, or its header | `cells` (a cell's `text` may be a `Marked`; a cell's `tone` colours its words), `columns`, `header`, `selected`, `muted`, `tone` (a warn or danger bar on a row that must stand out) |
| `Marked` | A line of text with the words a search matched marked, for a tile's caption or a list cell. Takes text and ranges, never markup; `markParts` and `markRanges` are the same work as data | `text`, `marks` (`MarkRange`: `start`, `end`, offsets into the string; overlapping or touching ranges joined, out of range cut, empty dropped) |
| `MediumBadge` | What a file is in one word (Photo, Art, AI-generated, Screenshot): filled when a person confirmed it, dashed with its confidence when a model only suggested it | `children`, `state` (`confirmed`, `suggested`), `confidence`, `stateLabel`, `title` |
| `Menu<V>` | A list of commands or choices. Arrow keys, Home and End move; Escape closes. The keys pressed in it stay in it (Escape goes on only without `onClose`). An entry with `items` (`MenuSubmenu<V>`) ends in a chevron (`aria-haspopup`, `aria-expanded`) and opens its submenu beside it on hover, or with the focus in it on Right, Enter, Space or a click; Left or Escape closes it and gives the focus back; it opens to the left when the window has no room on the right. The design system's `open` (drawn open, for a board) is not ported | `items` (`MenuEntry<V>`, `"-"` divides), `onSelect(value)`, `onClose`, `autoFocus` (and back after), `aria-label` |
| `MenuButton<V>` | A button that opens a `Menu` under itself: the one way a screen opens a menu from a button. With `value` it looks like a `Picker`; without, a `Button` with a small chevron, or an icon button. A press opens it (`aria-haspopup`, `aria-expanded`), Down opens it from the keyboard; a choice, Escape or a press outside closes it and gives the focus back. Keeps its own state, or the parent's with `open` | `label`, `value`, `items`, `onSelect(value)`, `open`, `defaultOpen`, `onOpenChange(open)`, `variant`, `size`, `icon`, `iconOnly`, `fill`, `mono`, `align`, `disabled`, `aria-label`, `menuLabel`, `title` |
| `Picker` | The look of a button that shows the current choice, for one that opens something else, such as a folder dialog. A Picker that opens a Menu is a `MenuButton` with a `value` | `value`, `label`, `fill`, `mono`, `expanded`, `onClick` |
| `Floating` | What floats over the window at a point (a right click's `Menu`, a `Popover`, a `MenuButton`'s menu): moved to be on screen whole, again whenever it grows or shrinks, closed by a press or a right click outside it, the keys pressed in it kept from the window. An internal helper for layout, not a design-system component | `at` (`Point`), `align`, `onClose`, `children` |
| `Popover` | What floats and is not a menu: a list to tick, a short form, a few facts. A title with a close button, what it holds, buttons at the bottom right; at a point with `at`, else in place. Escape, a press outside or the close button closes it; its keys stay in it | `title`, `children`, `footer`, `width`, `at`, `onClose`, `closeLabel`, `autoFocus`, `aria-label` |
| `Progress` | How far a job is | `value`, `max`, `tone`, `label`, `aria-label` |
| `PropertyList` | Labels and their values, one pair to a row (a `dl`); a value can be mono and clamped to a few lines, with a button that shows the rest when it is cut short | `items` (`PropertyItem`: `label`, `value`, `mono`, `clamp`), `moreLabel` |
| `RelationList` | What a tag goes with on the files: a label, a row per related tag (a button that opens the files with both) with an optional word and the files they share, a plain "and N more", or one line when empty. Writes no text of its own | `title`, `items` (`RelationItem`: `name`, `count`, `detail`), `onOpen(index)`, `moreLabel`, `onMore`, `empty` |
| `SegmentedControl<V>` | A choice between two to four values | `options`, `value`, `onChange(value)`, `fill`, `aria-label` |
| `SelectionBar` | The bar shown while items are selected; its buttons are children | `summary`, `detail`, `aria-label` |
| `SidebarRow` | One place, folder, tag, pin or saved search in a list | `label`, `icon`, `tint` (`cool`, `warm`), `count`, `current`, `level`, `note`, `muted`, `onClick` (with the event, for Ctrl), `onContextMenu` |
| `Slider` | A value set by feel. A native range input | `value`, `onChange(value)`, `min`, `max`, `step`, `valueText`, `title`, `label`, `aria-label` |
| `SourceChip` | Where a suggestion came from, beside it: the source's icon, the source in words, what more it says, its own score. Never filled or dashed, so it never reads as a tag; a button with `onClick` | `source` (`filename`, `metadata`, `sidecar`, `origin`, `tagger`, `description`, `examples`, `hand`, `other`), `label`, `detail`, `score`, `title`, `onClick` |
| `Status` | The one way to show a state: a coloured dot, or an icon in the tone's colour, and a word; a `detail` in mute and one small plain button may follow. With `shape="pill"`, the window's one summary of the background work, its words a button with `onOpen` | `tone`, `icon`, `detail`, `action`, `onAction`, `shape`, `ground`, `onOpen`, `children` |
| `Switch` | An on/off setting that takes effect at once | `checked`, `onChange(checked)`, `label`, `aria-label`, `disabled` |
| `Tabs<V>` | The strip of open folders and tools. Arrow keys, Home and End move between tabs; every tab has its close button, shown on the active tab, on hover and on focus with its room kept, Tab reaching it after the tab's name; a middle click closes any tab | `items` (`TabItem<V>`), `value`, `onChange(value)`, `onClose(value)`, `closeLabel`, `onNew`, `newLabel`, `aria-label` |
| `Toast` | What just happened, in one line, with at most two actions (Undo first) and a close button; `tone="danger"` for a failure, read out at once. It calls `onTimeout` after `TOAST_MS` (6 s), or `TOAST_ACTION_MS` (10 s) with an action, counting again once the pointer leaves it; a `danger` toast stays until closed. Always inside the one `ToastHost`; give each new toast a new `key` so its time starts again | `children`, `actions` (`ToastAction`: `label`, `onClick`), `action`, `onAction`, `tone`, `onClose`, `onTimeout`, `closable`, `closeLabel` |
| `ToastHost` | The one place toasts appear, bottom centre of the window: the last three, newest at the bottom, in a polite live region; in place with `inline` | `children`, `inline` |
| `VirtualGrid<T>` | A grid that draws only the rows on screen, in sections under optional headings, a heading sticky when its section asks. Layout only; not in the design system | `sections` (`items`, `cellWidth`, `fixed` (cells of that width, centred, rather than sharing the width), `rowHeight`, `heading`, `headingHeight`, `sticky`), `itemKey`, `renderItem`, `onRange(drawn)`, `cursor`, `onMove` |

Where the port differs from the design system (whose typings list every prop named here):

- Components are controlled: `checked` or `value` in, `onChange` out. The design system's own state (`defaultChecked`, a missing `value`) is not ported.
- They write no text ([ADR 0030](../../../docs/adr/0030-interface-languages.md)): `Tabs` takes `closeLabel` and `newLabel`, `SelectionBar` `aria-label`, `PropertyList` `moreLabel` (no button without it), `IconPicker` `iconLabel` for the name of each icon, and `Dialog` has a cancel button only when `cancel` is given, where the design system falls back to English.
- `Heading`, `Disclosure` and `MenuButton` keep their own state from `defaultOpen` when not given `open`, as in the design system. A `Heading`'s level 4 `onClick` hands the click event on, so Ctrl and a click can add to a selection.
- `MenuButton` and `Popover` float their menu or panel over the window through `Floating`, where the design system draws them in place under the button; `Floating` and `place.ts` are internal helpers, not design-system components.
- `Popover`'s `closable` is for boards only and not ported: in the app `onClose` is required, so the close button is there whenever `closeLabel` names it. `Toast` and `Popover` draw their close button only with `closeLabel`, where the design system falls back to English.
- `Tabs` and `Menu` take objects with a `value`, so labels may repeat and be translated. `Tabs` shows close and plus only with `onClose` and `onNew`.
- `Switch`, `Checkbox`, `Slider` and `Progress` take `aria-label` for use without a visible label; `Menu` adds `onClose`, `autoFocus` and `aria-label`; `Dialog` adds `onClose`.
- `Menu` stops the keys pressed on its items, so the keys of the window (Delete, letters, Ctrl+A) do not act on what lies under an open menu.
- `Checkbox` is a native `input` under the design system's box and `Dialog` a native modal `dialog`, where the design system has a `button` and a `div`; their rules are in `extra.css`.
- `ListRow` belongs inside an element with `role="table"`; its header cells are column headers.
- `SegmentedControl` takes its options as an array only. Every other prop named here is in the design system's typings and component pages.

## Rules

1. A component takes what it shows through props and children. It knows nothing of files, folders, the API or `state.ts`, and imports nothing from outside `ui/` except Preact.
2. Typed as [AGENTS.md](../../../AGENTS.md#ui-code) says; a component is a short function, split into named parts in the same file when it grows.
3. Real `button`, `input` and `nav` elements, with `aria-pressed`, `aria-current` and labels where they apply. Keyboard focus is the design system's ring.
4. Colours, spacing, radii and type come only from the tokens. A look the design system lacks is added there first, then ported.

## Gaps

- `GridTile` draws focus and selection from its `state` prop; the keys are handled in `keymap.ts`.
- The design system has no toolbar, status bar or spinner; those are layout in `views/` and `style.css` until it has them.
