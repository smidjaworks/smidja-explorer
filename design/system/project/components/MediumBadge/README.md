What a file is, in one word, on its tile or in its panel: Photo, Art, AI-generated or Screenshot.

- 18px, 11px text, 4px corners: a `chip` fill in a panel, a `panel` fill on a tile so it reads over any picture.
- Confirmed by a person: filled, `text` colour. Only suggested by a model: a dashed `mute` outline, as a suggested Chip is.
- On a GridTile it sits in the top right corner (`medium` prop); the format badge keeps the bottom left and the corner control the bottom right.
- A file with no medium yet shows none. Art covers illustration, sketch, 3D render and pixel art; the badge says the group, the panel says the tag.
- Which tiles show it follows Settings › Tags for the medium kind: none, confirmed only, or suggested too.

## Props

| Prop         | Type                         | Notes                                                                                      |
|--------------|------------------------------|--------------------------------------------------------------------------------------------|
| `children`   | `ReactNode`                  | The medium's group in a word: `Photo`, `Art`, `AI-generated`, `Screenshot`.                |
| `state`      | `'confirmed' \| 'suggested'` | Confirmed by a person (filled) or only suggested by a model (dashed). Default `confirmed`. |
| `confidence` | `number`                     | 0 to 100; shown on a suggested one.                                                        |
| `stateLabel` | `string`                     | The state in words, for the tooltip and screen readers: `confirmed`, `suggested`.          |
| `title`      | `string`                     | Tooltip; default the medium and the state.                                                 |

Mount it as `AtelierPaper.MediumBadge`.
