A choice between two to four values, drawn as one track of segments.

- A radio group (board 167): the track is `radiogroup` named by `aria-label`, each segment a `radio` with `aria-checked`. One Tab stop, the chosen segment (the first that can be chosen when none is); Left and Up, Right and Down move and choose at once, past a disabled choice and round the ends; Home and End go to the first and last.
- The chosen segment is the `chip` fill and 600 on the `raised` track; a disabled one is greyed and skipped by the arrows, with `title` saying why.
- `fill` stretches it to its container, the segments equal. More than four choices are a MenuButton.

## Props

| Prop           | Type                                              | Notes                                                                                                                                                                                                                                                               |
|----------------|---------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `options`      | `string[] \| {value, label, disabled?, title?}[]` | Two to four choices. A comma-separated string also works. `title` is a choice's tooltip: its key where it has one (View: Grid (Ctrl 1), board 157), or for a choice that cannot be made now, `disabled` and greyed, why (Meaning without the text model, board 96). |
| `value`        | `string`                                          | Chosen value. Leave out to let it keep its own state.                                                                                                                                                                                                               |
| `defaultValue` | `string`                                          | First option if left out.                                                                                                                                                                                                                                           |
| `onChange`     | `(value: string) => void`                         |                                                                                                                                                                                                                                                                     |
| `fill`         | `boolean`                                         | Stretch to the width of the container, segments equal.                                                                                                                                                                                                              |
| `aria-label`   | `string`                                          | What is being chosen: it names the radio group.                                                                                                                                                                                                                     |

Mount it as `AtelierPaper.SegmentedControl`.
