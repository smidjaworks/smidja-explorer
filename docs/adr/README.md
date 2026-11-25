# Architecture decision records

Decisions from the design discussion on 2026-11-22 and the UI design work of 2026-11-23, with the amendments made as the app was built. Phase 0 of the [plan](../plan.md) tested the riskiest ones; what each phase has built is in [phases](../phases.md).

Status meanings:

- **Accepted**: the owner chose or explicitly agreed to it.
- **Accepted in principle**: the owner asked for the capability; the details are a proposal.
- **Proposed**: recommended in the discussion, not yet explicitly confirmed.

| # | Decision | Status |
|---|---|---|
| [0001](0001-build-a-dedicated-reference-library.md) | Build a dedicated reference library app | Accepted |
| [0002](0002-go-wails-preact.md) | Go, Wails v3 and Preact 11 | Accepted |
| [0003](0003-sqlite-single-store.md) | SQLite as the store, in two files | Proposed |
| [0004](0004-thumbnail-cache-and-asset-handler.md) | Thumbnail store in one file, served by an asset handler | Proposed |
| [0005](0005-worker-process.md) | Native work in a separate worker process, written in Zig | Accepted |
| [0006](0006-worker-protocol.md) | JSON lines over stdin/stdout | Accepted |
| [0007](0007-ml-runtime-without-python.md) | ML through ONNX Runtime (CUDA) and an HTTP model server, no Python | Accepted |
| [0008](0008-two-tier-image-description.md) | Two tiers of image description | Proposed |
| [0009](0009-source-capture.md) | Source capture at download time, enrichment for the backlog | Proposed |
| [0010](0010-typed-tags-and-character-identification.md) | Typed tags and character identification | Proposed |
| [0011](0011-windows-first-portable.md) | Windows first, Linux kept possible | Proposed; amended: the WebView2 check at start, long paths, the portable folder and the licences |
| [0012](0012-evidence-and-merge-pipeline.md) | Raw evidence, then a re-runnable merge into tags | Accepted in principle; amended 2026-11-24 (evidence read from a file's bytes is dropped when they change) |
| [0013](0013-categorisation.md) | Categorisation as two facets, from embeddings | Accepted in principle |
| [0014](0014-model-management.md) | Models are downloaded and selected, not bundled | Accepted |
| [0015](0015-extractors-and-describers.md) | Extractors per file type, describers per kind of content | Accepted |
| [0016](0016-privacy-local-and-remote-producers.md) | Producers are local or remote, and remote is off by default | Proposed |
| [0017](0017-storage-layout-and-query-strategy.md) | Storage layout and query strategy | Proposed (two parts accepted); amended: the bootstrap file and the start-up window; moving the data folder, the old one kept |
| [0018](0018-build-and-dependencies.md) | Three toolchains, prebuilt native libraries | Proposed; amended 2026-11-25: fetched by `cmd/fetchdeps` from the lock file, no `build.zig.zon`, no CI yet |
| [0019](0019-ui-to-app-communication.md) | Three channels between the UI and the app | Proposed; amended 2026-11-25: the events that name files, as built, and the UI's check of revisions |
| [0020](0020-explorer-navigation.md) | The app is a file explorer; library folders get the full pipeline | Accepted in principle; amended 2026-11-25: the walk on demand and pruning; system icons and the media-only filter per folder; a visit is opening the folder |
| [0021](0021-activity-aware-background-work.md) | Background work yields to the user and to other programs | Accepted in principle |
| [0022](0022-tabs-and-window-chrome.md) | Tabs, drawn in place of the title bar | Accepted in principle; amended 2026-11-24 (the window without a title bar, checked; the tabs, as built) |
| [0023](0023-ui-foundation-and-design-system.md) | The UI is built from the Atelier Paper design system | Accepted |
| [0024](0024-deleted-and-missing-files.md) | What happens to the records of deleted and missing files | Accepted in principle; amended: the missing-files list as built; missing files keep their thumbnails |
| [0025](0025-library-folder-rules-and-exclusions.md) | Where a library folder may be, and what it skips | Accepted; amended: exclusions as built, hidden files |
| [0026](0026-thumbnail-sizes-and-on-screen-priority.md) | Two thumbnail sizes, and what is on screen is never held back | Accepted; amended: the backlog as built; the settings, the refill and the preview cache with its own lane; no placeholder answer, and the "thumbnail ready" event; eight requests with the worker, five for the backlog |
| [0027](0027-embeddings-in-their-own-file.md) | Embeddings in their own database file | Accepted |
| [0028](0028-command-line-and-mcp-server.md) | A command line and an MCP server over the same core | Proposed |
| [0029](0029-bun-and-sql-migrations.md) | Bun over SQLite, with the schema as SQL migrations | Accepted; amended 2026-11-25: the start-up dialogs |
| [0030](0030-interface-languages.md) | The interface is ready for other languages; English only for now | Accepted |
| [0031](0031-stores-for-thumbnails-and-vectors.md) | The stores of `thumbs.db` and `vectors.db`: one package opens and migrates every file, no copy of a file that can be made again, vectors at half precision | Accepted; amended: the table of previews; the clean-up of `thumbs.db` with incremental vacuum |
| [0032](0032-no-reverse-lookup.md) | No reverse lookup: no image or hash is sent to a service to identify it. gallery-dl is an option in settings, off by default | Accepted |
| [0033](0033-deleting-is-an-option-with-guards.md) | Deleting is an option, and only ever a trip to the recycle bin | Accepted |
| [0034](0034-tags-added-by-hand.md) | Tags added by hand: confirmed at once, around the merge; on one file and on a selection; built before phase 2 | Accepted; built in phase 1c (amendment of 2026-11-24) |
| [0035](0035-sorting-by-several-keys.md) | Sorting by up to three keys, each with its direction; one default order, and a folder remembers its own | Accepted; built in phase 1a (amendment of 2026-11-24) |
| [0036](0036-tags-with-a-description-matched-on-demand.md) | A tag can carry a description; images are matched to it by embedding, then checked by Qwen, when asked; the result is a suggestion | Accepted in principle; the description stored from 1c (amendment of 2026-11-24) |
| [0037](0037-watching-library-folders.md) | Library folders are watched with the system's own change notices behind the platform interface; a change lists the folder again | Accepted; amended 2026-11-24: the open folder is watched too |
| [0038](0038-cleaning-up-thumbnails.md) | Thumbnails of files that are gone are deleted where the rows go, and a sweep catches the rest on an interval set in the app (day, week, month) | Accepted |
| [0039](0039-measuring-performance-on-request.md) | The performance measurement runs only when the owner asks, in its own folder outside the repository, never as a check | Accepted |
| [0040](0040-the-app-keeps-running-in-the-tray.md) | The app keeps running in the system tray when its window is closed; no service; `rl.exe` writes through it | Accepted in principle |

Several accepted records build on proposed ones. 0005, 0006 and 0007 are accepted for what the owner decided (Zig worker, pipes, no Python, CUDA); the build details in 0018 are still a proposal that phase 0 tests.

Changed after the first draft:

- **0002** moved from Wails v2 to v3 and names Preact 11, at the owner's decision.
- **0001** was widened by 0020: any folder can be browsed, not only chosen library folders.
- **0005** now puts the worker in Zig with two small C shims; the first draft had it in Go with cgo.
- **0018**, **0005** and **0007** were corrected after a fact-check on 2026-11-22: Zig 0.17 has no `@cImport`, the ONNX Runtime GitHub repository was unreachable, and gallery-dl is published on Codeberg.
- **0004** now stores thumbnails in one SQLite file; the first draft used one file per thumbnail. 0026 adds a second size.
- **0008**, **0009**, **0011**, **0014**, **0019**, **0020** and **0021** carry dated amendments from the owner's answers of 2026-11-23. **0004**, **0012** and **0017** were edited in place for the two thumbnail sizes ([0026](0026-thumbnail-sizes-and-on-screen-priority.md)) and `.yaml` sidecars.
- **0003** now describes two database files; 0027 adds a third for embeddings; 0029 says how the Go code reads and writes it and how its schema changes.
- **0029** carries an amendment of 2026-11-23: the second migration adds the rest of the data model; and one of 2026-11-25: the start-up dialogs for a database newer than the app and for one that needs an update, with the copy put back on a failure.
- **0030** carries an amendment of 2026-11-23: errors carry a reason and values beside the code.
- **0009** now separates capture from enrichment and stops bundling gallery-dl.
- **0032** drops reverse lookup and makes gallery-dl an option; 0009, 0010, 0012 and 0016 carry an amendment of 2026-11-24 for it.
- **0033** makes deleting an option and binds it to the recycle bin; 0024 carries an amendment of 2026-11-24 for it. 0033 carries an amendment of 2026-11-24 for copying and moving: nothing is replaced by itself, Replace is a trip to the bin behind the switch, and a move to another drive is Windows' own.
- **0024** carries a second amendment of 2026-11-24: a rename in the app keeps the row, and sets aside a hidden row that held the name.
- **0021** carries an amendment of 2026-11-25: a switch in the settings for each of the two holds of phase 1a, the full-screen program and the battery.
- **0034** answers what a tag added by hand is and moves tagging by hand before phase 2; 0010 and 0012 carry an amendment of 2026-11-24 for it.
- **0035** makes the order of a folder a list of keys; 0017 and 0020 carry an amendment of 2026-11-24 for it.
- **0025** carries an amendment of 2026-11-24 on library folders inside one another and on when a library folder is walked, and two of 2026-11-25: the exclusions as built, and the mark that hides hidden and system files unless the setting shows them.
- **0036** gives a tag a description and matches images to it on demand; 0008, 0010, 0012 and 0013 carry an amendment of 2026-11-24 for it.
- **0026** carries an amendment of 2026-11-24 on the thumbnail backlog as built: two lanes, one read per file, the pause, and where its pill sits until the tab strip exists.
- **0026** carries a second amendment, of 2026-11-25: the thumbnail size and quality settings, the refill after a change, the grid's choice of the large size, and the preview cache with its own lane in the worker; 0031 carries one of the same day for the table of previews in `thumbs.db`.
- **0031** carries a second amendment of 2026-11-25: rows of `thumbs.db` whose file is gone are deleted where the rows go and by a scheduled sweep, and the file has `auto_vacuum = INCREMENTAL` so the room goes back to the disk in short steps; 0024 carries one of the same day saying missing files keep their thumbnails until removed.
- **0037** chooses how library folders are watched: `Platform.Watch`, built on Windows now; it replaces the last point of 0025's amendment of 2026-11-24. An amendment of the same day watches the open folder too.
- **0038** gathers the thumbnail clean-up into one decision; the storage details stay in 0031's amendment of 2026-11-25. **0039** records when the performance measurement may run.
- **0040** answers how background work goes on without the window, and the open question of 0028 on writes with the app closed: the app runs in the tray and `rl.exe` starts it.
- **0019** and **0026** carry an amendment of 2026-11-25: `thumbs.ready` and `tags.changed` are sent through a hub that gathers file IDs, the UI reads what it shows again after a gap in the revisions, and the thumbnail route has no placeholder answer, since the request is the wait; 0004 carries a note of the same day for it.
- **0026** carries one more amendment of 2026-11-25, from the measured targets: eight requests with the worker, five of them for the backlog.
- **0020** carries an amendment of 2026-11-25 for phase 1b: the walk on demand behind the expanded view of a folder outside the library, and pruning of folders not visited for 30 days. A later amendment of the same day makes a visit only the opening of the folder, not a listing of its parent, and has a pass delete in parts.
- **0011** carries an amendment of 2026-11-25 on the WebView2 check at start: the runtime is looked for before anything else, and a system message box offers the download when it is missing.
- **0017** carries two amendments of 2026-11-25: the bootstrap file `data-folder.json`, a chosen folder that is never made and the start-up window; and moving the data folder, with the old one kept.
- **0012** carries a further amendment of 2026-11-24: evidence read from a file's bytes is dropped when they change.
- **0022** carries two amendments of 2026-11-24: the window without a title bar, checked, and the tabs as built in phase 1a. **0024** carries one of the same day for the missing-files list as built. **0034**, **0035** and **0036** carry one each on what was built.
- **0011** carries an amendment of 2026-11-25 on long paths: what works past 260 characters, and the two operations the shell refuses (the recycle bin, opening with the default program), which answer with a reason.
- **0011** carries an amendment of 2026-11-25 on the portable folder, the generated list of licences and the licences page; **0020** one on the system icons and the media-only filter remembered per folder (phase 1b).

Related documents: [plan](../plan.md), [component inventory](../components.md), [the worker](../worker.md), [the Wails part](../wails.md), [design review](../review.md), [worker protocol](../design/protocol.md), [build and dependencies](../build.md), [Go contracts](../../internal/contracts), [UI call surface](../../internal/api), diagrams in [docs/diagrams](../diagrams).
