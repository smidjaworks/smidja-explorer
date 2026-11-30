# Architecture decision records

Each record states one decision as it stands now: what is decided and why. When a decision changes, its record is edited in place; git keeps the history. Phase 0 of the [plan](../plan.md) tested the riskiest decisions; what each phase has built is in [phases](../phases.md).

Status: **Accepted** (the owner chose or agreed to it), **Accepted in principle** (the owner asked for the capability; the details are a proposal), **Proposed** (recommended, not yet confirmed).

| # | Decision | Status |
|---|---|---|
| [0001](0001-build-a-dedicated-reference-library.md) | Build a dedicated reference library app | Accepted |
| [0002](0002-go-wails-preact.md) | Go, Wails v3 and Preact 11 | Accepted |
| [0003](0003-sqlite-single-store.md) | SQLite as the store, in three files | Proposed |
| [0004](0004-thumbnail-cache-and-asset-handler.md) | Thumbnail store in one file, served on an HTTP route | Proposed |
| [0005](0005-worker-process.md) | Native work in a separate worker process, written in Zig | Accepted |
| [0006](0006-worker-protocol.md) | JSON lines over stdin/stdout | Accepted |
| [0007](0007-ml-runtime-without-python.md) | ML through ONNX Runtime (CUDA) and an HTTP model server, no Python | Accepted |
| [0008](0008-two-tier-image-description.md) | Two tiers of image description | Proposed |
| [0009](0009-source-capture.md) | Source capture at download time, enrichment for the backlog | Proposed |
| [0010](0010-typed-tags-and-character-identification.md) | Typed tags and character identification: eight kinds in two families (character, series, person, artist; medium, subject, general, meta), a character in several series, other names of one thing and one kind | Proposed |
| [0011](0011-windows-first-portable.md) | Windows first, Linux kept possible | Proposed |
| [0012](0012-evidence-and-merge-pipeline.md) | Raw evidence, then a re-runnable merge into tags: each name's kind stated or guessed, looked up by kind family, merged by trust; conflicts on medium only | Accepted in principle |
| [0013](0013-categorisation.md) | Categorisation as two facets, from embeddings; medium the only kind a file has one of | Accepted in principle |
| [0014](0014-model-management.md) | Models are downloaded and selected, not bundled | Accepted |
| [0015](0015-extractors-and-describers.md) | Extractors per file type, taggers and embedders per kind of content | Accepted |
| [0016](0016-privacy-local-and-remote-producers.md) | Producers are local or remote, and remote is off by default | Proposed |
| [0017](0017-storage-layout-and-query-strategy.md) | Storage layout and query strategy | Proposed |
| [0018](0018-build-and-dependencies.md) | Three toolchains, prebuilt native libraries | Proposed |
| [0019](0019-ui-to-app-communication.md) | Three channels between the UI and the app | Proposed |
| [0020](0020-explorer-navigation.md) | The app is a file explorer; library folders get the full pipeline | Accepted in principle |
| [0021](0021-activity-aware-background-work.md) | Background work yields to the user and to other programs | Accepted in principle |
| [0022](0022-tabs-and-window-chrome.md) | Tabs, drawn in place of the title bar | Accepted in principle |
| [0023](0023-ui-foundation-and-design-system.md) | The UI is built from the Atelier Paper design system | Accepted |
| [0024](0024-deleted-and-missing-files.md) | What happens to the records of deleted and missing files | Accepted in principle |
| [0025](0025-library-folder-rules-and-exclusions.md) | Where a library folder may be, and what it skips | Accepted |
| [0026](0026-thumbnail-sizes-and-on-screen-priority.md) | Two thumbnail sizes, and what is on screen is never held back | Accepted |
| [0027](0027-embeddings-in-their-own-file.md) | Embeddings in their own database file | Accepted |
| [0028](0028-command-line-and-mcp-server.md) | A command line and an MCP server over the same core | Proposed |
| [0029](0029-bun-and-sql-migrations.md) | Bun over SQLite, with the schema as SQL migrations | Accepted |
| [0030](0030-interface-languages.md) | The interface is ready for other languages; English only for now | Accepted |
| [0031](0031-stores-for-thumbnails-and-vectors.md) | The stores of `thumbs.db` and `vectors.db`: one package opens every file, no copy of a file that can be made again, half-precision vectors | Accepted |
| [0032](0032-no-reverse-lookup.md) | No image or hash is sent to a service to identify it; gallery-dl is an option, off by default | Accepted |
| [0033](0033-deleting-is-an-option-with-guards.md) | Deleting is an option, and only ever a trip to the recycle bin | Accepted |
| [0034](0034-tags-added-by-hand.md) | Tags added by hand are confirmed at once, around the merge, on one file or a selection, with a kind prefix in the field (`artist:`, …); the first tag manager renames, retypes, merges within a kind and deletes them, and keeps other names that name the same thing | Accepted |
| [0035](0035-sorting-by-several-keys.md) | Sorting by up to three keys; one default order, and a folder remembers its own | Accepted |
| [0036](0036-tags-with-a-description-matched-on-demand.md) | A tag can carry a description; images are matched to it on demand by embedding (phase 4, through the classifier's phrase rule), then Qwen (phase 5), as suggestions | Accepted in principle |
| [0037](0037-watching-library-folders.md) | Library folders and the open folder are watched with the system's change notices; a change lists the folder again | Accepted |
| [0038](0038-cleaning-up-thumbnails.md) | Thumbnails of files that are gone are deleted with their rows, and a sweep on a set interval catches the rest | Accepted |
| [0039](0039-measuring-performance-on-request.md) | The performance measurement runs only when the owner asks, outside the repository, never as a check | Accepted |
| [0040](0040-the-app-keeps-running-in-the-tray.md) | The app keeps running in the tray when its window is closed; `rl.exe` writes through it. The icon's states, its menu with the UI's text, the first close, two settings, the webview closed after 5 minutes hidden (board 33) | Accepted |
| [0041](0041-pinned-items-in-the-sidebar.md) | Pinned folders and files at the top of the sidebar, each with an icon and a tint of the owner's, kept in a `pins` table of `library.db` by row ID (board 34) | Accepted |
| [0042](0042-viewer-transforms.md) | The viewer turns, flips, zooms in steps and around the pointer, and goes full screen; a turn is kept per file in `library.db`, never written into the file (board 35) | Proposed |
| [0043](0043-sources-batches-and-file-identity.md) | Phase 2: a moved file is a missing one with the same size and MD5 (ties broken by name, folder, most recently missing, then the owner); sites from the recorded origin and a curated list; batches by a 10-minute gap, site and folder; the largest duplicate is suggested; Done-when on synthetic files | Accepted |
| [0044](0044-the-classifier-learns-rules-not-models.md) | The embedding model is frozen; the classifier learns a small rule per tag from the confirmed and rejected images (a centroid, then a linear classifier fitted in Go), stored in `library.db`, scores every stored vector, and starts zero-shot from describing phrases | Accepted |
| [0045](0045-phase-3-merge-review-and-search.md) | Phase 3: a tag set by hand stays outside the merge; confidence by trust per producer, noisy-OR capped per rank, suggestion at 0.6, unsure from 0.3, conflicts on medium only, a name in two kinds or through a suspect other name held at Not sure; lookup by kind family; unknown names reviewed first, then other names; the review items and their bulk actions; search syntax, a contentless FTS5 index (Japanese text not searched as words for now), the open folder and below by default; the tag manager's second half: suggested counts, possible duplicates, names from sites, ignored names (boards 4, 37 and 38) | Accepted |
| [0046](0046-phase-3b-views-undo-export-and-update-path.md) | Phase 3b: a saved view keeps the search line with tags by name; Favourites is a built-in collection, collections are ordered sets of any file; undo is one step per action, linear with redo, rows before and after logged in the change's transaction, 50 steps or 30 days, kept across a restart, a trip back out of the recycle bin through the shell; the export is one JSON Lines file per library (format version 2: a character's series as a list), matched by MD5 and size, imported as a merge, other names of another kind skipped and listed; a quick check of `library.db` at start after an update or an unclean end (boards 40 to 44) | Accepted |
| [0047](0047-phase-4-fast-models.md) | Phase 4: SigLIP 2 So400m/16 at 384 as the embedding model; taggers and embedders behind small Go interfaces (`Tagger`, `Embedder`), each model described by its catalogue entry, only the extractor and pre-processing per kind; PixAI v0.9 as the default tagger, WD EVA02-Large v3 beside it, JoyTag for photos by a condition on its role; the Gemma tokenizer in Go through `go-sentencepiece`, held to golden IDs; models in `models` next to the app, changeable in Settings; find similar as a plain scan; look-alike groups by cells and mutual neighbours; no text search by description in phase 4; the classifier's starting values and tables; the pause rules per class of work on NVML or Windows' GPU counters, the card freed at once; protocol version 2 (`embed` with an input kind); the supervisor's counts per model; tagger evidence as label indexes looked up by kind family, the 20-file gate before review items, the same census filling the stated kinds of 0049; model states and the known-answer check at install; no CPU fallback; `vectors.db` at 32 KB pages by a `sqlitedb` option; licences shown before download and in About | Accepted |
| [0048](0048-one-line-per-kind-of-background-work.md) | The Queue has one line per kind of background work (one per model in a role), each job reporting to one board in `internal/app`; held and paused worked out there, not per job; `jobs.progress` with every line at most once a second; the last 20 passes in memory as Recent activity and `jobs.activity`; the last finish of each line kept in `library.db`'s settings; failures by kind, all, or one model (board 6) | Accepted |
| [0049](0049-tag-identity-aliases-and-relations.md) | Tag identity: an other name (alias) is the same entity of the same kind, one tag per text, never made silently, and a stated kind is never crossed; a new kind person (who is shown: a cosplayer, a model) beside artist (who made it), and meta; a character in any number of series, stored; "Drawn by", "Cosplayed by" and the other relations computed from confirmed tags, with a note on when storing one would be worth it; artist, person, character and series take several per file, only medium is single-valued; a kind prefix in the tag field (`artist:`, `person:`, …), the same keys as search, an unknown prefix is text; "This is a different tag" and Other names to check repair wrong aliases, one undo step each (boards 4, 24, 26, 32, 38, 39, 43; [analysis](../tagging-analysis.md)) | Accepted |

Related: [component inventory](../components.md), [worker](../worker.md), [Wails part](../wails.md), [review](../review.md), [protocol](../design/protocol.md), [build](../build.md), [contracts](../../internal/contracts), [API](../../internal/api), [diagrams](../diagrams).
