A bar that appears at the bottom of the grid while items are selected.

- `accent` fill with `on-accent` text. Buttons inside are outlined.
- It replaces nothing: the grid stays usable above it. Esc clears the selection and hides the bar.

## Props

| Prop | Type | Notes |
|---|---|---|
| `summary` | `string` | How many items are selected. |
| `detail` | `string` | Their total size, in mono type. |
| `aria-label` | `string` | Names the toolbar. Default `Selection`. |
| `children` | `ReactNode` | Buttons for what can be done with the selection. |

Mount it as `AtelierPaper.SelectionBar`.
