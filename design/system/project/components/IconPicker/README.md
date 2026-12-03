A choice of an icon, and of its colour, for a thing the owner names: a pin in the sidebar.

- Floats like a Menu: a `panel` with the menu's shadow, opened from a button or a menu item, closed by Escape or a click outside.
- Six icons to a row, 32px each. The chosen one is a `chip` fill with a 2px `accent` ring; the icons are drawn in the chosen colour.
- Arrow keys move between the icons, Up and Down by a row; Home and End go to the first and the last. Enter or Space chooses.
- The colours are tokens: `text` (ink), `thumb-cool` and `thumb-warm`, square swatches with the focus ring when chosen. They are something the owner chose, like a name, never a state, so never `ok`, `warn` or `danger`.
- A choice takes effect at once; there is no OK button.

## Props

| Prop         | Type                                                  | Notes                                                                              |
|--------------|-------------------------------------------------------|------------------------------------------------------------------------------------|
| `icons`      | `IconName[]`                                          | The icons to choose from, six to a row.                                            |
| `value`      | `IconName`                                            | The chosen icon.                                                                   |
| `onChange`   | `(name: IconName) => void`                            | Called with the icon pressed.                                                      |
| `iconLabel`  | `(name: IconName) => string`                          | The name of an icon, read out and shown as a tooltip. Default the icon's own name. |
| `tints`      | `{value: 'ink' \| 'cool' \| 'warm', label: string}[]` | The colours to choose from, in a row under the icons; none, no row.                |
| `tint`       | `'ink' \| 'cool' \| 'warm'`                           | The chosen colour; the icons are drawn in it. Default `ink`.                       |
| `onTint`     | `(tint: 'ink' \| 'cool' \| 'warm') => void`           | Called with the colour pressed.                                                    |
| `onClose`    | `() => void`                                          | Called on Escape.                                                                  |
| `autoFocus`  | `boolean`                                             | Move keyboard focus to the chosen icon when it appears.                            |
| `aria-label` | `string`                                              | What the icon is for, such as `Icon of the pin`.                                   |

Mount it as `AtelierPaper.IconPicker`.
