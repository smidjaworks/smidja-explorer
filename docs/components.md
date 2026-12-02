# Component inventory

Every part that has to exist, by layer, with the phase it first appears in ([plan](plan.md#phases)). Phase 1 means 1a unless the row says otherwise.

## Go app: core

| Component | Does | Phase | Contract, ADR or code |
|---|---|---|---|
| Library store | All `library.db` access, schema, migrations | 1 | `Library`; [0003](adr/0003-sqlite-single-store.md) |
| Thumbnail store | `thumbs.db` read and write, versions | 1 | `ThumbStore`; [0004](adr/0004-thumbnail-cache-and-asset-handler.md) |
| Lister | Reads one folder's entries into the library; every folder the owner opens | 1 | `FileStore`, `Platform`; [0020](adr/0020-explorer-navigation.md) |
| Walker | Lists a subtree for library folders and, on demand, the expanded view (`walk.progress`); skips junctions and links | 1a; 1b on demand | `internal/app/walks.go`; [0020](adr/0020-explorer-navigation.md) |
| Folder tree and pruning | Parent links, library flag; rows of folders outside the library not opened for 30 days are removed | 1a; pruning 1b | `internal/app/prune.go`; [0020](adr/0020-explorer-navigation.md) |
| System icons | A file type's icon, fetched once per extension, served on `/icon/` | 1b | `Files.Icon`, `internal/app/icons.go` |
| Watcher | New, changed and removed files: library folders always, the open folder while shown | 1 | `Platform`; [0037](adr/0037-watching-library-folders.md) |
| Thumbnail clean-up | Removes thumbnails of files that are gone, plus a sweep on the set interval; `thumbs.cleanup` | 1 | `internal/app/cleanup.go`, `cleanupsched.go`; [0038](adr/0038-cleaning-up-thumbnails.md) |
| Job queue and scheduler | Priorities, on-screen set, retries, crash isolation; the thumbnail backlog today | 1 | `JobQueue`, `internal/app/backlog.go`; [0005](adr/0005-worker-process.md), [0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md) |
| Governor | When background work may run: full-screen programs, battery; later listed programs, GPU and CPU use, schedule | 1, full in 4 | `Governor`, `Activity`; [0021](adr/0021-activity-aware-background-work.md) |
| Perceptual hash | From the worker's grey image, in Go | 1 | `internal/phash` |
| Worker client | Starts, supervises and restarts the worker; deadlines | 1 | `Worker`; [0006](adr/0006-worker-protocol.md) |
| File operations | Delete to the recycle bin as an option ([0033](adr/0033-deleting-is-an-option-with-guards.md)); new folder, rename, move, copy | 1a delete; 1b the rest | `LibraryAPI.Delete`, `FileOpsAPI`, `internal/transfer` |
| Evidence store | Raw statements per file, view, producer | 1 | `EvidenceStore`; [0012](adr/0012-evidence-and-merge-pipeline.md) |

Later phases, with their contracts and ADRs:

| Phase | Components |
|---|---|
| 2 | File identity (a moved or renamed file recognised by size, time and MD5, so tags follow it); origin reader (`OriginReader`, [0009](adr/0009-source-capture.md)); batcher (downloads grouped by time gap and site, `Batch`); the site list and filename parsers (post ID or hash, `internal/sites`); sidecar reader (tag `.txt`, metadata `.json` or `.yaml`, `Extractor`); duplicate finder (MD5, perceptual hash; `internal/dupes`, `DuplicateStore`, `DuplicatesAPI`); the purge of rows deleted 30 days before (`Purger`); a copy of each database before a schema change (the scheduled copy of `library.db` moved to 4c) |
| 3 | Tag store and aliases (`TagStore`, [0010](adr/0010-typed-tags-and-character-identification.md)); merger (normalise, merge by trust, review items, `Merger`); search (FTS5, [0017](adr/0017-storage-layout-and-query-strategy.md)) |
| 3b | Saved views, favourites and collections; undo log for tag and file operations; sidecar JSON export; integrity check at start and repair |
| 4 | Tokenizer in Go (`internal/tokenize`, [0007](adr/0007-ml-runtime-without-python.md)); model manager (catalogue, downloads, the known-answer check, states, selection, GPU pack; `internal/models`, [0014](adr/0014-model-management.md), [0047](adr/0047-phase-4-fast-models.md)); resumable hash-checked downloader (`RemoteFile`); vector index (`VectorIndex`); classifier (a rule per tag fitted in Go from the owner's examples, scoring stored embeddings; [0013](adr/0013-categorisation.md), [0044](adr/0044-the-classifier-learns-rules-not-models.md)); clusterer; extractors, taggers and embedders ([0015](adr/0015-extractors-and-describers.md)) |
| 4c | Scheduled copy of `library.db` and a restore from Settings; a table component; a tile state for a gone file (built: `GridTile` `gone`); one tile size for every grid of pictures (board 66) |
| 4d | Find similar from any picture and from an outside image; search by a sentence ([0055](adr/0055-find-similar-from-anywhere.md)) |
| 4e | Format adapters giving a stand-in image ([0056](adr/0056-stand-in-images-for-more-formats.md)); palette extraction, its store and search ([0057](adr/0057-colour-palette-and-search-by-colour.md)) |
| 5 | Description client for a local `llama-server` (MiniCPM-V 4.6, Qwen3.5-2B), OpenAI-compatible; the server started and stopped by the app; description vectors; caption client (its own interface in the pattern of `Tagger`, [0008](adr/0008-two-tier-image-description.md)); leftover resolver, a local LLM picking from candidates (`LeftoverResolver`); privacy policy and sent log (`PrivacyPolicy`, `SentLog`, [0016](adr/0016-privacy-local-and-remote-producers.md)) |
| 7 | The app's own name; `rl`; `rl mcp`; the "never send" rules MCP honours ([0028](adr/0028-command-line-and-mcp-server.md)) |
| 8 | Linux platform code; installer, updates, Linux package; a second language ([0058](adr/0058-release-installer-updates-and-languages.md)) |

## Go app: shell

Details in [wails.md](wails.md).

| Component | Does | Phase | ADR or code |
|---|---|---|---|
| Services | Thin call surface with DTOs (`services` in `shell.go`), and one for the start-up window | 1 | [0019](adr/0019-ui-to-app-communication.md) |
| Event hub | Coalesced change events; file IDs gathered by `IDHub` (`internal/app/hub.go`) | 1 | [0019](adr/0019-ui-to-app-communication.md) |
| Routes | `/thumb/`, `/file/`, `/preview/`, `/icon/` (`api.RouteThumb` and the others in `internal/api/events.go`) | 1 | [0004](adr/0004-thumbnail-cache-and-asset-handler.md) |
| Settings | Typed settings in `library.db`; the data folder named in `data-folder.json`; moving it, with the old one kept | 1 | [0017](adr/0017-storage-layout-and-query-strategy.md) |
| Platform layer | Windows-specific code behind `Platform` | 1 | [0011](adr/0011-windows-first-portable.md) |
| Logging and diagnostics | Rotating log (`internal/app/logfile.go`), worker stderr, copy diagnostics (`AppService.Diagnostics`) | 1 | |
| Storage measurement | Settings › Storage (board 70): the app's own files and the models folder by a stat each, the pictures by sums in `library.db`, the drives by `Platform.DriveSpace`; in the background `library.db` by table (`sqlitedb.TableSpace`, SQLite's `dbstat`), `thumbs.db` by size, `vectors.db` by model, the duplicates; kept with its time (`internal/app/storage*.go`, `StorageService`) | 4c | |
| App lifecycle | Single instance, a window without the system title bar, window state, clean shutdown | 1 | [0022](adr/0022-tabs-and-window-chrome.md) |
| Tray | The icon by the clock in four states, its menu, closing to the tray, the first-close question, start with Windows (board 33) | 1d | [0040](adr/0040-the-app-keeps-running-in-the-tray.md) |
| Library folder rules | Fixed local drives only; excluded folders, name patterns and `.ignore` files, checked by the scanner and the watcher | 1a | [0025](adr/0025-library-folder-rules-and-exclusions.md) |
| Start location | The last folder shown, or the pictures folder the first time; no set-up screen | 1 | [0020](adr/0020-explorer-navigation.md) |

## Worker (Zig, with C shims)

Details in [worker.md](worker.md); the wire format is [protocol.md](design/protocol.md).

| Component | Does | Phase |
|---|---|---|
| Protocol loop | Reads requests, writes replies, logs to stderr | 1 |
| libvips shim (C) | Thumbnail, probe, preview (a larger `thumbnail`); decode to RGB in 4 | 1 |
| Hashing | MD5; the grey image for the perceptual hash | 1 |
| ONNX Runtime shim (C) | Load runtime, sessions, run | 4 |
| Preprocessing | Resize, normalise, layout per model manifest | 4 |

## UI (Preact)

Details in [wails.md](wails.md).

| Component | Does | Phase |
|---|---|---|
| UI foundation | Tokens, Paper and Graphite themes, shipped fonts, the design system's stylesheet and its components, one pattern to one component (panel and bar titles a level 2 `Heading`, a card's label level 3; the sort's `Popover`, the keyboard help a `Dialog` with `width`, "Add a program" a `MenuButton`, the renaming row a `ListRow` with a `Field`; board 69), plus `Floating` and `VirtualGrid`: 41 in `frontend/src/ui` (with `Table`), listed in its README ([0023](adr/0023-ui-foundation-and-design-system.md)) | 1a |
| Tab strip, tab store, window buttons | Folder and tool tabs in place of the title bar; browser stores per tab; tabs restored at start ([0022](adr/0022-tabs-and-window-chrome.md)); every tab's close button shown on the active tab, on hover and on focus, its room kept, and a middle click closing any tab (board 67) | 1a; close on every tab 4c |
| Gone tiles | `GridTile` state `gone` for a file no longer there or out of reach: the picture grey under a veil, a dashed edge, where it went at the top left; a copy in the recycle bin in Duplicates, a file missing from a collection or not found, every file of a library folder not connected (without words, under the banner) (boards 8, 40, 51) | 4c |
| Table | `Table<T>`: one table for every list of rows with columns, its rows ListRows; a sortable header a button with the arrow and `aria-sort`, a first press sorting names A to Z and counts most first; numbers at the right in count type; Up, Down, Home, End and Enter in a grid, a plain table without rows to choose; a plain empty state under the header; a sticky header in its own scroll box (board 68). The Queue's two lists and Settings › Storage's lists are on it; Settings' other lists and the tag lists next | 4c |
| API module | The only code that calls Go; error parsing; a fake for unit tests | 1 |
| Stores | View state in signals, per tab; refetch on events; a hidden tab reads its folder again when shown | 1 |
| Virtual grid | Draws visible rows only; folder tiles, media, other files; reports the on-screen set; sections with sticky headings | 1 |
| Tile size | One size for every grid of pictures, 120 to 640 pixels (168 the default, the `tile` token), the picture that high and four thirds of it wide; every cell keeps that width, as many columns as fit, centred (`cellWidth`, VirtualGrid's `fixed`): the toolbar's Size slider in Grid, Ctrl+ and Ctrl- in every tab with a grid; kept in the settings (`tilesize.ts`, `SettingsService.SaveTileSize`, board 66) | 4c |
| Date groups | Files sorted by a date under sticky level 4 `Heading`s (Today to each earlier year), as sections of the grid; a header selects its group; Ctrl+Up and Ctrl+Down; the switch "Groups" (board 30; `dategroups.ts`, `grouping.ts`) | 1b |
| Folder tree, address bar, history, view toggle | Drives, known and library folders, lazy children; breadcrumbs, typed paths; back, forward, up per tab; folder or expanded view | 1 |
| Sort and filter bar | Sort keys, kind, text, tag | 1 |
| Viewer | Fit, fill, actual size, zoom in steps and around the pointer, pan, navigator, previous and next, turns kept per file, flips, grey, full screen, info panel, note | 1 |
| Viewer transforms | Turns kept per file (`files.turn`) and drawn in the grid, flip top to bottom, Fill, zoom steps, typed and around the pointer, pan, navigator, full screen (board 35, [0042](adr/0042-viewer-transforms.md)) | 1d |
| Metadata in the viewer's panel | The file's part folded to kind, size and dimensions; the embedded metadata read-only in parts (camera, text in the file, description and rights), keywords as muted chips, other fields folded; Copy all; the folds kept between starts (`frontend/src/metadata.ts`, `views/ViewerMetadata.tsx`, `internal/metadata`, board 31) | 2 |
| Selection model | Click, Shift-range, Ctrl-toggle, select all over the ID list; a date group's span from its header | 1 |
| Keyboard map | One table of shortcuts with its help in a wide `Dialog` ([key map](wails.md#key-map)) | 1 |
| Status pill and status line | Background work and why it waits, one pause and resume button; counts and worker state | 1 |
| Banners, toasts, dialogs, menus | Driven by error codes and states; the start-up dialogs | 1 |
| Settings and queue screens | Folders, data folder, appearance, background work, keyboard, about; jobs by kind, failures | 1 |
| Storage page | Settings › Storage (board 70): what the library takes on disk, the quick part at once and the slow part (tables, thumbnail sizes, vectors per model, duplicates) filling in on `storage.measured`; the actions that exist today, the others marked proposed (`storage.ts`, `storageRows.ts`, `views/SettingsStorage.tsx`; `internal/app/storage*.go`, `StorageService`) | 4c |
| Drop target | Files dragged in from Explorer go into the folder under the pointer | 1b |
| Tag editor | Add and remove on a selection | 1c |
| Tag manager, first version | A tab of its own (board 32): tags by kind and on no file, found by name or another name; rename, kind, a character's series, other names, description, merge, delete; `tagmanager.ts`, `views/TagManager*.tsx` | 1c |
| Sidebar | Folder tree and tags; pins (1d); later sites, batches, saved views; each group a level 3 `Disclosure`, the rows of work under "To sort out" (board 65) | 1 onwards |
| Pins | Folders and files at the top of the sidebar with the owner's label, icon and tint; the `pins` table of `library.db`; `IconPicker` (board 34, [0041](adr/0041-pinned-items-in-the-sidebar.md)) | 1d |
| Batch labelling, duplicates screen | | 2 |
| Tag manager's suggestions, review screen, search box | | 3 |
| Model screens, clusters screen | | 4 |
| Privacy screen | | 5 |

## Build, test and release

| Component | Does | Phase |
|---|---|---|
| Lock file and fetch script | Pinned versions and hashes (`deps.lock.json`, `cmd/fetchdeps`) | 0 |
| Build script | UI, app and worker in one command | 1 |
| Test corpus | A few hundred real files: every format, corrupt files, odd names, huge images | 0 |
| Synthetic library | 150k small images from a seed (`cmd/synthlib`); `cmd/measure` runs the targets on it ([measured-targets.md](measured-targets.md)) | 0 |
| Performance budget | Time to first screen, scroll frame time, query time, thumbnails per second | 0 |
| Protocol tests | Golden pairs against the real worker | 1 |
| Third-party notices | `internal/notices/licences.json` from `cmd/notices`, shown under Licences | 1b |
| Package | Portable folder (`wails3 task portable`); an NSIS installer when the app is shared | 1b, later |
| Update path | How a new version replaces the old one and migrates the databases | 3 |
| Known-answer tests | Reference outputs per model family | 4 |
| Command line `rl.exe` | `ls`, `find`, `info`, `tags`, `similar`, `status`; `--json` | 7 |
| MCP server | `rl mcp` over stdio; read tools, tag changes only when allowed; honours the privacy rules | 7 |
