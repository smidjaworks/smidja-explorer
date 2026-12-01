Kept name: a Status with `shape: 'pill'`. New screens use `Status shape="pill"`.

- Merged into Status (round A, item 15). It draws exactly a pill Status.
- 30px tall, fully rounded. A dot or an icon, a few words, and at most one button. One per window; details open in the Queue tool.

## Props

| Prop | Type | Notes |
|---|---|---|
| `tone` | `'ok' \| 'warn' \| 'danger' \| 'idle'` | As Status. |
| `icon` | `IconName` | As Status. |
| `action` | `string` | As Status. |
| `ground` | `'raised'` | As Status. |
| `onAction` | `() => void` |  |
| `onOpen` | `() => void` | As Status. |
| `children` | `ReactNode` | What the background work is doing, in a few words. |

Mount it as `AtelierPaper.StatusPill`.
