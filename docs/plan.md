# Reference library: implementation plan

Status: phases 0 to 5 are built or closed, and the code review of 2026-12-02 is followed up. Next, in this order: the owner's list of 2026-12-03, then phases 7 and 8 ([Next](#next)). What is built is described by its ADRs; this plan keeps what is open.

Companion documents:

- [Architecture decision records](adr/README.md)
- [Phases in brief](phases.md)
- [Build and dependencies](build.md)
- [The Wails part](wails.md): the Go shell and the UI, with the [call surface](../internal/api)
- [The worker](worker.md): everything written in Zig and C
- [Worker protocol](design/protocol.md), with its [schema](design/protocol/schema.json) and [golden transcripts](design/protocol/golden)
- [Failure paths](failure-paths.md): what the code does when something fails under it
- [Measured targets](measured-targets.md), the spikes of [phase 4](phase4-spike.md), [4e](phase4e-spike.md) and [5](phase5-spike.md)
- [Models](models.md): every model the app can download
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

A second interface language comes with the release (phase 8); a Linux build is later ([0011](adr/0011-windows-first-portable.md)). What is left for later or not done is under [Not doing, or later](#not-doing-or-later).

## Architecture in brief

Three long-running processes ([diagram](diagrams/architecture.svg)):

| Process | Language | Owns |
|---|---|---|
| `reflib.exe`, the app | Go, with the Preact UI in a webview | UI, the databases, job queue, sources, merge, model downloads |
| `rlworker.exe`, the worker | Zig, with two small C shims | Decoding, thumbnails, hashing, ONNX inference on CUDA |
| `llama-server` | llama.cpp b12774 for CUDA, downloaded like the GPU pack, with the pack's cuBLAS | The description model and the text model, on a loopback address with a new API key at each start; the app starts and stops it ([0008](adr/0008-two-tier-image-description.md), [0059](adr/0059-model-contracts-and-search-by-meaning.md)) |

The UI and the app talk over three channels: calls, change events, and plain image requests ([0019](adr/0019-ui-to-app-communication.md)). The app talks to the worker with JSON lines over stdin and stdout, and to `llama-server` over HTTP. It may also run helper programs on demand: ffmpeg later.

### Components of the Go app

| Component | Responsibility | Interfaces |
|---|---|---|
| Library | The only code that opens `library.db`: files, sources, evidence, tags, jobs | `Library` |
| Thumb store | Thumbnails in `thumbs.db` | `ThumbStore` |
| Vector index | Embeddings in memory, brute-force search; persisted in `vectors.db` ([ADR 0027](adr/0027-embeddings-in-their-own-file.md)) | `VectorStore`, `vectors.Loaded` |
| Indexer | Scan, watch, batch grouping | `Files`, `FileStore` |
| File gateway | The one way to the owner's files; every change recorded in `logs/files.jsonl` before and after it ([0050](adr/0050-one-gateway-for-file-operations.md)) | `Files`, `internal/audit` |
| Job queue and scheduler | Priorities, what is on screen, hand-out, retries, crash isolation | `JobQueue` |
| Worker client | Starts and supervises the worker, speaks the protocol, enforces deadlines; replays the runtime and the models after a restart | `worker.Supervisor`; the runners see it as `models.Worker` |
| Pipeline | Extractors, taggers and embedders, the classifier (`internal/classify`), the merge (`internal/merge`), the leftover resolver (phase 5); aggregation over several views later, with video | `Extractor`, `Tagger`, `Embedder`, `LeftoverResolver` |
| Sources | Recorded origin, file names with the site list and its patterns ([`internal/sites`](../internal/sites)), sidecar files, batches ([`internal/sources`](../internal/sources), [0043](adr/0043-sources-batches-and-file-identity.md)) | `Files.ReadOrigin` |
| Model manager | Catalogues, downloads, the known-answer check, model states, active and pending selection, GPU pack, tools; a struct in `internal/models` ([0047](adr/0047-phase-4-fast-models.md) §16) | `ModelInfo` |
| Description client | Phase 5: `ServerCaptioner` and `ServerEmbedder`, OpenAI-style clients on a `ModelServer` (`LlamaServer`, which the app runs, or `OwnServer`, the owner's address), in the pattern of `Tagger` ([0059](adr/0059-model-contracts-and-search-by-meaning.md)) | `Captioner`, `ModelServer` |
| Search by meaning | Meaning sources ranking the files for a sentence, joined by reciprocal rank fusion: the image-space source (4d), the descriptions' source (phase 5); `internal/meaning` ([0059](adr/0059-model-contracts-and-search-by-meaning.md)) | `meaning.Source` |
| Matcher | Scores images against the descriptions of tags: stored vectors first, then the description model for a shortlist. Runs when asked ([0036](adr/0036-tags-with-a-description-matched-on-demand.md)); phase 4 built the vectors' step through the classifier, phase 5 the description model's check | `Embedder`, `Matcher` |
| Policy | The "never send" rules and the log of what MCP answered (phase 7); the local or remote check before a job only if a remote producer is ever added ([0016](adr/0016-privacy-local-and-remote-producers.md)) | `PrivacyPolicy`, `SentLog` |
| App layer | Services, event hub, HTTP routes ([0019](adr/0019-ui-to-app-communication.md)) | n/a |

The interfaces are in [internal/contracts](../internal/contracts), but for `meaning.Source` and `models.Worker`, with in-memory fakes for the library, the thumbnail store, the vector store, the platform and the owner's files.

## Data model

### `library.db`

| Table | Holds | Notes |
|---|---|---|
| `dirs` | Every folder the app has listed: path, parent, library flag, when listed and last visited | Each path stored once. The parent links answer "this folder and everything below". Non-library folders not visited for 30 days are pruned, with their thumbnails |
| `files` | One narrow row per file: folder, name, kind, size, times, dimensions, hashes, note, the viewer's turn ([0042](adr/0042-viewer-transforms.md)), when it was deleted in the app | Indexed on created time; the hot table. The scanner writes only the scan columns, so a rescan never wipes probe results. To find the files gone from a folder it reads only their IDs and names (`FileNames`). The files with no MD5 are indexed by size and ID (`files_unhashed`) for the hasher's sweep. `fresh` marks a row the scan made until its first MD5 (the worker's probe or Go's hasher) has been matched against the missing files ([0043](adr/0043-sources-batches-and-file-identity.md)) |
| `identity_choices` | A new file and the missing files it could be, when the tie rules could not choose | The owner chooses; goes with either row ([0043](adr/0043-sources-batches-and-file-identity.md)) |
| `duplicate_answers` | Two files offered as duplicates and the owner's answer: copies kept, or not the same | A pair answered is not offered again; follows the rows ([0043](adr/0043-sources-batches-and-file-identity.md)) |
| `origins` | Host and referrer URL per file | From `Zone.Identifier` |
| `sources` | Posts: site, URL, author, caption, hashtags, dates | One post can cover many files |
| `file_sources` | Which file came from which post | |
| `source_reads` | What the last read of a file's sources settled on: site, how sure, the version of the reading | A file read with another version is read again ([0043](adr/0043-sources-batches-and-file-identity.md)) |
| `batches`, `batch_files` | Download runs and their labels | Labels and membership are steps of undo ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)) |
| `tags` | Canonical tags: kind (character, series, person, artist, medium, subject, general, meta), name, description, which files it is for (`media`: any, image, video) | A name is unique within its kind; `parent_id` is unused and empty since [0049](adr/0049-tag-identity-aliases-and-relations.md); `media` steers only the merge ([0053](adr/0053-a-tag-says-which-files-it-is-for.md)) |
| `aliases` | Other names of a tag: text, origin, site, when the owner said "It is the same" | Normalised text; one tag per text, never moved to another ([0049](adr/0049-tag-identity-aliases-and-relations.md)) |
| `character_series` | A character's series, any number | Steps of undo; go with either tag ([0049](adr/0049-tag-identity-aliases-and-relations.md)) |
| `tag_not_duplicates` | Two tags the owner said are not duplicates | Goes with either tag ([0045](adr/0045-phase-3-merge-review-and-search.md) §9) |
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
| `import_results`, `import_taggings` | What each import from a folder did, kept with its step of undo; the copies that wait for their tags | A copy's row goes once its folder is tagged; those left are tagged at the next start ([0052](adr/0052-import-from-a-folder-and-copy-from-subfolders.md)) |

