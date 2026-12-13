A chart from an extension's numbers, in the system's colours: bar, line, scatter or heatmap, with Show as table.

- Marks from the chart palette, `chart-1` (the `accent`) to `chart-6`, checked for contrast in both themes; the first series leads, others quieter. A heatmap shades one colour by value.
- Fine dashed gridlines in `line`, the axis in `mute`, ticks in mono 11; ticks drop as the place narrows (one every 56 px at most). A bar chart stands on bands; a line or a scatter whose every x is a number stands on a scale of numbers, with its ticks; the scale goes below 0 only for a value under it. `stacked` puts a bar chart's series on top of each other.
- A legend in the head when there is more than one series; values are drawn only on the point with the focus or under the pointer.
- Tab stops on one mark, the first or the one that last had the focus; Left and Right go along a series, Up and Down between series (in a heatmap, along its row and its column). Every mark names its value (`pointName`); Show as table gives the same numbers as a Table, for reading and copying.
- A press, Enter or Space on a mark tells the place (`onPoint`): a point naming a file opens it; one with an action sends it. No animation.
- The words are the app's: the button, the table's column names (`labels`) and the values as written (`formatX`, `formatY`).

## Props

| Prop         | Type                                                                           | Notes                                                                                                            |
|--------------|--------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------|
| `kind`       | `'bar' \| 'line' \| 'scatter' \| 'heatmap'`                                    | Default `bar`.                                                                                                   |
| `series`     | `{name: string, points: {x: string \| number, y: number, label?: string}[]}[]` | At most 10 series. The first in `chart-1` (`accent`), the others in `chart-2` to `chart-6`.                      |
| `cells`      | `{x: string, y: string, v: number}[]`                                          | A heatmap's cells, shaded by `v` in `chart-1`.                                                                   |
| `title`      | `string`                                                                       | Above, in `label` weight.                                                                                        |
| `xLabel`     | `string`                                                                       | Names the x axis in the table.                                                                                   |
| `yLabel`     | `string`                                                                       | Names the y axis, under the chart and in the table.                                                              |
| `height`     | `number`                                                                       | Default 240.                                                                                                     |
| `width`      | `number`                                                                       | The width before it is measured; it then fills its place.                                                        |
| `focus`      | `{series: number, point: number}`                                              | For a board: the point with the focus, its value drawn beside it.                                                |
| `asTable`    | `boolean`                                                                      | Shows the numbers as a Table; the head's button turns it.                                                        |
| `onTable`    | `(table: boolean) => void`                                                     |                                                                                                                  |
| `tableLabel` | `string`                                                                       | Default `Show as table`.                                                                                         |
| `labels`     | `{series?: string, row?: string, value?: string, x?: string, y?: string}`      | The names of the table's columns when the axes have none: over the series, a heatmap's rows and values, x and y. |
| `stacked`    | `boolean`                                                                      | A bar chart's series on top of each other, not side by side.                                                     |
| `formatX`    | `(x: string \| number) => string`                                              | An x as it is written under the plot and in the table: a date, a number in the owner's language.                 |
| `formatY`    | `(y: number) => string`                                                        | A value as it is written at the gridlines, beside a mark and in the table.                                       |
| `pointName`  | `(series: string, x: string, y: string) => string`                             | A mark's name for a screen reader, from its series, its x and its value as written. Default `x: y`.              |
| `onPoint`    | `(at: {series: number, point: number}) => void`                                | A press, Enter or Space on a mark; of a heatmap, series 0 and the cell's index.                                  |
| `aria-label` | `string`                                                                       | What the chart shows, for screen readers.                                                                        |

Mount it as `AtelierPaper.Chart`.
