A box beside the text of an article: a note, a tip or a caution.

- `raised` fill, `radius-md`, `space-3` padding, the icon then the words `space-2` after it, `body` type (13/20) so it reads as an aside to the article's 15/24.
- The kind is said in a word (`label`) as well as by the icon: never colour or icon alone. Only `caution` takes a colour: its icon and word in `warn`.
- At most one in a short article and never two in a row; a callout that grows past three sentences is a section of its own.
- Only in an Article. A screen's message is a Banner, an InlineError or a Toast, never a Callout.

## Props

| Prop       | Type                           | Notes                                                                                                                                                                                                |
|------------|--------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `tone`     | `'note' \| 'tip' \| 'caution'` | `note` (the info icon): something worth knowing. `tip` (sparkle): a quicker way. `caution` (alert, the icon and the word in `warn`): something that cannot be undone or costs a lot. Default `note`. |
| `label`    | `string`                       | The kind in a word, first, in 600: `Note`, `Tip`, `Caution` (the screen's text, so it translates).                                                                                                   |
| `title`    | `string`                       | A few words after the label, in 600, when the box says one thing with a name.                                                                                                                        |
| `children` | `ReactNode`                    | One to three sentences.                                                                                                                                                                              |

Mount it as `AtelierPaper.Callout`.
