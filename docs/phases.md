# Phases in brief

The short form of the [plan](plan.md#phases): what each phase delivers, what it needs before it can start, and how we know it is done. The plan has the full work lists.

| Phase | You get | Roughly | Status |
|---|---|---|---|
| 0 | Measurements and proofs; no app | Small | Checks open |
| 1a | An app to browse and view the image folders every day | Largest | Built; its "Done when" waits on phase 0 |
| 1b | A full file explorer | Medium | Built |
| 1c | Tags added by hand, and a filter by tag | Small to medium | Built |
| 1d | The app in the tray; pinned folders and files; turn, zoom and full screen in the viewer | Medium | Built: the tray, pins, the viewer's tools; memory in the tray measured only on request |
| 2 | Where each image came from; duplicates; safe renames | Medium | Built; its "Done when" holds as tests on synthetic files |
| 3 | Suggested tags, review, search, the tag manager | Large | Built |
| 3b | Saved views and collections, undo, export and the update path | Medium | Built |
| 4 | Automatic tags, suggestions learned from your examples, "find similar", groups | Large | Built; the owner's measurements and the comparison of taggers on request; the round of `next-phase.md` finishing |
| 4b | Tags that say what they name: artists apart from characters, a person kind for cosplayers and models, several series per character, several artists per file, kind prefixes in the tag field | Medium | Built |
| 4c | Hardening: what is built made solid, the owner's list of problems, failure paths, a backup of the library | Medium | Next |
| 4d | Find similar from every picture and from an outside image; search by a sentence; merging tags | Small to medium | Planned |
| 4e | Thumbnails and everything else for PSD, Clip Studio Paint and camera raw; colour palettes and search by colour | Medium to large | Planned; starts with research |
| 5 | Descriptions of every image by a local model (MiniCPM-V 4.6 or Qwen3.5-2B), searchable by words and meaning | Medium | Planned; starts with a spike |
| 6 | Video, documents, browser extension, HEIC, macOS | Not planned in detail | |
| 7 | The app's own name and icon; a command line (`rl ls`, `rl find`) and an MCP server | Small to medium | Design |
| 8 | The release: a signed installer, automatic updates, a Linux package, Slovak or Czech | Medium to large | Planned |

Sizes are relative to each other. No dates are set. The order is 4c, 4d, 4e, 5, 7, 8. The phase 0 targets are met on the synthetic library ([measured-targets.md](measured-targets.md)); the run on the real folder and the two targets that need the window are still to do.

## Phase 0: prove the risky parts

**Delivers:** a written result for every risk, a test corpus, a synthetic library of 150,000 files, and performance targets as measured numbers. Kept as app code: the base shell and the measuring tools (`cmd/synthlib`, `cmd/measure`).

**Checks still open:** ONNX Runtime loads with CUDA from a dependable source; a Wails v3 route feeds images to a grid and a 30 MB original to the viewer fast enough; a borderless-window game and per-process GPU use detected from Go; a 150,000-ID call is fast enough; the webview's largest scroll height; ONNX Runtime and the GPU pack in the lock file. The origin Windows records, the test corpus and the thumbnail sizes are left to real use.

**Needs:** a folder of real images to measure on (passed as an argument); prebuilt libvips, ONNX Runtime from NuGet, the Wails v3 tools.

**Done when:** every check has a written result and no risk for phase 1a is still unknown.

## Phase 1a: browse and view

**Delivers:** open any folder; tabs; folder tree and address bar; a fast grid, newest first, sorted by one key or by several; a viewer with flip and greyscale; delete to the recycle bin, once switched on; notes; library folders with exclusions; thumbnails in two sizes, made at once for what is on screen; the queue and settings screens; automatic pause for games and on battery, and one pause and resume button.

**Not in it:** tags, search, sources, models, rename, copy and move.

**Done when:** the phase 0 targets hold on the real folder, every state in the plan's table is drawn and reachable, and killing the worker loses no job.

## Phase 1b: full explorer

**Delivers:** rename, new folder, move, copy, cut and paste, and drag between folders; files dropped in from Explorer; pruning of unused visited folders; a media-only filter; list and details views; the files grouped by date (Today, Yesterday, ...) while sorted by a date; folders outside the library shown with all their subfolders; system icons; a portable build with licence notices.

**Done when:** every file operation leaves the database matching the disk, and the app runs from a copied folder on a clean machine.

The file operations and the expanded view of 50,000 files are checked by automated tests (`internal/app/rescan_test.go`, `internal/app/walks_test.go`; [plan](plan.md#phase-1b-full-explorer)); the copied folder on a clean machine is checked by hand.

## Phase 1c: tags by hand

**Delivers:** tags added and taken off by hand, on one file in the viewer and on a selection; a list of existing tags while typing, and new tags made in place; a filter by tag and the tags in the sidebar ([ADR 0034](adr/0034-tags-added-by-hand.md)); a description on each tag, for the matching of phase 4 ([ADR 0036](adr/0036-tags-with-a-description-matched-on-demand.md)).

**Also in it, agreed later:** a first tag manager for tags made by hand (board 32): rename, kind, a character's series, aliases, merge, delete.

**Not in it:** suggestions and their review, search, undo.

**Done when:** 500 files can be tagged in one selection and found again by that tag.

Checked by an automated test, with a rename of their folder in the app between (`internal/app/tagselection_test.go`).

## Phase 1d: tray, pins and the viewer's tools

**Delivers:** the app going on in the tray when its window is closed, with an icon that shows the state of the background work, a menu to open, pause and quit, a question at the first close, and the choice to start with Windows ([ADR 0040](adr/0040-the-app-keeps-running-in-the-tray.md), board 33); folders and files pinned at the top of the sidebar with an icon and a tint of the owner's ([ADR 0041](adr/0041-pinned-items-in-the-sidebar.md), board 34); quarter turns kept per file, a vertical flip, zoom in steps and around the pointer, a navigator and full screen in the viewer ([ADR 0042](adr/0042-viewer-transforms.md), board 35).

**Needs:** phase 1a only, and the owner's agreement to the three boards.

**Not in it:** `rl.exe` starting the app (phase 7); finding a pin's folder moved outside the app (phase 2's file identity).

**Done when:** the window can be closed and opened again from the tray while thumbnails are made, a pinned folder still opens after it is renamed and moved in the app, and a file turned once opens turned after a restart, its bytes unchanged.

## Phase 2: sources

**Delivers:** where each file came from, read from what Windows recorded at download, from file names and from files next to the image (`.txt`, `.json`, `.yaml`); batches of downloads; exact and near duplicates with merge; a file moved or renamed outside the app keeps its notes (the same size and the same hash make the same file).

**Needs:**

| From | What |
|---|---|
| Phase 1a | Hashes and metadata already stored by the first pass |
| A design note | Settled in [0043](adr/0043-sources-batches-and-file-identity.md) |

**Done when:** automated tests on synthetic files show the right site wherever an origin was recorded or the name tells it, and renaming or moving a tagged folder outside the app loses nothing.

## Phase 3: tags and search

**Delivers:** typed tags and aliases; the merge of evidence into suggestions; the review screen; search by tag and text; the tag manager's second half (suggested counts, possible duplicates, site-tag mapping).

**Needs:**

| From | What |
|---|---|
| Phase 2 | Evidence from sources and sidecar files |
| A design note | The confidence formula; whether a manual tag is evidence; search syntax |
| Design | Search results |

**Not in it:** saved views, favourites and collections; undo; export and the update path (phase 3b).

**Done when:** 500 files get suggestions from their evidence, can be reviewed, and are found again by tag and by text.

## Phase 3b: views, undo and export

**Delivers:** saved views, favourites and collections; undo for tag and file operations; an export of the owner's work in one file, imported on another machine; the update path between versions (an integrity check at start, and a repair that rebuilds from the backup once it exists).

**Needs:**

| From | What |
|---|---|
| Phase 3 | Tags, the merge and search, which views and the export are made of |
| A design note | What undo covers and for how long; the shape of favourites and the export: [ADR 0046](adr/0046-phase-3b-views-undo-export-and-update-path.md), proposed, boards 40 to 44 |

**Done when:** a tagging of 500 files is undone in one step, and the library is restored on another machine from the export.

## Phase 4: fast models

**Delivers:** the model manager and GPU pack, with each licence shown before download and in About; models in `models` next to the app, changeable in Settings; automatic tags (PixAI by default, JoyTag on photos) and embeddings (SigLIP 2) for every image, behind one tagger interface ([ADR 0047](adr/0047-phase-4-fast-models.md)); "find similar" and "find images like these"; categories and character suggestions from a small rule per tag, learned from the owner's confirmed and rejected images, the embedding model never trained ([ADR 0044](adr/0044-the-classifier-learns-rules-not-models.md)); "Suggest tags" and "Find images for this tag" from the descriptions of tags, when asked; groups of look-alike images; the full pause rules (other programs' GPU use, a program list, set hours, run now).

**Needs:**

| From | What |
|---|---|
| Phase 3 | Tags, the merge and the review screen |
| The machine | The RTX 3080 Ti (12 GB) with CUDA 13, driver R580 or newer; disk space for the models. Without a supported NVIDIA card the model features are off, with the reason: there is no CPU fallback |
| Downloads | The tagger and embedding models from Hugging Face; ONNX Runtime with CUDA |
| A design note | Settled in [0047](adr/0047-phase-4-fast-models.md); the pause thresholds and the classifier's numbers start from its values, measured on your machine and tags only when you ask |

**Done when:** the whole library is tagged and embedded in the background without a dropped frame in a game, and "find similar" answers in under 200 ms.

## Phase 4b: tag identity

**Delivers:** an other name is only another name of the same thing, of the same kind, and never made without the owner's answer; artists, characters, series and the new kind person (a cosplayer, a model: who is shown, beside the artist who made the image) kept apart; several artists per file and several series per character; a meta kind; "Drawn by", "Cosplayed by" and the other relations shown from the confirmed tags; a kind prefix in the tag field (`artist:xyz`, `person:`, …, the keys search takes); wrong other names found and repaired, one undo step each ([ADR 0049](adr/0049-tag-identity-aliases-and-relations.md)).

**Needs:**

| From | What |
|---|---|
| Phase 4 | The merge with the taggers, the name census, the review screen and the tag manager |
| A design note | Settled in [0049](adr/0049-tag-identity-aliases-and-relations.md); boards 4, 24, 26, 32, 38, 39 and 43 redrawn and agreed |

**Done when:** an artist kept as a character's other name stops being suggested as that character, the owner repairs it in one undo step, and a cosplay photo carries its person, character, series and photographer: as automated tests on synthetic files.

## Phase 4c: hardening

**Delivers:** what is built made solid before new features: the owner's list of what fails or is slow, fixed; the data race and the flaky test gone, `-race` on Windows; failure paths (corrupt files, a killed worker or app, a full disk, a missing folder) tested; a scheduled backup of `library.db` with a restore; the Queue's leftovers; the downloader's leftover code removed; stale checks and documents brought up to date.

**Needs:**

| From | What |
|---|---|
| The current round | Items A4 to A7 of `next-phase.md`, finished by the session building them |
| You | Your list of what hurts in daily use |

**Done when:** your list is closed, `-race` passes, each failure path has a test or a written reason, and a library is brought back from its backup.

## Phase 4d: find similar everywhere, search by a sentence, merging tags

**Delivers:** Find similar from every screen with a picture, as one shared action and a button on the tile; search with an image dropped or pasted from outside the library; search by a sentence, locally through SigLIP 2; merging several tags into one as one step of undo ([0055](adr/0055-find-similar-from-anywhere.md)).

**Needs:** phase 4's vectors; boards agreed first.

**Done when:** Find similar starts from a picture on every screen, an outside image finds its look-alikes, and a sentence finds pictures matching it.

## Phase 4e: more formats and colour

**Delivers:** PSD, Clip Studio Paint and camera raw files (DNG included) with thumbnails, tags, find similar and palettes, through a stand-in image per format ([0056](adr/0056-stand-in-images-for-more-formats.md)); a palette per image and search by colour: swatch, hex code, `color:`, "like this image's palette", the palette in the viewer ([0057](adr/0057-colour-palette-and-search-by-colour.md)); searching inside Japanese and Chinese text.

**Needs:** a research spike on the formats, written up first; boards agreed first.

**Done when:** a PSD, a `.clip` and a DNG file behave like a JPEG, and a colour search over 150,000 files answers in search's time.

## Phase 5: descriptions

**Delivers:** a description of every image by MiniCPM-V 4.6 (or Qwen3.5-2B) in a local `llama-server` the app starts and stops; descriptions in the viewer, in search and in `rl info`; description vectors joined with the image vectors when searching by a sentence; later the leftover resolver and the check of suggested tags ([0008](adr/0008-two-tier-image-description.md)). Nothing leaves the machine.

**Needs:** a spike on your card (speed, memory, the prompt, the text embedding model); the models' licences checked; boards agreed first.

**Done when:** a new file gets a description within minutes while you are not gaming, a sentence finds images by their descriptions, and nothing is sent off the machine.

## Phase 7: command line and MCP server

**Delivers:** first, the app's own name and icon from the owner, everywhere; then `rl.exe`, a console program with `ls`, `find`, `info`, `tags`, `similar`, `tag add`, `tag rm` and `status`, each with `--json`; and `rl mcp`, an MCP server so an assistant can list, search and read the library as a tool ([ADR 0028](adr/0028-command-line-and-mcp-server.md)); the app staying in the tray ([ADR 0040](adr/0040-the-app-keeps-running-in-the-tray.md)). `rl restore` over the backup of phase 4c.

| Needs | |
|---|---|
| From earlier phases | Tags and search (3); the backup (4c); vectors for `similar` (4). Captions appear once phase 5 is built |
| You | The name and the icon: SVG or a square PNG of at least 1024 px, and a simpler one for the tray |
| From the core | Queries and DTOs outside the Wails services; the search filter syntax parsed in Go |
| Decisions | Whether MCP answers go in the sent list |
| Privacy | MCP off until switched on; everything on the library except delete; library folders only; "never send" rules applied; thumbnails only |

**Done when:** `rl ls -r --tags` matches the browser, and an MCP client can search and read files without seeing an excluded one.

## Phase 8: the release

**Delivers:** a scheduled backup of the library with a restore from Settings; a signed Windows installer and a Linux package, automatic updates with your agreement, uninstall that keeps the library, Slovak or Czech as the second interface language, the grid checked at 100, 150 and 200% scaling ([0058](adr/0058-release-installer-updates-and-languages.md)).

**Needs:** the name and icon (phase 7); a signing certificate; a place to publish updates; NVIDIA's terms read; your choice of Slovak or Czech.

**Done when:** a clean Windows machine and a clean Linux machine install, update and uninstall the app, keeping the library.

## Later

Video, documents, a browser extension, tuning for hard disks, HEIC, macOS. None is designed.
