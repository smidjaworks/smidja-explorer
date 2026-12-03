A bar that appears at the bottom of the grid while items are selected.

- `accent` fill with `on-accent` text. Buttons inside are outlined.
- It replaces nothing: the grid stays usable above it. Esc clears the selection and hides the bar.
- It sits at the foot of whatever holds the picked items: the browse grid, a list of files (Missing), a Table that picks several (the Queue's failed and processed files, board 108), a group's copies on Duplicates (board 107). One bar for one list; a screen with two lists shows the bar of the one picked in.
- Where an item has buttons of its own (a copy's card on Duplicates), the bar shows from two picked, so it never repeats the card's own buttons; elsewhere from one.
- The summary counts the picked against the list when the list is short or a filter applies (`3 of 37 picked`); the buttons say what they act on with the count (`Try these 3 again`). A button that cannot act on the picked stays, greyed, its reason as its tooltip; Clear comes last, `primary`.

## Props

| Prop         | Type        | Notes                                            |
|--------------|-------------|--------------------------------------------------|
| `summary`    | `string`    | How many items are selected.                     |
| `detail`     | `string`    | Their total size, in mono type.                  |
| `aria-label` | `string`    | Names the toolbar. Default `Selection`.          |
| `children`   | `ReactNode` | Buttons for what can be done with the selection. |

Mount it as `AtelierPaper.SelectionBar`.
