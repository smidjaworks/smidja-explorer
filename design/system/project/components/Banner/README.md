A message that belongs to one panel and stays until dealt with.

- `raised` fill, `radius-md`, inside the panel it concerns: text left, one small quiet button right.
- A warning or failure adds a 3px bar on the left edge in `warn` or `danger`. The text itself stays `text` colour.
- Say what happened and what still works; the button says the way out.

## Props

| Prop       | Type                           | Notes                                                    |
|------------|--------------------------------|----------------------------------------------------------|
| `tone`     | `'info' \| 'warn' \| 'danger'` | Default `info`.                                          |
| `action`   | `string`                       | Label of the one button.                                 |
| `title`    | `string`                       | Optional bold lead-in.                                   |
| `primary`  | `boolean`                      | Make the button primary, when it is the one thing to do. |
| `onAction` | `() => void`                   |                                                          |
| `children` | `ReactNode`                    | What happened and what still works.                      |

Mount it as `AtelierPaper.Banner`.
