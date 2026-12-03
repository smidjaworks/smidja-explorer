One download in a list: its name and sizes, its state in words, a bar while it runs, and pause and resume.

- A `raised` row, `radius-md`. The name in the strong body weight, the sizes in mono, the state as a Status: `idle` while waiting, downloading or checking, `warn` paused, `ok` done, `danger` failed.
- The bar is a Progress under the line, `warn` while paused, with the counts and the time left under it.
- While it downloads the row has Pause; while paused, Resume. One more button may follow, such as `Try again` on a failed check.
- A line under the row says what failed or what comes next; on a failed row it is in `danger`. On the Models tab the body holds the model's description, its licence as a plain LicenceBlock and a level 3 Disclosure for getting the files by hand.
- A mark beside the name, such as `Recommended`, outlined in `line`: what sets the row apart, never its state.
- Inside a raised Card (a purpose on Models, board 99) the row takes `ground: 'panel'`: the `panel` fill on the `raised` card, as a Field's well does.
- The words are the screen's: the row writes no text of its own.

## Props

| Prop          | Type                                                                         | Notes                                                                                                                                   |
|---------------|------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------|
| `name`        | `string`                                                                     | What is downloaded: a model, the GPU pack, a part of it.                                                                                |
| `mark`        | `string`                                                                     | A few words beside the name that set it apart, such as `Recommended`: outlined in `line`, 12px. Never a state: the state is the status. |
| `detail`      | `string`                                                                     | Its sizes in mono type, such as `1.27 GB · 2.5 GB of GPU memory`.                                                                       |
| `state`       | `'waiting' \| 'downloading' \| 'paused' \| 'checking' \| 'done' \| 'failed'` | Sets the colour of the word and the bar. Default `waiting`.                                                                             |
| `status`      | `string`                                                                     | The state in words, beside the name: `Downloading`, `Paused`, `Checking`, `Ready`, `Failed check`.                                      |
| `value`       | `number`                                                                     | How far, from 0 to max; the bar is drawn while downloading, paused or checking.                                                         |
| `max`         | `number`                                                                     | Default 100.                                                                                                                            |
| `progress`    | `string`                                                                     | Under the bar: how many of how many, and how long.                                                                                      |
| `pauseLabel`  | `string`                                                                     | Label of the pause button, shown while downloading.                                                                                     |
| `onPause`     | `() => void`                                                                 |                                                                                                                                         |
| `resumeLabel` | `string`                                                                     | Label of the resume button, shown while paused.                                                                                         |
| `onResume`    | `() => void`                                                                 |                                                                                                                                         |
| `action`      | `string`                                                                     | Label of one more button, such as `Try again` or `Remove`.                                                                              |
| `primary`     | `boolean`                                                                    | Make that button primary, when it is the one thing to do.                                                                               |
| `onAction`    | `() => void`                                                                 |                                                                                                                                         |
| `ground`      | `'panel'`                                                                    | Use on a `raised` surface, such as a purpose's Card on Models (board 99): the `panel` fill, so the row still stands out.                |
| `children`    | `ReactNode`                                                                  | A line under it: what failed, what happens next.                                                                                        |

Mount it as `AtelierPaper.DownloadRow`.
