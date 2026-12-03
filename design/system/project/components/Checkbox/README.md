A choice that applies when a button is pressed, or one of several selected items.

- 16px box, 4px corners. Checked is `accent` with an `on-accent` tick; unchecked is a 1.5px `mute` outline.
- Mixed is `accent` with an `on-accent` dash, for a box that stands for several items when some are ticked and some not, such as "All 38". It says `aria-checked="mixed"`.
- A click on a mixed box ticks it, and so all it stands for; the next click unticks them all. Space does the same.
- The label sits to the right and is part of the click target.
- Ticks on pictures (Review's files, board 109) are a list's multi-selection where the screen starts some ticked: a click on the box, Ctrl and a click on the tile, or Space ticks or unticks one; Shift and a click gives every picture from the one ticked or unticked last to this one that same state, so a run is ticked or unticked alike; Shift with an arrow key gives it to each picture the cursor passes; Ctrl+A ticks every one. Pictures outside the run keep their ticks, and Esc never unticks: ticks are answers being made, not a selection.
- On a picture (`onPicture`) an unticked box has the `panel` fill; a screen never fills it in its own stylesheet.

## Props

| Prop             | Type                         | Notes                                                                                                                   |
|------------------|------------------------------|-------------------------------------------------------------------------------------------------------------------------|
| `checked`        | `boolean \| 'mixed'`         | `mixed` when it stands for several items and only some are ticked. Leave out to let it keep its own state.              |
| `defaultChecked` | `boolean \| 'mixed'`         |                                                                                                                         |
| `label`          | `string`                     |                                                                                                                         |
| `children`       | `ReactNode`                  | In place of `label`, such as a kind's icon and name in Choose tags (board 89).                                          |
| `aria-label`     | `string`                     | Names the box when it has no label.                                                                                     |
| `disabled`       | `boolean`                    |                                                                                                                         |
| `onChange`       | `(checked: boolean) => void` | Called with the state a click asks for: a mixed box asks for `true`.                                                    |
| `onPicture`      | `boolean`                    | The box sits on a picture (Review's tick on a tile): an unticked box gets the `panel` fill, so it shows on any picture. |

Mount it as `AtelierPaper.Checkbox`.
