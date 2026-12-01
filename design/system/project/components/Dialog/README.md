A question that must be answered before going on.

- `panel` fill, `radius-lg`, 20px padding, a 1px `line` edge and a deep soft shadow. At most 440px wide.
- The title is the question, in `title` type. One line underneath says what is kept or lost.
- Buttons sit bottom right: Cancel (quiet), then the action (primary) named after what it does.
- Only for actions that cannot be undone from a toast, or that touch many files.

## Props

| Prop | Type | Notes |
|---|---|---|
| `title` | `string` | The question. |
| `children` | `ReactNode` | One line on what is kept or lost. |
| `confirm` | `string` | Label of the primary button, named after what it does. |
| `confirmDisabled` | `boolean` | Greys the primary button while what it does cannot be done yet, such as while a question waits for an answer. |
| `cancel` | `string \| 'none'` | Default `Cancel`; `none` hides it. |
| `onConfirm` | `() => void` |  |
| `onCancel` | `() => void` |  |
| `onClose` | `() => void` | Called on Escape. |

Mount it as `AtelierPaper.Dialog`.
