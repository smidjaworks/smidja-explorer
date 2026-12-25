# smidja explorer: what is open

What is built is described by its [ADRs](adr/README.md) and, file by file, in each package's doc comment (the map: [AGENTS.md](../AGENTS.md#where-things-are)); git keeps the work lists. This plan keeps only what is open. [phases.md](phases.md) is the one-table summary; [build.md](build.md) has the build and what is on disk, the databases among it. Each item is design-first: its board is agreed with the owner before code.

Status: phases 0 to 5 and 7, most of phase 8, the owner's lists and ideas through 2026-12-12, the structured log and the local metrics, video and file groups, tags put on by a rule, the extensions through milestone M5, their `file.preview` and the app's side of their marketplace are built; the live checks of M1, M2 and M3 pass in the sandbox. Next: milestone M5 run in the app, the rest of phase 8, and what is left of the reviews of 2026-12-08.

## Waiting on the owner

- **Real sample files** of what phase 4e could not verify ([0056](adr/0056-stand-in-images-for-more-formats.md)): a PSD saved without maximum compatibility, zip-compressed merged images, a 16 or 32-bit document's transparency; `.clip` files with a large canvas, a WebP preview or no preview row; `.cmc` projects; `.pur` boards with several pictures, crops and notes, without a thumbnail, and of PureRef 1; `.kra` files saved by Krita 4 and 5 (the adapter was checked on generated ones), and a `.krz`.
- **A PureRef board drawn whole** ([0056](adr/0056-stand-in-images-for-more-formats.md)), from the pictures and places in its database, in place of its 256-pixel thumbnail: needs those samples, and a way to read a database of any size without loading it into memory.
- **The release signing key**: made once with `go run ./cmd/release keygen <file outside the repository>`, the public key it prints put into `build/release.json`; without it `wails3 task release` stops and updates stay off ([0058](adr/0058-release-installer-updates-and-languages.md#publishing-a-release)). Later, a code-signing certificate for the installer.
- **Antivirus exceptions**: Windows Defender flags `internal/palette`'s test program as a false positive; find what trips it or report it to Microsoft.
- **The owner's checks, on request only** ([0039](adr/0039-measuring-performance-on-request.md)): timings on `G:\workspaces\smidja-perf`, no dropped frame in a game, find similar under 200 ms, PixAI against WD on the owner's tags, the photo condition on real photos, memory in the tray, a borderless-window game held, a run from a copied folder on a clean machine, the pause after a model's first load; phase 5's Done-when (a new file described within minutes while not gaming, a sentence finding images the image vectors rank low, nothing sent off the machine); board 111's tags from descriptions on test folders with the real text model.
- **The owner's checks by hand in the built app**, which no agent can do live: the context menus' key hints and a few shortcuts in the browser and the viewer; a file dropped from Explorer and a system dialog over the window, since the Windows code moved to `internal/platform/windows`; a picture dragged in from a real browser (board 136); the drags inside the window ([0022](adr/0022-tabs-and-window-chrome.md)): a tile onto a tree folder (plain, with Ctrl, with Shift), a Settings row reordered, a tab, a pin, a collection row, a file onto a tag and onto a medium, Escape cancelling with the viewer left open.
- **A C compiler** (gcc or clang) for Windows, for the race detector over the job runner: `zig cc` does not link Go's race runtime, so it runs in WSL only ([build.md](build.md#the-race-detector)).

## Open work

### Live checks

[0073](adr/0073-live-checks-in-a-sandbox.md); the checks are in `build/livecheck/checks` ([build.md](build.md#live-checks-in-a-sandbox)). Next: the owner's checks by hand (above) that need keys, clicks, drags or a system dialog become checks.

### From the reviews of 2026-12-08

The UX review's findings not yet built (its report was a scratch file; each item needs a look at the screen before a fix):

- Keyboard: the focus order and names of the tool screens' controls past the browser, the Queue and Models (the live check `a11y` saves what UI Automation sees of a screen; add a `tree` step per tool screen and read it).
- The Queue: whether a held card should say only Held, with the reason said once in the summary, is the owner's to decide on board 61, which draws "Held: <reason>" on every held card (H10).

### Moves to another drive

- The mark of a library folder and the pins of a folder do not follow it when the app moves it to another drive; its never-send rule, its place in the list of folders left out, its mark NSFW, its order and its kind filter do.

### Undo of removed duplicates

- Redo of a removal some of whose copies stay turns the rows of all of them: the tags and the note of a copy that stayed go to the copy kept once more, until the step is undone again. Only the rows of the copies that went should turn, which needs the rows of a step by file in the store ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md) §3).

A source file changed on disk since it was listed stays when its duplicate goes ([0033](adr/0033-deleting-is-an-option-with-guards.md)). Doing the removal again names it as left; the first removal only writes it in the log. Open: a line for it in the results on Duplicates (a board first).

### Undo of folders moved into one

- Two folders of one name moved into one come back by their files; those without a file in them do not, and the folder made for them stays ([0046](adr/0046-phase-3b-views-undo-export-and-update-path.md)).

### Tags and descriptions

- The tags from descriptions are scored by the owner's answers from 50 (board 134, [0036](adr/0036-tags-with-a-description-matched-on-demand.md)); to see with the real text model whether a tenth more answers is the right moment to fit again, and whether the floor of 0.3 should follow the fit.
- Later: find similar by the descriptions' vectors as well as the images', either or both joined ([0059](adr/0059-model-contracts-and-search-by-meaning.md) §4).

### Tags put on by a rule, and photo or illustration untaught

Built ([0085](adr/0085-scoring-methods-and-tags-put-on-by-a-rule.md), boards 262 and 263): several phrases a tag, the table of scoring methods, the owner's rules that put a tag on by a percentage, and the media's trained rule with Balanced or Extra sure. The teaching is in `../smidja-explorer-research`, `medium/`. Open:

1. The trained rule for the base model, and more pictures of the kinds it is weakest on: game screenshots, polished renders, pixel art drawn by people.

### Recognising a person by face

Built: [0065](adr/0065-recognising-a-person-by-face.md), boards 146, 147, 156 and 159; the Faces view, named People, and the groups of unnamed faces, [0070](adr/0070-the-faces-view-and-groups-of-unnamed-faces.md), boards 151, 163 and 212 to 214 (canvas page Tags and review: Not a face on many faces and the row Marked not a face, Yes and Not side by side with Y and R in the viewer, a person with Recognise by face off). Open:

- The face pipeline, [0074](adr/0074-the-face-pipeline.md) ([plain account](faces.md)): built. YuNet looks through tiles and keeps a score from 0.7; turns, the shape check, the mirrored view and several centres are built and off. Open: a set of drawings and patterns for the shape check, and one of people in several looks for the centres, before either is turned on.
- The count beside a person tag is of the files of its Review groups that have a face's evidence, read through `ReviewService.Groups` with Found from set to the face model, not a count of its own.
- This is… with a new name is up to three steps of undo (the tag, the switch, the answer).
- The People page: the note of board 151's section 11 (shown once under the first group, with Got it); a toast of its own for two groups kept apart (it reads as a face taken out).
- Not built, as nothing asks for them: taking back one Not the same person but by undo (`ClearFacesApart`), and a face's group read from the store (`FaceGroupOf`); the view reads the job's groups in memory.

### Video and file groups

Built: [0082](adr/0082-video-thumbnails-playing-and-hover.md) (boards 253 to 256) and [0083](adr/0083-file-groups.md) (boards 257 and 258). Open:

1. **Before a release**: check the age of the ffmpeg download's pin.

### Animated previews in the grid

Built: [0068](adr/0068-animated-previews-in-the-grid.md), board 150 (canvas page Browse). Open:

- To check in the built app that a GIF and an animated WebP play on hover (Settings › Thumbnails, "Play animations in the grid").
- Later, each with its own decision: stepping through frames in the viewer, APNG, animated AVIF and JPEG XL, an animation at the large thumbnail's size.

### A photo's location

[0067](adr/0067-showing-a-photos-location.md), board 149 (canvas page Viewer). Built: the part Location in the viewer's panel on a photo whose metadata gives a place. Decided by the owner: no Open in maps, the app only shows that a place is there; an assistant (MCP) is never told a picture's position, while `smidja`, the owner's own command, gives it (0067 §5, §6). Open:

- Later, each with a board first: search and filter by place, a map of the library, grouping by place.

### Sequences and metadata files

- The layout as a clue among the sequences' clues ([0061](adr/0061-sequences-and-metadata-files.md)): the stored layouts of [0077](adr/0077-alike-by-layout.md) (board 221, built: Alike by Layout in Find similar, Why it is here with the two layouts, a line in a look-alike group's Why) are not yet weighed by the sequence finder. Later, with its own board: a page of layout groups.
- Other tools' `.xmp` read as evidence (`dc:subject`, `lr:hierarchicalSubject`, `dc:description` as a producer's claims, the merge weighing them; [0066](adr/0066-one-model-of-a-files-facts.md)); `picture.xmp` beside raw files as a choice; "metadata files out of date" with Write again, once both sidecars are in use. Each needs a board first.

