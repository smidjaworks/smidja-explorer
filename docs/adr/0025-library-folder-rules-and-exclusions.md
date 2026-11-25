# 0025: Where a library folder may be, and what it skips

Status: Accepted (2026-11-23), at the owner's decision.

## Context

[0020](0020-explorer-navigation.md) lets any folder be browsed and lets the owner mark some as library folders, which get the scan, the watcher and the full pipeline. It left three points open: whether a network or removable drive can hold a library folder, whether part of a library folder can be left out, and how files reach a folder from outside the app.

## Decision

### Only fixed local drives

A library folder must be on a fixed local drive. Marking a folder on a network share or a removable drive is refused, with the reason shown. Such folders can still be opened and browsed like any other folder: thumbnails, no tags, no background work.

A library folder is also refused when it is the data folder, inside it, or a parent of it.

A fixed drive can still be absent, for example an internal drive that failed or was unplugged. That case stays as designed: the folder is greyed out, its rows are kept and no scan runs.

### Three ways to leave something out

| Way | Where | Meaning |
|---|---|---|
| Excluded folders | Settings, per library folder | These subfolders are not part of the library |
| Name patterns | Settings, one list for all library folders | A folder or file whose name matches is skipped. Simple wildcards: `*` and `?`, matched against the name, not the path |
| A `.ignore` file | Inside a folder | The folder that holds it, and everything below, is skipped. In the first version its content is not read |

- The scanner and the watcher skip what is excluded; nothing below it is hashed, tagged or embedded.
- An excluded folder is still shown in the tree and can be opened. It behaves like a folder outside the library.
- Excluding a folder that already has rows marks those rows as outside the library. Their notes are kept, in case the exclusion is undone. Nothing is deleted from disk.
- Hidden and system folders are skipped by the scan unless the "show hidden files" setting is on.

### Files dropped in from Explorer

Files and folders dragged from Explorer onto a folder, the grid or a tab are copied into that folder. It is the same operation as paste, with the same progress and name-clash handling ([0020](0020-explorer-navigation.md)). Dragging files out of the app to another program is not supported.

## Alternatives considered

- **Library folders on removable or network drives**: wanted by some users of such tools, but it brings offline handling, slow listing and unreliable change notices. The owner does not want it.
- **Patterns in `.ignore`, as in a `.gitignore`**: more power, and a parser to write and explain. Left for later; the file's presence is enough to start with.
- **Excluding by tag or by file type**: that is a filter in the browser, not a rule for the scanner.

## Consequences

- The settings screen gains the exclusion list and the patterns. Drawn as board 19, with the message shown when a folder is refused.
- The platform layer must tell a fixed drive from a removable or network one ([0011](0011-windows-first-portable.md)).
- The scanner checks the exclusions before it descends, so a large excluded folder costs nothing.
- A `.ignore` file that appears or disappears is a change the watcher must act on.
- Phase 1a for the drive rule and the exclusions; phase 1b for files dropped in.

## Amended 2026-11-24 (library folders inside one another, and the walk)

Decided while the library folders were built:

- A folder inside a library folder is refused, with the reason: it is in the library already.
- Adding a folder that holds library folders takes them in: the marks below it are removed, so the list shows the one folder.
- Removing a library folder deletes nothing, on disk or in the database. Its rows stay, as those of a folder that was visited.
- A library folder is walked in full when it is added and at every start, in the background, one folder at a time. A folder below the root that cannot be read is skipped and keeps its rows.
- Until the watcher exists, a change on disk is found by the next start, or when the folder is opened. (Replaced by [0037](0037-watching-library-folders.md): a library folder is watched once it has been walked.)

## Amended 2026-11-25: exclusions as built

- **The mark** is the column `dirs.excluded`: `setting`, `pattern` or `ignore`, empty when the folder is not excluded. The listing of the parent sets it, by the rules, only inside a library folder. A folder is in the library when a library folder is above it and no marked folder comes first on the way up; a library folder itself is never excluded.
- **The walk** does not go into a marked folder, so nothing below it is listed, probed or queued. The folder keeps its row and shows in the tree; opening it lists it as any folder outside the library.
- **Names** match a folder's or a file's own name, in any case, with `*` and `?` and no other special character. A name with `\` or `/` is refused. A matching folder is marked `pattern`. A matching file is still listed in its folder, so it can be seen and opened, but the backlog does not queue it.
- **Changes** to the folders or the names are stored as settings and walk every library folder again, which sets the marks. Choosing a folder is refused unless it is inside a library folder and is not one.
- **A `.ignore` file** that comes or goes is seen by the watch: when a folder's mark differs from what the rules now say, the parent is listed again, and a folder back in the library is walked. The settings list folders with a `.ignore` file; their button shows the file in Explorer. The app never deletes it ([0033](0033-deleting-is-an-option-with-guards.md)).
- The file counts of the library folders and the backlog's walk leave out the excluded folders; the expanded view of a folder still shows them.

## Amended 2026-11-25: hidden and system files

The switch "Show hidden and system files" sits at the end of the library folders in the settings (board 7). It is off on a new library ([0020](0020-explorer-navigation.md)).

- **The mark.** Every listing stores hidden and system files and folders, with the columns `files.hidden` and `dirs.hidden`, whatever the switch says. A query leaves out a marked file unless it asks for hidden files (`Query.ShowHidden`); a recursive query, in the library or not, also leaves out everything below a marked folder. The tree and the folder tiles leave out marked folders. The app puts the switch into every query it makes for the screen, the file counts of the library folders and the backlog.
- **Why a mark and not a skip.** With a skip, turning the switch off would make the next listing find the hidden files gone and mark them missing, filling the list of missing files (board 18) with files that are on disk. With the mark, turning it off only hides the rows; their tags and notes stay, and turning it on shows them again.
- **The walk** goes into a hidden folder only while the switch is on, as before. Turning the switch on walks every library folder again, so what is in hidden folders gets its rows; turning it off walks nothing and marks nothing missing. The watch leaves out changes below a hidden folder while the switch is off.
