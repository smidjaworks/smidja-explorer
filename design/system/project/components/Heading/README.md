One heading, four levels: the title of a page, of a panel, of a group in a sidebar, of a group of items. Any level can fold.

- Level 1 is the one title of a tab's page, such as a section of Settings: 20/28, 600.
- Level 2 is what a panel shows (a group of duplicates, a batch, a tag): the `title` type, with a few words in `mute` and a count beside it, and one or two lines under it. One per panel, at its top.
- Level 3 is the label over a group of a sidebar or a panel: the `label` type in `mute`, sentence case, no letter spacing. It replaces SectionLabel and the raw `section-label` spans.
- Level 4 is the header over a group of items in a grid or a list: the strong body weight, a count Badge, the `line` divider under it; `sticky` keeps it at the top while its group scrolls, `onClick` makes it a button. It replaces GroupHeader.
- Folding is the same at every level: the chevron (right when folded, down when open) and the title are one button with `aria-expanded`. The heading folds nothing itself; the screen draws the group only while it is open, or uses Disclosure, which does that.
- At the right, at most: a note, the summary while folded, and one small button or control.
- Levels are the heading tags `h1` to `h4`. Never a raw `h2` or a styled span in a view.
- SectionLabel and GroupHeader are kept as names for level 3 and level 4, so the screens that use them keep working until the sweep of part 7.

## Props

| Prop | Type | Notes |
|---|---|---|
| `level` | `1 \| 2 \| 3 \| 4` | 1: the title of a tab's page (20px). 2: what a panel shows (15px, the default). 3: the label over a group of a sidebar or a panel (12px, `mute`). 4: the header over a group of items in a grid or a list (13px strong, a line under it). |
| `title` | `string \| ReactNode` | The heading's words. |
| `meta` | `string` | A few words beside the title, in `mute`, such as the kind and the place. |
| `count` | `string \| number` | How many, beside the title: `count` type at levels 1 to 3, a count Badge at level 4. |
| `note` | `string` | Short text at the right, in `mute`. |
| `open` | `boolean` | With it, or with `defaultOpen` or `onToggle`, the heading folds: the chevron and the title are one button. Leave out to let it keep its own state. |
| `defaultOpen` | `boolean` | Open at first, keeping its own state. |
| `onToggle` | `(open: boolean) => void` | Called with the new state when the fold is pressed. |
| `toggleLabel` | `string` | Tooltip of the fold, such as `Hide sites`. |
| `summary` | `string` | One line at the right while folded, such as kind, size and dimensions. |
| `action` | `string` | Label of one small button at the right, such as `Copy all`. |
| `onAction` | `() => void` |  |
| `end` | `ReactNode` | One control at the right in place of `action`, such as a MenuButton. |
| `sticky` | `boolean` | Stays at the top of the scrolling panel while its group is scrolled; `panel` ground. |
| `onClick` | `() => void` | Level 4: makes the whole header a button, such as one that selects the group's items. Not with a fold. |
| `tooltip` | `string` | Tooltip of the heading. |
| `children` | `ReactNode` | One or two lines under the title, in `mute`: what it is, or what to do. Levels 1 and 2. |

Mount it as `AtelierPaper.Heading`.
