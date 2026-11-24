# UI components

The design system "Atelier Paper" ported to Preact ([ADR 0023](../../../docs/adr/0023-ui-foundation-and-design-system.md)). The source is `design/system/project/`: this copy was taken from version 1 of `tokens.json` and the bundle last changed on 2026-11-23. A component keeps the design system's name, props and class names, so its stylesheet applies unchanged.

## Files

| File             | Holds                                                                                                                     |
| ---------------- | ------------------------------------------------------------------------------------------------------------------------- |
| `tokens.json`    | The design system's tokens, copied                                                                                        |
| `tokens.css`     | The tokens as CSS variables for both themes. Generated: run `npm run tokens` in `frontend/` after replacing `tokens.json` |
| `components.css` | The design system's `bundle.css`, copied unchanged (prettier skips it)                                                    |
| `ui.css`         | The one stylesheet to import. It pulls in the two above and adds only what the design system has no stylesheet for        |
| `extra.css`      | The rules `Checkbox` and `Dialog` need because they use native elements where the design system does not                  |
| `keys.ts`        | Arrow-key movement of focus, shared by `Tabs` and `Menu`                                                                  |
| `<Name>.tsx`     | One component each                                                                                                        |
| `index.ts`       | Exports every component and its props type. Import from here                                                              |

The theme follows the system. `data-theme="paper"` or `data-theme="graphite"` on the root element forces one.

## Components

| Name                  | Purpose                                                                                       | Key props                                                                                                             |
| --------------------- | --------------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------- |
| `Badge`               | A count, a count needing attention, or a key hint                                             | `variant`                                                                                                             |
| `Banner`              | A message that belongs to one panel and stays until dealt with                                | `tone`, `title`, `action`, `primary`, `onAction`                                                                      |
| `Breadcrumbs`         | The path of the current folder, each part a button                                            | `items`, `badge`, `onNavigate(index)`                                                                                 |
| `Button`              | Starts an action. With `icon` and `iconOnly` it is the icon button                            | `variant`, `size`, `icon`, `iconOnly`, `disabled`, `aria-label`, `onClick`                                            |
| `Checkbox`            | A choice that applies when a button is pressed. A native checkbox                             | `checked`, `onChange(checked)`, `label`, `aria-label`, `disabled`                                                     |
| `Chip`                | A tag, or a filter built from one                                                             | `variant`, `count`, `confidence`, `muted`, `onRemove`                                                                 |
| `Dialog`              | A question that must be answered before going on. A native modal `dialog`: focus stays inside | `title`, `confirm`, `cancel`, `onConfirm`, `onCancel`, `onClose` (Escape)                                             |
| `EmptyState`          | What a panel shows when it has nothing to list                                                | `title`, `action`, `icon`, `plain`, `onAction`                                                                        |
| `Field`               | A text field: form field, search, address or note                                             | `label`, `value`, `onChange(text)`, `placeholder`, `error`, `search`, `rounded`, `multiline`                          |
| `FolderTile`          | A folder in the grid view                                                                     | `name`, `count`, `selected`, `onClick`                                                                                |
| `GridTile`            | One image or file in the grid                                                                 | `src`, `kind`, `name`, `state`, `height` or `ratio`, `badge`, `onDblClick`                                            |
| `Icon`                | The sixteen stroke icons                                                                      | `name`, `size`, `label`                                                                                               |
| `ListRow`             | One row of the details view, or its header                                                    | `cells`, `columns`, `header`, `selected`, `muted`                                                                     |
| `Menu<V>`             | A list of commands or choices. Arrow keys, Home and End move; Escape closes                   | `items` (`MenuEntry<V>`, `"-"` divides), `onSelect(value)`, `onClose`, `autoFocus`, `aria-label`                      |
| `Picker`              | A field that opens a list of choices                                                          | `value`, `label`, `fill`, `mono`, `onClick`                                                                           |
| `Progress`            | How far a job is                                                                              | `value`, `max`, `tone`, `label`, `aria-label`                                                                         |
| `SegmentedControl<V>` | A choice between two to four values                                                           | `options`, `value`, `onChange(value)`, `fill`, `aria-label`                                                           |
| `SelectionBar`        | The bar shown while items are selected; its buttons are children                              | `summary`, `detail`, `aria-label`                                                                                     |
| `SidebarRow`          | One place, folder, tag or saved search in a list                                              | `label`, `icon`, `count`, `current`, `level`, `note`, `muted`, `onClick`                                              |
| `Slider`              | A value set by feel. A native range input                                                     | `value`, `onChange(value)`, `min`, `max`, `step`, `label`, `aria-label`                                               |
| `Status`              | A coloured dot and a word                                                                     | `tone`                                                                                                                |
| `StatusPill`          | What the background work is doing, with one button                                            | `tone`, `icon`, `action`, `onAction`                                                                                  |
| `Switch`              | An on/off setting that takes effect at once                                                   | `checked`, `onChange(checked)`, `label`, `aria-label`, `disabled`                                                     |
| `Tabs<V>`             | The strip of open folders and tools. Arrow keys, Home and End move between tabs               | `items` (`TabItem<V>`), `value`, `onChange(value)`, `onClose(value)`, `closeLabel`, `onNew`, `newLabel`, `aria-label` |
| `Toast`               | What just happened, in one line, with at most one button                                      | `action`, `onAction`                                                                                                  |
| `VirtualGrid<T>`      | A grid that draws only the rows on screen. Layout only; not in the design system              | `items`, `itemKey`, `cellWidth`, `rowHeight`, `renderItem`, `onRange(start, end)`                                     |

