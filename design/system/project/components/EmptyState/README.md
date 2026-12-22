What a panel shows when it has nothing to list.

- Centred on a `raised` well: one line in `title` type saying what is the case, one `mute` line saying what to do, and at most one small quiet button.
- No illustration. An `icon`, when there is one, is of the system's set and the tab's or the thing's own.

## Props

| Prop          | Type                                                      | Notes                                                                                                                                                         |
|---------------|-----------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `title`       | `string`                                                  | What is the case.                                                                                                                                             |
| `children`    | `ReactNode`                                               | What to do about it.                                                                                                                                          |
| `action`      | `string`                                                  | Label of the one button.                                                                                                                                      |
| `icon`        | `IconName`                                                | Optional icon above the title.                                                                                                                                |
| `plain`       | `boolean`                                                 | No fill, when it already sits on a panel.                                                                                                                     |
| `onAction`    | `() => void`                                              |                                                                                                                                                               |
| `actionState` | `{ disabled?: boolean; reason?: string; busy?: boolean }` | The button disabled, with its reason (Button `reason`), or busy while its press is under way (Button `busy`), as an extension's action item asks (board 198). |

Mount it as `AtelierPaper.EmptyState`.
