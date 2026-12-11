One setting: its title with what it does under it, and its one control at the row's right end; the words take the width the row has.

- A row: the text column (`flex: 1 1 column-md`) and the control (`flex: none`, pushed to the right end). The title in 500; the hint under it in `mute`, 12/16, never inline after the title, held to `measure-text` so a long hint stays readable on a wide window.
- The text column grows with the row: on a section's panel the words are never squeezed into the `setting-label` column while the row spans the width (board 215, replacing board 98's label column). Below `column-md` plus the control, the control wraps under the words, still at the right.
- `raised` is a setting on a section's panel, one raised ground per setting, `space-2` between rows (the section places them). `plain` is a setting inside a Card or a panel that already has a ground: rows `space-2` apart, no rule between them.
- The control is one of the system's: Switch for what applies at once (its `aria-label` the title), MenuButton for a choice of a few, Slider for an amount, a small quiet Button for an action. A Checkbox is not a setting that applies at once: it belongs in a Dialog's form.
- Under the hint, `children` holds what belongs to this setting only: a Status (Waits for your review), an InlineError, a path in mono. A second control is a second SettingRow.
- The one way a setting is drawn, in Settings and on an extension's page: replaces the hand-made `settings__row` with `settings__label` and an inline `hint` (Extensions on, an extension's background and scope, the file log, thumbnails, background GPU work) and a Switch's own `label` with a sibling hint (the viewer, privacy).
- Disabled: the title in `mute`, the control disabled with its reason; the hint stays readable and says what it needs.

## Props

| Prop        | Type                  | Notes                                                                                                                                                                                                                                                          |
|-------------|-----------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `title`     | `string`              | What the setting is, in 500: `Extensions on`. With `controlId` it is the control's `<label>`, so a click on it presses the switch.                                                                                                                             |
| `hint`      | `string`              | What it does, one or two short sentences under the title in `mute`, never inline after it: `Off stops them all: their parts, commands and background lines go until you switch them on.`                                                                       |
| `control`   | `ReactNode`           | The control, at the row's right end: a Switch (with `aria-label` the title), a MenuButton, a Slider, a small Button. One control; a setting with two is two rows.                                                                                              |
| `controlId` | `string`              | The control's id: the title becomes its label and the hint its description (`aria-describedby` `<id>-hint`).                                                                                                                                                   |
| `children`  | `ReactNode`           | What belongs to the setting under its hint: a Status, an InlineError, a path in mono, a short list. Not another setting.                                                                                                                                       |
| `variant`   | `'raised' \| 'plain'` | `raised` (default): its own `raised` ground, `radius-md`, `space-2` `space-3` inside, a setting on a section's panel. `plain`: no ground, `space-2` above and below, a setting inside a Card or a panel that already has one (an extension's page, board 191). |
| `disabled`  | `boolean`             | The title in `mute`; give the control its own `disabled` and reason.                                                                                                                                                                                           |

Mount it as `AtelierPaper.SettingRow`.
