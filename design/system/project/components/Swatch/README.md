One colour: a square of it, and when given its hex code and how much of the image it covers. The one way the app shows a colour.

- A square with a fine edge in the text colour at 22%, so white and near-white still show on a panel. 12, 20, 28 or 40px; the corners follow the size.
- The colour is the file's own, never a token: the one place a view sets a colour from data.
- With `label` and `share`, both in mono after the square: the hex code in `text`, the share in `mute`. The screen formats the share (format module).
- Pressable with `onClick`: hover is a `raised` fill around it, focus the `ring`. In the viewer a press searches by the colour; in the picker it picks it.
- Picked (`selected`): a check on the colour in `panel` or `text`, whichever has more contrast with it; never a ring, which is focus.
- No colour (`color` left out): a dashed `mute` square, for a palette with no colour.
- In a Chip through `swatch` (size `xs`), in a Menu item through `swatch` (size `sm`, the label as its code); a whole palette as one bar is PaletteStrip.

## Props

| Prop         | Type                           | Notes                                                                                                                                |
|--------------|--------------------------------|--------------------------------------------------------------------------------------------------------------------------------------|
| `color`      | `string`                       | The colour as `#rrggbb`. Leave out for no colour: a dashed empty square.                                                             |
| `size`       | `'xs' \| 'sm' \| 'md' \| 'lg'` | 12, 20, 28 or 40px. `xs` sits in a Chip, `sm` in a row of text, `md` in the viewer's panel, `lg` in the picker's grid. Default `md`. |
| `label`      | `string`                       | Beside it in mono: the hex code, as `#b3402a`.                                                                                       |
| `share`      | `string`                       | After the label in `mute`: how much of the image it covers, formatted by the screen: `34%`.                                          |
| `selected`   | `boolean`                      | Picked: a check on the colour, in `panel` or `text`, whichever reads on it. Makes a pressable swatch a toggle (`aria-pressed`).      |
| `onClick`    | `() => void`                   | Makes it a button: search by the colour, or pick it.                                                                                 |
| `title`      | `string`                       | Tooltip: what a press does, `Search by #b3402a`.                                                                                     |
| `aria-label` | `string`                       | Names it when it has no label.                                                                                                       |

Mount it as `AtelierPaper.Swatch`.