Props the first port added, which the design system now has too: `title` (a tooltip) on `Button`, `SidebarRow`, `FolderTile` and `GridTile`; `onDblClick` on `GridTile`; `spellcheck` on `Field`; `removeLabel` on `Chip`; `aria-label` on `Breadcrumbs`. `muted` on `Button` and `rounded` on `Field` are in the bundle but not in its typings. `SegmentedControl` takes its options as an array only.

The ten components ported last differ from the design system in these ways, and the design system's typings now list every prop named here:

- They are controlled: `checked` or `value` comes in and `onChange` goes out. The design system's own state (`defaultChecked`, a missing `value`) is not ported.
- They write no text ([ADR 0030](../../../docs/adr/0030-interface-languages.md)). `Tabs` takes `closeLabel` and `newLabel`, `SelectionBar` takes `aria-label`, and `Dialog` has a cancel button only when `cancel` is given; the design system falls back to English for each.
- `Tabs` and `Menu` take objects with a `value`, so two tabs may share a label and a label can be translated. `Tabs` shows the close and the plus button only when `onClose` and `onNew` are given.
- `Switch`, `Checkbox`, `Slider` and `Progress` take `aria-label` for use without a visible label. `Menu` adds `onClose`, `autoFocus` and `aria-label`; `Dialog` adds `onClose`.
- `Checkbox` is a native `input` under the design system's box, and `Dialog` is a native `dialog` opened as a modal; the design system has a `button` and a `div`. The rules this needs are in `extra.css`.
- `ListRow` belongs inside an element with `role="table"`; its header cells are column headers.

## Rules

1. A component takes what it shows through props and children. It knows nothing of files, folders, the API or `state.ts`, and imports nothing from outside `ui/` except Preact.
2. Props are typed exactly, with a named exported interface; no `any` and no casts. A component over a list is generic over its item type. Props are destructured in the signature with their defaults, the return type is written (`JSX.Element`, or `JSX.Element | null`), and a one-line doc comment above the component says what it is.
3. Real `button`, `input` and `nav` elements, with `aria-pressed`, `aria-current` and labels where they apply. Keyboard focus is the design system's ring.
4. A component is a short function. When it grows, split it into named parts in the same file.
5. Colours, spacing, radii and type come only from the tokens. A look the design system does not have is added there first, then ported.

## Not ported yet

All 25 components are ported. What is left:

- The setting that forces a theme. The attribute it will set is in place.
- Keyboard use of `GridTile` (focus, selection, opening with Enter) arrives with the selection model.
- The design system has no toolbar, status bar or spinner. Those are layout in `views/` and `style.css` until it has them.
