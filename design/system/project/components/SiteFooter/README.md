The site's foot: the wordmark, columns of links and one last line.

- On the `bg` ground, no panel: the page ends quietly. Columns at least `column-xs` wide, as many as fit, so a narrow page needs no rule of its own.
- Labels in `label` type; links in `text`, underlined on hover only.
- The last line over a 1px `line` hairline in `mute`: the licence and what the app keeps to itself.

## Props

| Prop       | Type                         | Notes                                                                 |
|------------|------------------------------|-----------------------------------------------------------------------|
| `wordmark` | `ReactNode`                  | A Wordmark, over a line about the app.                                |
| `about`    | `string`                     | One sentence under the wordmark.                                      |
| `columns`  | `{title, links: string[]}[]` | Columns of links under their labels: Product, Guide, Project.         |
| `note`     | `ReactNode`                  | The last line over a hairline: the licence, the source, the language. |

Mount it as `AtelierPaper.SiteFooter`.
