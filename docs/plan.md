# Reference library: implementation plan

Date: 2026-11-22. Status on 2026-11-25: phases 1a, 1b and 1c are built; phase 0 has checks still open; phases 2 to 7 are designs.

Companion documents:

- [Architecture decision records](adr/README.md)
- [Build and dependencies](build.md)
- [Component inventory](components.md): every part, by layer, with its phase
- [Design review of 2026-11-22](review.md): contradictions fixed, gaps, open questions
- [The Wails part](wails.md): the Go shell and the UI, with the [call surface](../internal/api)
- [The worker](worker.md): everything written in Zig and C
- [Worker protocol](design/protocol.md), with its [schema](design/protocol/schema.json) and [golden transcripts](design/protocol/golden)
- [Go interfaces and structures](../internal/contracts)
- Diagrams: [architecture](diagrams/architecture.svg), [description pipeline](diagrams/pipeline.svg), [dependencies and build](diagrams/dependencies.svg), [UI to app communication](diagrams/ui-bridge.svg), [inside the worker](diagrams/worker.svg), [the Wails part](diagrams/wails-app.svg), [background work](diagrams/background.svg), [the life of a file's row](diagrams/lifecycle.svg), [tags by hand](diagrams/tags.svg)

`reflib` and `rlworker` are working names.

## Goal

A file explorer for Windows that is also a reference library. It browses any folder like a normal explorer, and for folders marked as library it does much more. It starts from a collection of about 150,000 images in one folder, and:

1. Shows any folder, or a folder with all its subfolders expanded into one list, newest-first, instantly, at any size. Windows Explorer cannot sort the 150,000-image folder.
2. Knows where each file came from: site, artist, post, caption.
3. Tags, categorises and describes files, with models doing most of the work and the owner confirming.
4. Stays generic enough to handle video and documents later.

## Requirements

| # | Requirement | Decided in |
|---|---|---|
| R1 | Newest-first browsing of 150k files, smooth scrolling | [0003](adr/0003-sqlite-single-store.md), [0004](adr/0004-thumbnail-cache-and-asset-handler.md), [0017](adr/0017-storage-layout-and-query-strategy.md) |
| R2 | Source per file: site, artist, post, caption | [0009](adr/0009-source-capture.md) |
| R3 | Batch labelling for runs of downloads | [0009](adr/0009-source-capture.md) |
| R4 | Typed tags, including character across artists | [0010](adr/0010-typed-tags-and-character-identification.md) |
| R5 | Model description (Qwen or another vision model) | [0008](adr/0008-two-tier-image-description.md) |
| R6 | Smart merge of tags from file, source site and models | [0012](adr/0012-evidence-and-merge-pipeline.md) |
| R7 | Categories: medium (photo, art) and subject (cosplay, nature) | [0013](adr/0013-categorisation.md) |
| R8 | Models downloaded and selectable, not bundled | [0014](adr/0014-model-management.md) |
| R9 | Generic over file types; images first | [0015](adr/0015-extractors-and-describers.md) |
| R10 | No content leaves the machine unless allowed | [0016](adr/0016-privacy-local-and-remote-producers.md) |
| R18 | Tagging and the logic around it run on this machine. No image, and no hash of one, is sent to a service to identify it | [0032](adr/0032-no-reverse-lookup.md) |
| R19 | A file leaves only by a trip to the recycle bin, never for good, and only once the owner has switched deleting on | [0033](adr/0033-deleting-is-an-option-with-guards.md) |
| R20 | Tags can be added by hand to one file or a selection, before any source or model exists | [0034](adr/0034-tags-added-by-hand.md) |
| R21 | A folder can be sorted by several keys, each with its own direction; one key stays the default | [0035](adr/0035-sorting-by-several-keys.md) |
| R22 | A tag can say in words what it entails; on request, images are matched to that description and the tag is suggested | [0036](adr/0036-tags-with-a-description-matched-on-demand.md) |
| R23 | A file that lands in a library folder while the app runs appears without a restart | [0037](adr/0037-watching-library-folders.md) |
| R11 | Low disk use; index and thumbnails on an SSD by setting | [0017](adr/0017-storage-layout-and-query-strategy.md) |
| R12 | Go and Wails v3, Preact 11 UI, Zig for native parts, no Python, CUDA | [0002](adr/0002-go-wails-preact.md), [0005](adr/0005-worker-process.md), [0007](adr/0007-ml-runtime-without-python.md) |
| R13 | Windows first; Linux kept possible | [0011](adr/0011-windows-first-portable.md) |
| R15 | Background work runs only when the machine is free: not during a game or another demanding program | [0021](adr/0021-activity-aware-background-work.md) |
| R16 | Go by default; Zig only for what needs the C libraries | [0005](adr/0005-worker-process.md) |
| R17 | Ready for other interface languages: all text the app writes comes from a message catalogue. English only until a later phase | [0030](adr/0030-interface-languages.md) |
| R14 | Works as a normal file explorer: any folder, subfolders, a folder tree, and a folder expanded with all its subfolders | [0020](adr/0020-explorer-navigation.md) |

Explicitly not in the first versions: HDD-specific storage tuning, a browser extension, video and document support, a Linux build, a second interface language.

## Architecture in brief

Three long-running processes ([diagram](diagrams/architecture.svg)):

| Process | Language | Owns |
|---|---|---|
| `reflib.exe`, the app | Go, with the Preact UI in a webview | UI, the databases, job queue, sources, merge, downloads |
| `rlworker.exe`, the worker | Zig, with two small C shims | Decoding, thumbnails, hashing, ONNX inference on CUDA |
| A caption server run by the owner and reached through its API (Qwen VL) | n/a | The caption model |

The UI and the app talk over three channels: calls, change events, and plain image requests ([0019](adr/0019-ui-to-app-communication.md)). The app talks to the worker with JSON lines over stdin and stdout, and to the model server over HTTP. It also runs helper programs on demand: gallery-dl now, ffmpeg later.

### Components of the Go app

| Component | Responsibility | Interfaces |
|---|---|---|
| Library | The only code that opens `library.db`: files, sources, evidence, tags, jobs | `Library` |
| Thumb store | Thumbnails in `thumbs.db` | `ThumbStore` |
| Vector index | Embeddings in memory, brute-force search; persisted in `vectors.db` ([ADR 0027](adr/0027-embeddings-in-their-own-file.md)) | `VectorIndex`, `VectorStore` |
| Indexer | Scan, watch, batch grouping | `Platform`, `FileStore` |
| Job queue and scheduler | Priorities, what is on screen, hand-out, retries, crash isolation | `JobQueue` |
| Worker client | Starts and supervises the worker, speaks the protocol, enforces deadlines | `Worker` |
| Pipeline | Extractors, describers, aggregation, classifier, merge, leftover resolver | `Extractor`, `Describer`, `Aggregator`, `Merger`, `LeftoverResolver` |
| Capture | Recorded origin, filename parsers, gallery-dl | `OriginReader`, `FilenameParser`, `Fetcher` |
| Model manager | Catalogues, downloads, active and pending selection, GPU pack, tools | `ModelManager`, `ModelServer` |
| Caption client | OpenAI-compatible HTTP client | `Describer` |
| Matcher | Scores images against the descriptions of tags: stored vectors first, then the caption client for a shortlist. Runs when asked ([0036](adr/0036-tags-with-a-description-matched-on-demand.md)) | `Describer` |
| Policy | Local or remote check before each job; log of what was sent | `PrivacyPolicy`, `SentLog` |
| App layer | Services, event hub, HTTP routes ([0019](adr/0019-ui-to-app-communication.md)) | n/a |

All of these are in [internal/contracts](../internal/contracts), with in-memory fakes for the library, the thumbnail store, the vector store and the platform. It is a first cut of the shapes, not a finished API.

## Data model

### `library.db`

| Table | Holds | Notes |
|---|---|---|
| `dirs` | Every folder the app has listed: path, parent, library flag, when listed and last visited | Each path stored once. The parent links answer "this folder and everything below". Non-library folders not visited for 30 days are pruned, with their thumbnails |
| `files` | One narrow row per file: folder, name, kind, size, times, dimensions, hashes, note, when it was deleted in the app | Indexed on created time; the hot table. The scanner writes only the scan columns, so a rescan never wipes probe results |
| `origins` | Host and referrer URL per file | From `Zone.Identifier` |
| `sources` | Posts: site, URL, author, caption, hashtags, dates | One post can cover many files |
| `file_sources` | Which file came from which post | |
| `batches`, `batch_files` | Download runs and their labels | |
| `tags` | Canonical tags: type, name, parent | Names stored once |
| `aliases` | Raw spelling to tag | Normalised text |
| `file_tags` | Tag on a file: state, confidence, producers | Indexed both ways: by file and by tag |
| `review_items` | Conflicts, unsure picks, unresolved raw tags, proposed new tags | Replaced per file by each merge |
| `evidence` | Raw statements: file, view, producer, model, kind, source, payload | The input to the merge. Captions live here; there is no separate captions table |
| `search` (FTS5, contentless) | Index over captions, source captions, notes and tag names | Holds the index only; the text stays in `evidence`, `sources`, `files` and `tags` |
| `jobs` | Pending and failed work, one row per file, kind, producer and model | Small; done jobs are deleted |
| `sent_log` | What left the machine: file, producer, host, what, when | |
| `models`, `model_roles` | Installed models with their manifest; the active and the pending model per role | |
| `settings` | One row per setting, the value as JSON | Also holds the exclusions and name patterns ([0025](adr/0025-library-folder-rules-and-exclusions.md)) and the open tabs ([0022](adr/0022-tabs-and-window-chrome.md)) |
| `saved_views` | A stored filter under a name | Phase 3 |
| `collections`, `collection_files` | Hand-picked sets of files | Phase 3 |

Every table above exists in the schema ([ADR 0029](adr/0029-bun-and-sql-migrations.md)). `search`, `models`, `model_roles`, `saved_views` and the collections have no store methods yet and are empty until the feature that uses them is built. Not in the schema, because their shape is not decided: undo (phase 3), clusters (phase 4) and favourites.

### `thumbs.db`

One table, `thumbs`, with one row per file and size (normal, large): file ID, size, version, WebP bytes ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)). The first fill is written newest-first. The store is `internal/thumbs/sqlitethumbs` ([ADR 0031](adr/0031-stores-for-thumbnails-and-vectors.md)); the file is not copied before a migration, because it can be made again. A second table, `previews`, caches the viewer's previews. Rows of files `library.db` no longer has are deleted when the rows are dropped, and by a scheduled sweep; the file's `auto_vacuum` is INCREMENTAL, so the sweep gives the room back to the disk in short steps (ADR 0031, amended 2026-11-25).

