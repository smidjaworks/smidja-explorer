# The Wails part: shell and UI

Everything between the user's screen and the Go core: the Preact frontend and the thin Go layer that connects it to the rest of the app ([diagram](diagrams/wails-app.svg)). Wails v3 and Preact 11 are [ADR 0002](adr/0002-go-wails-preact.md); the three channels (calls, events, routes) are [ADR 0019](adr/0019-ui-to-app-communication.md) ([diagram](diagrams/ui-bridge.svg)); the call surface is [internal/api](../internal/api).

## The three layers

| Layer | Written by | What it is |
|---|---|---|
| Frontend | Us | Preact and TypeScript, built by Vite, embedded in the app binary |
| Wails v3 runtime | Wails | Window, webview, generated bindings, event bus, asset server |
| Go shell | Us | Services, event hub, HTTP routes, lifecycle. It translates; it holds no logic |

The Go core (library, scheduler, governor, worker client) knows nothing about Wails; only the shell imports it.

## Go shell: parts

| Part | Does |
|---|---|
| Entry point | Embedded UI, services, routes, single instance, main window |
| Services | One per area of the UI, registered in `services` in `shell.go`, with `models.Service` beside them; Startup only in the start-up window. Listed under [Services](#services) |
| DTO and error mapping | Store types to UI types and back; core errors to `APIError` codes through `MarshalError` |
| Event hub, routes | Below |
| Window state | No system title bar ([ADR 0022](adr/0022-tabs-and-window-chrome.md)); bounds and maximised state saved and restored, a position off every screen ignored |
| Tray and lifetime | The icon by the clock and its menu (`tray.go`); closing hides the window, its webview closed after 5 minutes hidden and built again on opening (`window.go`); below and [ADR 0040](adr/0040-the-app-keeps-running-in-the-tray.md) |
| Native actions | Folder picker, reveal, open, context menus from Wails; the recycle bin is ours |
| Logging | One rotating log for the shell, the core and the worker's stderr |

### Start-up order

The app opens in the last folder shown, or the pictures folder the first time; nothing needs a folder chosen first.

1. Check the WebView2 runtime; without it a message box offers the download and the app ends. Read `data-folder.json` in the default data folder (the system's, or `REFLIB_DATA`), which names the data folder the owner chose ([ADR 0017](adr/0017-storage-layout-and-query-strategy.md)). `REFLIB_PLACES` replaces the places of the tree.
2. Check the data folder and each database's schema without changing it (`sqlitedb.Schema.State`). A start-up window takes the place of the main window when the folder cannot be reached, has no library, holds a database newer than the app (nothing is opened), or one that is older: then `library.db` is copied, the migrations run with progress, and the app starts again; on failure the copy is put back ([plan](plan.md#states-every-1a-screen-must-draw)).
3. Take the single-instance lock, one per data folder. A second launch brings the first window forward (building it again if its webview was closed) and exits before it opens a database; one started with `--tray` shows nothing.
4. Open the log `logs/reflib.log`, with the worker's stderr a line at a time under its process ID. At 5 MB it becomes `reflib.old.log`. A Go runtime crash goes to `logs/crash.log`.
5. Open `library.db` and `thumbs.db`; run migrations; reset jobs left "running".
6. Start the worker and send `hello`. A worker that fails to start does not stop the app: browsing works from stored thumbnails and the UI shows the worker state.
7. Start the governor, the pruner and the thumbnail backlog.
8. Queue the walks of the library folders; each is watched once walked.
9. Hand the tray the state of the background work and the text the UI sent last time; the icon appears once it has text.
10. Show the window. The UI calls `Boot()` once, restores the saved tabs and lists the active one's folder, then sends the tray's text (`SetTray`). Started with `--tray` (Windows does so when "Start with Windows" is on), no window is built while the tray has text from an earlier start; the clean-up of the thumbnails is started then instead of at the first screen.

Only steps 1 to 5 delay the first frame.

### Closing, the tray and quitting

[ADR 0040](adr/0040-the-app-keeps-running-in-the-tray.md), board 33. The app ends only by Quit; closing the window is not quitting.

- **Closing** the window (its button, Alt+F4, the taskbar) is cancelled in a hook on `WindowClosing`, and `Core.WindowClosing` decides: hide it, ask the first time (`app.request` `ask_close`, answered by `AnswerClose`), or quit when the setting says Quit. `Options.Windows.DisableQuitOnLastWindowClosed` keeps the app running with no window.
- **Hidden for 5 minutes**, the window is closed with its webview and the event gate shut. Opening it (a tray click, Open, a second launch, a question) builds a new window at the kept place; its page boots, restores the tabs and gets what was asked meanwhile in `BootInfo.Requests`.
- **The tray** reads the background work from the same events the UI gets (`jobs.progress`, `background.state`, `worker.state`), before the gate, and shows them at most twice a second with the UI's text (`app.Tray` in `internal/app/tray.go`).
- **Quit** (the tray's menu, Ctrl+Q through `AppAPI.Quit`) ends the app at once, or, while a copy or move has not ended, shows the window and asks (`ask_quit`, answered by `QuitNow`). Quitting runs the shutdown below; from then on the window is never shown again and every close goes through.

### Shutdown order

Drawn in [background work](diagrams/background.svg).

1. Leave sight (`leaveSight`, `quit.go`): save the window's normal bounds and maximised state in `window.json` in the data folder, hide the tray icon and close the windows, waiting at most 2 seconds. From here no event is sent to a page (`shell.send`).
2. Stop the parts below off Wails' loop, then call Wails' `Quit`, whose shutdown finds them stopped. Run on the loop, the stop would freeze the window and could wait on an event that waits on the loop.
3. Stop the governor and the transfers (a copy stops at a whole file), the watch of the open folder, the reading of sources, the merge, the hasher, the palettes and the search indexer, the library watches and the walks, then the background work in dependency order: the pruner, the thumbnail-setting refills, the backlog, the clean-up of `thumbs.db`, the thumbnails being made, and the unsent `thumbs.ready`, `tags.changed` and `sources.changed` events. Each part cancels what it runs and waits for it.
4. Close the worker's stdin; wait up to a second (`workerGrace`), then kill it: the jobs with it have stopped and go back in the queue, and a model call it is deep in would hold it for many seconds. `llama-server` is killed with the model work, the stop waiting at most 3 seconds for it.
5. Flush and close `thumbs.db`, then `library.db`.
6. Close the log.

The same steps run whichever way the app quits: Quit in the tray's menu, Ctrl+Q, Quit instead at the first close, closing the window with the setting on Quit, or a restart after moving the data folder; and once more, doing nothing, after Wails' `Run` returns. A restart runs the stop inside Wails' `Quit`, so the lock of the single instance goes right after it, as the new copy starts. A part that takes more than half a second to stop is named in the log (`stopping the backlog took 2.1s`). After 10 seconds (`shutdownLimit`) the app kills the worker and the model servers it started, by their process handles, and exits all the same; SQLite keeps the databases whole. A long write waits only for its current transaction.

When the app starts itself again (after a database update in the start-up window, or after moving the data folder), the new copy is a separate process. Under `wails3 dev`, which watches only the process it started and stops its dev server when that one ends, the old process stays until the new copy ends and lends it its console; a rebuild ends both. Before its Quit it closes its windows and waits until Wails has destroyed them (`closeBeforeWaiting`): Wails' Quit closes them only through an event whose handler needs the message loop Quit ends, so a window left to it would stay on screen as "Not Responding" (its tray icon goes within Quit). A built app does not wait and does not close them first. The start-up window's single-instance lock is per data folder (`instanceID` plus `-startup`): Wails v3.1.0 on Windows never closes the handle of its lock's mutex, so the waiting process holds the lock until it ends.

The dev watcher ignores every path holding `.claude` (`build/config.yml`), so `wails3 dev` run inside a worktree under `.claude/worktrees/` never rebuilds; to try hot reload from a branch, check it out (detached) in a folder outside `.claude`.

### Services

- **Thin.** Validate input, call the core, map the result.
- **Fast.** A call returns within tens of milliseconds; longer work is a job that reports through events. A read that can be slow takes a context and is cancelled when the UI drops it: the listings, `Query`, the pins, the pages of groups and the searches by vector (the list is in `internal/api/doc.go`). The system's dialogs wait for the owner.
- **Concurrent.** Calls can overlap, so services hold no state of their own.
- **Paths enter in few places.** The UI names files and folders by ID. Paths are accepted only by `NavAPI.Open`, the folder settings (`AddLibraryDir`, `RemoveLibraryDir`, `ExcludeDir`, `IncludeDir`, `ShowIgnoreFile`), a pin pointed at another folder (`PinAPI.PointAt`), the data folder (`AppAPI.MoveDataFolder`, `StartupAPI.StartNew`), the models folder, an export file and a folder to import, each picked with the system's dialog, and files dropped in from Explorer, which arrive through the window's `WindowFilesDropped` event with the drop target's `data-drop-dir` (folder ID) or `data-drop-path` (a tab's folder) or `data-drop-pin` (the place in the pins, which pins the dropped folders and files instead of copying them) and `data-drop-move` (kept in step with Shift); Go checks the folder before the copy or move starts.

The interfaces in [internal/api](../internal/api) are the source of truth: each method's comment there says what it takes, returns and refuses, and which events it sends. One line per interface:

| Interface | What the UI does through it |
|---|---|
| `AppAPI`, `TrayAPI` | Boot, diagnostics, the log, the data folder and its move, licences; the tray's text, the first close and Quit ([0040](adr/0040-the-app-keeps-running-in-the-tray.md)) |
| `StartupAPI` | Only in the start-up window: a data folder out of reach or being moved, databases to update or check ([0017](adr/0017-storage-layout-and-query-strategy.md), [0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)) |
| `NavAPI` | The tree, opening a folder, its order and filter, a walk of a folder outside the library ([0020](adr/0020-explorer-navigation.md)) |
| `LibraryAPI`, `DuplicatesAPI` | The query behind every grid with search ([0045](adr/0045-phase-3-merge-review-and-search.md)), a sentence among its terms (`like:`, [0059](adr/0059-model-contracts-and-search-by-meaning.md)), rows, details and metadata, notes, turns, delete, missing files, identity choices; duplicate groups and their answers ([0043](adr/0043-sources-batches-and-file-identity.md)) |
| `FileOpsAPI` | New folder, rename, copy and move with the clash question, copy from subfolders |
| `FolderImportAPI` | Import from a folder with tags, its result kept ([0052](adr/0052-import-from-a-folder-and-copy-from-subfolders.md)) |
| `TagAPI`, `ComparisonAPI` | Tags by hand, the tag manager, which files a tag is for, tags in view; the comparison of taggers ([0034](adr/0034-tags-added-by-hand.md), [0049](adr/0049-tag-identity-aliases-and-relations.md), [0053](adr/0053-a-tag-says-which-files-it-is-for.md)) |
| `ReviewAPI` | Review's counts, groups and answers, a file's suggestions with their evidence ([0045](adr/0045-phase-3-merge-review-and-search.md), [0051](adr/0051-keep-the-last-count-recount-in-the-background.md)) |
| `SourceAPI` | Sites, batches and their labels, a file's source ([0043](adr/0043-sources-batches-and-file-identity.md)) |
| `PinAPI` | The sidebar's pins ([0041](adr/0041-pinned-items-in-the-sidebar.md)) |
| `ViewAPI`, `CollectionAPI` | Saved views, Favourites and collections ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)) |
| `UndoAPI` | Undo, redo and History ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)) |
| `ExportAPI` | Export and import of the owner's work ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)) |
| `JobAPI` | The Queue: status, pauses per kind, Resume now, Run now, failures and retries, the worker ([0021](adr/0021-activity-aware-background-work.md), [0048](adr/0048-one-line-per-kind-of-background-work.md)) |
| `SettingsAPI` | Every setting, library folders and exclusions, the governor's limits, which tags show, the lists' sorts, the tile size |
| `LookalikeAPI`, `OutsideAPI` | Find similar and look-alike groups ([0047](adr/0047-phase-4-fast-models.md) §5, §7); an image from outside the library, pasted, chosen or dropped ([0055](adr/0055-find-similar-from-anywhere.md)) |
| `PaletteAPI` | A file's colour palette and the files with a palette like it ([0057](adr/0057-colour-palette-and-search-by-colour.md)); search by a colour is `color:` in the search's text |
| `RoleAPI` | A folder's rule for the photo tagger ([0047](adr/0047-phase-4-fast-models.md) §3) |
| `ModelAPI`, `ModelScreenAPI` | The models and the GPU pack: download, licences, select, the models folder (`models.Service`, [0047](adr/0047-phase-4-fast-models.md) §16) |
| `FileLogAPI` | The file log's entries and summary ([0050](adr/0050-one-gateway-for-file-operations.md)) |
| `StorageAPI` | Settings › Storage, what the library takes on disk (board 70) |
| `EndpointAPI` | Phase 5: an own server's address for descriptions; not registered yet |

