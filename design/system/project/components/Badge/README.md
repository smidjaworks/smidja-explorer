Counts, key hints and one-word status.

- **Count:** `count` type in `mute`, beside a name. A count that needs attention is a `radius-pill` badge in `accent`.
- **Key hint:** `key` type on a `chip` fill, 4px corners.
- **Status:** an 8px dot in `ok`, `warn`, `danger` or `line`, always followed by a word.

## Props

| Prop | Type | Notes |
|---|---|---|
| `variant` | `'count' \| 'alert' \| 'key'` | Plain count, a count needing attention, or a key hint. Default `count`. |
| `children` | `ReactNode` | The number or key name. |

Mount it as `AtelierPaper.Badge`.
