# UI components

The design system "Atelier Paper" ported to Preact ([ADR 0023](../../../docs/adr/0023-ui-foundation-and-design-system.md)). The source is `design/system/project/`: this copy was taken from version 1 of `tokens.json` and the bundle last changed on 2026-11-23. A component keeps the design system's name, props and class names, so its stylesheet applies unchanged.

## Files

| File | Holds |
|---|---|
| `tokens.json` | The design system's tokens, copied |
| `tokens.css` | The tokens as CSS variables for both themes. Generated: run `npm run tokens` in `frontend/` after replacing `tokens.json` |
| `components.css` | The design system's `bundle.css`, copied unchanged (prettier skips it) |
| `ui.css` | The one stylesheet to import. It pulls in the two above and adds only what the design system has no stylesheet for |
| `<Name>.tsx` | One component each |
| `index.ts` | Exports every component and its props type. Import from here |

The theme follows the system. `data-theme="paper"` or `data-theme="graphite"` on the root element forces one.

## Components

| Name | Purpose | Key props |
|---|---|---|
| `Badge` | A count, a count needing attention, or a key hint | `variant` |
| `Banner` | A message that belongs to one panel and stays until dealt with | `tone`, `title`, `action`, `primary`, `onAction` |
| `Breadcrumbs` | The path of the current folder, each part a button | `items`, `badge`, `onNavigate(index)` |
| `Button` | Starts an action. With `icon` and `iconOnly` it is the icon button | `variant`, `size`, `icon`, `iconOnly`, `disabled`, `aria-label`, `onClick` |
| `Chip` | A tag, or a filter built from one | `variant`, `count`, `confidence`, `muted`, `onRemove` |
| `EmptyState` | What a panel shows when it has nothing to list | `title`, `action`, `icon`, `plain`, `onAction` |
| `Field` | A text field: form field, search, address or note | `label`, `value`, `onChange(text)`, `placeholder`, `error`, `search`, `rounded`, `multiline` |
| `FolderTile` | A folder in the grid view | `name`, `count`, `selected`, `onClick` |
| `GridTile` | One image or file in the grid | `src`, `kind`, `name`, `state`, `height` or `ratio`, `badge`, `onDblClick` |
| `Icon` | The sixteen stroke icons | `name`, `size`, `label` |
| `Picker` | A field that opens a list of choices | `value`, `label`, `fill`, `mono`, `onClick` |
| `SegmentedControl<V>` | A choice between two to four values | `options`, `value`, `onChange(value)`, `fill`, `aria-label` |
| `SidebarRow` | One place, folder, tag or saved search in a list | `label`, `icon`, `count`, `current`, `level`, `note`, `muted`, `onClick` |
| `Status` | A coloured dot and a word | `tone` |
| `StatusPill` | What the background work is doing, with one button | `tone`, `icon`, `action`, `onAction` |
| `VirtualGrid<T>` | A grid that draws only the rows on screen. Layout only; not in the design system | `items`, `itemKey`, `cellWidth`, `rowHeight`, `renderItem`, `onRange(start, end)` |

Props this port adds to the design system's: `title` (a tooltip) on `Button`, `SidebarRow`, `FolderTile` and `GridTile`; `onDblClick` on `GridTile`; `spellcheck` on `Field`; `removeLabel` on `Chip`; `aria-label` on `Breadcrumbs`. `muted` on `Button` and `rounded` on `Field` are in the bundle but not in its typings. `SegmentedControl` takes its options as an array only.

## Rules

1. A component takes what it shows through props and children. It knows nothing of files, folders, the API or `state.ts`, and imports nothing from outside `ui/` except Preact.
2. Props are typed exactly, with a named exported type; no `any` and no casts. A component over a list is generic over its item type.
3. Real `button`, `input` and `nav` elements, with `aria-pressed`, `aria-current` and labels where they apply. Keyboard focus is the design system's ring.
4. A component is a short function. When it grows, split it into named parts in the same file.
5. Colours, spacing, radii and type come only from the tokens. A look the design system does not have is added there first, then ported.

## Not ported yet

- Components: `Switch`, `Checkbox`, `Slider`, `Tabs`, `Menu`, `ListRow`, `Progress`, `SelectionBar`, `Toast`, `Dialog`.
- Fonts: Geist and Geist Mono are not shipped, so the stacks fall through to the system fonts. Their `@font-face` rules go in `fonts.css` here, with the files in `fonts/`.
- The setting that forces a theme. The attribute it will set is in place.
- Keyboard use of `GridTile` (focus, selection, opening with Enter) arrives with the selection model.
- The design system has no toolbar, status bar or spinner. Those are layout in `views/` and `style.css` until it has them.