The services registered are listed in `services` in `shell.go`, with `models.Service` beside them; the start-up window registers only its own.

### Event hub

The main events; every event's name is an `Ev…` constant in [internal/api](../internal/api), with its payload type beside it.

| Event | Payload | Sent when | UI reaction |
|---|---|---|---|
| `files.changed` | Added, removed, changed IDs, or `reset` | With `reset` after a library folder was walked | Re-run the query if affected |
| `thumbs.ready` | File IDs or `reset` | A thumbnail was stored (route, backlog, refill) | A tile shown as its type loads again; a row failed for good is read again |
| `tags.changed` | File IDs or `reset` | A tag was put on or taken off, confirmed or rejected in review, or the merge changed a file's suggestions or items; `reset` after a change in the tag manager | Those rows, sidebar tags, tag editor counts and the viewer's panel are read again; a tag-filtered folder is listed again; the vocabulary and the tag manager only on `reset` (a tag renamed, merged or deleted): their uses follow `counts.changed` |
| `sources.changed` | `reset` | A pass of the reading of sources stored what it read or grouped the whole library; a batch was labelled | The sidebar's batches and the viewer's source read again; the sites come with `counts.changed` |
| `counts.changed` | `asOf`, the write sequence the round counted; `review` (suggestions, unsure items, conflicts, new names, check again, total, files, waiting, with its `asOf`) and `sites` with their values, null when unchanged; `tagUses`, `suggested`, `inView` when those changed, to be read again | A recount round changed a count: 200 ms after a burst of writes settles, at most 1 s after its first ([0051](adr/0051-keep-the-last-count-recount-in-the-background.md)); the review counts also once the round is as of an answer, changed or not | The sidebar row "To review" and the review screen's tabs, the viewer's suggestions |
| `pins.changed` | Revision | A pin was added, changed, moved or taken off; a rename or move in the app changed a pinned path | The pins read again |
| `views.changed` | Revision | A saved view was saved, changed, moved or deleted, by the owner or an undo | The saved views read again |
| `collections.changed` | Revision | A collection was made, changed, moved or deleted, or files added, removed or reordered, by the owner or an undo | The collections and their counts read again |
| `undo.changed` | Revision | A step was made, undone or done again, or the purge dropped old ones | The menus' Undo and Redo and the History tab read `UndoAPI.History` again |
| `storage.measured` | Revision | The slow part of a measurement of Settings › Storage is there | The page reads `StorageAPI.Storage` again |
| `transfer.progress` | Phase, files and bytes, the clash, failures | Each phase change; at most 10 a second | Progress dialog or pill, clash question, toast, failure banner |
| `jobs.progress` | Status per job kind, done since the queue was empty | At most 4 a second while running; when empty or paused | Queue screen, status pill |
| `background.state` | Runs or not, and why | Pause, resume, the governor, a failed write, `TryAgain` | Status pill |
| `thumbs.cleanup` | Running, last end, files and bytes freed | A clean-up starts or ends | Settings › Data and thumbnails |
| `search.index` | Library files, how many the index covers | While the search indexer writes rows, at most once a second; when a pass ends | "The index covers N of M files" under the search field (board 37) |
| `worker.state` | State, restart count | Start, crash, recovery | Status line |
| `dirs.changed` | Folder IDs | The watcher listed them again ([ADR 0037](adr/0037-watching-library-folders.md)) | The open folder read again, keeping place and selection; those tree nodes too |
| `library.scan` | Path, state (waiting, scanning, ready, watching, missing, failed), counts | A library walk starts, moves on (at most 4 a second), ends | The folder's settings row |
| `walk.progress` | Folder, counts, done flag | Walking a folder outside the library, at most 4 a second; once when done | Count and Stop; the list re-read at most once a second and at the end |
| `listing.progress` | Folder path and ID, files written so far | After each part of a long listing | Count and Stop; the files so far at most twice a second (`NavAPI.Stored`) |
| `app.request` | `ask_close`, `ask_quit` or `show_queue` | The first close; Quit while a copy or move runs; Show what failed in the tray's menu. Asked before the page listened, it comes in `BootInfo.Requests` | The question, or the queue |
| `models.changed` | | A model's or the GPU pack's state or download changed | The models' screen, progress bars |

