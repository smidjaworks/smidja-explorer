One table: a header whose columns sort, rows to choose and open from the keyboard, numbers at the right, an empty state, and a header that stays on top. Its rows are ListRows.

- Every list of rows with columns is a Table: the Queue's lists, the tag manager, Review's names, Duplicates, the file log, Batches, the settings' lists of folders. A view never lays out a header and rows by hand.
- A sortable header is a button in the tab order; the column the rows are in is in the strong weight with an arrow (up ascending, down descending) and carries `aria-sort`. A first press sorts names A to Z and counts most first; a second press turns it (board 50). The screen sorts; the table draws.
- Numbers (counts, sizes, tries) sit at the right of their column in `count` type, their header too, so the digits line up.
- Rows as ListRow: `row` height, `raised` under the pointer, the row chosen `chip` with the 3px `accent` bar. The rows are one stop in the tab order: Tab reaches the focused row (the chosen one, until Ctrl moves the focus away). With `chosen` or `onOpen` the table is a `grid` and its rows carry `aria-selected`; without, a plain `table`.
- Keys, as in Windows Explorer (board 76). Up and Down move the choice and the focus one row; Page Up and Page Down a box of rows (as many as show, less one); Home and End to the first and the last. With Ctrl held the same keys move only the focus: the ring goes to a row, nothing is chosen. Space chooses the focused row alone; Ctrl+Space picks it beside the rows already picked, or unpicks it. Ctrl and a click does the same with the pointer. Enter or a double click opens; the menu key or Shift+F10 opens the focused row's menu, as a right click does.
- A table that picks several (`onPick`: Review's new names; the Queue's failed and processed files, board 108) picks as the browse grid does (selection.ts): Shift and a click, or Shift with a movement key, picks the run from the row chosen to that row and nothing else; Ctrl+A picks every row; Esc unpicks them all, leaving the choice. The screen shows a SelectionBar under the table while rows are picked, and the menu of a picked row acts on all of them.
- Picked rows look as the chosen row (`chip`, the `accent` bar). The focus is the inset ring (`ring-inset`) on its own, so a focused row that is not picked shows the ring and no fill.
- Rows in groups (the tag manager's possible duplicates by why, Review's tags by kind): one header over all, a level 4 Heading with its count before each group's rows, staying on top while they scroll.
- With no rows the header stays and a plain EmptyState under it says why; a find that matched nothing offers to clear it.
- `sticky` keeps the header on top while the rows scroll, in the panel or in the table's own box (`maxHeight`).
- A long list is `virtual` (board 100): the table draws only the rows that show and keeps the room of the others, with the same keys, roles and sorting; a view never builds a long table from a grid of its own. Every row is one `row` tall.
- A cell may hold what acts on its row: a small plain Button (Remove, Include again) in the last column, a Status, or in a table of settings the row's SegmentedControl. Tab reaches those controls after the row.
- The words are the screen's: the table writes no text of its own.

## Props

| Prop | Type | Notes |
|---|---|---|
| `columns` | `{key, label, width?, align?, mono?, sortable?, first?}[]` | The columns, in order. `width` is a CSS grid track (`120px`, `minmax(0, 2fr)`); without it the first column takes `minmax(0, 2fr)` and the others `minmax(0, 1fr)`. `align: 'end'` with `mono` for a number: at the right, in `count` type, its header at the right too. `sortable` makes the header a button; `first` is the order its first press gives: `ascending` for names and dates, `descending` for counts and sizes. Default `ascending`. |
| `rows` | `{key, cells, selected?, muted?, tone?, group?}[]` | The rows. `cells` as ListRow takes them, one per column; `key` names the row for `chosen`, `onChoose` and `onOpen`. `selected` marks a row picked beside the one chosen, as Ctrl and a click pick. `muted`, `tone` and `drop` as ListRow. `group` (`{key, title, count?, note?}`) puts a level 4 Heading with its count or its note before the first row of each run of rows with one group; it stays on top while its rows scroll, and the keys move across the groups. |
| `sort` | `{key, dir}` | The column the rows are in the order of, and which way (`ascending` or `descending`): its header in the strong weight with the arrow, and `aria-sort` on it. The table never sorts rows itself: the screen does, in Go or in its state. |
| `onSort` | `(key, dir) => void` | A press on a sortable header: the first press on a column gives its `first`, a press on the column already sorted turns it. |
| `chosen` | `string \| number` | The key of the row chosen: the `chip` fill and the `accent` bar, and the row in the tab order. Leave out, with `defaultChosen`, for a table that keeps its own. |
| `defaultChosen` | `string \| number` |  |
| `onChoose` | `(key, extend) => void` | A click, Space, or Up, Down, Page Up, Page Down, Home and End in the rows. `extend` is true for Ctrl and a click or Ctrl+Space: the screen picks the row beside the others, or unpicks it when it was picked. |
| `onPick` | `(keys) => void` | A table that picks several (board 108): Shift and a click, or Shift with Up, Down, Page Up, Page Down, Home and End, hands over the rows from the row chosen to that one; Ctrl+A every row. The screen picks them in place of those picked before; the choice stays where it was. Without it Shift moves and chooses as without, and Ctrl+A is the window's. |
| `onOpen` | `(key) => void` | A double click or Enter on a row. |
| `onContextMenu` | `(key, event) => void` | A right click on a row, or the menu key or Shift+F10 on the focused row: the screen opens the row's Menu at the pointer or under the row. Was `onMenu`: `onMenu` is a menu button's, as Chip's. |
| `empty` | `{title, body?, action?}` | What the table shows with no rows, under its header: a plain EmptyState. Say what is the case and what to do; for a find that matched nothing, the action clears it. |
| `onEmptyAction` | `() => void` |  |
| `sticky` | `boolean` | The header stays on top while the rows scroll: in the table's own box (`maxHeight`) or in the panel's. |
| `maxHeight` | `number` | Height in px past which the table scrolls in itself. |
| `hovered` | `string \| number` | The key of the row under the pointer, for a still board. |
| `focused` | `string \| number` | The key of the row holding the keyboard focus, for a still board. |
| `focusedColumn` | `string` | The key of the header holding the keyboard focus, for a still board. |
| `virtual` | `boolean` | A long list (Batches, the file log, Missing): only the rows that show are drawn, the rest stand as room, with the same rows, keys, roles and sorting. The table fills its box (or `maxHeight`) and scrolls in itself, its header on top; `aria-rowcount` and `aria-rowindex` say where a row is. With `group` each group's heading stays on top of its rows under the header (Batches' months); a board draws a grouped table whole. |
| `rowHeight` | `number` | With `virtual`: the height of every row, default the `row` token (32px). Rows that wrap are not virtual. |
| `wrap` | `boolean` | Rows as ListRow `wrap`: cells that are sentences wrap and the row grows. Not with `virtual`. |
| `aria-label` | `string` | Names the table. |

Mount it as `AtelierPaper.Table`.
