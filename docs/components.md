# Component inventory

Every part that has to exist, by layer, with the phase it first appears in. Phases are defined in the [plan](plan.md#phases). "New" marks parts added in the gap review of 2026-11-22 that the earlier documents did not cover.

Phase 1 is split into 1a and 1b ([plan](plan.md#phases)). A phase of 1 in the tables means 1a unless the row says otherwise.

## Go app: core

| Component | Does | Phase | Contract or ADR |
|---|---|---|---|
| Library store | All `library.db` access, schema, migrations | 1 | `Library`; [0003](adr/0003-sqlite-single-store.md) |
| Thumbnail store | `thumbs.db` read and write, versions | 1 | `ThumbStore`; [0004](adr/0004-thumbnail-cache-and-asset-handler.md) |
| Lister | Reads one folder's entries and writes scan columns; used on every folder the owner opens | 1 | `FileStore`, `Platform`; [0020](adr/0020-explorer-navigation.md) |
| Walker | Lists a whole subtree for the expanded view and for library folders; skips junctions and links. Built: the walk on demand reports `walk.progress` (`internal/app/walks.go`) | 1a for library folders; 1b on demand | [0020](adr/0020-explorer-navigation.md) |
| Folder tree and pruning | Parent links, library flag, removal of the rows of folders outside the library not opened for 30 days. Built (`internal/app/prune.go`) | 1a; pruning in 1b | `Dir`, `FileStore`; [0020](adr/0020-explorer-navigation.md) |
| System icons | The icon for a file type, fetched once per extension and served on `/icon/`. Built (`Platform.FileIcon`, `internal/app/icons.go`) | 1b | `Platform`; [0020](adr/0020-explorer-navigation.md) |
| Watcher | Picks up new, changed and removed files: always for library folders, and for the open folder while it is shown. Built ([0037](adr/0037-watching-library-folders.md)) | 1 | `Platform` |
| File identity (new) | Recognises a moved or renamed file by size, time and MD5, so tags follow it | 2 | none yet |
| Thumbnail clean-up | Deletes the thumbnails of files that are gone where their rows go, and a sweep on the interval set in the app; event `thumbs.cleanup`. Built (`internal/app/cleanup.go`, `cleanupsched.go`) | 1 | `ThumbStore`; [0038](adr/0038-cleaning-up-thumbnails.md) |
| Job queue and scheduler | Priorities, on-screen set, retries, crash isolation | 1 | `JobQueue`; [0005](adr/0005-worker-process.md). Built for the thumbnail backlog (`internal/app/backlog.go`, [0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)) |
| Governor | Decides when background work may run: games, listed programs, GPU and CPU use by others, battery, schedule | 1, full in 4 | `Governor`, `Activity`; [0021](adr/0021-activity-aware-background-work.md) |
| Perceptual hash | Computed in Go from the worker's small grey image | 1 | `PerceptualHash` |
| Tokenizer | Text to token numbers for `embed_text`, in Go | 4 | `Tokenizer`; [0007](adr/0007-ml-runtime-without-python.md) |
| Worker client | Starts, supervises and restarts the worker; deadlines | 1 | `Worker`; [0006](adr/0006-worker-protocol.md) |
| File operations | New folder, rename, move, copy, keeping the database in step. Delete to the recycle bin, for files, as an option ([0033](adr/0033-deleting-is-an-option-with-guards.md)) | 1a for delete; the rest in 1b | `FileOpsAPI`; `LibraryAPI.Delete` |
| Origin reader | Recorded download origin | 2 | `OriginReader`; [0009](adr/0009-source-capture.md) |
| Batcher | Groups downloads by time gap and site | 2 | `Batch` |
| Filename parsers | Post ID or hash from known name patterns | 2 | `FilenameParser` |
| Sidecar reader | Tag `.txt` and metadata `.json` or `.yaml` beside a file | 2 | `Extractor` |
| Duplicate finder | Exact by MD5, near by perceptual hash | 2 | none yet |
| Evidence store | Raw statements per file, view, producer | 1 | `EvidenceStore`; [0012](adr/0012-evidence-and-merge-pipeline.md) |
| Tag store and aliases | Typed tags, alias table, states | 3 | `TagStore`; [0010](adr/0010-typed-tags-and-character-identification.md) |
| Merger | Normalise, merge by trust, review items | 3 | `Merger` |
| Search | FTS5 index and query parsing | 3 | [0017](adr/0017-storage-layout-and-query-strategy.md) |
| Saved views (new) | Named filters, favourites, collections | 3 | none yet |
| Undo log (new) | Reverses the last tag and file operations | 3 | none yet |
| Export and backup (new) | Sidecar JSON export; scheduled copy of `library.db` | 2 for the copy, 3 for the export | none yet |
| Model manager | Catalogue, downloads, selection, GPU pack | 4 | `ModelManager`; [0014](adr/0014-model-management.md) |
| Downloader | Resumable, hash-checked downloads | 4 | `RemoteFile` |
| Vector index | Embeddings in memory, similarity search | 4 | `VectorIndex` |
| Classifier | Categories and known characters from embeddings | 4 | [0013](adr/0013-categorisation.md) |
| Clusterer | Groups similar untagged files | 4 | none yet |
| Extractors and describers | Views per file type, descriptions per content kind | 4 | [0015](adr/0015-extractors-and-describers.md) |
| Fetcher | Runs gallery-dl, when the owner has downloaded it and switched it on; capture and enrichment | 5 | `Fetcher` |
| Caption client | OpenAI-compatible HTTP client | 5 | `Describer`; [0008](adr/0008-two-tier-image-description.md) |
| Leftover resolver | Local LLM picks from a candidate list | 5 | `LeftoverResolver` |
| Privacy policy and sent log | Check before each remote job; record of what left | 5 | `PrivacyPolicy`, `SentLog`; [0016](adr/0016-privacy-local-and-remote-producers.md) |

## Go app: shell

| Component | Does | Phase | Contract or ADR |
|---|---|---|---|
| Services | Thin call surface for the UI, with DTOs; seven structs registered with Wails v3 so far (`services` in `shell.go`), and one for the start-up window | 1 | [0019](adr/0019-ui-to-app-communication.md) |
| Event hub | Coalesced change events to the UI; `thumbs.ready` and `tags.changed` gather file IDs through `IDHub` (`internal/app/hub.go`) | 1 | [0019](adr/0019-ui-to-app-communication.md) |
| Routes | `/thumb/`, `/file/`, `/preview/` as services that serve HTTP; `/icon/` in 1b (`api.RouteThumb` and the others in `internal/api/events.go`) | 1 | [0004](adr/0004-thumbnail-cache-and-asset-handler.md), [0019](adr/0019-ui-to-app-communication.md) |
| Settings | Typed settings in `library.db`; the data folder's location in a small bootstrap file under the user's app data (`data-folder.json`); moving the data folder, with the old one kept | 1 | `Settings`; [0017](adr/0017-storage-layout-and-query-strategy.md) |
| Platform layer | Windows-specific code behind interfaces | 1 | `Platform`; [0011](adr/0011-windows-first-portable.md) |
| Logging and diagnostics (new) | Rotating log file (`internal/app/logfile.go`), worker stderr capture, "copy diagnostics" (`AppService.Diagnostics`) | 1 | none |
| App lifecycle (new) | Single instance, a window without the system title bar, window size and position, clean shutdown of worker and jobs | 1 | [0022](adr/0022-tabs-and-window-chrome.md) |
| Library folder rules (new) | Fixed local drives only; excluded folders, name patterns and `.ignore` files, checked by the scanner and the watcher | 1a | [0025](adr/0025-library-folder-rules-and-exclusions.md) |
| Start location | Opens the last folder shown, or the pictures folder the first time; no set-up screen | 1 | [0020](adr/0020-explorer-navigation.md) |

## Worker (Zig, with C shims)

| Component | Does | Phase |
|---|---|---|
| Protocol loop | Reads requests, writes replies, logs to stderr | 1 |
| libvips shim (C) | Thumbnail, probe, decode to RGB | 1 |
| Hashing | MD5; the small grey image for the perceptual hash | 1 |
| Preview (new) | A large WebP of formats the webview cannot show; reuses `thumbnail` with a bigger size | 1 |
| ONNX Runtime shim (C) | Load runtime, sessions, run | 4 |
| Preprocessing | Resize, normalise, layout per model manifest | 4 |

Details in [worker.md](worker.md); the wire format is in [protocol.md](design/protocol.md).

## UI (Preact)

Details, including the virtual grid, are in [wails.md](wails.md).

| Component | Does | Phase |
|---|---|---|
| UI foundation (new) | Tokens as CSS variables, Paper and Graphite themes, shipped fonts, the design system's stylesheet, and its 25 components ported to Preact ([0023](adr/0023-ui-foundation-and-design-system.md)) | 1a, first |
| Drop target (new) | Files dragged in from Explorer are copied into the folder under the pointer ([0025](adr/0025-library-folder-rules-and-exclusions.md)) | 1b |
| Tab strip and tab store (new) | Folder and tool tabs in place of the title bar; one set of browser stores per folder tab; tabs restored at start ([0022](adr/0022-tabs-and-window-chrome.md)) | 1a |
| Window buttons (new) | Minimise, maximise and close drawn in the strip; the strip is the drag region | 1a |
| API module | The only code that calls Go; error parsing; mock for browser development | 1 |
| Stores | View state in signals, per tab; refetch on events; a hidden tab keeps its list and reads its folder again when shown ([0022](adr/0022-tabs-and-window-chrome.md), amended) | 1 |
| Virtual grid | Renders only visible rows; folder tiles, media and other files; reports the on-screen set | 1 |
| Folder tree | Drives, known folders, pinned library folders; lazy children; expand all below | 1 |
| Address bar and history | Breadcrumbs, typed paths, back, forward, up; one history per tab | 1 |
| View toggle | Folder view or expanded view | 1 |
| Sort and filter bar | Sort key, media kind, text | 1 |
| Viewer | Zoom, pan, previous and next, info panel | 1 |
| Selection model | Click, shift-range, ctrl-toggle, select all over the ID list | 1 |
| Keyboard map (new) | One table of shortcuts, shown in a help overlay ([key map](wails.md#key-map)) | 1 |
| Status pill and status line (new) | Background work and why it is paused, with one pause and resume button (run now in phase 4); counts and worker state | 1 |
| Banners, toasts, dialogs, menus (new) | Design-system components driven by error codes and states; the start-up dialogs | 1 |
| Settings screens | Folders, data folder, appearance, background work, about and diagnostics; later privacy. Models and the caption server address are on the Models screen | 1 onwards |
| Queue screen | Jobs by kind, pause, failures with reasons | 1 |
| Sidebar | The folder tree; later sites, batches, tag tree, saved views | 1 onwards |
| Batch labelling | Label a run of downloads at once | 2 |
| Duplicates screen | Review exact and near duplicates | 2 |
| Tag editor | Add and remove on a selection, with type-ahead over aliases | 3 |
| Tag manager (new) | Rename, merge, retype tags; edit aliases | 3 |
| Review screen | Confirm and reject in bulk; conflicts | 3 |
| Search box | Tags, text, later description | 3 |
| Model screens | Catalogue, download progress, role selection | 4 |
| Clusters screen | Name a group once to tag all | 4 |
| Capture screen | Paste a URL, progress, results | 5 |
| Privacy screens | Rules, remote marker, sent log | 5 |

## Build, test and release

| Component | Does | Phase |
|---|---|---|
| Lock file and fetch script | Pinned versions and hashes for every dependency | 0 |
| Build script | UI, app and worker in one command | 1 |
| Test corpus (new) | A few hundred real files: every format, corrupt files, odd names, huge images | 0 |
| Synthetic library (new) | A generated folder tree of 150k small JPEG and PNG images (`cmd/synthlib`), the same for the same seed, to time the scan, the thumbnails and the queries without the real folder; `cmd/measure` runs the targets on it ([measured-targets.md](measured-targets.md)) | 0 |
| Protocol tests | Golden request and reply pairs run against the real worker | 1 |
| Known-answer tests | Reference outputs per model family | 4 |
| Performance budget (new) | Written targets: time to first screen, scroll frame time, query time, thumbnails per second | 0 |
| Package | A portable folder with the worker and DLLs beside the app in 1b (`cmd/portable`, `wails3 task portable`); an NSIS installer when the app is shared | 1b, later |
| Command line `rl.exe` (new) | Console front end over the core: `ls`, `find`, `info`, `tags`, `similar`, `status`; `--json` | 7 |
| MCP server (new) | `rl mcp` over stdin and stdout; read tools, tag changes only when allowed; honours the privacy rules | 7 |
| Update path (new) | How a new version replaces the old one and migrates the databases | 3 |
| Third-party notices | Licence texts for shipped libraries; `internal/notices/licences.json`, written by `cmd/notices` on every build and shown under Licences | 1a for the fonts; the full page in 1b |