- The screens of single runs and tools have events of their own, each beside its DTO in `internal/api`: `jobs.activity`, `describe.progress`, `compare.progress`, `exchange.progress`, `folderimport.progress`, `copyup.progress`, `filelog.state`, `filelog.reading`, `lookalikes.changed` and `similar.outside`.
- `thumbs.ready`, `tags.changed` and `sources.changed` go through `IDHub` (`internal/app/hub.go`): IDs gathered, each name sent at most every 100 ms, lists capped at 2,000 (beyond that `reset: true`). Other events are sent by the part that changes the state, at the rates above.
- Each event carries a revision number per name. `api.onMissedEvent` checks those of `files.changed`, `dirs.changed`, `thumbs.ready`, `tags.changed`, `pins.changed`, `sources.changed`, `counts.changed`, `views.changed`, `collections.changed` and `undo.changed`; a gap reads the open folder, its rows, the tree, the tags, the pins, the missing files, the sites and batches, the viewer's source and the review counts again. `counts.changed` carries values and is sent only when they change, so it is checked as well: a missed one would leave the badge wrong until the next change; the counts read again are the ones Go holds. Other events that carry a whole state are not checked.
- Nothing is emitted before `Boot()`: every event goes through `app.Gate` (`internal/app/gate.go`), which `Boot` opens before it reads anything, and earlier events are dropped. The UI reads jobs, background work, transfers and missing files once `Boot` has answered. Revisions keep counting while the gate is shut; the first event of a name sets where the gap check starts (`frontend/src/revs.ts`).

