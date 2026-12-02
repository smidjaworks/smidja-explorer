# Reference library: implementation plan

Status: phases 0 to 4b are built or closed; phase 4c's leftovers are open. Next, in this order: 4c, 4d, 4e, 5, 7, 8. What is built is described by its ADRs; this plan keeps what is open.

Companion documents:

- [Architecture decision records](adr/README.md)
- [Phases in brief](phases.md)
- [Build and dependencies](build.md)
- [The Wails part](wails.md): the Go shell and the UI, with the [call surface](../internal/api)
- [The worker](worker.md): everything written in Zig and C
- [Worker protocol](design/protocol.md), with its [schema](design/protocol/schema.json) and [golden transcripts](design/protocol/golden)
- [Failure paths](failure-paths.md): what the code does when something fails under it
- [Measured targets](measured-targets.md), [phase 4 spike](phase4-spike.md), [phase 4 integration](phase4-integration.md)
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
| R5 | A description of every image by a local vision-language model (phase 5) | [0008](adr/0008-two-tier-image-description.md) |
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

A Linux build and a second interface language come with the release (phase 8). What is left for later or not done is under [Not doing, or later](#not-doing-or-later).

## Architecture in brief

Three long-running processes ([diagram](diagrams/architecture.svg)):

| Process | Language | Owns |
|---|---|---|
| `reflib.exe`, the app | Go, with the Preact UI in a webview | UI, the databases, job queue, sources, merge, model downloads |
| `rlworker.exe`, the worker | Zig, with two small C shims | Decoding, thumbnails, hashing, ONNX inference on CUDA |
| `llama-server`, from phase 5 | llama.cpp, downloaded like the GPU pack | The description model, on a loopback address; the app starts and stops it ([0008](adr/0008-two-tier-image-description.md)) |

The UI and the app talk over three channels: calls, change events, and plain image requests ([0019](adr/0019-ui-to-app-communication.md)). The app talks to the worker with JSON lines over stdin and stdout, and from phase 5 to `llama-server` over HTTP. It may also run helper programs on demand: ffmpeg later.

### Components of the Go app

| Component | Responsibility | Interfaces |
|---|---|---|
| Library | The only code that opens `library.db`: files, sources, evidence, tags, jobs | `Library` |
| Thumb store | Thumbnails in `thumbs.db` | `ThumbStore` |
| Vector index | Embeddings in memory, brute-force search; persisted in `vectors.db` ([ADR 0027](adr/0027-embeddings-in-their-own-file.md)) | `VectorStore`, `vectors.Loaded` |
| Indexer | Scan, watch, batch grouping | `Files`, `FileStore` |
| File gateway | The one way to the owner's files; every change recorded in `logs/files.jsonl` before and after it ([0050](adr/0050-one-gateway-for-file-operations.md)) | `Files`, `internal/audit` |
| Job queue and scheduler | Priorities, what is on screen, hand-out, retries, crash isolation | `JobQueue` |
| Worker client | Starts and supervises the worker, speaks the protocol, enforces deadlines | `Worker` |
| Pipeline | Extractors, taggers and embedders, the classifier (`internal/classify`), the merge (`internal/merge`), the leftover resolver (phase 5); aggregation over several views later, with video | `Extractor`, `Tagger`, `Embedder`, `LeftoverResolver` |
| Sources | Recorded origin, file names with the site list and its patterns ([`internal/sites`](../internal/sites)), sidecar files, batches ([`internal/sources`](../internal/sources), [0043](adr/0043-sources-batches-and-file-identity.md)) | `Files.ReadOrigin` |
| Model manager | Catalogues, downloads, the known-answer check, model states, active and pending selection, GPU pack, tools; a struct in `internal/models` ([0047](adr/0047-phase-4-fast-models.md) §16) | `ModelInfo` |
| Description client | Phase 5: `ServerCaptioner` and `ServerEmbedder`, OpenAI-style clients on a `ModelServer` (`LlamaServer`, which the app runs, or `OwnServer`, the owner's address), in the pattern of `Tagger` ([0059](adr/0059-model-contracts-and-search-by-meaning.md)) | `Captioner`, `ModelServer` |
| Search by meaning | Meaning sources ranking the files for a sentence, joined by reciprocal rank fusion: the image-space source (4d), the descriptions' source (phase 5); `internal/meaning` ([0059](adr/0059-model-contracts-and-search-by-meaning.md)) | `meaning.Source` |
| Matcher | Scores images against the descriptions of tags: stored vectors first, then the description model for a shortlist. Runs when asked ([0036](adr/0036-tags-with-a-description-matched-on-demand.md)); phase 4 built the vectors' step through the classifier, phase 5 adds the description model's | `Embedder` |
| Policy | The "never send" rules (phase 7, for MCP); local or remote check before a job, and the log of what was sent, only if a remote producer is ever added ([0016](adr/0016-privacy-local-and-remote-producers.md)) | `PrivacyPolicy`, `SentLog` |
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
| `evidence` | Raw statements: file, view, producer, model, kind, source, payload | The input to the merge |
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
| Descriptions (phase 5) and full-text index | 100 to 150 MB |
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
3. Expensive or optional producers run on demand or in the background: the description model of phase 5.
4. Each writes raw evidence. For files with several views, per-view results are also aggregated into one whole-file result.
5. The classifier scores categories and known characters from the stored embedding against a small rule per tag, and writes that as evidence too. The rule starts from the tag's describing phrases and is then fitted in Go from the owner's examples; the embedding model is never trained ([ADR 0044](adr/0044-the-classifier-learns-rules-not-models.md), [diagram](diagrams/classifier.svg)).
6. The merge normalises, combines by the trust order in [0012](adr/0012-evidence-and-merge-pipeline.md), and replaces the file's suggestions and review items. A tag for images is never suggested on a video, nor one for videos on an image ([0053](adr/0053-a-tag-says-which-files-it-is-for.md)).
7. The owner confirms or rejects in the review screen. Each answer is a new positive or negative example, and the tag's rule is fitted again.
8. Every producer runs on this machine. A remote one would first pass the policy check for each file ([0016](adr/0016-privacy-local-and-remote-producers.md)); none is planned.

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
| Viewer | Full-size image, keyboard navigation, flip and greyscale as view-only tools, info panel with file facts and note (1a); tags (1c); turns kept per file, flip top to bottom, zoom in steps and around the pointer, a navigator, full screen (1d); source and metadata (2); suggestions (3); the look-only viewer over a screen's own list (4c); description (5) | 1a onwards |
| Status pill and status line | The pill at the right of the tab strip: background work and why it is paused, one pause and resume button, worker state (1a); run now and timed pauses (4). The line under the panels: item and selection counts | 1a |
| Banners, toasts and dialogs | Disk full, database problem, not a library folder, confirm delete (1a); rename and its errors (1b) | 1a onwards |
| Context menus | For a file, a folder, the tree and the empty grid | 1a |
| Keyboard help | The [key map](wails.md#key-map) as an overlay, opened with `?` | 1a |
| Queue | Jobs by kind, pause and resume, failures and their reasons (1a); a card per kind of work, Resume now (4c) | 1a onwards |
| Settings | Sections Folders, Files, Data and thumbnails, Background work, Appearance, Keyboard, About and diagnostics (1a); what closing the window does and starting with Windows (1d); Background work's modes, program list and GPU switch (4); Tags, the file log, Limits, Storage (4c); the "never send" rules (7) | 1a onwards |
| File log and History | The steps of undo (3b); every change to the owner's files, by day (4c) | 3b, 4c |
| Tray icon and menu | The icon by the clock with the state of the background work, its menu (open, show what failed, pause or resume, quit), the first close asked once, the quit while a copy runs ([0040](adr/0040-the-app-keeps-running-in-the-tray.md)) | 1d |
| First run | No wizard. The app opens in the pictures folder with a hint to mark a folder as library | 1a |
| Duplicates | Exact and near duplicates, keep or remove | 2 |
| Tag editor | Add and remove tags by hand: on one file in the viewer's panel, on a selection in the editor ([0034](adr/0034-tags-added-by-hand.md)) | 1c |
| Review | Suggestions grouped by tag or cluster, confirm and reject in bulk, conflicts, "unsure" | 3 |
| Tag manager | Rename, merge and retype tags; edit other names; delete tags; a character's series. A first version for tags made by hand (board 32) before phase 3. Other names to check, "This is a different tag", several series and the relations worked out from the files (4b) | 1c, 3, 4b |
| Saved views and collections | A stored search; a hand-picked set, Favourites among them (boards 40 and 41) | 3b |
| Undo | Ctrl+Z and Ctrl+Y, the toast's Undo (board 42) | 3b |
| Export and import | One file of the owner's work; import on another machine (board 43) | 3b |
| Models | Catalogue per role, download progress, the GPU pack (4); the description models and `llama-server`, an own server's address (5) | 4 |
| Look-alikes and find similar | Groups of visually similar images, why each file is there, tag them all at once; the files most like one or a selection | 4 |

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

The direction is "Atelier" in the Paper palette: a grey ground carrying white panels, no colour in the chrome, so the images are the only colour. Graphite is the dark theme with the same token names. Every screen is drawn as a board and agreed with the owner before it is built; the boards, the design system and their sources in `design/` match the built UI ([design/README.md](../design/README.md)).

- Design canvas, every screen: https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M
- Design system "Atelier Paper", tokens, components and icons: https://claude.ai/artifact/V9ZakVYfjXG8XquyVydfuW
- Architecture diagrams on one page: https://claude.ai/artifact/A4x5sKeWetLZ5BZqWsYPB7

The components are React 18 code in the design system. The app uses Preact, so they are ported, not imported; the tokens and the stylesheet carry over unchanged ([0023](adr/0023-ui-foundation-and-design-system.md), [frontend/src/ui/README.md](../frontend/src/ui/README.md)). Text is sentence case and comes from the message catalogue; names the owner gave are shown as they are ([0030](adr/0030-interface-languages.md)).

## Phases

Each phase ends in something usable on its own. A one-page version, with what each open phase needs before it can start, is in [phases.md](phases.md).

### Done

Each line names the decisions that describe what was built; git keeps the work lists.

- **Phase 0, closed:** the risky parts proved: the worker links libvips, ONNX Runtime with CUDA from NuGet ([phase4-spike.md](phase4-spike.md)), the borderless window, files dropped from Explorer, `Zone.Identifier`, drive kinds, the perceptual hash, the watcher, the synthetic library, the lock file; the targets met on the synthetic library ([measured-targets.md](measured-targets.md)). The rest is judged in use (the test corpus, the thumbnail sizes, a route's speed into the grid and the viewer, the webview's largest scroll height) or left to the owner's checks (the real folder, the two targets that need the window, a borderless-window game, the 150,000-ID call). [0003](adr/0003-sqlite-single-store.md), [0005](adr/0005-worker-process.md), [0018](adr/0018-build-and-dependencies.md), [0039](adr/0039-measuring-performance-on-request.md).
- **Phase 1a, browse and view:** [0017](adr/0017-storage-layout-and-query-strategy.md), [0019](adr/0019-ui-to-app-communication.md), [0020](adr/0020-explorer-navigation.md), [0021](adr/0021-activity-aware-background-work.md), [0022](adr/0022-tabs-and-window-chrome.md), [0023](adr/0023-ui-foundation-and-design-system.md), [0024](adr/0024-deleted-and-missing-files.md), [0025](adr/0025-library-folder-rules-and-exclusions.md), [0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), [0029](adr/0029-bun-and-sql-migrations.md), [0030](adr/0030-interface-languages.md), [0031](adr/0031-stores-for-thumbnails-and-vectors.md), [0033](adr/0033-deleting-is-an-option-with-guards.md), [0035](adr/0035-sorting-by-several-keys.md), [0037](adr/0037-watching-library-folders.md), [0038](adr/0038-cleaning-up-thumbnails.md).
- **Phase 1b, full explorer:** rename, new folder, copy and move, list and details views, date groups, the expanded view, the portable build ([0011](adr/0011-windows-first-portable.md), [0020](adr/0020-explorer-navigation.md)).
- **Phase 1c, tags by hand:** [0034](adr/0034-tags-added-by-hand.md), [0036](adr/0036-tags-with-a-description-matched-on-demand.md).
- **Phase 1d, tray, pins and the viewer's tools:** [0040](adr/0040-the-app-keeps-running-in-the-tray.md), [0041](adr/0041-pinned-items-in-the-sidebar.md), [0042](adr/0042-viewer-transforms.md).
- **Phase 2, sources:** [0043](adr/0043-sources-batches-and-file-identity.md).
- **Phase 3, tags and search:** [0045](adr/0045-phase-3-merge-review-and-search.md).
- **Phase 3b, views, undo and export:** [0046](adr/0046-phase-3b-views-undo-export-and-update-path.md).
- **Phase 4, fast models:** [0047](adr/0047-phase-4-fast-models.md), [0044](adr/0044-the-classifier-learns-rules-not-models.md), [0048](adr/0048-one-line-per-kind-of-background-work.md); the integration on scratch folders in [phase4-integration.md](phase4-integration.md).
- **Phase 4b, tag identity:** [0049](adr/0049-tag-identity-aliases-and-relations.md).
- **Across phases:** one gateway for file operations with the file log ([0050](adr/0050-one-gateway-for-file-operations.md)) and its tab (board 62); counts held and counted again in the background ([0051](adr/0051-keep-the-last-count-recount-in-the-background.md)); import from a folder and copy from subfolders, with its result kept (boards 54, 55, 63; [0052](adr/0052-import-from-a-folder-and-copy-from-subfolders.md)); which files a tag is for and which tags show where, the medium filter and badge (boards 58, 59; [0053](adr/0053-a-tag-says-which-files-it-is-for.md), [0054](adr/0054-which-tags-show-where.md)); the governor's limits, a pause per kind, Resume now and Run now, the Queue's cards (board 61; [0021](adr/0021-activity-aware-background-work.md), [0048](adr/0048-one-line-per-kind-of-background-work.md)); the look-only viewer over a screen's own list (board 57); the source chips and "Found from" (board 60); sortable lists with a find, duplicates answered one copy at a time (boards 50, 51); crash-safe transfers and the failure paths ([failure-paths.md](failure-paths.md)); one tile size for every grid in 4:3 cells (board 66); the sidebar's sections and its tags per kind (boards 59, 65); a close button on every tab and the gone tile (board 67); the sweep onto the system's components (board 69); the Table, with the Queue on it (board 68); Settings › Storage (board 70); Review holding still while a merge runs; the job board's data race; the downloader's leftover code removed ([0032](adr/0032-no-reverse-lookup.md)).

### Phase 4c: hardening

The owner's rule of 2026-12-01: what is built is made solid before new features. Built in it so far: the lines under "Across phases" above from Review holding still on.

- [x] `go test -race`: run in WSL only. The Go first on `PATH` is 32-bit and has no race detector, and the 64-bit Go needs cgo with a C compiler for it; no compiler is installed for that ([build.md](build.md#the-race-detector)).
- [x] The Table on the other lists, each in its own branch: Settings, then the tag lists, then the other lists of board 68.
  - [x] Settings: library folders and excluded folders sorted by path at first, which tags show as a table of settings (2026-12-02).
  - [x] The tag lists: the tag manager's tags, its possible duplicates, Review's groups and names, History; the Table picks rows with Ctrl, opens a row's menu and groups rows under headings (2026-12-02).
  - [x] The tag manager's Other names to check and Ignored names (2026-12-02).
  - [x] The other lists of board 68 (2026-12-02): the import dialogs' lists, a duplicate group's result, Look-alikes' comparison and About's problems as plain tables; Batches, the file log and the missing files keep their window under the Table's header (`TableHead`) and rows; a file that came back keeps its radio group under the header; Duplicates in one table with a note on each kind's heading.
  - [x] Closed by the owner (2026-12-02): the details view keeps its own header, which sorts by several keys with each key's place ([0035](adr/0035-sorting-by-several-keys.md), board 26); the Table sorts by one, and the details view is not moved to it.
  - [x] Closed by the owner (2026-12-02): the import dialog's kind picker per level of folders (`FolderImport.tsx`, `LevelRow`, board 54) stays a form, not a Table: each row is a field to set, not a record to sort or pick.
- [x] The Queue: the merge's line says what it updates (the folder most of a chunk's files are in, "From new tags of" the tagger whose evidence is the newest) and counts the new suggestions of each pass for Recent activity: the folders and the suggested tags before and after are read only when the merge has a line (`internal/app/mergeline.go`; board 61).
- [x] The Queue: a folder scan's "files found" counts the files the watch adds after the walk, not only those of the walk: a listing counts the files the library did not list on disk before (`index.Progress.Added`, `Refreshed.Added`).
- [x] The medium AI-generated (2026-12-02). Do such images still skip the photo tagger unless confirmed photo? Yes, from the code: the photo tagger's condition (`FilesMatching`, `internal/library/sqlitelib/routing.go`) is the photo tag confirmed (yes) or rejected (no), then a folder's rule, then photo's condition score at 0.5 or more; that score is photo's share of the one softmax over every medium's rule (ADR 0047 §8), AI-generated among them, so an image ranked AI-generated has photo's share under a half and is passed over, and only a confirmed photo (or a folder set to always) runs it. The older general or meta tag `ai-generated`: the owner agreed to fold it into the medium as one undoable step, and the app never does it alone. Possible duplicates pairs it with the medium as the same name in two kinds (`internal/tagalike`; written `ai_generated`, as names alike across kinds), and "Change the kind and merge" folds it into the medium, kept whatever their files: its confirmed files have the medium confirmed, the tag goes, its other names stay with the medium, one step of undo (`TestAnOlderAiGeneratedTagFoldsIntoTheMedium`).
- [x] Find similar and look-alike groups seen working end to end with SigLIP 2 on a scratch library with the models installed (`cmd/modelrig`), with boards 60, 62 and 64 and Review holding still while the backlog runs (2026-12-02). Fixed on the way: the menu key on the file grid opens the file's menu, the description rule's line in Why, a move on one drive logged as a move. Not seen: a real mouse, Tighter and Looser, "Not alike", Take out, a move to another drive.
- [x] Found in that check, each needing its board first (one small design round):
  - [x] Built (2026-12-02): a short name per catalogue model (`short_name`, `ModelDTO.shortName`) on the source chips, in Found from and in Why, the whole name where the model is the subject and in every tooltip; one score per source, the calibrated one, the model's own reading on a line of its own in Why (board 60); copies of one picture in a look-alike group stored with it and shown as one tile, the copy Duplicates suggests keeping, with "N copies", its tooltip naming the others and "Show the copies" in its menu, the counts in files and Tag all on every copy (board 64).
  - [x] A long model name ("SigLIP 2 so400m/16, 384 px") squeezes the source chip's detail out and overflows the viewer's panel and Review's Found from button (board 60 draws "Image model (SigLIP 2)"): a short name, or a label that truncates.
  - [x] The description source shows two scores: the raw one on its chip, the calibrated one in Why and the suggestion.
  - [x] Tag all drops under the tag menu while the menu is open (board 64 keeps it beside the field). Built: the tag field's list floats at the field's foot everywhere the field is (`TagField`, `Floating` with `passThrough`).
  - [x] The "2 copies" badge on look-alike tiles that board 64 draws: built as "N copies" with the short names above.
  - [x] No notice in Review when items arrive while it holds still; only the tab's count changes. Built: a Banner at the top of the groups, "N new suggestions since this list was read." with "Show them", the kind shown only, after 5 seconds without change (`review.arrived`).
  - [x] The hint of an empty filtered Review explains the find box even when only Found from is set. Built: the three texts of board 4 (the find, the filters named by their buttons, both) with Clear the find or Clear the filters.
  - [x] The menu key in the find similar and look-alike grids. Built: the menu of the file under the cursor at the middle of its tile (`FoundTiles`).
  - [x] Design round C (2026-12-02), agreed by the owner with every recommendation (short names "SigLIP 2" and "SigLIP 2 base", the raw reading kept in Why, the copy Duplicates suggests keeping stands for the others, the Review banner counts the kind shown and waits 5 seconds without change): board 60, a short name per catalogue model on the chips and in Found from, the whole name where the model is the subject and in the tooltip; one score per source, the calibrated one, the model's own reading only in Why. Board 64, the tag field's list floating over what is below in every place the field is, so Tag all stays beside it; copies of one picture under one tile with "N copies" and "Show the copies" in its menu; the menu key at the file's tile. Board 25, the menu key in Find similar's grid. Board 4, a Banner "40 new suggestions since this list was read" with "Show them" at the top of the list; the empty filtered list's three texts (the find, the filters, both).
- [x] The three diagrams ([architecture](diagrams/architecture.svg), [dependencies](diagrams/dependencies.svg), [pipeline](diagrams/pipeline.svg)) and the diagram page without gallery-dl, the caption server shown as the local `llama-server` of phase 5.
  - [x] The diagram artifact published again (2026-12-02).
- [x] The Go review's slow paths, each marked open or closed in [measured-targets.md](measured-targets.md#still-slow-and-what-would-make-it-cheaper): the Duplicates page read in one pass (`SitesOf`), a stored vector's old one found in a map, the search index's chunk in two statements, closed; counts kept by triggers and the incremental name census left open with their reasons, each a change of its own.
- [x] Boards brought to the built UI, the boards only (the design review's findings 10 and 24): the four browser boards (1 `Atelier`, 2 `UiFolder`, 18 `UiMissing`, 22 `UiListViews`) draw the one built `Toolbar` (`views/Toolbar.tsx`): back, forward and up, the address field, the pin, the search, then which files, the kind, the sort with More and Groups, the view, the size, New folder and Settings; boards 65 and 66 brought to the same kinds and sort. The viewer board (`AtelierViewer`) draws the built bar: the heart and "Add to a collection", Fit, Fill and 100% with the zoom, the turns and flips as buttons, Grey as a switch, full screen, Find similar, Show in Explorer and Delete; board 35's bar the same. The other boards that draw the toolbar or the viewer bar brought to the same: 14 `UiFirstRun`, 30 `UiDateGroups`, 34 `UiPins`, 37 `UiSearch`, 40 `UiViews`, 41 `UiCollect`, 53 `UiTagsInView`, 58 `UiMedium` (toolbar); 20 `UiViewerInfo`, 39 `UiViewerSuggestions`, 41 `UiCollect`, 57 `UiViewerLook` (viewer bar); the sort parts of 21 `UiDetails1a`, 26 `UiTagsSort` and 69 `UiSweep`.
- [ ] Upkeep: the folders under `.claude/worktrees/` that are no longer worktrees removed; those Windows keeps locked listed for the owner.
- [ ] The owner's checks, only when the owner asks ([0039](adr/0039-measuring-performance-on-request.md)): timings on `J:\reflib-perf`, no dropped frame in a game, find similar under 200 ms, PixAI against WD on the owner's tags, the photo condition on real photos, memory in the tray, a borderless-window game held, a run from a copied folder on a clean machine.

Done when each item above is built, closed with a reason, or moved to a later phase.

### Phase 4d: find similar everywhere, search by a sentence, merging tags

- [x] Find similar on every screen that shows a picture through one shared action, Review, Duplicates and Batches included ([0055](adr/0055-find-similar-from-anywhere.md)). Built 2026-12-02 (board 71): `findsimilar.ts` is the one command and says whether it can run (`SimilarReady`: the model in use, the files it has read); every picture's menu starts Open, Find similar, Show in Explorer (`views/pictureLines.ts`; `PictureMenu.tsx` for Review, Duplicates, Find images for a tag and the import result, which had none); Shift+S in every grid; "Find images like these" first on Find images for a tag's bar; the scope's folder is the picture's own (`SimilarFolder`) where no folder is open. Batches has no tiles: a batch opens in the browser's grid, as board 71 agreed.
- [x] A Find similar button on the picture tile, on hover and keyboard focus, one design-system component: GridTile's `action` with the `find-similar` icon (`views/TileFind.tsx`), disabled with the reason as its tooltip.
- [x] Search with an image dropped on the app or pasted, not added to the library (board 72): dropped on the search field or the button after it, pasted with Ctrl+V when nothing is cut or copied in the app, or chosen in the button's popover; up to 20 together, a file the library has alone is Find similar on it; read by the active image embedder as an on-demand job, even while paused; a small picture and the vector held in memory while the tab is open; "Save it to a folder…" through the file log; without a model or a supported graphics card the button, the popover and Ctrl+V give Find similar's own reason (board 71). Open: the header becoming the saved file.
- [x] Search by a sentence, locally (board 73, [0059](adr/0059-model-contracts-and-search-by-meaning.md)): `like:"…"` in the search syntax and its chip "Looks like: …", the last line of the field's list; the image-space meaning source (any embedder whose text shares its image space) and the reciprocal rank fusion joiner in `internal/meaning`; the other terms narrow, the sentence orders the best 200; Best match is its order; the tile's badge is the model's own estimate, which Find images for a tag by its description shows too; a hint past the token limit; disabled, with an error and a banner to Models, without a capable model.
- [x] Merging several tags into one in the tag manager, as one step of undo ([0047](adr/0047-phase-4-fast-models.md), question 18): board 74, `TagAPI.MergeMany`.

Boards first: the tile trigger, the drop and paste target, the sentence search, the merge of tags.

- [x] Design round 4d (2026-12-02), agreed by the owner with every recommendation (the tile button bottom right beside the heart; Review offers Find similar per picture only; Ctrl+V searches an outside image anywhere outside a text field; "Save it to a folder…" kept; the one outside image is read even while background work is paused; the key `like:`, the model's estimate as a percentage, the best 200; a merge keeps the name of the tag on most files at first). Search by a sentence is built on meaning sources (ADR 0059): 4d builds the image-space source, phase 5 adds the descriptions' source, joined by reciprocal rank fusion. Board 71, Find similar from every picture: the menu of a picture starts Open, Find similar, Show in Explorer on every screen, Review, Duplicates, Find images for a tag and the import result included; Shift+S in every grid; a Find similar button left of the heart on every tile, shown on hover and focus, disabled with the reason (the design system's GridTile gains `action` and Icon gains `find-similar`). Board 72, search with an outside image: dropped on the search field or the new button after it, pasted with Ctrl+V, or chosen in the button's popover; board 25's tab with the image as its header; nothing written unless "Save it to a folder…"; a drop elsewhere still copies (board 23). Board 73, search by a sentence: `like:"…"` in the search syntax, a "Looks like" chip, offered as the last line of the field's list; the other terms narrow, the sentence orders the best 200; the badge is the model's own estimate, which Find images for a tag by its description takes too. Board 74, merging several tags: picked with Ctrl in the tag manager, the panel names the tag kept and what moves, one step, not asked first, a toast with Undo; one kind only. Questions on each board.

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

Image descriptions by a local vision-language model, searchable by words and by meaning ([0008](adr/0008-two-tier-image-description.md)). The owner chose the models on 2026-12-01. Nothing leaves the machine: the server runs on a loopback address ([0016](adr/0016-privacy-local-and-remote-producers.md)).

- [ ] A spike first: MiniCPM-V 4.6 and Qwen3.5-2B in `llama-server` on the owner's card, seconds per image, memory beside the taggers, the prompt, and their descriptions compared on a sample; the text embedding model chosen (EmbeddingGemma 2 proposed).
- [ ] The models in the catalogue (MiniCPM-V 4.6 the default, Qwen3.5-2B beside it), each licence checked on its card and shown before download; `llama-server` for CUDA downloaded like the GPU pack; its licence in the notices.
- [ ] The contracts of [0059](adr/0059-model-contracts-and-search-by-meaning.md): `Captioner` (`Describe`, `CaptionResult`) in `internal/contracts`, `ModelServer` rewritten (`Start`, `Stop`, `Health`); `LlamaServer`, `OwnServer`, `ServerEmbedder` and `ServerCaptioner`, each passing a conformance suite in `modeltest`; the roles `captioner:image` and `embedder:text`; the prompt, its version, the output schema, the image edge, the token limit, temperature 0 and the seed in the catalogue entry. Shown as "Description model".
- [ ] The app starts and stops `llama-server` on a loopback address, held by the governor like the taggers; an address of the owner's own server as a setting.
- [ ] Descriptions as a background job, newest first, pausable, with its line in the Queue; on demand for a selection; new files described as they arrive.
- [ ] Descriptions in `library.db`, in the search index's `caption` column, in the viewer's panel and in `rl info`.
- [ ] Description vectors in `vectors.db` from the text embedding model (`embedder:text`); the descriptions' meaning source, joined with 4d's image-space source by reciprocal rank fusion ([0059](adr/0059-model-contracts-and-search-by-meaning.md) §4).
- [ ] Later in the phase, on the same server: the leftover resolver with a constrained candidate list, and the check of "Suggest tags" ([0036](adr/0036-tags-with-a-description-matched-on-demand.md)) with a count and estimate.

Boards first: the description in the viewer, the models' rows for the server, the Queue line, the search results with both scores.

Done when a new file gets a description within minutes while the owner is not gaming, a sentence finds images by their descriptions that the image vectors alone rank low, and nothing is sent off the machine.

### Phase 7: command line and MCP server

After phase 5 ([ADR 0028](adr/0028-command-line-and-mcp-server.md)). It needs phases 3 to 4e; descriptions appear in `info` once phase 5 is built.

- [ ] First, the app's own name and icon, given by the owner: window, tray, icons, interface text, documents, the program and command names, `REFLIB_*` variables, the user agent, and the default data folder with a safe move or fallback for the existing library. The name is public from here on.
- [ ] `rl.exe`, a console program built from the same core: `ls`, `find`, `info`, `tags`, `similar`, `tag add`, `tag rm`, `status`; `--json` on every command.
- [ ] Reads straight from `library.db`, read-only. Writes through the running app over a local named pipe; `rl` starts the app in the tray to write ([0040](adr/0040-the-app-keeps-running-in-the-tray.md)).
- [ ] `rl mcp`: an MCP server over stdin and stdout doing everything the app does on the library except delete: reading, tags, review answers, collections and views, moving and renaming inside the library through the gateway, with the file log and undo. `rl` and MCP reach library folders only.
- [ ] The "never send" rules MCP honours: folders and tags marked never to appear in an answer, with their place in Settings and Privacy's screen. Phase 5 sends nothing, so this is the first part of [0016](adr/0016-privacy-local-and-remote-producers.md) that is built.
- [ ] MCP is off until switched on, honours the "never send" rules, and returns thumbnails only.
- [ ] A documented, versioned JSON shape shared by the UI, the command line and MCP.

Earlier phases must keep this possible: queries and DTOs in the core, the search filter syntax parsed in Go, no dependency of the core on a window.

Done when `rl ls -r --tags` on a library folder matches what the browser shows, and an MCP client can search and read files without seeing an excluded one.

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
- [ ] A scheduled backup of `library.db`, with a restore the owner starts from Settings. Today a copy is made only before a schema change (the last few kept), and the start-up window restores the newest sound copy when the quick check fails (board 44). What the code offers for it:
  - **Copy:** `VACUUM INTO`, as `backUp` already does (`internal/sqlitedb/migrate.go`), exported as `sqlitedb.BackUpAs(ctx, db, path, infix)`, with a `CopyTo` on `sqlitelib.Library`.
  - **Name:** a second name, `.scheduled-<when>.bak`. `Backups`, `BackupGlob` and `SoundBackup` take both names, so the start-up window restores from either. Each name is pruned on its own.
  - **Schedule:** on the pattern of `Cleanup` (`internal/app/cleanupsched.go`): due daily by default, caught up after the machine was off, held like other work, copied only after a quick check passes (next to `Integrity`), with a line on the Queue.
  - **Settings:** how often and how many kept, beside the clean-up; the scheduled copies' row in Settings › Storage.
  - **Restore from Settings:** the choice is written to the session and applied at the next start before opening, as the start-up window does (`sqlitedb.UseCopy`).
- [ ] `rl restore` over that backup.

Done when a clean Windows machine and a clean Linux machine install, update and uninstall the app, keeping the library.

### Accepted limits

Agreed with the owner; no work planned.

- "Found from" works per file, not per tag, and its lines show no counts.
- The Medium section's counts are not cached (timed on the 150k library only on request).
- The file log has no index, so a deep page can read all ten files (about 1 s).
- "Show only this action's entries" in the file log only for entries with an undo step (Go has no action filter).

### Not doing, or later

Later, not designed: video (frames, aggregation, per-frame search); documents and text; a browser extension for one-click save; tuning the thumbnail store for hard disks, after measuring; an approximate vector index and tag bitmaps past a million files; HEIC thumbnails ([0056](adr/0056-stand-in-images-for-more-formats.md)).

Not doing: gallery-dl or any downloader, and reverse image lookup ([0032](adr/0032-no-reverse-lookup.md)); macOS ([0011](adr/0011-windows-first-portable.md)); captions from the owner's own Qwen server as first planned, replaced by the local `llama-server` of phase 5 ([0008](adr/0008-two-tier-image-description.md)); reusing results across identical files; a Dialog with three actions; animated thumbnails; several separate libraries; library folders on network or removable drives; dragging files out to other programs; screen-reader support; telemetry.

Moved: the scheduled backup from 4c to phase 8, with `rl restore` from phase 7.

## Not covered by any phase

None blocks use by the owner; each needs a decision before the app is given to anyone else.

| Topic | Position for now |
|---|---|
| Updates | Phase 8. Until then a new build replaces the old one by hand; the databases migrate at start |
| Telemetry | None, ever. The only outbound connections are the downloads the owner starts and the catalogue's update while its address is set |
| Code signing | Phase 8 |
| Uninstall and data removal | Phase 8: the data folder is kept unless asked |
| Accessibility | Keyboard access to everything and readable contrast; screen-reader support is not planned |
| High-density and several monitors | Phase 8 |

## Open questions

| Question | Blocks |
|---|---|
| Are MCP answers recorded in a sent list? Nothing else is sent, so there is no sent list yet | Phase 7 ([0028](adr/0028-command-line-and-mcp-server.md)) |
| On Linux the named pipe for writes is a Unix socket, behind `internal/platform` | Phase 8 |

### Settled

Each is a proposal the owner can overturn.

| Question | Answer |
|---|---|
| The machine | GeForce RTX 3080 Ti (12 GB), Core i7-12700K, 128 GB, five SSDs and two hard disks. The data folder defaults to an SSD |
| Where is the image folder? | Any folder can be marked as a library folder; measurements take a folder as an argument |
| Which pause controls before phase 4? | Automatic pause for a game and on battery, and one pause and resume button |
| When are thumbnails made? | At once for a folder that is opened, library or not; pauses hold only the backlog |
| How are images described? | By MiniCPM-V 4.6 or Qwen3.5-2B in a local `llama-server` the app starts and stops (phase 5); an own server's address stays possible as a setting ([0008](adr/0008-two-tier-image-description.md)) |
| How are images downloaded today? | Mostly "Save as" in the browser, so the recorded origin is what Windows attaches. A browser extension is acceptable (later) |
| What are "tags from file"? | Metadata inside the image, and a file next to it with the same name (`.json`, `.txt`, `.yaml`); phase 2 |
| Will the app be shared? | Later; nothing may block it: no hard-coded paths, notices kept, settings and data outside the program folder |
| Folder tiles | The count of files directly inside, once listed; no size |
| Which phase gets date groups in the browser? | Phase 1b, built after 1c as board 30 draws them |
| When the window closes | The app keeps running in the tray ([0040](adr/0040-the-app-keeps-running-in-the-tray.md)) |

## Risks

| Risk | Likelihood | Mitigation |
|---|---|---|
| Zig release breaks the worker build | High over time; 0.17 already removed `@cImport` | Pin one release; the C shims keep library headers away from Zig; upgrade deliberately |
| ONNX Runtime loses its download source | Low: GitHub's repository is gone, NuGet holds it, and a NuGet package can be unlisted but not deleted | The NuGet package pinned with its checksum ([phase4-spike.md](phase4-spike.md#2-the-runtime-pack)); the shim isolates the dependency |
| NVIDIA's licences may not allow the app to fetch CUDA and cuDNN for a user | Unknown; irrelevant for personal use | Read both licences before sharing the app; fallback is a user-installed CUDA |
| CUDA, cuDNN and ONNX Runtime version mismatch | Medium | The GPU pack pins all three together; the app refuses a pack that does not match the worker |
| Corrupt files crash native decoders | Certain at 150k files | Worker isolation, requeue with attempt count |
| Model input mismatch degrades results silently | Medium | Known-answer test per model family |
| The tokenizer in Go differs from the reference | Low | `go-sentencepiece` held to golden token IDs; our own reader as the fallback ([0047](adr/0047-phase-4-fast-models.md)) |
| VRAM contention with other GPU work | Medium The governor holds model work while other programs use the card; descriptions are pausable; models unload when idle |
| Language model invents names in the leftover resolver (phase 5) | High if unconstrained | Candidate list only; new names are proposals |
| Wails v3 and Preact 11 are both recent releases | Medium | Exact version pins; the Go core does not import Wails; the shell is thin |
| Scope: this is now a large project | High | Phase 1a is useful alone; every later phase is optional |
