A choice that applies when a button is pressed, or one of several selected items.

- 16px box, 4px corners. Checked is `accent` with an `on-accent` tick; unchecked is a 1.5px `mute` outline.
- The label sits to the right and is part of the click target.

## Props

| Prop | Type | Notes |
|---|---|---|
| `checked` | `boolean` | Leave out to let it keep its own state. |
| `defaultChecked` | `boolean` |  |
| `label` | `string` |  |
| `disabled` | `boolean` |  |
| `onChange` | `(checked: boolean) => void` |  |

Mount it as `AtelierPaper.Checkbox`.
