One file in the list and details views, and one row of any table.

- `row` height, `radius-sm`. Name in `body`, numbers in `count` type, dates in `mute`.
- The header row is `mute` text over a 1px `line` divider: the only divider in the table.
- The selected row matches the current sidebar row: `chip` fill, 3px `accent` bar, 600 weight on the name.
- A row that must stand out, such as a failed or unfinished entry of a log, takes `tone`: a 3px `warn` or `danger` bar at the left, and its result cell the same tone, in words (round B).

## Props

| Prop | Type | Notes |
|---|---|---|
| `cells` | `(string \| {text, mono?, tone?, onClick?, sort?})[]` | First cell is the name; `text` is a string or a node, such as a Marked for the words a search matched; `mono` sets numbers in `count` type; `tone` (`ok`, `warn`, `danger`) colours a cell that says a result in words. In the header, `onClick` makes the cell a button that sorts the table, and `sort` (`ascending` or `descending`) marks the column the table is ordered by. |
| `columns` | `string` | CSS grid columns shared by every row of the table. |
| `header` | `boolean` | The header row. |
| `selected` | `boolean` |  |
| `muted` | `boolean` | For files the library does not manage. |
| `tone` | `'warn' \| 'danger'` | A row that must stand out, such as a failed or unfinished entry of a log: a 3px bar at the left in the tone. Its words still say why. |

Mount it as `AtelierPaper.ListRow`.
