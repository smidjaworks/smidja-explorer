A chart from an extension's numbers, in the system's colours: bar, line, scatter or heatmap, with Show as table.

- Marks from the chart palette, `chart-1` (the `accent`) to `chart-6`, checked for contrast in both themes; the first series leads, others quieter. A heatmap shades one colour by value.
- Fine dashed gridlines in `line`, the axis in `mute`, ticks in mono 11; ticks drop as the place narrows (one every 56 px at most).
- A legend in the head when there is more than one series; values are drawn only on the point with the focus or under the pointer.
- Every mark is focusable in order and names its value; Show as table gives the same numbers as a Table, for reading and copying.
- A point naming a file opens it; one with an action sends it. No animation.

## Props

| Prop         | Type                                                                           | Notes                                                                                       |
|--------------|--------------------------------------------------------------------------------|---------------------------------------------------------------------------------------------|
| `kind`       | `'bar' \| 'line' \| 'scatter' \| 'heatmap'`                                    | Default `bar`.                                                                              |
| `series`     | `{name: string, points: {x: string \| number, y: number, label?: string}[]}[]` | At most 10 series. The first in `chart-1` (`accent`), the others in `chart-2` to `chart-6`. |
| `cells`      | `{x: string, y: string, v: number}[]`                                          | A heatmap's cells, shaded by `v` in `chart-1`.                                              |
| `title`      | `string`                                                                       | Above, in `label` weight.                                                                   |
| `xLabel`     | `string`                                                                       | Names the x axis in the table.                                                              |
| `yLabel`     | `string`                                                                       | Names the y axis, under the chart and in the table.                                         |
| `height`     | `number`                                                                       | Default 240.                                                                                |
| `width`      | `number`                                                                       | The width before it is measured; it then fills its place.                                   |
| `focus`      | `{series: number, point: number}`                                              | For a board: the point with the focus, its value drawn beside it.                           |
| `asTable`    | `boolean`                                                                      | Shows the numbers as a Table; the head's button turns it.                                   |
| `onTable`    | `(table: boolean) => void`                                                     |                                                                                             |
| `tableLabel` | `string`                                                                       | Default `Show as table`.                                                                    |
| `aria-label` | `string`                                                                       | What the chart shows, for screen readers.                                                   |

Mount it as `AtelierPaper.Chart`.
