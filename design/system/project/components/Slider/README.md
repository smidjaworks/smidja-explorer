A small slider for a value you set by feel, such as thumbnail size.

- 96px wide, in `accent`; with `fill` it takes the width it is given (a form's slider with its value beside it, board 198). The label sits to the left in `mute`. Disabled, the track is in `line`.
- Use only where the exact number does not matter. For a number that matters, use a Field.
- Over a few fixed steps, such as the tile sizes of the browser's toolbar (board 66), it runs over their indices and says the step in words with `valueText`; the keys that step the same value (Ctrl+ and Ctrl−) move it too.

## Props

| Prop         | Type                      | Notes                                                                                                                          |
|--------------|---------------------------|--------------------------------------------------------------------------------------------------------------------------------|
| `label`      | `string`                  | Shown to the left in `mute`.                                                                                                   |
| `aria-label` | `string`                  | Names the slider when it has no label.                                                                                         |
| `value`      | `number`                  | The parent keeps the value: a drag asks for a new one through `onChange`, and the thumb shows it only once the parent sets it. |
| `min`        | `number`                  | Default 0.                                                                                                                     |
| `max`        | `number`                  | Default 100.                                                                                                                   |
| `step`       | `number`                  | A slider over a few steps (tile sizes) runs over their indices, 0 to the count less one, with step 1.                          |
| `valueText`  | `string`                  | The value in words, for a screen reader and the tooltip, such as `320 pixels`.                                                 |
| `title`      | `string`                  | Tooltip; default the value in words.                                                                                           |
| `fill`       | `boolean`                 | Stretches the track over the width it is given, beside its value in a form (board 198), instead of 96px.                       |
| `disabled`   | `boolean`                 | Cannot move now: natively disabled and skipped by Tab, the track in `line`.                                                    |
| `onChange`   | `(value: number) => void` | Called while the thumb is dragged, with the value it asks for.                                                                 |

Mount it as `AtelierPaper.Slider`.
