Running text written by someone else: an extension's text block, drawn from a small Markdown subset the app parsed.

- Paragraphs and lists only, with bold, italic, inline code and links; the app parses the subset and draws the elements, never HTML it was handed.
- Body type (13/20) by default; `reading` (15/24) where a text is read at length, in a tab. Paragraphs and list items `space-2` apart; lists indented 24 px.
- Inline code on `raised` with `radius-sm`, mono 12; a link in the text's colour, underlined. Long words and addresses wrap anywhere.
- `muted` for a note under something else. A heading is Heading, a value to copy is Snippet, label and value pairs are PropertyList.

## Props

| Prop       | Type                  | Notes                                                                                                                      |
|------------|-----------------------|----------------------------------------------------------------------------------------------------------------------------|
| `children` | `ComponentChildren`   | Paragraphs and lists: `p`, `ul`, `ol`, `li`, `strong`, `em`, `code`, `a`; never raw HTML from elsewhere.                   |
| `variant`  | `'body' \| 'reading'` | `body` (13/20) by default; `reading` (15/24) for a long text in its own tab.                                               |
| `muted`    | `boolean`             | In `mute`, for a note under something else.                                                                                |
| `as`       | `'p' \| 'div'`        | `div` (default) for parsed paragraphs and lists; `p` for one plain paragraph, so the text is not a paragraph inside a box. |

Mount it as `AtelierPaper.Prose`.
