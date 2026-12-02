# Reference library: implementation plan

Status: phases 1a to 4b are built, with the owner's checks open (measured only when the owner asks); phase 0 has checks still open. Next, in this order: 4c (hardening), 4d, 4e, 5, 7, 8. Phase 6 is the list for later.

Companion documents:

- [Architecture decision records](adr/README.md)
- [Build and dependencies](build.md)
- [Component inventory](components.md): every part, by layer, with its phase
- [Design review](review.md): findings still open
- [The Wails part](wails.md): the Go shell and the UI, with the [call surface](../internal/api)
- [The worker](worker.md): everything written in Zig and C
- [Worker protocol](design/protocol.md), with its [schema](design/protocol/schema.json) and [golden transcripts](design/protocol/golden)
- [Go interfaces and structures](../internal/contracts)
- Diagrams: [architecture](diagrams/architecture.svg), [description pipeline](diagrams/pipeline.svg), [dependencies and build](diagrams/dependencies.svg), [UI to app communication](diagrams/ui-bridge.svg), [inside the worker](diagrams/worker.svg), [the Wails part](diagrams/wails-app.svg), [background work](diagrams/background.svg), [the life of a file's row](diagrams/lifecycle.svg), [tags by hand](diagrams/tags.svg), [how the classifier learns from examples](diagrams/classifier.svg)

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
| R7 | Categories: medium (photo, art, AI-generated) and subject (cosplay, nature) | [0013](adr/0013-categorisation.md) |
| R8 | Models downloaded and selectable, not bundled | [0014](adr/0014-model-management.md) |
| R9 | Generic over file types; images first | [0015](adr/0015-extractors-and-describers.md) |
| R10 | No content leaves the machine unless allowed | [0016](adr/0016-privacy-local-and-remote-producers.md) |
| R11 | Low disk use; index and thumbnails on an SSD by setting | [0017](adr/0017-storage-layout-and-query-strategy.md) |
| R12 | Go and Wails v3, Preact 11 UI, Zig for native parts, no Python, CUDA | [0002](adr/0002-go-wails-preact.md), [0005](adr/0005-worker-process.md), [0007](adr/0007-ml-runtime-without-python.md) |
| R13 | Windows first; Linux kept possible | [0011](adr/0011-windows-first-portable.md) |
| R14 | Works as a normal file explorer: any folder, subfolders, a folder tree, and a folder expanded with all its subfolders | [0020](adr/0020-explorer-navigation.md) |
| R15 | Background work runs only when the machine is free: not during a game or another demanding program | [0021](adr/0021-activity-aware-background-work.md) |
| R16 | Go by default; Zig only for what needs the C libraries | [0005](adr/0005-worker-process.md) |
| R17 | Ready for other interface languages: all text the app writes comes from a message catalogue. English only until a later phase | [0030](adr/0030-interface-languages.md) |
| R18 | Tagging and the logic around it run on this machine. No image, and no hash of one, is sent to a service to identify it | [0032](adr/0032-no-reverse-lookup.md) |
| R19 | A file leaves only by a trip to the recycle bin, never for good, and only once the owner has switched deleting on | [0033](adr/0033-deleting-is-an-option-with-guards.md) |
| R20 | Tags can be added by hand to one file or a selection, before any source or model exists | [0034](adr/0034-tags-added-by-hand.md) |
| R21 | A folder can be sorted by several keys, each with its own direction; one key stays the default | [0035](adr/0035-sorting-by-several-keys.md) |
| R22 | A tag can say in words what it entails; on request, images are matched to that description and the tag is suggested | [0036](adr/0036-tags-with-a-description-matched-on-demand.md) |
| R23 | A file that lands in a library folder while the app runs appears without a restart | [0037](adr/0037-watching-library-folders.md) |

Not in the first versions: HDD-specific storage tuning, a browser extension, video and document support, macOS. A Linux build and a second interface language come with the release (phase 8). Left out: animated thumbnails, several separate libraries, library folders on network or removable drives, dragging files out to other programs.

## Architecture in brief

Three long-running processes ([diagram](diagrams/architecture.svg)):

| Process | Language | Owns |
|---|---|---|
| `reflib.exe`, the app | Go, with the Preact UI in a webview | UI, the databases, job queue, sources, merge, downloads |
| `rlworker.exe`, the worker | Zig, with two small C shims | Decoding, thumbnails, hashing, ONNX inference on CUDA |
| A caption server run by the owner and reached through its API (Qwen VL) | n/a | The caption model |

The UI and the app talk over three channels: calls, change events, and plain image requests ([0019](adr/0019-ui-to-app-communication.md)). The app talks to the worker with JSON lines over stdin and stdout, and to the model server over HTTP. It may also run helper programs on demand: ffmpeg later.

### Components of the Go app

| Component | Responsibility | Interfaces |
|---|---|---|
| Library | The only code that opens `library.db`: files, sources, evidence, tags, jobs | `Library` |
| Thumb store | Thumbnails in `thumbs.db` | `ThumbStore` |
| Vector index | Embeddings in memory, brute-force search; persisted in `vectors.db` ([ADR 0027](adr/0027-embeddings-in-their-own-file.md)) | `VectorIndex`, `VectorStore` |
| Indexer | Scan, watch, batch grouping | `Files`, `FileStore` |
| File gateway | The one way to the owner's files; every change recorded in `logs/files.jsonl` before and after it ([0050](adr/0050-one-gateway-for-file-operations.md)) | `Files`, `internal/audit` |
| Job queue and scheduler | Priorities, what is on screen, hand-out, retries, crash isolation | `JobQueue` |
| Worker client | Starts and supervises the worker, speaks the protocol, enforces deadlines | `Worker` |
| Pipeline | Extractors, taggers and embedders, classifier, merge, leftover resolver; aggregation over several views from phase 6 | `Extractor`, `Tagger`, `Embedder`, `Merger`, `LeftoverResolver` |
| Capture | Recorded origin, the site list and its file-name patterns ([`internal/sites`](../internal/sites)), sidecar files | `OriginReader` |
| Model manager | Catalogues, downloads, the known-answer check, model states, active and pending selection, GPU pack, tools; a struct in `internal/models` ([0047](adr/0047-phase-4-fast-models.md) §16) | `ModelInfo`, `ModelServer` |
| Caption client | OpenAI-compatible HTTP client; its interface comes with phase 5, in the pattern of `Tagger` | n/a |
| Matcher | Scores images against the descriptions of tags: stored vectors first, then the caption client for a shortlist. Runs when asked ([0036](adr/0036-tags-with-a-description-matched-on-demand.md)); phase 4 is the vectors' step through the classifier, phase 5 the caption client's | `Embedder` |
| Policy | Local or remote check before each job; log of what was sent | `PrivacyPolicy`, `SentLog` |
| App layer | Services, event hub, HTTP routes ([0019](adr/0019-ui-to-app-communication.md)) | n/a |

All of these are in [internal/contracts](../internal/contracts), with in-memory fakes for the library, the thumbnail store, the vector store, the platform and the owner's files.

## Data model

### `library.db`

| Table | Holds | Notes |
|---|---|---|
| `dirs` | Every folder the app has listed: path, parent, library flag, when listed and last visited | Each path stored once. The parent links answer "this folder and everything below". Non-library folders not visited for 30 days are pruned, with their thumbnails |
| `files` | One narrow row per file: folder, name, kind, size, times, dimensions, hashes, note, the viewer's turn ([0042](adr/0042-viewer-transforms.md)), when it was deleted in the app | Indexed on created time; the hot table. The scanner writes only the scan columns, so a rescan never wipes probe results. To find the files gone from a folder it reads only their IDs and names (`FileNames`). The files with no MD5 are indexed by size and ID (`files_unhashed`) for the hasher's sweep. `fresh` marks a row the scan made until its first MD5 (the worker's probe or Go's hasher) has been matched against the missing files ([0043](adr/0043-sources-batches-and-file-identity.md)) |
| `identity_choices` | A new file and the missing files it could be, when the tie rules could not choose | The owner chooses; goes with either row ([0043](adr/0043-sources-batches-and-file-identity.md)) |
| `origins` | Host and referrer URL per file | From `Zone.Identifier` |
| `sources` | Posts: site, URL, author, caption, hashtags, dates | One post can cover many files |
| `file_sources` | Which file came from which post | |
| `batches`, `batch_files` | Download runs and their labels | Labels and membership are steps of undo ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)) |
| `tags` | Canonical tags: kind (character, series, person, artist, medium, subject, general, meta), name, description, which files it is for (`media`: any, image, video) | A name is unique within its kind; `parent_id` is unused and empty since [0049](adr/0049-tag-identity-aliases-and-relations.md); `media` steers only the merge ([0053](adr/0053-a-tag-says-which-files-it-is-for.md)) |
| `aliases` | Other names of a tag: text, origin, site, when the owner said "It is the same" | Normalised text; one tag per text, never moved to another ([0049](adr/0049-tag-identity-aliases-and-relations.md)) |
| `character_series` | A character's series, any number | Steps of undo; go with either tag ([0049](adr/0049-tag-identity-aliases-and-relations.md)) |
| `name_kinds` | The name census' stated kinds: per key and kind, the files a source states it on | Replaced whole by each census ([0049](adr/0049-tag-identity-aliases-and-relations.md)) |
| `file_tags` | Tag on a file: state, confidence, producers | Indexed both ways: by file and by tag |
| `pins` | The sidebar's pinned folders and files: row, last known path, label, icon, tint, position | Follows the row; `ON DELETE SET NULL` keeps the pin with its path ([ADR 0041](adr/0041-pinned-items-in-the-sidebar.md)) |
| `review_items` | Unsure picks, conflicts (a medium only), new names with their kind stated or guessed, Check again after a split other name; a key groups them across files, with the item's confidence | Replaced per file by each merge; new names kept apart for the owner's answer ([0045](adr/0045-phase-3-merge-review-and-search.md)) |
| `merge_due` | Library files whose evidence, vocabulary or rules changed since their last merge | Marked with each write of evidence, in its transaction; the files an answer or a vocabulary change touches at the front |
| `ignored_names` | The owner's "Not a tag" names by key, and the built-in ones the owner stopped ignoring | The built-in list is in Go |
| `evidence` | Raw statements: file, view, producer, model, kind, source, payload | The input to the merge. Captions live here; there is no separate captions table |
| `search` (FTS5, contentless), `search_due` | Index over names, notes, tag names and aliases, sources, metadata, sidecars and captions; the files whose row is due | Holds the index only; the text stays in `evidence`, `sources`, `files` and `tags`. Triggers mark a file due when its text changes ([0045](adr/0045-phase-3-merge-review-and-search.md)) |
| `jobs` | Pending and failed work, one row per file, kind, producer and model | Small; done jobs are deleted |
| `sent_log` | What left the machine: file, producer, host, what, when | |
| `models`, `model_roles` | Installed models with their manifest, labels, state, licence acceptance and download progress; the active and the pending model per role, keyed by kind (`tagger:image`) | A row is written when a download starts; the runtime pack is a row too ([0047](adr/0047-phase-4-fast-models.md) §10) |
| `role_rules` | A folder's rule for a conditional role ("Photo tagger: always, never"), the nearest folder's counting | Steps of undo; in the export ([0047](adr/0047-phase-4-fast-models.md) §3) |
| `condition_scores` | The classifier's score of a file for a tag a role's condition names, high or low | No row is "not scored yet"; made again from the vectors |
| `classifier_rules`, `classifier_due` | A tag's rule per embedding model; the tags whose examples or description changed | Triggers mark a tag due on a confirm, a reject or a new description ([0044](adr/0044-the-classifier-learns-rules-not-models.md), [0047](adr/0047-phase-4-fast-models.md) §8) |
| `name_census` | How many files the taggers give each unknown name's key | The 20-file gate of new general names, held where review items are written ([0047](adr/0047-phase-4-fast-models.md) §3) |
| `lookalike_dismissed` | "Not alike" and "Take out" on look-alike groups: a file and the group's medoid | Steps of undo; in the export ([0047](adr/0047-phase-4-fast-models.md) §7) |
| `settings` | One row per setting, the value as JSON | Also holds the exclusions and name patterns ([0025](adr/0025-library-folder-rules-and-exclusions.md)) and the open tabs ([0022](adr/0022-tabs-and-window-chrome.md)) |
| `saved_views` | A stored search under a name, its folder by row and path, in the owner's order | Steps of undo ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)) |
| `collections`, `collection_files` | Hand-picked sets of files in the owner's order; Favourites built in | Steps of undo; a file's membership goes with its row ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)) |
| `undo_steps`, `undo_rows`, `undo_now` | The steps of undo: one per action, with the rows before and after, or the paths a file operation changed | The last 50 steps, none older than 30 days ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)) |

Every table above exists in the schema ([ADR 0029](adr/0029-bun-and-sql-migrations.md)). Phase 3b's `undo_steps`, `undo_rows` and `undo_now` hold the steps of undo ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)). The medium tags of [0013](adr/0013-categorisation.md) are seeded by migrations, AI-generated by one of its own so existing libraries get it. Look-alike groups, made again from the vectors, live in `vectors.db` ([0047](adr/0047-phase-4-fast-models.md) §7).

### `thumbs.db`

Table `thumbs`, one row per file and size (normal, large): file ID, size, version, WebP bytes ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)). Table `previews` caches the viewer's previews. Store: `internal/thumbs/sqlitethumbs` ([ADR 0031](adr/0031-stores-for-thumbnails-and-vectors.md)). Not copied before a migration, because it can be made again. Rows of files `library.db` no longer has are deleted with those rows and by a scheduled sweep; `auto_vacuum` is INCREMENTAL so the sweep returns space in short steps ([ADR 0038](adr/0038-cleaning-up-thumbnails.md)).

### `vectors.db`

Table `vectors`: model ID, file ID, view (kind, index, time), and the embedding at half precision ([ADR 0027](adr/0027-embeddings-in-their-own-file.md), [0031](adr/0031-stores-for-thumbnails-and-vectors.md)). Store: `internal/vectors/sqlitevec`. Loaded into memory on first use and let go after the window has been hidden 5 minutes ([ADR 0047](adr/0047-phase-4-fast-models.md)). Not backed up; a file with an embedding marker in `evidence` and no vector here is queued again at start.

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

1. The indexer lists the folder (directory entries only, no file opens) and upserts rows in large transactions.
2. Anything that needs a file opened is a job that runs afterwards: the thumbnail job, and a job that reads the recorded download origin.
3. A watcher adds new files as they appear, with priority above the backlog.
4. The UI asks for the ordered ID list for the current filter, then for rows as they scroll into view.
5. Each row carries its thumbnail version, which the grid puts in the thumbnail URL. The thumbnail route reads `thumbs.db` by file ID and version; on a miss it makes the thumbnail at once, in the on-screen lane, and answers with it.
6. When a thumbnail is stored, the app sends `thumbs.ready`, and a tile whose request had failed loads again ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)).

