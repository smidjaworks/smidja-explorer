A section that folds: a folding Heading and its body. The one way to fold a section.

- It is a Heading with a fold, at level 2 (or 3 in a sidebar), and the body under it, drawn only while open. The panel remembers which sections are open.
- At level 3 it is a section of a sidebar (board 65): 16px above the heading, 2px below it, and the rows indented 12px, so a row's icon sits under the heading's words. A level 3 Heading inside the body, such as a tag kind under Tags in this view, takes 8px above it. The sidebar adds no gap of its own.
- Where the screen draws the group itself, such as a sidebar whose rows are windowed, it uses a folding Heading alone; the fold looks and works the same.
- Round A: SectionLabel's own fold button is gone; every fold is this one.

## Props

| Prop | Type | Notes |
|---|---|---|
| `title` | `string` | The name of the section. |
| `level` | `2 \| 3` | The Heading's level: 2 in a panel (default), 3 for a section of a sidebar, its rows indented under the heading's words. |
| `meta` | `string` | As Heading. |
| `count` | `string \| number` | As Heading. |
| `open` | `boolean` | Leave out to let it keep its own state. |
| `defaultOpen` | `boolean` | Default closed. |
| `onToggle` | `(open: boolean) => void` | Called with the new state when the heading is pressed. |
| `summary` | `string` | One line shown at the right while it is closed, such as kind, size and dimensions. |
| `action` | `string` | Label of one small button at the right, such as `Copy all`. |
| `onAction` | `() => void` |  |
| `end` | `ReactNode` | As Heading: one control at the right in place of `action`, such as a MenuButton. |
| `toggleLabel` | `string` | As Heading: the fold's tooltip, such as `Hide pinned`. |
| `children` | `ReactNode` | The body, drawn only while it is open. |

Mount it as `AtelierPaper.Disclosure`.
