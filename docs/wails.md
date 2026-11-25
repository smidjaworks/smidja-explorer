# The Wails part: shell and UI

Date: 2026-11-22, updated 2026-11-23 for tabs, the UI foundation and the key map, and on 2026-11-25 to follow the code. Status: the shell and the UI of phases 1a to 1c are built; what the tables mark as a later phase is design.

Everything that has to be written between the user's screen and the Go core: the Preact frontend, and the thin Go layer that connects it to the rest of the app ([diagram](diagrams/wails-app.svg)).

Related: the choice of Wails v3 and Preact 11 is [ADR 0002](adr/0002-go-wails-preact.md); the three channels are [ADR 0019](adr/0019-ui-to-app-communication.md), with their own [diagram](diagrams/ui-bridge.svg); the call surface is sketched in [internal/api](../internal/api).

## The three layers

| Layer | Written by | What it is |
|---|---|---|
| Frontend | Us | Preact and TypeScript, built by Vite, embedded in the app binary |
| Wails v3 runtime | Wails | The window, the webview, generated bindings, the event bus, the asset server |
| Go shell | Us | Services, event hub, HTTP routes, lifecycle. It translates; it holds no logic |

The Go core (library, scheduler, governor, worker client, pipeline) knows nothing about Wails. The shell is the only package that imports it. That keeps the core testable without a window, and keeps a later change of shell small.

## Go shell: parts

| # | Part | Does | Phase |
|---|---|---|---|
| 1 | Entry point | Builds the application: embedded UI files, the services, the routes, single instance, the main window | 1 |
| 2 | Lifecycle | Start-up and shutdown order (below) | 1 |
| 3 | Services | Ten structs: App, Nav, Library, FileOps, Tag, Review, Job, Model, Capture, Settings; seven are registered so far (not Review, Model, Capture). Startup is registered only in the start-up window | 1 onwards |
| 4 | DTO mapping | Store types to UI types and back; the only place that knows both | 1 |
| 5 | Error mapping | Core errors to `APIError` codes; the `MarshalError` hook | 1 |
| 6 | Event hub | Collects changes from the core, coalesces, numbers and emits them | 1 |
| 7 | Routes | `/thumb/`, `/file/`, `/preview/`, and `/icon/` from 1b: middleware of the asset server (`Core.Routes`) | 1 |
| 8 | Window state | Creates the window without the system title bar ([ADR 0022](adr/0022-tabs-and-window-chrome.md)). Saves size, position and maximised state; restores them, and ignores a saved position that is off every screen | 1 |
| 9 | Native actions | Mostly provided by Wails: folder picker, reveal, open with default program, context menus. Ours: the recycle bin | 1 |
| 10 | Logging | One rotating log file for the shell, the core and the worker's stderr | 1 |

### Start-up order

