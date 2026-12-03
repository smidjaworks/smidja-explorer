One file in the list and details views, and one row of any table.

- `row` height, `radius-sm`. Name in `body`, numbers in `count` type, dates in `mute`.
- The header row is `mute` text over a 1px `line` divider: the only divider in the table.
- The selected row matches the current sidebar row: `chip` fill, 3px `accent` bar, 600 weight on the name.
- A row that must stand out, such as a failed or unfinished entry of a log, takes `tone`: a 3px `warn` or `danger` bar at the left, and its result cell the same tone, in words (round B).
- The column the table is in the order of: its header in the strong weight with an arrow, up for ascending, down for descending. Numbers sit at the right of their column (`align: 'end'`), their header too (round 4c).
- Rows with columns go in a Table, which draws the header and the rows as ListRows; a ListRow alone is for one row in a panel.

## Props

| Prop | Type | Notes |
|---|---|---|
| `cells` | `(string \| {text, mono?, tone?, align?, onClick?, pressLabel?, sort?})[]` | First cell is the name; in a body row `onClick` makes the cell's words a press of their own, such as a count that opens Review on that tag (the tag manager), named by `pressLabel`, its digits where the column's others are; `text` is a string or a node, such as a Marked for the words a search matched; `mono` sets numbers in `count` type; `tone` (`ok`, `warn`, `danger`) colours a cell that says a result in words; `align: 'end'` sets a number at the right edge of its column. In the header, `onClick` makes the cell a button that sorts the table, and `sort` (`ascending` or `descending`) marks the column the table is ordered by: the strong weight and an arrow, up for ascending, down for descending, before the words in a column set at the end. |
| `columns` | `string` | CSS grid columns shared by every row of the table. |
| `header` | `boolean` | The header row. |
| `selected` | `boolean` |  |
| `muted` | `boolean` | For files the library does not manage. |
| `tone` | `'warn' \| 'danger'` | A row that must stand out, such as a failed or unfinished entry of a log: a 3px bar at the left in the tone. Its words still say why. |
| `wrap` | `boolean` | Cells whose words are sentences wrap onto more lines and the row grows, its cells set at the top (the look-alikes' comparison). Default: one line, cut with an ellipsis. |
| `drop` | `{over, onDragEnter?, onDragOver?, onDragLeave?, onDrop?}` | Makes a body row a DropTarget (edge inside), with DropTarget's props: the dashed outline while `over`. The tag manager's rows take files dropped on a tag this way (board 104). |

Mount it as `AtelierPaper.ListRow`.
