# 0035: Sorting by several keys

Status: Accepted. Adds to [0017](0017-storage-layout-and-query-strategy.md) and [0020](0020-explorer-navigation.md).

## Context

One key cannot sort "by kind, newest first inside each" or "by file type, then name".

## Decision

**The order of a folder is a list of up to three keys, each with its own direction.** One key stays the default and one click away.

| Part      | Rule                                                                                  |
|-----------|---------------------------------------------------------------------------------------|
| Keys      | Added, Changed, Name, Size, Kind, File type, Pixels                                   |
| Levels    | One to three; a key is used once                                                      |
| Direction | Per key, named after what it sorts: A to Z, newest first, largest first               |
| Ties      | After the last key, the file's ID, so the order is stable                             |
| Scope     | One default order for all folders; an order picked in a folder belongs to that folder |
| Folders   | Subfolders are listed apart from files, by name                                       |

- **Kind** sorts by its code A to Z (document, image, other, text, video). **File type** is the lower-case text after the last dot, stored in `files.ext`; a name without a dot comes first. **Pixels** is a picture's width times its height (`SortPixels`, [0045](0045-phase-3-merge-review-and-search.md) §8); a file whose size is not known comes last in either direction.
- **The default** is the setting `defaultOrder` ("Added, newest first"), edited in Settings, section Files.
- **A folder's own order**: the toolbar's sort controls and the details view's columns change the open folder's order only. It is stored as JSON in `dirs.sort_order` (beside `files.ext`, the file type the sort reads), kept between starts, and goes when an unused folder is pruned. Subfolders do not inherit it. The order belongs to the folder, not the tab. A folder with its own order shows it in the panel, with "Use the default order".

**In the interface** ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 26):

- The four quick keys stay in the toolbar; "More" opens a panel of levels: a key and a direction per row, "Add a key", "Back to one key".
- With several keys the button names them ("Kind ↑, then Added ↓") and no quick key shows as chosen; a quick key goes back to that key alone.
- In the details view a click on a column sorts by it alone; Shift-click adds it as the next key. The column shows its place and direction.

**In the code:** `contracts.Query` and `api.Filter` carry `Order []SortBy` (a key and a direction); an empty list means "added, newest first". `SortKey` includes `kind`, `ext` and `pixels`. Both stores build the order from the list. The similarity sort stays a single key.

## Consequences

- No index on name, size or modified time. Tried and measured: the first indexing of 150,000 files went from 1.4 to 11.8 s and re-listing a folder of 30,000 from 0.42 to 2.3 s, for a library-wide sort only about twice as fast. The sorts stay within their target without them.
- Only the first key can use an index. Measured on the expanded view of 150,000 files in 300 folders (`sortscale_test.go`): added 122 ms; kind, file type, size 172 ms; name, then added 99 ms. Within the target for opening a folder.
- The viewer walks files in the folder's order, so it follows a multi-key order unchanged.
- Pixels are known only once a file is read, so an unread file sorts last by them. Sorting by a video's length is left out.
