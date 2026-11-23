The right-click menu and every drop-down list.

- `panel` fill, `radius-md`, 4px padding, a 1px `line` edge and a soft shadow: the one place besides dialogs and toasts where a shadow is used.
- Items are 30px tall with `radius-sm`; the highlighted item is `chip`. The key hint sits right in `key` type.
- Destructive items come last, after a divider, in `danger`. Unavailable items stay in place in `line` colour.

## Props

| Prop | Type | Notes |
|---|---|---|
| `items` | `(string \| {label, value?, hint?, danger?, disabled?, active?} \| '-')[]` | `'-'` is a divider. Put destructive items last. |
| `onSelect` | `(value: string) => void` | Gets the `value` of the item, or its label when it has none. |
| `onClose` | `() => void` | Called on Escape. |
| `autoFocus` | `boolean` | Move keyboard focus into the menu when it appears. |
| `aria-label` | `string` | What the menu is for. |

Mount it as `AtelierPaper.Menu`.
