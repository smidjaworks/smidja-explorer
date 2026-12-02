One kind of background work on the Queue: what it is, its state as a Status, how far, what it does now, and its own buttons.

- A `raised` card, `radius-md`, like a DownloadRow: the name in the strong body weight, a few words in `mute` beside it, the buttons at the right.
- Under the name the state as a Status: `ok` working, `idle` waiting or up to date, `warn` held by the machine, `warn` with the pause icon when paused by the owner, `danger` with the alert icon when it failed. The Status's detail says since or until when; the count sits at the right in count type.
- A bar while there is a total and the work is not idle or failed: `accent` while it works, `warn` while it waits, is held or is paused.
- Paused by the owner and failed stand out with a 3px bar at the left, `warn` or `danger`; the words still say why.
- At most three small buttons, the card's own: Pause, Resume now, the failed count. The Queue's one primary button is in its summary; a card's button is primary only while it is the one thing to do.
- The words are the screen's: the card writes no text of its own.
- Round 4: its actions are UiActions, the shape Toast takes too.

## Props

| Prop | Type | Notes |
|---|---|---|
| `name` | `string` | The kind of work in words: `Thumbnails and embedded metadata`, `Tags with PixAI tagger v0.9`. |
| `detail` | `string` | A few words beside the name, in `mute`, such as the role a model holds. |
| `state` | `'working' \| 'waiting' \| 'held' \| 'paused' \| 'failed' \| 'idle'` | Sets the Status's tone and icon and the bar's tone. Default `idle`. |
| `status` | `string` | The state in words: `Working`, `Waiting for image similarity`, `Held: another program is using the graphics card`, `Paused by you`, `Up to date`. |
| `reason` | `string` | The Status's detail, in `mute`: since when, or until when. |
| `count` | `string` | At the right in count type: `380 of 2,410`, `Last finished 12:40`. |
| `value` | `number` | How far, from 0 to max; the bar is drawn while it has both and is not idle or failed. |
| `max` | `number` |  |
| `now` | `string` | What the work is doing now, in `mute`: the folder, the batch. |
| `actions` | `UiAction[]` | Its own buttons at the right of the name, small: `Pause`, `Resume now`, `9 failed`. At most three, each `{label, onClick, variant?, icon?}` (UiAction, as Toast's); `variant` as Button, default `quiet`. |
| `children` | `ReactNode` | A line under it: what failed, what happens next; on a failed card in `danger`. |

Mount it as `AtelierPaper.JobCard`.
