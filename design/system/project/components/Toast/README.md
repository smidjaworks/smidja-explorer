A short confirmation of something that just happened.

- `accent` fill, `on-accent` text, `radius-md`, soft shadow. Bottom centre of the window, one at a time, gone after a few seconds.
- Only for something that just succeeded. It may carry one action, such as Undo where the app can undo it. Failures use a banner, which stays.

## Props

| Prop | Type | Notes |
|---|---|---|
| `action` | `string` | Optional. `Undo` where the app can undo it. |
| `onAction` | `() => void` |  |
| `children` | `ReactNode` | What just happened, in one line. |

Mount it as `AtelierPaper.Toast`.