0. (Nothing in this list needs a folder to be chosen: the app opens in the last folder shown, or the pictures folder the first time.)
1. Check the WebView2 runtime; without it a message box offers the download and the app ends. Then read the bootstrap file `data-folder.json` in the default data folder (the system's, or `REFLIB_DATA`), which names the data folder the owner chose ([ADR 0017](adr/0017-storage-layout-and-query-strategy.md)). `REFLIB_PLACES` replaces the places of the tree with test folders.
2. Check the data folder and the schema of each database without changing it (`sqlitedb.Schema.State`). Four dialogs can take the place of the main window here: the data folder cannot be reached; the chosen folder has no library; a database is newer than the app (nothing is opened or changed); a database is older (a copy of `library.db` is saved, then the migrations run with progress in the start-up window before the main window opens, and the app starts again; on failure the copy is put back) ([plan](plan.md#states-every-1a-screen-must-draw)).
3. Take the single-instance lock, one per data folder. A second launch brings the first window forward and exits before it opens a database.
4. Open the log: `logs/reflib.log` in the data folder, with the worker's stderr in it a line at a time under its process ID. At 5 MB it becomes `reflib.old.log`, replacing the one before. A crash of the Go runtime is written to `logs/crash.log`.
5. Open `library.db` and `thumbs.db`; run migrations. Reset jobs left "running" by the last session.
6. Start the worker and send `hello`. A worker that fails to start does not stop the app: browsing works from stored thumbnails, and the UI shows the worker state.
7. Start the governor, the pruner and the thumbnail backlog.
8. Queue the walk of the library folders in the background; each is watched once it has been walked.
9. Show the window. The UI calls `Boot()` once, restores the saved tabs and draws the active one, listing the folder it shows.

The window should appear before the walks end and without waiting for the worker. Steps 1 to 5 are the only ones the first frame waits for.

### Shutdown order

The parts and their order are drawn in [background work](diagrams/background.svg).

1. Save the window state: its normal bounds and whether it is maximised, in `window.json` in the data folder. At the next start a place that is on no screen is not used.
2. Stop the governor and the transfers (a copy stops at a whole file), the watches and the walks, then the background work in the order each part uses the next: the pruner, the refills of the thumbnail settings, the backlog (it stops handing out jobs), the clean-up of `thumbs.db`, the thumbnails being made, and the `thumbs.ready` and `tags.changed` events not sent yet. Each part cancels what it runs and waits for it.
3. Close the worker's stdin and wait up to five seconds; then kill it.
4. Flush and close the databases: `thumbs.db`, then `library.db`.
5. Close the log.

The same steps run whether the app quits or its last window is closed (Wails' `Run` returns without its shutdown hook then). If they take more than 15 seconds the app exits all the same; SQLite keeps the databases whole.

If a long write is in progress (a first scan transaction, a model download), closing waits for the current transaction and no longer; downloads resume next time.

### Services

The full method list with DTOs is in [internal/api](../internal/api). Rules:

- **Thin.** A method validates input, calls the core, maps the result. Anything longer belongs in the core.
- **Fast.** A call returns within tens of milliseconds. Work that takes longer is started as a job and reports through events. The exceptions are `Query` on a large filter, opening a folder for the first time, and the native folder dialog; the first two take a context and can be cancelled.
- **Concurrent.** Calls can arrive at the same time, so services hold no state of their own.
- **Paths enter in few places.** The UI names files and folders by ID; the shell looks up the path. The exceptions are the address bar (`NavAPI.Open`), the folder settings, the data folder (`AppAPI.MoveDataFolder`, `StartupAPI.StartNew`), and files dropped in from Explorer, which reach Go from the window itself, not through a call.

| Service | Methods | First needed |
|---|---|---|
| `AppAPI` | `Boot`, `Diagnostics`, `ShowLog`, `DataFolder`, `OpenDataFolder`, `ChooseDataFolder`, `MoveDataFolder`, `OpenKeptCopy`, `HideKeptCopy`, `Licences` | Phase 1; `Licences` lists the components the app ships with their licences, for About and the diagnostics page; `ShowLog` for the queue screen (board 29) and the diagnostics page; `Diagnostics` returns `api.Diagnostics`, data the UI writes out for the page and for Copy details (board UiAbout) |
| `StartupAPI` | `Problem`, `TryAgain`, `Choose`, `StartNew`, `BeginMove`, `MoveProgress`, `BeginUpdate`, `UpdateProgress`, `Quit` | Phase 1. Registered only in the start-up window, which the app opens in place of itself when its data folder cannot be reached or is being moved ([0017](adr/0017-storage-layout-and-query-strategy.md)), or when its databases need an update first (`BeginUpdate`, `UpdateProgress`) |
| `NavAPI` | `Roots`, `Children`, `Open`, `OpenDir`, `Stored`, `SetOrder`, `SetShows`, `SetLibrary`, `Reveal`, `Walk`, `StopWalk` | Phase 1a; `SetShows`, `Reveal`, `Walk`, `StopWalk` and `Stored` (a folder as stored, read while its long first listing goes on) in 1b |
| `LibraryAPI` | `Query`, `Rows`, `Detail`, `Sidebar`, `SetVisible`, `SetNote`, `Reveal`, `OpenExternal`, `CopyPaths`, `Delete` (files only, to the recycle bin, refused while the switch is off: [0033](adr/0033-deleting-is-an-option-with-guards.md)), `Missing`, `MissingCount`, `RemoveMissing` (rows only, never a file on disk; a file found at its path again is kept: [0024](adr/0024-deleted-and-missing-files.md)), `Rescan` | Phase 1 |
| `FileOpsAPI` | `CheckName`, `NewFolder`, `Rename`, `RenameDir`; `Copy`, `Move`, `Transfers`, `AnswerClash`, `CancelTransfer`, `RetryTransfer` (1b, built) | A rename never replaces: a taken name is `name_taken`. `CheckName` gives the reasons `name_empty`, `name_chars`, `name_end`, `name_reserved`, `name_long`, `name_taken`; the disk's refusals are `in_use`, `rename_denied`, `rename_failed`. `Copy` and `Move` return a transfer's ID; its changes arrive as `transfer.progress`. `AnswerClash` takes `skip`, `keep_both` or `replace`; Replace needs deleting on (`delete_off`). Deleting is `LibraryAPI.Delete` |
| `JobAPI` | `Status`, `Pause`, `Resume`, `Failures`, `RetryFailed`, `Background`, `RunNow`, `PauseFor`, `RestartWorker`, `TryAgain` | Phase 1; `RunNow` and `PauseFor` are used from phase 4. Built: `Status`, `Pause`, `Resume` and `Background` for the thumbnail backlog; `TryAgain` after a failed write and `RestartWorker` after the worker gave up (board 28); `Failures` and `RetryFailed` for the queue screen (board 29) |
| `SettingsAPI` | `Get`, `Set`, `SaveTabs`, `PickFolder`, `LibraryDirs`, `AddLibraryDir`, `RemoveLibraryDir`, `Exclusions`, `ExcludeDir`, `IncludeDir`, `SetExcludePatterns`, `ShowIgnoreFile` ([0025](adr/0025-library-folder-rules-and-exclusions.md)), `ThumbCleanup`, `CleanUpThumbs` | Phase 1. `Set` takes the thumbnail size and quality and refuses a value the settings do not offer (`thumb_setting`); a change starts the refill, whose progress is `JobStatus.Refill` in `jobs.progress` ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), amended 2026-11-25). `Set` also takes `thumbCleanup`, how often `thumbs.db` is cleaned up (`day`, `week`, `month`; empty keeps it), and refuses another value (`cleanup_setting`). `ThumbCleanup` says whether a clean-up runs and what the last one did; `CleanUpThumbs` starts one in the background ([0031](adr/0031-stores-for-thumbnails-and-vectors.md), amended 2026-11-25). `Set` takes `pauseFullScreen` and `pauseOnBattery`, which say whether the governor holds the background work for a full-screen program and on battery; `Get` gives both on until the owner turns one off ([0021](adr/0021-activity-aware-background-work.md)) |
| `TagAPI` | `Tags`, `Counts`, `Add`, `AddNew`, `TakeOff`, `InView`, `SetDescription` (tags by hand: [0034](adr/0034-tags-added-by-hand.md)) | Phase 1c. The tag manager adds `Rename`, `Merge`, `Retype` and `AddAlias`, and the review screen confirming and rejecting, in phase 3 |
| `ReviewAPI` | `Groups`, `Items`, `Resolve` | Phase 3 |
| `ModelAPI` | `Catalogue`, `Download`, `CancelDownload`, `Remove`, `Select`, `Endpoints`, `SetEndpoint`, `TestEndpoint` | Phase 4 |
| `CaptureAPI` | `Start`, `Cancel`, `LabelBatch` | Phase 2 for batches, 5 for capture |

### Event hub

| Event | Payload | Sent when | UI reaction |
|---|---|---|---|
| `files.changed` | Added, removed, changed IDs, or `reset` | Scan or watcher finds changes. Sent so far only with `reset`, after a whole library folder was walked | Re-run the query if it could be affected |
| `thumbs.ready` | File IDs, or `reset` | A thumbnail was put in `thumbs.db`: by the route, the backlog or the refill ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), amended 2026-11-25) | A tile of one of them that fell back to the file's type loads its picture again; a row marked as failed for good is read again. Nothing else is drawn again |
| `tags.changed` | File IDs, or `reset` | A tag was put on or taken off by hand (later also the merge) | The rows held of those files (the details column), the vocabulary, the tags in the sidebar, the tag editor's counts and the viewer's panel when it shows one of them are read again; a folder filtered by a tag is listed again |
| `review.count` | Count | Suggestions change. Phase 3, not sent yet | Update the badge |
| `transfer.progress` | A copy or move: its phase, files and bytes done, the clash it asks about, what failed | At every change of phase, and at most ten times a second while it runs | The progress dialog or pill, the clash question, the toast and the failure banner |
| `jobs.progress` | Status per job kind, with the jobs done since the queue was last empty | At most four times a second while jobs run, and when the queue empties or is paused | Update the queue screen and the status pill |
| `background.state` | Whether background work runs, and why not | The owner pauses or resumes; the governor holds the work for a full-screen program or the battery, or lets it go on; a write fails, or `TryAgain` ends that | The status pill |
| `thumbs.cleanup` | Whether the clean-up of `thumbs.db` runs, when the last run ended, the files and bytes it freed | A run starts or ends | The clean-up rows of Settings › Data and thumbnails |
| `models.progress` | Status per download | During downloads. Phase 4, not sent yet | Progress bars |
| `worker.state` | State, restart count | Worker starts, crashes, recovers | Status indicator |
| `capture.progress` | One capture's status | During a capture. Phase 5, not sent yet | Capture screen |
| `dirs.changed` | Folder IDs | The watcher listed these folders again: in a library folder, or the open folder ([ADR 0037](adr/0037-watching-library-folders.md)) | Read the open folder again if it is one, keeping the place and the selection; read those tree nodes again |
| `library.scan` | A library folder's path, its state (waiting, scanning, ready, watching, missing, failed), folders and files found | A walk of a library folder starts, moves on (at most four times a second) or ends | The folder's row in the settings |
| `walk.progress` | The folder, folders and files found, done flag | While the expanded view of a folder outside the library is walked, at most four times a second, and once with the done flag when the walk ended, was stopped or failed | The count and Stop under the entries; the list is read again at most once a second and at the end |
| `listing.progress` | The folder's path and ID, and its files written so far | While a long listing of one folder is written (a first listing, or the tree's), after each part of it | The count and Stop while the folder is read; when it is the folder asked for, the files written so far are shown at most twice a second (`NavAPI.Stored`), with the count and Stop under them |

