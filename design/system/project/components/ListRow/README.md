One file in the list and details views, and one row of any table.

- `row` height, `radius-sm`. Name in `body`, numbers in `count` type, dates in `mute`.
- The header row is `mute` text over a 1px `line` divider: the only divider in the table.
- The selected row matches the current sidebar row: `chip` fill, 3px `accent` bar, 600 weight on the name.

## Props

| Prop | Type | Notes |
|---|---|---|
| `cells` | `(string \| {text, mono?})[]` | First cell is the name; `mono` sets numbers in `count` type. |
| `columns` | `string` | CSS grid columns shared by every row of the table. |
| `header` | `boolean` | The header row. |
| `selected` | `boolean` |  |
| `muted` | `boolean` | For files the library does not manage. |

Mount it as `AtelierPaper.ListRow`.
