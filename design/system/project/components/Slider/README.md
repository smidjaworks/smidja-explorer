A small slider for a value you set by feel, such as thumbnail size.

- 96px wide, in `accent`. The label sits to the left in `mute`.
- Use only where the exact number does not matter. For a number that matters, use a Field.
- Over a few fixed steps, such as the tile sizes of the browser's toolbar (board 66), it runs over their indices and says the step in words with `valueText`; the keys that step the same value (Ctrl+ and Ctrl−) move it too.

## Props

| Prop         | Type                      | Notes                                                                                                 |
|--------------|---------------------------|-------------------------------------------------------------------------------------------------------|
| `label`      | `string`                  | Shown to the left in `mute`.                                                                          |
| `aria-label` | `string`                  | Names the slider when it has no label.                                                                |
| `value`      | `number`                  | With `onChange` it is controlled; without, it is the starting value.                                  |
| `min`        | `number`                  | Default 0.                                                                                            |
| `max`        | `number`                  | Default 100.                                                                                          |
| `step`       | `number`                  | A slider over a few steps (tile sizes) runs over their indices, 0 to the count less one, with step 1. |
| `valueText`  | `string`                  | The value in words, for a screen reader and the tooltip, such as `320 pixels`.                        |
| `title`      | `string`                  | Tooltip; default the value in words.                                                                  |
| `onChange`   | `(value: number) => void` |                                                                                                       |

Mount it as `AtelierPaper.Slider`.