### Thumbnails and probing

1. The scheduler takes a few jobs: files on screen first, then by priority, then newest file.
2. The worker reads the file once and returns the thumbnail, dimensions, MD5, a small grey image and embedded metadata in one reply. The app computes the perceptual hash from the grey image.
3. The app writes the thumbnail to `thumbs.db`, the probe results to `files`, and the metadata to `evidence`.
4. On a worker crash or a passed deadline: a job alone in flight gets an attempt counted and fails for good after three. Jobs that shared the flight are re-run one at a time with no attempt counted. The app then restarts the worker.
5. A temporary failure (GPU memory, model not loaded) puts the job back with a retry time. A corrupt file fails permanently.

### Describe and merge

See the [pipeline diagram](diagrams/pipeline.svg).

1. An extractor turns the file into views and embedded metadata. For an image, the view is the image.
2. Cheap producers run on every file: embedded metadata, sidecar files, filename patterns, recorded origin, embedder, tagger.
3. Expensive or optional producers run on demand or in the background: source enrichment, captioner.
4. Each writes raw evidence. For files with several views, per-view results are also aggregated into one whole-file result.
5. The classifier scores categories and known characters from the stored embedding against a small rule per tag, and writes that as evidence too. The rule starts from the tag's describing phrases and is then fitted in Go from the owner's examples; the embedding model is never trained ([ADR 0044](adr/0044-the-classifier-learns-rules-not-models.md), [diagram](diagrams/classifier.svg)).
6. The merge normalises, combines by the trust order in [0012](adr/0012-evidence-and-merge-pipeline.md), and replaces the file's suggestions and review items. A tag for images is never suggested on a video, nor one for videos on an image ([0053](adr/0053-a-tag-says-which-files-it-is-for.md)).
7. The owner confirms or rejects in the review screen. Each answer is a new positive or negative example, and the tag's rule is fitted again.
8. Before any remote producer runs, the policy check decides whether it may see that file.

### Models

1. The model manager shows the catalogue per role, with size, VRAM need and licence; the owner reads and accepts the licence before a download.
2. Download fetches, verifies and unpacks into the models folder, `models` next to the app unless changed in Settings ([ADR 0047](adr/0047-phase-4-fast-models.md)). The first model download also fetches the GPU pack, and the app checks that its ONNX Runtime version matches the worker's.
3. The app tells the worker where the GPU pack is (`load_runtime`) and which models to load.
4. Selecting a different embedding model makes it pending: the re-embed runs in the background and searches keep using the active model until it finishes.

## Screens

| Screen or part | Contents | Phase |
|---|---|---|
| Grid | Virtual thumbnail grid; folder tiles, media and other files; folder view or expanded view; sort and filter bar; selection; cell size | 1a |
| Tabs | A strip of open folders and tools in place of the title bar; each folder tab keeps its own history. Queue, Settings and every later tool screen open as tabs ([0022](adr/0022-tabs-and-window-chrome.md)) | 1a |
| Navigation | Address bar with breadcrumbs, back, forward, up | 1a |
| Sidebar | Folder tree with drives and pinned library folders (1a); tags (1c); pinned folders and files with the owner's icons (1d); sites and batches (2); media kind, medium and subject, characters by series, artists (3 and 4) | 1a onwards |
| Viewer | Full-size image, keyboard navigation, flip and greyscale as view-only tools, info panel with file facts and note (1a); tags (1c); turns kept per file, flip top to bottom, zoom in steps and around the pointer, a navigator, full screen (1d); source and metadata (2); suggestions (3); caption (5) | 1a onwards |
| Status pill and status line | The pill at the right of the tab strip: background work and why it is paused, one pause and resume button, worker state ("run now" and timed pauses come in phase 4). The line under the panels: item and selection counts | 1a |
| Banners, toasts and dialogs | Disk full, database problem, not a library folder, confirm delete (1a); rename and its errors (1b) | 1a onwards |
| Context menus | For a file, a folder, the tree and the empty grid | 1a |
| Keyboard help | The [key map](wails.md#key-map) as an overlay, opened with `?` | 1a |
| Queue | Jobs by kind, pause and resume, failures and their reasons | 1a |
| Settings | Sections Folders, Files, Data and thumbnails, Background work, Appearance, Keyboard, About and diagnostics (1a); what closing the window does and starting with Windows (1d); Background work's modes, program list and GPU switch (4); privacy rules with the list of what was sent (5) | 1a onwards |
| Tray icon and menu | The icon by the clock with the state of the background work, its menu (open, show what failed, pause or resume, quit), the first close asked once, the quit while a copy runs ([0040](adr/0040-the-app-keeps-running-in-the-tray.md)) | 1d |
| First run | No wizard. The app opens in the pictures folder with a hint to mark a folder as library | 1a |
| Duplicates | Exact and near duplicates, keep or remove | 2 |
| Tag editor | Add and remove tags by hand: on one file in the viewer's panel, on a selection in the editor ([0034](adr/0034-tags-added-by-hand.md)) | 1c |
| Review | Suggestions grouped by tag or cluster, confirm and reject in bulk, conflicts, "unsure" | 3 |
| Tag manager | Rename, merge and retype tags; edit other names; delete tags; a character's series. A first version for tags made by hand (board 32) before phase 3. Other names to check, "This is a different tag", several series and the relations worked out from the files (4b) | 1c, 3, 4b |
| Saved views and collections | A stored search; a hand-picked set, Favourites among them (boards 40 and 41) | 3b |
| Undo and history | Ctrl+Z and Ctrl+Y, the toast's Undo, the History tab (board 42) | 3b |
| Export and import | One file of the owner's work; import on another machine (board 43) | 3b |
| Models | Catalogue per role, download progress, the GPU pack (4); the caption server's address and model, and whether it answers (5) | 4 |
| Clusters | Visually similar groups in the untagged backlog; name once to tag all | 4 |

### States every 1a screen must draw

All are built and drawn (board 8 unless named).

| State | Where it shows | What the owner sees |
|---|---|---|
| Empty folder | Grid | A line saying the folder is empty, and that files added to it appear by themselves |
| Folder being listed for the first time | Grid | Placeholder tiles, then a count of the files found so far with Stop; Stop keeps what was written |
| Thumbnail not made yet | Grid cell | The cell on the ground of the loading tile until the route answers; a failed request shows the file's type until `thumbs.ready` names the file |
| Thumbnail failed for good | Grid cell | A file-type tile with a mark and why in a few words; the reason in the queue screen. A file not found is a gone tile saying "Not found" |
| Folder that cannot be read | Grid and tree | A lock mark and one line with its path and Try again; no error dialog |
| Library folder unreachable (drive unplugged) | Tree and grid | "Not connected" or "Not found" in the tree; the folder opens from what is stored under a banner with Look again, its files as gone tiles without words and its folders dimmed; no scan runs |
| Missing files | Hidden by default | The sidebar's "Missing files" opens the list (board 18) with Look again and Remove from the library ([0024](adr/0024-deleted-and-missing-files.md)) |
| Folder is not in the library | Grid | A banner with "Add to library" (board 2) on a folder that may be one; no close button |
| Worker starting, restarting, or stopped after repeated crashes | Status bar | The state in the status line; a worker that gave up shows "Worker not running" in the pill and a banner with Restart (board 28) |
| Background work paused | Status bar | "Paused by you" with Resume, or why the governor holds the work, with no button (boards 10 and 21) |
| Disk full or database write failed | Banner | The queue paused; a banner with Try again and the pill saying the same (board 28) |
| Database newer than the app | Start-up dialog | Not opened or changed; names the file and the app's version; offers another data folder or Quit |
| Data folder unreachable at start | Start-up dialog | Try again, choose another folder, or quit; a folder with no library asks before starting an empty one (board UiStartup) |
| Database older than the app | Start-up dialog with progress | A copy is saved, then the migration runs; on failure the copy is put back and the reason shown with the log folder |
| No results for a filter | Grid | "Nothing matches these filters" with Clear filters |

## UI design

The direction is "Atelier" in the Paper palette: a grey ground carrying white panels, no colour in the chrome, so the images are the only colour. Graphite is the dark theme with the same token names.

- Design canvas, all screens: https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M
- Design system "Atelier Paper", tokens and 39 components: https://claude.ai/artifact/V9ZakVYfjXG8XquyVydfuW

The components are React 18 code in the design system. The app uses Preact, so they are ported, not imported; the tokens and the stylesheet carry over unchanged ([0023](adr/0023-ui-foundation-and-design-system.md)). Every screen is built from those components; only layout is drawn by hand. Text is sentence case and comes from the message catalogue; names the owner gave are shown as they are ([0030](adr/0030-interface-languages.md)).

| Drawn | Not drawn yet |
|---|---|
| Every 1a, 1b and 1c screen (boards 1 to 3, 6 to 8, 13 to 23, 26 to 29), and the date groups (board 30); the tray (board 33, 1d, built); pins in the sidebar and the viewer's turns, zoom and full screen (boards 34 and 35, 1d), to be agreed | Nothing for phase 1. Minimise and maximise icons are missing from the design system, so the window buttons use plain characters |
| Duplicates (board 12, 2, built); sites, batches, labelling a batch, the file's source in the viewer and a file that came back (board 36, 2, built) | The file's metadata in the viewer (2) |
| Review, tags, saved views and collections (board 24; views and collections are 3b), tags with a description (board 27) (3); metadata in the viewer (board 31) and a first tag manager (board 32), to be agreed | Search results (3) |
| Saved views, favourites and collections, undo, export and import, the start-up check (boards 40 to 44, 3b), to be agreed | |
| Models, clusters, "Find similar" (board 25) (4) | Categories in the sidebar (4) |
| The Queue with every kind of background work, its state, what it waits for, failures by step and recent activity (board 6, 4), agreed with the owner | |
| Design round A: the viewer in look-only mode (board 57), the medium filter and badge (board 58), which tags show (board 59), where a suggestion came from (board 60), agreed 2026-12-01 | |
| Design round B, agreed 2026-12-01: the Queue with one card per kind of work, Resume now and Settings › Background work › Limits (board 61), the File log tab (board 62), an import's result again from History and its toast (board 63), why look-alikes look alike and several tags at once (board 64); the new JobCard and ListRow's tone in the design system. Go adds JobStatus.sinceMs and FileLogAPI.Summary(from, to) for them | |
| Privacy with the list of what was sent (board 25) (5) | Caption in the viewer (5) |

Shown on the phase 1 boards but built later:

| Board | Shown, but later |
|---|---|
| 1 Browser | Rows of mixed-width thumbnails and the month scale (no phase yet); the groups by date are built (board 30). Search by tag or description, the search tab, "To review", "Not tagged yet", suggested tags (3). "From pixiv" and the source link (2). "Find similar" (4) |
| 2 Any folder | The Review tab (3) |
| 3 Viewer | Suggestions and caption in the side panel (3 and 5) |
| 6 Queue, 7 Settings | Set hours, the list of programs to pause for, GPU use, models in memory: the phase 4 governor |
| 17, 18 and others | A status pill that says "Tagging" (3); until then it reports thumbnails |

## Phases

Each phase ends in something usable on its own. A one-page version, with what each phase needs before it can start, is in [phases.md](phases.md).

### Phase 0: prove the risky parts

Tests before app code; the base shell and the measuring tools are kept. This list and the one in [build.md](build.md#checks-for-phase-0) together are the whole of phase 0.

- [x] 64-bit Go in `C:\Program Files\Go\bin`; the build tasks set `GOARCH=amd64`.
- [x] Zig links the worker against prebuilt libvips (8.18.7, the one-DLL `web` build) through the C shim and thumbnails real files, including non-ASCII names and corrupt files.
- [ ] Find a dependable source for ONNX Runtime; the NuGet package is the planned source.
- [ ] The worker opens ONNX Runtime at run time with CUDA and matches a reference output.
- [ ] A Wails v3 service route serves a blob into an `<img>` fast enough for a grid, and a 30 MB original into the viewer.
- [x] A window without the system title bar, the tab strip in its place, with drag, double-click, snap layouts and edge resizing working.
- [x] Files dropped from Explorer give their paths and the element under the pointer (`EnableFileDrop`, `data-drop-*`). Dragging out is not supported.
- [x] Read `Zone.Identifier` on a sample of real files: 2,995 of 3,000 had a stream, all zone 3, referrers are the site's root only, 92% matched a site; Zerochan, pixivFANBOX, Reddit and Civitai were added to the list.
- [ ] From Go without cgo: detect a full-screen and a borderless-window game, and read GPU use per process from NVIDIA's library ([0021](adr/0021-activity-aware-background-work.md)). Built for 1a with `SHQueryUserNotificationState`; still to check a borderless-window game, and the GPU part.
- [ ] Time a call that returns 150,000 IDs from Go to the UI ([0019](adr/0019-ui-to-app-communication.md)).
- [ ] Collect the test corpus: every format in the collection, corrupt files, odd names, huge images. Skipped: judged in real use once the app is done.
- [ ] Measure the stored size of the normal and the large thumbnail on a sample of the collection ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)). Skipped: judged in real use once the app is done.
- [x] Tell a fixed drive from a removable or network one: `Platform.DriveKind` ([0025](adr/0025-library-folder-rules-and-exclusions.md)).
- [ ] Write the performance targets down as numbers. Met on the synthetic library ([measured-targets.md](measured-targets.md)); the two that need the window are not measured; the real folder is measured only by the owner ([0039](adr/0039-measuring-performance-on-request.md)).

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

