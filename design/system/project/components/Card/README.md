A raised box inside a panel that holds one thing: a copy among duplicates, a part of the settings, a check in About.

- `raised` fill, `radius-md`, `space-3` padding, `space-2` between what it holds. No border, no shadow: it does not float.
- A title is a level 3 Heading, flush, at the top. A card that is a part of a page (a purpose on Models, board 99) takes `level` 2: the title as a level 2 Heading with its `lead` under it and its state (a Status) as `end`, `space-4` padding, `space-3` between what it holds. Rows that are raised themselves (a DownloadRow) take the `panel` ground inside it.
- Actions at the foot, quiet or plain, at most one primary in the view.
- Cards side by side are laid out by the screen (a grid of `column-*` tracks); a card never sets its own width.
- Replaces `dupes__card`, `bg-card` and `about__card` (board 100).

## Props

| Prop         | Type                  | Notes                                                                                                                                                                                                                                           |
|--------------|-----------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `title`      | `string \| ReactNode` | A level 3 Heading, flush, at the top: what the card is about.                                                                                                                                                                                   |
| `level`      | `2 \| 3`              | The title's Heading level. 3 (default) for a card among others in a section; 2 for a card that is itself a part of a page, with its own lead and state, such as a purpose on Models (board 99): the title in the panel type, `space-4` padding. |
| `lead`       | `ReactNode`           | Level 2: one or two lines under the title, in `mute`: what the part gives, what waits without it.                                                                                                                                               |
| `note`       | `string`              | Short text at the right of the title, in `mute`.                                                                                                                                                                                                |
| `end`        | `ReactNode`           | One control at the right of the title, such as a MenuButton.                                                                                                                                                                                    |
| `actions`    | `ReactNode`           | Buttons at the foot, `space-2` apart: what can be done with this one thing.                                                                                                                                                                     |
| `aria-label` | `string`              | Names the card when it has no title.                                                                                                                                                                                                            |
| `children`   | `ReactNode`           | What the card holds: a picture and its facts, a few settings, a check's result.                                                                                                                                                                 |

Mount it as `AtelierPaper.Card`.
