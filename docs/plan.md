# smidja explorer: what is open

What is built is described by its [ADRs](adr/README.md) and, file by file, in each package's doc comment (the map: [AGENTS.md](../AGENTS.md#where-things-are)); git keeps the work lists. This plan keeps only what is open. [phases.md](phases.md) is the one-table summary; [build.md](build.md) has the build and what is on disk, the databases among it. Each item is design-first: its board is agreed with the owner before code.

Status: phases 0 to 5, the owner's lists of 2026-12-03 and 2026-12-04, phase 7 (the MCP server, `smidja`'s commands, the name smidja explorer and its icon), most of phase 8, the structured log, the local metrics, the extensions through milestone M4 (pictures and charts) and the app's side of their marketplace are built, and M1 is reached (its live check passes in the sandbox). The review of 2026-12-04 is done. Next: the extensions' M2 and M3 live checks and milestone M5, the rest of phase 8, and the reviews of 2026-12-08.

## Waiting on the owner

- **Real sample files** of what phase 4e could not verify ([0056](adr/0056-stand-in-images-for-more-formats.md)): a PSD saved without maximum compatibility, zip-compressed merged images, a 16 or 32-bit document's transparency; `.clip` files with a large canvas, a WebP preview or no preview row; `.cmc` projects; `.pur` boards with several pictures, crops and notes, without a thumbnail, and of PureRef 1.
- **A PureRef board drawn whole** ([0056](adr/0056-stand-in-images-for-more-formats.md)), from the pictures and places in its database, in place of its 256-pixel thumbnail: needs those samples, and a way to read a database of any size without loading it into memory.
- **NSIS 3 installed** (`winget install NSIS.NSIS` or `scoop install nsis`), so `wails3 task installer` can compile; then the install, update and uninstall checked on a clean Windows 11 machine ([build.md](build.md#the-installer)).
- **The release signing key**: the Ed25519 key the updates check `SHA256SUMS` with, and the repository public under the app's name for the updates' address ([build.md](build.md#the-updates-address-and-key)). Later, a code-signing certificate for the installer.
- **Antivirus exceptions**: Windows Defender flags `internal/palette`'s test program as a false positive; find what trips it or report it to Microsoft.
- **`npm install`** is refused on this machine (403 on `typescript7`); worktrees copy `frontend/node_modules` meanwhile. Can the policy allow it?
- **The owner's checks, on request only** ([0039](adr/0039-measuring-performance-on-request.md)): timings on `J:\reflib-perf`, no dropped frame in a game, find similar under 200 ms, PixAI against WD on the owner's tags, the photo condition on real photos, memory in the tray, a borderless-window game held, a run from a copied folder on a clean machine, the pause after a model's first load; phase 5's Done-when (a new file described within minutes while not gaming, a sentence finding images the image vectors rank low, nothing sent off the machine); board 111's tags from descriptions on test folders with the real text model.
- **Live checks in Windows Sandbox** ([0073](adr/0073-live-checks-in-a-sandbox.md)): the sandbox is on, and `smoke`, the marketplace's `market` (10.5), Compare's `compare` (board 220, picked by keys on the grid), the keyboard's and screen reader's `a11y` (F6, the folder tree, the names of tiles and menu items) and the dead-link checker's `m1` (step 2.7 of [the implementation plan](design/extensions-implementation.md), on `cmd/fakesites`' folder) pass there (2026-12-11), with WebView2, UI Automation across the web view's own top-level window and ffmpeg's `gdigrab`. The sandbox has no Docker, so `m1` runs the checker's Go code as an `exe` extension; its image passes the conformance check on the host. Next, the checks by hand below that need keys, clicks, drags or a system dialog can become checks in `build/livecheck/checks`, and so can the installer's install and uninstall on a clean Windows.
- **The owner's checks by hand in the built app**, which no agent can do live: the context menus' key hints and a few shortcuts in the browser and the viewer; a file dropped from Explorer and a system dialog over the window, since the Windows code moved to `internal/platform/windows`; a picture dragged in from a real browser (board 136); the drags inside the window ([0022](adr/0022-tabs-and-window-chrome.md)): a tile onto a tree folder (plain, with Ctrl, with Shift), a Settings row reordered, a tab, a pin, a collection row, a file onto a tag and onto a medium, Escape cancelling with the viewer left open.
- **A C compiler** (gcc or clang) for the race detector over the job runner: `zig cc` does not link Go's race runtime.

## Open work

### The owner's ideas of 2026-12-06

The rest of the list (`ideas.md`, the owner's, not in git) is built: the drag inside the window (#12, [0022](adr/0022-tabs-and-window-chrome.md)), Tools on the tabs' middle line (#11), conflicts answered per picture (#3, board 152), the grid's spacing (#1, board 154), changes made outside the app in the file log (#10, board 155), a face declined or drawn (#9, board 156), In the pictures (#8, #13, board 153), a person searched by name (#4, board 159), Escape back to the tab (#2), Review after the last answer (#6), the files already in the library folder tagged by an import (#7, board 219), the picked files compared side by side (board 220), files and folders marked NSFW by hand and hidden by one switch (#5, [0079](adr/0079-files-and-folders-marked-nsfw.md), boards 232 to 234).

### From the reviews of 2026-12-08

The UX review's findings not yet built (its report was a scratch file; each item needs a look at the screen before a fix):

- Keyboard and screen readers: the focus order and names of the tool screens' controls past the browser, the Queue and Models (the live check `a11y` saves what UI Automation sees of a screen; add a `tree` step per tool screen and read it).
- The Queue: whether a held card should say only Held, with the reason said once in the summary, is the owner's to decide on board 61, which draws "Held: <reason>" on every held card (H10).

### Tags and descriptions

- The tags from descriptions are scored by the owner's answers from 50 (board 134, [0036](adr/0036-tags-with-a-description-matched-on-demand.md)); to see with the real text model whether a tenth more answers is the right moment to fit again, and whether the floor of 0.3 should follow the fit.
- Later: find similar by the descriptions' vectors as well as the images', either or both joined ([0059](adr/0059-model-contracts-and-search-by-meaning.md) §4).

### Recognising a person by face

Built: [0065](adr/0065-recognising-a-person-by-face.md), boards 146, 147, 156 and 159; the Faces view, named People, and the groups of unnamed faces, [0070](adr/0070-the-faces-view-and-groups-of-unnamed-faces.md), boards 151, 163 and 212 to 214 (canvas page Tags and review: Not a face on many faces and the row Marked not a face, Yes and Not side by side with Y and R in the viewer, a person with Recognise by face off). Open:

- The face pipeline, [0074](adr/0074-the-face-pipeline.md) ([plain account](faces.md)): built. YuNet looks through tiles and keeps a score from 0.7; turns, the shape check, the mirrored view and several centres are built and off. Open: a set of drawings and patterns for the shape check, and one of people in several looks for the centres, before either is turned on.
- Images for a tag still ranks by the whole picture (`TagMatches` has no face rule).
- The count beside a person tag is of the files of its Review groups that have a face's evidence, read through `ReviewService.Groups` with Found from set to the face model, not a count of its own.
- This is… with a new name is up to three steps of undo (the tag, the switch, the answer).
- The People page: the note of board 151's section 11 (shown once under the first group, with Got it); a toast of its own for two groups kept apart (it reads as a face taken out).
- Not built, as nothing asks for them: taking back one Not the same person but by undo (`ClearFacesApart`), and a face's group read from the store (`FaceGroupOf`); the view reads the job's groups in memory.

### Video and file groups

Asked for by the owner on 2026-12-16. Analysed, with what ffmpeg and the web engine can do checked on generated files: [0082](adr/0082-video-thumbnails-playing-and-hover.md) and [0083](adr/0083-file-groups.md); the rest of 0082 and all of 0083 to agree. Then, each with its board first where it shows on screen:

1. Thumbnails and the length of videos: by ffmpeg alone, nothing of Windows' own; the one on `PATH`, or the video pack, an optional download straight from BtbN, the patent question read before the release (0082 §1). Video as a medium (0082 §4). Boards 253 (Browse), 254 (Viewer) and 255 (Settings), agreed. The steps, with those of 3: [design/video-implementation.md](design/video-implementation.md).
2. `/file/` answering a video in pieces, then the viewer playing videos (0082 §2). To check first in the built app: a file of several GB, and HEVC.
3. A short preview on hover, made by ffmpeg on the first hover and kept, with its own switch (0082 §3); needs 1, not 2.
4. File groups: the adapters and the file operations in place of the companions, then one tile per group, and Group as one file by hand (0083 §1 to §4).
5. The subtitles of a video's group while it plays (0083 §5); needs 2 and 4.

### Animated previews in the grid

Built: [0068](adr/0068-animated-previews-in-the-grid.md), board 150 (canvas page Browse). Open:

- A GIF and an animated WebP playing on hover, with a setting, asked for again by the owner on 2026-12-16: built (Settings › Thumbnails, "Play animations in the grid", on by default; still while Windows' animation effects are off). To check in the built app that they play.
- Later, each with its own decision: stepping through frames in the viewer, APNG, animated AVIF and JPEG XL, an animation at the large thumbnail's size.

### A photo's location

[0067](adr/0067-showing-a-photos-location.md), board 149 (canvas page Viewer). Built: the part Location in the viewer's panel on a photo whose metadata gives a place. Decided by the owner: no Open in maps, the app only shows that a place is there; an assistant (MCP) is never told a picture's position, while `smidja`, the owner's own command, gives it (0067 §5, §6). Open:

- Later, each with a board first: search and filter by place, a map of the library, grouping by place.

### Sequences and metadata files

- The layout as a clue among the sequences' clues ([0061](adr/0061-sequences-and-metadata-files.md)): the stored layouts of [0077](adr/0077-alike-by-layout.md) (board 221, built: Alike by Layout in Find similar, Why it is here with the two layouts, a line in a look-alike group's Why) are not yet weighed by the sequence finder. Later, with its own board: a page of layout groups.
- Other tools' `.xmp` read as evidence (`dc:subject`, `lr:hierarchicalSubject`, `dc:description` as a producer's claims, the merge weighing them; [0066](adr/0066-one-model-of-a-files-facts.md)); `picture.xmp` beside raw files as a choice; "metadata files out of date" with Write again, once both sidecars are in use. Each needs a board first.

### Extensions

[0072](adr/0072-extensions-hooks-and-blocks.md), the design in [design/extensions.md](design/extensions.md), shared with the family in `../smidja-extensions`; boards 189 to 201 (canvas page Extensions); the steps in [design/extensions-implementation.md](design/extensions-implementation.md). Built through milestone M5 (stages 0 to 6; M5 not yet run in the app): the types, the manifest's and the package's checks, the client, the fake (`cmd/extfake`) and the conformance check, the runtimes (Docker among them), the stores, the feature and starting a tool, `source.find` on demand, `smidja extensions`, the Extensions tab and Settings › Extensions, packages and versions, commands and the profile's writes, events, the background source line, the rule engine, the blocks, places and the dialog, the viewer's part, the tool tab and the settings, the app's chooser of a view's folder and file fields (board 205), the `image` block with hotspots (its bytes served from `/ext/<id>/image/<token>`) and the `chart` block, and the `canvas` block: an extension's own component in a closed frame, served from `/ext/<id>/component/…` or `/ext/<id>/canvas/<token>/`, and its bridge (board 199). The first extension, the dead-link checker, is in `../smidja-explorer-extensions`. Open:

- The dead-link checker published: its image pushed and pinned by digest, its package in the static source, and the source on GitHub Pages.
- The M2 and M3 live checks in the sandbox (steps 3.5 and 4.7) pass (2026-12-13): `wails3 task livecheck:m2` and `livecheck:m3` (`build/livecheck/checks/m2.json`, `m3.json`; their fixtures by `cmd/extlive` and `cmd/fakesites`, [build.md](build.md#live-checks-in-a-sandbox)). Writing `m2` found that a file's event named it by its full path on disk; it now names it by the library path (`Refs/anatomy/a.png`), as a given file and `smidja --json` do. M1's check passes (step 2.7).
- The chooser's Clear for an optional field that has a value (board 205, Q3: agreed by recommendation): it needs a button at the start of `Dialog`'s foot, which goes into the design system first.
- M5, the canvas and its bridge, is built and not yet run in the app: the sample's Compare in the viewer and the gesture timer in a tab (`../smidja-explorer-extensions`, `extensions/gesture-timer`) looked at, and the frame's live check run, which waits on a component's own files loading (Not doing, or later) (`wails3 task livecheck:frame`: a component of separate files reaches its tool through the bridge, reaches neither the app's page, its storage nor `chrome.webview`, and nothing it tries reaches the trap) (2026-12-14: an `open` only right after the owner's click or key in the frame, which the live check confirms WebView2 passes to the app's page, a component's toasts at most one every 2 seconds and 5 a minute, its action carrying the view's ticks, an inline canvas calling its own tool with `component` left out, as the shared schema allows since `smidja-extensions`' merge of `feat/canvas-call-component-optional`). A frame that sends itself elsewhere is refused before the request: the app's page has a `frame-src` policy of `/ext/` alone, and the web view is kept off the network (ADR 0072). Then the kits for authors and profile 2. M4 is built: an image's `zoom` opens it whole in the design system's Lightbox, a tab whose view starts with an image or a table takes the tab's width (board 197, D3), and a chart past six series draws a second pass, dashed and hollow; left of it, a look at the blocks in the built app (`cmd/extfake -view`).
- The marketplace (stage 10, [0076](adr/0076-the-marketplaces-sources.md)): two sources, the smidja marketplace (not open yet) and the static source of `smidja-explorer-extensions`, each verified by its own pinned key. The Go side is built: `internal/extensions/market` (the documents verified, ported from the marketplace), the client in Privacy › Sent, `ExtensionMarketService` (sources, Refresh, Browse, Item, Review, Install, Cancel, Updates), install through the file's review, updates from the extension's own source, revocation, taking over the updates of one installed from a file when a source lists it signed by the same key (after a confirmation). The screens are built (boards 206 to 211, and since the redesign, direction A, boards 223 to 227, the owner's choice of 2026-12-11: the Extensions tab, opened from Tools, the sidebar's Extensions section and Ctrl+Shift+X, with Discover, Installed and Updates in its own column and Settings › Extensions keeping only the switches and the sources; Discover, Sources with Rename, an extension's page, Install through the file's review with its bytes and Cancel, Updates with What changes, Review all and the daily check with its toast, revoked marks and revoked versions, the least level to install, an installed version's level stored, the README, What was checked and the release notes, in Versions and in Updates). The live check (10.5) passes in the sandbox against a local static source. Open: the marketplace's key when it is hosted.

### The log and local metrics

[0075](adr/0075-a-structured-log-and-local-metrics.md): both built. The log: `log/slog` by `internal/applog`. The metrics: `internal/metrics` (standard library only) counts the worker's calls, every query of the databases opened through `internal/sqlitedb`, the end of each background pass and the thumbnail route; a snapshot every five minutes and at quit in `logs/metrics.jsonl`; the card Measured on this computer in About and diagnostics (board 218, App), which Copy details includes. No telemetry.

### Phase 8: the release

[0058](adr/0058-release-installer-updates-and-languages.md); boards 119 to 122. Done when a clean Windows machine installs, updates and uninstalls the app, keeping the library.

- The installer and uninstall (board 121): written, in English and Czech, with `smidja-setup` and `internal/uninstall`; compiled and tried once NSIS is installed (above).
- Code signing, later: the installer and uninstaller signed (the `!finalize` lines); until then the release page says how to pass SmartScreen and gives each file's SHA-256.
- The grid at 100, 125, 150 and 200% scaling and on two monitors of different scaling, checked by hand by the owner: the list on board 136 (the code's part is built: the ratio followed, the thumbnail by the tile's width, the rows on device pixels).
- NVIDIA's terms for fetching CUDA and cuDNN for another user, read; their files keep coming only from NVIDIA's addresses, no mirror, none in the installer.

### The user guide and the site

[0064](adr/0064-user-guide-and-product-site.md); boards 138 to 142, 144, 145, 165, 166, the site v2's 185 to 188, the features table, 202, the features' tiles, 240, and extensions on the home page and in the guide, 204 (canvas page Guide and site), decided by recommendation and agreed; the outline, the style and every article, in English and Czech, are in [docs/guide](guide/outline.md). The site and the guide on the web are built (`cmd/site`, `wails3 task site`), and so is the Guide tab in the app, the Features page among them (every feature in one table from `site/features.json`, each In 0.1.0, Experimental or Planned, board 202; it replaces board 144's features page), with screenshots of the app on a demo library of CC0 artworks; it is hosted on GitHub Pages, built and published by CI (`.github/workflows/site.yml`; `wails3 task site:serve` to look at it locally), not published yet.

- The guide's pictures: 29 are in `docs/guide/img/`, taken again with the site's on 2026-12-16, in English and Czech; the rest (about 60 in all, listed in the guide branch's report) taken on the demo library with models by one script; about 15 articles to read again after boards 167 to 179. Every article is written, in English and Czech.
- The Guide tab is built (boards 138 to 142): the tab with the contents, the article and On this page, the search with its marks and F3, F1 at the article for the screen in front, Help's User guide and What is new, the keyboard help's foot, About's and the first start's buttons, in English and Czech; the guide embedded and searched in Go (`internal/app/feature/guidetab`, reading through `internal/userguide`, shared with the site); a test holds every article readable in both languages and every ID the UI and the links name. Article, Callout, Figure and PageNav are ported to `frontend/src/ui`. Learn more (board 138, D5) stands under the heading of every Settings section but About, in the empty states of Review, Duplicates, Sequences and the file log, and at the start of a model download's dialog; a test holds every bold phrase of the articles to the catalogue of its language (`frontend/src/i18n/guidewords.test.ts`, board 142, D6); a key the search found is a marked key Badge. Left: The guide on the web once the site has an address.
- The site: published by CI once pushed (`.github/workflows/site.yml`; the Pages setting's Source: GitHub Actions, once); a domain chosen (the name is smidja explorer, [0064](adr/0064-user-guide-and-product-site.md)); screenshots of Review, find similar, descriptions, faces, the viewer and duplicates.
- The operating systems on the Features page, where the app runs and what Linux still needs: board 252, two directions, to agree.
- Graphics memory measured (on request) and Windows 10 tried, before the requirements claim either.

## Done

Each line names the decisions that describe what was built.

- **Phase 0, measurements and proofs:** [measured-targets.md](measured-targets.md); [0003](adr/0003-sqlite-single-store.md), [0005](adr/0005-worker-process.md), [0018](adr/0018-build-and-dependencies.md), [0039](adr/0039-measuring-performance-on-request.md).
- **Phase 1a, browse and view:** [0017](adr/0017-storage-layout-and-query-strategy.md), [0019](adr/0019-ui-to-app-communication.md), [0020](adr/0020-explorer-navigation.md), [0021](adr/0021-activity-aware-background-work.md), [0022](adr/0022-tabs-and-window-chrome.md), [0023](adr/0023-ui-foundation-and-design-system.md), [0024](adr/0024-deleted-and-missing-files.md), [0025](adr/0025-library-folder-rules-and-exclusions.md), [0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), [0029](adr/0029-bun-and-sql-migrations.md), [0030](adr/0030-interface-languages.md), [0031](adr/0031-stores-for-thumbnails-and-vectors.md), [0033](adr/0033-deleting-is-an-option-with-guards.md), [0035](adr/0035-sorting-by-several-keys.md), [0037](adr/0037-watching-library-folders.md), [0038](adr/0038-cleaning-up-thumbnails.md).
- **Phase 1b, full explorer:** [0011](adr/0011-windows-first-portable.md), [0020](adr/0020-explorer-navigation.md).
- **Phase 1c, tags by hand:** [0034](adr/0034-tags-added-by-hand.md), [0036](adr/0036-tags-with-a-description-matched-on-demand.md).
- **Phase 1d, tray, pins and the viewer's tools:** [0040](adr/0040-the-app-keeps-running-in-the-tray.md), [0041](adr/0041-pinned-items-in-the-sidebar.md), [0042](adr/0042-viewer-transforms.md).
- **Phase 2, sources:** [0043](adr/0043-sources-batches-and-file-identity.md).
- **Phase 3, tags and search:** [0045](adr/0045-phase-3-merge-review-and-search.md).
- **Phase 3b, views, undo and export:** [0046](adr/0046-phase-3b-views-undo-export-and-update-path.md).
- **Phase 4, fast models:** [0047](adr/0047-phase-4-fast-models.md), [0044](adr/0044-the-classifier-learns-rules-not-models.md), [0048](adr/0048-one-line-per-kind-of-background-work.md); the spike's figures in [measured-targets.md](measured-targets.md#models-on-the-card).
- **Phase 4b, tag identity:** [0049](adr/0049-tag-identity-aliases-and-relations.md).
- **Phase 4c, hardening:** [0050](adr/0050-one-gateway-for-file-operations.md), [0051](adr/0051-keep-the-last-count-recount-in-the-background.md), [0052](adr/0052-import-from-a-folder-and-copy-from-subfolders.md), [0053](adr/0053-a-tag-says-which-files-it-is-for.md), [0054](adr/0054-which-tags-show-where.md); [failure-paths.md](failure-paths.md), the [slow paths](measured-targets.md#still-slow-and-what-would-make-it-cheaper).
- **Phase 4d, find similar everywhere, search by a sentence, merging tags:** [0055](adr/0055-find-similar-from-anywhere.md), [0059](adr/0059-model-contracts-and-search-by-meaning.md) §4; boards 71 to 74.
- **Phase 4e, more formats and colour:** [0056](adr/0056-stand-in-images-for-more-formats.md), [0057](adr/0057-colour-palette-and-search-by-colour.md), [0045](adr/0045-phase-3-merge-review-and-search.md) §8; boards 78 to 82.
- **Phase 5, descriptions:** [0008](adr/0008-two-tier-image-description.md), [0059](adr/0059-model-contracts-and-search-by-meaning.md), [0036](adr/0036-tags-with-a-description-matched-on-demand.md); the spike's figures in [measured-targets.md](measured-targets.md#models-on-the-card); boards 83 to 93; the Descriptions tab as Lines, Cards and Reading (239), with the description groups at its left (241, [0080](adr/0080-description-groups.md)).
- **The code review of 2026-12-02:** rounds 1 to 5, in git.
- **The review of 2026-12-04:** every item, in git: the export with the owner's own descriptions and the pins and the copies of the library in a folder the owner chooses (C18, `feat/export-and-copies`, [0046](adr/0046-phase-3b-views-undo-export-and-update-path.md) §4, [0058](adr/0058-release-installer-updates-and-languages.md); the export now also carries the pairs said not to be a sequence and the pictures given to tags (what the owner said of faces stays out, [0081](adr/0081-faces-kept-as-they-are.md)), `feat/export-answers`, [0078](adr/0078-a-picture-for-a-tag.md)), the data's safety (`fix/data-safety`), the bugs (`fix/review-bugs`, `feat/sequence-sure`), one model of a file's facts ([0066](adr/0066-one-model-of-a-files-facts.md)), one path per job (boards 134, 135), the dead ends (boards 129 to 131, 160), the words and the window's settings (boards 161, 162), the design and documents caught up.
- **The structure work of 2026-12-05 and the owner's ideas of 2026-12-06:** the fakes out of the app, the worker protocol checked on both sides, one `Job` and `JobRunner`, Windows under `internal/platform/windows`, one command registry, the jobs on narrow stores, `internal/app` divided by feature ([0069](adr/0069-internal-app-divided-by-feature.md)), `internal/models` divided ([0071](adr/0071-internal-models-divided.md)); the ideas' boards 152 to 159.
- **The owner's lists of 2026-12-03 and 2026-12-04:** work and descriptions (boards 94 to 97), Settings and layout (98, 99, 102 to 104), selecting several items (107 to 109, 112, 113; [0060](adr/0060-selecting-several-items.md)), the status bar and the Queue by section (110), a tag's context and tags from descriptions (111), search by size (114), the Cards view (115), the wider import (116), sequences and their finders (117; [0061](adr/0061-sequences-and-metadata-files.md) §1 to §4), only the sure ones as a film (124), the Sequences tab of every suggestion, the surest first (125), "Look for sequences here" and Maybe (126), "Why isn't this a sequence?" (127), the table fitted on the answers, Add to a sequence…, Rename, `sequence:` in search, the export's line and one tile per sequence (128), the canvas by flow.
- **Phase 7, command line and MCP server:** [0028](adr/0028-command-line-and-mcp-server.md), [0062](adr/0062-the-public-json-shape.md), [0016](adr/0016-privacy-local-and-remote-producers.md) (the "never send" rules); boards 105 and 106; the name smidja explorer and its icon (`design/icons/07-loupe-pixel.svg`; [0064](adr/0064-user-guide-and-product-site.md) says what keeps the working name reflib). Left: the 4e samples (above).
- **Phase 8, so far:** metadata files beside the pictures (board 118, [0061](adr/0061-sequences-and-metadata-files.md) §5), Czech and Settings › Language (119), updates from GitHub Releases (120), scheduled copies of the library and the restore, also by `smidja restore` (122); [0058](adr/0058-release-installer-updates-and-languages.md).
- **The owner's list of 2026-12-12:** a picture for a tag (boards 230, 231, [0078](adr/0078-a-picture-for-a-tag.md)), files and folders marked NSFW and hidden by one switch (232 to 234, [0079](adr/0079-files-and-folders-marked-nsfw.md)), the failed files at the Queue's right, the keys at the foot of Duplicates, Descriptions as Lines, Cards and Reading (239), the question before a text not saved is left on quitting (33), and the site's feature grid in motion.

## Accepted limits

Agreed with the owner; no work planned.

- "Found from" works per file, not per tag, and its lines show no counts.
- The Medium section's counts are not cached.
- The file log has no index, so a deep page can read all ten files (about 1 s); "Show only this action's entries" works only for entries with an undo step.
- The details view keeps its own header, which sorts by several keys ([0035](adr/0035-sorting-by-several-keys.md)); the Table sorts by one. The import dialog's kind picker per level stays a form.
- Accessibility is keyboard access to everything and readable contrast; no screen-reader support.

## Not doing, or later

- **Later, not designed:** a video's tags and search by its frames (frames, aggregation, per-frame search); documents and text; a browser extension for one-click save; HEIC thumbnails ([0056](adr/0056-stand-in-images-for-more-formats.md)).
- **Later, known: a canvas component's own files do not load in the built app** (found 2026-12-14, set aside by the owner). Wails v3.1.0 hooks the window's requests with `AddWebResourceRequestedFilter("*", ALL)`, which does not cover a sandboxed frame in its own process: only the component's document is served, its script, style sheet and pictures go to the network and fail, so the component never starts. A component of one document (the samples: Compare, the gesture timer) works. The web view's proxy flags are not the cause. Until it is solved, `livecheck:frame` cannot pass and an author writes a component as one document. The ways out, none chosen: patch Wails to register its filter with the request source kinds `ALL` (`ICoreWebView2_22`) and send it upstream; `--disable-features=IsolateSandboxedIframes`, which puts the frame in the page's process; or serve a component as one document, its files inlined.
- **Linux, later** ([0011](adr/0011-windows-first-portable.md)): what is ready and the next steps are in [linux-port.md](linux-port.md).
- **Not doing:** NSFW pictures found by a model (dropped 2026-12-07; they are marked by hand, [0079](adr/0079-files-and-folders-marked-nsfw.md)); renaming several files at once; gallery-dl or any downloader; reverse image lookup ([0032](adr/0032-no-reverse-lookup.md)); macOS; telemetry (the log and the metrics stay on the machine, [0075](adr/0075-a-structured-log-and-local-metrics.md)); reusing results across identical files; a Dialog with three actions; stepping through an animation's frames ([0068](adr/0068-animated-previews-in-the-grid.md)); several separate libraries; library folders on network or removable drives; dragging files out to other programs; a separate catalogue repository the app checks while running ([build.md](build.md#the-catalogues-address)).

## Risks

- A Zig release breaks the worker build: one release pinned, the C shims keep library headers from Zig.
- NVIDIA's licences may not allow the app to fetch CUDA and cuDNN for another user: read before sharing (phase 8); the fallback is a user-installed CUDA.
- Wails v3 and Preact 11 are recent: exact pins; the Go core does not import Wails.
- VRAM contention with other GPU work: the governor holds model work while other programs use the card; models unload when idle.
