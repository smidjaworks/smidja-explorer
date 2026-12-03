The right-click menu and every drop-down list.

- `panel` fill, `radius-md`, 4px padding, a 1px `line` edge and a soft shadow: the one place besides dialogs and toasts where a shadow is used.
- Items are 30px tall with `radius-sm`; the highlighted item is `chip`. The key hint sits right in `key` type.
- Destructive items come last, after a divider, in `danger`. Unavailable items stay in place in `line` colour.
- An item with `items` opens a submenu, such as "Add to a collection" listing the collections. It ends in a `mute` chevron instead of a key hint and carries `aria-haspopup="menu"` and `aria-expanded`. Hover, Right, Enter or a click opens it beside the item; Right, Enter and a click also move the focus into it. Left or Escape closes it and gives the focus back to the item; Escape there does not close the menu. Hovering another item closes it.
- A menu that chooses among values says which is in force: each choice carries `checked` and is a `menuitemradio` with `aria-checked`, the current one highlighted as `active` and where the focus starts. An on/off setting in a menu of commands, such as "Show first in the sidebar", is a `menuitemcheckbox` (`checked` with `toggle`). A command stays a `menuitem`; `active` on it highlights the one Enter would run.
- An item with `swatch` offers a colour, such as the recent colours under the search field (board 78): in place of the label it is a 20px (`sm`) Swatch with the label beside it as its hex code in mono. The label stays text, so the item is named by its code.
- The submenu opens to the right, its first item level with its own, and to the left when there is no room on the right.
- Opened from a button, it comes from a MenuButton; opened by a right click, it is placed at the pointer and closed the way a Popover is (moved to be on screen whole; Escape or a press outside). A screen never pairs a Picker and a Menu by hand (round A, item 15).

## Props

| Prop | Type | Notes |
|---|---|---|
| `items` | `(string \| {label, value?, hint?, danger?, disabled?, active?, checked?, toggle?, swatch?, items?, open?} \| '-')[]` | `'-'` is a divider. Put destructive items last. `active` highlights the command Enter would run (Open). `checked` makes the item one choice among values, `menuitemradio` with `aria-checked`, the current one (`true`) highlighted; with `toggle` it is an on/off setting, `menuitemcheckbox`. An item with `items` opens a submenu of them; `open` draws its submenu open, for a still board. `swatch`, a colour as `#rrggbb`, draws the item as a 20px Swatch with the label as its code: a colour offered for the search (board 78). The label is always text. |
| `onSelect` | `(value: string) => void` | Gets the `value` of the item, or its label when it has none. |
| `onClose` | `() => void` | Called on Escape. |
| `autoFocus` | `boolean` | Move keyboard focus into the menu when it appears. |
| `aria-label` | `string` | What the menu is for. |

Mount it as `AtelierPaper.Menu`.
