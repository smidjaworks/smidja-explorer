The control that starts an action.

- **Primary:** `accent` fill, `on-accent` text, 600 weight. One per view at most.
- **Quiet:** `chip` fill. The default for every other action.
- **Plain:** no fill until hovered; for the least important action in a row.
- **Delete:** quiet with `danger` text. The confirming button in a dialog is primary, not red.
- **Icon:** square, `control` wide, always with an `aria-label`.
- Heights: `control` (32px) in toolbars and footers, `control-sm` (28px) inside cards and rows.
- Labels say what happens: "Move 2 to the recycle bin", not "OK".

## Props

| Prop | Type | Notes |
|---|---|---|
| `variant` | `'primary' \| 'quiet' \| 'plain' \| 'danger'` | Default `quiet`. |
| `size` | `'md' \| 'sm' \| 'xs'` | 32, 28 or 24px tall. Default `md`. |
| `shape` | `'round'` | 44px round button, for previous and next in the viewer. |
| `icon` | `IconName` | Icon before the label. |
| `iconOnly` | `boolean` | Square button; give it an `aria-label`. |
| `disabled` | `boolean` |  |
| `title` | `string` | Tooltip. |
| `onClick` | `() => void` |  |
| `children` | `ReactNode` | The label: say what happens. |

Mount it as `AtelierPaper.Button`.
