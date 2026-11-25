# 0035: Sorting by several keys

Status: Accepted (2026-11-24; fully accepted by the owner on 2026-11-25, as built). The owner asked for sorting by more than one parameter as an option, and settled the scope: one order for all folders, and a folder remembers another order picked in it. The other details are a proposal the owner can overturn. Adds to [0017](0017-storage-layout-and-query-strategy.md) and [0020](0020-explorer-navigation.md).

## Context

A folder is sorted by one key (added, changed, name, size) and one direction. Files that are equal in that key fall in the order of their IDs, which means nothing to the owner. Sorting "by kind, and inside each kind newest first" or "by file type, then by name" is not possible.

## Decision

**The order of a folder is a list of up to three keys, each with its own direction.** One key, as today, stays the default and one click away.

| Part | Rule |
|---|---|
| Keys | Added, Changed, Name, Size, Kind (image, video, document, text, other), File type (the extension) |
| Levels | One to three. A key can be used once |
| Direction | Per key, named after what it sorts: A to Z, newest first, largest first |
| Ties | After the last key, the file's ID, so the order is always the same |
| Scope | One order for all folders, the default. An order picked while a folder is open belongs to that folder and is remembered for it; the folder no longer follows the default |
| Folders | Unchanged: subfolders are listed apart from the files, by name |

**The default and a folder's own order** (the owner's answer of 2026-11-24):

- The default order is a setting, changed in Settings. It is "Added, newest first" until then.
- The sort controls of the toolbar and the columns of the details view change the order of the open folder only. That order is stored with the folder and kept between starts.
- A folder with an order of its own shows it in the panel, with "Use the default order" to give it up.
- The order is stored on the folder's row, so it goes when an unused folder is pruned. Subfolders do not inherit it.

**In the interface** ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 26):

- The four quick keys stay in the toolbar. "More" beside them opens a small panel with the levels: a key and a direction per row, "Add a key", "Back to one key".
- With several keys in use the button names them ("Kind ↑, then Added ↓") and no quick key is shown as chosen. A click on a quick key goes back to that key alone.
- In the details view, a click on a column sorts by it alone, and Shift with a click adds the column as the next key. The column shows its place and its direction.

**In the code:**

- `contracts.Query` gets `Order []SortBy` (a key and a direction) in place of `Sort` and `Ascending`; `api.Filter` the same. An empty list means "added, newest first".
- `SortKey` gains `kind` and `ext`. The file type is the lower-case extension of the name; it is a stored column so it can be sorted without reading every name.
- Both stores build the order from the list. The similarity sort of phase 4 stays a single key.

## Consequences

- The view of a folder (grid, list, details) is already remembered per folder for the session; the order now is too, and both should be stored the same way.
- Only the first key can use an index. The others are sorted by SQLite in memory: for a folder that is nothing; for the expanded view of 150,000 files it has to be measured against the target for opening a folder, as part of building this.
- A new column for the file type means a migration, and a fill for the rows already stored.
- The viewer walks the files in the order of the folder, so it follows a multi-key order without a change.
- Sorting by something only a probe knows (dimensions, duration) is left out: a file that has not been read yet has no value. It can be added as a key once the backlog of 1a exists.

## Amendment of 2026-11-24: as built in phase 1a

- **Kind** sorts by the kind's code, A to Z (image, other, video), as board 26 says "A to Z" for it. **File type** is the lower-case text after the last dot; a name without a dot has none and comes first.
- A folder's order is stored as JSON in `dirs.sort_order` (migration `20261124000003_sort_keys`, which also adds and fills `files.ext`). The default order is the setting `defaultOrder`, edited in Settings, section Files.
- The order of a folder belongs to the folder, not to the tab: a tab no longer stores an order of its own.
- Measured on the expanded view of 150,000 files in 300 folders (`sortscale_test.go`): added, newest first 122 ms; kind, file type, size 172 ms; name, then added 99 ms. Within the target for opening a folder; no index beyond the first key is needed.
