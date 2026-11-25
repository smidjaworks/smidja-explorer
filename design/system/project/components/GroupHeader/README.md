The heading over a group of items in a grid or a list.

- The name in the strong body weight, a count Badge, and the `line` divider under them. A note may sit at the right in `mute`.
- With `sticky` it stays at the top of the panel while its group is scrolled. With `onClick` the whole header is a button.
- The same header is a row between the rows of a list.

## Props

| Prop | Type | Notes |
|---|---|---|
| `name` | `string` | The name of the group, in the strong body weight. |
| `count` | `string \| number` | How many items it holds, as a count Badge. |
| `note` | `string` | Short text at the right, in `mute`. |
| `sticky` | `boolean` | Stays at the top of the scrolling panel while its group is scrolled; `panel` ground. |
| `title` | `string` | Tooltip. |
| `onClick` | `() => void` | Makes the whole header a button, such as one that selects the group's items. |

Mount it as `AtelierPaper.GroupHeader`.
