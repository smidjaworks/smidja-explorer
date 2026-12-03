What a panel shows when it has nothing to list.

- Centred on a `raised` well: one line in `title` type saying what is the case, one `mute` line saying what to do, and at most one small quiet button.
- No illustration and no icon.

## Props

| Prop       | Type         | Notes                                     |
|------------|--------------|-------------------------------------------|
| `title`    | `string`     | What is the case.                         |
| `children` | `ReactNode`  | What to do about it.                      |
| `action`   | `string`     | Label of the one button.                  |
| `icon`     | `IconName`   | Optional icon above the title.            |
| `plain`    | `boolean`    | No fill, when it already sits on a panel. |
| `onAction` | `() => void` |                                           |

Mount it as `AtelierPaper.EmptyState`.
