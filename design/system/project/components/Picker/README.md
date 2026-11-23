A button that shows the current choice and opens a Menu with the others.

- A `raised` well, 32px tall, with a chevron at the right.
- It shows the choice in words. Use SegmentedControl when there are four choices or fewer and room to show them all.

## Props

| Prop | Type | Notes |
|---|---|---|
| `value` | `string` | The current choice. |
| `label` | `string` | Shown before the value in `mute`, such as `Sort`. |
| `fill` | `boolean` | Stretch to the width of the container. |
| `size` | `'md' \| 'lg'` | 32 or 40px tall. |
| `mono` | `boolean` | Set the value in mono type, for paths. |
| `onClick` | `() => void` | Opens the Menu with the choices. |

Mount it as `AtelierPaper.Picker`.