### `vectors.db`

One table, `vectors`: model ID, file ID, view (kind, index, time), and the embedding at half precision, two bytes per number ([ADR 0027](adr/0027-embeddings-in-their-own-file.md), [0031](adr/0031-stores-for-thumbnails-and-vectors.md)). The store is `internal/vectors/sqlitevec`. Loaded into memory at start. It can be made again, so it is not backed up; a file with an embedding marker in `evidence` and no vector here is queued again at start.

### Sizing at 150k images

| Data | Estimate |
|---|---|
| Thumbnails | 1.5 to 2 GB at the normal size; up to about four times that if every image also gets the larger size |
| Vectors, half precision (`vectors.db`) | 220 MB of numbers for a 768-number model; 303 MB measured as a file with 4 KB pages ([ADR 0031](adr/0031-stores-for-thumbnails-and-vectors.md)) |
| Evidence | 100 to 150 MB |
| Captions and full-text index | 100 to 150 MB |
| Everything else | under 100 MB |

## How the main flows work

### Scan and browse

1. The indexer lists the folder (directory entries only, no file opens) and upserts rows in large transactions. For 150k files this should take seconds.
2. Anything that needs a file opened is a job that runs afterwards: the thumbnail job, and a job that reads the recorded download origin.
3. A watcher adds new files as they appear, with priority above the backlog.
4. The UI asks for the ordered ID list for the current filter, then for rows as they scroll into view, and tells the scheduler which files are on screen.
5. Each row carries its thumbnail version, which the grid puts in the thumbnail URL. The thumbnail route reads `thumbs.db` by file ID and version. On a miss it makes the thumbnail at once, in the on-screen lane, and answers with it; the tile waits on the ground of the loading tile.
6. When a thumbnail is stored, the app sends the UI `thumbs.ready`, and a tile whose request had failed loads that image again ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), amended 2026-11-25).

### Thumbnails and probing

1. The scheduler takes a few jobs: files on screen first (most recently requested first), then by priority, then newest file. Files that scroll away fall back to their normal priority.
2. The worker reads the file once and returns the thumbnail, dimensions, MD5, a small grey image and embedded metadata in one reply. The app computes the perceptual hash from the grey image.
3. The app writes the thumbnail to `thumbs.db`, the probe results to `files`, and the metadata to `evidence`.
4. On a worker crash or a request that passes its deadline: a job that was alone in flight gets an attempt counted and fails for good after three. Jobs that shared the flight are re-run one at a time with no attempt counted, so one bad file cannot fail its neighbours. The app then restarts the worker and reloads the runtime and models.
5. A temporary failure (GPU memory, model not loaded) puts the job back with a retry time. A corrupt file fails permanently.

### Describe and merge

See the [pipeline diagram](diagrams/pipeline.svg).

1. An extractor turns the file into views and embedded metadata. For an image, the view is the image.
2. Cheap producers run on every file: embedded metadata, sidecar files, filename patterns, recorded origin, embedder, tagger.
3. Expensive or optional producers run on demand or in the background: source enrichment, captioner.
4. Each writes raw evidence. For files with several views, per-view results are also aggregated into one whole-file result.
5. The classifier scores categories and known characters from the stored embedding and writes that as evidence too.
6. The merge normalises, combines by the trust order in [0012](adr/0012-evidence-and-merge-pipeline.md), and replaces the file's suggestions and review items.
7. The owner confirms or rejects in the review screen. Confirmed tags become examples that sharpen the classifier.
8. Before any remote producer runs, the policy check decides whether it may see that file.

### Capture

1. The owner pastes a post or artist URL.
2. The app runs gallery-dl into a chosen folder and reads the metadata it writes. gallery-dl is an option: it has to be downloaded and switched on in settings first ([0032](adr/0032-no-reverse-lookup.md)).
3. Files are indexed with their source already attached, and the describe flow runs with top priority.

### Models

1. Settings shows the catalogue per role, with size, VRAM need and licence.
2. Download fetches, verifies and unpacks. The first model download also fetches the GPU pack, and the app checks that its ONNX Runtime version matches the worker's.
3. The app tells the worker where the GPU pack is (`load_runtime`) and which models to load.
4. Selecting a different embedding model makes it pending: the re-embed runs in the background and searches keep using the active model until it finishes.

## Screens

