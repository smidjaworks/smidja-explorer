# 0020: The app is a file explorer; library folders get the full pipeline

Status: Accepted in principle (2026-11-22). The owner asked for the capability; the details below are a proposal.

## Context

The earlier documents assumed the app indexes a few chosen "library folders" and shows their contents as one list. The owner wants it to work as a normal file explorer: go into any folder and its subfolders, and expand a folder to see everything in it and in all its subfolders.

This widens [0001](0001-build-a-dedicated-reference-library.md). The original problem stays the centre: a folder of 150,000 images, newest first, instantly.

## Decision

### Navigation

- Any folder on any drive can be opened. Nothing has to be registered first.
- A folder tree in the sidebar: drives, the usual user folders, and library folders pinned at the top. Nodes load their children when opened.
- An address bar with breadcrumbs that can also be typed into; back, forward and up; a history per tab ([0022](0022-tabs-and-window-chrome.md)).
- The app starts with the tabs it had open, or in the pictures folder the first time.

### Two ways to show a folder

| View | Shows | Order |
|---|---|---|
| Folder | The folder's own subfolders as tiles, then its files | Folders first, then the chosen sort |
| Expanded | Every file in the folder and in all its subfolders, as one flat list, with no folder tiles | The chosen sort; newest first by default |

One toggle switches between them. The expanded view is the original use case made general: point it at the downloads folder and the newest file anywhere below it is at the top.

The tree has the matching action: expand a node and all nodes below it.

### What is shown

- All files, not only media. A file the app cannot preview shows the system's icon for its type (a plain tile until phase 1b), and opens with its default program.
- A filter narrows to media only; it is off in folder view and can be remembered per folder.
- Hidden and system files are hidden unless a setting shows them.
- A folder that cannot be read shows as locked, not as empty.

### Two tiers of folder

Every folder the user opens is listed and stored. What differs is how much work the app does for it.

| | Visited folder | Library folder |
|---|---|---|
| How it gets there | The user opened it | The user marked it, or a parent of it, as library |
| Listing stored in `library.db` | Yes | Yes |
| Thumbnails | For what has been on screen | For everything, in the background |
| Hashes, source, tagger, embeddings, captions | Only on request, or for files the user tags | For everything, in the background |
| Watched for changes | While it is open | Always |
| Manual tags and notes | Allowed | Allowed |
| Search and similarity across it | Only what has been processed | Everything |
| Removed from the database when unused | After a period, unless a file in it has tags, notes or a source | Never |

One code path serves both: a folder is listed into the same tables, and a flag on the folder decides whether background jobs and the watcher apply. Marking a folder as library covers its subfolders.

### Listing and the expanded view

- Opening a folder that is already stored shows the stored listing at once, then re-reads the directory and corrects it.
- Opening a folder for the first time lists it from disk; a large folder fills in progressively.
- The expanded view of a library folder is answered from the database.
- The expanded view of a folder that is not stored walks the tree in the background. Results arrive as they are found, the status bar shows the count and a way to stop, and the order settles when the walk ends.
- The walk does not follow junctions or symbolic links, so it cannot loop.

### Storage

- `dirs` gains a parent, a library flag, when it was last listed and when it was last visited.
- "This folder and everything below it" is resolved through the parent links.
- Rows of visited folders that hold no user data are pruned after a period, with their thumbnails. This keeps a walk through a system drive from growing the database forever.

### File operations

Being an explorer makes these first-class: new folder, rename, move, copy, delete to the recycle bin, cut, copy and paste, and dragging between folders inside the app. A move or rename done inside the app keeps tags and sources, because the database is updated in the same step.

### What it will not do

- No shell context menu and no shell extensions. An "open in Explorer" action covers the rest.
- No network browser, no archives opened as folders, no properties dialog.
- Copy and paste of files between the app and Explorer, need custom Windows code and are left for later. Dragging files out is not supported (decided 2026-11-23).

## Alternatives considered

- **Library folders only** (the previous design): simplest, but the app is useless outside the folders registered in advance, and the owner asked for the opposite.
- **Browse live from disk and store nothing outside library folders**: no database growth, but two code paths for every screen, no thumbnail reuse, and tags could not be put on a file outside a library folder.
- **Process every visited folder fully**: uniform, but opening a system folder once would queue model work on thousands of unrelated files.

## Consequences

