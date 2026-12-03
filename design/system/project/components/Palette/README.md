A picture's palette: the one way the app shows one. The strip at a glance, and where the palette is the subject, each colour's code and share under it.

- Built from PaletteStrip and Swatch; a view shows a picture's palette only through Palette. A single colour (a chip, the picker, a menu item) stays a Swatch.
- `md` where the palette is the subject: the viewer's Colours and the head of Like this palette's tab. The 24px strip, then the codes in one wrapping line, each a `sm` Swatch with its hex and share, in the strip's order.
- `sm` where it explains a result: under a tile, while a colour is searched or palettes are compared. The 8px strip alone, the colour searched by marked (`selected`).
- With `onPick`, a press on a band or on a code searches by its colour (Enter on the focused one); with `onMenu`, a code's right click opens the colour's menu. Ctrl+C on a focused code copies it, which the screen handles.
- No colours: the dashed strip and, at `md`, the `empty` sentence in `mute` under it.
- It carries no action of its own: Like this palette sits with Find similar (the viewer's bar, every picture's menu, Shift+C), never on a Palette or its heading.

## Props

| Prop         | Type                                       | Notes                                                                                                                                                                                                                                         |
|--------------|--------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `colors`     | `{hex, share, shareText?, title?}[]`       | The palette, largest share first, at most five. `share` sizes the band (any unit, the API's thousandths); `shareText` is the share as the screen formatted it (`34%`), shown beside the code; `title` is the band's and the swatch's tooltip. |
| `size`       | `'sm' \| 'md'`                             | `md` (default): the 24px strip and the codes under it, where the palette is the subject: the viewer's Colours, the head of Like this palette's tab. `sm`: the 8px strip alone, where it explains a result: under a tile.                      |
| `selected`   | `string`                                   | The hex of the colour searched by: its band marked, as PaletteStrip's `selected`.                                                                                                                                                             |
| `onPick`     | `(hex: string) => void`                    | Makes each band and each code a button: search by that colour.                                                                                                                                                                                |
| `onMenu`     | `(hex: string, event: MouseEvent) => void` | A right click, the menu key or Shift+F10 on a code: the colour's menu (search by it, copy its code).                                                                                                                                          |
| `empty`      | `string`                                   | No colours: the sentence under the dashed strip, such as why there are none. `md` only.                                                                                                                                                       |
| `aria-label` | `string`                                   | What the palette is: `Palette of dusk_patrol.png`.                                                                                                                                                                                            |

Mount it as `AtelierPaper.Palette`.
