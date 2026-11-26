One file in the list and details views, and one row of any table.

- `row` height, `radius-sm`. Name in `body`, numbers in `count` type, dates in `mute`.
- The header row is `mute` text over a 1px `line` divider: the only divider in the table.
- The selected row matches the current sidebar row: `chip` fill, 3px `accent` bar, 600 weight on the name.

## Props

| Prop | Type | Notes |
|---|---|---|
| `cells` | `(string \| {text, mono?, onClick?, sort?})[]` | First cell is the name; `text` is a string or a node, such as a Marked for the words a search matched; `mono` sets numbers in `count` type. In the header, `onClick` makes the cell a button that sorts the table, and `sort` (`ascending` or `descending`) marks the column the table is ordered by. |
| `columns` | `string` | CSS grid columns shared by every row of the table. |
| `header` | `boolean` | The header row. |
| `selected` | `boolean` |  |
| `muted` | `boolean` | For files the library does not manage. |

Mount it as `AtelierPaper.ListRow`.
