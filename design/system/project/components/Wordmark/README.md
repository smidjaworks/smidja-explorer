The app's name and mark, wherever the product names itself: the site's bar and foot, the guide's head, About.

- Every place the name lands is this component, so choosing the name and icon is one change (the owner has not chosen them yet).
- `placeholder`: a dashed `mute` square for the mark and a dashed underline under the name. Never a made-up logo or name in a design.
- The name is in `text`, 600; the mark is the app icon in its own colours, the one place the chrome shows a colour that is not an image's.

## Props

| Prop          | Type           | Notes                                                                                                                                          |
|---------------|----------------|------------------------------------------------------------------------------------------------------------------------------------------------|
| `name`        | `string`       | The product's name. Until it is chosen, `App name`.                                                                                            |
| `mark`        | `ReactNode`    | The icon beside the name, 24px (40px at `lg`).                                                                                                 |
| `placeholder` | `boolean`      | The name and the icon are not chosen: the mark is a dashed empty square and the name has a dashed underline, so nobody takes it for the brand. |
| `size`        | `'sm' \| 'lg'` | `sm` (default): `title` type, in the site's bar and the guide's head. `lg`: `display` type, the home page and About.                           |
| `title`       | `string`       | Tooltip.                                                                                                                                       |

Mount it as `AtelierPaper.Wordmark`.
