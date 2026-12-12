One feature on the site: a few words and their points beside a Figure.

- Two columns, at least `column-md` each, 32px apart, centred on each other; where both do not fit the figure goes under the words, so a narrow page needs no rule of its own.
- The words: the kicker, the title (`display`), one or two sentences (`reading`, `mute`), up to four points with the check icon. At most `measure-text` wide.
- Down a page the figure changes side from block to block; `side` says which. The hero (`level` hero) is the home page's first block only, with the DownloadButton.
- A feature claims only what the app does today; something planned is not on the site.

## Props

| Prop       | Type                  | Notes                                                                                                                                                                |
|------------|-----------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `title`    | `string`              | What the feature lets you do, in the `display` style (28/34); `hero` 40/48.                                                                                          |
| `kicker`   | `string`              | Over the title in `label` type: the feature's name when the title is a sentence.                                                                                     |
| `children` | `ReactNode`           | One or two sentences in `reading` type, `mute`.                                                                                                                      |
| `points`   | `string[]`            | Up to four short points, each with the check icon.                                                                                                                   |
| `figure`   | `ReactNode`           | A Figure of the app doing it.                                                                                                                                        |
| `side`     | `'start' \| 'end'`    | Where the figure sits; the site alternates them down a page. Default `end`.                                                                                          |
| `level`    | `'section' \| 'hero'` | `hero`: the first block of the home page, the title `h1` in `hero` type and `actions` under the points.                                                              |
| `actions`  | `ReactNode`           | Hero only: the DownloadButton and one plain link.                                                                                                                    |
| `stacked`  | `boolean`             | The figure under the words whatever the width: a narrow board, or a block in one column.                                                                             |
| `lit`      | `number`              | Retired with ScrollStory, which alone sets it (board 203): the point the reader is at, that point in `text`, the others in `mute`. Leave out: every point in `text`. |

Mount it as `AtelierPaper.FeatureBlock`.
