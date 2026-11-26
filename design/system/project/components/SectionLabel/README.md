The label over a group of a sidebar or a panel; with a fold, the button that hides and shows the group.

- The title in the `label` type and `mute`. It is a second-level heading.
- With a fold, the smallest plain icon button comes before the title: a chevron down while the group is open, right while it is folded. It carries `aria-expanded` and is named by what a press does.
- The label folds nothing itself: the screen draws the group's rows only while it is open, and keeps the fold.
- Use GroupHeader for the heading of a group of items in a grid or a list, and Disclosure for a section of a panel in the `title` type.

## Props

| Prop | Type | Notes |
|---|---|---|
| `title` | `string` | The name of the group, in the `label` type. |
| `open` | `boolean` | With it, or with `onToggle` or `defaultOpen`, the label has the button that folds the group. Leave out to let it keep its own state. |
| `defaultOpen` | `boolean` | Open at first, keeping its own state. |
| `onToggle` | `(open: boolean) => void` | Called with the new state when the button is pressed. |
| `toggleLabel` | `string` | Names the button: what a press does, such as `Hide sites`. Default `Hide` or `Show` and the title. |

Mount it as `AtelierPaper.SectionLabel`.
