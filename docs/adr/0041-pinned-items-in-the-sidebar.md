# 0041: Pinned items in the sidebar

Status: Proposed. Drawn on board 34 of the design canvas ("Sidebar with pinned items"); nothing is built before the owner agrees the board. Adds to [0020](0020-explorer-navigation.md).

## Context

The sidebar lists the library folders and This PC (drives and the usual folders). The owner wants places of their own at the top, as Explorer's Quick access and the Finder's favourites have: folders and single files, each with an icon they choose. A pin must not break when its folder is renamed or moved in the app, and must not disappear when its folder is pruned or its drive is away.

## Decision

**A "Pinned" section at the top of the sidebar, above Library folders and This PC, holds folders and files in the owner's order, each with a name and an icon of their own.**

- **A pin** is a folder or a file, in the library or not (pinning does not add it to the library), with:
  - a label, the target's name until the owner renames the pin (the folder or file itself is never renamed);
  - an icon, one of the 24 the design system offers for pins (`folder`, `star`, `heart`, `bookmark`, `pin`, `image`, `images`, `palette`, `brush`, `pencil`, `user`, `users`, `camera`, `film`, `book`, `flag`, `tag`, `box`, `home`, `download`, `cloud`, `sparkle`, `eye`, `layers`); a new pin takes `folder` or `image`;
  - a tint: ink (the text colour), slate (`thumb-cool`) or clay (`thumb-warm`); no other colour, so the chrome keeps its rule that the images are the colour. The design system draws it with `SidebarRow`'s `tint` and offers both with `IconPicker`;
  - a place in the order.
- **Opening**: a folder pin opens the folder in the tab; a file pin opens the file in the viewer among the files of its folder; middle click opens either in a new tab. A pin is a shortcut: it does not unfold its subfolders.
- **Pinning**: "Pin to sidebar" in the menu of a file or folder (grid, tree, viewer), Ctrl+D on the open folder or the selection (again to unpin), the pin button in the toolbar for the open folder, or a drag onto the section (the drop line says where; a drop on a pin pins, it never moves files into that folder).
- **Changing a pin**: its menu has Open, Open in a new tab, Show in Explorer, Copy path, Change the icon, Rename the pin (F2), Move up and Move down (Ctrl+Shift+Up and Down), Unpin (Ctrl+D or Delete on the pin: never the folder). Drag reorders within the section.
- **A target that is gone** is drawn muted with "Not found", or "Not connected" while its drive is away, like a drive on board 2. It opens from what is stored under the banner of board 8; its menu adds Look again and "Point it at another folder". The app never removes a pin by itself.
- **Keys**: Ctrl+D pin and unpin, Alt+1 to Alt+9 open the first nine pins, F2 rename, Ctrl+Shift+Up and Down reorder. None is taken in `keymap.ts`; they join the key map and the key help (board 13) when built.
- **With no pin** the section shows one line, "Drag a folder here, or press Ctrl+D", until the first pin; once the owner has unpinned everything, the section is hidden. Every sidebar heading folds, and the folds are kept.

### Where pins are kept

**A `pins` table in `library.db`**, added by a new pair of migration scripts in `internal/library/sqlitelib/migrations` (described here, written when the board is agreed):

| Column | Holds |
|---|---|
| `id` | `INTEGER PRIMARY KEY AUTOINCREMENT` |
| `kind` | `'dir'` or `'file'` |
| `dir_id`, `file_id` | The target's row, one of the two; `ON DELETE SET NULL` |
| `path` | The target's last known path, kept up to date by moves and renames in the app; what "Not found" shows and Look again tries |
| `label` | `''` shows the target's name |
| `icon`, `tint` | A design-system icon name, and `ink`, `cool` or `warm` |
| `position` | The order, from 0 |
| `created_at` | Unix milliseconds |

- **The row ID, not the path, is what a pin follows**: a rename or move made in the app keeps the row of the folder or file, so the pin follows it with no extra work. A move outside the app leaves the old row missing, and the pin shows "Not found" until Look again finds the path again or the owner points it elsewhere; phase 2's file identity can later find a moved file by size, time and MD5.
- **Pruning keeps pinned folders**: the 30-day pruning of visited folders outside the library ([0020](0020-explorer-navigation.md)) skips a folder with a pin, a folder holding a pinned file, and their parents.
- The store gets `Pins`, `AddPin`, `UpdatePin` (label, icon, tint), `MovePin` and `RemovePin` in `sqlitelib`, `memlib` and the shared tests of `libtest` in the same change. The UI's calls send the pins as DTOs with plain types; an event `pins.changed` tells every tab.

## Alternatives considered

- A value in the settings table holding a list of paths: simpler, but a pin would break on every rename or move in the app, could not be kept from pruning, and would be one JSON value rewritten for every change. Rejected.
- Reading Explorer's Quick access: its pins belong to Windows and have no icons of their own; it may be offered later as an import.
- Any colour for a pin: needs new tokens and puts hue into the chrome. Rejected for now; three tints from the existing tokens.
- Pins unfolding like the tree: the tree below already does that, and a list of shortcuts stays short.

## Consequences

- One migration, five store methods with their tests, a change to pruning, the API calls and the event.
- The design system gains 21 icons, `SidebarRow`'s `tint` and `IconPicker`, ported to `frontend/src/ui` with tests.
- Planned in phase 1d of the [plan](../plan.md).
