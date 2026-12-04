A long text to read: an article of the guide, in the app and on the web, and the site's pages of words.

- Its head is the kicker (where it sits, `label` type), the title (`display`, 28/34), the lead (`reading`, 15/24, `mute`) and a line of facts; `space-2` between them, `space-6` to the body.
- The body is `reading` type (15/24) at the `measure-text` width (680px), never wider, whatever the room: a long line is hard to follow. The screen places the article; the article sets its own width.
- Inside the body the screen writes plain markup and the article types it: `h2` (`heading`, 20/28, 32px above), `h3` (`title`, 24px above), paragraphs and lists `space-3` apart, links underlined in `text` (never a colour), `code` in mono on `raised`. A key is a key Badge, inline; several keys are KeyHints.
- Between paragraphs: Callout, Figure, Snippet and KeyHints, `space-4` above and below. Never a Card or a Banner in an article: a Callout is the box beside the text.
- Steps are an ordered list, one action each, in the order they are done. Names on screen are written as the screen writes them, in bold.
- In the app and on the web it is the same article: the guide's text is one source, drawn by this component in both (boards 139 and 144).

## Props

| Prop         | Type        | Notes                                                                                                                                              |
|--------------|-------------|----------------------------------------------------------------------------------------------------------------------------------------------------|
| `title`      | `string`    | The article's title, in the `display` style (28/34).                                                                                               |
| `kicker`     | `string`    | Over the title in `label` type: where the article sits, such as the guide's section (`Sequences`).                                                 |
| `lead`       | `string`    | One or two sentences under the title, in `reading` type in `mute`: what the article lets you do.                                                   |
| `meta`       | `string`    | A line of facts under the lead in `count` size: the version it was written for, how long it takes.                                                 |
| `children`   | `ReactNode` | The body, as plain markup: `h2`, `h3`, `p`, `ul`, `ol`, `a`, `code`, key Badges, and Callout, Figure, Snippet and KeyHints between the paragraphs. |
| `end`        | `ReactNode` | Under the body, over a hairline: the PageNav, a Was this page useful line, the date.                                                               |
| `aria-label` | `string`    | Names the article when its title does not say enough.                                                                                              |

Mount it as `AtelierPaper.Article`.
