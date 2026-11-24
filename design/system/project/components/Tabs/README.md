The strip of open folders and tools at the top of the window.

- Tabs sit on the `bg` ground. The active tab is a `panel` block with `radius-md` top corners that joins the panel below it; inactive tabs are `mute` text with no fill.
- A close button shows on the active tab and on hover. The strip ends with a "+" button, centred on the tabs' height like everything in the strip.
- A tab centres what it holds: a tab given a minimum width keeps its name, with the close button, in the middle.
- Folders and tools (Review, Tags, Queue, Settings, Models, Capture, Groups, Duplicates) open as tabs alike.
- A folder's tab takes files dragged in from Explorer: while they are over it, it gets a 2px dashed `text` outline inside its edge, like a folder tile or a folder in the tree (board 23).

## Props

| Prop | Type | Notes |
|---|---|---|
| `items` | `(string \| {value, label})[]` | The tabs, left to right. A plain string is both value and label; give values when two tabs may share a title. |
| `value` | `string` | The value of the active tab. Leave out to let it keep its own state. |
| `onChange` | `(value: string) => void` |  |
| `onClose` | `(value: string) => void` | The close button on the active tab. |
| `closeLabel` | `string` | Names the close button. Default `Close tab`. |
| `onNew` | `() => void` | The plus button at the end. |
| `newLabel` | `string` | Names the plus button. Default `New tab`. |
| `aria-label` | `string` | What the tabs are. |

Mount it as `AtelierPaper.Tabs`.
