A coloured dot and a word for the state of a job, a model or a drive.

- An 8px dot in `ok`, `warn`, `danger` or `mute`, always followed by a word in `text` colour.
- One or two words: "Up to date", "Paused", "Failed", "Waiting".

## Props

| Prop | Type | Notes |
|---|---|---|
| `tone` | `'ok' \| 'warn' \| 'danger' \| 'idle'` | Default `idle`. |
| `children` | `ReactNode` | The word. Required: colour never stands alone. |

Mount it as `AtelierPaper.Status`.