Every table above exists in the schema ([ADR 0029](adr/0029-bun-and-sql-migrations.md)). Phase 3b's `undo_steps`, `undo_rows` and `undo_now` hold the steps of undo ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)). The medium tags of [0013](adr/0013-categorisation.md) are seeded by migrations, AI-generated by one of its own so existing libraries get it. Look-alike groups, made again from the vectors, live in `vectors.db` ([0047](adr/0047-phase-4-fast-models.md) §7).

### `thumbs.db`

Table `thumbs`, one row per file and size (normal, large): file ID, size, version, WebP bytes ([ADR 0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md)). Table `previews` caches the viewer's previews. Store: `internal/thumbs/sqlitethumbs` ([ADR 0031](adr/0031-stores-for-thumbnails-and-vectors.md)). Not copied before a migration, because it can be made again. Rows of files `library.db` no longer has are deleted with those rows and by a scheduled sweep; `auto_vacuum` is INCREMENTAL so the sweep returns space in short steps ([ADR 0038](adr/0038-cleaning-up-thumbnails.md)).

### `vectors.db`

Table `vectors`: model ID, file ID, view (kind, index, time), and the embedding at half precision ([ADR 0027](adr/0027-embeddings-in-their-own-file.md), [0031](adr/0031-stores-for-thumbnails-and-vectors.md)). Store: `internal/vectors/sqlitevec`. Loaded into memory on first use and let go after the window has been hidden 5 minutes ([ADR 0047](adr/0047-phase-4-fast-models.md)). Not backed up; a file with an embedding marker in `evidence` and no vector here is queued again at start.

