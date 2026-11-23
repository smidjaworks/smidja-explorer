The one place that says what the background work is doing, at the right of the tab strip.

- 30px tall, fully rounded. A dot or an icon, a few words, and at most one button.
- One pill per window. It never blocks: details open in the Queue tool.

## Props

| Prop | Type | Notes |
|---|---|---|
| `tone` | `'ok' \| 'warn' \| 'danger' \| 'idle'` | Colour of the dot. Default `idle`. |
| `icon` | `IconName` | Replaces the dot, such as `pause` or `lock`. |
| `action` | `string` | Label of the one button inside the pill. |
| `ground` | `'raised'` | Use on a `panel` surface. Default is a `panel` pill for the `bg` strip. |
| `onAction` | `() => void` |  |
| `children` | `ReactNode` | What the background work is doing, in a few words. |

Mount it as `AtelierPaper.StatusPill`.
