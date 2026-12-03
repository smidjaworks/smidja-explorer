Facts side by side, each in a raised box: a label over its value.

- Each fact: `raised` fill, `radius-md`, `space-2` by `space-3` padding, the label over the value `space-half` apart, an optional note under it in `mute`.
- Laid out as a grid with `space-2` between the boxes: at most `columns` columns, none narrower than `column-xs`, or as many as fit at `column-xs`.
- It is a description list (`dl`): each label a `dt`, its value a `dd`.
- Replaces `queue__fact` and `lookalikes__fact`, which drew the same box twice, once with a flush heading and once without (board 100).

## Props

| Prop      | Type                                    | Notes                                                                                                                                                                                                                                  |
|-----------|-----------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `items`   | `{label, value, note?, mono?, tone?}[]` | The facts, in order: a label in the `label` style over the value; `note` a line under it in `mute`; `mono` for a number; `tone` (`ok`, `warn`, `danger`) for a value that is a result in words.                                        |
| `columns` | `number`                                | At most this many columns, such as the Queue's four: as many when they fit, fewer where a column would be narrower than `column-xs`, so a narrow window needs no rule of its own. Default: as many as fit at `column-xs` (160px) each. |

Mount it as `AtelierPaper.Facts`.
