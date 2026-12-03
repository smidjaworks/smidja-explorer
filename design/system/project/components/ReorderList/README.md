A list the owner puts in order, by dragging or from the keyboard.

- Rows `row` tall, 1px apart as a rail's; `raised` under the pointer. Each row is one press: the Icon in `mute` (or the pin's tint), the label, a note, the count in `count` type; the cross, when the row can go, a small plain icon Button at its end. The current row as a sidebar's: `chip`, the `accent` bar, the strong weight.
- Drag a row: it stays in place at `opacity-cut` and the drop line (`ap-drop-line`, 2px `accent`) shows between the rows where it would go. Drop puts it there.
- From the keyboard: Ctrl+Shift+Up and Down move the focused row one place and the focus goes with it, as on the pins (board 34). `moveHint` says so under the list and is each row's description.
- One component for every ordered list: the pins, Choose tags' chosen tags, Settings › Tags' tags shown first, the sidebar's sections and the viewer panel's parts (boards 34, 89, 59, 103, 102). A list with ticks beside it (Choose tags) puts the ReorderList of the chosen above the checkboxes of the rest; a list whose rows can be hidden (the sidebar's sections, the panel's parts) puts the hidden ones under it the same way.
- A row's own control (`end`) is a small plain MenuButton or Button after the press, never inside it: the press stays one stop for Tab, the control the next.
- The words are the screen's.

## Props

| Prop | Type | Notes |
|---|---|---|
| `items` | `{key, label, icon?, tint?, count?, note?, title?, current?, muted?, end?}[]` | The rows in the owner's order: the label (a name the user owns, as it is), an Icon before it (a pin's icon, a tag's kind) in `mute`, or in the slate or clay the owner gave a pin (`tint`: `cool`, `warm`), a count after it, a short `note` at the right (Not found), a tooltip. `current`: the place the owner is in, drawn as a sidebar's current row with `aria-current`; `muted`: cannot be opened now. `end`: one small control of the row's own after the press and before the cross, such as a MenuButton (`xs`, `plain`) with how a part opens (Settings › Viewer panel and Settings › Sidebar, boards 102 and 103). |
| `onMove` | `(key, to: number) => void` | A drop or Ctrl+Shift+Up or Down: the row `key` goes to position `to`. The screen stores the order; the list draws it. |
| `onPress` | `(key, event) => void` | A click, Enter or Space on a row, such as opening a pin. |
| `onContextMenu` | `(key, event) => void` | A right click on a row, for its menu (a pin's). |
| `onMiddleClick` | `(key) => void` | A middle click on a row, such as opening a pin in a new tab. |
| `onRemove` | `(key) => void` | Adds a small cross at the end of each row, such as Stop showing first. |
| `removeLabel` | `string` | Names a row's cross, with `{name}` in it. Default `Remove {name}`. |
| `moveHint` | `string` | How to move a row from the keyboard, in `mute` under the list and as each row's description, such as `Drag, or Ctrl+Shift+Up and Down, to order`. |
| `empty` | `string` | One line in `mute` when there are no rows. |
| `dropAt` | `number` | Where the drop line is when the screen says, for a drag from outside the list (the app's items or Explorer's files over the pins) or a still board: before the row at that position; the length for after the last. A drag of a row within the list draws its own. |
| `dragging` | `string \| number` | The key of the row being dragged, for a still board: drawn at `opacity-cut`. |
| `aria-label` | `string` | Names the list. |

Mount it as `AtelierPaper.ReorderList`.
