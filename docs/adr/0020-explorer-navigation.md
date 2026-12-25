# 0020: The app is a file explorer; library folders get the full pipeline

Status: Accepted

## Context

The app works as a normal file explorer: any folder, its subfolders, and a folder expanded to everything below it. This widens [0001](0001-build-a-dedicated-reference-library.md); the centre stays a folder of 150,000 images, newest first, instantly.

## Decision

### Navigation

- Any folder on any drive opens; nothing is registered first.
- A sidebar tree: drives, the usual user folders, library folders pinned at the top; nodes load children when opened.
- An address bar with breadcrumbs that can be typed into; back, forward, up; history per tab ([0022](0022-tabs-and-window-chrome.md)).
- The app starts with the tabs it had open, or in the pictures folder the first time; no set-up screen.

### Two ways to show a folder

| View                         | Shows                                            | Order                                    |
|------------------------------|--------------------------------------------------|------------------------------------------|
| Folder ("This folder")       | Subfolders as tiles, then files                  | Folders first, then the chosen sort      |
| Expanded ("With subfolders") | Every file below, one flat list, no folder tiles | The chosen sort; newest first by default |

One toggle switches; the tree has the matching action. The order is up to three sort keys ([0035](0035-sorting-by-several-keys.md)).

### What is shown

- All files, not only media. A file without a picture shows its type's system icon above the type in the grid, the icon alone in the list. Icons are kept by type and size (`/icon/<type>?s=<px>`); only programs, shortcuts and icon files are asked for by file. On Windows the shell gets a plain file's attributes, so no file is opened. Without icons (`ErrNoIcons`) the tile shows the type alone. Such a file opens with its default program.
- The kind filter's choice "Media" (images and video) hides other files, not subfolders. The kind picked is stored with the folder (`dirs.shows`); a folder never filtered shows every kind.
- Hidden and system files are hidden unless a setting shows them. An unreadable folder shows as locked, not empty.
- A folder shows the count of files it holds directly, once listed; no size.

### Two tiers of folder

|                                              | Visited folder                                                                        | Library folder                        |
|----------------------------------------------|---------------------------------------------------------------------------------------|---------------------------------------|
| How it gets there                            | The user opened it                                                                    | Marked as library, itself or a parent |
| Listing stored in `library.db`               | Yes                                                                                   | Yes                                   |
| Thumbnails                                   | For an opened folder at once ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)) | Everything, in the background         |
| Hashes, source, tagger, embeddings, captions | On request, or for files the user tags                                                | Everything, in the background         |
| Watched                                      | While open                                                                            | Always                                |
| Manual tags and notes                        | Allowed                                                                               | Allowed                               |
| Search and similarity                        | What has been processed                                                               | Everything                            |
| Pruned when unused                           | After 30 days without a visit, unless kept                                            | Never                                 |

One code path: a folder is listed into the same tables, and a flag decides whether background jobs and the watcher apply. The library mark covers subfolders; parts are excluded by a list or name patterns in settings, or a `.ignore` file. Where a library folder may be, and files dropped in from Explorer: [0025](0025-library-folder-rules-and-exclusions.md). Network and removable drives are browsable only, never library.

### Listing and the expanded view

- A stored folder shows its stored listing at once, then is re-read and corrected. A first visit lists from disk, filling in progressively.
- The expanded view of a library folder is answered from the database.
- **The walk on demand.** Outside the library the expanded view starts a background walk (`NavAPI.Walk`) while listing what is already stored. It skips library folders, the data folder and excluded folders (setting, pattern, `.ignore`), marks nothing excluded, and writes a long folder in parts of 2,000 files. `walk.progress` reports at most four times a second and at the end; the list follows at most once a second and at the end. Stop (`NavAPI.StopWalk`) ends it between parts; what was written stays. One walk runs for the view on screen: another folder, "This folder" or another tab stops it, coming back walks again; sorting and filtering do not. Measured: 50,000 files in 201 folders in 2.3 seconds.
- Walks do not follow junctions or symbolic links.

### Storage and pruning

- `dirs` holds a parent, a library flag, its modified time on disk as last listed (`dirs.modified_at`, 0 until then; the date of a folder in the details view), last listed and last visited (`dirs.visited_at`). "Everything below" is resolved through the parent links.
- **A visit is opening the folder** (`NavAPI.Open` or `OpenDir`), recorded with `VisitDir`; listing the parent, walking past or showing it in the tree is not. A new row counts as visited. Taking the library mark off visits the folder and all below it ([0025](0025-library-folder-rules-and-exclusions.md)).
- **Pruning** runs a minute after start, then daily. A folder outside the library unvisited for **30 days** loses its rows: files, their jobs, evidence and the rest, and their thumbnails and previews in `thumbs.db`. Nothing on disk is touched. Never pruned: library folders and anything below; a folder open in a tab (from the record of the tabs) or being walked, and anything below; a folder holding a file with tags, a note, a turn ([0042](0042-viewer-transforms.md)), a source, the owner's own description or an answer of the owner's about a face ([0065](0065-recognising-a-person-by-face.md): who it is, not a face, a face drawn, two kept apart, one hidden); one holding a file with another answer of the owner's: a step of a confirmed sequence, a labelled pair or a "not a sequence" ([0061](0061-sequences-and-metadata-files.md)), a group made or taken apart by hand ([0083](0083-file-groups.md)), an answer about duplicates or a labelled batch ([0043](0043-sources-batches-and-file-identity.md)), a look-alike dismissed (what a finder or a model only suggested keeps nothing); a folder with a model rule of its own; a pinned folder and one holding a pinned file ([0041](0041-pinned-items-in-the-sidebar.md)); one holding a file in a collection ([0046](0046-phase-3b-views-undo-export-and-update-path.md)) or the file a tag's picture was cut from ([0078](0078-a-picture-for-a-tag.md)); a folder marked NSFW ([0079](0079-files-and-folders-marked-nsfw.md)); and the folders above a kept one. A pass deletes 200 folders at a time, deepest first, in short transactions, stopping between parts when the app stops.

### File operations

New folder, rename, move, copy, delete to the recycle bin, cut, copy and paste, dragging between folders in the app. A move or rename in the app keeps tags and sources, updated in the same step.

Not done: shell context menu or extensions ("open in Explorer" covers it), network browser, archives as folders, properties dialog, dragging files out. Copy and paste with Explorer goes through Windows code of our own ([0002](0002-go-wails-preact.md)).

## Consequences

- The scanner is a lister for one folder and a walker for a subtree.
- A grid cell has three forms: folder, media, other file.
- Models run only on library folders or on request ([0016](0016-privacy-local-and-remote-producers.md)).
- Expanding a large unstored tree costs a walk on first visit. Library-only or live-only browsing was rejected: useless outside registered folders, or two code paths and no tags outside them.
