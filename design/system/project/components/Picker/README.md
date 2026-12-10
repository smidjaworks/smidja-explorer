The look of a button that shows the current choice. To open a Menu from it, use MenuButton with a `value`.

- A `raised` well, 32px tall, with a chevron at the right.
- Round 4: it never grows past its container: a long value (a path, a model's name) is cut with an ellipsis, the label and the chevron stay, and the tooltip gives the value whole. A screen does not restyle it for that.
- It shows the choice in words. Use SegmentedControl when there are four choices or fewer and room to show them all.
- Round A: a Picker that opens a Menu is a MenuButton; a Picker alone is for what opens something else, such as a folder dialog.
- An extension's folder or file field is a Field whose `control` is a fill Picker: the path in mono once chosen, the `placeholder` in `mute` before; it opens the Chooser in a Dialog (board 205).

## Props

| Prop          | Type           | Notes                                                                                                                                                                                                         |
|---------------|----------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `value`       | `string`       | The current choice.                                                                                                                                                                                           |
| `label`       | `string`       | Shown before the value in `mute`, such as `Sort`.                                                                                                                                                             |
| `fill`        | `boolean`      | Stretch to the width of the container.                                                                                                                                                                        |
| `size`        | `'md' \| 'lg'` | 32 or 40px tall.                                                                                                                                                                                              |
| `mono`        | `boolean`      | Set the value in mono type, for paths.                                                                                                                                                                        |
| `expanded`    | `boolean`      | It opens a menu, and whether that is open: `aria-haspopup="menu"` and `aria-expanded`. Leave out for a chooser that opens a dialog (a form's folder or file field, the folder dialog), which carries neither. |
| `title`       | `string`       | Tooltip. Default the value, so a value cut with an ellipsis can be read whole.                                                                                                                                |
| `disabled`    | `boolean`      | Nothing to open now, such as a form's field the extension turned off or a chooser the place lacks: natively disabled, its value and chevron in `mute`.                                                        |
| `placeholder` | `string`       | Said in `mute` while there is no value, never in mono: `Choose a folder`, an extension's folder or file field not yet filled (board 205).                                                                     |
| `onClick`     | `() => void`   | Opens what it chooses from.                                                                                                                                                                                   |

Mount it as `AtelierPaper.Picker`.
