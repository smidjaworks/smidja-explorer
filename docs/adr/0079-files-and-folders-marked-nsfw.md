# 0079: Files and folders marked NSFW

Status: Accepted (the owner, on boards 232, 233 and 234, 2026-12-12).

## Context

The owner asked for a category NSFW: files can be marked by hand, and one switch in the settings hides them when browsing. Finding such pictures by a model was dropped before ([plan](../plan.md)). Decided with the boards: folders can be marked too, what is marked is hidden everywhere in the window, counts included, and while it is hidden the window says so.

## Decision

### The mark

- **A file's mark is a tag**, NSFW, of the kind meta, which comes with the app. `tags.builtin` names it, never its name. It is confirmed and taken off like any tag, so undo, the metadata files and the export need nothing new. It cannot be renamed, merged away, given another kind or deleted (`ErrBuiltinTag`); it can have other names. Only the confirmed tag counts: a suggested one hides nothing.
- **A folder's mark is `dirs.nsfw`**, on the folder marked alone. What lies in and below it counts as NSFW by its path, worked out when asked and never copied to the files: a file moved in or out begins or ceases to count at once, and taking the mark off leaves nothing behind. A drive cannot be marked.
- A library that already had a tag of that name keeps it as this one (migration 20261231000150); files with a same-named tag of another kind are marked too.

### Hiding

- **The switch** is the setting `showNsfw`, on from the start. Off, nothing marked reaches the window.
- **Go hides, not the screens.** `Query.Nsfw` (`""`, `hide`, `only`) is the one place a query asks: the confirmed tag, or `dir_id` in a marked folder's subtree. Every read for the window asks `base.Base.Nsfw()` for the choice; a list read another way goes through `ShownFiles` or `ShownOf`; a file or folder asked for by its number is refused (`nsfw_hidden`), naming nothing. When the marks cannot be read, the file is hidden.
- **One test walks every method of every registered service** (`internal/app/nsfwleak*_test.go`) over a library with a marked file and a marked folder, and fails when an answer holds an ID, a name or a path of either. A new method fails it until it is called there or named in `leftOut` with the reason.
- **What stays, without a name:** the history and the file log keep their lines, the UI writing "an NSFW file" for the name left out. A name that clashes with something hidden is refused as taken by something hidden, and Replace is not offered.
- **Groups** (duplicates, look-alikes, faces) are made over every file and filtered when shown; a group with fewer than two left is not shown. A tag's picture cut from a hidden file is not served, and the tag falls back to its face or its icon ([0078](0078-a-picture-for-a-tag.md)).
- **Background work goes on as before.** Its totals count every file and name none that is hidden.

### Outside the window

- **An assistant (MCP)** sees nothing that the window does not show. Besides, NSFW is on the never-send list from the start: marked files, and files in marked folders, are not sent even while the window shows them. The owner can take it off the list (`nsfwSent`).
- **`smidja`, the exports, the copies of the library and the metadata files** are the owner's and hold everything. The export has a line `nsfwFolder` for each marked folder ([0046](0046-phase-3b-views-undo-export-and-update-path.md) §4), and an import marks the folders before it writes a file. The list of the files an import did not find leaves out those the export says are marked.

### Moves in the app

A folder renamed, or moved on one drive, keeps its row and so its mark, its order and its kind filter. One moved to another drive, or into a place that has a folder of its name, goes file by file (`internal/app/feature/browse/follow.go`):

- A folder made at the destination takes the mark, the order and the kind filter of the one it stands for.
- A folder that was there keeps its own. When the one merged into it was marked, or lay in a marked one that was moved, the files moved take the tag NSFW instead, so the files that were there stay as they were. So do those that go only when tried again, and a copy left there by a move that could not take the file from another drive; a folder below that goes whole when tried again takes the mark itself.
- An undo puts the files back into their folder with its mark; the tag the files took stays on them.

### Moves outside the app

The store knows a folder by its path, so a marked folder renamed or moved in Explorer comes back as a new one. Three rules carry the mark over, and each prefers hiding to showing:

- A folder listed for the first time is compared with the marked folders by up to 20 of its files, by name, size and modified time (`internal/index/nsfw.go`). When at least half match and the old folder is gone, it takes the mark before its files are written. Nothing is read while no folder is marked.
- A new file with the size and modified time of a missing one that counted as NSFW takes the tag (`UpsertScan`).
- A new file not read yet takes it when a scan finds the marked one it was gone (`MarkGone`).

A marked folder that is renamed while it is empty, or after every file in it was changed, loses its mark.

### Cost

The marked folders have a partial index and the tag's files their own. A query with the switch off reads both lists once, and with nothing marked both are empty. The plans are tested (`sqlitelib/plan_nsfw_test.go`).

## Alternatives

- **A mark copied to every file of a marked folder**: a write over thousands of files, wrong after each move outside the app, and the folder's mark could not be told from the owner's own when taken off.
- **Each screen hides its own**: the first one forgotten shows them.
- **Encrypting or moving the files**: the app never changes the owner's files. They stay on the disk, where anyone can open them, and the setting says so.

## Consequences

- A new read for the window takes an `NsfwChoice`, or fails the leak test.
- The sums of background work can tell that more files exist than the lists show.
