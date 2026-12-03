A tag, or a filter built from one.

- **Confirmed tag:** `chip` fill, `radius-sm`, 24px tall. A remove button appears where tags can be edited.
- **Suggested tag:** dashed `line` outline, no fill, with the model's confidence in `count` type. Below the review threshold the text is `mute`.
- **Filter on:** `accent` fill, `on-accent` text. **Excluded:** `mute` text, struck through.
- Filled means a person confirmed it; outlined means a model proposed it. Never mix the two.
- **Kind in words:** where tags of several kinds are mixed (a typed prefix, a filter, a list across kinds), `kind` puts the kind before the name in `mute`, 12px: "artist xyz". No kind has a colour; within a group under its kind's label the word is left out.
- **Warning mark:** `warning` puts the `alert` icon in `warn` before the name, for a tag or name that waits for the owner's answer (an other name under suspicion). The mark never stands alone: `warningLabel` says what it means, as its tooltip and accessible name, and the screen says it again in words nearby.
- **Menu:** `onMenu` adds a small chevron after the name, in `mute`, before the cross; the screen opens a Menu under it ("Remove", "This is a different tag…"). On a pressable chip the chevron is for the pointer and Shift+F10 or the menu key on the press opens the same menu. On a board, `menu` draws the chevron without a handler.
- **Tooltip:** `title` says where the tag or name came from ("Answered in Review", "Kept by a merge").
- **Pressable:** with `onClick` the name and its confidence are one button, with the focus ring, a `raised` fill on hover, and Enter or Space to press it; a suggested chip is confirmed this way in one click. The cross stays a control of its own for the pointer; the chip is one stop for Tab, and Backspace on the press does what the cross does. Delete never does. On a board, `pressable` draws the press without a handler, as `removable` draws the cross.

## Props

| Prop | Type | Notes |
|---|---|---|
| `variant` | `'tag' \| 'suggested' \| 'filter' \| 'excluded'` | Default `tag` (confirmed by a person). |
| `confidence` | `number` | 0 to 100; shown on a suggested tag. |
| `count` | `string` | How many images carry the tag, as text the screen formatted (`2,104`). |
| `muted` | `boolean` | For a suggestion below the review threshold. |
| `onClick` | `() => void` | Makes the name a press: a click, Enter or Space. The cross stays a control of its own for the pointer; the chip is one stop for Tab, and Backspace on the press does what the cross does, Delete does not. |
| `pressLabel` | `string` | Names the press when the name alone does not say what it does. |
| `onRemove` | `() => void` | Adds the remove button. |
| `removeLabel` | `string` | Names the remove button. Default `Remove tag`. |
| `swatch` | `string` | A colour as `#rrggbb`: a 12px Swatch before the name, for a colour in the search line. |
| `kind` | `string` | The tag's kind in words, before the name in `mute`, where tags of several kinds are mixed: `artist`, `person`. Never a colour. |
| `warning` | `boolean` | A warning mark in `warn` before the name: something about the tag waits for the owner's answer. |
| `warningLabel` | `string` | What the mark means, in words; its tooltip and accessible name, such as `Named as an artist on 34 files`. Required with `warning`. |
| `title` | `string` | Tooltip of the chip: where the tag or name came from. |
| `onContextMenu` | `(event: MouseEvent) => void` | A right click, such as for the menu of the tag. |
| `onMenu` | `() => void` | Adds a menu button (a small chevron) after the name; the screen opens its Menu under it. On a pressable chip the menu is also Shift+F10 or the menu key on the press. |
| `menuLabel` | `string` | Names the menu button, such as `More for 申鶴`. Default `More`. |
| `menuOpen` | `boolean` | The menu is open: `aria-expanded` on the button. |
| `truncate` | `boolean` | Cut the name with an ellipsis to the width the chip is given, as on a tile's tags; give the full name as `title`. |
| `children` | `ReactNode` | The tag name. |

Mount it as `AtelierPaper.Chip`.
