A small slider for a value you set by feel, such as thumbnail size.

- 96px wide, in `accent`. The label sits to the left in `mute`.
- Use only where the exact number does not matter. For a number that matters, use a Field.

## Props

| Prop | Type | Notes |
|---|---|---|
| `label` | `string` | Shown to the left in `mute`. |
| `aria-label` | `string` | Names the slider when it has no label. |
| `value` | `number` | With `onChange` it is controlled; without, it is the starting value. |
| `min` | `number` | Default 0. |
| `max` | `number` | Default 100. |
| `step` | `number` |  |
| `onChange` | `(value: number) => void` |  |

Mount it as `AtelierPaper.Slider`.
