A picture of the app in an article or on the site: the screen in a frame, numbered marks over it and a caption under it.

- The frame is `radius-md` with a 1px `line` edge on the `bg` ground, so a white panel of the screen still reads against a white page.
- Marks are `accent` discs with the number in mono `on-accent`, ringed with `panel` so they stand on any screen. At most five; the caption or the text after it says each number in order.
- A screenshot shows the scratch library, never the owner's files, in the language of the article (docs/guide/style.md). On a board the screen is the design system's own components, shown at `zoom`.
- The caption says what to look at, not what the picture is: `The steps of the sequence chosen`, not `Screenshot of the Sequences tab`.

## Props

| Prop       | Type                  | Notes                                                                                                                                                                 |
|------------|-----------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `children` | `ReactNode`           | The screen shown: the board's own components laid out as the screen, shown at `zoom`.                                                                                 |
| `src`      | `string`              | In place of children, in the built guide: an image of the app. It fills the frame's width at its own proportions.                                                     |
| `width`    | `number`              | The image's size in pixels, with `height`, so its place is kept before it loads.                                                                                      |
| `height`   | `number`              |                                                                                                                                                                       |
| `zoom`     | `number`              | How small the screen inside is drawn, such as `0.5` for a 1440px screen in a 720px frame.                                                                             |
| `ratio`    | `string`              | The frame's aspect ratio, `16 / 10` for a window; what does not fit is cut at the frame.                                                                              |
| `tone`     | `string`              | The placeholder's fill while there is no screen (`var(--thumb-cool)`).                                                                                                |
| `marks`    | `{n?, x, y}[]`        | Numbered marks over the screen, `x` and `y` in percent of the frame; numbered 1, 2, 3 in order unless `n` is given. The caption or the text says what each number is. |
| `frame`    | `'window' \| 'plain'` | `window` (default): a 1px `line` edge on the `bg` ground, as the app's window. `plain`: no edge, for a picture that is not a screen.                                  |
| `caption`  | `string`              | Under the frame in `mute`: what to look at.                                                                                                                           |
| `alt`      | `string`              | What the picture shows, for a screen reader.                                                                                                                          |

Mount it as `AtelierPaper.Figure`.
