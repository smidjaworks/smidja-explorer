# UI gaps: work lists for the next UI agent

Read-only audit of `main` at `029c41ca` (2026-12-06). Sources: `docs/structure-plan.md` §2 and §7 (§7, the owner's ideas, is only on the unmerged branch `docs/plan-ideas`, commit `ae2e5c53`; `ideas.md` in the main checkout is the raw list).

How each claim was checked:
- **[tsc]**: checked with the type checker (`typescript7`, `npm run typecheck`) and ESLint in the throwaway worktree `.claude/worktrees/analysis-ui` (now removed).
- **[test]**: checked by running a temporary Vitest file there.
- **[ast]**: checked by a script that parses `frontend/src` with the TypeScript compiler API (`_tools/apiuse.cjs`; its output `apiuse.tsv` was not kept). For every `api/*.ts` export it decides whether the export reaches a value import from `bindings/` (models excluded) or `@wailsio`, following calls between exports in `api/`.
- **[read]**: checked by reading the code only.

## Summary

1. **No view calls Go through `../api`** [ast]. There are 26 non-test views with a value import from `../api`:
   - 20 import only pure constants (reason codes, `JOB_*`, `LANE_*`, `ROLE_*`, `STEP_ROLES`, `REVIEW_KINDS`, ...).
   - 2 import pure helpers: `metadataReasonOf` and `outsidePictureUrl`.
   - 6 use `import * as api` for types only. Switching those 6 to `import type * as api` passes tsc and ESLint [tsc].
   - Nothing has to move into a state module. What is left is a guard so this stays true (§1).
2. **Wrong key hints the owner should see** [read]:
   - The toolbar's pin button says Ctrl+D, but Ctrl+D pins the selection when anything is selected.
   - The toolbar's Import… says Ctrl+I, but Ctrl+I imports into the one selected library folder when there is one.
   - TagField shows "T" in 9 places; T reaches the field in only 1 (the viewer's Tags). In the other 8 it is wrong: Privacy, Review names (2), the tag editor, the tag manager (2), the viewer's face naming, and the look-alike group. Every mounted TagField also takes the focus on T, so the face field may take T from the viewer's tag field (needs a check).
   - The tile's heart says "(S)" and the tile's Find similar says "(Shift S)". Both keys act on the selection, not the tile under the pointer.
   - The image-search button says "(Ctrl+V)". After a cut or copy in the app, Ctrl+V pastes files instead.
3. **Registry gaps**:
   - The viewer's 8 tool titles have the key written into the sentence (16 strings across en and cs).
   - The pin, Import, view and size controls show no key or a key written by hand.
   - Duplicates reads Shift and Ctrl off the press.
   - Batches' Ctrl+Enter is read off the press.
   - The Queue's F6 is already in the registry but missing from the key help.
   - Collections has a dead `onRowKey`.
   - Also found: ListFind's own Ctrl+K handler and hint, the sequence step menu's literal "Ctrl+Shift+Up", and the "?" key of the key help outside the registry.
4. **Listener registry**: add optional topics to `Live`: `onThumbs`, `onTags`, `onCounts`, `onSources`. Also add `early` and `booted` hooks. Then `app.tsx` names no module. The real registration order was printed [test]. Two parts register before `tagging` (`duplicates` and `filemodels`), so they need `after: ["tagging"]` to keep "tagging first" for tags.
5. **Descriptions move**: UI only. Go stores the row keys of `work` without checking them [read].
6. **Grid gap**: the row height is `rowOf = picture + 6 + 20 + 12` (`views/GridView.tsx:36`). The `+ 12` is the space under the name; it is typed as a number, not taken from a design token. The space beside a tile is `GAP = 8` (`--space-2`). A Compact setting needs a Go setting key, as `tileSize` has.
7. **Overlap with `feat/sequences-round2`**:
   - The branch changes `en.ts`, `cs.ts`, `Toolbar.tsx`, `GridView.tsx`, `Settings.tsx`, `GridTile` (UI and design system), `components.css`, `internal/api/settings.go`, `internal/app/settings.go`, `folderCommands.ts`, `ContextMenu.tsx`, `Notice.tsx`, `SequencesChosen.tsx` and `App.tsx`. Its uncommitted files add `SettingsMore.tsx` and `SequenceSettings.tsx`.
   - Wait for it: the toolbar items, the grid gap and anything in Settings.
   - Can start before it merges: §1, the live registry, the viewer titles, Duplicates, Batches, the Queue, Collections, TagField and the Descriptions sidebar move. Each of these touches `en.ts` and `cs.ts` at most.

---

## 1. Views importing `../api` as values [ast]

Every name is pure: none reaches a binding. The column "Go call → state module" is therefore empty, and only the action column has work.

| View | Names imported as values (api file) | Kind | Action |
|---|---|---|---|
| BackgroundGpu.tsx | BACKGROUND_MODES (roles) | const | keep |
| DescribeLibrary.tsx | REASON_NO_DESCRIPTION_MODEL (describe) | const | keep |
| DescriptionsTop.tsx | DESCRIPTION_SORTS, MODEL_BY_YOU, SHOWS (descriptions) | const | keep |
| FileLogSettings.tsx | FILE_LOG_LEVELS (filelog) | const | keep |
| LibraryChecks.tsx | REASON_NO_DESCRIPTION_MODEL, REASON_NO_EMBEDDER, REASON_NO_DESCRIBED_TAG | const | keep |
| Lookalikes.tsx | REASON_NO_EMBEDDER (similar) | const | keep |
| MetadataFiles.tsx | metadataReasonOf (metadatafiles) | pure function | keep (or move to a `*Text.ts` beside it) |
| QueueFacts.tsx | OVERRIDE_PAUSE (roles), REASON_USER_PAUSE (background) | const | keep |
| Review.tsx | REVIEW_KINDS (review) | const | keep |
| Similar.tsx | REASON_NO_EMBEDDER, REASON_NOT_EMBEDDED | const | keep |
| SimilarFace.tsx | REASON_NO_FACE_MODELS, REASON_FACE_NOT_READ (faces) | const | keep |
| SimilarOutside.tsx | outsidePictureUrl (outside), REASON_NO_EMBEDDER | pure function, const | keep (builds a URL string, no call) |
| Sources.tsx | SITE_UNKNOWN (sources) | const | keep |
| sourceText.ts | FOUND_FROM (review) | const | keep |
| TagManagerTaggers.tsx | ROLE_TAGGER, ROLE_PHOTO (roles) | const | keep |
| ViewerSequence.tsx | STEP_ROLES (sequences) | const | keep |
| jobCards.ts | REASON_NO_PROGRAM, REASON_ENDED_TWICE (describe), JOB_OFF (jobs) | const | keep |
| linesText.ts | REASON_SERVER_STARTS, REASON_SERVER_DOWN, JOB_WAIT_FACES, JOB_CHECK_PASSED, JOB_NOT_ASKED, JOB_OFF, JOB_WAIT_FACE_TAG, JOB_WAIT_WATCHING, JOB_WAIT_MORE_TAGS, JOB_WAIT_QUIET | const | keep |
| nowText.ts | LANE_THUMBNAIL (work) | const | keep |
| statusSegments.ts | OVERRIDE_PAUSE, REASON_USER_PAUSE | const | keep |
| menuParts.ts | only types (`api.Collection`, `api.DirNode`, `api.RoleMode`) | types | `import type * as api` [tsc] |
| pictureLines.ts | only `api.FileRow` | types | `import type * as api` [tsc] |
| QueueProcessed.tsx | only `api.WorkDone`, `api.WorkPage`, `api.WorkSort` | types | `import type * as api` [tsc] |
| TagAbout.tsx | only `api.Tag`, `api.TagLink` | types | `import type * as api` [tsc] |
| TagManagerContext.tsx | only `api.Tag`, `api.TagLink`, `api.TagSuggestedBy` | types | `import type * as api` [tsc] |
| ViewerTaggers.tsx | only `api.ModelOnFile`, `api.ReviewEntry` | types | `import type * as api` [tsc] |

No file outside `src/api/` imports `bindings/` or `@wailsio` [read, grep].

**Guard so it stays true** (recommended, about 30 min). Add a test beside `live.test.ts` that reads `views/*.ts(x)` the way `live.test.ts` does, through `import.meta.glob` with `?raw`. It should fail on any value import from `../api` whose name is a function of `api/` that reaches `bindings/`. Two simpler options:
- The ESLint rule `@typescript-eslint/no-restricted-imports` with `allowTypeImports: true` and an allowlist. ESLint cannot allowlist names, so it would have to list the calls, which is not practical.
- Move the constants into a small `api/codes.ts` and allow only it. This is more churn.

**State modules with presentation work** [read]. Nothing glaring. These state modules build display strings with `t()` and could move to `views/*Text.ts`, as `sourceText.ts`, `linesText.ts` and `nowText.ts` already are. This is optional and low value:
- `sources.ts` (`siteNamed`, `batchName`, batch rows and titles)
- `location.ts`
- `tagfaces.ts`
- `cards.ts`
- `palettes.ts` (`palette.band` title)
- `medium.ts` (the badge title)
- `holds.ts`
- `searching.ts` (the excerpt texts)

## 2. What the command registry does not hold yet

The proposed helper is shared by several rows below. Add to `commandtext.ts`:

```ts
titleOf(scope, id, ...on) => hint ? t("command.title", { label: labelOf(...), key: hint }) : labelOf(...)
```

The new i18n key is `command.title`: en `"{label} ({key})"`, cs `"{label} ({key})"`. The key is then always formatted by `formatKey`: "Shift R", "Ctrl D", "Del".

| # | Where (file:line) | Today | In the registry | i18n (en and cs) | Visible change |
|---|---|---|---|---|---|
| 2.1 | `views/ViewerBar.tsx:81,83,106-109,207`; `views/FullScreenBar.tsx:47,49,51,52,54`; `Tool` at `ViewerBar.tsx:88-100` | `Tool` takes `label={t("viewer.zoom.in")}`, the key written into the sentence ("Zoom in (+)"); aria-label = title = that sentence | `Tool({ icon, command, label? })`: aria-label = `labelOf("viewer", command)`, title = `titleOf("viewer", command)`. Scope `viewer`, ids `zoomIn`, `zoomOut`, `turnLeft`, `turnRight`, `flipX`, `flipY`, `fullScreen`, `back` (all exist). FullScreenBar's leave button passes `label={t("viewer.leaveFullScreen")}`, because `back`'s label is "Leave full screen, then back to the grid" | Remove `viewer.zoom.in`, `viewer.zoom.out`, `viewer.turnLeft`, `viewer.turnRight`, `viewer.flipX`, `viewer.flipY`, `viewer.fullScreen`. Change `viewer.leaveFullScreen` to "Leave full screen" (cs "Ukončit celou obrazovku"), without "(Esc)". Add `command.title`. Check `help.fullScreen` "Full screen" for the button | Yes, small. The tooltip format changes: "Turn left (Shift+R)" becomes "Turn left (Shift R)", and "Zoom out (−)" stays "(−)" through the `hint`. aria-labels lose the key; the tests query by the new names. |
| 2.2 | `views/ViewerBar.tsx:35` (FindButton), `:50` (LikeButton), `:126` (heart) | `t("viewer.findSimilar")` "Find similar (Shift S)", `t("palette.like.title")` "(Shift C)", `t("favourite.add/remove")` "(S)" | `titleOf("viewer","similar")`, `titleOf("viewer","palette")`; heart: `titleOf("viewer","favourite")` with own label (`action.favourite` / `action.unfavourite`, the browser handler's pattern) | Remove the "(…)" parts. `viewer.findSimilar` becomes unused here, but see 2.3. Change `palette.like.title` to "Images with a palette like this one" + key from registry. Change `favourite.add` and `favourite.remove` to no key | No (the same keys, formatted the same) |
| 2.3 | `views/TileFind.tsx:23`, `views/GridView.tsx:298` (the tile's heart) | Tile buttons say "(Shift S)" and "(S)" | **Hint wrong**: in the browser, S and Shift+S act on the *selection* (`actions.ts` `toggleFavourite`, `findSimilar`), not the tile under the pointer. Use `t("action.findSimilar")` and the favourite labels without a key on tiles | Same keys as 2.2. `viewer.findSimilar` can then go, once 2.2 uses the registry | **Yes**: the tiles' tooltips lose the key. Owner to agree. |
| 2.4 | `views/Toolbar.tsx:178-193` PinButton | title `pins.toolbar.pin` "Pin this folder to the sidebar (Ctrl+D)" / `pins.toolbar.unpin`; runs `pins.togglePinned([open folder])` | **Hint wrong** when anything is selected: Ctrl+D (`browser.togglePin`, `actions.ts:449`, `pinTargets()` at 390) pins the selection. Either drop the key from the title, or write it only while nothing is selected: `titleOf("browser","togglePin")` when `selectedItems()` is empty | `pins.toolbar.pin` → "Pin this folder to the sidebar"; `pins.toolbar.unpin` → "Pinned to the sidebar. Unpin" | **Yes**: the hint goes or becomes conditional |
| 2.5 | `views/Toolbar.tsx:80-92` ImportButton | title `folderImport.button.title` "Import a folder here, with tags (Ctrl+I)"; runs `fi.begin(open folder)` directly | **Hint wrong** when one library folder is selected: Ctrl+I (`actions.ts:177-189` `importTarget`) imports into that folder. Write the key only when `importTarget()` is the open folder (the rule `folderCommandItems(keyed)` already follows, `views/folderCommands.ts:44-52`). The button can stay a direct `fi.begin`, since it means "here" | `folderImport.button.title` → "Import a folder here, with tags", the key added by `command.title` | **Yes**: the hint becomes conditional |
| 2.6 | `views/Toolbar.tsx:349-358` View | `SegmentedControl` with `segments(viewModes,"view")`; no key shown | The options get `title: titleOf("browser", "view.grid" \| "view.list" \| "view.details" \| "view.cards")` (Ctrl 1 to 4 exist; `SegmentOption.title` exists, `ui/SegmentedControl.tsx:11`; its doc says "why a disabled choice cannot be made", so widen it to "the tooltip") | none | Yes, new tooltips (Ctrl 1, Ctrl 4, Ctrl 2, Ctrl 3, in that segment order). Needs a board |
| 2.7 | `views/Toolbar.tsx:364-382` TileSize | `Slider` with no key; `Slider` has `title` (`ui/Slider.tsx` props) | title: `keysText([hintKey("browser","bigger"), hintKey("browser","smaller")])` in a sentence, e.g. `toolbar.size.keys` "Bigger and smaller: {keys}" | Add `toolbar.size.keys` | Yes, a new tooltip. Needs a board |
| 2.8 | `views/Toolbar.tsx:66-68` New folder, `:71-73` Settings | New folder uses `labelOf`, no key. Settings uses `t("toolbar.settings")`, the same text as `help.settings` | New folder title `titleOf("browser","newFolder")` (Ctrl Shift N). Settings: `labelOf("tabs","tab.settings")`, title `titleOf(...)` (Ctrl ,) | Remove `toolbar.settings` if unused elsewhere | Yes, new tooltips. Optional |
| 2.9 | Sort (`Toolbar.tsx:303-328`, `SortOrder.tsx`) | No key exists for any sort | Nothing to move. Add commands only if the owner wants keys for sorting | none | No |
| 2.10 | `views/Duplicates.tsx:44-53,109-117`; `commands/tools.ts:105-118` | The `dupes` table binds `ArrowLeft`, `shift+ArrowLeft` and `ctrl+ArrowLeft` to the same `previousCopy` (the same for 4 directions); the view reads `e.shiftKey` / `e.ctrlKey` (`moveOf`) | 12 commands: `previousCopy` etc. (keys: the plain arrow, label `dupes.keys.choose`), `previousCopy.stretch` etc. (`shift+Arrow…`, label `dupes.keys.run`, which exists), `previousCopy.keys` etc. (`ctrl+Arrow…`, new label `command.dupes.moveKeys`). Handlers `pickAt(move, "pick" \| "stretch" \| "keys")`; `onCopyKey` loses `moveOf`; `isMove` reads the id's base | Add `command.dupes.moveKeys` ("Move the keys only") | No. `CopyKeys` (`DuplicatesGroup.tsx:197-206`) may keep `key.name.arrows` / `key.name.shift` / `key.name.esc`, since one hint stands for four arrows |
| 2.11 | `views/Batches.tsx:56-77,230` | `open` bound to Enter; the scope is `loose`, so Ctrl+Enter finds `open`, and the view checks `event.ctrlKey` → `openChosen("newTab")`; the key hint is built by hand `[t("key.name.ctrl"), ...key("open")]` | `batches.openTab: { label: "batches.keys.openTab", keys: ["ctrl+Enter"] }` (loose matching tries `ctrl+Enter` before `Enter`, `keymap.ts:59-61`). Handler `openTab: () => openChosen("newTab")`; remove lines 73-74; hint `key("openTab")` | none (`batches.keys.openTab` exists, no values) | No |
| 2.12 | Queue F6: `commands/tools.ts:8-12`, `views/QueueSections.tsx:147-151` | Already in the registry (`queue.section.focus`, F6) and handled | Only gap: the key help. `keyhelp.ts` group `view` has `queueSection` but no F6 row. Add `row("queueFocus", key("queue","section.focus"))` | Add `help.queueFocus` (e.g. "Between the Queue's sections and the page"); update the pinned list of `keyhints.pinned.test.ts` | Yes, a new row in the key help |
| 2.13 | `views/Collections.tsx:100-104` (own collections), `:134-140` + `:163` (`onRowKey`); `views/SavedViews.tsx:39-43` | F2 is read as `e.key !== "F2"`. `collection` and `savedView` tables give F2 and Ctrl+Shift+Up/Down as `hint` only. **`onRowKey` is dead**: `CollectionLine` draws only Favourites (`:44-46`), and both branches skip Favourites | Mirror the pins (`pins.ts:116`, `views/Pins.tsx:136-141`): give `collection.rename` and `savedView.rename` `keys: ["F2"]`, and `up`/`down` `keys: ["ctrl+shift+ArrowUp"/"…Down"]` (the list moves them; the view ignores up/down as Pins does). The view runs `commandFor("collection", e)`. Delete `onRowKey` and its `onKeyDown` at `:163` | none | No |
| 2.14 | Chips: `commands/filemenus.ts` `suggestion.confirm` (hint Enter) and `suggestion.reject` (hint Backspace); `ui/Chip.tsx:15,55-58` | The keys are `ui/Chip`'s own (press = Enter or Space, Backspace = the cross) | Correct as hint-only: a `ui/` component has no scope. Optional: a test in `ui/Chip.test.tsx` that ties the hints to Chip's keys | none | No (the hints are right) |
| 2.15 | `views/TagField.tsx:204` (`keyHint={hintOf("viewer","tag")}`), `:239-251` (`useCursor` focuses on every `tagging.fieldWanted` bump) | Every TagField shows "T" and grabs the focus on T | Add a prop `takesT?: boolean` (default false): only then show `hintOf("viewer","tag")` and follow `fieldWanted`. Pass it only in `views/ViewerTags.tsx:72`. T works there: `viewer.ts:517,593-601` → `tagging.fieldWanted` | none | **Yes**: the "T" hint goes from 8 fields where T does nothing: `Privacy.tsx:61`, `ReviewNames.tsx:249` and `:292`, `TagEditor.tsx:87` (T opened it; inside, T types), `TagManagerIdentity.tsx:172`, `TagManagerPanel.tsx:198`, `ViewerFaces.tsx:124`, `LookalikeGroup.tsx:108`. **Possible bug** [read, unverified]: with a face's name field open in the viewer, both it and the tag field run the focus effect on T, and the last one wins. Also a look-alike group under a look-only viewer may take T |
| 2.16 | `views/ListFind.tsx:48-57,67` (used by Duplicates, ReviewGroups, Sequences, TagManager, TagManagerPairs) | Its own `useWindowKey` for Ctrl+K and `keyHint={t("list.findKey")}` | Add `find: { label: "<tab>.keys.find", keys: ["ctrl+k"] }` to `dupes`, `review`, `sequences` and `tagManager` (as `batches.find`). ListFind takes `keyHint` from the caller: `hintOf(scope,"find")`. The window handler goes; each tab's key handler runs `find` | Remove `list.findKey`; add find labels where missing | No ("Ctrl K" is formatted the same) |
| 2.17 | `views/ViewerSequence.tsx:58-76` (step menu) | `hint: t("sequence.menu.earlierKey")` "Ctrl+Shift+Up" written by hand; no registry scope | New menu scope `sequenceStep` (`open`, `earlier` hint `ctrl+shift+ArrowUp`, `later` hint `ctrl+shift+ArrowDown`, `notStep`), lines through `commandItem` | Remove `sequence.menu.earlierKey` and `sequence.menu.laterKey` | Yes, small: "Ctrl+Shift+Up" becomes "Ctrl Shift Up" (cs "Šipka nahoru" from `key.name.up`) |
| 2.18 | `views/KeysHelp.tsx:29` | "?" read as `event.key !== "?"` | `tabs.help: { label: "help.title"?, keys: ["?"] }`. Check `keymap.nameOf` for a Shift-made "?" (exact matching may name it `shift+?`; test it) | none | No |
| 2.19 | `views/SequencesChosen.tsx:81` `sequences.notStep.title` "Not a step of this (Delete)" | Correct (the × shows only on the step under the keys) | `titleOf("sequences","notStep")` | Remove "(Delete)" from en and cs | Yes, small: "(Delete)" becomes "(Del)" (`key.name.delete`) |
| 2.20 | `views/ImageSearch.tsx:113` `outside.button.title` "(Ctrl+V)" | Ctrl+V searches with an image only while nothing is cut or copied in the app (`outside.ts:89-90`); otherwise it pastes files | Write the key only while `outside.pastesPicture()` | Change `outside.button.title` to no key; add the key through `command.title` | **Yes**: the hint becomes conditional |

Prose that names keys stays as it is (it is help text, not a hint): `pins.hint`, `drop.*`, `help.how`, `help.redo`, `tagman.links.move`, `*.moveHint`, `settings.parts.move`, and the queue and history help texts.

## 3. What the listener registry does not hold yet

Today (`app.tsx:36-88`) [read], `start()`:
1. `closing.listen()`. This must stay before Boot.
2. `state.start(tabs.start)`, which is Boot.
3. `library.start()`. It listens to `onLibraryScan`, `onDirsChanged` and `onFilesReset` before Boot.
4. After Boot: `listenAll`, then `closing.booted(boot)`, then `metadata.startPanel(boot)`, then `tiles.startSize(boot)`.
5. Without waiting: `datafolder.announce()`, `integrity.announce()`, `tagging.readVocabulary()`, then the effects `tagging.start()`, `medium.start()` and `metadata.start()`.
6. `listenToChanges()`, before Boot.

The real registration order of `live()` was printed after importing `app.tsx` [test]:

`rows, state, sources, undo, batchlist, duplicates, filemodels, filesource, animations, collections, copies, copyup, outside, models, modelwork, jobs, describing, tagging, metadata, tagscoring, faces, descriptionsview, exchange, transfers, filedrag, filelog, queuelines, findsimilar, folderimport, lookalikes, missing, palettes, review, personfaces, photorules, sequences, tagmanager, suggestions, viewer, pins, savedviews, searching, seqlist, suggesting, updates`

**Proposed form.** Extend `Live` in `live.ts`:

```ts
export interface Live {
  listen?: () => void;
  readAgain?: () => void;
  after?: readonly string[];
  /** Before Boot: effects and one-off reads that need nothing from Boot. */
  early?: () => void;
  /** Boot answered: takes what it carries (settings), before listen. */
  booted?: (boot: BootInfo | null) => void;
  onThumbs?: (files: number[], all: boolean) => void;   // thumbs.ready
  onTags?: (files: number[], all: boolean) => void;     // tags.changed
  onCounts?: (change: CountsChange) => void;            // counts.changed
  onSources?: () => void;                               // sources.changed
}
```

`live.ts` imports types only, so `BootInfo` and `CountsChange` come in with `import type`. A new small module `liveevents.ts` imports `./api` and subscribes once, for example `api.onTagsChanged((f, a) => each("onTags", f, a))`, walking `names()` in order. This keeps `live.ts` free of `api`. `app.tsx` then becomes:

```
closing.listen(); const booted = state.start(tabs.start);
startEarly(); listenToTopics();            // before Boot, as today
booted.then((b) => { listenAll(); bootAll(b); });
api.onMissedEvent(readAllAgain);
```

The modules per event:

| Event | Today's order (`app.tsx`) | Modules that register the topic, in registry order | Order to keep |
|---|---|---|---|
| thumbs.ready | rows, metadata (then `duplicates.ts:662` subscribes itself in its `listen`) | rows `onThumbs: thumbsReady`, duplicates (move its own `api.onThumbsReady` into `onThumbs`), metadata | rows first: already so |
| tags.changed | tagging, viewer, suggestions, filemodels, personfaces, tagmanager (if shown and all), duplicates (if shown and `dupes.shows`), review, savedviews | duplicates, filemodels, tagging, review, personfaces, tagmanager, suggestions, viewer, savedviews | `tagging.changedElsewhere` first (its synchronous `rows.reread` and `s.reloadAfterDisk`, `tagging.ts:104-113`): give `duplicates` and `filemodels` `after: ["tagging"]`. This also moves them after tagging in `readAgain`, which is harmless (each reads Go independently). The rest change relative order. By reading, each handler reads Go independently and none reads another's state synchronously |
| counts.changed | suggestions (`review`), sources (`sites`), tagging (`tagUses`, `inView`), tagmanager (if shown); review subscribes itself in `listen` (`review.ts:593`) | sources, tagging, review (move its own subscription), tagmanager, suggestions | No dependency [read] |
| sources.changed | sources, filesource, batchlist (if shown) | sources, batchlist, filesource | No dependency [read] |
| `early` | `datafolder.announce`, `integrity.announce`, `tagging.readVocabulary` + `tagging.start`, `medium.start`, `metadata.start`, `library.start` | Add `datafolder`, `integrity`, `medium` and `library` to `liveparts.ts` with `live(name, { early })` | `library.start` before Boot (as today) |
| `booted` | `closing.booted`, `metadata.startPanel`, `tiles.startSize` | `metadata`, `tilesize` (new part). `closing` stays outside: its `listen` must precede Boot (`live.test.ts` `elsewhere`), so either keep `closing.booted` in `app.tsx` or register `closing` with `booted` only and leave its `listen` in `elsewhere` | After `listenAll`, as today |

The work:
- Files: `live.ts`, a new `liveevents.ts`, `app.tsx`, `liveparts.ts`, `live.test.ts` (new cases: topics run in order; no module but `liveevents.ts` calls `api.onTagsChanged`, `onCountsChanged`, `onSourcesChanged` or `onThumbsReady`).
- Handlers move into the registrations of: `tagging`, `viewer`, `suggestions`, `filemodels`, `personfaces`, `tagmanager`, `duplicates`, `review`, `savedviews`, `rows`, `metadata`, `sources`, `filesource`, `batchlist`, `tilesize`, `medium`, `library`, `datafolder`, `integrity`.
- Each module's `readAgain` already calls its handler with `([], true)`, so the handlers exist.
- The conditions `tabs.tagsShown()`, `duplicatesShown()` and `batchesShown()` move into each module's handler (they already import `tabs`).

## 4. Descriptions move and the grid's gap

### 4a. Descriptions out of Library folders, into the tools beside Review (#8, #13)

Today: the row is `DescriptionsRow` at `views/Sidebar.tsx:68-85`, drawn as a child of `LibraryGroup` (`:59-66`). It is already a tool tab (`tabs.ts:45,209,457-465`), already in the Tools menu (`views/ToolsMenu.tsx:26,55`, after Batches), and already has Ctrl+Shift+D (`commands/browser.ts` `tabs["tab.descriptions"]`).

| File | Change |
|---|---|
| `views/Sidebar.tsx` | Remove `DescriptionsRow` and its imports (`dv`, `describing`, `descriptionsShown`, `openDescriptions`, `formatNumber`), and `TreeGroupProps.children` if no other use. Update the header comment (lines 1-14) |
| `views/SidebarWork.tsx` | `WORK_ROWS` gains `"descriptions"` at the place the board says (next to `review`). `WORK_LOOK.descriptions = { icon: "book", open: () => openDescriptions() }`. `workName` → `t("sidebar.descriptions")`. `countOf` → `dv.counts.value?.described` when > 0, or 0 while `describing.inUse()`. **Board question**: "To sort out" rows show a count of what waits; Descriptions shows the pictures described, so decide count or none. `isCurrent` → `descriptionsShown()`. Update the header comment |
| `views/SidebarRowsSettings.tsx:23,163` | No code change (reads `WORK_ROWS` / `workName` / `WORK_LOOK`); check its test |
| `itemorder.ts` | No change. A stored `work` order without `"descriptions"` takes it at its default place (`arranged`) [read] |
| `views/ToolsMenu.tsx:46-60` (`ORDER`) | Move `"descriptions"` beside `"review"` if the board says so |
| `keyhelp.ts:136-150` (`view` group) | Optionally move the `descriptions` row next to `review` |
| `sidebarorder.ts` | No change (the sections stay; only a row moves) |
| i18n `en.ts` / `cs.ts` | `sidebar.descriptions` stays. Rename `sidebar.work` ("To sort out") only if the board renames the section |
| Tests | `views/SidebarDescriptions.test.tsx` (rewrite for the new place), `views/SidebarRowOrder.test.tsx`, `views/WindowStrip.test.tsx` (Tools menu order) |
| Go | None: `internal/app/itemorder.go:20-23` checks the list and sort, not row keys |
| Design | Canvas boards 65 (sidebar), 96 (Descriptions, D2), 123 (row order), 130 (Tools menu); `design/canvas/project/` (`canvas.json` is also changed by `feat/sequences-round2`) |

### 4b. The grid's gap: Comfortable and Compact (#1)

Where the row gap comes from [read]:
- `views/GridView.tsx:36`: `rowOf = picture + 6 + 20 + 12`. The 6 is `.ap-tile { gap: 6px }` (`ui/components.css:173`) between the picture and the name. The 20 is the name line (`--type-body` 13px/20px, `ui/tokens.css:39`). **The 12 is the empty space under the name.** It is a number in TS that matches `--space-3` but is not read from it.
- Cells are `gridAutoRows: rowHeight` with `align-items: start` and no row-gap (`ui/VirtualGrid.tsx:163-168`, `ui/ui.css:58-63`). The space from the name to the next picture is therefore 12px plus the name's lower half-leading (about 3.5px), about 15 to 16px. The space beside a tile is 8px: `GAP` (`tilesize.ts:63`) and `column-gap: var(--space-2)` (`ui/gridLayout.ts:109`).
- The extra lines add their own space above: `CAPTION = 20`, `STRIP = 4 + 8`, `TAG_LINES = 4 + 24 + 4 + 24` (`GridView.tsx:37-40`).
- The other screens (Review `ReviewGroup.tsx:44`, FoundTiles without a caption `FoundTiles.tsx:27`, TagMatch `TagMatch.tsx:39-40`) draw no name: `tile + 8`.

| Area | Files and change |
|---|---|
| Go setting | `internal/api/settings.go`: `Settings.GridSpacing string \`json:"gridSpacing"\``, and `SaveGridSpacing(spacing string) error` on the settings service interface (beside `SaveTileSize`, `:323-325`). `internal/app/gridspacing.go` (new, modelled on `internal/app/tilesize.go`): `keyGridSpacing = "gridSpacing"`, the values `comfortable` (default) and `compact`, `storedGridSpacing` through `readOffered`, and `errGridSpacing`. `internal/app/settings.go:~160`: read it into `Settings`. `internal/api/doc.go`: `ReasonGridSpacing`. A test modelled on the tile size's. Bindings regenerate on `wails3 build` |
| UI API | `api/settings.ts`: `saveGridSpacing`; `test/fakeApi.ts`: the fake |
| State | `tilesize.ts`, or a new `spacing.ts`: `spacing` signal, `startSpacing(boot)` (a `booted` hook if §3 is done first; else `app.tsx:45` beside `tiles.startSize`), `setSpacing`, `under()` (12 or the compact value) |
| Grid layout | `views/GridView.tsx:36` (`+ 12` → `under()`); `views/FoundTiles.tsx:29,31` (`captionedRowOf`, `stripRowOf` end in `+ 12`); `views/FileCard.tsx:15-30` (`cardRowHeight` adds `GAP` under a card; decide whether Compact changes cards); `views/CardsView.tsx:36,63`. CSS grids with tiles: `.dupes__cards` and `.seqs__steps` (`style.css:2081,2166`, `gap: var(--space-3)`) if "every grid" includes them |
| Token | Optionally a token (`--tile-under` or similar) in the design system's `tokens.css`, so the 12 stops being a typed number; the TS side still needs the number for `rowHeight` |
| Settings screen | `views/Settings.tsx:137-150` (Appearance): a `SegmentedControl` "Spacing: Comfortable / Compact" under Theme |
| i18n en and cs | `settings.spacing`, `settings.spacing.comfortable`, `settings.spacing.compact` |
| Tests | `views/TileSize.test.tsx` (measures rows), the GridView and FoundCards tests, a Settings test |
| Design | The design system's GridTile (`design/system/project/components/GridTile/`, also changed by `feat/sequences-round2`); canvas board 66 (the one size) and the Settings › Appearance board |

## 5. Effort and overlap with `feat/sequences-round2`

`feat/sequences-round2` changes these files: 92 committed, plus 11 uncommitted in `.claude/worktrees/seq-round2`. The ones that matter here:
- UI: `i18n/en.ts`, `i18n/cs.ts`, `i18n/format.ts`, `i18n/index.ts`, `notice.ts`, `sequences.ts`, `ui/GridTile.tsx`, `ui/components.css`, `ui/README.md`
- Views: `App.tsx`, `CollectDialogs.tsx`, `ContextMenu.tsx`, `GridView.tsx`, `Notice.tsx`, `SelectionActions.tsx`, `Sequence*.tsx`, `SequencesChosen.tsx`, `Settings.tsx`, `SettingsMore.tsx` (uncommitted), `Toolbar.tsx`, `folderCommands.ts`
- Go: `internal/api/settings.go`, `internal/app/settings.go`
- Design: the GridTile design files, `canvas.json`

| Item | Effort | Files touched | Overlap with seq-round2 |
|---|---|---|---|
| 1. `import type` in 6 views + a guard test | 30 to 45 min | 6 views, one new test | none |
| 2.1 to 2.2 viewer titles through the registry | 1 h | `ViewerBar.tsx`, `FullScreenBar.tsx`, `commandtext.ts`, en/cs, tests | en/cs only |
| 2.3 tile tooltips without a key | 15 min | `TileFind.tsx`, `GridView.tsx:298` | **`GridView.tsx`** |
| 2.4 to 2.8 toolbar (pin, Import, view, size, New folder, Settings) | 1.5 h + boards | `Toolbar.tsx`, `ui/SegmentedControl.tsx` doc, en/cs | **`Toolbar.tsx`** (the branch adds `FoldSequences`) |
| 2.10 Duplicates' moves | 1 h | `commands/tools.ts`, `Duplicates.tsx`, en/cs, `keymap` tests | en/cs only |
| 2.11 Batches' Ctrl+Enter | 20 min | `commands/tools.ts`, `Batches.tsx` | none |
| 2.12 Queue F6 in the key help | 20 min | `keyhelp.ts`, en/cs, the pinned hints list | en/cs only |
| 2.13 collections and saved views keys, dead `onRowKey` | 30 min | `commands/sidemenus.ts`, `Collections.tsx`, `SavedViews.tsx` | none |
| 2.15 TagField `takesT` | 30 min + check the focus bug | `TagField.tsx`, `ViewerTags.tsx`, tests | none |
| 2.16 ListFind Ctrl+K | 45 min | `ListFind.tsx`, `commands/tools.ts`, 5 views, en/cs | en/cs only |
| 2.17 step menu scope | 30 min | `ViewerSequence.tsx`, `commands/`, en/cs | en/cs only (`ViewerSequence.tsx` is not in the branch, but sequences are) |
| 2.18, 2.19, 2.20 "?", Del, Ctrl+V | 30 min | `KeysHelp.tsx`, `SequencesChosen.tsx`, `ImageSearch.tsx`, en/cs | **`SequencesChosen.tsx`** |
| 3. live topics + early/booted | 2 to 3 h | `live.ts`, `liveevents.ts` (new), `app.tsx`, `liveparts.ts`, `live.test.ts`, about 19 modules | none (`app.tsx` is not in the branch; `views/App.tsx` is) |
| 4a Descriptions row move | 1 h after the board | `Sidebar.tsx`, `SidebarWork.tsx`, `ToolsMenu.tsx`, `keyhelp.ts`, tests | en/cs and canvas only |
| 4b grid spacing | 3 to 4 h after the board (Go + UI + tests) | see 4b | **`GridView.tsx`, `Settings.tsx`, `internal/api/settings.go`, `internal/app/settings.go`, GridTile design files** |

The owner should see these visible changes before they are built: 2.3, 2.4, 2.5, 2.15 and 2.20 change a hint that is wrong today; 2.1, 2.17 and 2.19 change how a key is written; 2.6, 2.7, 2.8 and 2.12 add hints.
