The strip of open folders and tools at the top of the window.

- Tabs sit on the `bg` ground. The active tab is a `panel` block with `radius-md` top corners that joins the panel below it; inactive tabs are `mute` text with no fill.
- A close button shows on the active tab and on hover. The strip ends with a "+" button.
- Folders and tools (Review, Tags, Queue, Settings, Models, Capture, Groups, Duplicates) open as tabs alike.

## Props

| Prop | Type | Notes |
|---|---|---|
| `items` | `string[]` | Tab titles, left to right. |
| `value` | `string` | The active tab. Leave out to let it keep its own state. |
| `onChange` | `(title: string) => void` |  |
| `onClose` | `(title: string) => void` | The close button on the active tab. |
| `onNew` | `() => void` | The plus button at the end. |

Mount it as `AtelierPaper.Tabs`.
