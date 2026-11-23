A folder in the grid view.

- 56px tall, `raised`, with the name and what is inside. Folders come before files.
- Selected is a 2px `accent` ring, the same as an image tile.

## Props

| Prop | Type | Notes |
|---|---|---|
| `name` | `string` |  |
| `count` | `string` | What is inside, such as `640 images`. |
| `selected` | `boolean` |  |
| `title` | `string` | Tooltip, such as the full name. |
| `onClick` | `() => void` |  |

Mount it as `AtelierPaper.FolderTile`.
