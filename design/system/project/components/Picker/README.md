The look of a button that shows the current choice. To open a Menu from it, use MenuButton with a `value`.

- A `raised` well, 32px tall, with a chevron at the right.
- It shows the choice in words. Use SegmentedControl when there are four choices or fewer and room to show them all.
- Round A: a Picker that opens a Menu is a MenuButton; a Picker alone is for what opens something else, such as a folder dialog.

## Props

| Prop | Type | Notes |
|---|---|---|
| `value` | `string` | The current choice. |
| `label` | `string` | Shown before the value in `mute`, such as `Sort`. |
| `fill` | `boolean` | Stretch to the width of the container. |
| `size` | `'md' \| 'lg'` | 32 or 40px tall. |
| `mono` | `boolean` | Set the value in mono type, for paths. |
| `expanded` | `boolean` | What it opens is open: `aria-expanded`. |
| `onClick` | `() => void` | Opens what it chooses from. |

Mount it as `AtelierPaper.Picker`.
