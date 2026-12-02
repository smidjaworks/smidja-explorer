Where a drag can be let go: a dashed outline in `text` while something it takes is over it. One look for every drop.

- A drop target is a state, not a box of its own: the element keeps its look and gains the dashed 2px outline in `text` while a drag it would take is over it. Nothing changes while a drag it would refuse is over it; the label by the pointer says why (DragHint, board 23).
- `inside` for anything in a list or a strip (a folder tile, a row, a tab, a tree line, a sidebar section): the outline lies within the edge, where a scrolling box cannot cut it. `outside` for a field or a button: 2px beyond the edge, so its own edge stays seen.
- `area` is a box that waits for a drop, dashed in `line` while nothing is over it and in `text` while something is: the image search's popover (board 72). It is the one dashed box that shows before a drag.
- `veil`: on a large target, the open folder, a veil of `panel` at 80% says what the drop does and how to change it, in the middle (board 23).
- In an ordered list (the pins, a collection's own order) the place the drop goes is a 2px `accent` line between the rows, `ap-drop-line`.
- Any element can take the state with the classes `ap-drop` and `is-over` (`ap-drop--outside` beside them for a field); a Disclosure takes it with `drop`. A view never draws its own dashed outline.
- Dashed in `line` still means suggested or pending (a chip, a badge); dashed in `text` means a drop. The two never meet on one element.
- The words are the screen's: the target writes no text of its own.

## Props

| Prop | Type | Notes |
|---|---|---|
| `over` | `boolean` | Something it takes is held over it: the dashed outline in `text`. The screen sets it from the drag (in the app, Wails' `file-drop-target-active` class means the same). |
| `edge` | `'inside' \| 'outside' \| 'area'` | `inside` (default): the outline 2px inside the edge, for rows, tiles, tabs, a tree line, a sidebar section, so a scrolling box does not cut it. `outside`: 2px beyond the edge, for a field or a button whose own edge must stay seen (the search field). `area`: a box that waits for a drop, dashed in `line`, then in `text` while something is over it (the image search's popover). |
| `veil` | `string` | What the drop does, in the `title` type, on a veil over the target while `over`, such as `Copy 14 items to Characters`: for a large target, the open folder. |
| `how` | `string` | A line under the veil's words, in `mute`, such as `Hold Shift to move them instead`. |
| `as` | `'div' \| 'span' \| 'main'` | The element. Default `div`; `main` for the open folder, the window's main landmark. |
| `onDragEnter` | `(event) => void` |  |
| `onDragOver` | `(event) => void` |  |
| `onDragLeave` | `(event) => void` |  |
| `onDrop` | `(event) => void` |  |
| `children` | `ReactNode` | What takes the drop. |

Mount it as `AtelierPaper.DropTarget`.