### Extensions

[0072](adr/0072-extensions-hooks-and-blocks.md), the design in [design/extensions.md](design/extensions.md), shared with the family in `../smidja-extensions`; boards 189 to 201, 205 to 211, 223 to 229 and 249 (canvas page Extensions; 189, 191 and 194 on Earlier versions); the steps in [design/extensions-implementation.md](design/extensions-implementation.md). Built through milestone M5 (stages 0 to 6), `file.preview` (step 9.2, added to profile 1, [its document](design/extensions/file-preview.md)) and the app's side of the marketplace (stage 10, [0076](adr/0076-the-marketplaces-sources.md)); the first extension, the dead-link checker, is published, its source in `../smidja-explorer-extensions`. Open:

- The static source, `smidjaworks/smidja-explorer-extensions` on GitHub Pages, lists the dead-link checker and the gesture timer, their images pinned by digest. Open: the dead-link checker installed from it in the built app, once; and the source published again at least every two weeks, since its signed documents expire 30 days after they are built (those online on 2026-12-22 expire on 2027-01-14) and the app then refuses the source (that repository's `docs/publishing.md`).
- M5 run in the app: the sample's Compare in the viewer and the gesture timer in a tab (`../smidja-explorer-extensions`, `extensions/gesture-timer`) looked at, and `wails3 task livecheck:frame` run, which waits on a component's own files loading (Not doing, or later). Then the kits for authors and profile 2.
- A look in the built app at M4's image and chart blocks (`cmd/extfake -view`).
- The marketplace's key, when the smidja marketplace is hosted.
- The caller's key shown, with Copy, on the page of a tool added by address: today such a tool cannot learn it, so one that checks the key cannot be added at all.
- A revoked key reaching a copy installed from a file once its source no longer lists the item.
- A permission only a later app gives, shown as such in the review.
- The containers a crash left, removed at the next docker start: tried once with real Docker.

### Phase 8: the release

[0058](adr/0058-release-installer-updates-and-languages.md); boards 119 to 122. Done when a clean Windows machine installs, updates and uninstalls the app, keeping the library.

- The installer and uninstall (board 121): built, and checked in Windows Sandbox (`wails3 task livecheck:installer`): install, update, an update that cannot go in, uninstall with and without the library, the move from a version before the app's name. Left: a try on a clean Windows 11 machine, in Czech too.
- The first release, `wails3 task release`, once the signing key is there (above).
- Code signing, later: the installer and uninstaller signed (the `!finalize` lines); until then the release page says how to pass SmartScreen and gives each file's SHA-256.
- The grid at 100, 125, 150 and 200% scaling and on two monitors of different scaling, checked by hand by the owner: the list on board 136 (the code's part is built: the ratio followed, the thumbnail by the tile's width, the rows on device pixels).

### The user guide and the site

[0064](adr/0064-user-guide-and-product-site.md); boards 138 to 142, 144, 145, 165, 166, the site v2's 185 to 188, the features table, 202, the features' tiles, 240, and extensions on the home page and in the guide, 204 (canvas page Guide and site), decided by recommendation and agreed; the outline, the style and every article, in English and Czech, are in [docs/guide](guide/outline.md). The site and the guide on the web are built (`cmd/site`, `wails3 task site`), and so is the Guide tab in the app, the Features page among them (every feature in one table from `site/features.json`, each In 0.1.0, Experimental or Planned, board 202; it replaces board 144's features page), with screenshots of the app on a demo library of CC0 artworks; it is hosted on GitHub Pages from origin's `gh-pages` branch, which `wails3 task site:publish` builds from the last commit and pushes (`wails3 task site:serve` to look at it locally); first pushed 2026-12-17.

- The guide's pictures: 30 are in `docs/guide/img/`, in English and Czech; the rest (about 60 in all) to take on the demo library with models by one script; about 15 articles to read again after boards 167 to 179.
- The Guide tab: the guide on the web once the site has its own address.
- The site: the Pages setting's Source checked once (Deploy from a branch, `gh-pages`); a domain chosen (the name is smidja explorer, [0064](adr/0064-user-guide-and-product-site.md)); screenshots of Review, find similar, descriptions, faces, the viewer and duplicates.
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
- **The structure work of 2026-12-05:** the fakes out of the app, the worker protocol checked on both sides, one `Job` and `JobRunner`, Windows under `internal/platform/windows`, one command registry, the jobs on narrow stores, `internal/app` divided by feature ([0069](adr/0069-internal-app-divided-by-feature.md)), `internal/models` divided ([0071](adr/0071-internal-models-divided.md)).
- **The owner's lists of 2026-12-03 and 2026-12-04:** work and descriptions (boards 94 to 97), Settings and layout (98, 99, 102 to 104), selecting several items (107 to 109, 112, 113; [0060](adr/0060-selecting-several-items.md)), the status bar and the Queue by section (110), a tag's context and tags from descriptions (111), search by size (114), the Cards view (115), the wider import (116), sequences and their finders (117; [0061](adr/0061-sequences-and-metadata-files.md) §1 to §4), only the sure ones as a film (124), the Sequences tab of every suggestion, the surest first (125), "Look for sequences here" and Maybe (126), "Why isn't this a sequence?" (127), the table fitted on the answers, Add to a sequence…, Rename, `sequence:` in search, the export's line and one tile per sequence (128), the canvas by flow.
- **Phase 7, command line and MCP server:** [0028](adr/0028-command-line-and-mcp-server.md), [0062](adr/0062-the-public-json-shape.md), [0016](adr/0016-privacy-local-and-remote-producers.md) (the "never send" rules); boards 105 and 106; the name smidja explorer and its icon (`design/icons/07-loupe-pixel.svg`; [0064](adr/0064-user-guide-and-product-site.md) says what keeps the working name reflib).
- **Phase 8, so far:** metadata files beside the pictures (board 118, [0061](adr/0061-sequences-and-metadata-files.md) §5), Czech and Settings › Language (119), updates from GitHub Releases (120), scheduled copies of the library and the restore, also by `smidja restore` (122); [0058](adr/0058-release-installer-updates-and-languages.md).
- **The owner's ideas of 2026-12-06:** the drag inside the window ([0022](adr/0022-tabs-and-window-chrome.md)), Tools on the tabs' middle line, conflicts answered per picture (152), the grid's spacing (154), changes made outside the app in the file log (155), a face declined or drawn (156), In the pictures (153), a person searched by name (159), Escape back to the tab, Review after the last answer, the files already in the library folder tagged by an import (219), the picked files compared side by side (220).
- **The log and local metrics:** [0075](adr/0075-a-structured-log-and-local-metrics.md); board 218.
- **Extensions through M5 and the marketplace's screens:** [0072](adr/0072-extensions-hooks-and-blocks.md), [0076](adr/0076-the-marketplaces-sources.md); boards 189 to 201, 205 to 211 and 223 to 227; [design/extensions-implementation.md](design/extensions-implementation.md).
- **Video and file groups:** [0082](adr/0082-video-thumbnails-playing-and-hover.md), [0083](adr/0083-file-groups.md); boards 253 to 258.
- **Tags put on by a rule, several phrases a tag, photo and illustration untaught:** [0085](adr/0085-scoring-methods-and-tags-put-on-by-a-rule.md); boards 262 and 263.
- **Live checks in Windows Sandbox:** [0073](adr/0073-live-checks-in-a-sandbox.md); `smoke`, `guide`, `market`, `compare`, `a11y`, `m1`, `m2`, `m3`, `drawn` and the installer's pass; `frame` cannot yet ([below](#not-doing-or-later)).
- **The owner's list of 2026-12-12:** a picture for a tag (boards 230, 231, [0078](adr/0078-a-picture-for-a-tag.md)), files and folders marked NSFW and hidden by one switch (232 to 234, [0079](adr/0079-files-and-folders-marked-nsfw.md)), the failed files at the Queue's right, the keys at the foot of Duplicates, Descriptions as Lines, Cards and Reading (239), the question before a text not saved is left on quitting (33), and the site's feature grid in motion.

## Accepted limits

Agreed with the owner; no work planned.

- "Found from" works per file, not per tag, and its lines show no counts.
- The Medium section's counts are not cached.
- The file log has no index, so a deep page can read all ten files (about 1 s); "Show only this action's entries" works only for entries with an undo step.
- The details view keeps its own header, which sorts by several keys ([0035](adr/0035-sorting-by-several-keys.md)); the Table sorts by one. The import dialog's kind picker per level stays a form.
- Accessibility is keyboard access to everything and readable contrast; no screen-reader support.

## Not doing, or later

- **Later, not designed:** a video's tags and search by its frames (frames, aggregation, per-frame search); documents and text; a browser extension for one-click save; HEIC thumbnails ([0056](adr/0056-stand-in-images-for-more-formats.md)); the number of a file group and of a sequence in List and Details, which only the grid and the cards show now ([0083](adr/0083-file-groups.md); set aside by the owner on 2026-12-17, a board for both first).
- **Later, known: a canvas component's own files do not load in the built app** (found 2026-12-14, set aside by the owner). Wails v3.1.0 hooks the window's requests with `AddWebResourceRequestedFilter("*", ALL)`, which does not cover a sandboxed frame in its own process: only the component's document is served, its script, style sheet and pictures go to the network and fail, so the component never starts. A component of one document (the samples: Compare, the gesture timer) works. The web view's proxy flags are not the cause. Until it is solved, `livecheck:frame` cannot pass and an author writes a component as one document. The ways out, none chosen: patch Wails to register its filter with the request source kinds `ALL` (`ICoreWebView2_22`) and send it upstream; `--disable-features=IsolateSandboxedIframes`, which puts the frame in the page's process; or serve a component as one document, its files inlined.
- **Linux, later** ([0011](adr/0011-windows-first-portable.md)): what is ready and the next steps are in [linux-port.md](linux-port.md).
- **Not doing:** NSFW pictures found by a model (dropped 2026-12-07; they are marked by hand, [0079](adr/0079-files-and-folders-marked-nsfw.md)); renaming several files at once; gallery-dl or any downloader; reverse image lookup ([0032](adr/0032-no-reverse-lookup.md)); macOS; telemetry (the log and the metrics stay on the machine, [0075](adr/0075-a-structured-log-and-local-metrics.md)); reusing results across identical files; a Dialog with three actions; several separate libraries; library folders on network or removable drives; dragging files out to other programs; a separate catalogue repository the app checks while running ([build.md](build.md#the-catalogues-address)).

## Risks

- A Zig release breaks the worker build: one release pinned, the C shims keep library headers from Zig.
- NVIDIA's licences and the H.264 and HEVC patents do not speak of an app that downloads CUDA, cuDNN or ffmpeg for its user; read, and both downloads kept by the owner ([0047](adr/0047-phase-4-fast-models.md) §11, [0082](adr/0082-video-thumbnails-playing-and-hover.md) §1). The fallbacks are a CUDA and an ffmpeg the user installs.
- Wails v3 and Preact 11 are recent: exact pins; the Go core does not import Wails.
- VRAM contention with other GPU work: the governor holds model work while other programs use the card; models unload when idle.