| Screen or part | Contents | Phase |
|---|---|---|
| Grid | Virtual thumbnail grid; folder tiles, media and other files; folder view or expanded view; sort and filter bar; selection; cell size | 1a |
| Tabs | A strip of open folders and tools in place of the title bar; each folder tab keeps its own history. Queue, Settings and every later tool screen open as tabs ([0022](adr/0022-tabs-and-window-chrome.md)) | 1a |
| Navigation | Address bar with breadcrumbs, back, forward, up | 1a |
| Sidebar | Folder tree with drives and pinned library folders (1a); sites and batches (2); media kind, medium and subject, characters by series, artists (3 and 4) | 1a onwards |
| Viewer | Full-size image, keyboard navigation, flip and greyscale as view-only tools, info panel with file facts and note (1a); source (2); tags and their supporting producers (3); caption (5) | 1a onwards |
| Status pill and status line | The pill at the right of the tab strip: background work and why it is paused, one pause and resume button, worker state ("run now" and timed pauses come in phase 4). The line under the panels: item and selection counts | 1a |
| Banners, toasts and dialogs | Disk full, database problem, not a library folder, confirm delete (1a); rename and its errors (1b) | 1a onwards |
| Context menus | For a file, a folder, the tree and the empty grid | 1a |
| Keyboard help | The [key map](wails.md#key-map) as an overlay, opened with `?` | 1a |
| Queue | Jobs by kind, pause and resume, failures and their reasons | 1a |
| Settings | Library folders, data folder, hidden files, thumbnail options, appearance, background work, keyboard, about and diagnostics (1a; built as the sections Folders, Files, Data and thumbnails, Background work, Appearance, Keyboard, and About and diagnostics; Background work holds the two switches of phase 1a, its modes, program list and GPU switch are phase 4; Keyboard lists the fixed key map); privacy rules with the list of what was sent (5) | 1a onwards |
| First run | No wizard. The app opens in the pictures folder with a hint to mark a folder as library | 1a |
| Duplicates | Exact and near duplicates, keep or remove | 2 |
| Tag editor | Add and remove tags by hand: on one file in the viewer's panel, on a selection in the editor ([0034](adr/0034-tags-added-by-hand.md)) | 1c |
| Review | Suggestions grouped by tag or cluster, confirm and reject in bulk, conflicts, "unsure" | 3 |
| Tag manager | Rename, merge and retype tags; edit aliases | 3 |
| Saved views and collections | A stored filter; a hand-picked set | 3 |
| Models | Catalogue per role, download progress, the GPU pack (4); the caption server's address and model, since captioning is a model role (5) | 4 |
| Clusters | Visually similar groups in the untagged backlog; name once to tag all | 4 |
| Capture | Paste URL, progress, results | 5 |

### States every 1a screen must draw

The UI designs must show these, not only the full, happy screen.

| State | Where it shows | What the owner sees |
|---|---|---|
| Empty folder | Grid | A line saying the folder is empty, and that files added to it appear by themselves (board 8). Built |
| Folder being listed for the first time | Grid | Placeholder tiles, then a count of the files found so far with Stop under them (board 8); the files appear when the listing ends. Stop keeps the folder on screen and what was written. Built |
| Thumbnail not made yet | Grid cell | A placeholder with the file's shape: the square cell on the ground of the loading tile ("Being made", board 8) until the route answers with the picture; a request that failed shows the file's type until `thumbs.ready` names the file. Built |
| Thumbnail failed for good | Grid cell | A file-type tile with a mark and why in a few words (board 8); the reason in the queue screen. Built |
| Folder that cannot be read | Grid and tree | A lock mark and one line; no error dialog. The grid says "Windows does not allow reading this folder" with its path and Try again; the tree's row carries the lock (board 8). Built |
| Library folder unreachable (drive unplugged) | Tree and grid | Greyed out; its files stay in the database; no scan runs. The tree's row says "Not connected" (or "Not found" when the drive is there); the folder opens from what is stored, its tiles dimmed, under a banner with Look again (board 8). Built |
| Missing files | Hidden by default | A filter shows them; the owner can remove them from the database ([0024](adr/0024-deleted-and-missing-files.md)). The sidebar's "Missing files" opens the list of board 18, with Look again and Remove from the library. Built |
| Folder is not in the library | Grid | A banner with "Add to library" (board 2), on a folder outside every library folder that may be one: not inside an excluded folder, not on a network or removable drive, clear of the data folder. It has no close button. Built |
| Worker starting, restarting, or stopped after repeated crashes | Status bar | The state, and a restart button in the last case; stored thumbnails still show. The status line names the state; a worker that gave up shows "Worker not running" in the pill and the banner of board 28 with Restart. Built |
| Background work paused | Status bar | The reason (game, battery, by hand) and a resume button. Set hours and "Run now" are phase 4. The pill says "Paused by you" with Resume, or why the governor holds the work, with no button, since that pause ends by itself (boards 10 and 21). Built |
| Disk full or database write failed | Banner | The queue is paused; retry button. The banner of board 28 with Try again, and the pill saying the same. Built |
| Database newer than the app | Start-up dialog | The app does not open or change it, names the file and its own version, and offers another data folder or Quit. Built |
| Data folder unreachable at start | Start-up dialog | Try again, choose another folder, or quit. A chosen folder with no library asks before it starts an empty one (board UiStartup). Built |
| Database older than the app | Start-up dialog with progress | A copy is saved, then the migration runs, one step per file; on failure the copy is put back, the failed file kept beside it, and the reason shown with the log folder. Built |
| No results for a filter | Grid | A line with a "clear filter" button: "Nothing matches these filters" with Clear filters (board 8). Built |

## UI design

Settled on 2026-11-23. The direction is "Atelier" in the Paper palette: a grey ground carrying white panels, no colour in the chrome, so the images are the only colour. Graphite is the dark theme with the same token names.

- Design canvas, all screens: https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M
- Design system "Atelier Paper", tokens and 25 components: https://claude.ai/artifact/V9ZakVYfjXG8XquyVydfuW

The components are React 18 code in the design system. The app uses Preact, so they are ported, not imported; the tokens and the stylesheet carry over unchanged ([0023](adr/0023-ui-foundation-and-design-system.md)).

| Drawn | Not drawn yet |
|---|---|
| Browser on a library folder and on any folder, viewer, queue, settings, the 1a states, components, keyboard help, first-run hint, start-up dialogs, about and diagnostics, missing-files filter, folder exclusions in settings, the viewer's file panel, and a sheet of 1a details: window buttons, filter by kind, the three other context menus, the delete toast, "Worker starting", the migration-failed dialog (1a). Also drawn ahead of their phase: list and details views and file operations (1b), tag editor on a selection, saved views, undo and backup (2 and 3), find similar and the sent list (4 and 5) | Nothing for 1a. Minimise and maximise icons are missing from the design system, so the window buttons use plain characters |
| Rename (1b) | Nothing for 1b: list and details views (board 22) and copy and move progress, the name-clash dialog and new folder (board 23) are drawn |
| Duplicates (2) | Sites and batches in the sidebar, labelling a batch (2) |
| Review, tags (3). Tags by hand and sorting by several keys (board 26); saved views and collections (board 24); tags with a description (board 27) | Search results (3) |
| Models, clusters (4); "Find similar" (board 25) | Categories in the sidebar (4) |
| Capture (5); privacy with the list of what was sent (board 25) | Caption in the viewer (5) |

Every screen is built from the design system's components; only layout is drawn by hand. Text the app writes is in sentence case; names the owner gave (folders, files, tags) are shown as they are. That text is never typed into a component: it comes from the message catalogue, and dates, numbers and sizes are formatted for the active language ([0030](adr/0030-interface-languages.md)).

Not built in phase 1a although the 1a boards show it, so nobody builds it early:

| Board | Shown, but later |
|---|---|
| 1 Browser | Rows of mixed-width thumbnails grouped by day, and the month scale at the right (1a has square cells; date groups have no phase yet). Search by tag or description, the search tab, "To review", "Not tagged yet", tags in the view and in the info panel, suggested tags (3). "From pixiv" and the source link (2). "Find similar" (4) |
| 2 Any folder | New folder, Move to, Copy to, Rename (1b). The Review tab (3) |
| 3 Viewer | Tags, suggestions and caption in the side panel (3 and 5). In 1a the panel holds file facts and the note |
| 6 Queue, 7 Settings | Set hours, the list of programs to pause for, GPU use, models in memory: these are the phase 4 governor. 1a has only the automatic pause and one pause and resume button (answered 2026-11-23) |
| 13 Keyboard help | The whole key map, built with the overlay. The info panel's key is left out until there is a panel to show or hide |
| 17, 18 and others | A status pill that says "Tagging": tagging starts in phase 3. In 1a it reports thumbnails |
| 18 Missing files | Built as drawn, as a details list of its own over the open folder. The sidebar has only the "Missing files" row; the other rows above it come with their features. The list's order is fixed (last seen first), so the sort control does not apply to it |

Where a design showed something no phase built, it was decided on 2026-11-23; see [Answered on 2026-11-23](#answered-on-2026-11-23).

## Phases

Each phase ends in something usable on its own. A one-page version, with what each phase needs before it can start, is in [phases.md](phases.md).

### Phase 0: prove the risky parts

Throwaway tests before any app code. One exception, at the owner's decision on 2026-11-23: the base shell exists already and is kept (a Wails window, one service, one event, the worker started and greeted; `main.go`, `internal/app`, `internal/worker`, `frontend/`). The phase 0 checks that concern Wails are run on it. Since then a first browsing slice was added on top, also kept: the Windows platform behind `contracts.Platform`, a scanner for one folder, the navigation and library services, the `/file/` route and a plain virtualised grid, all over the in-memory library. This list and the one in [build.md](build.md#checks-for-phase-0) together are the whole of phase 0; build.md has the toolchain and linking checks in more detail.

- [x] Install 64-bit Go. The Go found on the dev machine is the 32-bit build. A 64-bit Go is in `C:\Program Files\Go\bin`; the build tasks set `GOARCH=amd64`.
- [x] Zig links the worker against prebuilt libvips through the C shim and thumbnails real files, including non-ASCII names and corrupt files (2026-11-24, libvips 8.18.7, the one-DLL `web` build). Failure means falling back to a Go worker with cgo ([0005](adr/0005-worker-process.md)).
- [ ] Find a dependable source for ONNX Runtime. Its GitHub repository was unreachable on 2026-11-22; the NuGet package is the planned source.
- [ ] The worker opens ONNX Runtime at run time with CUDA and matches a reference output.
- [ ] A Wails v3 service route serves a blob into an `<img>` fast enough for a grid, and a 30 MB original into the viewer.
- [x] A Wails v3 window without the system title bar, with the tab strip drawn in its place: dragging the window, double-click to maximise, the snap layouts on the maximise button, and resizing from the edges all still work. The design depends on it; the fallback is the tab strip under a normal title bar.
- [x] Dropping files from Explorer onto the Wails window gives their paths and the element under the pointer. Dragging out is not supported, so it is not checked. Built in 1b on it: the window's `EnableFileDrop` and the `data-drop-*` attributes ([Not covered by any phase](#not-covered-by-any-phase)).
- [ ] Read `Zone.Identifier` on a sample of real files, to see how much source data exists. Skipped by the owner on 2026-11-25: judged in real use once the app is done.
- [ ] From Go without cgo: detect a full-screen and a borderless-window game, and read GPU use per process from NVIDIA's library ([0021](adr/0021-activity-aware-background-work.md)). Built for 1a without a check against a real game: `SHQueryUserNotificationState` (busy, Direct3D full screen, presentation), leaving out the app's own window in front. Still to check: that it reports a borderless-window game, and the GPU part.
- [ ] Time a call that returns 150,000 IDs from Go to the UI ([0019](adr/0019-ui-to-app-communication.md)).
- [ ] Collect the test corpus: every format in the collection, corrupt files, odd names, huge images. Skipped by the owner on 2026-11-25: judged in real use once the app is done.
- [ ] Measure the stored size of the normal and the large thumbnail on a sample of the collection ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)). Skipped by the owner on 2026-11-25: judged in real use once the app is done.
- [x] Tell a fixed drive from a removable or network one, from Go ([0025](adr/0025-library-folder-rules-and-exclusions.md)). Built for 1a: `Platform.DriveKind`, which refuses a library folder on a network or removable drive.
- [ ] Write the performance targets down as numbers. Proposed, to be corrected by the measurements above:

  | Measure | Target |
  |---|---|
  | Window visible after launch | 1 second |
  | Newest images of the 150k library on screen, thumbnails stored | 2 seconds |
  | Listing 150,000 directory entries | 10 seconds on an SSD |
  | Scrolling the grid | No frame over 33 ms; 60 frames a second typical |
  | Thumbnail for an on-screen file that has none | 300 ms |
  | Thumbnail backlog | 100 files a second on 8 cores for ordinary JPEGs |
  | Opening a stored folder | 100 ms to first rows |
  | Memory, browsing with no models loaded | Under 500 MB for the app and worker together |

  Measured on the synthetic library on 2026-11-25 by `cmd/measure` ([measured-targets.md](measured-targets.md)), after the fixes of that day: listing 3.3 s, a missing thumbnail p95 57 ms, the newest first screen p95 184 ms, the backlog 141 files a second, opening a folder of 12,576 files p95 23 ms, and 199 MB are met. The first run of the same day had the backlog at 54 files a second and that folder at p95 408 ms. The window and scrolling need the window and are not measured yet; the real folder is measured only by the owner ([0039](adr/0039-measuring-performance-on-request.md)).

