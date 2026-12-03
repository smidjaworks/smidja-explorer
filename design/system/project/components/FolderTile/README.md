A folder in the grid view.

- 56px tall, `raised`, with the name and what is inside. Folders come before files.
- Selected is a 2px `accent` ring, the same as an image tile. Cut is the `opacity-cut` token, as an image tile's.
- With `onClick` it is a button. Without, it is a plain element, like an image tile: in a grid that takes the clicks and the arrow keys itself, the tab key does not stop on every folder.

## Props

| Prop       | Type         | Notes                                                                                   |
|------------|--------------|-----------------------------------------------------------------------------------------|
| `name`     | `string`     |                                                                                         |
| `count`    | `string`     | What is inside, such as `640 images`.                                                   |
| `selected` | `boolean`    |                                                                                         |
| `title`    | `string`     | Tooltip, such as the full name.                                                         |
| `onClick`  | `() => void` | Makes the tile a button of its own.                                                     |
| `cut`      | `boolean`    | On the clipboard, waiting for paste: the `opacity-cut` token, as an image tile's `cut`. |

Mount it as `AtelierPaper.FolderTile`.
