A bar that appears at the bottom of the grid while items are selected.

- `accent` fill with `on-accent` text. Buttons inside are outlined.
- It replaces nothing: the grid stays usable above it. Esc clears the selection and hides the bar.
- It sits at the foot of whatever holds the picked items: the browse grid, Find similar's and Palette like's results and a look-alike group's files (board 112), a list of files (Missing), a Table that picks several (the Queue's failed and processed files, board 108; Descriptions), a group's copies on Duplicates (board 107). One bar for one list; a screen with two lists shows the bar of the one picked in.
- **When it shows** (board 113, D1): where a click on an item also shows it beside the list (a Table's row and its details, a copy's card on Duplicates), the arrows choose the item alone and the bar shows from two picked, so it never repeats the item's own buttons; in a grid of files the arrows move only the cursor and the bar shows from one.
- **Files picked get one bar** (board 112): Show in Explorer for one, Find similar (Find images like these on several), Tags, Add to favourites, Add to a collection, Make a sequence in the browse grid from two files (board 117; the results of Find similar, Palette like and a look-alike group leave it out: they span folders, ranked by likeness), Describe now while a description model is in use, Copy path, then the screen's own buttons (the look-alikes' Take these N out of the group), then Clear: the same buttons, order and words on every screen of files. Tags or names picked keep a panel beside their Table instead, with the bar's words.
- **The summary** (board 113, D8): `N of total selected` on every bar and panel, with the list's noun where it has one (`3 of 6 copies selected`); Review's ticks keep `ticked`. The buttons say what they act on with the count (`Try these 3 again`). A button that cannot act on the picked stays, greyed, its reason as its tooltip; Clear comes last, `sm`, `primary`. The exception is a panel beside a Table that picks tags or names (the tag manager's Merge, Review's new names' Create): its own action stays the primary button and Clear is quiet, still last.

## Props

| Prop         | Type        | Notes                                            |
|--------------|-------------|--------------------------------------------------|
| `summary`    | `string`    | How many items are selected.                     |
| `detail`     | `string`    | Their total size, in mono type.                  |
| `aria-label` | `string`    | Names the toolbar. Default `Selection`.          |
| `children`   | `ReactNode` | Buttons for what can be done with the selection. |

Mount it as `AtelierPaper.SelectionBar`.