- [x] The perceptual hash definition is fixed: `internal/phash` ([worker.md](worker.md#5-perceptual-hash-in-the-go-app)). It cannot change.
- [x] The file watcher: the system's change notices behind `Files.Watch`, tested on 150,000 files with the overflow answered by a walk ([0037](adr/0037-watching-library-folders.md)).
- [ ] Measure the webview's largest usable scroll height, which decides how the virtual grid handles 150,000 items.
- [x] The synthetic 150,000-file library: `cmd/synthlib` ([measured-targets.md](measured-targets.md)).
- [ ] A lock file of every pinned download with its checksum, and the script that fetches them. Built for libvips and Zig's version: `deps.lock.json`, `cmd/fetchdeps`. Still to add: ONNX Runtime, the GPU pack.

Done when every check has a written result, each target above is confirmed or replaced by a measured number, and no risk in the table below is still marked unknown for phase 1a.

### Phase 1: browser

Fixes the Explorer problem. No models. 1a is the app used every day on the image folders; 1b makes it a full explorer; 1c adds tags by hand; 1d keeps the app in the tray and adds pins and the viewer's tools.

#### Phase 1a: browse and view

- [x] Scaffold and the one-command build (`wails3 build`); toolchains pinned in `go.mod`, `.nvmrc`, `deps.lock.json`.
- [x] `library.db` schema and migrations, a copy before each, a newer database refused ([ADR 0029](adr/0029-bun-and-sql-migrations.md)); the evidence table filled by the first thumbnail pass.
- [x] The message catalogue `frontend/src/i18n`, English only, and errors shown from their codes (`APIError`) ([0030](adr/0030-interface-languages.md)).
- [x] Scanner and watcher: a walk of every library folder at start and when added, a settle delay, a walk after an overflow, unreachable roots kept and not walked ([0037](adr/0037-watching-library-folders.md), `internal/index`).
- [x] One "content changed" routine: a changed size or time clears the probe and the content evidence ([0012](adr/0012-evidence-and-merge-pipeline.md)).
- [x] Deleted and missing marks, the missing-files list (board 18) ([0024](adr/0024-deleted-and-missing-files.md)).
- [x] The governor, first version: holds for a full-screen program and on battery, each with a switch in Settings › Background work; worker below normal priority (`app.Governor`, [0021](adr/0021-activity-aware-background-work.md)).
- [x] Worker `hello` and `thumbnail` with probing; the libvips shim; golden transcripts and schema checked in `wails3 task test` ([protocol](design/protocol.md)).
- [x] Worker supervision: deadlines, eight in flight, restart, crash isolation, a stop after three quick restarts (`internal/worker/supervisor.go`). Replaying `load_runtime` and `load_model` after a restart comes in phase 4.
- [x] A full drive or a failed database write stops the backlog with a banner and Try again (`sqlitedb.FaultOf`, board 28).
- [x] The thumbnail backlog with priorities ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)); other job kinds come with their phases.
- [x] `thumbs.db` ([ADR 0031](adr/0031-stores-for-thumbnails-and-vectors.md)); the route `/thumb/<id>` makes a missing thumbnail on request; `thumbs.ready` through `IDHub` ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)).
- [x] Explorer navigation: any folder, tree, address bar, back, forward, up; a stored library folder opens from its rows and is listed again in the background when over a minute old ([0020](adr/0020-explorer-navigation.md)).
- [x] Folder tiles with direct file counts; "This folder" and "With subfolders" per tab; visited and library folders on one listing path.
- [x] Files with no preview show their type; open with the default program (`LibraryAPI.OpenExternal`).
- [x] Virtual grid (`VirtualGrid`) over an ID-list query, newest first by default; sort by up to three keys ([0035](adr/0035-sorting-by-several-keys.md), board 26).
- [x] Services, the event hub and `frontend/src/api.ts` ([0019](adr/0019-ui-to-app-communication.md), [wails.md](wails.md)); a gap in event revisions reads again (`api.onMissedEvent`).
- [x] Viewer: keyboard navigation, reveal in Explorer, previews, the note, flip and greyscale as view-only tools, Delete while deleting is on.
- [x] Selection: click, Ctrl, Shift, Ctrl+A, keyboard cursor.
- [x] Delete to the recycle bin, off until switched on ([0033](adr/0033-deleting-is-an-option-with-guards.md)).
- [x] Settings, a tab with seven sections; hidden and system files stored with a mark and shown by a switch ([0025](adr/0025-library-folder-rules-and-exclusions.md)).
- [x] Queue screen with the worker's state and the latest failures by code, Retry all (board 29).
- [x] Log file, worker stderr capture, single instance, remembered window, clean shutdown ([start-up and shutdown order](wails.md#start-up-order)).
- [x] The Windows code behind `Platform`: recycle bin, activity signals, process priority, long paths ([0011](adr/0011-windows-first-portable.md)).
- [x] Data folder: `data-folder.json`, the start-up dialogs, Move in settings ([0017](adr/0017-storage-layout-and-query-strategy.md)).
- [x] Thumbnail size (256, 384, 512 px) and quality settings, two stored sizes, the refill after a change ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)).
- [x] The clean-up of `thumbs.db`: deleted with file rows, plus a scheduled sweep and compaction ([0038](adr/0038-cleaning-up-thumbnails.md), [0031](adr/0031-stores-for-thumbnails-and-vectors.md)).
- [x] Library folders only on fixed local drives, not overlapping the data folder or each other ([0025](adr/0025-library-folder-rules-and-exclusions.md)).
- [x] Exclusions: excluded folders, name patterns, `.ignore` files (board 19, [0025](adr/0025-library-folder-rules-and-exclusions.md)).
- [x] Status line, banners, toasts, dialogs, context menus, the key map with its help overlay (board 13).
- [x] Filter bar by name and kind; the kind is kept per folder.
- [x] Tab strip, restored at start ([0022](adr/0022-tabs-and-window-chrome.md)).
- [x] UI foundation: tokens, Paper and Graphite themes, the components in Preact (25 then, 32 now) ([0023](adr/0023-ui-foundation-and-design-system.md)).
- [x] Geist and Geist Mono shipped inside the app (`frontend/src/ui/fonts/`), not loaded from the network.
- [x] Notes, copy paths, Settings › About and diagnostics (`AppAPI.Diagnostics`).
- [x] Thumbnails on screen are never held by a pause; one pause and resume button in the pill.
- [x] Preview cache in `thumbs.db`, up to 512 MB, with its own place among the worker's eight ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)).
- [x] Every state in [States every 1a screen must draw](#states-every-1a-screen-must-draw).
- [x] A WebView2 check at start ([0011](adr/0011-windows-first-portable.md)).
- [x] Tests: Go unit tests, golden transcripts, UI tests against the mock API, and `wails3 task measure` ([measured-targets.md](measured-targets.md)).

Done when, on the real 150k folder and on the synthetic library, the phase 0 targets are met as measured by the script, every state in the table is reachable and drawn, killing the worker mid-backlog loses no job, and any other folder can be opened and browsed. The app is run from its build folder.

#### Phase 1b: full explorer

Changes neither the protocol nor the schema beyond one column (`dirs.shows`).

- [x] The expanded view of any folder: an on-demand walk with progress and Stop ([0020](adr/0020-explorer-navigation.md)).
- [x] Pruning of visited folders unopened for 30 days; never a library folder or a folder with tags, a note or a source.
- [x] System icons for files with no preview (`Files.Icon`, route `/icon/<type>`).
- [x] Rename and new folder, keeping the database in step (board 15).
- [x] Copy and move (`internal/transfer`), with progress, the clash question and the failures banner; replaced files go to the recycle bin ([0033](adr/0033-deleting-is-an-option-with-guards.md), board 23).
- [x] List and details views (board 22).
- [x] Date groups in the browser (board 30), built after phase 1c: while the first sort key is a date, the files fall under sticky headers (Today, Yesterday, Earlier this week, Last week, Earlier this month, each earlier month of this year, each earlier year) in the grid, list and details views; a click on a header selects its files, Ctrl and a click adds them; Ctrl+Up and Ctrl+Down go to the next group. One switch "Groups" beside the sort, on until turned off (`dateGroups`). `Query` sends each file's date with the IDs; the week starts on Monday.
- [x] Cut, copy and paste, and drag between folders; files dropped in from Explorer are copied, or moved with Shift. No dragging out.
- [x] The media-only filter, remembered per folder (`dirs.shows`).
- [x] A portable build with notices and a licences page (`wails3 task portable`, `internal/notices`, [0011](adr/0011-windows-first-portable.md)). The installer, signing and updates wait until the app is shared.

Done when a folder of 50,000 files that is not in the library expands with progress and can be stopped, each file operation leaves the database matching the disk (checked by a rescan that finds nothing to change), and the app runs from a copied folder on a clean machine.

The first two are automated tests over the SQLite library, run by `wails3 task test`:

- [x] The expanded view of 50,000 files outside the library, stopped after its third report and then walked whole: `TestAWalkOf50000Files` in `internal/app/walks_test.go`, under `wails3 task test:full` (about 17 seconds, most of it making the files); `TestAWalkOf5000Files` is the same at a tenth of the size in every run.
- [x] Each file operation followed by a rescan that changes nothing: `TestEachFileOperationLeavesNothingForARescan` in `internal/app/rescan_test.go`. New folder, rename of a file and of a folder, copy and move of files and of folder trees in one library folder, across two and out of the library, a move into a folder of the same name, a clash answered "keep both" on a copy and on a move, and a delete to the (fake) recycle bin. The rescan is the app's scanner over a library that writes down each change it would make. It found two faults, fixed with it: a copied folder tree had rows for its top folder only, and the list of transfers made a row again for a folder a finished transfer went to after that folder had moved.
- [ ] The app run from a copied folder on a clean machine: by hand.

#### Phase 1c: tags by hand

Built before phase 2 ([0034](adr/0034-tags-added-by-hand.md)); needs only 1a. Boards 24, 26 and 27.

- [x] Tags in the viewer's panel, with the field "Add a tag" (key `T`).
- [x] The field's list: matching tags most used first, aliases too, and a line that makes a new "General" tag.
- [x] The tag editor on a selection.
- [x] A tag added by hand is confirmed; one taken off is rejected, or removed when only the owner supported it.
- [x] Filter by tag; tags in the sidebar with counts.
- [x] Tags as a column of the details view.
- [x] A description on a tag, edited from its menu ([0036](adr/0036-tags-with-a-description-matched-on-demand.md)); read from phase 4.

Agreed afterwards and built before phase 3: the first tag manager (board 32, [0034](adr/0034-tags-added-by-hand.md)).

- [x] Its calls in Go: the list of every tag with its kind, series, aliases, description and files, those on no file too; rename and change of kind, refused with the tag that has the name so the UI can offer the merge; a character's series; aliases added and removed; merge; delete one tag, and every tag on no file.
- [x] Its screen: a tab of its own, opened by "Manage tags" at the foot of the sidebar's tag list and "Manage this tag" in a tag's menu; "Show its files" opens a tab on the last folder with everything below it, filtered by the tag.

Not in it: suggestions and their merge, the review screen, search (phase 3), undo (phase 3b).

Done when 500 files can be tagged by hand in a selection, found again by that tag, and the tags are still there after the folder is renamed in the app's own library (a rename outside the app is phase 2).

- [x] Automated over the SQLite library, in `wails3 task test`: `TestFiveHundredFilesTaggedInOneSelection` in `internal/app/tagselection_test.go`. It tags 500 files with one `AddNew`, finds exactly them by the tag, renames their folder with `RenameDir`, finds exactly them again, in the folder's new place, and a rescan then changes nothing.

#### Phase 1d: tray, pins and the viewer's tools

Asked for by the owner after 1c, and before phase 2 because they are about the window and the screens, not the models. Needs only 1a. Each item is drawn as its board, to be agreed before any code.

- [x] The app keeps running in the tray when its window is closed (board 33, [0040](adr/0040-the-app-keeps-running-in-the-tray.md)).
  - [x] The tray icon in four states (idle, working, paused or held, needs attention), light and dark, made into `.ico` files from `design/icons/tray/` (`design/scripts/tray_ico.py`, `build/tray/`); the tooltip with the state in words, from the UI's catalogue.
  - [x] Its menu: Open Reference library, the state line, Show what failed, Pause or Resume background work, Quit; a click opens the window; a second launch opens it too.
  - [x] Closing hides the window; the first close asks once (Keep running, Quit instead, Don't ask again); Quit, and Ctrl+Q in the window, ask while a copy or move runs.
  - [x] Settings › Background work: "When the window is closed" and "Start with Windows, in the tray" (off), the latter through Wails' autostart with `--tray`.
  - [x] The webview closed after 5 minutes hidden and built again from the saved tabs.
  - [x] The worker exits after 5 minutes with no request ("resting" on the queue screen and the status line) and starts again at the next one; background work queued while it rests (a file copied in) starts it, and the thumbnail backlog waits for a worker coming back on its state changes, not a timer.
  - [ ] Memory while idle in the tray measured; only when the owner asks ([0039](adr/0039-measuring-performance-on-request.md)).
- [x] Pinned folders and files at the top of the sidebar (board 34, [0041](adr/0041-pinned-items-in-the-sidebar.md)).
  - [x] The `pins` table (migration `20261125000009_pins`), its five store methods in `sqlitelib`, `memlib` and `libtest`; pruning keeps pinned folders.
  - [x] The section: pin by the menu, Ctrl+D, the toolbar's pin button or a drag; reorder by drag and Ctrl+Shift+Up and Down; rename the pin; unpin; Alt+1 to Alt+9.
  - [x] Change the icon with `IconPicker` (24 icons, three tints); a target that is gone drawn "Not found" or "Not connected".
  - [x] Sidebar headings fold, the folds kept.
- [x] The viewer turns, flips, zooms and goes full screen (board 35, [0042](adr/0042-viewer-transforms.md)). Board 35 agreed with all its recommendations.
  - [x] Turn right and left (R, Shift+R), kept per file in `files.turn` (migration `20261125000010_file_turn`, `SetTurn` in `sqlitelib` and `memlib` with `libtest`); the grid and the strip draw a turned file's tile turned, with a mark; Reset; the file never written.
  - [x] Flip top to bottom (V) beside the kept flip (H); what is applied said in words on the stage and in the panel's View part.
  - [x] Zoom: Fit, Fill, 100%, the steps from 10 to 1600% with + and −, a typed percentage with its list, Ctrl and the wheel or a pinch around the pointer, double-click, pan by drag and wheel, the navigator (N, kept).
  - [x] Full screen with F11, Enter or the button through the window's own full screen; the overlay on mouse move; Esc leaves.
  - [x] The new keys in the key map and the key help.

Done when the window can be closed and opened again from the tray while thumbnails are made, a pinned folder still opens after it is renamed and moved in the app, and a file turned once opens turned in the viewer and the grid after a restart, its bytes unchanged.

### Phase 2: sources

Phases 2 to 5 are lists of parts. Each needs a short design note before it starts; what that note must settle is listed under the phase.

- [x] File identity: a file moved or renamed outside the app keeps its tags, notes and source. First item of the phase. A file is the same file when it has the same size and the same MD5; ties go by name, parent folder name and the most recently missing, and then to the owner ([0043](adr/0043-sources-batches-and-file-identity.md)). A row deleted in the app is never a candidate. A row the scan makes is new (`files.fresh`) until its MD5 is read: by the worker's first read for the images it draws, by Go's hasher (`internal/app/hasher.go`, `Unhashed`, `SetMD5`) for every other file, which streams each library file the probe never reads up to 1 GiB (`preHashLimit`; a larger one only on demand) once, smallest first, a page at a time from a cursor kept between passes (`files_unhashed`), and before them a new file anywhere with the size of a missing file (`UnhashedTwins`), held with the backlog and stopping within a 4 MB chunk. The thumbnails or the hasher then run `index.Identity.Match`, which claims it (`ClaimNew`), takes the one candidate's row (`AttachFile`: the row moves to the new path, the new row is folded into it with its duplicate answers, and the row leaves an unlabelled batch of its old folder) or records a tie (`identity_choices`, `IdentityChoices`, `ResolveIdentityChoice`), which names the file's folder so the missing files read it again. The owner chooses over the missing files (board 36): a banner counts the files waiting, Choose asks about one at a time with its candidates, and "It is the selected one" or "None of these" settles it (`LibraryAPI.IdentityChoices`, `ResolveIdentityChoice`; `identity.ts`, `views/IdentityChoice.tsx`).
- [x] Recorded origin, as a background job after the scan. `app.Sources` reads each image and video of the library folders not read with this version (`sources.Version`: the reading's own and a hash of `sites.json`; `source_reads` keeps it per file, `SourcesUnread`): the `Zone.Identifier` stream (`Files.ReadOrigin`, zone included), the name and the sidecar files, through `sources.Derive`, and saves it in one transaction (`SaveSourceRead`: the origin, a `sources` row linked through `file_sources`, evidence of the producers `origin`, `filename` and `sidecar` with a confidence each). It runs after a scan finds files and at start, holds for the same pause and governor as the backlog, and a file is read again when it takes a missing file's row or, for a name carrying an MD5, once the worker gives its own MD5, which confirms the name (0.95) or halves its weight.
- [x] Batches by a 10-minute gap, site and folder; label a batch. `sources.Split` takes each folder's files read apart, in order of creation time, so another folder's files in between never split a batch; `sources.Assign` keeps a batch's ID where most of its files stay; the files just read are grouped with the time around them, the whole library once per version (`sources.grouped`) or after more than 2,000 reads. A labelled batch is never changed (`SaveBatches`). `SourceService`: `Sites`, `Batches`, `Batch` (by ID), `SetBatchLabel`, `FileSource`, `OpenURL`; a batch names its folder by its place in its library folder (`place`, `Refs\Armor`); the files of a batch or a site through `Filter.Batch` and `Filter.Site` (`-` for not known). Sites and batches count and list library files only, by today's membership (`inLibraries` in sqlitelib); files outside keep their rows, hidden. `FileSource.found` says what named the site (origin, file name, sidecar). Each pass that read files, and each label, sends `sources.changed` (a reset, through `IDHub`).
- [x] The curated site list (Pixiv, Twitter/X, Danbooru, ArtStation, DeviantArt, Pinterest, 35photo): hosts, and file-name parsers for the sites that encode an ID or hash (`internal/sites`, `sites.json`, with its version).
- [x] Evidence producers beyond embedded metadata: sidecar files (same name, `.txt`, `.json`, `.yaml`), filename, origin. A sidecar is the file's name with `.txt`, `.json`, `.yaml` or `.yml` in place of its ending or after it, beside the file; its tags are `raw_tags` evidence, its post, artist and site a `source` claim. YAML is read without a library: top-level pairs, lists and one level below.
- [x] Sidebar filters: site, batch (board 36). Below the library folders, while the open folder is in the library: Sites with counts, "Not known" last, and Batches newest first (the latest 8, then "All batches" with the total, which opens the Batches tab; a library of thousands of batches never lists them all in the sidebar), each named by its label or its start and site, with span, site and folder in its tooltip. A click filters the view like a tag, across the library (`Filter.Site`, `Filter.Batch` with no folders), a site and a batch taking each other's place, with a chip to take it off; a batch shows its heading with the label's field, and its menu opens it here or in a new tab, renames or clears the label (`sources.ts`, `views/Sources.tsx`, `BatchHeader.tsx`, `BatchMenu.tsx`). The viewer's panel shows a library file's Source (site, post, artist, how sure, found from) and Batch (`filesource.ts`, `views/ViewerSource.tsx`); the post is a link that opens in the system's browser (`OpenURL`, http and https only, through `Platform.OpenURL`). Each tab keeps the batch it shows; `sources.changed` reads the batch shown again by ID, drops it from the filter once a grouping replaced it, and lists a view across the library again. A site or batch leaves the filter when the open folder is no longer in the library. The files that came back matching several missing files are asked about as a radio group.
- [x] The Batches tab (board 52): every batch of the library folders in a tab of its own, from "All batches" in the sidebar, which is current while it is shown. A find (the label, the folder of a batch with no label, the site's name, folded as search folds them), Site and When (today, this week from Monday, this month, this year, all; local time) as pickers with chips in the field, and sortable headings (date, site, files, label or where from; a first press sorts names A to Z and dates and counts most first). Sorted by date the rows are grouped by month under sticky headings with the month's whole count; sorted by anything else the list is flat. Go finds, filters and sorts (`BatchQuery`, `Library.BatchList` and `BatchBriefs`); the tab reads what the list counts once per query (`SourceAPI.BatchSummary`: picked, all, by site, by month) and the rows 200 at a time as they come on screen (`SourceAPI.BatchList`) into a windowed list, a row not read yet keeping its place. A click or Enter opens a batch in the folder tab the list was opened from, Ctrl with either or "Open in a new tab" in a new tab, F2 renames its label; the row's menu is the sidebar's. The sort and the filters are kept with the tab between runs, the find is not (`batchlist.ts`, `views/Batches.tsx`, `views/BatchesTop.tsx`).
- [x] The metadata of a file in the viewer's panel (EXIF, XMP, IPTC, PNG text), read-only (board 31). `FileMetadata(id)` sorts what the probe stored into the board's parts with codes for the well-known fields (`internal/metadata`); the panel (`views/ViewerMetadata.tsx`, `metadata.ts`) names them, formats dates, exposure and location, and reads the file again when its thumbnail is made. The file's part and the metadata fold, and the folds are kept (`SavePanel`).
- [x] Exact and near-duplicate list from MD5 and perceptual hash. `internal/dupes` groups the library's files with an MD5 or a perceptual hash (`DuplicateHashes`: on disk, not deleted; the hasher's MD5 counts): exact by size and MD5, near by perceptual hashes within `dupes.NearDistance` (6) bits, found by multi-index hashing on four 16-bit bands, not by comparing every pair. `DuplicateGroups(offset, limit)` pages the groups, exact first, each with the copy suggested to keep and the rule that chose it (`keepReason`: largest, tags_or_note, oldest), and per copy its place in its library folder, its note, its site and its pairs (the copies of the group it is linked to by an unanswered pair; in a chain of near copies, A like B like C, A and C are no pair). `DuplicateCount` counts the groups for the sidebar.
- [x] Removing a duplicate moves its tags, note and sources onto the copy kept. "Keep all", "Keep" on one copy and "Not a duplicate" are remembered (`duplicate_answers`, by pair: a group that gains a file is offered again). `RemoveDuplicates(keep, remove)` sends each copy to the recycle bin on its own through the guards of a delete, and only then folds its row into the kept one's (`MergeDuplicate`, sharing the fold of `AttachFile`); a refusal leaves that file and its row as they were and is reported per file. Each copy must be a pair of the file kept in its group as it is found at that moment (answers and the library folders heeded), or it stays with `not_duplicate`. A fold names the file kept in `tags.changed`, resets `sources.changed` and has the sources job read it again.
- [x] The duplicates screen (board 12): a tab of its own (`duplicates.ts`, `views/Duplicates.tsx`, `views/DuplicatesGroup.tsx`), opened from a "Duplicates" sidebar row under Missing files that shows while there are groups. The groups, the same file first, 20 at a time; a card per copy with the mark of the one kept and why, "Keep this one instead", and its own answers (board 51, below); a copy that is no pair of the one kept says it stays and is left out of the others. What the kept copy gets, Keep all, and "Move the other N to the recycle bin" after a question with Cancel first; while deleting is off a banner opens Settings at Files. A toast when every copy went, else the result of each. The list is read again after each answer (the UI reads after its own call, ADR 0019); the sidebar count is read at the start, 2 s after the walks end, at most once a minute while thumbnails are stored, and from every read of the list, not on every event: a count finds every group, a quarter of a second at 150,000 files when the hashes changed. The groups are kept in memory between calls (`dupes.Finder`): an answer groups again only the part of the pairs it touched.
- [x] The purge of rows deleted more than 30 days ago (`PurgeDeleted`, the daily `Purger`; a deleted row also marked missing goes too, a row only missing never), and re-attaching a missing file that reappears elsewhere ([0024](adr/0024-deleted-and-missing-files.md)).

Settled in [0043](adr/0043-sources-batches-and-file-identity.md): the match rule, the batch split, the first sites, and the copy suggested (the largest, then the one with tags or a note, then the oldest).

Done when, as automated tests on synthetic files, files with recorded origins and known names come out as the right sites, and renaming or moving a tagged folder outside the app loses nothing.

### Phase 3: tags and search

Designed in [0045](adr/0045-phase-3-merge-review-and-search.md), accepted. Boards 4 (review), 37 (search) and 38 (tag manager).

- [x] Typed tags, aliases, tag states.
  - [x] The tables, tags by hand, the first tag manager ([0034](adr/0034-tags-added-by-hand.md)).
  - [x] Keys folded with NFKC as well; existing aliases and names keyed again by a migration (0045 §3).
  - [x] Ignored names: a table, a built-in seed list, "Stop ignoring" in the tag manager (0045 §3).
    - [x] The table `ignored_names`, the built-in list in Go (`merge.Housekeeping`), `ReviewAPI.NotATag`, `StopIgnoring` and `Ignored`.
    - [x] "Stop ignoring" in the tag manager (board 38, 0045 §9).
- [x] Merge step: normalise and merge by trust (no model resolver yet).
  - [x] `internal/merge`, pure and deterministic: trust per producer, noisy-OR capped per rank, suggestion at 0.6, unsure from 0.3, conflicts on a single-valued kind (medium alone since phase 4b); never a confirmed or rejected row (0045 §1, §2).
  - [x] The evidence it reads: sidecar raw tags, keywords and creator from the probe, artists from source claims, a Danbooru name's tag part; prompts not merged (0045 §5).
  - [x] The job `merge`: `merge_due` marked with each evidence write, the files a vocabulary change touches at the front, the whole library on a new version of the rules; held by the pause and the governor; `tags.changed`, and the counts through `counts.changed` (0045 §6, 0051).
  - [x] One store call per chunk of files replaces their suggestions and review items, each file as a whole (`SaveMerges`; `memlib`, `sqlitelib`, `libtest`).
- [x] Review screen (board 4).
  - [x] The Go side: `ReviewAPI` (counts, groups, a group's files, a file's items with their evidence, confirm, reject, pick, map a name, make tags, not a tag), each answer returning its write's sequence, and `counts.changed` (0051); the "done when" of the merge and review on 500 files (`internal/app/merge_done_test.go`).
  - [x] The review tab (`review.ts`, `reviewTicks.ts`, `reviewAnswers.ts`, `views/Review*.tsx`): suggestions, unsure items, conflicts and new names, grouped across files; the files with ticks and "All N"; confirm and reject of the ticked files, one call each; a conflict answered for its group; a new name made a tag, mapped to one, or not a tag; more than 100 files asks first until undo (0045 §7); the keys of the board's hints; read again on `counts.changed` and `tags.changed`; an answer lowers the counts at once until Go's are as of it (`reviewcounts.ts`, 0051 §4).
  - [x] The evidence of each item ("Why"); the items of one file.
  - [x] Suggestions in the viewer's panel (board 39, 0045 §7 "Viewer panel"): Suggested, Not sure, Why (kept with the panel's folds, and in a chip's menu), Conflict, New names and Ignored under the field; a click on a chip confirms, its cross or Backspace rejects; "Confirm all N" and A in one call (`ReviewAPI.ConfirmFile`, also the review pane's "Confirm N suggested"); "Nothing waits", "not read yet" (`FileReviewDTO.Due`) and outside the library as one line; read again on `tags.changed` and `counts.changed` (`suggestions.ts`, `views/ViewerSuggestions.tsx`; the design system's Chip has a press).
  - [x] The sidebar row "To review" with its count.
  - [x] The entries from a file ("Review this file") and from the tag manager (suggested counts, "Names from sites").
    - [x] From the tag manager: a suggested count and "Review N suggested" open the tab on the tag's group (read on until it is there); "Names from sites" opens New names with the filter "From sites", whose chip takes it off (`review.openOn`, `tabs.reviewTag`, `tabs.reviewSiteNames`).
    - [x] "Review this file" (board 39, 0045 §7 "Viewer panel"): the review tab on the group of the file's first item in the screen's order, with the file under the cursor; "Same as an existing tag" on a new name the same way (`tabs.reviewGroup`, `review.openOn` with a file).
- [x] Full-text search (board 37).
  - [x] The syntax parsed in Go (`internal/search`): words, `arm*`, phrases, `-word`, `tag:`, `-tag:`, `artist:`, `character:`, `series:`, `site:`, `batch:`, `kind:` (0045 §8).
  - [x] Chips in the field (UI): a finished `tag:`, `artist:`, `character:`, `series:` (a name the library has), `site:` or `batch:`, or one picked from the list of tags under the field; a crossed-out chip for `-tag:`; the error under the field for a name the library lacks (`searchterms.ts`, `searchfield.ts`).
  - [x] The `search` table made again with its columns, `search_due` kept by triggers, and the background indexer with its progress (`search.index`).
  - [x] The Go side of the scope (this folder, and below, whole library), "Best match", and where each row matched (`LibraryAPI.Matches`).
  - [x] The scope strip, "Best match" in the sort picker and the marked excerpts (UI): the strip with the count over the whole library, best match first among the quick keys while words are searched, excerpts fetched for the rows on screen in the grid's captions and two columns of the details view, "Tags in the results", the index's banner and pill, the empty state (`scope.ts`, `searching.ts`, `views/SearchField.tsx`, `views/SearchStrip.tsx`).
- [x] Tag manager: rename, merge, retype, aliases. A first version for tags made by hand (board 32) comes before this phase, under phase 1c; this phase adds the second half, agreed on board 38 ([0045](adr/0045-phase-3-merge-review-and-search.md) §9).
  - [x] Suggested counts beside confirmed ones, opening the review tab on the tag; "On no file" and "Delete them all" spare a tag that is only suggested.
  - [x] Possible duplicates: alike after folding without spaces, `_` and `-`, an alias that is another tag's name, one edit apart from 6 letters, the same name in two kinds; merge either way; "Not the same" kept as a pair until either tag is deleted or merged.
  - [x] "Names from sites": opens the review tab on New names, filtered to sites (0045 §4).
  - [x] Ignored names: built in or the owner's, "Stop ignoring" not asked first, a name added by hand.
  - [x] The Go calls of 0045 §9: suggested counts in `Managed` (`SuggestedCounts`), `Duplicates` (`internal/tagalike`: buckets by the folded name, the one-edit test by deletion neighbourhoods, no all-pairs loop) and `NotDuplicates` (the table `tag_not_duplicates`), the site filter and its count in review (`ReviewFilter`, `NewNamesFromSites`), `Ignored` with built-in names marked (`tagpairs.ts`, `tagignored.ts`, `views/TagManagerPairs.tsx`, `views/TagManagerIgnored.tsx`).

To settle first: the items under "Open for the owner" in [0045](adr/0045-phase-3-merge-review-and-search.md).

Done when 500 files get suggestions from their evidence, can be reviewed, and are found again by tag and by text.

### Phase 3b: views, undo and export

Split from phase 3 by the owner; it follows it and needs its tags, merge and search. Designed in [0046](adr/0046-phase-3b-views-undo-export-and-update-path.md), proposed; its "Open for the owner" list is to be agreed first. Boards 40 (views and collections), 41 (adding to favourites and collections), 42 (undo and redo), 43 (export and import) and 44 (the start-up check); board 24's sketch is replaced by them.

- [x] Saved views, favourites and collections (0046 §1, §2; boards 40 and 41).
  - [x] A view keeps the search line with tags by name, its scope and folder (`dir_id` and `path`, following the folder's row as a pin does), kinds, sort and view mode: `ViewStore`, `ViewAPI` (`Views`, `Save`, `Update`, `Move`, `Delete`), `views.changed`.
  - [x] Favourites as a built-in collection (`collections.builtin`); collections in the owner's order (`collections.position`, `collection_files.position`, "Your order"); any number per file; missing files kept in place and counted, deleted ones left out and gone with the purge: `CollectionStore`, `CollectionAPI` (with `ToggleFavourites` for S), `collections.changed`.
  - [x] The sidebar section "Saved views"; Save as a view, Save changes, Ctrl+S (`savedviews.ts`, `views/SavedViews.tsx`, `views/CollectDialogs.tsx`); counted when drawn and after tags change, at most once a minute.
  - [x] Adding from the grid, the selection bar and the viewer (S, the heart in the viewer and on each thumbnail, "Add to a collection" as a submenu, a drag onto the sidebar); the viewer's "Collections" part; the sidebar's collections, muted missing files (`collections.ts`, `views/Collections.tsx`, `views/CollectionPicker.tsx`, `views/ViewerCollections.tsx`). A collection is listed like a folder (`Query.Collection`, the sort key `position` for "Your order"), so the search, the other sorts and the drag to reorder work in it; the sort picked in a collection is kept for the session.
- [x] Undo for tag and file operations (0046 §3; board 42).
  - [x] `undo_steps` and `undo_rows` by migration, written by triggers while `undo_now` names the step: one step per action, the rows before and after in the change's transaction; 50 steps or 30 days, kept across a restart, dropped with each new step and by the daily purge.
  - [x] Every action of the owner's is a step: tags by hand, review's answers and new names, the tag manager, notes, a batch's label, duplicate answers, collections and views, renames, new folders, copies, moves and moves to the bin; a copy or move that replaced a file is listed as not undoable.
  - [x] Undo and redo of library rows whole, blocked after a change outside the log; of renames, moves, copies, new folders and moves to the bin file by file, the files left counted with a code (`Files.Restore`, new: the shell's `undelete` on Windows); `UndoAPI` (`Undo`, `Redo`, `History`, `UndoTo`), `undo.changed`.
  - [x] Ctrl+Z, Ctrl+Y and Ctrl+Shift+Z in the tabs' key map, left to a text field; the toasts, the menu entries naming the step, the History tab with "Undo to here"; what can't be undone said in its question (`undo.ts`, `views/stepText.ts`, `views/History.tsx`, `views/menuParts.ts`); removing missing files is listed as a step that can't be undone.
  - [x] The bulk questions of review and the tag manager replaced by Undo (0045 §7, 0034).
- [x] Export and import (0046 §4, §5; board 43): one JSON Lines file per library (`internal/exchange`), written where the owner picks, not beside the images, its last one in `last-export.json`; one collection alone; import as a merge that never overrides, matched by size and MD5 with the roots chosen anew, in two passes after the MD5s are read; the files not found kept for Look again and saved as a text file; a job held by the governor, with Stop, its dialog and pill; one step of undo; Settings › Data, and "Export now" on the damaged banner. "Export this collection" in a collection's menu and "Show history" in Settings › Data wait for boards 40 and 42; choosing among several copies is left to a later version.
  - [x] Done when, the export half: a library exported, its files copied to another tree with other root paths and imported into a new data folder has the same confirmed and rejected tags, notes, collections, views and batch labels on every file (`internal/app/export_test.go`).
- [x] Update path (0046 §6; board 44): `quick_check` of `library.db` in the start-up window after an update or an unclean end (`session.json`, `app.lastVersion`), otherwise in the background a minute after start; no migration of a damaged file; `foreign_key_check` and `quick_check` after a migration; the copy before an update, a new library, open anyway or quit, nothing deleted; "Check the library" in Settings › About and diagnostics; a `thumbs.db` SQLite calls damaged on opening set aside and made again. "Start a new library and import the export" when there is a last export (`LibraryCheckPlan.LastExport`), its import offered once in the new library; `vectors.db` is set aside the same way once phase 4 opens it. The repair from the backup once it exists (phase 7).

To settle first: the items under "Open for the owner" in [0046](adr/0046-phase-3b-views-undo-export-and-update-path.md).

Done when a tagging of 500 files is undone in one step, and the library is restored on another machine from the export: both as automated tests on synthetic files (0046).

### Phase 4: fast models

Settled in [ADR 0047](adr/0047-phase-4-fast-models.md), corrected after an independent review.

Work packages, in this order; after WP1, WP2 to WP10 run in parallel where their inputs are in place:

- [x] WP0 spike: ONNX Runtime from NuGet, its DLLs and headers, the CUDA and cuDNN list, one model through the shim against a reference vector ([phase4-spike.md](phase4-spike.md); the phase 0 checks of [build.md](build.md)).
- [x] WP1 this design fixed in place, and the contracts: `Tagger`, `Embedder`, `ModelInfo`, `Input`, `Vocabulary`, `Licence`, `LabelScores` and the roles in `internal/contracts`, replacing `Describer`; the wire types renamed (`TagReply`, `EmbedReply`); the protocol at version 2 with its schema and goldens; `sqlitedb`'s page size and incremental vacuum, `vectors.db` at 32 KB; `wails3 task portable` that removes nothing.
- [x] WP2 worker inference: the ONNX Runtime shim, `load_runtime`, `load_model` (input types and batch size read from the file, the text half on first use), `embed` and `tag` with an input kind, batching, the resized-input cache by bytes, half-precision vectors, exit code 3 on a sticky CUDA error; the CPU runtime and a tiny generated ONNX model in `worker/testdata` for `wails3 task test`.
- [x] WP3 Go worker client and supervisor: `Embed` and `Tag` with 32 model requests in flight beside the 8 thumbnails; replay of the runtime and the models; exits counted per model, the worker without the runtime after three quick exits with it; restarts on request not counted; `IdleAfter` only with no model loaded.
- [x] WP4 tokenizer: `internal/tokenize` over `go-sentencepiece`, held to the golden token IDs; its notices.
- [x] WP5a library store: migrations for `classifier_rules`, `classifier_due`, `role_rules`, `lookalike_dismissed`, `condition_scores`, `name_census`, the models' state columns and labels, the seeded medium tags, the undo triggers; the model and role methods, `DeleteEvidence`, `FilesMatching`, `PutEvidence` without a merge mark for embedding markers; `memlib` and `libtest` in step; the export's role rules and look-alike answers.
- [x] WP5b vector store: `cells`, `neighbours`, `lookalike_groups` and their methods, `GetVectors`, `DeleteModelData`; `vectors.db` opened by the app, with the start-up repair and the sweep giving room back.
- [x] WP6 model manager and downloader: the catalogue (built in; its updates from the project's repository, off while the address is empty, ADR 0047 §16), downloads through the models' part file with resume and the proxy, licences accepted, states and progress in the models' rows, the known-answer check at install, the models folder and its move with the worker stopped, the pack offered only to a supported card and driver.
- [x] WP7 governor: holds per class of work, `GPUUsage` from NVML, Windows' GPU counters or the whole card, our WebView2 processes left out, the program list, set hours, run now, pause for an hour, the card freed at once (`FreeCard` and `ModelBusy` wait for the supervisor of WP3, the overrides for the pill of WP11).
- [x] WP8 scheduler and merge: the registry, the worker runners, the backlog's lazy jobs, order and progress, the new-file claim waited for; evidence as label indexes; the merge per model with trust from the catalogue and per rule kind, only models in a role counted, the version following the trust; the census and the 20-file gate before review items.
- [x] WP9 classifier: phrase, centroid and linear rules; the medium softmax; condition scores for the photo tagger; the starting numbers from generated data. `internal/classify` (pure, with `classtest`), its evidence `tag_scores` by tag ID, and the job `internal/app/classify.go` (due tags, new vectors, "Find images for this tag"); wiring it to the active embedder and the governor is the scheduler's (WP8).
- [x] The medium AI-generated (the owner's choice, ADR 0013): seeded with its phrase "an AI-generated image" by its own migration, so existing libraries get it and every medium is scored again; `memlib` and `libtest` in step; `classtest` holds it as a look-alike of illustration; `medium:AI-generated` in search.
- [x] Taught media stay in the softmax: a medium's example rule is its phrase's logit adjusted by the examples, fitted in the media's softmax against the other media's phrases, the background split by the phrases rather than taken as negatives (0047 §8); `classtest` holds photo and AI-generated taught; a migration makes every medium due once.
- [x] WP10 find similar and look-alike groups: the plain scan, the vectors loaded on first use, cells, neighbours, mutual pairs, Tighter and Looser, the owner's answers. Each group names its model and the τ it was made at; an opened group gives each file's cosine to the medoid, whether the pair is mutual, and why it is there (`named`, `mutual`, `split`), worked out from the vectors and that group's lists. `TagAPI.AddMany` puts several tags on files as one step of undo; its label keeps the first two tags' names.
- [x] Board 64, why look-alikes look alike: under a group's heading the model, how alike (the mean, the lowest and the highest) and the bar it joined at, "split" for a group split from a larger one (also in the list); each file captioned with its likeness to the named file and its reason in words (Names the group, Close to it, Through others, From a split group), the whole sentence as its tooltip; "Why it is here" from the file's menu or I; the files most or least alike first; "Tags for all" taking several tags as chips, a new name by New tag, Tag all as one `AddMany` (`lookalikes.ts`, `views/LookalikeGroup.tsx`, `views/lookalikeText.ts`).
- [ ] WP11 UI per agreed board: the boards of ADR 0047 §14, each drawn and agreed first.
  - [x] WP11b, screens part 2: the pill's and the queue's phase 4 states with the backlog per model and its estimate (board 6); Settings › Background work's graphics card, program list, modes, set hours and Run now, wired to the governor (board 7); the photo tagger's folder rule in the folder menus, its note in the tree and "Taggers on this file" (board 48); suggestions from PixAI, JoyTag and the classifier named by model, the series proposed with a character and the 20-file waiting count (boards 4 and 39); "Find images for this tag" as a tab (board 27); the tag manager's "Scored" column and panel (board 38).
  - [x] The comparison of the taggers (board 47) runs: `TagService.CompareTaggers`, `CancelComparison`, `ComparisonState`, `ComparisonReport` and `compare.progress`; the seeded sample of up to 2,000 answered files (`FilesAnswered`, `internal/tagcompare`), both taggers through the worker runner in batches, held and cancellable, merged alone in memory with nothing written, right, wrong and found per kind, the groups opened as a view, the report in `tagger-comparison.json`; Keep, and Make the default through `Select` (ADR 0047 §3). `modelrig answer` stands in for the owner's answers on a scratch library.
  - [x] The Queue with every kind of background work (board 6, [0048](adr/0048-one-line-per-kind-of-background-work.md)): the Go side built (a line per kind and per model, held and paused, what each waits for, Recent activity, the last finish kept, failures by step); the screen with the lines in their five groups, Upkeep folded, "N failed" filtering the failures, Recent activity and the comparison of the taggers as work started elsewhere.
    - [ ] The merge's line says what it does now ("fromModel": the folder whose suggestions it updates) and counts the new suggestions of each pass; both need a read the merge does not make yet.
    - [ ] The folder scans' "files found" counts the files the watch adds after the walk, not only those of the walk.
- [ ] WP12 real integration: the real models through the real worker on the owner's card, the known-answer checks with `REFLIB_TEST_MODELS`, the done-when. The functional part is done ([phase4-integration.md](phase4-integration.md)): the pack and the three models installed and checked through the manager, the backlog run to its end on a generated library, the worker killed mid-batch, a damaged pack refused, the governor's hold freeing the card, and the bugs it found fixed. Still the owner's: the measurement of the done-when (no dropped frame in a game, find similar under 200 ms; ADR 0039) and running the comparison of PixAI and WD on the owner's tags (built, board 47).

What phase 4 delivers:

- [ ] Model manager: catalogue, downloader, GPU pack, per-role selection; each licence shown and accepted before download, and listed in About › Licences under "Downloaded models and runtime".
- [ ] The models folder: `models` next to the app by default, changeable in Settings; a move by rename on one drive, by copy and check to another, the old copies to the recycle bin only while deleting is allowed; a read-only or full drive handled.
- [ ] The tagger and embedder interfaces in `internal/contracts` (`Tagger`, `Embedder`, `ModelInfo`, `Input`), a registry from the catalogue and the roles, one worker runner for every ONNX tagger and embedder; fakes and conformance tests. Roles keyed by file kind; a role's `when` condition and the folder rules of `role_rules`.
- [ ] Models: SigLIP 2 So400m/16 at 384 (fp16, onnx-community); PixAI v0.9 as the default tagger, WD EVA02-Large v3 in the catalogue; JoyTag on the files whose medium is photo.
- [ ] The governor, full version: holds per class of work; GPU use by other programs (NVML, else Windows' GPU counters, else the whole card while the worker is idle), the program list, set hours, run now, pause for an hour; the card freed at once when heavy work is held; set hours and run now configurable in Settings.
- [ ] Worker: the ONNX Runtime shim, `load_runtime`, `load_model`, `unload_model`, `embed` and `tag` with an input kind (protocol version 2), batching, half-precision vectors; the supervisor replays the runtime and the models after a restart, and counts exits per model.
- [ ] The known-answer check per model, at install in the app and in the tests, on fixed images made in Go; model states in the models' rows.
- [ ] The tokenizer in Go (`go-sentencepiece`), held to golden token IDs; `embed` of text for descriptions and category phrases.
- [x] `vectors.db` store and schema ([ADR 0031](adr/0031-stores-for-thumbnails-and-vectors.md)); nothing writes to it yet. 32 KB pages and incremental vacuum, set by `sqlitedb` on opening (WP1).
- [ ] "Find similar": a plain scan over the vectors in memory, loaded on first use.
- [ ] The classifier ([ADR 0044](adr/0044-the-classifier-learns-rules-not-models.md), [diagram](diagrams/classifier.svg)): a rule per tag from its confirmed and rejected images, fitted in Go on their stored embeddings: a centroid with cosine similarity, then a linear classifier (logistic regression) once there are enough negatives. The embedding model is never trained.
- [ ] Rules stored in `library.db` per tag and embedding model (`classifier_rules`, `classifier_due`); a confirm or reject in review, or a tag added or taken off by hand, refits the tag's rule in the background.
- [ ] Scoring every stored embedding against each rule as a background job, written as evidence of the producer `classifier` (rank 5). Categories (medium, exactly one; subject, several) and character suggestions come from it.
- [ ] Zero-shot rules from the describing phrases of categories and tags, through SigLIP's own scale and bias, replaced by the examples once there are enough.
- [ ] The classifier's starting numbers from generated data (5 positives, 5 negatives, a probability of 0.5); checked on the owner's tags only when the owner allows.
- [ ] "Find images like these": the centroid of a selection's embeddings against the vectors.
- [ ] Switching the embedding model refits every rule from the confirmed and rejected tags after the re-embed.
- [ ] Tags matched by their description ([0036](adr/0036-tags-with-a-description-matched-on-demand.md)), on embeddings alone: "Find images for this tag" as a ranked tab, "Suggest tags" as the classifier's scoring at the front of the queue (board 27); the producer `matcher` waits for Qwen in phase 5.
- [ ] Look-alike groups: cells, nearest neighbours and mutual pairs, incremental as files arrive; stored in `vectors.db`, the owner's answers in `library.db`.
- [ ] The tagger's names through the merge: namespaces, thresholds and trust from the catalogue entry; evidence as label indexes (about 130 MB at 150,000 files); unknown general names in review once on 20 files, gated before review items are written.
- [ ] The colour palette of an image in the viewer: moved to phase 4e with search by colour ([0057](adr/0057-colour-palette-and-search-by-colour.md)).
- [ ] Taggers and embedders for kinds other than images stay out until phase 6.

Boards, drawn and agreed with the owner: the model manager (board 9); the models folder in Settings (board 45); the GPU pack and its licences (board 46); find similar (board 25); look-alike groups (board 11); the pause settings and the status pill (boards 6 and 7); review's new suggestions (boards 4 and 39); tags with a description (board 27); the tag manager's scoring (board 38); About › Licences (board 17); the comparison of taggers (board 47); the photo tagger's folder rule (board 48). New design-system components for them: DownloadRow and LicenceBlock.

Not in phase 4: search by a sentence, which comes in phase 4d ([0055](adr/0055-find-similar-from-anywhere.md)).

Done when the whole library is embedded and tagged in the background without a dropped frame in a game running at the same time, "find similar" answers in under 200 ms, and each model family passes its known-answer test.

### Phase 4b: tag identity

Settled in [ADR 0049](adr/0049-tag-identity-aliases-and-relations.md), from the owner's report that artists showed as other names of the characters they drew ([analysis](tagging-analysis.md)). It follows phase 4 and needs its merge, census and taggers; phase 5 maps hashtags and site tags through other names, so it comes after this. Boards 4, 24, 26, 32, 38, 39 and 43 are redrawn for it, agreed with the owner; the design system gains the Chip's kind, warning mark and menu, and RelationList (35 components).

Work packages, in this order; WP2 to WP5 run in parallel once WP1 is in:

- [x] WP0 the boards agreed with the owner, and the design-system additions published with the canvas.
- [x] WP1 contracts and store: the kinds `person` and `meta`; `Tag.Series []TagID` for `Tag.Parent`; the migration `tag_identity` (`character_series` filled from `parent_id`, the aliases' origin, site and `checked_at`, `review_items.kind_source`, `name_kinds`); `PutAlias` refusing a taken text (`ErrAliasTaken`), `SetSeries`, `Series`, `Characters`, `CheckAlias`, `Related`, `PutNameKinds`, `NameKinds`, each in `sqlitelib` and `memlib` with `libtest`; the undo log's tables; the export's series as a list, the old `parent` still read.
- [x] WP2 sources (`sources.readerVersion` 3): `uploader` and `owner` no longer the artist; the person fields and IPTC's person shown; `tag_string_meta` and `meta:` as meta, `cosplayer:`, `model:` and `person:` as person; gallery-dl's pixiv `user` with its account proposed; pixiv's translated pairs; the account role per site in `sites.json`, Twitter/X at trust 0.7; Danbooru's `drawn_by_a_and_b` split when both are known artists. Each name carries its kind, stated or guessed with the rule, where it came from, an account's site, the name it is another name of and a translated pair (`RawTag`, and `SourceClaim.Names`, which the merge reads instead of `Artist`); the known artists are the library's artist tags and their other names, read once a pass; the people shown from `metadata.PersonsShown`.
- [x] WP3 merge version 2 and the census: `Lookup` by kind family; a bare name in two kinds and an other name under suspicion capped at Not sure; medium the only single-valued kind; a character's series proposed, several from PixAI's map; the stated or guessed kind with its reason on New names; `merge.Lost`; the census filling `name_kinds`; the golden cases of ADR 0049 §12 (Shenhe by five artists, a collaboration, the old wrong alias, a cosplay photo, a crossover).
- [x] WP4 the kind prefixes: one table in `internal/search` (`TagKind`), search's new keys `person:`, `medium:`, `subject:`, `general:`, `meta:` and `copyright:`; `TagAPI.Complete` and `TagAPI.AddNew` reading the prefix; an unknown prefix as text.
- [x] WP5 the services: Review's `CreateTags` (never an existing tag, `KeepKey`, series), `MapName`'s refusal, the group fields, Check again and `Recheck`; the tag manager's `AddAlias` refusals, `Merge` within a kind, `SetSeries` with several, `SplitAlias`, `AliasesToCheck`, `KeepAlias`, `Related`; `tagalike`'s pairs across kinds; the import's skipped other names, counted and listed.
- [x] WP6 the UI per agreed board: the New name panel, Check again and medium-only conflicts (board 4); the viewer's tags grouped by kind and the tag field's prefix (boards 24, 26, 39); the tag's panel with other names, series and relations, Other names to check and the duplicates' answers (boards 32, 38); the import's skipped names (board 43); the Chip's additions and RelationList in `frontend/src/ui`, with their tests.
- [x] WP7 the documents: ADRs 0010, 0012, 0013, 0034, 0045, 0046 and 0047 edited in place, and 0049 to what was built; the data model above, the description pipeline and tags-by-hand diagrams in step.
- [x] After it, from the owner's list: "New tag" in the tag manager, "Merge into" a name no tag has as a rename keeping the old name, "Another name for…" a new tag, and "Merge or other name?" explained (board 49, `TagAPI.Create`, `TagAPI.RenameKeeping`, `ReviewAPI.MapToNewTag`); "Tags in this view" with suggested tags, two counts and a filter on confirmed or suggested (board 53, `CountTagUsesIn`, `Filter.SuggestedTags`, [0034](adr/0034-tags-added-by-hand.md)).

Done when a library with an artist wrongly kept as Shenhe's other name stops suggesting Shenhe on that artist's files as soon as it is merged again, the owner repairs it in one undo step, five artists drawing Shenhe show as her "Drawn by", and a cosplay photo carries a person, the character, its series and the photographer: all as automated tests on synthetic files.

### Across phases: one gateway for file operations

Settled in [ADR 0050](adr/0050-one-gateway-for-file-operations.md), from the owner's wish that every operation on the drive go through one interface and be recorded ([inventory](file-gateway-inventory.md)). Each step is merged on its own, the app behaving as before:

- [x] 1. `contracts.Files` (with `Entry`, `ReadFile`, `NewFile`, `Actor`), implemented in `internal/platform` from the code it had; `Platform` keeps the machine; `CreateNew` makes its part with `CREATE_NEW` under a name new for each call and renames or drops it by its handle; `platform.FakeFiles` in memory, recording each call with its actor; the suite `platform/filestest` run against the disk and the fake; callers switched, the actor `unknown`.
- [x] 2. `internal/audit`: the file log `logs/files.jsonl` (begin before every change and the change refused when it cannot be written, end after; `seq` over restarts; a root line per library folder per file; rotation at 10 MB, ten kept), the decorator `audit.Wrap`, reads off by default with Counted and Every read behind the setting `fileLog` (no row in the settings until its board); the shell wraps `Files` once (`gateway.go`).
- [x] 3. The changes that went around: new folders in the transfer, New folder and undo through `MakeDir` (undo's chain of missing folders one at a time); the export and "Save the list" through `CreateNew`, so a file there is never emptied or replaced and a failure leaves nothing (the export's file lines are gathered in a scratch in the data folder); the part file moved to `internal/models`, the models' own; the linter's rules for changes (`forbidigo` with `analyze-types`) and `depguard` for `x/sys/windows` and `go-ole`, with the exclusions of ADR 0050 §7.
- [x] 4. Actors: every UI service makes one where the call arrives (`contracts.Acting`, the `By…` names), every job one per pass, the transfer's run and the work an action hands on carry it; a change without one is `unknown` and said in `reflib.log`; the `step` line when a step of files is stored and when undo turns one; both fakes refuse a call without an actor (`platform.ErrNoActor`). Also: `writeReplace` refuses a path outside the data folder (the session and the last export go through it too), and the export's scratches left by a crash are removed at the start.
- [x] 5. Reads through `Files`, the settings' row (drawn first), the linter's rules for reads and `exec`: the scanner, the watches, the sources, the hasher, the transfer's plan, the delete's and undo's checks, the export's name check, the import's file, the screens' checks and the worker's hand-overs read through `Files` (`Entry.Target` for links); counted reads are tallied per caller; the linter's rules for reads and `exec` are on. The row Settings › Files › "File log" (boards 7 and 56): Reads with Off, Counted and Every read, the warning while every read is on, the path, size and older files, "Show in Explorer" (first "Show the file log") selecting `files.jsonl`; the danger banner across the app while the log cannot be written (`filelog.state`), and `audit_unwritten` on a refused change.
- [x] 6. Import from a folder and explode ([ADR 0052](adr/0052-import-from-a-folder-and-copy-from-subfolders.md)), boards 54 and 55 agreed with the owner: the transfer engine takes a `Kind`, folders made first, the answer for taken names chosen ahead, files held between them and told as they land; "Copy files from subfolders here…" on a folder's tile, its row in the tree and the open folder (`FileOpsAPI.CopyUpPlan`, `CopyUp`); "Import a folder here…" there on a library folder, and "Import from a folder…" in Settings › Data (`FolderImportAPI`): the look, Ask me once, the preview with every subfolder name and its menu, the copy as a transfer tagging each file as it lands, the result, the files skipped with "Add the tags to these too", and the question before its undo.
- [x] 7. Reading the file log, data first: `audit.Log.Entries` reads `files.jsonl` and the older files newest first, joins each `begin` with its `end` (an end line names its begin's `seq` in `begin`; older end lines by what they name) and each action's lines with the undo step of its `step` line, and filters by op, result, `by`, job, undo step, a time range and a part of a path, paged by `before` and a limit; `audit.Log.Summary` counts a range of days per op and per result in one pass. A reader holds no lock of the writer's; a rotation waits for the one file it reads, and a last line still being written is left out. `FileLogAPI.Entries` and `FileLogAPI.Summary(from, to)`, a day or a range of local days (board 62).
- [x] 8. The File log tab (board 62, item 14): a tab of its own beside History (`tabs.ts`, `filelogview.ts`, `views/FileLog*.tsx`), opened from Settings › Files ("Open the file log"; "Show in Explorer" stays) and from a step's menu in History ("Show in the file log", narrowed to the step over all the log keeps). It opens on today, newest first, 200 entries a page with "Show 200 older"; the arrows step a day or a whole range, the Day menu offers the last four days, the last 7 or 30 days, all the log keeps and "Choose days…" in a popover; the filters What (every change, each kind, written, reads, everything), Result (any, each, anything but done), By (each caller, the folder scans and the watching together) and a part of a path, Clear the filters leaving the day; the days' summary by what was done and by how it ended, Show setting the Result filter. A `VirtualGrid` of `ListRow`s with `tone`: failed and refused a danger bar, stopped and unfinished a warn bar, the result in words in the same tone; times to the second. The chosen entry at the right: every field in words, the error's code in brackets, the time to the millisecond, the job, and its links (its step in History, the file in Explorer, only its action's entries, the last two by the undo step and hidden without one). It does not follow the log live. Go: `FileLogQuery` takes a kind and lists of ops, results and callers; `FileLogEntry.running` for an unfinished change of this run; `FileLogAPI.RevealEntry(seq)` shows where the file is now, the folder of one sent to the recycle bin or gone since; `filelog.reading` tells how many log files a read has read, for the bar shown after half a second.

### Across phases: sorting and finding in lists, duplicates one copy at a time

From the owner's list of 2026-12-01; boards 50 and 51 agreed with the owner.

- [x] Board 50: sortable headings and a find with filters on the tag manager's tags and possible duplicates, Review and Duplicates, built once (`frontend/src/listview.ts`, `views/ListFind.tsx`): a first press sorts names A to Z and counts most first, again turns the order; grouped lists sort within their groups; Ctrl K to the find; Tab, Up, Down, Home and End over the rows, Enter opens a row; "Clear the find" when nothing matches; the row chosen stays while it is listed. Each list keeps its sort and filters, not the find, in the settings (`SettingsAPI.SaveList`). The tags and the pairs are sorted and found over the rows the tag manager has loaded; Review (`ReviewAPI.Groups` with a `ReviewQuery`: find, kind, site, found from, sort; site and found from in SQL) and Duplicates (`DuplicateGroups` with a `DuplicateQuery`: find, the same file or picture, a library folder, sort) in Go, with one read of the files and of their tags.
- [x] Board 51: Keep, To the bin and Not a duplicate on each copy of a duplicate group (`KeepCopy`, `UnkeepCopy`, `NotADuplicate`, and `RemoveDuplicates` with one copy), each one step of undo, the whole-group move too; the answers remembered per pair (ADR 0043), no migration; a copy binned stays greyed until the group is left; the keys Left, Right, K, Delete, N, Up and Down.

### Across phases: an import's result kept

- [x] Data only (its board not drawn yet): each import from a folder keeps its `FolderImportResult` in `library.db`'s `import_results` with the step of undo it made, removed with the step when it is pruned or dropped from the redo line (the foreign key; `memlib` with the step); "Add the tags to these too" writes it again. `StepDTO.HasResult`, `FolderImportAPI.Result(step)` ([ADR 0052](adr/0052-import-from-a-folder-and-copy-from-subfolders.md) §4).
- [x] Board 63: "Show the result" on an import's History row while its result is kept (the heading's primary button ahead of "Undo to here", Enter, first in the row's menu, a double-click), on its toast after Undo, and on the pill "Import done" once the toast has gone; the state says "Done · result kept". One dialog (`views/ImportResult.tsx`) for the import that ran last and a result read again (`folderimport.ts`: `kept`, `showKept`, `keptView`): when and from where, the counts, the first 16 pictures of the folder as it is now with how many it holds (a double-click opens the look-only viewer); undone, it says so with no pictures and offers "Redo the import" while Ctrl+Y would do it. The result kept also holds `from` and `library`.

### Across phases: counts held, counted again in the background

Settled in [ADR 0051](adr/0051-keep-the-last-count-recount-in-the-background.md), from the Go review and the owner's report that saving in Review was slow and the sidebar lagged during a merge. Each step is merged on its own:

- [x] 1. The marks: every write of the library tells the areas it changed after it commits (`contracts.Area`, `ChangeStore`, `internal/library/changes`); the table of writes, the reflection walk, the seeded writes and the failed writes in `libtest`.
- [x] 2. The count service (`internal/app/counts.go`, `countheld.go`) with the review counts: `counts.changed` in place of `review.count`, the answers' sequence, the review screen's own numbers (`reviewcounts.ts`).
- [x] 3. The sites and the tag list's uses held; the sidebar's sites from `counts.changed`; `tags.changed` reads the vocabulary only on `reset`.
- [x] 4. Tags in this view for the plain views read last, and the tag manager's suggested uses (`countsview.go`); the tag manager follows `counts.changed`.

### Across phases: background work the owner tunes

From the owner's list of 2026-12-01 (item 11), settled in [ADR 0021](adr/0021-activity-aware-background-work.md) ("The owner's pauses", "Limits"):

- [x] The data: the governor's limits as the setting `backgroundLimits` (quiet period, others' GPU and encoder use, the quiet use, the window, the run-now limit, the card's headroom), each between bounds checked in Go, with Reset, followed at once (`app/limits.go`, `SettingsAPI.BackgroundLimits`, `SetBackgroundLimits`, `ResetBackgroundLimits`); `Pause(kind)` and `Resume(kind)` per kind, the backlog keeping the kinds paused and every job asking `HeldFor` its kind (`app/backlogkinds.go`), `BackgroundState.PausedKinds`; `JobAPI.ResumeNow(kind, overrideHolds)`, which ends the kind's pause and a timed pause and nothing more, with all work past a full-screen program and the battery when the owner confirms, ending at the run-now limit (`BackgroundState.OverrideHolds`); `JobAPI.RunNowPastHolds`, Run now past them after the same question.
- [x] For the cards of board 61: `JobStatus.SinceMs`, when a line entered its held, paused or waiting state, kept by the board while the state and its reason last ([ADR 0048](adr/0048-one-line-per-kind-of-background-work.md)).
- [x] The screens (board 61): the Queue redrawn with one `JobCard` per kind of work in board 6's groups, three to a row, in one status style (working, waiting, held, paused by you, stopped, up to date) with "since" from `sinceMs`; Pause on each card of a kind with a pause of its own, the models' one pause on their heading, "Resume now" on a paused card and "Run now" on a held one; the summary strip with the first reason, Pause all (an hour, until you resume) and four facts from `BackgroundState`; the question before "Resume now" or "Run now" overrides the battery or a full-screen program, saying all background work runs past it until the run-now limit; the pill's new states (Run now on battery, the override, the kinds paused); Settings › Background work › Limits with the seven limits, their defaults and ranges, a value out of range refused, and "Back to the defaults" (`ui/JobCard.tsx`, `queuelines.ts`, `limits.ts`, `resumenow.ts`, `views/QueueLines.tsx`, `QueueFacts.tsx`, `ResumeAsk.tsx`, `LimitsSettings.tsx`).

### Across phases: which tags show where

From the owner's items 3 and 8 of 2026-12-01 ([next phase](next-phase.md), part 2); the data first, the boards in design round A.

- [x] Which files a tag is for ([ADR 0053](adr/0053-a-tag-says-which-files-it-is-for.md)): `tags.media` (any, image, video), `TagAPI.SetMedia` as one step of undo, `TagDTO.Media`; the merge drops a tag on a file of the other kind; the export and import carry it.
- [x] Which tags show where ([ADR 0054](adr/0054-which-tags-show-where.md)): the settings `tagDisplay` (per kind: sidebar, tiles, viewer) and `sidebarTags` in `SettingsDTO`, checked in Go (`internal/app/tagdisplay.go`), `SaveSidebarTags`; the defaults keep what was shown before; one choice per kind for the sidebar, All, Pinned only or Off, an old stored switch read as All or Pinned only (round A, phase 4c). `FileRow.Suggested` (`SuggestedTagsOf`) carries a file's suggested tags to the tiles.
- [x] "Applies to" in the tag manager (a choice in the panel, a sortable column blank for any) and the tag's menu (a submenu); a tag for one kind put on the other by hand asks first (board 59).
- [x] The screens that read them (board 59): Settings › Tags, one row per kind and the pinned tags; the sidebar's pinned tags first, a kind set to Pinned only under its heading with its pinned tags alone, the kinds set to Off named on one folded line, a menu per kind and "Choose tags" with each kind's choice; tags under the tiles as chips; the viewer hides the suggestions of a kind shown confirmed only (`frontend/src/tagdisplay.ts`).
- [x] The medium filter and badge (item 2, board 58 variant A): `medium:photo`, `medium:art` (illustration, sketch, 3D render, pixel art), `medium:ai`, `medium:screenshot` or `medium:<tag>` in search (`search.MediumGroups`), read by the medium confirmed or, while none is, suggested (`Query.Media`, `Query.NoMedia`); `Library.CountMediaIn` and `TagAPI.MediaInView` count each group and art tag in the open folder; the sidebar's Medium section filters as a chip in the search field, Ctrl and a click adds a second group; the `MediumBadge` top right on the tiles as Settings › Tags sets the medium kind (`frontend/src/medium.ts`). The viewer panel's badge waits for the viewer's own round.

### Across phases: the viewer over a screen's own list

From the owner's item 9 of 2026-12-01 ([next phase](next-phase.md), part 4), board 57.

- [x] The viewer's state split from the browser's: it walks a list (the files, the screen it came from, what happens on closing) in a mode, full or look-only (`frontend/src/viewer.ts`). The browser gives its folder's files, as before; Review, Duplicates, Look-alikes, Find similar, Batches and an import's result give theirs (`frontend/src/looks.ts`): a double-click, or Enter where the screen has a cursor, opens the look-only viewer over that screen, with no folder tab. It hides tag editing, collections, the note and the suggestions; Review keeps its group's item and the tick (Space). Back and Escape return with the file ended on chosen; "Open in its folder" leaves for the full viewer.
- [x] The rows of the Batches tab show the batch's first four pictures: `BatchDTO.Pictures` from `Library.BatchPictures`, read with each page; the import's result shows the first pictures of the folder it made.

### Across phases: where a suggestion came from

From the owner's item 12 of 2026-12-01 ([next phase](next-phase.md), part 4), board 60.

- [x] Each suggestion in Review (the file panel's items, the group's "Found from" line) and in the viewer (Suggested and Not sure, a tagger's new name, the look-only viewer's Review item) is followed by a SourceChip per source, one source once, with its own score and its Why line as the tooltip; three at most where a click opens Why, the rest behind "N more" (`frontend/src/views/sourceText.ts`, `SourceChips.tsx`).
- [x] Review's "Found from" lists the sources without a model, a line per tagger the merge counts (`ReviewService.Sources`) and the image model's description and your examples apart: `ReviewQuery.From` takes `tagger:<model>`, `description` and `examples`, and the store keeps a tagger's files by its evidence's model, and the classifier's by the rule whose evidence scores the group's tag (`ReviewFilter.Models`, `Rules`).

### Phase 4c: hardening

The implementation plan, by day, with the causes found in the code: [phase-4c.md](phase-4c.md).

The owner's rule of 2026-12-01: what is built is made solid before new features. The round of `next-phase.md` (items A4 to A7 and the data race) is finished by the session building it; this phase runs beside and after it.

- [ ] The owner's list of what fails, is slow or feels unfinished in daily use, each item checked and fixed or planned.
  - The sidebar's tags (reported 2026-12-01): the owner wants to choose exactly which tags show, not only kinds. Today a kind is shown or hidden as a whole and tags can be pinned to the top ([0054](adr/0054-which-tags-show-where.md)), but the rest of the kind still shows. To decide with the owner: "show only the pinned tags" per kind, or a hide per tag. A board first.
  - The sidebar's layout (reported 2026-12-01, with a screenshot): it is not visible which section a row belongs to. Section headings, indents and spacing redrawn on the board from Heading and SidebarRow, then built.
  - [x] Larger tiles (asked 2026-12-01, board 66 agreed 2026-12-02): six sizes, 120, 168, 240, 320, 480 and 640 pixels (`frontend/src/tilesize.ts`), each tile four thirds as wide, as many as fit in a row, centred (agreed 2026-12-02); the design system's Slider "Size" in the toolbar after View, in Grid only, saying the size; Ctrl+ and Ctrl- in every tab with a grid of pictures; one size for the browser, Review, Duplicates, Look-alikes, Find similar and the import's result, kept between starts (`SettingsService.SaveTileSize`); a saved view still sets the size it was saved with. At 480 and 640 the large thumbnail ([0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)) is stretched up to 1.67 times; no new size.
  - Review's suggested tags (reported 2026-12-01): the number of images keeps changing while the owner scrolls and selects; a double-click on an image resets the whole view; the number changes at random and the tiles are drawn again. Suspects to check first: the background recount of ADR 0051 (`counts.changed`) or a merge pass reloading the list under the owner, and the look-only viewer (board 57) replacing the screen's state instead of opening over it. The list must hold still while the owner works: new or gone items are shown as a notice, not by moving the grid.
- [ ] The data race between `JobBoard.send` and `Core.UseEvents`, and the flaky `TestRequestsForOneThumbnailShareOneCall` (with the round above); `go test -race` run on Windows where the toolchain allows, not only in WSL.
- [ ] The Go review's remaining proposals on counts, duplicates and look-alikes ([measured-targets.md](measured-targets.md)): each confirmed still open or closed.
- [x] Failure paths checked against the code: a corrupt or truncated file of every read format, the worker killed mid-batch, the app killed during a write of each database, a full or read-only disk, a library folder that goes away. Each ends in a stated state, never a lost or half-written row: each case with its test or reason in [phase-4c.md](phase-4c.md#failure-paths-what-the-code-does). Fixed on the way: a probe marked read before its metadata was kept; jobs of an unplugged drive failing for good (`JobQueue.Postpone`); a model's job stopped by the worker kept the reason `failed`; the flaky `TestMoveKeepsTheRowAndItsNote`.
  - [x] Left, then built: every copy, and a move to another drive, writes to a `.reflib-part` name and renames it at the end, so a kill never leaves a file cut short under its final name, and a part left is kept and logged, never removed ([0033](adr/0033-deleting-is-an-option-with-guards.md)); an import's copies are kept in library.db with their tags until their folder is tagged (`import_taggings`), and those a kill left are tagged at the next start (`Core.TagLeftCopies`, [0052](adr/0052-import-from-a-folder-and-copy-from-subfolders.md) §3).
- The scheduled backup of `library.db` moved to phase 8 by the owner on 2026-12-02.
- [ ] The Queue's leftovers: the merge's line says what it updates and counts its new suggestions; folder scans count the files the watch adds.
- [ ] The medium AI-generated: whether such images still skip the photo tagger unless confirmed photo, and the older general or meta tag `ai-generated` with the same name; settled with the owner.
- [x] The downloader left over from gallery-dl removed: `contracts.Fetcher`, `contracts.Settings` with the downloader's settings, `RuntimeManifest`, the jobs `enrich` and `capture`, `api.CaptureAPI` and the event `capture.progress` ([0032](adr/0032-no-reverse-lookup.md)). The sidecar reader keeps reading gallery-dl's `.json` files.
- [ ] Find similar and look-alike groups seen working end to end on the owner's machine: SigLIP 2 downloaded through the fixed downloader, the library embedded, the results looked at. The download used to get stuck, so the owner may never have seen them.
- [ ] The diagrams brought in step ([architecture](diagrams/architecture.svg), [dependencies](diagrams/dependencies.svg), [pipeline](diagrams/pipeline.svg) and the diagram page): gallery-dl taken out, the caption server shown as the local `llama-server` of phase 5; the diagram artifact published again.
- [ ] Left by the round of `next-phase.md` (built and merged at `0a8a28a`; details in its parts 2, 4, 6 and 7):
  - Seen in the running app with the models installed: the look-alike tab's "why" and Tag all (board 64), the source chips and the "Found from" lines per model (board 60), and the file log tab for moves and trashes (board 62).
  - [x] Found by the final sweep, drawn on board 69 and built 2026-12-02 (`fix/sweep`): each moved onto its system component; boards 8 and 51 moved off the aliases too, and `SectionLabel`, `GroupHeader` and `StatusPill` left the design system (39 components). They were: panel titles drawn as 13px strong spans that match no Heading level (Review, Tags, Duplicates, a tag pair, the Settings and Batches bars, model cards, join help, keyboard help); the sort panel behind "More" a hand-made popover and the keyboard help a hand-made dialog; "Add a program" in Settings › Background work opening its Menu by hand instead of a MenuButton; the details view's renaming row copying ListRow; 39 boards still using SectionLabel, GroupHeader and StatusPill instead of Heading and Status.
  - Known limits: the per-tagger "Found from" filter works per file, not per tag; "Found from" lines show no counts; the Medium section's counts are not cached (timed on the 150k library only on request); the file log has no index, so a deep page can read all ten files (about 1 s); "Show only this action's entries" only for entries with an undo step (Go has no action filter). An import's result showing its folder as it is now is agreed, not a limit.
- [x] Review findings 9 and 23 (board 67, GridTile `gone`): every tab has its close button, hidden but keeping its room unless the tab is active, hovered or focused, Tab reaching it after the tab's name, and a middle click closes any tab, the active one too (decided 2026-12-02); a gone file is a tile state of its own, grey under a veil with a dashed edge and where it went, in place of "cut" or "error": a copy in the recycle bin in Duplicates (the card no longer dimmed twice), a file missing from a collection, a file not found, and every file of a library folder not connected (no words; the banner says it).
- [ ] Phase 0's unticked checks: the outdated closed, the real ones kept with a reason.
- [ ] The open findings of [review.md](review.md), checked against the code on 2026-12-01 (each with its verdict there): a table component for the hand-laid tables and rows (18); the viewer board that still draws Flip and Grey as one exclusive control (24, the board only); the browser boards' toolbars against the one built `Toolbar` (10, the boards only); the design system's component pages against the props the code uses (22). Design-system changes first; the A7 sweep of `next-phase.md` overlaps, done together with that session.
  - [ ] The table component (18; board 68, agreed 2026-12-02): `ui/Table.tsx`, one sortable table over ListRows (the arrow and `aria-sort` on the sorted header, numbers at the right, Up, Down, Home, End and Enter, a plain empty state, a sticky header in its own scroll box). Built with the Queue on it: Could not be processed and Recent activity. Next, each in its own branch: Settings (library folders, excluded folders, which tags show), then the tag lists, then the other lists of board 68.
- [ ] Phase 4's list of what it delivers ticked against the code; the items built and only waiting for the owner's measurements say so.
- [ ] The older documents re-read, not only searched (review.md, 16): `build.md`, `worker.md`, `components.md`, `wails.md` and ADRs 0001 to 0018 against the code.
- [ ] Upkeep: the folders under `.claude/worktrees/` that are no longer worktrees removed; `phases.md` and this plan ticked as built.
- [ ] The owner's checks, only when the owner asks ([0039](adr/0039-measuring-performance-on-request.md)): timings on `J:\reflib-perf`, no dropped frame in a game, find similar under 200 ms, PixAI against WD on the owner's tags, memory in the tray, a run on a clean machine.

Done when the owner's list is closed, `-race` passes, and each failure path above has a test or a written reason why not.

### Phase 4d: find similar everywhere, search by a sentence, merging tags

- [ ] Find similar on every screen that shows a picture through one shared action, Review, Duplicates and Batches included ([0055](adr/0055-find-similar-from-anywhere.md)).
- [ ] A Find similar button on the picture tile, on hover and keyboard focus, one design-system component.
- [ ] Search with an image dropped on the app or pasted, not added to the library.
- [ ] Search by a sentence through SigLIP 2's text half, locally.
- [x] A Storage page (asked 2026-12-01; built in phase 4c, 2026-12-02): Settings › Storage after Data and thumbnails, as drawn on board 70 and agreed with the owner. What the library takes on disk in one place: the four facts; the free space of each drive the data folder, the models folder and the library folders are on (`Platform.DriveSpace`), its bar in warn under 10 %; the data folder's items by a stat of each (`library.db` with its journals, the copies before updates, the logs, the files set aside, the folder's settings, the old data folder a move kept); the models folder's packs, models and unfinished downloads; the pictures by library folder and by format from sums in `library.db` (`Library.ExtSpace`), no walk of the disk; and what can be won back. The slow part reads whole databases and fills in when `storage.measured` says it is there: `library.db` by table through SQLite's `dbstat` (`sqlitedb.TableSpace`, `Library.TableSpace`), `thumbs.db` by size (`ThumbStore.Bytes`), `vectors.db` by model, held by a role or not (`VectorStore.ModelBytes`), the exact duplicates beyond one copy. The measurement is kept with its time; "Measure again" (`StorageAPI.MeasureStorage`) is the one new action. Each row has the action that exists today (Clean up now, the data folder, the log folder, the file log, Models and its folder, Duplicates, the old data folder); keeping the newest copy only and removing the large thumbnails stay marked proposed. The scheduled backups' row comes with phase 8. Each list is a `Table`, largest first, sorted by a press on a name, count or size header.
- [ ] Merging several tags into one in the tag manager, as one step of undo ([0047](adr/0047-phase-4-fast-models.md), question 18).

Boards first: the tile trigger, the drop and paste target, the sentence search, the merge of tags.

Done when Find similar starts from a picture on every screen, an outside image finds its look-alikes, and a sentence finds pictures matching it.

### Phase 4e: more formats and colour

- [ ] A research spike written up first ([0056](adr/0056-stand-in-images-for-more-formats.md)): for PSD, Clip Studio Paint (`.clip`) and camera raw including DNG, the embedded preview, its size, how it is read, and the licence of any library.
- [ ] The adapter registry in Go and adapters in the order PSD, `.clip`, camera raw; files that failed before retried once; the stand-in used by thumbnails, the viewer, the probe, the perceptual hash, the taggers and the embeddings.
- [ ] The colour palette per image, from its thumbnail, stored in `library.db`, filled in for existing files by a pausable job with its line in the Queue ([0057](adr/0057-colour-palette-and-search-by-colour.md)).
- [ ] Search by colour: a swatch picker, a hex code and `color:` in the search syntax, "like this image's palette"; the palette in the viewer.
- [ ] Searching inside Japanese and Chinese text: overlapping pairs of characters in the search index ([0045](adr/0045-phase-3-merge-review-and-search.md)).

Boards first: the swatch picker, the viewer's palette, the palette results, and the viewer's note for an embedded preview.

Done when a PSD, a `.clip` and a DNG file get thumbnails, tags and find similar like a JPEG, and a colour search over 150,000 files answers in search's time.

### Phase 5: descriptions

Image descriptions by a local vision-language model, searchable by words and by meaning ([0008](adr/0008-two-tier-image-description.md)). The owner chose the models on 2026-12-01. Nothing leaves the machine: the server runs on a loopback address ([0016](adr/0016-privacy-local-and-remote-producers.md)). Capture by gallery-dl is dropped ([0032](adr/0032-no-reverse-lookup.md)).

- [ ] A spike first: MiniCPM-V 4.6 and Qwen3.5-2B in `llama-server` on the owner's card, seconds per image, memory beside the taggers, the prompt, and their descriptions compared on a sample; the text embedding model chosen (EmbeddingGemma 2 proposed).
- [ ] The models in the catalogue (MiniCPM-V 4.6 the default, Qwen3.5-2B beside it), each licence checked on its card and shown before download; `llama-server` for CUDA downloaded like the GPU pack; its licence in the notices.
- [ ] The app starts and stops `llama-server` on a loopback address, held by the governor like the taggers; an address of the owner's own server as a setting.
- [ ] Descriptions as a background job, newest first, pausable, with its line in the Queue; on demand for a selection; new files described as they arrive.
- [ ] Descriptions in `library.db`, in the search index's `caption` column, in the viewer's panel and in `rl info`.
- [ ] Description vectors in `vectors.db` from the text embedding model in the worker; search by a sentence joins them with SigLIP 2's image vectors.
- [ ] Later in the phase, on the same server: the leftover resolver with a constrained candidate list, and the check of "Suggest tags" ([0036](adr/0036-tags-with-a-description-matched-on-demand.md)) with a count and estimate.

Boards first: the description in the viewer, the models' rows for the server, the Queue line, the search results with both scores.

Done when a new file gets a description within minutes while the owner is not gaming, a sentence finds images by their descriptions that the image vectors alone rank low, and nothing is sent off the machine.

### Phase 6 and later, not planned in detail

- Video: frame extractor, aggregation, per-frame search.
- Documents and text: text extractor, text embedding model, summaries.
- Browser extension for one-click save with metadata.
- HDD tuning for the thumbnail store, after measuring.
- Approximate vector index and in-memory tag bitmaps, past a million files.
- HEIC thumbnails ([0056](adr/0056-stand-in-images-for-more-formats.md)).
- macOS, which would need a GPU path other than CUDA ([0011](adr/0011-windows-first-portable.md)).

### Phase 7: command line and MCP server

After phase 4e ([ADR 0028](adr/0028-command-line-and-mcp-server.md), proposed). It needs phases 3 to 4e; captions appear in `info` once phase 5 is built.

- [ ] First, the app's own name and icon, given by the owner: window, tray, icons, interface text, documents, the program and command names, `REFLIB_*` variables, the user agent, and the default data folder with a safe move or fallback for the existing library. The name is public from here on.

- [ ] `rl.exe`, a console program built from the same core: `ls`, `find`, `info`, `tags`, `similar`, `tag add`, `tag rm`, `status`; `--json` on every command.
- [ ] Reads straight from `library.db`, read-only. Writes through the running app over a local named pipe.
- [ ] `rl mcp`: an MCP server over stdin and stdout doing everything the app does on the library except delete: reading, tags, review answers, collections and views, moving and renaming inside the library through the gateway, with the file log and undo. `rl` and MCP reach library folders only.
- [ ] The "never send" rules MCP honours: folders and tags marked never to appear in an answer, with their place in Settings. Phase 5 sends nothing, so the privacy rules of [0016](adr/0016-privacy-local-and-remote-producers.md) are not built before this phase; it builds the part MCP needs ([0016](adr/0016-privacy-local-and-remote-producers.md)).
- [ ] MCP is off until switched on, honours the "never send" rules, and returns thumbnails only.
- [ ] A documented, versioned JSON shape shared by the UI, the command line and MCP.
- [ ] `rl` starts the app in the tray to write ([0040](adr/0040-the-app-keeps-running-in-the-tray.md)); the tray itself comes in phase 1d.

Earlier phases must keep this possible: queries and DTOs in the core, the search filter syntax parsed in Go, no dependency of the core on a window.

**Done when:** `rl ls -r --tags` on a library folder matches what the browser shows, and an MCP client can search and read files without seeing an excluded one.

### Phase 8: the release

The last phase ([0058](adr/0058-release-installer-updates-and-languages.md)).

- [ ] The Linux build: the worker, libvips and ONNX Runtime with CUDA for Linux, through `cmd/fetchdeps` and `deps.lock.json`; whether Wails v3 on WebKitGTK is good enough, checked first.
- [ ] `internal/platform` for Linux: the trash, folder watching, the tray, file icons, "Show in folder", the download origin from extended attributes, GPU use and game detection, the proxy, the single-instance lock and the socket for `rl`.
- [ ] What assumes Windows outside `internal/platform`: stored paths and drive letters, case-insensitive names, the UI splitting paths on `\` (`frontend/src/actions.ts`), interface text naming Explorer and the recycle bin.
- [ ] A signed Windows installer and a Linux package; uninstall keeps the data folder unless asked.
- [ ] Automatic updates, with the owner's agreement per update.
- [ ] Slovak or Czech as the second interface language: the choice in Settings, the translation, the layouts checked with the longer text, the text outside the web UI (tray menu, system dialogs), and whether the shipped tag and category names (media, subjects) are translated.
- [ ] The grid at 100, 150 and 200% scaling and on several monitors.
- [ ] NVIDIA's terms for fetching CUDA and cuDNN for another user, read.
- [ ] A scheduled backup of `library.db`. Today a copy is made only before a schema change (`internal/sqlitedb/backup.go`, the last few kept), and the start-up window already restores the newest sound copy when the quick check fails (board 44). Missing: copies on a schedule (planned in phase 2, never built), how many are kept, and a restore the owner starts from Settings. Moved here from 4c by the owner on 2026-12-02; the code findings are in [phase-4c.md](phase-4c.md) step 9.
- [ ] `rl restore` over that backup (moved here from phase 7 with the backup).

Done when a clean Windows machine and a clean Linux machine install, update and uninstall the app, keeping the library.

## Not covered by any phase

None blocks use by the owner; each needs a decision before the app is given to anyone else.

| Topic | Position for now |
|---|---|
| Updates | Phase 8. Until then a new build replaces the old one by hand; the databases migrate at start |
| Telemetry | None, ever. The only outbound connections are the model downloads the owner starts |
| Code signing | Phase 8 |
| Uninstall and data removal | Phase 8: the data folder is kept unless asked |
| Accessibility | Keyboard access to everything and readable contrast; screen-reader support is not planned |
| High-density and several monitors | Phase 8 |

## Open questions

| Question | Blocks |
|---|---|
| Are MCP answers recorded in the sent list? There is no sent list until phase 5 | Phase 7 ([0028](adr/0028-command-line-and-mcp-server.md)) |
| On Linux the named pipe for writes is a Unix socket, behind `internal/platform` | Phase 8 |

### Settled

Each is a proposal the owner can overturn.

| Question | Answer |
|---|---|
| The machine | GeForce RTX 3080 Ti (12 GB), Core i7-12700K, 128 GB, five SSDs and two hard disks. The data folder defaults to an SSD |
| Where is the image folder? | Any folder can be marked as a library folder; measurements take a folder as an argument |
| Which pause controls before phase 4? | Automatic pause for a game and on battery, and one pause and resume button |
| When are thumbnails made? | At once for a folder that is opened, library or not; pauses hold only the backlog |
| Is there a Qwen pipeline? | The owner runs Qwen in a local server (llama.cpp, LM Studio, Ollama or similar) behind an OpenAI-style API; the app only calls it and shows whether it answers |
| How are images downloaded today? | Mostly "Save as" in the browser, so the recorded origin is what Windows attaches. A browser extension is acceptable (phase 6) |
| What are "tags from file"? | Metadata inside the image, and a file next to it with the same name (`.json`, `.txt`, `.yaml`); phase 2 |
| Will the app be shared? | Later; nothing may block it: no hard-coded paths, notices kept, settings and data outside the program folder |
| Folder tiles | The count of files directly inside, once listed; no size |
| Which phase gets date groups in the browser? | Phase 1b, built after 1c as board 30 draws them |
| When the window closes | The app keeps running in the tray ([0040](adr/0040-the-app-keeps-running-in-the-tray.md)) |

## Risks

| Risk | Likelihood | Mitigation |
|---|---|---|
| Zig release breaks the worker build | High over time; 0.17 already removed `@cImport` | Pin one release; the C shims keep library headers away from Zig; upgrade deliberately |
| ONNX Runtime has no dependable download source | Unknown | NuGet package as the source; checked in phase 0; the shim isolates the dependency |
| NVIDIA's licences may not allow the app to fetch CUDA and cuDNN for a user | Unknown; irrelevant for personal use | Read both licences before sharing the app; fallback is a user-installed CUDA |
| CUDA, cuDNN and ONNX Runtime version mismatch | Medium | The GPU pack pins all three together; the app refuses a pack that does not match the worker |
| Corrupt files crash native decoders | Certain at 150k files | Worker isolation, requeue with attempt count |
| Model input mismatch degrades results silently | Medium | Known-answer test per model family |
| The tokenizer in Go differs from the reference | Low | `go-sentencepiece` held to golden token IDs; our own reader as the fallback ([0047](adr/0047-phase-4-fast-models.md)) |
| VRAM contention with other GPU work | Medium | Captioning is opt-in and pausable; models unload when idle |
| Language model invents names in the leftover resolver (phase 5) | High if unconstrained | Candidate list only; new names are proposals |
| Wails v3 and Preact 11 are both recent releases | Medium | Exact version pins; the Go core does not import Wails; the shell is thin |
| Scope: this is now a large project | High | Phase 1a is useful alone; every later phase is optional |
