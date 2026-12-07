# Reference library: what is open

What is built is described by its [ADRs](adr/README.md) and, file by file, in [AGENTS.md](../AGENTS.md#where-things-are); git keeps the work lists. This plan keeps only what is open. [phases.md](phases.md) is the one-table summary; [build.md](build.md) has the build and what is on disk, the databases among it. Each item is design-first: its board is agreed with the owner before code.

Status: phases 0 to 5, the owner's lists of 2026-12-03 and 2026-12-04, phase 7's MCP server and `rl` commands, and most of phase 8 are built. The review of 2026-12-04's safety items, bugs and design and documents catch-up are fixed. Next: what is left of that review, then the name and icon and the rest of phase 8.

## Waiting on the owner

- **The app's own name and icon** (phase 7, last): an SVG or a square PNG of at least 1024 px, and a simpler one for the tray. Then the window, tray, icons, interface text, documents, program and command names, `REFLIB_*`, the user agent and the default data folder (with a safe move of the existing library) change. The name is public from then on.
- **Real sample files** of what phase 4e could not verify ([0056](adr/0056-stand-in-images-for-more-formats.md)): a PSD saved without maximum compatibility, zip-compressed merged images, a 16 or 32-bit document's transparency; `.clip` files with a large canvas, a WebP preview or no preview row; `.cmc` projects.
- **NSIS 3 installed** (`winget install NSIS.NSIS` or `scoop install nsis`), so `wails3 task installer` can compile; then the install, update and uninstall checked on a clean Windows 11 machine ([build.md](build.md#the-installer)).
- **The release signing key**: the Ed25519 key the updates check `SHA256SUMS` with, and the repository public under the app's name for the updates' address ([build.md](build.md#the-updates-address-and-key)). Later, a code-signing certificate for the installer.
- **Antivirus exceptions**: Windows Defender flags `internal/palette`'s test program as a false positive; find what trips it or report it to Microsoft.
- **`npm install`** is refused on this machine (403 on `typescript7`); worktrees copy `frontend/node_modules` meanwhile. Can the policy allow it?
- **Decision from the review** ([review-2026-12-04.md](review-2026-12-04.md), C18): whether the export must carry all of the owner's work (edited descriptions, sequences, Duplicates answers, pins) and the copies may go to another folder.
- **The owner's checks, on request only** ([0039](adr/0039-measuring-performance-on-request.md)): timings on `J:\reflib-perf`, no dropped frame in a game, find similar under 200 ms, PixAI against WD on the owner's tags, the photo condition on real photos, memory in the tray, a borderless-window game held, a run from a copied folder on a clean machine, the pause after a model's first load; phase 5's Done-when (a new file described within minutes while not gaming, a sentence finding images the image vectors rank low, nothing sent off the machine); board 111's tags from descriptions on test folders with the real text model.

## The review of 2026-12-04

The findings are in [review-2026-12-04.md](review-2026-12-04.md), ranked; each item of its Part 1 says whether it is done and by which merge. D24 to D26 and the second half of D28 are built (boards 129 to 131): Delete explained while deleting is off, nothing unbuilt in Storage or the metadata dialog, the Tools menu with keys for Review, Tags, Duplicates and History, every request to the internet in the sent list, and the file log by the innermost folder where a library folder overlaps the app's. C20 and C21 are built (boards 134 and 135: one path per job for a tag's pictures, Images for a tag answered as Review; one search by meaning; note and description each saying what it is for; the models' pause as "Only when I say"). Open, each with a board first: C19 and C22 (one model of a file's facts for the export and the metadata files; `.reflib.json` files following their picture), the first half of D28 and D29 (the sequence in the public JSON, the sidecars making their folder due), what is left of D28 (the update installer's and signed list's answering host, board 131 D5; refusing an overlap of the folders), the rest of E31 (Look alike, view, check, import) and E32 (the window's settings under Background work, Review's intro). C18 waits on the owner (above).

## Open work

The structure work of 2026-12-05 (ADR 0069 steps 4 to 25, `internal/models` divided, the small fixes it found) is ordered in [structure-plan.md](structure-plan.md).

### The owner's ideas of 2026-12-06

Ordered in [structure-plan.md](structure-plan.md) block 7; each board is agreed before its code.

- Bugs: no drag inside the window works (#12, a pointer-event drag in the UI); Tools and the progress level on the tabs' middle line (#11); the tags chosen in Import from a folder put on files all already there, which "Nothing to import" offers no way to do (#7, the rest: a board first); Escape from Find images for a tag losing the viewer (#2); Review empty after the last conflict (#6).
- Boards, drawn and waiting for the owner's answer: conflicts answered per picture (#3, board 152); Descriptions among the tools beside Review (#8, #13, board 153); the grid's gap, Comfortable and Compact (#1, board 154); changes made outside the app in the file log (#10, board 155); a face declined or drawn by hand (#9, board 156); the keys of View and Size (board 157) and every visible key-hint change of block 2 in one list (board 158).
- To talk about first: a search by faces only (#4); NSFW pictures found and hidden on request (#5).

### Browse, Queue and selection

- Pictures dragged from a web browser saved as a new file in the open folder, through the gateway (board 104, D2).
- "Only what needs you", a filter on the Queue, once the owner has used its list of sections (board 110, D12).
- Compare the picked files side by side (board 115, option C), if the Cards view leaves the need.

### Tags and descriptions

- The tags from descriptions are scored by the owner's answers from 50 (board 134, [0036](adr/0036-tags-with-a-description-matched-on-demand.md)); to see with the real text model whether a tenth more answers is the right moment to fit again, and whether the floor of 0.3 should follow the fit.
- Later: find similar by the descriptions' vectors as well as the images', either or both joined ([0059](adr/0059-model-contracts-and-search-by-meaning.md) §4).

### Recognising a person by face

[0065](adr/0065-recognising-a-person-by-face.md), boards 146 and 147 (canvas page Tags and review), agreed by the owner on 2026-12-05.

- The worker: `detect`, a warped input for `embed`, several outputs from one run (branch `feat/worker-detect`).
- Go: `internal/faces`, the two contracts and runners (done); the catalogue entries `yunet-2023mar`, `sface-2021dec` and `auraface-v1` with their licences read from upstream, their known-answer checks, their roles in the registry and the section Faces on Settings › Models (done).
- **The gate** (0065 §9): passed; SFace is the default recogniser, AuraFace the larger choice. Each recogniser's calibration of the match is in its entry, chosen on the gate's photos (0065 §7).
- The two models on the scheduler (`internal/app/describefaces.go`), the match in the classifier's pass (`facematch.go`, producer `face_match`, rank 4), the state the tag's panel reads (`TagService.Scoring`), and what boards 146 and 147 call: `FileFaces`, `FacesUsed`, `FindSimilarFace`, with their wrappers in `frontend/src/api/faces.ts` and the cut-out's placing in `frontend/src/facecrop.ts` (done). The match end to end with the real models: 0065 §9.
- The window (done, branch `feat/faces-ui`): the tag panel's switch, lines and Faces used (`tagfaces.ts`, `views/TagManagerFaces.tsx`); the matched face beside Why (`views/WhyRows.tsx`); the viewer's part Faces, the boxes on the picture with the key P, a face's menu and This is… (`faces.ts`, `faceplace.ts`, `views/ViewerFaces.tsx`, `views/FaceLayer.tsx`); Find pictures with this face in find similar's tab (`facefind.ts`, `views/SimilarFace.tsx`); a person tag's face and what waits for it in Review, in the sidebar and the tag manager (`personfaces.ts`, board 146 section 6). The guide's article is `docs/guide/en/recognising-by-face.md` with its Czech; its pictures wait for the guide's build.
- Open in the window: Images for a tag still ranks by the whole picture (`TagMatches` has no face rule); the count beside a person tag is of the files of its Review groups that have a face's evidence, read through `ReviewService.Groups` with Found from set to the face model, not a count of its own; This is… with a new name is up to three steps of undo (the tag, the switch, the answer).
- Closed in the match: an undo or a redo of an answer for a face or of the switch fits the tag again at once; a rejected picture read later is a negative at once; a picture a face model failed on for good says so in `FileFaces` (`failed`, `reason`); the tag's panel reads how many pictures are still to look at and to read (`FaceScoring.Due`, `ToRead`) and each tag's numbers from its last fit; a recogniser chosen while no tag asks takes the role at once when nothing is to be made again; a recogniser that left the role loses its rules and its `face_match` evidence.
- Closed in the match: a face's score no longer depends on how many other faces the library has. A rule is scored by the recogniser's own calibration from its entry (`faces.match`: half and slope) and no background is read; the linear rule is the centroid less what the rejected faces share with it; a rule of five faces names the person's own photos (0065 §7, §9, the tables). Rules fitted the earlier way are fitted again.
- Board 147: the faces of a picture in the viewer's panel, the boxes on the picture on request, and saying who a face is; the owner's answers for faces in `library.db`. Built: FaceBox, the box on the picture; RelationList with a picture, a note and one button in a row, the part's rows; FaceCutout, a face cut out of its picture's thumbnail, in every list that shows one. A face the picture's confirmed tag takes as its example is shown as the person, by the picture's tag, from the fit's own pick and with nothing stored (`internal/app/facetaken.go`, `FileFace.Taken`).

### The Faces view and groups of unnamed faces

[0070](adr/0070-the-faces-view-and-groups-of-unnamed-faces.md), board 151 (canvas page Tags and review, `UiFacesView.dc.html`), asked for by the owner on 2026-12-05; the board is to be agreed. In two halves.

- **Done, the first half** (branch `feat/faces-view`): the decision; the board; the design system's FaceCutout with `selected` for a grid of faces; `internal/facegroups`, pure and fuzzed: each free face's 10 nearest, exact and kept so as faces come and go (`State`), and the groups (`State.Groups`), with the owner's "Not the same person" as pairs never in one group; each recogniser's cut in its catalogue entry (`faces.group`, `CatalogueEntry.GroupCut`, `Installed.GroupCut`; an entry installed before takes the built-in one's); the check on public photos, which holds each cut to a floor (`internal/models/real_facegroups_test.go`, 0070 §7). Board 151 is placed on the canvas, after board 147 on Tags and review, and in Start here.
- **Open, the second half**:
  - `library.db`: the table `face_apart` (two pictures, two boxes, one way round) with undo, and its store methods (`SetFacesApart`, `ClearFacesApart`, `FacesApart`) in SQLite, `memlib` and `libtest`, with their rows in `libtest/changes.go`.
  - `vectors.db`: the faces' neighbour lists and the groups under the recogniser (`PutFaceNeighbours`, `EachFaceNeighbours`, `ReplaceFaceGroups`, `FaceGroups`, `FaceGroupOf`), in SQLite, memory and `vectest`; removed with the recogniser's vectors and with a picture's faces put again.
  - The job (`internal/app`, a row in `jobplan.go` after Reading faces): the stored lists brought up to date at the start, new faces a minute after the recogniser's last write, the groups replaced in one write; an answer regroups at once. It needs from the match which faces are a tag's examples (`FaceMatch.picked`, `facetaken.go`) and which are suggested (the `face_match` evidence's boxes).
  - The calls: the view's counts and list, a page of a set's faces, Name… on a group (This is… for each face, one step of undo), Not the same person.
  - The tab (`frontend/src/ui/FaceCutout.tsx` gains `selected` first), the Tools menu's row, the sidebar's Faces to name, Show all faces in the tag's panel, All faces in the viewer's part.
  - The guide: an article on the Faces view, English and Czech, and a paragraph in Recognising by face; boards 146 (D8) and 147 (Q1) reworded.
- **Decided** (the owner, 2026-12-06): looking for faces still starts only when a person tag has "Recognise by face" on (0065 §1); the empty tab says how to start. **For the owner**: whether a group of strangers can be hidden for good.
- The second half resumes after ADR 0069 step 9 is merged: it adds to `core.go` and `shell.go`, which steps 7 to 9 rewrite.

### Animated previews in the grid

[0068](adr/0068-animated-previews-in-the-grid.md), board 150 (canvas page Browse). Built: the probe's length of a GIF or an animated WebP and the sweep of the files read before (`internal/app/animsweep.go`), the type as the tile's badge, `/anim/<id>` made on demand by the worker into the table `animations` of `thumbs.db`, the tile that plays under the pointer or at the cursor (`GridTile`, `ui/tileplays.ts`, `animations.ts`), the switch in Settings › Data and thumbnails, the line in Settings › Storage. Open:

- Board 150 is drawn (`design/canvas/project/UiAnimatedTiles.dc.html`) and waits for its place on the canvas page Browse and in Start here; the design system and the canvas wait to be published.
- Later, each with its own decision: video, stepping through frames in the viewer, APNG, animated AVIF and JPEG XL, an animation at the large thumbnail's size.

### A photo's location

[0067](adr/0067-showing-a-photos-location.md), board 149 (canvas page Viewer). Built: the part Location in the viewer's panel on a photo whose metadata gives a place. Open:

- **Decided by the owner:** no Open in maps, the app only shows that a place is there; and an assistant (MCP) is never told a picture's position, while `rl`, the owner's own command, gives it (0067 §5, §6).
- Later, each with a board first: search and filter by place, a map of the library, grouping by place.

### Sequences and metadata files

- Fitting the sequence finder's table (`sequences.Weights`: the weights, the bias, `Sure` 0.75) on the labelled pairs the owner's answers leave ([0061](adr/0061-sequences-and-metadata-files.md) §2, §3), with a line in Settings saying how many pairs there are and when the table was last fitted. Needs a board first.
- "Look for sequences here": a button that looks at the open folder again at the table's `Candidate` (0.5), its finds shown as less sure. Needs a board first.
- "Why isn't this a sequence?": for two or more pictures chosen, each clue the rules read and its part of the sum, from `Rules.Explain`. Needs a board first.
- A layout-likeness clue: the pictures' structure at a low resolution, colour ignored (a sketch against its render), beside the perceptual hash. Needs a board first.
- Add to a sequence… from a picture's menu in the grid; renaming from the part's heading (the service has `Rename`); the export's `sequence` line; `sequence:` in search; a sequence folded into one tile.
- The XMP sidecar after the JSON one ([0061](adr/0061-sequences-and-metadata-files.md) §5): tags as `dc:subject` and `lr:hierarchicalSubject`, the description, the source, a sequence as `dc:relation`, the app's fields in its own namespace; only when asked, through the gateway; another tool's `.xmp` merged, never replaced. Later still: other tools' `.xmp` read as evidence.

### Phase 8: the release

[0058](adr/0058-release-installer-updates-and-languages.md); boards 119 to 122. Done when a clean Windows machine installs, updates and uninstalls the app, keeping the library.

- The installer and uninstall (board 121): written, in English and Czech, with `rlsetup` and `internal/uninstall`; compiled and tried once NSIS is installed (above).
- Code signing, later: the installer and uninstaller signed (the `!finalize` lines); until then the release page says how to pass SmartScreen and gives each file's SHA-256.
- The grid at 100, 150 and 200% scaling and on several monitors.
- NVIDIA's terms for fetching CUDA and cuDNN for another user, read; their files keep coming only from NVIDIA's addresses, no mirror, none in the installer.

### The user guide and the site

[0064](adr/0064-user-guide-and-product-site.md); boards 138 to 145 (canvas page Guide and site), decided by recommendation; the outline, the style and one sample article are in [docs/guide](guide/outline.md).

- The guide's articles in English, then Czech, chapter by chapter as [outline.md](guide/outline.md) lists them; the pictures from the scratch library by one script.
- The Guide tab, Help, F1 and Learn more in the app; the guide embedded, searched in Go; the test that holds both languages, the bold words and the linked ids in step. The nine components ported to `frontend/src/ui`.
- The site: a static build from the same articles, in English and Czech; where it is hosted waits for the name and the public repository.
- Graphics memory measured (on request) and Windows 10 tried, before the requirements claim either.

## Done

Each line names the decisions that describe what was built.

- **Phase 0, measurements and proofs:** [measured-targets.md](measured-targets.md), [phase4-spike.md](phase4-spike.md); [0003](adr/0003-sqlite-single-store.md), [0005](adr/0005-worker-process.md), [0018](adr/0018-build-and-dependencies.md), [0039](adr/0039-measuring-performance-on-request.md).
- **Phase 1a, browse and view:** [0017](adr/0017-storage-layout-and-query-strategy.md), [0019](adr/0019-ui-to-app-communication.md), [0020](adr/0020-explorer-navigation.md), [0021](adr/0021-activity-aware-background-work.md), [0022](adr/0022-tabs-and-window-chrome.md), [0023](adr/0023-ui-foundation-and-design-system.md), [0024](adr/0024-deleted-and-missing-files.md), [0025](adr/0025-library-folder-rules-and-exclusions.md), [0026](adr/0026-thumbnail-sizes-and-on-screen-priority.md), [0029](adr/0029-bun-and-sql-migrations.md), [0030](adr/0030-interface-languages.md), [0031](adr/0031-stores-for-thumbnails-and-vectors.md), [0033](adr/0033-deleting-is-an-option-with-guards.md), [0035](adr/0035-sorting-by-several-keys.md), [0037](adr/0037-watching-library-folders.md), [0038](adr/0038-cleaning-up-thumbnails.md).
- **Phase 1b, full explorer:** [0011](adr/0011-windows-first-portable.md), [0020](adr/0020-explorer-navigation.md).
- **Phase 1c, tags by hand:** [0034](adr/0034-tags-added-by-hand.md), [0036](adr/0036-tags-with-a-description-matched-on-demand.md).
- **Phase 1d, tray, pins and the viewer's tools:** [0040](adr/0040-the-app-keeps-running-in-the-tray.md), [0041](adr/0041-pinned-items-in-the-sidebar.md), [0042](adr/0042-viewer-transforms.md).
- **Phase 2, sources:** [0043](adr/0043-sources-batches-and-file-identity.md).
- **Phase 3, tags and search:** [0045](adr/0045-phase-3-merge-review-and-search.md).
- **Phase 3b, views, undo and export:** [0046](adr/0046-phase-3b-views-undo-export-and-update-path.md).
- **Phase 4, fast models:** [0047](adr/0047-phase-4-fast-models.md), [0044](adr/0044-the-classifier-learns-rules-not-models.md), [0048](adr/0048-one-line-per-kind-of-background-work.md).
- **Phase 4b, tag identity:** [0049](adr/0049-tag-identity-aliases-and-relations.md).
- **Phase 4c, hardening:** [0050](adr/0050-one-gateway-for-file-operations.md), [0051](adr/0051-keep-the-last-count-recount-in-the-background.md), [0052](adr/0052-import-from-a-folder-and-copy-from-subfolders.md), [0053](adr/0053-a-tag-says-which-files-it-is-for.md), [0054](adr/0054-which-tags-show-where.md); [failure-paths.md](failure-paths.md), the [slow paths](measured-targets.md#still-slow-and-what-would-make-it-cheaper).
- **Phase 4d, find similar everywhere, search by a sentence, merging tags:** [0055](adr/0055-find-similar-from-anywhere.md), [0059](adr/0059-model-contracts-and-search-by-meaning.md) §4; boards 71 to 74.
- **Phase 4e, more formats and colour:** [0056](adr/0056-stand-in-images-for-more-formats.md), [0057](adr/0057-colour-palette-and-search-by-colour.md), [0045](adr/0045-phase-3-merge-review-and-search.md) §8; [phase4e-spike.md](phase4e-spike.md); boards 78 to 82.
- **Phase 5, descriptions:** [0008](adr/0008-two-tier-image-description.md), [0059](adr/0059-model-contracts-and-search-by-meaning.md), [0036](adr/0036-tags-with-a-description-matched-on-demand.md); [phase5-spike.md](phase5-spike.md); boards 83 to 93.
- **The code review of 2026-12-02:** rounds 1 to 5, in git.
- **The owner's lists of 2026-12-03 and 2026-12-04:** work and descriptions (boards 94 to 97), Settings and layout (98, 99, 102 to 104), selecting several items (107 to 109, 112, 113; [0060](adr/0060-selecting-several-items.md)), the status bar and the Queue by section (110), a tag's context and tags from descriptions (111), search by size (114), the Cards view (115), the wider import (116), sequences and their finders (117; [0061](adr/0061-sequences-and-metadata-files.md) §1 to §4), only the sure ones as a film (124), the Sequences tab of every suggestion, the surest first (125), the canvas by flow.
- **Phase 7, command line and MCP server:** [0028](adr/0028-command-line-and-mcp-server.md), [0062](adr/0062-the-public-json-shape.md), [0016](adr/0016-privacy-local-and-remote-producers.md) (the "never send" rules); boards 105 and 106. Left: the name and icon, the 4e samples (above).
- **Phase 8, so far:** metadata files beside the pictures (board 118, [0061](adr/0061-sequences-and-metadata-files.md) §5), Czech and Settings › Language (119), updates from GitHub Releases (120), scheduled copies of the library and the restore, also by `rl restore` (122); [0058](adr/0058-release-installer-updates-and-languages.md).

## Accepted limits

Agreed with the owner; no work planned.

- "Found from" works per file, not per tag, and its lines show no counts.
- The Medium section's counts are not cached.
- The file log has no index, so a deep page can read all ten files (about 1 s); "Show only this action's entries" works only for entries with an undo step.
- The details view keeps its own header, which sorts by several keys ([0035](adr/0035-sorting-by-several-keys.md)); the Table sorts by one. The import dialog's kind picker per level stays a form.
- Accessibility is keyboard access to everything and readable contrast; no screen-reader support.

## Not doing, or later

- **Later, not designed:** video (frames, aggregation, per-frame search); documents and text; a browser extension for one-click save; HEIC thumbnails ([0056](adr/0056-stand-in-images-for-more-formats.md)).
- **Linux, later** ([0011](adr/0011-windows-first-portable.md)): the estimate is on the branch `docs/linux-port-plan`.
- **Not doing:** gallery-dl or any downloader; reverse image lookup ([0032](adr/0032-no-reverse-lookup.md)); macOS; telemetry; reusing results across identical files; a Dialog with three actions; video thumbnails and stepping through an animation's frames ([0068](adr/0068-animated-previews-in-the-grid.md)); several separate libraries; library folders on network or removable drives; dragging files out to other programs; a separate catalogue repository the app checks while running ([build.md](build.md#the-catalogues-address)).

## Risks

- A Zig release breaks the worker build: one release pinned, the C shims keep library headers from Zig.
- NVIDIA's licences may not allow the app to fetch CUDA and cuDNN for another user: read before sharing (phase 8); the fallback is a user-installed CUDA.
- Wails v3 and Preact 11 are recent: exact pins; the Go core does not import Wails.
- VRAM contention with other GPU work: the governor holds model work while other programs use the card; models unload when idle.