### Asset routes

| Route | Serves | On a miss |
|---|---|---|
| `/thumb/<id>?v=<version>&s=<n or l>` | WebP from `thumbs.db`, normal or large ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)) | Made on request in the thumbnails' turn with the worker, newest first, and stored |
| `/file/<id>` | The original image or video, sandboxed so it never runs as a page of the app | 404; 415 for another kind of file |
| `/icon/<type>?s=<px>[&id=<file id>]` | The system icon of a type as PNG, the smallest system size (16, 32, 48, 256) at least `s` wide (default 32); for `exe`, `lnk`, `ico` with an `id`, the file's own. Cached in memory by type and size (by path for those three), and by the webview for a day | 501 without system icons, 404 when there is none: the tile shows the type alone |
| `/preview/<id>?v=<version>` | A worker-made JPEG of 2,560 px for an image the webview cannot show, from the preview cache in `thumbs.db` (512 MB, least recently used out) | Made in the previews' own turn, never behind thumbnails, then kept |

A thumbnail URL with version and size never changes content, so it is cached long. Routes take IDs only, never paths, and are one middleware (`Core.Routes` in `internal/app/routes.go`) matched by prefix with trailing slash ([constraints](#constraints-that-shape-the-code)).

## Explorer navigation

The app browses any folder ([ADR 0020](adr/0020-explorer-navigation.md)): a tree with library folders pinned on top, then known folders and drives, children loaded when a node opens; an address bar whose typed path goes to `NavAPI.Open`; back, forward and up per tab, kept in the UI. The view is "This folder" (subfolder tiles, then files) or "With subfolders" (every file below in one flat list), per tab; on a folder outside the library it calls `Walk`, and leaving it calls `StopWalk`, with "Found N files in M folders so far" and Stop while it runs (board 8). A cell is a folder tile, a thumbnail, or the system icon from `/icon/` with the type under it.

How a folder opens:

1. `Open(path)` or `OpenDir(id)` returns the folder, breadcrumbs and subfolders. Each subfolder carries its direct file count (`DirNode.Files`, one grouped read); `Counted` is false for a folder never listed.
2. `Query` with that folder, `recursive` for the expanded view.
3. A library folder listed before answers from its rows; its visit is written in the background, and a listing over a minute old is redone there, with `dirs.changed` correcting the view. Any other folder is listed from disk before the call returns; a first listing fills in as it goes.
4. In folder view, subfolder tiles take the first cells and files follow, in one grid.

Selection can hold folders and files together; file operations take both. Models never run because a folder was opened: only library folders or an explicit request start that work.

## Frontend: parts

The design system's port, every component with its props, is in [frontend/src/ui/README.md](../frontend/src/ui/README.md) ([ADR 0023](adr/0023-ui-foundation-and-design-system.md)); the screens are `frontend/src/views/`. The parts that carry the data:

| Part | Does |
|---|---|
| API modules (`src/api/`) | The only importer of the bindings. Wraps calls, reads the error's cause into `{code, message}`, cancels superseded calls, subscribes to events. Unit tests replace it with `frontend/src/test/fakeApi.ts` |
| Query store | Filter and ordered ID list; cancels the previous query. One per folder tab |
| Row cache | Rows by ID, bounded; missing rows fetched in one call per frame. Shared by all tabs |
| Selection store | Anchor and range over the ID list; "everything" is a flag plus exceptions. One per folder tab |
| Status pill | At the right of the tab strip: what the background work does, one pause and resume button, run now. The status line under the panels gives counts and the worker state |

### Tabs and the window

[ADR 0022](adr/0022-tabs-and-window-chrome.md). Go does not know about tabs.

| Part | Does |
|---|---|
| Tab strip | Folder and tool tabs, the new-tab button, the status pill at the right. It replaces the system title bar and is the drag region |
| Window buttons | Minimise, maximise, close, drawn at the right of the strip |
| Full screen | The viewer's full screen is the window's own, `Window.Fullscreen` and `UnFullscreen` of the runtime, called from `api/window.ts` ([0042](adr/0042-viewer-transforms.md)) |
| Tab store | The tabs and the active one. Each folder tab owns its browser state: history, folder, view, sort, filter, scroll position, selection |
| Tool tabs | At most one each: Settings, Queue, Tags, Duplicates, Review, History, File log, Look-alikes, Find images for this tag, Batches, Models and the comparison of taggers (`ToolKind` in `tabs.ts`); Find similar opens a tab per search. Missing files is a filter in a folder tab |
| Hidden tabs | Keep their ID list, drop their rows, are marked stale by change events and refetch when shown |
| On-screen set | `SetVisible` is sent for the active tab only |
| Restore | The tab list is one settings value, written on change and read by `Boot()`. History inside a tab is not saved |

### State

- Go owns the data. The UI stores only what the user is looking at: filter, scroll position, selection, open panel.
- State is Preact signals in store modules. Screens read signals and call store functions, never the API module.
- Browser stores (query, rows in view, selection, history) exist once per folder tab; the row cache is shared.
- Back and forward are per tab, in the tab's own history, not the URL fragment. Open tabs are restored at the next start.
- Per-view conveniences (sidebar width, info panel) go in `localStorage`; nothing that matters is kept there.

### The virtual grid

- **Layout.** Cells of one size, each tile four thirds as wide as high (`cellWidth` in `tilesize.ts`), as many columns as fit, centred, so item *n*'s position is arithmetic: no measuring, no shift when a thumbnail arrives. One tall spacer gives the scrollbar its range; only rows in view plus a margin exist. Justified rows grouped by day (board 1) are a later form.
- **Scroll range.** 150,000 images at eight columns and 200 px rows is 3.75 million pixels, well under where Chromium is thought to break (about 30 million); scaled scrolling would be needed near a million images.
- **Loading.** On scroll the visible range asks the row cache for its IDs (one `Rows` call for the missing). A cell with a row sets its URL from the ID and thumbnail version, but not while the scrollbar is being flung: the image is asked for once the position is still. Visible IDs go to `SetVisible`, debounced, so what is on screen is made first. On `thumbs.ready` a cell that fell back to its type loads again, and one failed for good refetches its row.
- **Selection.** Click, Shift-click for a range, Ctrl-click to toggle, Ctrl+A for everything. Arrows move by cell and row, page keys by screen, Enter opens the viewer, Delete asks and moves files to the recycle bin while deleting is on.
- **High density.** Two stored sizes ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)): `wantsLarge` in `tilesize.ts` switches to the large one, made on first request, when the tile's picture height times `devicePixelRatio` passes the normal size (`thumbSize`). Every grid of pictures asks so (`wantsLargeAt`); past the large size it is stretched.

