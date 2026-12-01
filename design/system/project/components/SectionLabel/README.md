Kept name: a Heading at level 3. New screens use `Heading level={3}`.

- Merged into Heading (round A, item 15). It draws exactly a level 3 Heading, fold included.
- The fold is now the chevron and the title as one button, the same as every other fold; before, it was a separate icon button.

## Props

| Prop | Type | Notes |
|---|---|---|
| `title` | `string` | The name of the group. |
| `open` | `boolean` | As Heading. |
| `defaultOpen` | `boolean` | As Heading. |
| `onToggle` | `(open: boolean) => void` | As Heading. |
| `toggleLabel` | `string` | As Heading. |

Mount it as `AtelierPaper.SectionLabel`.
