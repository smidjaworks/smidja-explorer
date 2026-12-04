One folder, tag or saved search in the sidebar.

- `row` height, `radius-sm`, 10px side padding: icon, name, then the count in `count` type and `mute`.
- Hover is `raised`. The current row is `chip` with a 3px `accent` bar on its left edge and 600 weight.
- Nested rows indent by 20px and drop the icon. Section labels use `label` type.
- A row that turns a filter on and off, such as a tag in "Tags in this view" or a medium, is a toggle (`pressed`): it says `aria-pressed`, not `aria-current`, and is drawn as the current row while on. A place (a folder, a pin, a collection) stays `current`.

## Props

| Prop            | Type                          | Notes                                                                                                                                            |
|-----------------|-------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------|
| `label`         | `string`                      |                                                                                                                                                  |
| `icon`          | `IconName`                    | Left of the label; dropped on nested rows.                                                                                                       |
| `count`         | `string`                      | Shown right in `count` type, as text the screen formatted (`2,104`).                                                                             |
| `current`       | `boolean`                     | The place the user is in: `aria-current="page"`.                                                                                                 |
| `pressed`       | `boolean`                     | Makes the row a toggle, such as a tag or a medium that filters the view: `aria-pressed`, drawn as `current` while `true`. Leave out for a place. |
| `level`         | `number`                      | Depth in the folder tree: 0, 1, 2. Each level indents 16px.                                                                                      |
| `alert`         | `boolean`                     | Show the count as something that needs attention.                                                                                                |
| `note`          | `string`                      | Short word at the right, such as `offline`; when the row is too narrow, it and the label are both cut short.                                     |
| `muted`         | `boolean`                     | For a place that cannot be opened now.                                                                                                           |
| `title`         | `string`                      | Tooltip, such as the full path.                                                                                                                  |
| `tint`          | `'cool' \| 'warm'`            | Colour of the icon, for a pin the owner coloured: `thumb-cool` or `thumb-warm`. Default the text colour; a muted row stays `mute`.               |
| `onClick`       | `() => void`                  |                                                                                                                                                  |
| `onContextMenu` | `(event: MouseEvent) => void` | A right click, such as for the menu of a tag.                                                                                                    |

Mount it as `AtelierPaper.SidebarRow`.