### Key map

Keys are mapped in `keymap.ts`: the browser's, the tabs' and the viewer's (`viewerCommandFor`, run by `viewer.ts`). The tabs' keys work over the viewer, so the viewer takes none of them. The help overlay (`?`, unless typing in a text) lists them in the groups of board 13 from `keyhelp.ts`; a key added to a handler gets its row there in the same change. Keys are fixed, and follow Windows Explorer where it has a key for the same thing. A key with nothing to act on yet is left out of the overlay and the board.

| Area | Keys |
|---|---|
| Move around | `Enter` open; `Alt+Up` up; `Alt+Left`, `Alt+Right` back and forward; `Ctrl+L` type a path; `Ctrl+K` the search field; `F5` refresh; `Ctrl+D` pin or unpin the selection or the open folder (the shown file in the viewer); `Alt+1` to `Alt+9` open the first nine pins |
| Pins | On a focused pin: `Up`, `Down` the previous and next; `F2` rename the pin; `Ctrl+Shift+Up`, `Ctrl+Shift+Down` move it; `Del` or `Ctrl+D` unpin; middle click opens it in a new tab |
| Tabs | `Ctrl+T` new; `Ctrl+W` close; `Ctrl+Tab`, `Ctrl+Shift+Tab` next and previous; middle click opens a folder in a new tab (`Ctrl+click` adds to the selection) |
| Select | Arrows move the focus, over the date groups' headers; `Ctrl+Up`, `Ctrl+Down` the first file of the previous and next date group (board 30); `Space` selects or clears one; `Shift+Arrow` extends; `Ctrl+A` everything; `Esc` clears |
| Tags | `T` add a tag: the panel field in the viewer, the tag editor for the selection in the browser |
| Files | `Del` recycle bin, only while deleting is on; no `Shift+Del`. `F2` rename; `Ctrl+C`, `Ctrl+X`, `Ctrl+V`; `Ctrl+Shift+N` new folder; `Ctrl+Shift+C` copy the path; `Ctrl+E` show in Explorer |
| Viewer | `Left`, `Right` previous and next; `F` or `0` fit, `Shift+F` fill, `1` actual size; `+` (or `=`, `Ctrl+=`), `-` (or `Ctrl+-`) zoom in steps; `Ctrl+wheel` zoom around the pointer, the wheel pans; `R`, `Shift+R` turn right and left; `H`, `V` flip left to right and top to bottom; `G` grey; `N` navigator; `F11`, `Enter` full screen; `T` add a tag; `Esc` leaves full screen, then goes back to the folder (board 35) |
| View | `Ctrl+1`, `Ctrl+2`, `Ctrl+3` grid, list, details; `Ctrl++` (or `Ctrl+=`), `Ctrl+-` the tile size in six steps, 120 to 640 pixels, in every tab with a grid of pictures, the toolbar's Size slider following (board 66); `Ctrl+,` settings; `Ctrl+Q` quit (board 33). `Ctrl+I` comes with an info panel |

