The one place toasts appear: bottom centre of the window, above the selection bar.

- One per window. Every toast of the app goes through it: undo, an import's result, an export, a failure.
- At most three at once, newest at the bottom; an older one leaves when a fourth comes.
- It is a polite live region: a screen reader reads a new toast once.
- Round A (item 15): replaces the app's two hosts (Notice and the export's toast).

## Props

| Prop       | Type        | Notes                                                                              |
|------------|-------------|------------------------------------------------------------------------------------|
| `children` | `ReactNode` | The Toasts, oldest first; the last three are shown.                                |
| `inline`   | `boolean`   | Draw in place, for a board; in the app it sits at the bottom centre of the window. |

Mount it as `AtelierPaper.ToastHost`.
