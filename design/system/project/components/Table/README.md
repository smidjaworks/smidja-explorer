One table: a header whose columns sort, rows to choose and open from the keyboard, numbers at the right, an empty state, and a header that stays on top. Its rows are ListRows.

- Every list of rows with columns is a Table: the Queue's lists, the tag manager, Review's names, Duplicates, the file log, Batches, the settings' lists of folders. A view never lays out a header and rows by hand.
- A sortable header is a button in the tab order; the column the rows are in is in the strong weight with an arrow (up ascending, down descending) and carries `aria-sort`. A first press sorts names A to Z and counts most first; a second press turns it (board 50). The screen sorts; the table draws.
- Numbers (counts, sizes, tries) sit at the right of their column in `count` type, their header too, so the digits line up.
- Rows as ListRow: `row` height, `raised` under the pointer, the row chosen `chip` with the 3px `accent` bar. The rows are one stop in the tab order: Tab reaches the chosen row, Up, Down, Home and End move, Enter or a double click opens. With `chosen` or `onOpen` the table is a `grid` and its rows carry `aria-selected`; without, a plain `table`.
- With no rows the header stays and a plain EmptyState under it says why; a find that matched nothing offers to clear it.
- `sticky` keeps the header on top while the rows scroll, in the panel or in the table's own box (`maxHeight`). A long list is drawn a window at a time by the screen, with the same rows.
- A cell may hold what acts on its row: a small plain Button (Remove, Include again) in the last column, a Status, or in a table of settings the row's SegmentedControl. Tab reaches those controls after the row.
- The words are the screen's: the table writes no text of its own.

## Props

| Prop | Type | Notes |
|---|---|---|
| `columns` | `{key, label, width?, align?, mono?, sortable?, first?}[]` | The columns, in order. `width` is a CSS grid track (`120px`, `minmax(0, 2fr)`); without it the first column takes `minmax(0, 2fr)` and the others `minmax(0, 1fr)`. `align: 'end'` with `mono` for a number: at the right, in `count` type, its header at the right too. `sortable` makes the header a button; `first` is the order its first press gives: `ascending` for names and dates, `descending` for counts and sizes. Default `ascending`. |
| `rows` | `{key, cells, selected?, muted?, tone?}[]` | The rows. `cells` as ListRow takes them, one per column; `key` names the row for `chosen`, `onChoose` and `onOpen`. `muted` and `tone` as ListRow. |
| `sort` | `{key, dir}` | The column the rows are in the order of, and which way (`ascending` or `descending`): its header in the strong weight with the arrow, and `aria-sort` on it. The table never sorts rows itself: the screen does, in Go or in its state. |
| `onSort` | `(key, dir) => void` | A press on a sortable header: the first press on a column gives its `first`, a press on the column already sorted turns it. |
| `chosen` | `string \| number` | The key of the row chosen: the `chip` fill and the `accent` bar, and the row in the tab order. Leave out, with `defaultChosen`, for a table that keeps its own. |
| `defaultChosen` | `string \| number` |  |
| `onChoose` | `(key) => void` | A click, or Up, Down, Home and End in the rows. |
| `onOpen` | `(key) => void` | A double click or Enter on a row. |
| `empty` | `{title, body?, action?}` | What the table shows with no rows, under its header: a plain EmptyState. Say what is the case and what to do; for a find that matched nothing, the action clears it. |
| `onEmptyAction` | `() => void` |  |
| `sticky` | `boolean` | The header stays on top while the rows scroll: in the table's own box (`maxHeight`) or in the panel's. |
| `maxHeight` | `number` | Height in px past which the table scrolls in itself. |
| `hovered` | `string \| number` | The key of the row under the pointer, for a still board. |
| `focused` | `string \| number` | The key of the row holding the keyboard focus, for a still board. |
| `focusedColumn` | `string` | The key of the header holding the keyboard focus, for a still board. |
| `aria-label` | `string` | Names the table. |

Mount it as `AtelierPaper.Table`.
