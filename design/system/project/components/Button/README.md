The control that starts an action.

- **Primary:** `accent` fill, `on-accent` text, 600 weight. One per view at most.
- **Quiet:** `chip` fill. The default for every other action.
- **Plain:** no fill until hovered; for the least important action in a row.
- **Delete:** quiet with `danger` text. The confirming button in a dialog is primary, not red.
- **Icon:** square, `control` wide, always with an `aria-label`.
- **Toggle:** with `pressed` the button is a toggle and says `aria-pressed`, such as the favourites heart. Plain or quiet; while pressed it takes the `chip` fill and 600 weight. The label stays the same in both states; the icon may change (`heart` to `heart-filled`), and the tooltip says what a press does.
- Heights: `control` (32px) in toolbars and footers, `control-sm` (28px) inside cards and rows.
- Labels say what happens: "Move 2 to the recycle bin", not "OK".

## Props

| Prop         | Type                                          | Notes                                                                                                                                                                                    |
|--------------|-----------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `variant`    | `'primary' \| 'quiet' \| 'plain' \| 'danger'` | Default `quiet`.                                                                                                                                                                         |
| `size`       | `'md' \| 'sm' \| 'xs'`                        | 32, 28 or 24px tall. Default `md`.                                                                                                                                                       |
| `shape`      | `'round'`                                     | 44px round button, for previous and next in the viewer.                                                                                                                                  |
| `icon`       | `IconName`                                    | Icon before the label.                                                                                                                                                                   |
| `iconOnly`   | `boolean`                                     | Square button; give it an `aria-label`.                                                                                                                                                  |
| `pressed`    | `boolean`                                     | Makes it a toggle, with `aria-pressed`: the `chip` fill and 600 weight while `true`. Leave out for a button that is not a toggle.                                                        |
| `expanded`   | `boolean`                                     | A button that shows and hides something, such as LicenceBlock's `Read the licence`: says `aria-expanded`, `true` while it is shown. No change to the look. Leave out for a plain button. |
| `disabled`   | `boolean`                                     |                                                                                                                                                                                          |
| `muted`      | `boolean`                                     | Words in `mute`, for an action that leads nowhere now but is not disabled.                                                                                                               |
| `type`       | `'button' \| 'submit'`                        | Default `button`; `submit` inside a form.                                                                                                                                                |
| `title`      | `string`                                      | Tooltip.                                                                                                                                                                                 |
| `aria-label` | `string`                                      | Names an icon-only button.                                                                                                                                                               |
| `onClick`    | `() => void`                                  |                                                                                                                                                                                          |
| `children`   | `ReactNode`                                   | The label: say what happens.                                                                                                                                                             |

Mount it as `AtelierPaper.Button`.
