A tag, or a filter built from one.

- **Confirmed tag:** `chip` fill, `radius-sm`, 24px tall. A remove button appears where tags can be edited.
- **Suggested tag:** dashed `line` outline, no fill, with the model's confidence in `count` type. Below the review threshold the text is `mute`.
- **Filter on:** `accent` fill, `on-accent` text. **Excluded:** `mute` text, struck through.
- Filled means a person confirmed it; outlined means a model proposed it. Never mix the two.

## Props

| Prop | Type | Notes |
|---|---|---|
| `variant` | `'tag' \| 'suggested' \| 'filter' \| 'excluded'` | Default `tag` (confirmed by a person). |
| `confidence` | `number` | 0 to 100; shown on a suggested tag. |
| `count` | `string \| number` | How many images carry the tag. |
| `muted` | `boolean` | For a suggestion below the review threshold. |
| `onRemove` | `() => void` | Adds the remove button. |
| `removeLabel` | `string` | Names the remove button. Default `Remove tag`. |
| `children` | `ReactNode` | The tag name. |

Mount it as `AtelierPaper.Chip`.
