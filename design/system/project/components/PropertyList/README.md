Labels and their values, one pair to a row: the facts of a file, the metadata it carries.

- A `dl`. The label column is 96px wide, in `mute`; the value wraps anywhere and can be selected.
- A value in mono type is shown as written: paths, text read from a file.
- A long value can stop after a few lines, with a plain button under it that shows the rest.

## Props

| Prop        | Type                              | Notes                                                                                                                       |
|-------------|-----------------------------------|-----------------------------------------------------------------------------------------------------------------------------|
| `items`     | `{label, value, mono?, clamp?}[]` | The rows. `mono` sets the value in mono type, for paths and raw text; `clamp` shows at most that many lines, then a button. |
| `moreLabel` | `string`                          | Label of the button under a clamped value. Default `Show all`.                                                              |

Mount it as `AtelierPaper.PropertyList`.
