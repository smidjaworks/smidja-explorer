The address bar: the path of the current folder, each part a button.

- A `raised` well, 32px tall. The last part is the current folder, in `text` colour and semibold.
- The badge says whether the folder is in the library. Clicking the empty part of the well turns it into a Field for typing a path.

## Props

| Prop         | Type                      | Notes                                                                 |
|--------------|---------------------------|-----------------------------------------------------------------------|
| `items`      | `string[]`                | The path, from the drive to the current folder.                       |
| `badge`      | `string`                  | Short word at the right: `Library` when the folder is in the library. |
| `aria-label` | `string`                  | Names the landmark. Default `Folder path`.                            |
| `onNavigate` | `(index: number) => void` |                                                                       |

Mount it as `AtelierPaper.Breadcrumbs`.
