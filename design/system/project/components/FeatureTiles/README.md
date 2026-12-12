The features of the home page as tiles, each with its words over a picture of the app that may play a small scene (board 240).

- A grid of twelve columns, `space-3` apart: a wide tile (7) and a narrow one (5), then a narrow and a wide one, so four read as one block. Under the medium breakpoint (900px), or `stacked`, one column.
- A tile is `panel` on the page's `bg`, `radius-lg`: FeatureBlock's words at the top, the Figure at the foot, its frame one height in every tile so a row's pictures line up. Everything can be read at once; nothing waits for the scroll or follows it.
- The figure may hold a scene: a few of the app's own parts (a Field, Chips, GridTiles, a Toast) over the screenshot, going through a few steps. The scenes are the page's content, not the system's. Only transform and opacity move, over `motion-lens`, `motion-reveal` and `motion-quick`. One tile plays at a time, once, while it is in view; the pointer or the keyboard's focus on it plays it again.
- `control` holds the PlayButton: it stays at the foot of the view while the tiles are in it, its icon alone under the narrow breakpoint (640px), and stands under the tiles once all have played.
- Under the pointer a light follows it in the tile's rim (`stroke-strong` of `accent`, faded in over `motion-reveal`): the only movement of the tile itself.
- With reduced motion and without script there is no scene, no light and no button: each tile shows its screenshot, cut to the part its words are about.

## Props

| Prop      | Type                                                                                           | Notes                                                                                           |
|-----------|------------------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------|
| `items`   | `{ kicker?: string; title: string; text?: ReactNode; points?: string[]; figure: ReactNode }[]` | The features in order, as FeatureBlock's words, and the Figure under them; two or four of them. |
| `control` | `ReactNode`                                                                                    | The PlayButton of what the tiles play. Leave out where nothing plays.                           |
| `stacked` | `boolean`                                                                                      | One column whatever the width: a narrow board.                                                  |

Mount it as `AtelierPaper.FeatureTiles`.