### Viewer

- Shows `/file/<id>` when the row says the webview decodes the format, `/preview/<id>` otherwise.
- Walks every file of the folder in its order; a file that is no image shows its type and opens with its program from the panel.
- The info panel comes from one `Detail(id)` call, and its metadata part from `FileMetadata(id)`, read again on `thumbs.ready` while the file was not read yet. The note is saved 600 ms after the last key, and at once on leaving the file.
- Closing returns to the grid at the same scroll position, with the shown file selected.
- Turn, flips, zoom and full screen (board 35, [0042](adr/0042-viewer-transforms.md)): the picture is drawn with one CSS transform from `transform.ts`; the zoom and pan arithmetic is in `zoom.ts`, its state in `viewzoom.ts`. A turn is kept per file through `SetTurn` and drawn turned in the grid and the strip by the stylesheet; flips and grey are for the moment.
- Not built: preloading neighbours.

## What Wails v3 gives and what it does not

Read from the Wails v3.1.0 source and documentation.

| Need | Wails v3 | Our work |
|---|---|---|
| Calls and types | `application.NewService`; `wails3 generate bindings -ts -i` writes typed functions and interfaces to `frontend/bindings` | The API module; DTOs of plain types |
| Cancel a call | The promise's `cancel()` cancels the method's `context.Context` | Contexts in slow methods; stores cancel superseded calls |
| Structured errors | `MarshalError` delivers a Go error as JSON in the error's `cause` | `APIError` and one reader in the UI |
| Events | `app.Event.Emit`, `Events.On` | The hub: coalescing, revisions |
| Serve bytes | A service implementing `ServeHTTP`, mounted with `ServiceOptions.Route` | The routes |
| Single instance, folder picker, reveal, open, context menus, key bindings, tray, autostart | Built in | The tray's states and text, closing and the webview's lifetime: [ADR 0040](adr/0040-the-app-keeps-running-in-the-tray.md) |
| Window state, recycle bin | None | Ours: window state; a Windows call in the platform layer |
| Files from Explorer | Dropped on the window | Copy or move into the folder under the pointer |
| Drag out, files on the clipboard | None; the clipboard is text only | Not supported |
| WebView2 runtime | The installer bootstraps it | Checked at start; a message box offers the download |

