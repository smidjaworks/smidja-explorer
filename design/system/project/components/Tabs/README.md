The strip of open folders and tools at the top of the window.

- Tabs sit on the `bg` ground. The active tab is a `panel` block with `radius-md` top corners that joins the panel below it; inactive tabs are `mute` text with no fill.
- Every tab has its close button. It shows on the active tab, on a tab under the pointer and on a tab that holds the keyboard focus; elsewhere it is hidden but keeps its room, so no tab moves or widens when it appears (board 67). The strip ends with a "+" button, centred on the tabs' height like everything in the strip.
- A middle click anywhere on a tab closes it, the active one or another, as the close button does; its press does not start the browser's scroll.
- A tab under the pointer takes `text` for its name; it gets no fill, so only the active tab is a block.
- Keyboard: Tab moves from a tab's name to its close button; the focus ring is the system's.
- A tab centres what it holds: a tab given a minimum width keeps its name, with the close button, in the middle.
- Folders and tools (Review, Tags, Queue, Settings, Models, Groups, Duplicates) open as tabs alike.
- A folder's tab takes files dragged in from Explorer: while they are over it, it gets a 2px dashed `text` outline inside its edge, like a folder tile or a folder in the tree (board 23).

## Props

| Prop | Type | Notes |
|---|---|---|
| `items` | `(string \| {value, label, hovered?, focused?, over?})[]` | The tabs, left to right. A plain string is both value and label; give values when two tabs may share a title. `hovered` and `focused` draw a tab under the pointer or with the keyboard focus, for a still board. `over` draws the tab as a DropTarget with files held over it (board 23); in the app the drag sets it. |
| `value` | `string` | The value of the active tab. Leave out to let it keep its own state. |
| `onChange` | `(value: string) => void` |  |
| `onClose` | `(value: string) => void` | The close button of a tab, and a middle click on it. |
| `closeLabel` | `string` | Names the close button. Default `Close tab`. |
| `onNew` | `() => void` | The plus button at the end. |
| `newLabel` | `string` | Names the plus button. Default `New tab`. |
| `aria-label` | `string` | What the tabs are. |

Mount it as `AtelierPaper.Tabs`.
