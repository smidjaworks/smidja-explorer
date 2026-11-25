# Phases in brief

Date: 2026-11-23. The short form of the [plan](plan.md#phases): what each phase delivers, what it needs before it can start, and how we know it is done. The plan has the full work lists.

| Phase | You get | Roughly |
|---|---|---|
| 0 | Measurements and proofs; no app | Small |
| 1a | An app to browse and view the image folders every day | Largest |
| 1b | A full file explorer | Medium |
| 1c | Tags added by hand, and a filter by tag | Small to medium |
| 2 | Where each image came from; duplicates; safe renames | Medium |
| 3 | Suggested tags, review, search, the tag manager | Large |
| 4 | Automatic tags, "find similar", groups | Large |
| 5 | Saving from a web address; Qwen captions | Medium |
| 6 | Video, documents, browser extension, Linux, other interface languages | Not planned in detail |
| 7 | A command line (`rl ls`, `rl find`) and an MCP server | Small to medium |

Sizes are relative to each other. No dates are set.

Status on 2026-11-25: phases 1a, 1b and 1c are built, item by item in the [plan](plan.md#phase-1-browser). Phase 0 still has checks open. The phase 0 targets are met on the synthetic library ([measured-targets.md](measured-targets.md)); the run on the real folder and the two targets that need the window are still to do, so 1a is not yet done by its own test.

## Phase 0: prove the risky parts

**Delivers:** a written result for every risk, a test corpus, a synthetic library of 150,000 rows, and performance targets as measured numbers. Nothing here is kept as app code, except the base shell the owner chose to keep and the measuring tools (`cmd/synthlib`, `cmd/measure`).

**Checks:** Zig links libvips and thumbnails real files; ONNX Runtime loads with CUDA; a Wails v3 route feeds images to a grid fast enough; the window works without a title bar; files dropped from Explorer arrive; game detection and per-process GPU use from Go; fixed drives told apart from network and removable ones; both thumbnail sizes measured; the origin Windows records on a downloaded file is readable; a 150,000-ID call is fast enough; a file watcher survives a folder of 150,000 files.

**Needs:**

| From | What |
|---|---|
| You | A folder of real images to measure on (any folder; it is passed as an argument) |
| The machine | 64-bit Go (the installed one is 32-bit), Zig, Node, the NVIDIA driver |
| Downloads | Prebuilt libvips, ONNX Runtime from NuGet, the Wails v3 tools |

**Done when:** every check has a written result and no risk for phase 1a is still unknown.

## Phase 1a: browse and view

**Delivers:** the app you use daily. Open any folder; tabs; folder tree and address bar; a fast grid, newest first, sorted by one key or by several; a viewer with flip and greyscale; delete to the recycle bin, once it is switched on in the settings; notes; library folders with exclusions; thumbnails in two sizes, made at once for what is on screen; the queue and settings screens; automatic pause for games and on battery, and one pause and resume button.

**Needs:**

| From | What |
|---|---|
| Phase 0 | All results; the chosen file watcher; the fixed perceptual hash |
| Design | The design system ported to Preact (25 components); all 1a screens are drawn (boards 1 to 3, 6 to 8, 13 to 21, 28 and 29) |
| Design system | Tabs with stable identity and a slot for the status pill. (A third action on Dialog is skipped for now, owner 2026-11-25; [review.md](review.md) #17) |
| You | Nothing blocking |

**Not in it:** tags, search, sources, models, rename, copy and move.

**Done when:** the phase 0 targets hold on the real folder, every state in the plan's table is drawn and reachable, and killing the worker loses no job.

## Phase 1b: full explorer

**Delivers:** rename, new folder, move, copy, cut and paste, and drag between folders; files dropped in from Explorer; pruning of unused visited folders; a media-only filter; list and details views; folders outside the library shown with all their subfolders; system icons; a portable build with licence notices.

**Needs:**

| From | What |
|---|---|
| Phase 1a | Everything; no change to the protocol, and one column in the database (`dirs.shows`) |
| Design | Copy and move progress, the name-clash dialog, new folder, list and details views (drawn: boards 22 and 23) |

**Done when:** every file operation leaves the database matching the disk, and the app runs from a copied folder on a clean machine.

## Phase 1c: tags by hand

**Delivers:** tags added and taken off by hand, on one file in the viewer and on a selection; a list of existing tags while typing, and new tags made in place; a filter by tag and the tags in the sidebar ([ADR 0034](adr/0034-tags-added-by-hand.md)); a description on each tag, for the matching of phase 4 ([ADR 0036](adr/0036-tags-with-a-description-matched-on-demand.md)).

**Needs:**

| From | What |
|---|---|
| Phase 1a | The viewer, the selection, the context menu. Not 1b and not phase 2 |
| Design | Boards 24 and 26 |

**Not in it:** the tag manager, suggestions and their review, search, undo.

**Done when:** 500 files can be tagged in one selection and found again by that tag.

## Phase 2: sources

**Delivers:** where each file came from, read from what Windows recorded at download, from file names and from files next to the image (`.txt`, `.json`, `.yaml`); batches of downloads; exact and near duplicates with merge; a file moved or renamed outside the app keeps its notes (the same size and the same hash make the same file).

**Needs:**

| From | What |
|---|---|
| Phase 1a | Hashes and metadata already stored by the first pass |
| A design note | How a moved file is recognised; the rule that splits batches; which sites' file names are parsed |
| You | A look at a sample of results, to confirm the sites are right |

**Done when:** 200 real files show the right site wherever an origin was recorded, and renaming a folder in Explorer loses nothing.

## Phase 3: tags and search

**Delivers:** typed tags and aliases; the merge of evidence into suggestions; the review screen; search by tag and text; the tag manager; saved views and collections; undo; export; the update path between versions.

**Needs:**

| From | What |
|---|---|
| Phase 2 | Evidence from sources and sidecar files |
| A design note | The confidence formula; whether a manual tag is evidence; search syntax; what undo covers |
| Design | Tag editor on a selection, search results, saved views |
| You | Whether to cut this phase in two (tags and search first, the rest after) |

**Done when:** 500 files can be tagged, found again, the tagging undone in one step, and the library restored on another machine.

## Phase 4: fast models

**Delivers:** the model manager and GPU pack; automatic tags and embeddings for every image; "find similar"; categories; character suggestions; "Suggest tags" and "Find images for this tag" from the descriptions of tags, when asked; groups of look-alike images; text search by description; the full pause rules (other programs' GPU use, a program list, set hours, run now).

**Needs:**

| From | What |
|---|---|
| Phase 3 | Tags, the merge and the review screen |
| The machine | The RTX 3080 Ti (12 GB) with CUDA; disk space for the models |
| Downloads | The tagger and embedding models from Hugging Face; ONNX Runtime with CUDA |
| A design note | Which models; the clustering method; the tokenizer in Go; the pause thresholds measured on your machine |

**Done when:** the whole library is tagged and embedded in the background without a dropped frame in a game, and "find similar" answers in under 200 ms.

## Phase 5: capture and captions

**Delivers:** paste a post's address and the images arrive with source and site tags; privacy rules with a list of everything sent; captions from Qwen for new files and, as a pausable job, for the backlog; Qwen checking the suggested tags of the files it is asked about.

**Needs:**

| From | What |
|---|---|
| Phase 4 | The model screens and the governor |
| You | Your Qwen API running: its address, model name and request shape; sign-ins for sites that need them, kept in the downloader's own settings |
| Downloads | gallery-dl, fetched when the owner asks and switched on in settings |
| A design note | Privacy defaults |

**Done when:** a pasted address lands in the library with its source, a new file gets a caption from your server, and the sent list shows that nothing excluded left the machine.

## Phase 7: command line and MCP server

**Delivers:** `rl.exe`, a console program with `ls`, `find`, `info`, `tags`, `similar`, `tag add`, `tag rm` and `status`, each with `--json`; and `rl mcp`, an MCP server so an assistant can list, search and read the library as a tool ([ADR 0028](adr/0028-command-line-and-mcp-server.md)). Last of all, a scheduled backup of `library.db` with a restore command (moved here by the owner on 2026-11-25).

| Needs | |
|---|---|
| From earlier phases | Tags and search (3); vectors for `similar` (4); captions (5). Not phase 6 |
| From the core | Queries and DTOs outside the Wails services; the search filter syntax parsed in Go |
| Decisions | Whether the command line may write with the app closed; whether MCP answers go in the sent list |
| Privacy | MCP off until switched on; "never send" rules applied; thumbnails only |

**Done when:** `rl ls -r --tags` matches the browser, and an MCP client can search and read files without seeing an excluded one.

## Later

Video, documents, a browser extension, tuning for hard disks, a Linux build. Outside the numbered phases: the installer with signing and updates, once the app is shared. None is designed.
