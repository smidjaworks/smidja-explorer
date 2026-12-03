One image or file in the grid.

- The image fills the tile with `radius-sm` to `radius-md` corners. No border, no caption by default.
- **Hover:** 2px `line` ring. **Selected:** 3px `accent` ring outside the tile. **Keyboard focus:** 2px `panel` gap, then a 2px `accent` ring.
- **Loading:** a flat `raised` tile of the image's shape. **Cannot be read:** `raised` with a `line` edge and the words "No preview".
- **A file that is not an image:** a flat `raised` tile with the system's icon of its type centred (40% of the tile's width, 16 to 96 px) and the type in mono under it. Without an icon, the type alone.
- **Cut:** 45% opacity until pasted, its colour kept: it is still there, on the clipboard.
- **Gone:** the file or folder is no longer there or cannot be reached: moved to the recycle bin, not found, its drive not connected. The picture turns grey under a 60% `panel` veil, the tile gets a 1px dashed `mute` edge inside, and the name turns `mute`. Where there is room, `reason` says where it went at the top left on a `panel` fill ("In the recycle bin", "Not connected"); in a small grid the screen's banner says it once. It replaces "cut" for files that are gone (board 51, board 8), and the screen does not dim the tile's card a second time.
- A format badge (GIF, video length, page count) sits bottom left on a `panel` fill.
- **Corner control:** one small control sits bottom right, such as the favourites heart: the smallest plain icon Button with `pressed`, on a `panel` fill with a `line` edge. It shows while the pointer is over the tile or the focus is in it, and always with `cornerShown` (a favourite's filled heart). A press on it stays in it: it neither selects nor opens the file.
- **The tile's action:** Find similar, the smallest plain icon Button with the `find-similar` icon, sits left of the corner control in the same corner, 4px apart, on the same `panel` fill with a `line` edge. It shows only while the pointer is over the tile or the focus is in it, never by `cornerShown`: a favourite at rest shows its heart alone, and the heart never moves. Tab from the focused tile reaches Find similar, then the heart. Every grid and row of pictures gives it, the same button with the same tooltip ("Find similar (Shift+S)"); where the image similarity model is not in use, or the file is not read by it yet, it is drawn disabled with the reason as its tooltip.

## Props

| Prop | Type | Notes |
|---|---|---|
| `src` | `string` | The thumbnail. Without one the tile is a flat placeholder. |
| `alt` | `string` |  |
| `state` | `'default' \| 'hover' \| 'selected' \| 'focus' \| 'loading' \| 'error' \| 'cut' \| 'gone'` | `cut`: on the clipboard, waiting for paste. `gone`: the file or folder is no longer there or cannot be reached: in the recycle bin, not found, its drive not connected. |
| `ratio` | `string` | CSS aspect ratio of the image. Default `3 / 4`. |
| `badge` | `string` | Format badge, bottom left: GIF, a video length, a page count. |
| `medium` | `string` | The medium's group as a MediumBadge, top right: `Photo`, `Art`, `AI-generated`, `Screenshot`. |
| `mediumState` | `'confirmed' \| 'suggested'` | Filled when confirmed, dashed when only suggested. |
| `mediumStateLabel` | `string` | The state in words, for the badge's tooltip. |
| `mediumTitle` | `string` | The badge's tooltip in full, such as `Art: sketch, suggested`; default the medium and the state. |
| `label` | `string \| ReactNode` | Caption under the tile; off in the default grid. A Marked marks the words a search matched. |
| `tone` | `string` | Placeholder colour for mockups. |
| `height` | `number` | Fixed height in px, for justified rows; replaces `ratio`. |
| `kind` | `string` | For a file that is not an image: its type, shown in place of a picture. |
| `icon` | `string` | For a file that is not an image: the system's icon of its type, centred above the type. |
| `onIconError` | `() => void` | The icon did not load; the tile keeps the type alone. |
| `name` | `string` | File name under the tile, in `text` colour. |
| `reason` | `string` | For `error`: why; default `No preview`. For `gone`: where it went, in a few words at the top left, such as `In the recycle bin` or `Not connected`; none when left out. |
| `title` | `string` | Tooltip, such as the full name. |
| `onDblClick` | `() => void` | Opens the file. |
| `onPictureError` | `() => void` | The picture did not load. |
| `children` | `ReactNode` | Overlay inside the image box. |
| `corner` | `ReactNode` | One control in the bottom-right corner of the image box, such as the favourites heart: a small plain icon Button with `pressed`. Shown while the pointer is over the tile or the focus is in it; presses, clicks, double clicks and Enter or Space on it stay in it, so they neither select nor open the file. |
| `cornerShown` | `boolean` | Keep the corner control shown without the pointer, such as the filled heart of a favourite. |
| `action` | `ReactNode` | The tile's own action, left of the corner control in the same corner: Find similar, the smallest plain icon Button with the `find-similar` icon. Shown only while the pointer is over the tile or the focus is in it, never by `cornerShown`; its presses stay in it, as the corner's do. |
| `turn` | `0 \| 90 \| 180 \| 270` | The owner's turn of the picture (ADR 0042), in degrees clockwise: the thumbnail is drawn turned, a quarter turn fitted to the tile's box; the thumbnail itself is not made again. |

Mount it as `AtelierPaper.GridTile`.