- Phase 1 grows: the tree, the address bar, history, folder tiles, the expanded view, system icons and the basic file operations all belong to it. It was therefore split on 2026-11-23: navigation and the expanded view of library folders are 1a; the on-demand walk, pruning, system icons and file operations other than delete are 1b ([plan](../plan.md#phases)).
- First run needs no set-up screen: the app opens in the user's pictures folder and the owner marks library folders when they want the full pipeline.
- The scanner becomes two things: a lister for one folder, and a walker for a subtree.
- The grid shows folders, media and other files together, so a cell has three forms.
- Privacy is unchanged for visited folders: models run only on library folders or on request ([0016](0016-privacy-local-and-remote-producers.md)).
- Opening or expanding a very large tree that is not stored has a cost on first visit that the database cannot hide. It has not been measured.
- The question "is the folder flat or does it have subfolders" no longer matters: both are handled.

## Not decided

| Question | Needed by |
|---|---|
| How long an unused visited folder is kept before pruning | Answered 2026-11-25: 30 days without a visit (amendment below) |
| Whether marking a parent as library can exclude a subfolder | Answered 2026-11-23: yes, by a list or name patterns in settings, or a `.ignore` file in the folder |
| Whether network and removable drives are listed only, or can be library folders | Answered 2026-11-23: listed and browsable only; never library folders |
| How folder sizes and item counts are shown, since computing them means walking | Answered 2026-11-25: the count of the files a folder holds directly, once listed; no size |
| Whether tabs or two panes are wanted | Answered 2026-11-23: tabs, in phase 1a ([0022](0022-tabs-and-window-chrome.md)). History is per tab, not per window; the app restores its tabs at start; files without a preview show a plain tile in 1a and the system icon from 1b |

## Amended 2026-11-23

- Where a library folder may be, how parts of it are excluded, and files dropped in from Explorer: [0025](0025-library-folder-rules-and-exclusions.md).
- Thumbnails for an opened folder are made at once, library or not: [0026](0026-thumbnail-sizes-and-on-screen-priority.md).
- A file with no preview shows a plain tile in phase 1a and the system icon from phase 1b.

## Amended 2026-11-24 (sorting)

[0035](0035-sorting-by-several-keys.md) makes the order of a folder a list of up to three keys, each with its own direction, with Kind and File type as new keys. One key stays the default. Only the first key can use an index.

## Amended 2026-11-25 (the walk on demand and pruning, phase 1b)

**The expanded view outside the library.** "With subfolders" is offered on every folder. On a folder outside the library, showing it starts a walk of everything below (`NavAPI.Walk`), in the background, while the view lists what the library already holds. The walk is the library walk with three differences: it does not go into a library folder (its own walk and watch keep it stored), the data folder, or a folder the exclusions name (setting, pattern, `.ignore`); it marks nothing as excluded; and it writes a long folder in parts of 2,000 files. `walk.progress` says how many files in how many folders it has found, at most four times a second, and once more when it is done; the list follows it at most once a second and at its end. Stop (`NavAPI.StopWalk`) ends the walk between two parts; what it wrote stays listed. One walk runs for the view on screen: going to another folder, back to "This folder" or to another tab stops it, and coming back walks again. Sorting and filtering do not. On a generated tree of 50,000 empty files in 201 folders, over SQLite, the whole walk took 2.3 seconds, and a walk stopped after its third report kept its 10,000 files listed.

**Pruning.** The question in "Not decided" is answered: a folder outside the library that has not been visited for **30 days** is pruned. Opening a folder, or listing its parent, counts as a visit (`dirs.visited_at`, which the schema has had since its first migration); listing the parent no longer does, by the amendment "what counts as a visit" below. A pass runs a minute after the start and then once a day while the app runs, in the background. It removes the rows of those folders: their files, the files' jobs, evidence and everything else stored for them, and their thumbnails and previews in `thumbs.db`. Nothing on disk is touched. A pass never removes:

- a library folder, or any folder below one, excluded or not;
- a folder open in a tab (from the record of the tabs) or being walked, or any folder below it;
- a folder that holds a file with tags, a note or a source.

The folders above a kept folder are kept too, so its path stays whole.

## Amended 2026-11-25 (system icons and the media-only filter, phase 1b)

- **System icons.** A file without a picture shows the system's icon of its type, centred above the type, in the grid; the list view shows the icon alone. The icon belongs to the type, so it is asked for and kept by the type and size (`/icon/<type>?s=<px>`); only programs, shortcuts and icon files, whose every file has an icon of its own, are asked for by the file. On Windows the shell is told the attributes of a plain file, so asking opens no file. A system without icons answers that it has none (`ErrNoIcons`), and the tile keeps the type alone, as in 1a.
- **Media only** is a choice of the kind filter, "Media": images and video together. It hides the other files, not the subfolders.
- **Remembered per folder.** The kind picked in a folder is stored with the folder (`dirs.shows`, a new column) and comes back when the folder is opened again; a folder never filtered shows every kind, which is what "off" means above. This replaces the 1a rule that the kind stays as the owner goes to another folder. A visited folder that is pruned forgets it with the rest of its row.

## Amended 2026-11-25 (what counts as a visit)

The pruning amendment above counted listing a folder's parent as a visit of it. That kept almost everything: every listing of a folder, and every walk of an expanded view, passes all the folders below, so a folder opened once kept its whole tree for as long as its parent was looked at. It also cost a write per subfolder per listing.

**A visit is opening the folder** (`NavAPI.Open` or `OpenDir`): the store records it with `VisitDir`. Listing the parent, walking past the folder or showing it in the tree is no visit. A folder's row counts as visited when it is first created, so a folder just listed is not pruned at its first pass. A library folder needs no visits: it and everything below it are kept as before. Taking the library mark off a folder visits it and every folder below it, so they get the whole 30 days ([0025](0025-library-folder-rules-and-exclusions.md): its rows stay, as those of a visited folder).

A pass deletes 200 folders at a time, each part in a short transaction, the deepest folders first, and stops between two parts when the app stops; what went before stays gone, with its thumbnails.
