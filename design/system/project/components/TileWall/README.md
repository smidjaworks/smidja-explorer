A wall of the library's pictures drifting slowly sideways: the home page's ground behind the hero (board 185).

- Rows of GridTiles of one height, `space-2` apart, each row drifting the other way to the one above, a whole turn of a row taking `motion-drift` (120 s): slow enough to read as alive, not as a ticker. The edges fade out.
- Decoration: hidden from a screen reader, never a link, never in the tab order. The page says in words what it shows.
- It ends by itself: 30 s after it is first seen it stays where it is, so a page left open comes to rest. Before that it stops under the pointer and with `still`; with reduced motion it never moves.
- Only pictures of the demo library, whose licences are in the site's credits; never an owner's pictures.

## Props

| Prop     | Type                                                | Notes                                                                                                                                          |
|----------|-----------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------|
| `tiles`  | `{ src?: string; tone?: string; ratio?: number }[]` | The pictures, dealt to the rows in turn; `ratio` is width over height, default 0.75. The site gives 24 to 36 of the demo library's thumbnails. |
| `rows`   | `number`                                            | How many rows. Default 3.                                                                                                                      |
| `height` | `number`                                            | Each tile's height in px. Default 120 (`thumb-md`).                                                                                            |
| `still`  | `boolean`                                           | Holds it where it is: a still board, or a page that asks for less.                                                                             |

Mount it as `AtelierPaper.TileWall`.
