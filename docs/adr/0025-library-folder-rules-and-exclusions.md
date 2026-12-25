# 0025: Where a library folder may be, and what it skips

Status: Accepted.

## Context

[0020](0020-explorer-navigation.md) lets any folder be browsed and some be marked as library folders, which get the scan, the watcher and the full pipeline.

## Decision

### Where a library folder may be

- Only on a fixed local drive. A folder on a network share or removable drive is refused with the reason; it can still be browsed like any folder (thumbnails, and tags and notes by hand, but no background work).
- Refused when it is the data folder, inside it, or a parent of it (`library_in_data`), and the same for the models folder (`library_in_models`). The data and models folders are refused the other way too: neither moves into a library folder or above one (`move_in_library`, `move_holds_library`). The three never overlap; one check of it, `contracts.FirstOverlap` (board 160). An overlap made before these refusals is said on Settings › Folders, one banner each with the way to the section that moves the folder; nothing is refused or moved for it at the start, and the file log decides by the innermost folder meanwhile ([0050](0050-one-gateway-for-file-operations.md) §6). The models folder inside the data folder, or the other way, stays allowed: both hold only the app's files, each removed by its own names.
- Refused when it is inside a library folder: it is in the library already. Adding a folder that holds library folders takes them in: the marks below it are removed, so the list shows the one folder.
- Removing a library folder deletes nothing, on disk or in the database; its rows stay as those of a visited folder.
- On an absent fixed drive the folder is greyed out, its rows kept, no scan run.
- A library folder is walked in full when added and at every start, in the background, one folder at a time. A folder below the root that cannot be read is skipped and keeps its rows. Once walked, it is watched ([0037](0037-watching-library-folders.md)).

### Three ways to leave something out

| Way              | Where                                      | Meaning                                                                          |
|------------------|--------------------------------------------|----------------------------------------------------------------------------------|
| Excluded folders | Settings, per library folder               | These subfolders are not part of the library                                     |
| Name patterns    | Settings, one list for all library folders | A folder or file whose own name matches is skipped                               |
| A `.ignore` file | Inside a folder                            | The folder holding it, and everything below, is skipped. Its content is not read |

- **The mark** is the column `dirs.excluded`: `setting`, `pattern` or `ignore`, empty when not excluded. The listing of the parent sets it by the rules, only inside a library folder. A folder is in the library when a library folder is above it and no marked folder comes first on the way up; a library folder itself is never excluded.
- **The walk** does not enter a marked folder, so nothing below it is listed, probed or queued. The folder keeps its row, shows in the tree, and opening it lists it as any folder outside the library. Rows that become excluded keep their notes; nothing is deleted from disk.
- **Names** match in any case, with `*` and `?` and no other special character; a name with `\` or `/` is refused. A matching folder is marked `pattern`. A matching file is still listed and can be opened, but the backlog does not queue it.
- **Changes** to the folders or names are stored as settings and walk every library folder again, which sets the marks. Choosing an excluded folder is refused unless it is inside a library folder and is not one. A folder chosen stays chosen when the app renames or moves it, or a folder above it, and when that is undone; merged into a folder that was there it is not, as that one is in the library as the owner has it.
- **A `.ignore` file** that comes or goes is seen by the watch: when a folder's mark differs from what the rules now say, the parent is listed again, and a folder back in the library is walked. The settings list folders with a `.ignore` file; their button shows the file in Explorer. The app never deletes it ([0033](0033-deleting-is-an-option-with-guards.md)).
- The file counts of the library folders and the backlog's walk leave out excluded folders; the expanded view of a folder still shows them.

### Hidden and system files

The switch "Show hidden and system files" sits at the end of the library folders in the settings (board 7), off on a new library ([0020](0020-explorer-navigation.md)).

- Every listing stores hidden and system files and folders, marked in `files.hidden` and `dirs.hidden`, whatever the switch says. A query leaves out a marked file unless it asks for hidden files (`Query.ShowHidden`); a recursive query also leaves out everything below a marked folder. The tree and folder tiles leave out marked folders. The app puts the switch into every query for the screen, the file counts of the library folders and the backlog.
- A mark, not a skip, so turning the switch off never marks hidden files missing; their tags and notes stay.
- The walk enters a hidden folder only while the switch is on. Turning it on walks every library folder again; turning it off walks nothing and marks nothing missing. The watch ignores changes below a hidden folder while the switch is off.

### Files dropped in from Explorer

Files and folders dragged from Explorer onto a folder, the grid or a tab are copied into that folder, the same operation as paste with the same progress and name-clash handling ([0020](0020-explorer-navigation.md)). Dragging files out of the app is not supported.

## Alternatives considered

Rejected: library folders on removable or network drives (offline handling, slow listing, unreliable change notices); `.gitignore`-style patterns in `.ignore` (left for later); excluding by tag or file type (a browser filter, not a scanner rule).

## Consequences

- The settings screen has the exclusion list and patterns (board 19), with the message shown when a folder is refused.
- The platform layer tells a fixed drive from a removable or network one ([0011](0011-windows-first-portable.md)).
- A large excluded folder costs nothing to scan.
