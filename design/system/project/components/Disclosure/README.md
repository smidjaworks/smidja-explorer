A section of a panel that folds: a heading that opens and closes it, and its body.

- The heading is one button: a chevron (right when closed, down when open) and the title in the `title` type. It carries `aria-expanded`.
- At the right, a one-line `summary` in `mute` while closed, and at most one small button.
- In a narrow panel nothing in the heading is cut short: when the summary and the button do not fit beside the title they go to the line below, and a title wider than the panel wraps.
- The body is drawn only while open. The panel remembers which sections are open.

## Props

| Prop | Type | Notes |
|---|---|---|
| `title` | `string` | The name of the section, in the `title` type. |
| `open` | `boolean` | Leave out to let it keep its own state. |
| `defaultOpen` | `boolean` | Default closed. |
| `onToggle` | `(open: boolean) => void` | Called with the new state when the heading is pressed. |
| `summary` | `string` | One line shown at the right while it is closed, such as kind, size and dimensions. |
| `action` | `string` | Label of one small button at the right, such as `Copy all`. |
| `onAction` | `() => void` |  |
| `children` | `ReactNode` | The body, drawn only while it is open. |

Mount it as `AtelierPaper.Disclosure`.
