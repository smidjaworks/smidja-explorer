A choice between two to four views of the same content.

- `raised` track, 2px padding, `radius-md`. The chosen segment is `chip`, 600 weight; the others are `mute` text.
- Use for view modes and sort orders. Not for navigation between screens (use tabs) and not for on/off (use a switch).

## Props

| Prop           | Type                                              | Notes                                                                                                                                                                                                                                                               |
|----------------|---------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `options`      | `string[] \| {value, label, disabled?, title?}[]` | Two to four choices. A comma-separated string also works. `title` is a choice's tooltip: its key where it has one (View: Grid (Ctrl 1), board 157), or for a choice that cannot be made now, `disabled` and greyed, why (Meaning without the text model, board 96). |
| `value`        | `string`                                          | Chosen value. Leave out to let it keep its own state.                                                                                                                                                                                                               |
| `defaultValue` | `string`                                          | First option if left out.                                                                                                                                                                                                                                           |
| `onChange`     | `(value: string) => void`                         |                                                                                                                                                                                                                                                                     |
| `fill`         | `boolean`                                         | Stretch to the width of the container, segments equal.                                                                                                                                                                                                              |
| `aria-label`   | `string`                                          | What is being chosen.                                                                                                                                                                                                                                               |

Mount it as `AtelierPaper.SegmentedControl`.
