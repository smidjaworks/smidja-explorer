A number beside a name, a number that needs attention, or a key hint. Never a state.

- `count`: mono 12 in `mute`, beside a name (a folder, a tag, a group).
- `alert`: the same number on an `accent` pill, when it waits for the owner (Review's count when something is new).
- `key`: a key or chord on a `chip`, such as `Ctrl K`.
- `marked`, on a key: the search found this key. The `mark` fill of Marked does not read on a `chip`, so the whole key takes a `stroke-strong` ring in `accent`, and a Marked inside it draws no fill. The ring is square to the key and has no gap, so it is never taken for the keyboard focus (`ring`).
- Round A roles: a Badge says how many or which key. A state (running, paused, failed, ready) is always a Status, and what a file is (photo, art) a MediumBadge.

## Props

| Prop       | Type                          | Notes                                                                                                    |
|------------|-------------------------------|----------------------------------------------------------------------------------------------------------|
| `variant`  | `'count' \| 'alert' \| 'key'` | Plain count, a count needing attention, or a key hint. Default `count`.                                  |
| `children` | `ReactNode`                   | The number or key name.                                                                                  |
| `marked`   | `boolean`                     | A key a search found (the guide's search, board 141): a `stroke-strong` ring in `accent` around the key. |

Mount it as `AtelierPaper.Badge`.
