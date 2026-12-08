The terms of a download, shown before it starts and in About › Licences: the licence's name, a plain line, the source, and the text.

- A `raised` block, `radius-md`. The name in the strong body weight, the licence's ID in a `chip` in mono beside it.
- Under it the plain line in `mute`, then the source in mono: repository and commit.
- A licence that is non-commercial or not clear carries a note in `warn`, in words. Once accepted, the date in `ok`.
- Plain buttons for the text and the model card. The text opens under the block, in mono on the `panel` ground, scrolling after 200px; it can be focused and read with the keys. The button that shows the text is a Button with `expanded` (`aria-expanded`), `true` while the text is open.
- Plain: no ground and no padding, inside a raised row such as a model's DownloadRow.
- The words are the screen's: the block writes no text of its own.

## Props

| Prop        | Type         | Notes                                                                                                                                                          |
|-------------|--------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `name`      | `string`     | What the licence covers: a model, the runtime, a part of the GPU pack. Left out inside a row that names it already, as a plain block in a model's DownloadRow. |
| `licence`   | `string`     | The licence's short name or SPDX ID, such as `Apache-2.0`.                                                                                                     |
| `summary`   | `string`     | One plain line on what it allows.                                                                                                                              |
| `source`    | `string`     | Where the files come from, in mono: repository and commit.                                                                                                     |
| `note`      | `string`     | A warning in `warn`, such as `Non-commercial licence` or `Licence not clear`.                                                                                  |
| `accepted`  | `string`     | Shown in `ok` once accepted, such as `Accepted 30 Nov 2026`.                                                                                                   |
| `readLabel` | `string`     | Label of the plain button that shows the text, such as `Read the licence`.                                                                                     |
| `onRead`    | `() => void` |                                                                                                                                                                |
| `cardLabel` | `string`     | Label of the plain button that opens the model card.                                                                                                           |
| `onCard`    | `() => void` |                                                                                                                                                                |
| `open`      | `boolean`    | Show the text under the block; the read button says `aria-expanded` with it (Button's `expanded`).                                                             |
| `plain`     | `boolean`    | No ground and no padding, when it sits inside a raised row, such as a model's DownloadRow on the Models tab.                                                   |
| `children`  | `ReactNode`  | The licence text, shown as written in a scrolling well while open.                                                                                             |

Mount it as `AtelierPaper.LicenceBlock`.
