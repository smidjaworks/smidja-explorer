The keys a screen answers to, each a key Badge and what it does.

- Each hint: the key Badges (one per key of a chord or of a choice, `space-1` apart), then the words in `mute`, `space-2` after them.
- A row wraps, `space-4` between hints; a column stacks them `space-1` apart. No other spacing: a screen places the whole strip, never a hint.
- Key names come from one family of the catalogue (`key.name.*`), so `Enter`, `Space`, `Up` are written once.
- Replaces `KeyHint` in ReviewGroup, the inline Badge-and-text of Batches and the viewer's panel, and their containers `review__keys`, `batches__keys`, `viewer__keys` (board 100).
- `table` is the one row of a key and what it does wherever keys are listed rather than hinted: the ? overlay's groups and Settings › Keyboard share it, the words first, so the eye runs down what it does and the keys stand in one column at the right; never a label far from its key (board 216).

## Props

| Prop         | Type                                                | Notes                                                                                                                                                                                                                                                                                                                                                                     |
|--------------|-----------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `items`      | `{keys: string[], text: string, chord?: boolean}[]` | The keys, each with what it does. `keys` are the key names as the screen writes them (`Ctrl`, `Shift`, `Up`): one Badge each, side by side, for a chord or a choice of keys. `chord`: in `table`, the keys are pressed together (`Ctrl` `A`), so no `or` stands between them.                                                                                             |
| `layout`     | `'row' \| 'column' \| 'table'`                      | `row` (default): one wrapping line under a list or a review, `space-4` between hints. `column`: one hint under another, at the foot of a panel (the viewer's). `table`: one row per hint, what it does at the left in `text`, its keys at the right, a `raised` hair line under each: the keyboard help (board 13) and Settings › Keyboard (board 216) list keys with it. |
| `or`         | `string`                                            | In `table`, the word between two keys that each do it (`or`, from the catalogue): `Left or Right`. A chord's keys stand side by side without it.                                                                                                                                                                                                                          |
| `aria-label` | `string`                                            | Names the list, such as `Keys`.                                                                                                                                                                                                                                                                                                                                           |

Mount it as `AtelierPaper.KeyHints`.
