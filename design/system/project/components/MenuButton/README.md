A button that opens a Menu under itself: the one way a screen opens a menu from a button.

- With a value it is a Picker (the choice in a `raised` well, a chevron at the right); without, a Button with a small chevron, or an icon button.
- A press opens the Menu under it, lined up with its start (or end); a choice, Escape or a press outside (a click or a right click) closes it and gives the focus back to the button.
- With a value it is cut with an ellipsis as a Picker is, and its tooltip gives the value whole.
- It carries `aria-haspopup="menu"` and `aria-expanded`. Down or Enter opens it with the focus on the first item.
- Round A (item 15): screens no longer open a Picker and a Menu by hand (Review's names, the Batches bar).

## Props

| Prop           | Type                      | Notes                                                                                                        |
|----------------|---------------------------|--------------------------------------------------------------------------------------------------------------|
| `label`        | `string`                  | The button's words, or the Picker's label before the value.                                                  |
| `value`        | `string`                  | With it, the button looks like a Picker: the current choice in a well.                                       |
| `items`        | `Menu items`              | The Menu's items.                                                                                            |
| `onSelect`     | `(value: string) => void` | Called with the item chosen; the menu closes.                                                                |
| `open`         | `boolean`                 | Leave out to let it keep its own state; `defaultOpen` draws it open on a board.                              |
| `defaultOpen`  | `boolean`                 | Open at first, keeping its own state.                                                                        |
| `onOpenChange` | `(open: boolean) => void` |                                                                                                              |
| `variant`      | `'quiet' \| 'plain'`      | The Button's look when there is no value. Default `quiet`.                                                   |
| `size`         | `'md' \| 'sm' \| 'xs'`    | As Button.                                                                                                   |
| `icon`         | `IconName`                | Icon before the label.                                                                                       |
| `iconOnly`     | `boolean`                 | Square icon button, such as a row's `More`; give it an `aria-label`.                                         |
| `fill`         | `boolean`                 | Picker look: stretch to the container.                                                                       |
| `mono`         | `boolean`                 | Picker look: the value in mono type, for paths.                                                              |
| `disabled`     | `boolean`                 | Drawn as a disabled Button or Picker; it does not open.                                                      |
| `align`        | `'start' \| 'end'`        | Which edge of the button the menu lines up with. Default `start`.                                            |
| `aria-label`   | `string`                  | Names the button, such as an icon-only `More`.                                                               |
| `menuLabel`    | `string`                  | Names the Menu when it differs from the button: `Find similar in`. Default the `aria-label`, else the label. |
| `title`        | `string`                  | Tooltip.                                                                                                     |

Mount it as `AtelierPaper.MenuButton`.
