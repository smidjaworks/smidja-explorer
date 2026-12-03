A line of text with the words a search matched marked: a tile's caption, a cell of the details view.

- The marked words sit on a `mark` fill with 2px corners and take the `text` colour; the rest keeps the colour of where it sits.
- Pass it where a GridTile takes its `label` or a ListRow cell its `text`.
- It takes text and ranges, never markup: the text is shown as it is, so nothing in it can become HTML.
- Ranges are offsets into the text as the script counts them. Overlapping ranges are joined; ranges out of the text are cut to it; empty ones are dropped.

## Props

| Prop    | Type             | Notes                                                                                                                                                                                            |
|---------|------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `text`  | `string`         | The line of text, shown as it is.                                                                                                                                                                |
| `marks` | `{start, end}[]` | The ranges to mark, as offsets into `text` (from `start` up to but not including `end`). Ranges that overlap or touch are joined; out of range they are cut to the text; empty ones are dropped. |

Mount it as `AtelierPaper.Marked`.
