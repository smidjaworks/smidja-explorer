A part of a site's page that comes into view once: it rises and fades in, once, and stays.

- On the site only (boards 185, 186): the heading of a band, then its cards or facts, `motion-stagger` apart by `index`; never in the app, never on the guide's articles, which are read and not watched.
- It rises `reveal-rise` (16px) and fades in over `motion-reveal` (360 ms, a quick start and a soft end), the first time a part of it is in view, 12% up from the bottom edge. Scrolling back does not hide it again.
- It hides nothing until script has run: without script, or before it runs, the part is simply there; with reduced motion it is there at once, with no movement.
- The pictures move, the chrome does not: a Reveal wraps whole parts (a heading, a card, a figure), never a button, a field or a line of a text.

## Props

| Prop       | Type        | Notes                                                                                                                                          |
|------------|-------------|------------------------------------------------------------------------------------------------------------------------------------------------|
| `children` | `ReactNode` | The part of the page that comes into view: a band's heading, a Card, a Facts item.                                                             |
| `index`    | `number`    | Its place in a row of parts revealed together: each waits `motion-stagger` more than the one before. Default 0.                                |
| `as`       | `string`    | The element it is drawn as. Default `div`; `li` in a list.                                                                                     |
| `shown`    | `boolean`   | For a still board: `false` draws it before it came into view, `true` after. Leave out on a page: it shows itself the first time it is in view. |

Mount it as `AtelierPaper.Reveal`.
