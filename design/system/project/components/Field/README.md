A place to type or pick a value.

- `raised` fill, no border, `control` height. Search and the address bar use `radius-md`; form fields `radius-sm`.
- Focus is a 2px `accent` inset ring. An error is a 2px `danger` inset ring with the reason in `danger` text underneath.
- A hint, one or two sentences on what the field is for or what happens to what is typed, sits underneath in `mute`. An error takes its place.
- In a bar (the toolbar's search, the viewer's zoom) the error or the hint floats: `below="float"` lays it over what is under the field, on `panel` with a 1px `line` ring and `radius-sm`, so the bar keeps its height.
- The label sits above in `mute`; a placeholder is an example, never the label.
- A picker is the same well with the value on the left and a chevron on the right.

## Props

| Prop          | Type                      | Notes                                                                                                                                           |
|---------------|---------------------------|-------------------------------------------------------------------------------------------------------------------------------------------------|
| `label`       | `string`                  | Shown above in `mute`. Without one, pass `aria-label`.                                                                                          |
| `aria-label`  | `string`                  | Names the field when it has no label; default the placeholder.                                                                                  |
| `value`       | `string`                  | With `onChange` it is controlled; without, it is the starting text.                                                                             |
| `placeholder` | `string`                  | An example, never the label.                                                                                                                    |
| `error`       | `string`                  | The reason, shown under the field in `danger`.                                                                                                  |
| `hint`        | `string`                  | Shown under the field in `mute`; hidden while there is an error.                                                                                |
| `below`       | `'line' \| 'float'`       | Where the error or the hint goes: a line under the field (default), or `float`, lying over what is below so a bar keeps its height.             |
| `search`      | `boolean`                 | Search look: magnifier icon and `radius-md`.                                                                                                    |
| `rounded`     | `boolean`                 | `radius-md` without the magnifier, for the address bar.                                                                                         |
| `keyHint`     | `string`                  | Key hint at the right edge, such as `Ctrl K`.                                                                                                   |
| `size`        | `'md' \| 'lg'`            | 32 or 40px tall. `lg` is for the one main search of a screen.                                                                                   |
| `multiline`   | `boolean`                 | A note field, several lines tall.                                                                                                               |
| `ground`      | `'panel'`                 | Use on a `raised` surface, so the well stays visible.                                                                                           |
| `icon`        | `IconName`                | Icon at the left edge.                                                                                                                          |
| `spellcheck`  | `boolean`                 | Off for paths and other text that is not prose.                                                                                                 |
| `secret`      | `boolean`                 | A key or another secret: its characters hidden as typed.                                                                                        |
| `children`    | `ReactNode`               | Chips shown inside the well before the text, for active filters.                                                                                |
| `readOnly`    | `boolean`                 | Shown but not yet to be typed in: the text it holds is still being read (the viewer's note until the stored note has come). No look of its own. |
| `onChange`    | `(value: string) => void` |                                                                                                                                                 |

Mount it as `AtelierPaper.Field`.
