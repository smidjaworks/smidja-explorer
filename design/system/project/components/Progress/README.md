How far a background job has got.

- A 6px `chip` track with an `accent` fill, 3px corners, and one line underneath saying what is being done and how many of how many.
- A paused job turns the fill and the line `warn` and says why it paused.
- Never a spinner alone: if the total is unknown, say what is happening in words.

## Props

| Prop         | Type                 | Notes                                                                                                    |
|--------------|----------------------|----------------------------------------------------------------------------------------------------------|
| `value`      | `number`             | How far, from 0 to `max`. Leave out when the length is not known: the bar moves to say the work goes on. |
| `max`        | `number`             | Default 100.                                                                                             |
| `tone`       | `'accent' \| 'warn'` | `warn` for a paused job.                                                                                 |
| `label`      | `string`             | What is being done, and how many of how many.                                                            |
| `aria-label` | `string`             | Names the bar when it has no label.                                                                      |

Mount it as `AtelierPaper.Progress`.
