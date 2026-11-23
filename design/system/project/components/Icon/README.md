The sixteen stroke icons the interface uses.

- 16px, 1.5px stroke, round caps, in the colour of the text beside it.
- Decorative by default (hidden from screen readers). Give a `label` only when no text says the same.
- Need an icon that is not here? Draw it on the same 16px grid with the same stroke; never use emoji or a filled set.

## Props

| Prop | Type | Notes |
|---|---|---|
| `name` | `IconName` | search, close, folder, check, chevron-down, chevron-right, chevron-left, arrow-left, arrow-right, arrow-up, plus, pause, lock, tag, image, trash. |
| `size` | `number` | Default 16. |
| `label` | `string` | Only when the icon stands alone and carries meaning. |

Mount it as `AtelierPaper.Icon`.
