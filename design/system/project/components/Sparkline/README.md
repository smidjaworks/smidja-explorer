A small line of figures over time with no axes, beside the figure it follows.

- One ink (`text`), 1.5px, the last value a dot; no axes, ticks, grid or legend: the figure beside it and its tooltip carry the numbers. A Chart is for a figure read on its own; a Sparkline is a figure's shape inside a row.
- It sits in a Table cell or beside a Facts value, 96 by 20 by default, so a row keeps its height.
- `tone` only when the figure is past its `limit`, and the row says so in words as well; colour never carries it alone.
- Its `aria-label` says what it follows and the range in words; the screen writes it from the catalogue.
- Drawn once from the values given: it never animates or polls. The screen hands it the snapshots it read (board 218).

## Props

| Prop         | Type                 | Notes                                                                                                                                           |
|--------------|----------------------|-------------------------------------------------------------------------------------------------------------------------------------------------|
| `values`     | `number[]`           | The figures, oldest first, at even steps (a snapshot every five minutes over the day). An empty list draws a dashed line: nothing measured yet. |
| `kind`       | `'line' \| 'bars'`   | `line` (default) for a level over time (the heap, the goroutines); `bars` for a count per step (queries in five minutes).                       |
| `width`      | `number`             | In px. Default 96.                                                                                                                              |
| `height`     | `number`             | In px. Default 20, one line of a Table.                                                                                                         |
| `min`        | `number`             | The foot of the scale. Default the least value; give 0 for counts so a flat line is not drawn as a climb.                                       |
| `max`        | `number`             | The top of the scale. Default the greatest value.                                                                                               |
| `limit`      | `number`             | A dashed line at a figure that matters (the slow-query threshold, a heap the app warns over).                                                   |
| `tone`       | `'warn' \| 'danger'` | The line in `warn` or `danger`, when the figure it follows is past its limit; the figure beside it says so in words too.                        |
| `title`      | `string`             | Tooltip: the range in words, `182 to 240 MB since 09:10`.                                                                                       |
| `aria-label` | `string`             | What it follows and its range in words, read in place of the line.                                                                              |

Mount it as `AtelierPaper.Sparkline`.
