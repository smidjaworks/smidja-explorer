What just happened, in one line, with at most two actions. Always inside the one ToastHost.

- `accent` fill, `on-accent` text, `radius-md`, the shadow of things that float. Actions are small `on-accent` buttons.
- At most two actions: Undo first where the app can undo it, then one more (`Show`, `Show the result`). Ctrl+Z does what Undo does.
- It leaves by itself after 6 seconds, or 10 with an action, or 30 with `long` (the undo of a step of many files, board 172); the pointer over it holds it, and so does the focus in it (an action reached by Tab stays until the focus leaves), with no change to the look. The close button takes it away at once.
- A failure keeps its toast until it is closed, with a `danger` bar; the words say what failed.
- Round A: one host for every toast (the app had two, Notice and the export's toast).
- Round 4: actions are UiActions, the one shape of an action handed to a component: `{label, onClick, variant?, icon?, pressed?, title?}`. `action` and `closable` are a board's shorthands; the app passes `actions` and `onClose`.

## Props

| Prop         | Type         | Notes                                                                                                                                                                                                                                             |
|--------------|--------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `children`   | `ReactNode`  | What just happened, in one line.                                                                                                                                                                                                                  |
| `actions`    | `UiAction[]` | At most two, each `{label, onClick, variant?, icon?, pressed?, title?}` (UiAction, as JobCard's): `Undo` where the app can undo it, and one more such as `Show the result`. A toast draws them all alike, so it reads only `label` and `onClick`. |
| `action`     | `string`     | For a board only: one action by its label. In the app `actions` is the one way.                                                                                                                                                                   |
| `onAction`   | `() => void` |                                                                                                                                                                                                                                                   |
| `tone`       | `'danger'`   | Something failed: a `danger` bar at the left. The words say what failed.                                                                                                                                                                          |
| `onClose`    | `() => void` | Adds the close button.                                                                                                                                                                                                                            |
| `onTimeout`  | `() => void` | Called when it leaves by itself: after 6 s, or 10 s with an action, or 30 s with `long`, counted again once the pointer leaves it. Never for a `danger` toast.                                                                                    |
| `closable`   | `boolean`    | For a board only: draws the close button without `onClose`.                                                                                                                                                                                       |
| `closeLabel` | `string`     | Names the close button. Default `Close`.                                                                                                                                                                                                          |
| `long`       | `boolean`    | Stays 30 s (`TOAST_LONG_MS`) in place of 6 or 10: the undo of a step of many files, such as a bulk answer in Duplicates or Review, so it can be reached (board 172).                                                                              |

Mount it as `AtelierPaper.Toast`.