- [x] Fix the perceptual hash definition ([worker.md](worker.md#5-perceptual-hash-in-the-go-app)). Stored hashes are compared with new ones, so it cannot change after 1a. Fixed on 2026-11-24 as proposed, with a margin of 10⁻⁶ above the median so that a plain image hashes to 0; `internal/phash`, checked against a separate implementation of the definition.
- [x] Choose the file-watching mechanism and test it on a folder of 150,000 files, including the overflow case. The system's own notices behind `Platform.Watch`, `ReadDirectoryChangesW` on Windows ([0037](adr/0037-watching-library-folders.md)). On 150,000 generated files: the walk 2.5 s, a burst of about 10,700 changes stored and matching the disk within 4 s; the overflow is reported and answered by a walk.
- [ ] Measure the webview's largest usable scroll height, which decides how the virtual grid handles 150,000 items.
- [x] Generate the synthetic 150,000-row library, so every later measurement has something to run on. Built on 2026-11-25: `cmd/synthlib` writes 150,000 small JPEG and PNG images in 489 folders from a seed, one in a thousand broken on purpose ([measured-targets.md](measured-targets.md)).
- [ ] A lock file of every pinned download with its checksum, and the script that fetches them. Built: `deps.lock.json` and `cmd/fetchdeps`, holding libvips; Zig is pinned there by version, which the build checks, but not fetched. Not in it yet: ONNX Runtime, the GPU pack.

Done when every check has a written result, each target above is confirmed or replaced by a measured number, and no risk in the table below is still marked unknown for phase 1a.

### Phase 1: browser

Fixes the Explorer problem. No models. Split in two on 2026-11-23, at the owner's decision, so that the first usable app arrives sooner. 1a is the app you can already use every day on the image folders; 1b makes it a full explorer.

#### Phase 1a: browse and view

- [x] Repository scaffold, pinned toolchains, the one-command build. Go in `go.mod`, Node in `.nvmrc`, Zig in `deps.lock.json`, which the worker build checks (`fetchdeps -check-zig`) before it runs; `wails3 build` builds everything.
- [x] `library.db` schema and migrations, generic over file kinds from the start. A schema version, a copy of the database before each migration, and a refusal to open a database newer than the app. ([ADR 0029](adr/0029-bun-and-sql-migrations.md); the `search`, `models` and `settings` tables are in the schema since the second migration; their store methods come with the features that use them.)
- [x] The message catalogue (`frontend/src/i18n`): a typed `t()`, plural forms, one module for dates, numbers and sizes; the text already in the views moved into it; worker states and file kinds looked up by their codes ([0030](adr/0030-interface-languages.md)). English only.
- [x] Errors shown from their codes: an `APIError` carries a code, a reason and the values of its sentence; the UI writes the sentence from the catalogue and falls back to the error's English message for a reason it does not know ([0030](adr/0030-interface-languages.md)). Worker and job failure messages are not shown yet and get reasons when they are.
- [x] The evidence table, so the metadata read during the first thumbnail pass is kept and phase 2 does not re-read 150,000 files.
- [x] Scanner and watcher for library folders: a full directory-entry rescan at every start and after a watcher overflow; a settle delay before a new file is queued; no scan of a root that is unreachable. Built: the walk of a library folder with everything below it, in the background, one folder at a time, at every start and when a folder is added; a root that cannot be read is not walked and keeps its rows; the `library.scan` event. Also built: the watcher ([0037](adr/0037-watching-library-folders.md)), with the settle delay of two seconds, a walk after an overflow, and the open folder read again when it changed. The open folder is watched too while it is open, its own entries only, when it is not in the library. A new file that the watcher lists is queued for its thumbnail first (priority "new"), ahead of the backlog.
- [x] One "content changed" routine for an overwritten file: clear its probe results, re-queue its jobs, drop stale evidence. Built in the library's listing write ([0012](adr/0012-evidence-and-merge-pipeline.md), amended 2026-11-24): a changed size or modified time clears the probe and drops the evidence read from the bytes, in one transaction; the backlog finds the file unprobed and reads it again.
- [x] Deleted and missing marks on a file's row ([0024](adr/0024-deleted-and-missing-files.md)): a file deleted in the app keeps its row, hidden; a missing file is hidden, shown by a filter, and removed only by hand. Built: both marks, and a deleted file is shown again when a listing finds it back at its path; the list of missing files (board 18) from the sidebar, with when each was last seen (`files.seen_at`), "Look again" and "Remove from the library", which keeps a file that is on disk again.
- [x] The governor, first version ([0021](adr/0021-activity-aware-background-work.md)): pause the thumbnail backlog during a full-screen game and on battery; worker at below-normal priority; the reason shown in the status bar. Built: `app.Governor` looks every 2 seconds; a battery hold ends when the power is back, a full-screen one 2 minutes after the program left. The pill says why (board 21), with no button; the owner's pause comes first. The settings' section "Background work" (board 7) has a switch for each of the two holds, both on until the owner turns one off (`backgroundPauses`); a switch turned off ends its hold at the governor's next look.
- [x] Worker: `hello` and `thumbnail` with probing. The libvips shim. Golden transcript tests on both sides ([protocol](design/protocol.md)). Built: both methods and the shim; a probe gives the MD5, the grey image, the format and the embedded metadata (EXIF fields, the XMP packet, the IPTC block, PNG text chunks), which the app keeps as evidence. The golden-transcript runner (`internal/worker/golden_test.go`) replays every replay transcript against the built worker in `wails3 task test`; every transcript is checked against the schema by `internal/worker/schema_test.go`, in the same task.
- [x] Worker supervision: a deadline per method, an in-flight cap, restart, crash isolation, and a stop after repeated quick restarts. Built: all five (`worker.Supervisor`, numbers in the [protocol](design/protocol.md)); the queue's `RequeueAfterCrash` isolates the file. Deferred to phase 4: replaying `load_runtime` and `load_model` after a restart, since nothing is loaded before then.
- [x] A failed database write or a full disk pauses the queue and shows a banner (board 28). The backlog stops on a write to `library.db` or `thumbs.db` that SQLite reports as full, read-only, damaged or failing to open (`sqlitedb.FaultOf`); busy and locked pass and do not stop it. The banner sits at the foot of the open folder, with the pill in the strip saying the same; Try again lets the work go on, and a second failure stops it again. A worker that gave up shows the same way, with Restart.
- [x] Job queue with priorities and the on-screen set. Built: the thumbnail backlog ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), amended 2026-11-24): a job for each image of a library folder the worker has not read, queued after every walk and, first, after every change the watcher lists; 16 taken at a time, five with the worker (two until 2026-11-25); failures by the worker's code, retries, and a worker that goes away treated as a crash. The on-screen set is the thumbnail route's, not the queue's. Deferred: the other kinds of job, which come with their phases.
- [x] `thumbs.db`: the store and its schema ([ADR 0031](adr/0031-stores-for-thumbnails-and-vectors.md)). The thumbnail route and the backlog write to it; the previews and the clean-up are below.
- [x] The thumbnail route, miss handling and the "thumbnail ready" event. Built: `/thumb/<id>` makes a missing thumbnail on the request, stores it in `thumbs.db` and answers with it, so the folder on screen comes first; a file the worker cannot draw is refused once and the tile shows its type. The first normal thumbnail of a file that was never read carries its probe, so the screen and the backlog read a file once. No placeholder answer, decided 2026-11-25 ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), amended): the request is the wait, and the tile shows the ground of the loading tile until its picture is drawn. The event, `thumbs.ready`, names each stored thumbnail, gathered by `IDHub` and sent at most ten times a second; a tile whose request had failed loads its picture again, a file failed for good reads its row again, and no other tile is touched.
- [x] Explorer navigation ([0020](adr/0020-explorer-navigation.md)): open any folder, folder tree, address bar, back, forward and up. Built as board 2 on 2026-11-24, with a history that restores the scroll position. A library folder listed before opens from its stored rows and only reads: the visit is written in the background, and a folder whose last listing is over a minute old is listed again there ([0020](adr/0020-explorer-navigation.md)). A folder that cannot be reached is looked up with `DirByPath`, so its missing mark stays and no row is made for it.
- [x] Folder view with folder tiles. The expanded view of a library folder, which the scanner has already stored. Built: a tile says how many files are directly in its folder (one grouped read, `FileCounts`), and nothing for a folder never listed; "This folder" and "With subfolders" in the toolbar (boards 1 and 2), kept per tab, offered on library folders, leaving out the excluded folders below. Outside the library it came with the walk (1b).
- [x] Visited and library folders: one listing path and a library flag. Visited folders were simply kept; pruning came with 1b.
- [x] Files with no preview show one generic tile; open with the default program. Built: the tile shows the file's type (its extension, `views/kind.ts`) in the grid, the list and the viewer; a double-click or Enter on a file that is not an image opens it with the program Windows has for it (`LibraryAPI.OpenExternal`), as does the viewer's panel. System icons in their place are 1b.
- [x] Virtual grid, newest first; ID-list query; sort by created, modified, name, size. Built: `VirtualGrid` draws only the rows on screen; the folder is listed as IDs and the rows are read for what is on screen (`Rows`); the default order is created, newest first; every key of the sort, Kind and File type too, is in the order panel ([0035](adr/0035-sorting-by-several-keys.md)).
- [x] Sort by several keys ([0035](adr/0035-sorting-by-several-keys.md)): up to three, each with its direction; Kind and File type as new keys; one default order for all folders, set in Settings, and a folder remembers another order picked in it; the panel behind "More" and Shift with a click on a column of the details view. Drawn on board 26; built, the cost measured on 150,000 files.
- [x] Services, the event hub and the UI's API module ([0019](adr/0019-ui-to-app-communication.md), amended 2026-11-25). Built: the services of [wails.md](wails.md), `frontend/src/api.ts` as the one module that calls Go, and the events. `thumbs.ready` and `tags.changed` are gathered by `IDHub` (at most ten a second, `reset` past 2,000 IDs); `tags.changed` is sent whenever a tag is put on or taken off files, and the rows, the vocabulary, the sidebar's tags, the tag editor and the viewer's panel read their tags again. A gap in the revisions of `files.changed`, `dirs.changed`, `thumbs.ready` or `tags.changed` reads what is shown again (`api.onMissedEvent`).
- [x] Viewer with keyboard navigation; reveal in Explorer; previews for formats the webview cannot show; the note. Flip and greyscale as view-only tools: they change what is shown, never the file. Its Delete button and Delete key are there while deleting is switched on.
- [x] Selection: click, Ctrl and Shift, Ctrl+A, and a keyboard cursor through the grid, the list and the details view.
- [x] Delete to the recycle bin, for files, off until the owner switches it on, and never for good ([0033](adr/0033-deleting-is-an-option-with-guards.md)).
- [x] Settings: library folders, data folder, hidden files. Built: the settings store, and the screen, a tab of its own with seven sections: "Folders", with the library folders (add through the folder dialog, the file count, how far the walk is, remove) and the switch "Show hidden and system files"; "Files", holding the switch that allows deleting; "Data and thumbnails"; "Background work", with the governor's two switches; "Appearance"; "Keyboard", the key map with the search of the help overlay (the keys are fixed, so there is nothing to change); and "About and diagnostics". Hidden and system files and folders are stored with a mark (`files.hidden`, `dirs.hidden`) and left out of what is shown unless the switch is on, so turning it off marks nothing missing ([0025](adr/0025-library-folder-rules-and-exclusions.md)). The data folder is shown in the section "Data and thumbnails", with Open and Move.
- [x] Queue screen with failures and their reasons (board 29). A tab of its own, opened by a click on the pill's words (`StatusPill.onOpen` in the design system). The heading says what the work does and why it waits, with the pill's one way out; the worker box shows its state, its restarts since the app started (the owner's Restart included), why it last stopped (a code from the supervisor: hung, exited, could not start, another protocol, not found) and whether it runs below normal priority. The failures list the latest 200 failed thumbnails with their folder and reason; a job keeps a code for its reason (the worker's error code, `timeout` for a file the worker was killed over, `worker_crashed`, or `failed`), never a sentence. Retry all puts them back (`JobQueue.RetryFailed`); Open the log folder shows `logs/reflib.log`; a double-click opens the file's folder in a new tab with the file selected.
- [x] Log file, worker stderr capture, single instance, remembered window, clean shutdown ([start-up and shutdown order](wails.md#start-up-order)).
- [x] The Windows code behind the `Platform` interface: recycle bin, activity signals, process priority, long paths; nothing else in the app calls Windows directly. Built: the recycle bin, full screen, idle time and battery, process priority, the worker started without a console window (`Platform.HideConsole`), the working set of a process (`Platform.ProcessMemory`, read by `cmd/measure`), and long paths: every operation works on a path past 260 characters (the `\\?\` prefix for the Win32 calls, an item list of the shell for Reveal), except two the shell itself refuses, which answer with a reason instead: the recycle bin (`too_long_for_bin`, checked before the shell is asked, as it would offer to delete for good) and opening with the default program (`open_too_long`) ([0011](adr/0011-windows-first-portable.md), amended 2026-11-25).
- [x] Data folder: the bootstrap file that records where it is, and moving it from settings. `data-folder.json` in the default folder, the start-up window when a chosen folder cannot be reached (try again, choose another, a new library only after asking), the data folder with its size in the settings, and Move: the databases are copied and checked at the next start, and the old folder is kept and named until the owner hides the note ([0017](adr/0017-storage-layout-and-query-strategy.md), amended twice on 2026-11-25).
- [x] Thumbnail size and quality settings, and the background refill after a change. Two stored sizes; the larger one is made on demand ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), amended 2026-11-25). Built: Settings › Data and thumbnails offers 256, 384 and 512 px and three qualities (70, 80, 90), checked in Go; both are in the version of every thumbnail, so a change makes new ones. The refill queues every image of the library folders at the lowest priority, makes the normal size and the large size of a file that had one, replaces the old rows, and shows its progress under the settings until the queue is empty, across a restart. The grid asks for the large size once a tile's picture in device pixels passes the size setting.
- [x] The clean-up of `thumbs.db` ([0031](adr/0031-stores-for-thumbnails-and-vectors.md), amended 2026-11-25). `library.db` and `thumbs.db` are two files, so no foreign key takes a file's thumbnails with its row: whatever drops file rows deletes their thumbnails and preview at once (removing missing files now; dropping pruned visited folders through `PruneVisited`'s list when that is called), and a sweep is the safety net. It pages through the file IDs of `thumbs.db` 5,000 at a time (`ThumbStore.FileIDs`), asks `library.db` which still have a row (`FileStore.ExistingFiles`), deletes the rest, and gives the room back to the disk when more than 64 MB or a fifth of the file is free (`ThumbStore.Space`, `Compact`; the file's `auto_vacuum` is INCREMENTAL since the migration `20261125130001_incremental_vacuum`). A missing file has its row, so it keeps its thumbnails ([0024](adr/0024-deleted-and-missing-files.md)). It runs in the background, waits while background work is paused or held, and runs on the setting "Clean up thumbnails" (every day, week or month; every week by default, checked in Go): the app looks two minutes after the first screen and then every three hours, so a machine that was off catches up at its next start. Settings › Data and thumbnails has Clean up now and the last run with what it freed (board 7); `thumbs.cleanup` says when a run starts and ends.
- [x] Library folders only on fixed local drives; marking a folder on a network or removable drive is refused with the reason ([0025](adr/0025-library-folder-rules-and-exclusions.md)). The data folder, a folder above it and a folder inside a library folder are refused too.
- [x] Exclusions inside a library folder: excluded folders and name patterns in settings, and a `.ignore` file in a folder. The scanner and the watcher skip what is excluded. Built: the mark `dirs.excluded`, the settings section of board 19, the watch following a `.ignore` file; a file whose name matches is listed but not processed ([0025](adr/0025-library-folder-rules-and-exclusions.md)).
- [x] Status bar; banners, toasts and dialogs; context menus; the keyboard map and its help overlay. Built: the status line, the context menus for a file, a folder, the empty area and a folder of the tree (open in a new tab, show in Explorer, copy path, exclude from the library, remove from library folders, look for changes now), the toast, the confirm dialog, and the whole key map of board 13 with its help overlay: `?` opens it anywhere, its field finds a shortcut. Ctrl+L goes to the address, Ctrl+, opens the settings, Ctrl+ and Ctrl- step the tiles through four sizes (not kept yet: the size in the settings comes with the grid size slider), and the viewer has F and 1 for fit and actual size, H and G for flip and grey, Ctrl and the wheel for the zoom.
- [x] Filter bar: by name and by kind, next to the sort. The search field of the design is this name filter until phase 3. The text is looked for in the name, the note and the tags of a file and in the names of the subfolders; it is dropped when another folder is opened. The kind (all, media, images, video, other) is the folder's own from 1b: stored with it and shown again when it is opened again; it does not hide subfolders. `Ctrl+K` goes to the field, `Esc` empties and leaves it.
- [x] Tab strip ([0022](adr/0022-tabs-and-window-chrome.md)): several folders open at once, each with its own history and view state; tool screens as tabs; open tabs restored at start; stores written per tab from the start.
- [x] UI foundation from the design system ([0023](adr/0023-ui-foundation-and-design-system.md)), before any screen: the tokens as CSS variables, the Paper and Graphite themes following the system setting with an override in settings, and the 25 components ported to Preact. All built: the theme is chosen under Settings › Appearance (Paper, Graphite, Same as Windows), stored, and set on the root element at start.
- [x] Geist and Geist Mono shipped inside the app, with their licence in the notices. The designs load them from the network; the app must not. (`frontend/src/ui/fonts/`, variable fonts from the npm package `geist` 1.9.2.)
- [x] The delete toast in 1a has no "Undo"; it names the recycle bin instead. Undo arrives in phase 3.
- [x] Notes on a file; copy paths to the clipboard; a diagnostics page with versions and the log location. Built: the diagnostics page, Settings › About and diagnostics (board UiAbout). `AppAPI.Diagnostics` returns data, never text: the app's version, build date, database format and start, the Windows build (`Platform.SystemVersion`) and the WebView2 version found at start; the worker's state, version and protocol, restarts, image decoders (from its hello) and last stop; the data folder, the size of each database file, the space free on its drive and the last copy made before a migration; the library's folders, files, missing files and jobs; and the last 20 problems of the run (a failed thumbnail, a folder scan that found its folder missing or failed, a worker that went away) as kind, code and path, kept in memory beside the log. The UI writes it out; Copy details puts the same text on the clipboard, and Open the log folder shows `logs/reflib.log`. Also built: the note in the viewer's panel (board UiViewerInfo), saved as it is typed (`LibraryAPI.SetNote`) and found by the name filter; Copy path for a selection of files and folders (Ctrl+Shift+C, the menus, the viewer's panel), one path a line.
- [x] Thumbnails for the folder on screen are made at once and are never held back by a pause; a pause applies only to the backlog. One pause and resume button; no set hours or program list until phase 4. Built: the pill "Thumbnails 380 of 412" with Pause, and "Paused by you" with Resume, at the right of the tab strip.
- [x] Preview cache for formats the webview cannot show, with its own priority lane. Built: the previews are kept in `thumbs.db` (table `previews`), up to 512 MB, the least recently used going first; one of the worker's eight places (`worker.MaxInFlight`) is the previews' own, the thumbnails take the other seven ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md) and [0031](adr/0031-stores-for-thumbnails-and-vectors.md), amended 2026-11-25).
- [x] Every state in [States every 1a screen must draw](#states-every-1a-screen-must-draw). Built: every row of the table, each with where it is drawn.
- [x] A WebView2 check at start, since the app runs without an installer. Before anything else the app looks for the runtime; without one, a message box of the system offers the download page ([0011](adr/0011-windows-first-portable.md), amended 2026-11-25).
- [x] Tests: Go unit tests on the core, golden transcripts on both sides of the protocol, UI tests against the mock API, and the measured targets as a repeatable script. The script: `wails3 task measure` (`cmd/measure`), headless through the real worker, with two kills of the worker mid-backlog; first run on 2026-11-25 on the synthetic 150,000, in [measured-targets.md](measured-targets.md). Not met in that first run: the backlog's 100 files a second (54, two jobs at a time) and 100 ms to open a folder of 12,576 files (408 ms); both met after the fixes of the same day (141 files a second, 23 ms). No job was lost.

Done when, on the real 150k folder and on the synthetic library, the phase 0 targets are met as measured by the script, every state in the table is reachable and drawn, killing the worker mid-backlog loses no job, and any other folder can be opened and browsed. The app is run from its build folder.

#### Phase 1b: full explorer

Nothing here changes the protocol, and the database schema only by one column (`dirs.shows`, the kind filter of a folder); it adds to what 1a built.

- [x] The expanded view of a folder that is not stored yet: the walker runs on demand, reports progress, and can be stopped. Built: "With subfolders" on any folder; outside the library it walks everything below in the background, leaving out library folders, the data folder and the exclusions, and the list grows as it goes; "Found N files in M folders so far" with Stop under the entries (board 8); what was found stays listed ([0020](adr/0020-explorer-navigation.md), amended 2026-11-25). 50,000 files in 201 folders: 2.3 seconds over SQLite.
- [x] Pruning of visited folders that have not been opened for a while. Built: 30 days without a visit, a visit being the opening of the folder (`VisitDir`), not a listing or walk that passes it; a pass a minute after the start and then daily, deleting 200 folders per short transaction and stopping with the app; never a library folder or anything below one, a folder open in a tab or being walked with what is below it, or a folder holding a file with tags, a note or a source. Rows only, with their thumbnails in `thumbs.db`; nothing on disk.
- [x] System icons for files that have no preview. Built: `Platform.FileIcon` asks the shell for the icon of a type (`SHGetFileInfo` with the attributes of a plain file, so no file is opened) and takes it from the system image list of the size asked for (16, 32, 48 or 256; a type without a large icon gets its 48 pixel one), as PNG; programs, shortcuts and icon files get their own icon by path. The route `/icon/<type>?s=<px>` keeps each answer in memory by type and size. The grid tile shows the icon centred above the type (GridTile `icon`), the list view the icon alone; a system without icons, or an icon that fails, leaves the type as before ([0020](adr/0020-explorer-navigation.md), amended 2026-11-25).
- [x] Rename and new folder, keeping the database in step (board 15). Rename is done in place in the grid, the list, the details and the tree, checks the name while it is typed and shows its errors under the field; it never replaces another file, asks before an ending changes, and a refusal of the disk shows a banner with Try again. F2, Ctrl+Shift+N, the menus and a toolbar button. The row keeps its tags and notes; a folder's rows below it follow.
- [x] Move and copy, keeping the database in step. Progress for long copies, and one dialog for a name clash, a file in use and a failed item, with "apply to all". What a copy or move replaces goes to the recycle bin ([0033](adr/0033-deleting-is-an-option-with-guards.md)). Built: copy and move of files and folders, one at a time, by `internal/transfer`; a moved file or folder keeps its rows; the progress dialog, which can be closed for the pill; the clash question with "do the same" and Replace only while deleting is on; the toast, and the banner listing what failed with Try these again; cut, copy and paste in the app; dragging onto a folder entry or a folder of the tree (moves; Ctrl copies); files dropped in from Explorer onto the open folder, a folder entry, a folder of the tree or a folder's tab, copied, or moved with Shift.
- [x] List and details views of the browser, next to the grid. Pulled forward into 1a at the owner's request (2026-11-23), with open with the default program, show in Explorer and copy path.
- [x] Cut, copy and paste, and drag between folders, inside the app.
- [x] Files dragged in from Explorer onto a folder, the grid or a tab are copied there, with the same progress and name-clash handling. Dragging out is not supported.
- [x] The media-only filter, remembered per folder. Built: "Media" (images and video) in the kind filter, and the kind picked in a folder stored with it (`dirs.shows`, `Library.SetDirShows`) and shown again when the folder is opened again; a folder never filtered shows every kind. Subfolders stay shown ([0020](adr/0020-explorer-navigation.md), amended 2026-11-25).
- [x] A portable build as a folder, with third-party notices and a licences page. The installer, code signing and updates wait until the app is shared ([0011](adr/0011-windows-first-portable.md)); nothing built before then may block them. Built: `wails3 task portable` makes `bin/portable/reflib/` (the app, the worker, `libvips-42.dll`, `LICENSE`, `THIRD-PARTY-NOTICES.md` and `licenses/` with one text per component) and `bin/portable/reflib-portable.zip`. The list is `internal/notices/licences.json`, written by `cmd/notices` on every build from the Go modules compiled in, the UI's npm production packages, the libraries inside libvips' DLL and `build/licenses/`; the app embeds it and shows it under "Licences" on the page "About and diagnostics", and a test fails when a Go module or an npm package is missing from it. The data folder stays where ADR 0017 puts it; the program folder holds no data ([0011](adr/0011-windows-first-portable.md), amended 2026-11-25).

Done when a folder of 50,000 files that is not in the library expands with progress and can be stopped, each file operation leaves the database matching the disk (checked by a rescan that finds nothing to change), and the app runs from a copied folder on a clean machine.

#### Phase 1c: tags by hand

Asked for by the owner on 2026-11-24, who agreed that it is built first, before phase 2 ([0034](adr/0034-tags-added-by-hand.md)). It needs nothing that phases 1b and 2 build, so it follows 1a directly. Drawn on boards 24 and 26.

- [x] The "Tags" part of the viewer's panel: the tags of the file, each with a cross to take it off, and the field "Add a tag" (key `T`).
- [x] The field's list: tags that hold what was typed, most used first, found by their aliases too; a last line that makes a new tag of the kind "General".
- [x] The tag editor on a selection, from the selection bar, the file menu and `T`: tags on all, tags on some, add one to all.
- [x] A tag added by hand is stored as confirmed; one taken off as rejected, or removed when only the owner ever supported it. Store methods for both stores and the shared tests.
- [x] Filter the open folder by tag; the tags in use in the sidebar, with counts.
- [x] Tags in the details view as a column.
- [x] A description on a tag ([0036](adr/0036-tags-with-a-description-matched-on-demand.md)): the `description` column (a migration), the store method in both stores with its shared test, and "Edit description" in a tag's menu (board 27). Nothing reads it until phase 4.

Not in it: the tag manager, the merge and suggestions, the review screen, search, undo. They stay in phase 3.

Done when 500 files can be tagged by hand in a selection, found again by that tag, and the tags are still there after the folder is renamed in the app's own library (a rename outside the app is phase 2).

### Phase 2: sources

Phases 2 to 5 are lists of parts, not yet work lists. Each needs a short design note before it starts; what that note must settle is listed under the phase.

- [ ] Recorded origin, as a background job after the scan.
- [ ] Batches by time gap and site; label a batch.
- [ ] Filename parsers for the sites that encode an ID or hash.
- [ ] The first evidence producers beyond embedded metadata: sidecar files (same name, `.txt`, `.json`, `.yaml`), filename, origin.
- [ ] Sidebar filters: site, batch.
- [ ] The metadata of a file in the viewer's panel: what the probe stored since 1a (EXIF fields, XMP, IPTC, PNG text such as a generator's prompt), read-only. Drawn on the canvas first and agreed with the owner (owner, 2026-11-25).
- [ ] Exact and near-duplicate list from MD5 and perceptual hash.
- [ ] Removing a duplicate moves its tags, note and sources onto the copy that is kept. "Keep all" and "not the same picture" are remembered, so the set is not offered again.
- [ ] File identity: a file moved or renamed outside the app keeps its tags, notes and source. First item of the phase, because notes exist from 1a. A file is the same file when it has the same size and the same hash (owner, 2026-11-25); its ADR settles what happens when more than one candidate matches.
- [ ] The purge of rows deleted more than 30 days ago, and re-attaching a missing file that reappears elsewhere ([0024](adr/0024-deleted-and-missing-files.md)).

To settle first: how a moved file is recognised (size and MD5, or the file system's own ID); the rule that splits batches; which sites' file names are parsed; which copy of a duplicate set is suggested (the design says the largest).

Done when a sample of 200 real files shows the right site for every file that has a recorded origin, and renaming a tagged folder in Explorer loses nothing.

### Phase 3: tags and search

- [ ] Typed tags, aliases, tag states.
- Manual tagging moved to phase 1c ([0034](adr/0034-tags-added-by-hand.md)).
- [ ] Merge step: normalise and merge by trust (no model resolver yet).
- [ ] Review screen.
- [ ] Full-text search.
- [ ] Tag manager: rename, merge, retype, aliases.
- [ ] Saved views, favourites and collections.
- [ ] Undo for tag and file operations.
- [ ] Sidecar JSON export.
- [ ] Update path: a new version migrates the databases. An integrity check at start, and a repair path that rebuilds from the backup once it exists (phase 7).

To settle first: the confidence formula of the merge; search syntax; what undo covers and for how long. The review proposed cutting this phase into 3a (tags, manual tagging, search) and 3b (the rest); decide when it starts.

Done when the files tagged by hand in 1c can be found by tag and by text, a tagging undone in one step, and the library restored on another machine from the export.

### Phase 4: fast models

- [ ] Model manager: catalogue, downloader, GPU pack, per-role selection.
- [ ] The governor, full version: GPU use by other programs, the program list, scheduled hours, run now and pause, unloading models after a long pause.
- [ ] Worker: the ONNX Runtime shim, `load_runtime`, `load_model`, `unload_model`, `embed_image`, `tag`, batching.
- [ ] Known-answer tests per model family.
- [x] `vectors.db`: the store and its schema, built ahead of the phase ([ADR 0031](adr/0031-stores-for-thumbnails-and-vectors.md)). Nothing writes to it yet.
- [ ] Vector index; "find similar".
- [ ] Categories: zero-shot medium and subject from phrase vectors precomputed in the model manifest, then example-based.
- [ ] Character suggestions from examples.
- [ ] Tags matched by their description ([0036](adr/0036-tags-with-a-description-matched-on-demand.md)), on embeddings: the producer `matcher`, "Find images for this tag" and "Suggest tags" on a file, a selection and a folder, as a job at the front of the queue (board 27). Needs `embed_text`. Category phrases move into the description field.
- [ ] Clusters screen.
- [ ] The colour palette of an image in the viewer, taken while the image is decoded for embedding. Search by colour is not planned.
- [ ] The tokenizer decision ([0007](adr/0007-ml-runtime-without-python.md)), then `embed_text`: text search by description, and categories with custom names.
- [ ] Describers for kinds other than images stay out until phase 6; the extractor interface exists but has one implementation.

To settle first: which embedding and tagger models, sized for the 12 GB card; the clustering method, and what "split", "skip" and the group-size control of the clusters design do; how the swap to a new embedding model is made safe; the governor's thresholds, measured on the owner's machine.

Done when the whole library is embedded and tagged in the background without a dropped frame in a game running at the same time, "find similar" answers in under 200 ms, and each model family passes its known-answer test.

### Phase 5: capture and captions

- [ ] Privacy policy and its UI, with a list of everything sent. First, because the items below send data out.
- [ ] The Downloader section of settings ([0032](adr/0032-no-reverse-lookup.md)): download, update and remove gallery-dl; "Use the downloader", off by default; "Also fetch the details of posts on its own", off by default. With the first switch off the app contacts no site.
- [ ] Paste-a-URL capture, when the downloader is on. An image already in the library is not stored twice: the existing copy gains the new source. Sign-ins stay in the downloader's own settings.
- [ ] "Fetch this post's details" for a file with a known post URL, when the downloader is on; the same as a background job only with the second switch.
- [ ] Hashtag and site-tag mapping through aliases.
- [ ] Caption client for the owner's Qwen API ([0008](adr/0008-two-tier-image-description.md)); new files automatically, backlog as a pausable job that runs when the tagger is idle. The server's address and model are set on the Models screen, which shows whether it answers.
- [ ] Leftover resolver with a constrained candidate list.
- [ ] The check by Qwen for "Suggest tags" ([0036](adr/0036-tags-with-a-description-matched-on-demand.md)): one request per image with the shortlisted tags and their descriptions; the count and the estimate before a large run; the fallback to embeddings alone when the server does not answer; the switch for running over the backlog, off at first.

To settle first: the privacy rules and their defaults; whether a caption server may be on another machine ([0032](adr/0032-no-reverse-lookup.md)); the exact shape of the owner's Qwen API.

Done when a pasted post URL arrives in the library with its source and site tags, a caption is written for a new file by the local server, and nothing leaves the machine for a file the policy excludes, shown by the sent list.

### Phase 6 and later, not planned in detail

- Video: frame extractor, aggregation, per-frame search.
- Documents and text: text extractor, text embedding model, summaries.
- Browser extension for one-click save with metadata.
- HDD tuning for the thumbnail store, after measuring.
- Approximate vector index and in-memory tag bitmaps, past a million files.
- Linux build.
- A second interface language: the first translation, the language setting shown, and the questions [0030](adr/0030-interface-languages.md) leaves open.

### Phase 7: command line and MCP server

Asked for by the owner on 2026-11-23, as the last phase ([ADR 0028](adr/0028-command-line-and-mcp-server.md), proposed). It needs phases 3 to 5, not phase 6.

- [ ] `rl.exe`, a console program built from the same core: `ls`, `find`, `info`, `tags`, `similar`, `tag add`, `tag rm`, `status`; `--json` on every command.
- [ ] Reads straight from `library.db`, read-only, whether the app runs or not. Writes through the running app over a local named pipe.
- [ ] `rl mcp`: an MCP server over stdin and stdout with `list_folder`, `search`, `get_file`, `list_tags`, `find_similar`, and tag changes only when allowed.
- [ ] MCP is off until switched on, honours the "never send" rules, and returns thumbnails only.
- [ ] A documented, versioned JSON shape shared by the UI, the command line and MCP.
- [ ] The app keeps running in the system tray when its window is closed, and `rl` starts it to write ([0040](adr/0040-the-app-keeps-running-in-the-tray.md)). Drawn first; it may come before this phase.
- [ ] The last step of the last phase: a scheduled backup copy of `library.db` and a restore command. The owner moved it here on 2026-11-25 (it was in phase 2, and before that in phase 3).

Earlier phases must keep this possible: queries and DTOs in the core, the search filter syntax parsed in Go, no dependency of the core on a window.

**Done when:** `rl ls -r --tags` on a library folder matches what the browser shows, and an MCP client can search and read files without seeing an excluded one.

## Gaps found in the review of 2026-11-22

Parts that no earlier document covered. Each now has a row in the [component inventory](components.md) and an item in a phase above; none has a design yet.

| Gap | Why it matters | Phase |
|---|---|---|
| UI to app contract | Every screen depends on it | Proposed in [0019](adr/0019-ui-to-app-communication.md) |
| File identity across moves and renames | Without it, tidying the folder in Explorer silently drops tags and sources | 2 |
| File operations inside the app | A browser that cannot delete or move is only half a replacement for Explorer | 1a (delete, as an option: [0033](adr/0033-deleting-is-an-option-with-guards.md)), 1b (the rest) |
| Formats the webview cannot display | The viewer would show a broken image for formats only the worker can decode. Formats neither can decode, PSD among them, show a file-type tile | 1a |
| Backup of what the owner typed | Thumbnails and model output can be rebuilt; confirmed tags and notes cannot | 7, its last step (moved by the owner on 2026-11-25) |
| Undo | Bulk tagging 500 files by mistake needs a way back | 3 |
| Logging and diagnostics | A failed job needs a reason the owner can read | 1a |
| App lifecycle | Two instances would both write the databases | 1a |
| Test corpus, synthetic library, performance targets | "Fast" needs numbers and a way to measure without the real folder | 0 |
| Saved views, favourites, collections | The usual way people organise references beyond tags | 3 |
| Tag management | Aliases and merges need a screen, not only a table | 3 |
| Update path | The second release must not lose the first one's data | 3 |

Considered and left out: animated thumbnails, several separate libraries, localisation. Decided against on 2026-11-23: library folders on network or removable drives, and dragging files out to other programs.

## Not covered by any phase

Found in the coverage check of 2026-11-23. None blocks phase 1a; each needs a decision before the app is given to anyone else.

| Topic | Position for now |
|---|---|
| Updates | None. A new build replaces the old one by hand; migrations are in phase 3 |
| Telemetry | None, ever. The only outbound connections are model and tool downloads the owner starts, and the remote producers of phase 5, each listed in settings |
| Code signing | Not done; matters only if the app is shared |
| Uninstall and data removal | For the portable build, deleting the program folder removes the program; the data folder is left and its location shown in settings. An installer does the same once there is one |
| Accessibility | Keyboard access to everything and readable contrast are requirements of the UI design; screen-reader support is not planned |
| High-density and several monitors | The grid must be tested at 100%, 150% and 200% scaling in 1a |
| Dropping files into the window | Built in 1b: files dropped from Explorer are copied into the folder under the pointer, or moved with Shift. The window's `EnableFileDrop` hands Go the paths and the attributes of the element they land on (`data-drop-dir`, `data-drop-path`, `data-drop-move`) |
| Localisation | English only for now. The code is kept ready for other languages from phase 1a; the first translation comes with phase 6 and later ([0030](adr/0030-interface-languages.md)) |

## Open questions

| Question | Why it matters |
|---|---|
| Are MCP answers recorded in the sent list? (Writes with the app closed and running all the time were answered on 2026-11-25: the app runs in the tray and `rl` writes through it, [0040](adr/0040-the-app-keeps-running-in-the-tray.md).) | Phase 7 ([0028](adr/0028-command-line-and-mcp-server.md)) |

Raised by the review of 2026-11-23:

| Question | Blocks |
|---|---|
| Do date groups in the browser ("Today", "Yesterday") get a phase? The owner wants them designed first (2026-11-25); the phase follows the design | Nothing |

### Answered on 2026-11-23

Answered on 2026-11-25: folders show the count of the files they hold directly, once listed, and no size (a folder's size means reading everything below it). The app runs in the tray ([0040](adr/0040-the-app-keeps-running-in-the-tray.md)).

The first three were read from the development machine. The rest were settled when the owner asked for the open design questions to be closed; each is a proposal the owner can overturn.

| Question | Answer |
|---|---|
| Which Nvidia card, how much VRAM? | GeForce RTX 3080 Ti, 12 GB. Enough for the tagger and the embedding model together; the caption model has to share it or run while they are unloaded |
| HDD or SSD? | The machine has five SSDs and two hard disks. The data folder defaults to an SSD; which drive holds the images is still open |
| Processor and memory | Core i7-12700K, 128 GB. The thumbnail target of 100 files a second on 8 cores is realistic here |
| Tabs in 1a or 1b? | 1a ([0022](adr/0022-tabs-and-window-chrome.md)) |
| "Flip" and "Grey" in the viewer | In 1a, as view-only tools |
| The colour palette in the viewer; search by colour | The palette in phase 4; search by colour not planned |
| Are tags and notes of a deleted file kept for 30 days? | Yes ([0024](adr/0024-deleted-and-missing-files.md)) |
| How are missing files removed? | By hand only ([0024](adr/0024-deleted-and-missing-files.md)) |
| Where is the image folder? | Any folder can be marked as a library folder, so the design does not depend on one path. The phase 0 measurements take a folder as an argument and are run on the real collection when it is pointed at |
| Which pause controls does 1a have? | The simple set: automatic pause for a game and on battery, and one pause and resume button. Set hours, the program list and GPU use stay in phase 4; the Queue and Settings boards show that later form |
| Is there a Qwen pipeline? | The owner exposes Qwen through an API; the app calls it as the caption server. Its exact shape is settled in phase 5, with an OpenAI-style endpoint as the assumption |
| How are images downloaded today? | Mostly "Save as" in the browser, so the only recorded origin is what Windows attaches to a downloaded file. A browser extension is acceptable where it helps (phase 6) |
| What are "tags from file"? | Both: metadata inside the image, and a file next to it with the same name (`.json`, `.txt`, `.yaml`). Both readers are in phase 2 |
| When are thumbnails made? | At once for a folder that is opened, library or not; the pause rules never hold back what is on screen. Only the backlog for the rest of the library waits |
| Will the app be shared? | Later, as a normal app; for now one user. Installer, signing and updates stay in a later phase, but nothing may block them: no hard-coded paths, third-party notices kept from 1a, settings and data outside the program folder |
| Drag files out to other apps? | No. Dragging files in from Explorer is wanted instead: a drop on a folder copies the files there (phase 1b, with the file operations) |
| Can network and removable drives be library folders? | No. Only fixed local drives. They can still be browsed like any other folder, with thumbnails and no tags |
| Can a subfolder be excluded from a library folder? | Yes, three ways: a list of excluded folders in settings, name patterns in settings, and a `.ignore` file inside the folder. An excluded folder is browsed as a plain folder |
| One thumbnail size or several? | Several. Two stored sizes to start with, a normal one and a larger one for high-density screens and large cells; the larger is made when first needed |
| Where is the caption server set up? | On the Models screen; Settings holds only the privacy rules |
| Does the app run Qwen itself? | No. The owner starts Qwen in a local server (llama.cpp, LM Studio, Ollama or similar); the app only calls it and shows whether it answers: not set up, not running, wrong model, connected. Captions run when the tagger is idle |
| Light, dark, or both themes? | Both: Paper and Graphite ([0023](adr/0023-ui-foundation-and-design-system.md)) |

## Risks

| Risk | Likelihood | Mitigation |
|---|---|---|
| Zig cannot link or call the prebuilt libvips cleanly | Medium | Phase 0 test; C shim keeps the surface small; fallback is a Go worker with cgo behind the same protocol |
| Zig release breaks the worker build | High over time; 0.17 already removed `@cImport` | Pin one release; the C shims keep library headers away from Zig; upgrade deliberately |
| ONNX Runtime has no dependable download source | Unknown; its GitHub repository was unreachable on 2026-11-22 | NuGet package as the source; re-check in phase 0; the shim isolates the dependency |
| NVIDIA's licences may not allow the app to fetch CUDA and cuDNN for a user | Unknown; irrelevant for personal use | Read both licences before sharing the app; fallback is a user-installed CUDA |
| CUDA, cuDNN and ONNX Runtime version mismatch | Medium | The GPU pack pins all three together; the app refuses a pack that does not match the worker |
| Corrupt files crash native decoders | Certain at 150k files | Worker isolation, requeue with attempt count |
| Model input mismatch degrades results silently | Medium | Known-answer test per model family |
| Text tokenizer has no ready answer | Medium | Three options listed; blocks only text search |
| gallery-dl breaks when a site changes | High over time | An option, off by default; updatable download |
| VRAM contention with other GPU work | Medium | Captioning is opt-in and pausable; models unload when idle |
| Language model invents names in the leftover resolver | High if unconstrained | Candidate list only; new names are proposals |
| Wails v3 and Preact 11 are both recent releases (2026-10 and 2026-09) | Medium | Exact version pins; the Go core does not import Wails; the shell is thin |
| Wails cannot drag files out | Confirmed: no API in v3 | Decided 2026-11-23: not supported. Files are dropped in, not dragged out |
| Scope: this is now a large project | High | Phase 1a is useful alone; 1b and every later phase are optional |
