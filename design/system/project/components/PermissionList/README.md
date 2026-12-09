What an extension asks for: each permission ticked or not, with what it gives or allows, its name in mono.

- Each row: a Checkbox, the label, the line in `mute` under it, the permission's name in mono at the end.
- A write (what the extension may change in the library) carries the pencil in `warn` before its label, so changes stand apart from what is only read.
- A permission an update adds is on `raised` with a `warn` bar and a `New` pill: the update review shows only what changed.
- Ticked by default as the profile says; always given ones are disabled and ticked. `readOnly` shows the grant as checks and crosses.
- Groups in the order: What it is given, What it may change, Where it shows, What it hears.

## Props

| Prop         | Type                                      | Notes                                                                                                                             |
|--------------|-------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------|
| `groups`     | `{title?: string, items: Permission[]}[]` | Grouped: What it is given, What it may change, Where it shows, What it hears.                                                     |
| `items`      | `Permission[]`                            | Ungrouped. A Permission is `{id, label, line?, kind?, granted?, always?, added?}`; `kind` is `give`, `write`, `place` or `event`. |
| `readOnly`   | `boolean`                                 | A check or a cross in place of each Checkbox, for a list to read (the extension's Overview).                                      |
| `onChange`   | `(id: string, granted: boolean) => void`  |                                                                                                                                   |
| `newLabel`   | `string`                                  | The mark of a permission an update adds. Default `New`.                                                                           |
| `aria-label` | `string`                                  |                                                                                                                                   |

Mount it as `AtelierPaper.PermissionList`.