### Constraints that shape the code

- **Routes match by prefix.** A service on `/thumb` also gets `/thumbnails`: mount with a trailing slash and reject paths that are not an ID.
- **Routes are checked before the UI files and the Vite dev server**, so they work the same in dev and production. Never forward to Vite first: it answers every path.
- **Responses are fully buffered on Windows.** Fine for thumbnails and images; a reason to bound previews.
- **Never answer 304**: on Windows it becomes a 500. Wails strips conditional headers, so cache with `Cache-Control` only.
- **Range requests reach the route**, each range buffered whole; smooth video seeking is untested.
- **The origin on Windows is `http://wails.localhost`.** Use relative URLs such as `/thumb/123`.
- **Calls are HTTP requests**: one JSON response, no documented size limit. Binary data comes from a route.
- **Numbers.** `int64` becomes a JavaScript number; nothing above 2^53 may cross as a number.
- **A nil slice arrives as null.** Services return empty slices.
- **No WebSockets on the asset server.**
- **Any embedded frame can call the services**, so the UI embeds no remote content.

## Development and tests

The build and the development loop are in [build.md](build.md#build-steps). The UI runs only in the app (`wails3 dev`); its unit tests (Vitest) use the fake API. Go tests cover services against an in-memory library, routes and the hub. Scroll feel, window restore, a second launch, the tray and closing to it are checked by hand on the built app.

## Open questions

| Question | Matters for |
|---|---|
| The real scroll-height limit of WebView2 | Only near a million files |
| Do buffered range replies give working video seeking | Video |
