A palette as one bar: each colour as wide as the share of the image it covers. A band can be pressed to search by its colour.

- 24px in a panel or a heading, 8px under a tile. A 1px `line` edge and 1px `line` gaps between the bands, so neighbours alike and white stay apart.
- Each band's tooltip is its hex and share (`#b3402a · 34%`), given by the screen in `title`.
- With `onPick` every band is a button: a press searches by its colour, as a Swatch's does; focus is the inset ring. The band of the colour searched by is `selected`.
- No colours: a dashed `mute` bar, the same as the empty Swatch.
- A part of Palette: a screen shows a picture's palette through Palette (the strip and the codes, or the strip alone under a tile), not through a PaletteStrip of its own.

## Props

| Prop         | Type                     | Notes                                                                                                                                                           |
|--------------|--------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `colors`     | `{hex, share, title?}[]` | The palette, largest share first. `share` in any unit (the API's thousandths); each band is as wide as its share, 4px at least. Empty: a dashed bar, no colour. |
| `size`       | `'sm' \| 'md'`           | 8 or 24px tall. `sm` under a tile, `md` in a panel or a heading. Default `md`.                                                                                  |
| `selected`   | `string`                 | The hex of the band picked: a `panel` and `accent` edge inside it.                                                                                              |
| `onPick`     | `(hex: string) => void`  | Makes each band a button: search by that colour.                                                                                                                |
| `aria-label` | `string`                 | What the palette is: `Palette of dusk_patrol.png`.                                                                                                              |

Mount it as `AtelierPaper.PaletteStrip`.
