What floats over the screen and is not a menu: a list to tick, a short form, a few facts, placed at the pointer or under the control that opened it.

- A `panel` with `radius-md` and the menu's shadow. A title and a close button when it has a title; buttons at the bottom right when it has any.
- Placed under the control that opened it, or at the pointer for a right click, moved as far as needed to be on screen whole. Over a control at the window's foot it opens `above`, 4px from it: the StatusBar's part that says NSFW files are hidden (board 233).
- In the app the place is the work of `Floating`, a helper for layout with the same `at` and `above` (and `align`, `passThrough`), which holds a Menu and a field's list as well; it has no look of its own, so it is no component here.
- Escape, a press outside with either button (a click or a right click), or the close button closes it. A right click outside closes it and opens that place's menu in the same press. Keys pressed in it stay in it: the screen's own keys do not act under it.
- It floats on the `layer-float` layer with the `shadow-float` elevation, as a Menu does.
- A list of choices is a Menu, not a Popover. A question that blocks is a Dialog.
- Round A (item 15): the app's `views/Popover.tsx` moves into the system under this name.

## Props

| Prop         | Type         | Notes                                                                                                                     |
|--------------|--------------|---------------------------------------------------------------------------------------------------------------------------|
| `title`      | `string`     | A short heading at the top, with the close button.                                                                        |
| `children`   | `ReactNode`  | What it holds: a list to tick, a short form, a few facts.                                                                 |
| `footer`     | `ReactNode`  | Buttons at the bottom right.                                                                                              |
| `width`      | `number`     | Width in px. Default: its content, at least 240.                                                                          |
| `at`         | `{x, y}`     | Where it floats, in px of the window: the pointer, or under the control that opened it. Without it, it is drawn in place. |
| `above`      | `boolean`    | With `at`: it opens above that point, its foot on it, as over a part of the StatusBar at the window's foot.               |
| `onClose`    | `() => void` | Escape, a press outside, or the close button.                                                                             |
| `closable`   | `boolean`    | Draws the close button without `onClose`, for a board only: in the app `onClose` is always given.                         |
| `closeLabel` | `string`     | Names the close button. Default `Close`.                                                                                  |
| `autoFocus`  | `boolean`    | Move keyboard focus into it when it appears.                                                                              |
| `aria-label` | `string`     | Names it when it has no title.                                                                                            |

Mount it as `AtelierPaper.Popover`.
