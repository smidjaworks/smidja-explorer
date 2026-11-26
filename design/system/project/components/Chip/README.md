A tag, or a filter built from one.

- **Confirmed tag:** `chip` fill, `radius-sm`, 24px tall. A remove button appears where tags can be edited.
- **Suggested tag:** dashed `line` outline, no fill, with the model's confidence in `count` type. Below the review threshold the text is `mute`.
- **Filter on:** `accent` fill, `on-accent` text. **Excluded:** `mute` text, struck through.
- Filled means a person confirmed it; outlined means a model proposed it. Never mix the two.
- **Pressable:** with `onClick` the name and its confidence are one button, with the focus ring, a `raised` fill on hover, and Enter or Space to press it; a suggested chip is confirmed this way in one click. The cross stays a control of its own for the pointer; the chip is one stop for Tab, and Backspace on the press does what the cross does. Delete never does. On a board, `pressable` draws the press without a handler, as `removable` draws the cross.

## Props

| Prop | Type | Notes |
|---|---|---|
| `variant` | `'tag' \| 'suggested' \| 'filter' \| 'excluded'` | Default `tag` (confirmed by a person). |
| `confidence` | `number` | 0 to 100; shown on a suggested tag. |
| `count` | `string \| number` | How many images carry the tag. |
| `muted` | `boolean` | For a suggestion below the review threshold. |
| `onClick` | `() => void` | Makes the name a press: a click, Enter or Space. The cross stays a control of its own for the pointer; the chip is one stop for Tab, and Backspace on the press does what the cross does, Delete does not. |
| `pressLabel` | `string` | Names the press when the name alone does not say what it does. |
| `onRemove` | `() => void` | Adds the remove button. |
| `removeLabel` | `string` | Names the remove button. Default `Remove tag`. |
| `children` | `ReactNode` | The tag name. |

Mount it as `AtelierPaper.Chip`.
