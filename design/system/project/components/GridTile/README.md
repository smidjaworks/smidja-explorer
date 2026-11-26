One image or file in the grid.

- The image fills the tile with `radius-sm` to `radius-md` corners. No border, no caption by default.
- **Hover:** 2px `line` ring. **Selected:** 3px `accent` ring outside the tile. **Keyboard focus:** 2px `panel` gap, then a 2px `accent` ring.
- **Loading:** a flat `raised` tile of the image's shape. **Cannot be read:** `raised` with a `line` edge and the words "No preview".
- **A file that is not an image:** a flat `raised` tile with the system's icon of its type centred (40% of the tile's width, 16 to 96 px) and the type in mono under it. Without an icon, the type alone.
- **Cut:** 45% opacity until pasted. A format badge (GIF, video length, page count) sits bottom left on a `panel` fill.

## Props

| Prop | Type | Notes |
|---|---|---|
| `src` | `string` | The thumbnail. Without one the tile is a flat placeholder. |
| `alt` | `string` |  |
| `state` | `'default' \| 'hover' \| 'selected' \| 'focus' \| 'loading' \| 'error' \| 'cut'` |  |
| `ratio` | `string` | CSS aspect ratio of the image. Default `3 / 4`. |
| `badge` | `string` | Format badge, bottom left: GIF, a video length, a page count. |
| `label` | `string \| ReactNode` | Caption under the tile; off in the default grid. A Marked marks the words a search matched. |
| `tone` | `string` | Placeholder colour for mockups. |
| `height` | `number` | Fixed height in px, for justified rows; replaces `ratio`. |
| `kind` | `string` | For a file that is not an image: its type, shown in place of a picture. |
| `icon` | `string` | For a file that is not an image: the system's icon of its type, centred above the type. |
| `onIconError` | `() => void` | The icon did not load; the tile keeps the type alone. |
| `name` | `string` | File name under the tile, in `text` colour. |
| `reason` | `string` | For `error`: why. Default `No preview`. |
| `title` | `string` | Tooltip, such as the full name. |
| `onDblClick` | `() => void` | Opens the file. |
| `onPictureError` | `() => void` | The picture did not load. |
| `children` | `ReactNode` | Overlay inside the image box. |

Mount it as `AtelierPaper.GridTile`.
