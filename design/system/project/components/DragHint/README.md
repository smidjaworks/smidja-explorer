The label by the pointer while something is dragged: what the drop there does, and the key that changes it or why some are left out. One label for every drag.

- Every drag says what a drop would do by the pointer, with this one label: onto a folder, a tab, the pins, a collection, the search field, a tag, a medium (boards 23, 34, 72, 104). A view never draws its own.
- The first line is a whole sentence with the count, in the strong weight; the second, in `mute`, is the key that turns the drop into the other one, or which are left out and why. Both come from the screen: it writes no text of its own.
- Over a place that will not take the drag it says why, and the place gains no outline (DropTarget); the pointer shows no drop.
- It floats: `panel` with the `shadow-float` elevation, `radius-md`, 16px right of and below the pointer, over everything (`layer-drag`), never in the way of a press (`pointer-events: none`).
- Over the open folder, which takes the veil (DropTarget `veil`), the label is not drawn: the veil says it.

## Props

| Prop   | Type     | Notes                                                                                                                                                                                                                                  |
|--------|----------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `what` | `string` | What the drop there does, in a whole sentence with the count: `Tag 14 files Yae Miko`, `Copy 3 items to Characters`; over a place that will not take the drag, why: `These files are not in the library`.                              |
| `how`  | `string` | A line under it in `mute`: the key that changes the drop (`Hold Shift to move them instead`), what is left out and why (`2 are not in the library and are left as they are`), or what to do (`Copy them into a library folder first`). |
| `x`    | `number` | Where the pointer is, in the window's pixels: the label follows it, 16px right of and below it, fixed over everything (`layer-drag`). Leave out with `y` for a still board: drawn in place.                                            |
| `y`    | `number` |                                                                                                                                                                                                                                        |

Mount it as `AtelierPaper.DragHint`.
