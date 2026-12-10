The one way to show a state: a coloured dot (or an icon) and a word, for a job, a model, a drive, a folder, a download.

- An 8px dot in `ok`, `warn`, `danger` or `mute`, followed by the word in `text` colour; an icon may take the dot's place, in the same colour.
- One or two words: `Up to date`, `Paused`, `Failed`, `Waiting`. A `detail` in `mute` may say why; one small plain button may follow.
- The state and its detail wrap only between words, never inside one, even where the box around them breaks anywhere (a Facts value): a word breaks only when it alone is wider than the space.
- `shape: 'pill'` is the window's one summary of the background work, at the right of the tab strip, with at most one button: `action`, the smallest Button, or `menu`, one MenuButton in its place (the one Pause, board 174).
- Round A: a Badge never shows a state; raw coloured words (`color: var(--ok)`) in a view become a Status. Round 4c: the old name StatusPill is removed; the pill is `shape: 'pill'`.

## Props

| Prop          | Type                                                      | Notes                                                                                                                                                                           |
|---------------|-----------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `tone`        | `'ok' \| 'warn' \| 'danger' \| 'idle'`                    | Default `idle`.                                                                                                                                                                 |
| `icon`        | `IconName`                                                | Replaces the dot, such as `pause` or `lock`, in the tone's colour.                                                                                                              |
| `detail`      | `string`                                                  | A few words after the state, in `mute`: why, or since when.                                                                                                                     |
| `action`      | `string`                                                  | Label of one small plain button after it, such as `Resume`.                                                                                                                     |
| `onAction`    | `() => void`                                              |                                                                                                                                                                                 |
| `actionState` | `{ disabled?: boolean; reason?: string; busy?: boolean }` | The button disabled, with its reason (Button `reason`), or busy while its press is under way (Button `busy`), as an extension's action item asks (board 198).                   |
| `shape`       | `'pill'`                                                  | The window's summary of the background work: a 30px pill at the right of the tab strip, `panel` ground, one per window.                                                         |
| `ground`      | `'raised'`                                                | Pill only: on a `panel` surface.                                                                                                                                                |
| `onOpen`      | `() => void`                                              | Pill only: makes the words a button that opens the details.                                                                                                                     |
| `menu`        | `ReactNode`                                               | Pill only: a small MenuButton in place of the button, such as the one Pause with its lengths (board 174): 22px tall with round ends, as the button. Leave out `action` with it. |
| `children`    | `ReactNode`                                               | The state in a word or two. Required: colour never stands alone.                                                                                                                |

Mount it as `AtelierPaper.Status`.
