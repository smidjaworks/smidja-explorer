A row of tiles of one height that scrolls sideways: the viewer's strip of the folder's files, a sequence's strip and its film (board 167). The one shown is chosen and kept in view.

- Each tile is a button around a GridTile `thumb-sm` (54px) wide, `space-1` apart whatever the Spacing in the grids, as tiles this small need less between them; the strip keeps `space-1` of room around the tiles, reaching out over its panel's padding, so nothing cuts the edge or the focus ring; the one shown is a selected GridTile (the 3px `accent` edge) and `aria-current`, and it is scrolled into view whenever it changes, the strip scrolling and nothing around it.
- Left and Right from a tile show the one before or after and move the focus with it; their keys stay in the strip, so the viewer's own Left and Right do not run twice. A click shows the tile. Each button is named by the file's name.
- The tiles take a caption (a step's role) or a dashed edge (a step only offered) from the screen, through GridTile; the strip draws nothing of its own on them.
- `centred` centres a short strip, as the viewer's; a sequence's strip starts at the left.
- One pattern, one component: the viewer's strip, a sequence's strip and film are this, never a row drawn by hand.

## Props

| Prop         | Type                                       | Notes                                                                                                                                                                                    |
|--------------|--------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `items`      | `T[]`                                      | The tiles in their order. On a board, GridTile props each (`src`, `tone`, `height`, `label`, `suggested`; `name` or `alt` names the button); in the app any item, drawn by `renderTile`. |
| `current`    | `number`                                   | The index of the item shown: chosen (a selected GridTile) and kept in view. Leave out to let it keep its own (`defaultCurrent`).                                                         |
| `renderTile` | `(item: T, current: boolean) => ReactNode` | The tile of an item, a GridTile at the strip's one height: selected when current, with a caption or dashed (`suggested`) as its screen says, such as a sequence's step and its role.     |
| `onShow`     | `(index: number) => void`                  | A click, or Left and Right from a tile: show this item.                                                                                                                                  |
| `centred`    | `boolean`                                  | Centre the tiles when they take less than the width, as the viewer's strip does.                                                                                                         |
| `aria-label` | `string`                                   | What the strip shows: `Files in this folder`, `Steps of this sequence`.                                                                                                                  |

Mount it as `AtelierPaper.Strip`.
