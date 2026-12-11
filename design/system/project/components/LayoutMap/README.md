A picture's layout at a low resolution with its colour left out: where its edges are, darker for more.

- A square grid of cells, each a mix of `text` into `panel` by its value, 1px `line` between them, `radius-sm`; never a colour of the picture, since colour is what it leaves out.
- Shown in pairs, the file asked about and the one found, beside their thumbnails, so the owner sees why a sketch is found by its render (board 221).
- `marked` outlines in `warn` the few cells the two differ in most; a reason in words goes beside it, never the outline alone.
- Go sends the cells as numbers; the map draws nothing it is not given and works the same on any picture.

## Props

| Prop         | Type       | Notes                                                                                                                                                             |
|--------------|------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `cells`      | `number[]` | One value from 0 to 1 per cell, row by row: how much edge the cell holds, 1 the most. Go sends them (16 by 16 from the 32 by 32 greys the perceptual hash reads). |
| `side`       | `number`   | Cells across and down. Default the square root of the count.                                                                                                      |
| `size`       | `number`   | The map's side in px. Default 96.                                                                                                                                 |
| `marked`     | `number[]` | The cells, by index, two pictures differ in most: outlined in `warn`, at most a handful.                                                                          |
| `caption`    | `string`   | Under the map in `mute`: the file's name or what it is (`The sketch`).                                                                                            |
| `aria-label` | `string`   | What it shows, in words: `The layout of sketch_04.png`.                                                                                                           |

Mount it as `AtelierPaper.LayoutMap`.
