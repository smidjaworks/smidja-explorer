The right-click menu and every drop-down list.

- `panel` fill, `radius-md`, 4px padding, a 1px `line` edge and a soft shadow: the one place besides dialogs and toasts where a shadow is used.
- Items are 30px tall with `radius-sm`; the highlighted item is `chip`. The key hint sits right in `key` type.
- Destructive items come last, after a divider, in `danger`. Unavailable items stay in place in `line` colour.
- An item with `items` opens a submenu, such as "Add to a collection" listing the collections. It ends in a `mute` chevron instead of a key hint and carries `aria-haspopup="menu"` and `aria-expanded`. Hover, Right, Enter or a click opens it beside the item; Right, Enter and a click also move the focus into it. Left or Escape closes it and gives the focus back to the item; Escape there does not close the menu. Hovering another item closes it.
- The submenu opens to the right, its first item level with its own, and to the left when there is no room on the right.
- Opened from a button, it comes from a MenuButton; opened by a right click, it is placed at the pointer and closed the way a Popover is (moved to be on screen whole; Escape or a press outside). A screen never pairs a Picker and a Menu by hand (round A, item 15).

## Props

| Prop | Type | Notes |
|---|---|---|
| `items` | `(string \| {label, value?, hint?, danger?, disabled?, active?, items?, open?} \| '-')[]` | `'-'` is a divider. Put destructive items last. An item with `items` opens a submenu of them; `open` draws its submenu open, for a still board. |
| `onSelect` | `(value: string) => void` | Gets the `value` of the item, or its label when it has none. |
| `onClose` | `() => void` | Called on Escape. |
| `autoFocus` | `boolean` | Move keyboard focus into the menu when it appears. |
| `aria-label` | `string` | What the menu is for. |

Mount it as `AtelierPaper.Menu`.