- `thumbs.ready` and `tags.changed` go through `IDHub` (`internal/app/hub.go`), which gathers the IDs and sends each event name at most once every 100 ms. The other events are sent by the part that changes the state, at the rate given above.
- ID lists are capped at 2,000; beyond that the hub sends `reset: true` and no IDs.
- Each event carries a revision number per event name. `api.onMissedEvent` checks those of `files.changed`, `dirs.changed`, `thumbs.ready` and `tags.changed`; a gap reads the open folder (keeping the place), its rows, the tree, the tags and the missing files again. The events that carry a whole state are not checked: the next one replaces what was missed.
- Nothing is emitted before the UI has called `Boot()`. An event from before is dropped, not kept: every event goes through `app.Gate` (`internal/app/gate.go`), which `Boot` opens before it reads anything. The UI reads what it shows at `Boot`, and reads the jobs, the background work, the transfers and the missing files once `Boot` has answered, so no change falls between a read and the events after it. The revisions go on counting while the gate is shut; the UI's first event of a name sets where its gap check starts (`frontend/src/revs.ts`), so the first events after `Boot` are no gap.

### Asset routes

| Route | Serves | On a miss |
|---|---|---|
| `/thumb/<id>?v=<version>&s=<n or l>` | WebP from `thumbs.db`, normal or large ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)) | Made on the request, in the thumbnails' turns with the worker, newest first, and stored; the large size too (ADR 0026, amended 2026-11-25) |
| `/file/<id>` | The original of an image or a video, sandboxed so that it never runs as a page of the app | 404; 415 for another kind of file |
| `/icon/<type>?s=<px>[&id=<file id>]` | The system's icon of a file type as PNG, in the smallest of the system's sizes (16, 32, 48, 256) at least `s` wide (32 when unsaid); for `exe`, `lnk` and `ico` with an `id`, the file's own icon. Kept in memory by type and size (by path for the three), and a type's icon by the webview for a day | 501 on a system without icons, 404 when the shell has none: the tile then shows the type alone |
| `/preview/<id>?v=<version>` | A worker-made JPEG of 2,560 px for an image the webview cannot show, from the preview cache in `thumbs.db` (512 MB, least recently used out) | Made in the previews' own turn with the worker, so it never waits behind thumbnails, then kept |