### `textvectors.db`

The same schema and store as `vectors.db`, for the descriptions' vectors by the text model (`embedder:text`, phase 5): about 300 MB for 150,000 descriptions at 1,024 numbers. Made again from the descriptions in `library.db`, so not backed up; cleared when the text model changes; apart from `vectors.db` so the look-alike work and find similar never wait on it ([ADR 0027](adr/0027-embeddings-in-their-own-file.md), [0059](adr/0059-model-contracts-and-search-by-meaning.md) §4). Its look-alike tables stay empty.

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
| Viewer | Full-size image, keyboard navigation, flip and greyscale as view-only tools, info panel with file facts and note (1a; the note a fold, open on a file with a note); tags (1c); turns kept per file, flip top to bottom, zoom in steps and around the pointer, a navigator, full screen (1d); source and metadata (2); suggestions (3); the look-only viewer over a screen's own list (4c); description (5) | 1a onwards |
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
| Look-alikes and find similar | Groups of visually similar images, why each file is there, tag them all at once; the files most like one or a selection (4); from every picture, an image from outside the library, and a sentence (4d) | 4, 4d |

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

- **Phase 0, closed:** the risky parts proved and the targets met on the synthetic library ([measured-targets.md](measured-targets.md), [phase4-spike.md](phase4-spike.md)); [0003](adr/0003-sqlite-single-store.md), [0005](adr/0005-worker-process.md), [0018](adr/0018-build-and-dependencies.md), [0039](adr/0039-measuring-performance-on-request.md).
- **Phase 1a, browse and view:** [0017](adr/0017-storage-layout-and-query-strategy.md), [0019](adr/0019-ui-to-app-communication.md), [0020](adr/0020-explorer-navigation.md), [0021](adr/0021-activity-aware-background-work.md), [0022](adr/0022-tabs-and-window-chrome.md), [0023](adr/0023-ui-foundation-and-design-system.md), [0024](adr/0024-deleted-and-missing-files.md), [0025](adr/0025-library-folder-rules-and-exclusions.md), [0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), [0029](adr/0029-bun-and-sql-migrations.md), [0030](adr/0030-interface-languages.md), [0031](adr/0031-stores-for-thumbnails-and-vectors.md), [0033](adr/0033-deleting-is-an-option-with-guards.md), [0035](adr/0035-sorting-by-several-keys.md), [0037](adr/0037-watching-library-folders.md), [0038](adr/0038-cleaning-up-thumbnails.md).
- **Phase 1b, full explorer:** [0011](adr/0011-windows-first-portable.md), [0020](adr/0020-explorer-navigation.md).
- **Phase 1c, tags by hand:** [0034](adr/0034-tags-added-by-hand.md), [0036](adr/0036-tags-with-a-description-matched-on-demand.md).
- **Phase 1d, tray, pins and the viewer's tools:** [0040](adr/0040-the-app-keeps-running-in-the-tray.md), [0041](adr/0041-pinned-items-in-the-sidebar.md), [0042](adr/0042-viewer-transforms.md).
- **Phase 2, sources:** [0043](adr/0043-sources-batches-and-file-identity.md).
- **Phase 3, tags and search:** [0045](adr/0045-phase-3-merge-review-and-search.md).
- **Phase 3b, views, undo and export:** [0046](adr/0046-phase-3b-views-undo-export-and-update-path.md).
- **Phase 4, fast models:** [0047](adr/0047-phase-4-fast-models.md), [0044](adr/0044-the-classifier-learns-rules-not-models.md), [0048](adr/0048-one-line-per-kind-of-background-work.md).
- **Phase 4b, tag identity:** [0049](adr/0049-tag-identity-aliases-and-relations.md).
- **Phase 4c, hardening:** [0050](adr/0050-one-gateway-for-file-operations.md), [0051](adr/0051-keep-the-last-count-recount-in-the-background.md), [0052](adr/0052-import-from-a-folder-and-copy-from-subfolders.md), [0053](adr/0053-a-tag-says-which-files-it-is-for.md), [0054](adr/0054-which-tags-show-where.md), [0021](adr/0021-activity-aware-background-work.md), [0048](adr/0048-one-line-per-kind-of-background-work.md); the [failure paths](failure-paths.md) and the [slow paths](measured-targets.md#still-slow-and-what-would-make-it-cheaper).
- **Phase 4d, find similar everywhere, search by a sentence, merging tags:** [0055](adr/0055-find-similar-from-anywhere.md), [0059](adr/0059-model-contracts-and-search-by-meaning.md) §4, [0047](adr/0047-phase-4-fast-models.md) question 18; boards 71 to 74.
- **Phase 4e, more formats and colour:** [0056](adr/0056-stand-in-images-for-more-formats.md) (camera raw, PSD and `.clip` through their embedded previews; a file without one says so, `no_preview`), [0057](adr/0057-colour-palette-and-search-by-colour.md), [0045](adr/0045-phase-3-merge-review-and-search.md) §8 (CJK search); [phase4e-spike.md](phase4e-spike.md); boards 78 to 82. The formats not verified for want of samples are a check of phase 7.
- **Phase 5, descriptions:** [0008](adr/0008-two-tier-image-description.md), [0059](adr/0059-model-contracts-and-search-by-meaning.md), [0036](adr/0036-tags-with-a-description-matched-on-demand.md); [phase5-spike.md](phase5-spike.md); boards 83 to 93. Its Done-when is a check [on request](#on-request).
- **The code review of 2026-12-02, rounds 1 to 5:** in git (the `fix/review-*`, `fix/round*`, `refactor/round*` and `refactor/review-*` merges).
- **The owner's feedback of 2026-12-03 (the first list):** the viewer panel's parts, one palette, the photo tagger's notice in the tag manager, Tags in this view as one flat list, import a folder with tags easy to find; boards 88 to 90, [0047](adr/0047-phase-4-fast-models.md) §12, [0054](adr/0054-which-tags-show-where.md), [0052](adr/0052-import-from-a-folder-and-copy-from-subfolders.md) §3, [0057](adr/0057-colour-palette-and-search-by-colour.md).

### Next

In this order: the owner's list of 2026-12-03, then phases 7 and 8. Every item of the list is design-first: its boards are agreed with the owner before code.

#### The owner's list of 2026-12-03

Bugs (branch `fix/stop-and-select`):

- [ ] Quitting while a batch runs takes too long.
- [ ] Shift-selecting draws the outline of the container.
- [ ] Selecting several items: what each screen does, listed and made alike.

Work and descriptions (boards 94 to 97, agreed 2026-12-03, branch `design/work-and-descriptions`):

- [x] Upkeep and the Queue steady (board 94): a card shows Working once its pass has run 2 s and goes idle 5 s after its last, settled in Go (`internal/app/jobsettle.go`); Upkeep never folds; Recent activity joins passes of one line under a minute apart; the heading never names Upkeep; a role without a model keeps a Not in use card.
- [x] The worker's activity (board 95): Now, a card per process with the files in hand, and Processed files, the last 200 per process in this run (`internal/app/worklog.go`, `WorkService`).
- [x] A Descriptions view, with search over the descriptions (board 96): a tool tab, Words or Meaning, filters by model, date, folder and state, the description at the side with Open, Edit and Describe again; your own words in place of the model's, the model's kept under Earlier ([0059](adr/0059-model-contracts-and-search-by-meaning.md) §5, [0008](adr/0008-two-tier-image-description.md)).
- [x] Descriptions on demand, for files, folders and tags; describing the whole library off by default (board 97): asks in order, kept across a restart, "Asked for" in the Queue with Cancel, the switch in Settings › Background work ([0047](adr/0047-phase-4-fast-models.md) §17).

Settings and layout (boards 98, 99 and 102 to 104, agreed 2026-12-03, branch `design/settings-and-layout`):

- [x] One pattern for every section of Settings (board 98, branch `feat/settings-one-pattern`): Settings is a tool tab with its sections in four groups (Library, Models and work, Data, App), one entry each in `settings.ts`; Models and Compare the taggers live in it, the Models tab gone; the Queue, the tag manager and the file log stay tabs, with a way to their section.
- [x] The Models page's sections (board 99): the purposes at a glance, each a card with its status, each role's active model first and the other choices folded (the fold kept per role), an installed model's about and licence folded.
- [x] The viewer panel's parts (board 102): Source and Colours folded at first, folded once in the settings kept before (the panel's version 2); Settings › Viewer orders, folds and hides the parts and turns the navigator.
- [x] The sidebar's order (board 103): Settings › Sidebar and each heading's menu move, hide and show the sections, kept by `SaveSidebarOrder` and `SaveSidebarHidden`.
- [x] Drag and drop: what Wails and the webview allow, then its design (board 104). Built, branch `feat/drop-on-tags`: the app's files dropped onto a tag in Tags in this view or the tag manager get it, onto a medium in the sidebar's Medium it becomes their medium in place of the old one (`TagService.SetMedium`), one step of undo, no file on disk changed; Explorer's files only where the library has them (Go names them as the drag enters, `FileDrag.files`, and tags them on the drop from `data-drop-tag` and `data-drop-medium`), the label by the pointer saying how many are left out (`tagdrop.ts`, `internal/app/tagdrop.go`). The label by the pointer is the design system's DragHint, for every drop; ListRow and Table rows take a drop. An empty folder says files can be dropped there, and the keyboard help has a Mouse group (board 13).
- [ ] Pictures dragged from a web browser: their bytes saved as a new file in the open folder, through the gateway (board 104, D2, later).

The design canvas:

- [x] Easier to navigate, by flow: pages by flow, a Start here board, replaced boards on Earlier versions (branch `design/canvas-flows`).

Selecting several items, more boards (the owner, 2026-12-03; not Batches nor the file log; boards 107 to 109, to be agreed, branch `design/multi-select`):

- [ ] Duplicates: ticking several copies at once to keep or move to the recycle bin (board 107).
- [ ] The Queue's files that could not be processed: ticking several, to retry or show them (board 108).
- [ ] Review's files: Shift+click ticks the range, as in the browser (board 109).

The MCP server's scope is in phase 7 below.

### On request

- [ ] The owner's checks, only when the owner asks ([0039](adr/0039-measuring-performance-on-request.md)): timings on `J:\reflib-perf`, no dropped frame in a game, find similar under 200 ms, PixAI against WD on the owner's tags, the photo condition on real photos, memory in the tray, a borderless-window game held, a run from a copied folder on a clean machine, and the pause seen after a model's first load (likely cuDNN choosing its kernels).
- [ ] Phase 5's Done-when on the owner's machine: a new file gets a description within minutes while the owner is not gaming, a sentence finds images by their descriptions that the image vectors alone rank low, and nothing is sent off the machine.

### Phase 7: command line and MCP server

After the owner's list of 2026-12-03 ([ADR 0028](adr/0028-command-line-and-mcp-server.md)). `rl info` shows the description of phase 5.

- [x] The owner's answers to ADR 0028's questions (all as recommended) and boards 105 and 106's decisions; ADR 0028 accepted.
- [x] The app's local named pipe (`internal/platform`: current user only, no remote clients), beside the single-instance lock; `rl` starts the app in the tray when it is not running ([0040](adr/0040-the-app-keeps-running-in-the-tray.md)). Nothing but the app opens the databases.
- [x] `rl mcp`: a relay between standard input and output and the pipe; the app serves the MCP session with the official Go SDK (a row in `THIRD-PARTY-NOTICES.md` and `docs/build.md`). The tools of ADR 0028 only: eight reads (`library_info`, `search`, `get_file`, `get_thumbnail`, `list_tags`, `get_tag`, `find_similar`, `list_suggestions`) and four writes (`add_tags`, `remove_tags`, `answer_suggestions`, `request_description`), each write one undo step. No tool touches a file; `internal/mcp` gets no `Files` or `Platform`, held by the linter.
- [x] The "never send" rules MCP honours: folders and tags marked never to appear in an answer, in Settings › Privacy (board 106). This is the first part of [0016](adr/0016-privacy-local-and-remote-producers.md) that is built.
- [x] Settings › Assistants (MCP) (board 105): off until switched on, Read only or Read and tag, each tool its own switch, the client's settings to copy, the latest calls; thumbnails only; paths relative to the library folder; every answer recorded in the sent list (`sent_log`), shown in the viewer's info panel, and every call in `logs/mcp.jsonl`.
- [ ] `rl.exe`'s other commands through the same pipe (`rl mcp` is built; `rl help` lists only it): `ls`, `find`, `info`, `tags`, `similar`, `tag add`, `tag rm`, `status`; `--json` on every command.
- [ ] A documented, versioned JSON shape shared by the UI, the command line and MCP.
- [ ] A check on the owner's real samples of what phase 4e could not verify for want of them ([0056](adr/0056-stand-in-images-for-more-formats.md)): a Photoshop file saved without maximum compatibility, zip-compressed merged images, a 16 or 32-bit document's transparency; `.clip` files with a large canvas, a WebP preview or no preview row, `.cmc` projects.
- [ ] Last, the app's own name and icon, given by the owner: window, tray, icons, interface text, documents, the program and command names, `REFLIB_*` variables, the user agent, and the default data folder with a safe move or fallback for the existing library. The name is public from here on.

Earlier phases must keep this possible: queries and DTOs in the core, the search filter syntax parsed in Go, no dependency of the core on a window.

Done when an MCP client can search, read and tag files without seeing an excluded, hidden or never-send one, has no tool that changes a file, and each answer is in the sent list; and `rl ls -r --tags` on a library folder matches what the browser shows.

### Phase 8: the release

The last phase ([0058](adr/0058-release-installer-updates-and-languages.md)).

- [ ] A signed Windows installer; uninstall keeps the data folder unless asked.
- [ ] Automatic updates, with the owner's agreement per update.
- [ ] Czech as the second interface language: the choice in Settings, the translation, the layouts checked with the longer text, the text outside the web UI (tray menu, system dialogs), and whether the shipped tag and category names (media, subjects) are translated.
- [ ] The grid at 100, 150 and 200% scaling and on several monitors.
- [ ] NVIDIA's terms for fetching CUDA and cuDNN for another user, read.
- [ ] A scheduled backup of `library.db`, with a restore the owner starts from Settings; half built on the branch `feat/scheduled-backup`, which is kept for it. Today a copy is made only before a schema change (the last few kept), and the start-up window restores the newest sound copy when the quick check fails (board 44). The way there:
  - **Copy:** `VACUUM INTO`, as `backUp` already does (`internal/sqlitedb/migrate.go`), exported as `sqlitedb.BackUpAs(ctx, db, path, infix)`, with a `CopyTo` on `sqlitelib.Library`.
  - **Name:** a second name, `.scheduled-<when>.bak`. `Backups`, `BackupGlob` and `SoundBackup` take both names, so the start-up window restores from either. Each name is pruned on its own.
  - **Schedule:** on the pattern of `Cleanup` (`internal/app/cleanupsched.go`): due daily by default, caught up after the machine was off, held like other work, copied only after a quick check passes (next to `Integrity`), with a line on the Queue.
  - **Settings:** how often and how many kept, beside the clean-up; the scheduled copies' row in Settings › Storage.
  - **Restore from Settings:** the choice is written to the session and applied at the next start before opening, as the start-up window does (`sqlitedb.UseCopy`).
- [ ] `rl restore` over that backup.

Done when a clean Windows machine installs, updates and uninstalls the app, keeping the library.

### Accepted limits

Agreed with the owner; no work planned.

- "Found from" works per file, not per tag, and its lines show no counts.
- The Medium section's counts are not cached (timed on the 150k library only on request).
- The file log has no index, so a deep page can read all ten files (about 1 s).
- "Show only this action's entries" in the file log only for entries with an undo step (Go has no action filter).
- The details view keeps its own header, which sorts by several keys ([0035](adr/0035-sorting-by-several-keys.md)); the Table sorts by one. The import dialog's kind picker per level of folders stays a form, not a Table.

### Not doing, or later

Later, not designed: video (frames, aggregation, per-frame search); documents and text; a browser extension for one-click save; HEIC thumbnails ([0056](adr/0056-stand-in-images-for-more-formats.md)).

Linux, later (the owner, 2026-12-03; [0011](adr/0011-windows-first-portable.md)); the estimate is on the branch `docs/linux-port-plan`, kept for it:

- The Linux build: the worker, libvips and ONNX Runtime with CUDA for Linux, through `cmd/fetchdeps` and `deps.lock.json`; whether Wails v3 on WebKitGTK is good enough, checked first.
- `internal/platform` for Linux: the trash, folder watching, the tray, file icons, "Show in folder", the download origin from extended attributes, GPU use and game detection, the proxy, the single-instance lock, and for `rl`'s writes a Unix socket in place of the named pipe.
- What assumes Windows outside `internal/platform`: stored paths and drive letters, case-insensitive names, the UI splitting paths on `\` (`frontend/src/actions.ts`), interface text naming Explorer and the recycle bin.
- A Linux package beside the Windows installer.

Not doing: gallery-dl or any downloader, and reverse image lookup ([0032](adr/0032-no-reverse-lookup.md)); macOS ([0011](adr/0011-windows-first-portable.md)); reusing results across identical files; a Dialog with three actions; animated thumbnails; several separate libraries; library folders on network or removable drives; dragging files out to other programs; screen-reader support; telemetry.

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

None at the moment.

### Settled

Each is a proposal the owner can overturn.

| Question | Answer |
|---|---|
| The machine | GeForce RTX 3080 Ti (12 GB), Core i7-12700K, 128 GB, five SSDs and two hard disks. The data folder defaults to an SSD |
| Where is the image folder? | Any folder can be marked as a library folder; measurements take a folder as an argument |
| When are thumbnails made? | At once for a folder that is opened, library or not; pauses hold only the backlog |
| How are images described? | By Qwen3.5-2B (the default) or MiniCPM-V 4.6 in a local `llama-server` the app starts and stops (phase 5); an own server's address stays possible as a setting ([0008](adr/0008-two-tier-image-description.md)) |
| How are images downloaded today? | Mostly "Save as" in the browser, so the recorded origin is what Windows attaches. A browser extension is acceptable (later) |
| What are "tags from file"? | Metadata inside the image, and a file next to it with the same name (`.json`, `.txt`, `.yaml`) |
| Will the app be shared? | Later; nothing may block it: no hard-coded paths, notices kept, settings and data outside the program folder |
| Folder tiles | The count of files directly inside, once listed; no size |
| When the window closes | The app keeps running in the tray ([0040](adr/0040-the-app-keeps-running-in-the-tray.md)) |
| Are MCP answers recorded in the sent list? | Yes, like anything else that leaves the app; phase 7 builds the sent list with MCP ([0028](adr/0028-command-line-and-mcp-server.md)) |
| What may MCP do? | Only the app's own data: search, read tags, suggestions, descriptions, palettes, metadata and sources, find similar, add and take off tags, answer suggestions. Never move, copy, rename, delete or write a file, nor change settings or models ([0028](adr/0028-command-line-and-mcp-server.md)) |
| The second interface language | Czech, in phase 8 ([0058](adr/0058-release-installer-updates-and-languages.md)) |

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
| VRAM contention with other GPU work | Medium | The governor holds model work while other programs use the card; descriptions are pausable; models unload when idle |
| Language model invents names in the leftover resolver (phase 5) | High if unconstrained | Candidate list only; new names are proposals |
| Wails v3 and Preact 11 are both recent releases | Medium | Exact version pins; the Go core does not import Wails; the shell is thin |
| Scope: this is now a large project | High | Each phase is usable alone; every later phase is optional |
