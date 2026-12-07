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

The findings are in [review-2026-12-04.md](review-2026-12-04.md), ranked; each item of its Part 1 says whether it is done and by which merge. D24 to D26 and D28 are built (boards 129 to 131, 160): Delete explained while deleting is off, nothing unbuilt in Storage or the metadata dialog, the Tools menu with keys for Review, Tags, Duplicates and History, every request to the internet in the sent list, and the file log by the innermost folder where a library folder overlaps the app's. C20 and C21 are built (boards 134 and 135: one path per job for a tag's pictures, Images for a tag answered as Review; one search by meaning; note and description each saying what it is for; the models' pause as "Only when I say"). C19 (one model of a file's facts, [0066](adr/0066-one-model-of-a-files-facts.md)), C22 (metadata files follow their picture, board 132), the XMP sidecar (board 133) and the sequence in the public JSON are built. D29 is done: the metadata files beside the pictures are never hashed and never make their folder due. D28's last part is built (`feat/folder-overlaps`): the update's requests name the host that answered (board 131 D5), and the library, data and models folders never overlap, an overlap made before said on Settings › Folders (board 160). E31 and E32 are built (boards 161 and 162: one word, one meaning for look alike, a new tab, alike names, check and import; Settings › Window and tray, the whole-library switches in Models and Tags, Review's intro and empty text). C18 waits on the owner (above).

## Open work

The structure work of 2026-12-05 (ADR 0069 steps 4 to 25, `internal/models` divided, the small fixes it found) is ordered in [structure-plan.md](structure-plan.md).

### The owner's ideas of 2026-12-06

Ordered in [structure-plan.md](structure-plan.md) block 7; each board is agreed before its code.

- Bugs: no drag inside the window works (#12, a pointer-event drag in the UI); Tools and the progress level on the tabs' middle line (#11); the tags chosen in Import from a folder put on files all already there, which "Nothing to import" offers no way to do (#7, the rest: a board first).
- Built: changes made outside the app in the file log, a kind of their own (#10, board 155, ADR 0050 §12); a face declined or drawn by hand (#9, board 156, [0065](adr/0065-recognising-a-person-by-face.md) §8); the sidebar's section In the pictures, People (the Faces tab, the groups of faces to name its badge) and Descriptions, out of To sort out, ordered and hidden in Settings › Sidebar (#8, #13, board 153 C; boards 96, 103, 123, 125, 130, 151).
- Board drawn and waiting for the owner's answer: the grid's gap, Comfortable and Compact (#1, board 154).
- Built: a person searched by name finds the pictures where the face was recognised too (#4, board 159, canvas page Search; [0045](adr/0045-phase-3-merge-review-and-search.md), [0065](adr/0065-recognising-a-person-by-face.md) §8).
- To talk about first: NSFW pictures found and hidden on request (#5).

### Browse, Queue and selection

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

[0070](adr/0070-the-faces-view-and-groups-of-unnamed-faces.md), board 151 (canvas page Tags and review, `UiFacesView.dc.html`), asked for by the owner on 2026-12-05; built by recommendation in two halves, the board for the owner to look at.

- **Built**: `internal/facegroups` and its check on public photos (`internal/models/real_facegroups_test.go`, 0070 §7), each recogniser's cut in its catalogue entry and the registry (`Registry.GroupCut`); `library.db`'s `face_apart` with undo, folded with a file (`SetFacesApart`, `FacesApart`); `vectors.db`'s face lists and groups under the recogniser (`PutFaceNeighbours`, `EachFaceNeighbours`, `ReplaceFaceGroups`, `FaceGroups`), gone with a picture's faces and with the model; the census of every face (`internal/app/facecensus.go`, with the gate `facesLookedFor`), the job `facegroups` (`facegroupsjob.go`), the calls (`FacesService`: `facesview.go`, `facesanswers.go`); the tab (`frontend/src/faceview.ts`, `views/Faces*.tsx`), the Tools menu's row, the sidebar's way in (People in In the pictures since board 153), Show all faces in a person's panel, All faces in a face's menu, the viewer over the tab with the boxes and the part Faces; FaceCutout `selected`; the guide's `faces-view` article and a paragraph in `recognising-by-face`, English and Czech; boards 125, 130, 146 (D8), 147 (Q1) and the design system's FaceBox `yours` reworded.
- **Decided** (the owner, 2026-12-06): looking for faces still starts only when a person tag has "Recognise by face" on (0065 §1); the empty tab says how to start.
- **Done** (2026-12-07, board 151's D8 and section 13, 0070 §4): Hide these faces on a group's More menu, kept in `library.db`'s `face_hidden` with undo (`SetFacesHidden`, `ClearFacesHidden`, `FacesHidden`); a group half hidden or more leaves the list and the count of faces to name (People's badge), new faces falling into it hidden too (`internal/app/faceshidden.go`); the toggle Hidden lists them with Show again (`FacesService.Hide`, `Show`, `Overview.Hidden`); a face named leaves the hidden faces; never read by the recogniser or a person's rule.
- **Done** (2026-12-07, [board 163](../design/canvas/project/UiFacesLikeReview.dc.html), owner's Q1 to Q10, 0070 §2, §4): the tab laid out as Review. A person is one page in two parts, Suggested and Confirmed, each its own set with its own count, ticks and pages (`FacesService.Faces` on the sets `waiting` and `person` of a tag; the confirmed show however many wait); Review's ticks in place of the selection, the sure suggestions ticked first (`ShownFace.Sure`, `Like`); Confirm, Reject, Not <name> and Take back your answer on many faces, one call and one step each (`Answer`, `TakeBack`, `internal/app/facesmany.go`); a group named with every face ticked; the kinds People, To name and The others with their counts; the list in Tables with a 16 px face, People by Wait; the list held still with a Banner of the faces that came (`Found`); the face's pane with its photo (`views/FacesFace.tsx`); Review's keys (`frontend/src/faceparts.ts`, `faceanswers.ts`, `facemove.ts`); FaceCutout `suggested`, `badge` and a tick. Board 151's sections 2, 4 and 10 are replaced.
- **Open**: the note of board 151's section 11 (shown once under the first group, with Got it); a toast of its own for two groups kept apart (it reads as a face taken out). Not built, as nothing asks for them: taking back one Not the same person but by undo (`ClearFacesApart`), and a face's group read from the store (`FaceGroupOf`): the view reads the job's groups in memory.

### Animated previews in the grid

[0068](adr/0068-animated-previews-in-the-grid.md), board 150 (canvas page Browse). Built: the probe's length of a GIF or an animated WebP and the sweep of the files read before (`internal/app/feature/thumbwork/animsweep.go`), the type as the tile's badge, `/anim/<id>` made on demand by the worker into the table `animations` of `thumbs.db`, the tile that plays under the pointer or at the cursor (`GridTile`, `ui/tileplays.ts`, `animations.ts`), the switch in Settings › Data and thumbnails, the line in Settings › Storage. Open:

- Board 150 is drawn (`design/canvas/project/UiAnimatedTiles.dc.html`) and waits for its place on the canvas page Browse and in Start here; the design system and the canvas wait to be published.
- Later, each with its own decision: video, stepping through frames in the viewer, APNG, animated AVIF and JPEG XL, an animation at the large thumbnail's size.

### A photo's location

[0067](adr/0067-showing-a-photos-location.md), board 149 (canvas page Viewer). Built: the part Location in the viewer's panel on a photo whose metadata gives a place. Open:

- **Decided by the owner:** no Open in maps, the app only shows that a place is there; and an assistant (MCP) is never told a picture's position, while `rl`, the owner's own command, gives it (0067 §5, §6).
- Later, each with a board first: search and filter by place, a map of the library, grouping by place.

### Sequences and metadata files

- A layout-likeness clue: the pictures' structure at a low resolution, colour ignored (a sketch against its render), beside the perceptual hash. Needs a board first.
- Other tools' `.xmp` read as evidence (`dc:subject`, `lr:hierarchicalSubject`, `dc:description` as a producer's claims, the merge weighing them; [0066](adr/0066-one-model-of-a-files-facts.md)); `picture.xmp` beside raw files as a choice; "metadata files out of date" with Write again, once both sidecars are in use. Each needs a board first.

### Phase 8: the release

[0058](adr/0058-release-installer-updates-and-languages.md); boards 119 to 122. Done when a clean Windows machine installs, updates and uninstalls the app, keeping the library.

- The installer and uninstall (board 121): written, in English and Czech, with `rlsetup` and `internal/uninstall`; compiled and tried once NSIS is installed (above).
- Code signing, later: the installer and uninstaller signed (the `!finalize` lines); until then the release page says how to pass SmartScreen and gives each file's SHA-256.
- The grid at 100, 125, 150 and 200% scaling and on two monitors of different scaling, checked by hand by the owner: the list on board 136 (the code's part is built: the ratio followed, the thumbnail by the tile's width, the rows on device pixels).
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
- **The owner's lists of 2026-12-03 and 2026-12-04:** work and descriptions (boards 94 to 97), Settings and layout (98, 99, 102 to 104), selecting several items (107 to 109, 112, 113; [0060](adr/0060-selecting-several-items.md)), the status bar and the Queue by section (110), a tag's context and tags from descriptions (111), search by size (114), the Cards view (115), the wider import (116), sequences and their finders (117; [0061](adr/0061-sequences-and-metadata-files.md) §1 to §4), only the sure ones as a film (124), the Sequences tab of every suggestion, the surest first (125), "Look for sequences here" and Maybe (126), "Why isn't this a sequence?" (127), the table fitted on the answers, Add to a sequence…, Rename, `sequence:` in search, the export's line and one tile per sequence (128), the canvas by flow.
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