- A thumbnail URL with a version and a size never changes its content, so it is served with a long cache lifetime.
- The grid asks for the large size only when a cell is bigger, in device pixels, than the normal size.
- IDs only, never paths.
- They are one middleware of the asset server (`Core.Routes` in `internal/app/routes.go`), matched by path prefix with its trailing slash. See [Constraints](#constraints-that-shape-the-code).

## Explorer navigation

The app browses any folder ([ADR 0020](adr/0020-explorer-navigation.md)). This adds a ninth and tenth bound service, `NavAPI` and `FileOpsAPI`, and these frontend parts:

| Part | Does |
|---|---|
| Folder tree | Library folders pinned on top, then known folders and drives. A node asks for its children when opened. "Expand all below" opens a subtree |
| Address bar | Breadcrumbs that turn into a text field; a typed path goes to `NavAPI.Open` |
| History | Back, forward and up, kept in the UI, one history per tab |
| View toggle | "This folder" (subfolder tiles, then files) or "With subfolders", the expanded view (every file below, one flat list, no tiles). Kept per tab; offered on every folder. On a folder outside the library, showing it calls `Walk`; going to another folder, to "This folder" or to another tab calls `StopWalk` |
| Cell forms | Folder tile, media thumbnail, or the system's icon of the type from `/icon/<type>` with the type under it; the type alone when the icon fails |
| Walk status | "Found N files in M folders so far" under the entries while the expanded view is walked, with Stop; what was found stays listed (board 8) |

How a folder opens:

1. The UI calls `Open(path)` or `OpenDir(id)` and gets the folder, its breadcrumbs and its subfolders. Each subfolder carries the number of files directly in it (`DirNode.Files`), counted in one grouped read for all of them; `Counted` is false for a folder never listed, whose tile shows no count.
2. It calls `Query` with that folder, and `recursive` set for the expanded view.
3. A library folder listed before answers at once from its rows; its visit is written in the background, and when its last listing is more than a minute old it is listed again there and a `dirs.changed` event corrects the view. Any other folder is listed from the disk before the call returns.
4. A folder seen for the first time fills in as it is listed.
5. In folder view, the subfolder tiles take the first cells of the grid and the files follow, so one grid shows both.

Rules that change:

- **Paths.** The calls that accept paths are `NavAPI.Open`, the folder settings of `SettingsAPI` (`AddLibraryDir`, `RemoveLibraryDir`, `ExcludeDir`, `IncludeDir`, `ShowIgnoreFile`) and the data folder's (`AppAPI.MoveDataFolder`, `StartupAPI.StartNew`). Files dropped in from Explorer reach Go from the window's drop event (`WindowFilesDropped`), with the attributes of the place they land on: `data-drop-dir` (a folder's ID) or `data-drop-path` (a tab's folder), and `data-drop-move`, which the page keeps in step with Shift. Go checks the folder before it starts the copy or move. Everything else names files and folders by ID.
- **Selection** can hold folders and files together; file operations take both.
- **Models never run because a folder was opened.** Only library folders, or an explicit request, start that work.

## Frontend: parts

| # | Part | Does | Phase |
|---|---|---|---|
| 0 | UI foundation | Tokens, themes, fonts, the stylesheet and the 25 ported components. See [UI foundation](#ui-foundation) | 1a, first |
| 1 | API module | The only importer of the generated bindings. Wraps every call, reads the error's cause into `{code, message}`, cancels superseded calls, subscribes to events. The UI's unit tests replace it with a fake (`frontend/src/test/fakeApi.ts`); running the UI in a plain browser against fake data is not planned for now (owner, 2026-11-25) | 1 |
| 2 | Query store | Current filter, the ordered ID list; cancels the previous query when a new one starts. One instance per folder tab | 1 |
| 3 | Row cache | Rows by ID, bounded; fetches missing rows in one call per frame | 1 |
| 4 | Selection store | Anchor and range over the ID list; "select all" without copying 150,000 IDs. One instance per folder tab | 1 |
| 5 | Virtual grid | Below | 1 |
| 6 | Viewer | Fit, 100%, zoom, pan, previous and next, preloading neighbours, info panel | 1 |
| 7 | Sort and filter bar | Sort key, direction, kind, text | 1 |
| 8 | Sidebar | Folders first; sites, batches, tags and saved views as phases land | 1 onwards |
| 9 | Keyboard map | One table of shortcuts; a help overlay generated from it. See [Key map](#key-map) | 1 |
| 10 | Status pill and status line | The pill at the right of the tab strip says what the background work is doing and offers one pause and resume button (run now from phase 4). A line under the panels gives item and selection counts and the worker state | 1 |
| 11 | Toasts and dialogs | Errors by code; confirm before delete | 1 |
| 12 | Folder tree, address bar, history, view toggle | See [Explorer navigation](#explorer-navigation) | 1 |
| 12a | Tab strip and tab store | See [Tabs and the window](#tabs-and-the-window) | 1a |
| 13 | Queue screen | Jobs by kind, pause, failures with reasons | 1 |
| 14 | Settings screens | Folders and exclusions, thumbnails, theme; later privacy. The caption server address is on the Models screen | 1 onwards |
| 15 | Batch labelling, duplicates | | 2 |
| 16 | Tag editor, tag manager, review screen, search | | 3 |
| 17 | Model screens, clusters | | 4 |
| 18 | Capture and privacy screens | | 5 |

### UI foundation

Built first, before any screen ([ADR 0023](adr/0023-ui-foundation-and-design-system.md)). The source is the design system "Atelier Paper": https://claude.ai/artifact/V9ZakVYfjXG8XquyVydfuW

| Part | In the repository | Notes |
|---|---|---|
| Tokens | `frontend/src/ui/tokens.json`, and a step that writes `tokens.css` (`npm run tokens`, run by hand after the JSON changes; the result is checked in) | CSS variables for colour, type, spacing, radius and control sizes; one block per theme |
| Themes | Paper (light) and Graphite (dark), switched by the `data-theme` attribute on the root element | Follows the Windows setting; settings can force one |
| Stylesheet | `frontend/src/ui/components.css`, imported through `ui.css` | The design system's `bundle.css`, copied unchanged; class prefix `ap-`. `ui.css` adds only what the design system has no stylesheet for (the virtual grid); `extra.css` holds the rules for the two components built on native elements (checkbox, dialog) |
| Components | `frontend/src/ui/<Name>.tsx`, 25 files, exported from `index.ts` | Ported to Preact by hand: same names, props and class names as the design system. All 25 are ported; `frontend/src/ui/README.md` lists them and where they differ from the design system |
| Virtual grid | `frontend/src/ui/VirtualGrid.tsx` | Generic over its item type; layout only, so it is not a design-system component |
| Icons | `frontend/src/ui/Icon.tsx` | Sixteen stroke icons, 16 pixels |
| Fonts | Geist and Geist Mono as files inside the app | Never loaded from the network |

The 25 components: Button, SegmentedControl, Switch, Checkbox, Field, Picker, Slider, Chip, Tabs, Breadcrumbs, SidebarRow, Menu, GridTile, FolderTile, ListRow, Badge, Status, StatusPill, Progress, Icon, Banner, SelectionBar, Toast, Dialog, EmptyState.

Rules: a screen writes only layout; every control is a component; sizes are the component sizes; text the app writes is in sentence case and names the user owns are shown as they are. A copy records the design system version it was taken from.

### Tabs and the window

[ADR 0022](adr/0022-tabs-and-window-chrome.md). The Go side does not know about tabs.

| Part | Does |
|---|---|
| Tab strip | Folder tabs and tool tabs, the new-tab button, and the status pill at the right end. It replaces the system title bar and is the window's drag region |
| Window buttons | Minimise, maximise and close, drawn at the right of the strip. Phase 0 checks dragging, double-click, snap layouts and edge resizing; the fallback is the system title bar above the strip |
| Tab store | The list of tabs and the active one. Each folder tab owns one instance of the browser state: history, folder, view, sort, filter, scroll position, selection |
| Tool tabs | Queue and Settings in 1a. At most one tab per tool. The missing-files list is a filter inside a folder tab, not a tab of its own |
| Hidden tabs | Keep their ID list, drop their rendered rows, and are marked stale by change events; a stale tab refetches when shown |
| On-screen set | `SetVisible` is sent for the active tab only |
| Restore | The tab list is one settings value, written when it changes and read by `Boot()`. History inside a tab is not saved |

### State

- Go owns the data. The UI stores only what the user is looking at: filter, scroll position, selection, open panel.
- State lives in Preact signals, in a handful of store modules. Screens read signals and call store functions; they never call the API module directly.
- The browser stores (query, rows in view, selection, history) exist once per folder tab. The row cache is shared by all tabs, since a row is the same wherever it is shown.
- Back and forward are per tab and kept in the tab's own history, not in the URL fragment: one fragment cannot describe several tabs. The open tabs are restored from settings at the next start.
- Per-view conveniences (sidebar width, info panel open or closed) go in `localStorage`. Nothing that matters is kept there.

### The virtual grid

The grid is the part that decides whether the app feels fast, so it gets its own design.

**Layout**

- Square cells of one size, so the position of item *n* is arithmetic: no measuring, no layout shift when a thumbnail arrives.
- Columns are the container width divided by the cell size. Row count is the ID count divided by columns.
- One tall spacer element gives the scrollbar its range. Only the rows in view, plus a margin above and below, exist as elements.
- A justified layout that respects aspect ratios needs every image's dimensions up front and is left for later. The browser design (board 1) shows justified rows grouped by day; that is the later form. Phase 1a builds square cells and no date groups.

**Scroll range**

- 150,000 images at eight columns and 200-pixel rows is 3.75 million pixels of height. As far as I know Chromium stops laying out correctly somewhere above 30 million pixels, so this is safe now and would need scaled scrolling at around a million images. To be confirmed in phase 0.

**Loading**

1. On scroll, compute the visible index range from the scroll position.
2. Ask the row cache for those IDs; it fetches the missing ones with one `Rows` call.
3. A cell with a row sets its image URL from the ID and the row's thumbnail version.
4. While the user is flinging the scrollbar, cells show a placeholder and set no URL; the image is requested only after the position has been still for a moment. Otherwise a fast drag requests thousands of thumbnails nobody sees.
5. The visible IDs are sent to `SetVisible`, debounced, so the scheduler generates what is on screen first.
6. On `thumbs.ready`, a cell whose picture failed to load (it fell back to the file's type) loads it again, and a cell marked as failed for good refetches its row. A cell still waiting for the route needs nothing: the route answers with the thumbnail once it is made.

**Selection and keyboard**

- Click, shift-click for a range, control-click to toggle, control-A for everything.
- "Everything" is stored as a flag plus exceptions, not as a list.
- Arrow keys move by cell and row; page keys by screen; Enter opens the viewer; Delete asks, then moves the selected files to the recycle bin, while deleting is switched on in the settings.

**High-density screens**

- Thumbnails are stored at two pixel sizes ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)). A cell uses the normal one until its size in device pixels passes it, then the large one, which is made the first time it is asked for. Built: `wantsLarge` in `tilesize.ts` compares the tile's picture height times `devicePixelRatio` with the size setting, which comes with the settings (`thumbSize`).

### Key map

The keys are handled in `keymap.ts` (the browser and the tabs) and `viewer.ts` (the viewer); the help overlay lists them in the groups of board 13 from `keyhelp.ts`, with its texts in the catalogue ([design](https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M), board 13). A key added to a handler gets its row in `keyhelp.ts` in the same change. The keys are fixed in the first version. Where Windows Explorer has a key for the same thing, the same key is used. `?` opens the overlay anywhere, unless the keys go into a text.

| Area | Keys |
|---|---|
| Move around | `Enter` open; `Alt+Up` up one folder; `Alt+Left`, `Alt+Right` back and forward; `Ctrl+L` type a path; `Ctrl+K` the name filter, and search from phase 3; `F5` refresh |
| Tabs | `Ctrl+T` new; `Ctrl+W` close; `Ctrl+Tab`, `Ctrl+Shift+Tab` next and previous; middle click opens a folder in a new tab (`Ctrl+click` stays "add to the selection") |
| Select | Arrow keys move the focus; `Space` selects or clears one; `Shift+Arrow` extends; `Ctrl+A` everything; `Esc` clears |
| Tags | `T` add a tag: in the viewer the field of the panel, in the browser the tag editor for the selection (1c) |
| Files | `Del` recycle bin, in the browser and the viewer, only while deleting is switched on; there is no `Shift+Del` (1a). `F2` rename; `Ctrl+C`, `Ctrl+X`, `Ctrl+V`; `Ctrl+Shift+N` new folder (1b). `Ctrl+Shift+C` copy the path; `Ctrl+E` show in Explorer |
| Viewer | `Left`, `Right` previous and next; `F` fit, `1` actual size, and `Ctrl+wheel` up and down for the same; `H` flip; `G` grey; `T` add a tag; `Esc` back to the folder |
| View | `Ctrl+1`, `Ctrl+2`, `Ctrl+3` grid, list, details; `Ctrl++` (or `Ctrl+=`), `Ctrl+-` thumbnail size, in four steps; `Ctrl+,` settings. `Ctrl+I` comes with an info panel to show or hide |

A key that has nothing to act on yet is left out of the overlay and of the board until it has.

### Viewer

- Uses `/file/<id>` when the row says the webview can decode the format, `/preview/<id>` otherwise.
- The preview is a JPEG of at most 2560 px made by the worker in a lane of its own and kept in the preview cache of `thumbs.db`, up to 512 MB, the least recently used going first ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), amended 2026-11-25).
- It walks every file of the folder in the folder's order. A file that is no image shows its type and is opened with its program from the panel.
- The note is saved 600 ms after the last key, and at once when another file is shown or the viewer closes.
- Not built yet: preloading the next and previous image, zoom beyond fit and 100%, panning by dragging, deleting.
- The info panel comes from one `Detail(id)` call: path, source, tags with who supports each, caption, note.
- Opening the viewer does not discard the grid, so closing it returns to the same scroll position, with the file that was shown selected.

## What Wails v3 gives and what it does not

Checked on 2026-11-22 against the Wails source at tag v3.1.0, the latest stable release. Nothing was run; these are readings of the source and its documentation.

| Need | Wails v3 | Our work |
|---|---|---|
| Call Go from the UI | Services: `application.NewService(&X{})` in the app options. `wails3 generate bindings` writes typed functions to `frontend/bindings` | The API module around them |
| Typed data in TypeScript | Generated from the Go structs, as interfaces with the `-ts -i` flags | Keep DTOs to plain types |
| Cancel a call | The promise has `cancel()`; a Go method that takes `context.Context` first sees it cancelled | Take a context in slow methods; cancel superseded calls in the stores |
| Structured errors | The `MarshalError` option turns a Go error into JSON, delivered as the error's `cause` | `APIError`, and one reader in the UI |
| Push from Go to the UI | `app.Event.Emit(name, data)`; `Events.On(name, handler)` in the UI. Events can be registered with a Go type and get generated TypeScript types | The hub: coalescing, revision numbers |
| Serve bytes | A service that implements `ServeHTTP`, mounted with `ServiceOptions.Route` | The image routes |
| Single instance | `Options.SingleInstance` | Bring the first window forward |
| Folder picker | `app.Dialog.OpenFile()` with directories enabled; also callable from the UI | Called from `SettingsAPI.PickFolder` |
| Reveal in Explorer | `app.Env.OpenFileManager(path, true)` | Nothing |
| Open with the default program | `app.Browser.OpenFile(path)` | Nothing |
| Native right-click menus | `app.ContextMenu`, attached with a CSS property | Menus for files, folders and the tree |
| Keyboard shortcuts | `app.KeyBinding`, or key handling in the UI | The keyboard map; in the UI unless a key must work app-wide |
| Several windows, system tray | Built in | The tray: [ADR 0040](adr/0040-the-app-keeps-running-in-the-tray.md); several windows: optional, later |
| Remember window size and position | Not built in | Part 8 of the shell |
| Recycle bin | None | A Windows call in the platform layer |
| Copy files to and from Explorer | The clipboard is text only | Custom Windows code, later |
| Drag files in from Explorer | Files can be dropped on the window | Copy them into the folder under the pointer (1b) |
| Drag a file out to another app | None | Not supported; decided 2026-11-23 |
| Developer tools | In dev builds | Nothing |
| WebView2 runtime present | The installer includes the bootstrapper | A check at start in 1a, since the app runs without an installer until it is shared. Built: without it a message box offers the download |

### Constraints that shape the code

- **Routes match by prefix.** A service mounted on `/thumb` also receives `/thumbnails`. Mount with a trailing slash, as `/thumb/`, and reject paths that are not an ID.
- **Routes are checked before the UI files and before the Vite dev server,** so they work the same in dev and production. Never build a route by forwarding to Vite first and falling back, because Vite answers every path.
- **Responses are fully buffered on Windows.** The whole body is held in memory before the webview gets it. Fine for thumbnails and images; a reason to keep previews bounded in size.
- **Never answer 304.** On Windows a 304 becomes a 500. Wails strips the conditional headers from requests, so the standard file-serving helpers will not produce one; cache with `Cache-Control` only.
- **Range requests reach the route** and Go's standard helpers answer them, each range buffered whole. Whether that gives smooth video seeking is not tested.
- **The UI's origin on Windows is `http://wails.localhost`.** Use relative URLs such as `/thumb/123`, which also work in dev mode.
- **Calls are HTTP requests to the app, not messages.** A result is one JSON response with no documented size limit. Binary data can be fetched directly from a route.
- **Numbers.** A Go `int64` becomes a JavaScript number. IDs here are row numbers and stay small; nothing larger than 2^53 may cross as a number.
- **A nil slice arrives as null.** Services return empty slices, not nil ones.
- **No WebSockets on the asset server.** There is a separate streams feature if one is ever needed.
- **Any embedded frame can call the services.** The UI embeds no remote content.

### Starting the project

There is no Preact template. The documented route, which becomes step 1 of the work list:

1. `wails3 init` with the default template.
2. Replace `frontend/` with a new Vite project from the Preact TypeScript template.
3. Add `@wailsio/runtime`, pinned to the Wails version.
4. Point Vite's dev server at the address and port Wails expects.

## Development loop

| Task | How |
|---|---|
| UI work without Go | The Vitest tests against the fake API; the UI itself runs only in the app (`wails3 dev`) |
| UI with the real app | `wails3 dev` with the Vite dev server and hot reload. The image routes work because Wails checks them before Vite |
| Regenerate bindings | `wails3 generate bindings`, run by the dev and build tasks |
| Production build | [build.md](build.md#build-steps) |

## Tests

| Test | Covers | Needs |
|---|---|---|
| Go unit tests on services | DTO mapping, error codes, input validation | No Wails, an in-memory library |
| Go tests on the routes | Paths, cache headers, miss behaviour | `httptest` |
| Go tests on the event hub | Coalescing, caps, revision numbers | Nothing |
| UI unit tests | Grid arithmetic, selection ranges, row cache, error parsing | A test runner |
| UI in a browser against the mock | Screens render; keyboard works | A browser |
| Manual checklist on the real app | Scroll feel on the real folder, window restore, second launch | The built app |

## Work list for phase 1

In build order. Each step leaves something that runs. The split into 1a and 1b is the one in the [plan](plan.md#phases).

Phase 1a:

1. Wails v3 project with a Preact 11 and TypeScript frontend ([Starting the project](#starting-the-project)); 64-bit build; one service call round trip, one cancelled call, one structured error.
2. API module, error parsing, event subscription, and the fake API for the unit tests.
2a. UI foundation: tokens, both themes, fonts, the stylesheet and the ported components.
2b. The window without a title bar, the tab strip and the tab store, with empty tabs.
3. A route serving a fixed test image; confirm `<img>` loads it in dev and in a production build, and that it is cached.
4. `Boot`, `Query`, `Rows` over a synthetic 150,000-row library; measure the ID call.
5. Virtual grid with placeholders only; measure scroll frame time.
6. Thumbnails through `/thumb`; miss handling; `thumbs.ready`.
7. `SetVisible` and the fling rule.
8. Selection, keyboard map and its help overlay, delete to recycle bin.
9. Viewer with `/file` and `/preview`.
10. Folder tree, address bar and per-tab history; folder tiles; the expanded view of library folders.
11. Sort and filter bar.
12. Status pill and status line, queue screen as a tab, worker state.
13. Settings as a tab, with the about and diagnostics page; marking a folder as library, with the drive rule and the exclusions ([ADR 0025](adr/0025-library-folder-rules-and-exclusions.md)); the first-run hint; the missing-files filter.
14. Window state, saved tabs, single instance, log, clean shutdown; the start-up dialogs.

Phase 1b:

15. The expanded view of a folder not stored yet: `Walk`, `walk.progress` and `StopWalk`. Pruning of visited folders.
16. System icons through `/icon` (built 2026-11-25).
17. File operations: new folder, rename, move, copy; files dropped in from Explorer.
18. List and details views.

## Open questions

| Question | Blocks |
|---|---|
| How long does a call returning 150,000 IDs take? If slow, the list is fetched from a route as binary | Step 4 |
| The real scroll-height limit of WebView2 | Only matters near a million files |
| Does a window without the system title bar keep dragging, snap layouts and edge resizing in Wails v3 | Step 2b; decides between the strip as title bar and the fallback in ADR 0022 |
| Do buffered range replies give working video seeking | Video, later |

Answered on 2026-11-23: two stored thumbnail sizes, the larger made on demand; cell size is a slider in the toolbar; the theme follows Windows, with an override in settings ([ADR 0023](adr/0023-ui-foundation-and-design-system.md)).
