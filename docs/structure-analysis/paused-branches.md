# The three paused branches: how to finish and merge them (block 0b)

Analysis of 2026-12-06 against `main` at `029c41ca`. Read-only for the repository: nothing was changed in the main checkout or in the worktrees `file-facts`, `seq-round2`, `small-open`. The trial merges ran in throwaway worktrees (`.claude/worktrees/analysis-paused-*`, removed afterwards). The uncommitted files of `seq-round2` and `small-open` were copied into them and committed on a detached HEAD there.

Marks used below:
- **[trial]**: seen in a trial merge (conflict lists, `go vet` of the merged tree, a few `go test -short` runs).
- **[read]**: read from the diffs, not run.
- **[inferred]**: a judgement, not checked.

## Summary

| Branch | What it is | State | Conflicts with `main` [trial] | Effort |
|---|---|---|---|---|
| `feat/file-facts` | One model of a file's facts (review C19), metadata files that follow their picture (C22, board 132), the XMP sidecar merged into another tool's file (board 133) | Committed and finished, 5 commits, 77 files | 4: `canvas.json`, `docs/adr/README.md`, `internal/app/assistantfile.go`, `libtest/changes.go` | 1 to 1.5 h |
| `feat/sequences-round2` | Look for sequences here and Maybe (126), Why isn't this a sequence (127), the table fitted on the answers, Add to, Rename, `sequence:` in search, the export's sequence line, one tile per sequence (128) | 2 commits and 11 uncommitted files. The uncommitted part is finished: it moves the learning line from Settings › Files to Settings › Background work, and its test is updated | 14: `canvas.json`, 2 design-system bundles, GridTile README and preview, `sequences.ts`, `GridTile.tsx`, `ui/README.md`, `ContextMenu.tsx`, `Notice.tsx`, `Toolbar.tsx`, `folderCommands.ts`, `internal/app/sequences.go`, `libtest/changes.go` | 3 to 4 h |
| `feat/small-open` | Pictures dragged in from a web browser (board 136), the Queue's "Only what needs you" (137), the grids following the screen's scaling (136) | No commits: 60 changed and 10 new files, never committed, on base `dbda59e7` (173 behind `main`). Mostly finished, with loose ends (below) | 17: `UiStartHere`, `canvas.json`, `failure-paths.md`, `phases.md`, `api/jobs.ts`, `app.tsx`, `en.ts`, `cs.ts`, `fakeApi.ts`, `tilesize.ts`, `ListView.tsx`, `Notice.tsx`, `QueueSections.tsx`, `privacy.go`, `updatesettings.go`, `platform/platform.go`, `shell.go` | 3 to 4 h |

Findings that would break something:

1. **Migration clash.** `seq-round2` adds `20261230000010_sequence_maybe`. `main` already has `20261230000010_tag_faces`. Bun v1.3.0 refuses to open `library.db`: `migrate: duplicate migration ID 20261230000010 (files sequence_maybe and tag_faces)`. The trial merge failed 10 tests in `sqlitelib` this way [trial]. The fix: rename the files to `20261231000010_sequence_maybe.*`. With that name `sqlitelib` and `memlib` pass [trial].
2. **Two branches build the same thing.** `file-facts` and `seq-round2` each add `sequence` to `shape.FileDetail` (`rl info`, MCP `get_file`), in different shapes:
   - `file-facts`: `shape.Sequence{name, step, of, role, others}`. Confirmed sequences only, built from the facts model, with the other steps' names filtered by the assistant's scope.
   - `seq-round2`: `shape.FileSequence{name, step, steps, role, state}`. Confirmed and suggested, but not Maybe.

   The golden file `internal/shape/testdata/v1/file.json` can hold only one of them. Recommendation: keep `file-facts`' shape and drop `seq-round2`'s copy. Exact steps are in the `seq-round2` section, step 6. [trial: the combination compiles; shape, exchange and facts tests pass]
3. **`small-open` does not compile on `main`** without porting. The details [trial]:
   - Windows code now lives in `internal/platform/windows`.
   - `platform.FileDrag` and `platform.DragPoint` are now `contracts.FileDrag` and `contracts.DragPoint`.
   - The sent list is now `Core.Sent` (`SentList`), not `noteSent` and `sentSince`.
   - `c.Acting` is now `k.Run.Acting`.

   With the port in step 5 of its section, `go vet ./...` is clean.
4. All three Go sides together on `main` pass `go vet ./internal/... ./cmd/... .` [trial: `main` + file-facts + seq-round2 + small-open, with the resolutions below].
5. **The UI side was not compiled** (no `node_modules` in a throwaway worktree). Every UI port below is **[read]**. `wails3 task lint` and `test` are the check.

Merge order: **file-facts, then sequences-round2, then small-open.** The reasons are in the "Order" section.

ADR: `file-facts`' ADR becomes **0066**. 0066 is free on `main` and on every branch; 0070 is taken on `feat/faces-view`; the next free number after that is 0071.

---

## Before anything: save the uncommitted work (seq-round2, small-open)

Do this in each worktree itself, on its own branch, before `main` is merged in. Do not use `git stash`, `checkout` or `reset`.

```
cd .claude/worktrees/seq-round2
git status --short                 # expect 11 " M" lines, nothing untracked
git add -A
git commit -m "Sequences round 2: the learning line under Settings › Background work, as board 134's row (as the agent left it)"
git status --short                 # must be empty

cd ../small-open
git status --short                 # expect 60 " M" and 10 "??" lines
git add -A                         # takes the 10 untracked files too: webdrop*.go, webpicture*.go, screenRatio*.ts, UiWebDrop, UiQueueNeeds
git commit -m "Pictures from a web browser, the Queue's Only what needs you, scaling by the screen (boards 136, 137), as the agent left it"
git status --short                 # must be empty
```

The 10 untracked files of `small-open` are all intended:
- `design/canvas/project/UiQueueNeeds.dc.html`, `UiWebDrop.dc.html`
- `frontend/src/ui/screenRatio.ts` and its test
- `internal/app/webdrop.go`, `webpicture.go` and their tests
- `internal/platform/webdrop_windows.go` and its test

---

## 1. `feat/file-facts` (worktree `file-facts`)

### What it does [read]

Commits `bf224686` and `edfdf29e`, plus two merges of `main` from 12-04.

- **`internal/facts`**: one model of a file's facts. `internal/app/facts.go` builds it once.
- **Views of it**:
  - the export's file line and the JSON sidecar (`internal/exchange/facts.go`)
  - the XMP sidecar (`internal/xmp`: writer and merge, golden files, fuzzed)
  - the public shape: `FileDetail.sequence`, which `rl info` (`cmd/rl/print.go`) and MCP `get_file` (`PartSequence`) show
- **Metadata files follow their picture** through move, rename and delete (`internal/transfer/companions.go`, `app/fileops.go`, `delete.go`).
- **`written_files` keyed by what a file describes**: migration `20261230000030_written_identity`, with the store methods `WrittenOf` and `WrittenSequencesOf` in sqlitelib, memlib, libtest and `changes.go`.
- **UI**: the XMP rows of the Write metadata files dialog (`metafiles.ts`, `MetadataFiles.tsx`), with en and cs.
- **Design**: boards 132 `UiMetadataFollow` and 133 `UiMetadataXmp`, page "Library and sources". Their status lines say "decided by recommendation".

It is complete. Every new en key has a cs key [read]. There are tests for facts, xmp, exchange, companions and metafiles.

### Steps

1. Branch state: `git -C .claude/worktrees/file-facts status` is clean.
2. **Renumber the ADR to 0066, on the branch, before merging `main`:**
   - Run `git mv docs/adr/0065-one-model-of-a-files-facts.md docs/adr/0066-one-model-of-a-files-facts.md`, and change its title line to `# 0066: One model of a file's facts`.
   - Replace `0065` with `0066` in these lines, and only these. Every other `0065` in the tree is the faces' ADR and stays.
     - `AGENTS.md`: the `internal/exchange/` row (ADR 0065 in "a view of a file's facts"), and the new rows `internal/facts/` and `internal/xmp/`
     - `design/canvas/project/UiMetadataFollow.dc.html:20`
     - `design/canvas/project/UiMetadataXmp.dc.html:20` and `:75`
     - `docs/adr/0061-sequences-and-metadata-files.md:3`, `:170`, `:192`, `:196`, `:235`: the link `[0065](0065-one-model-of-a-files-facts.md)` and the bare "ADR 0065"
     - `docs/adr/0062-the-public-json-shape.md:23`
     - `docs/adr/README.md:73`: the row, link and number
     - `docs/plan.md:20` and `:42`
     - `docs/review-2026-12-04.md:56`
     - Go comments: `internal/app/assistantfile.go:17`, `internal/app/export.go:146`, `internal/app/facts.go:12`, `internal/app/metafilescontent.go:15`, `internal/exchange/facts.go:13`, `internal/exchange/facts_test.go:34`, `internal/facts/facts.go:2`, `internal/xmp/xmp.go:2`
   - Check: `git grep -n "0065" -- . ':!internal/models/testdata'`. On the branch, before the merge, nothing is left. After the merge, only the faces' lines remain: `recognising`, face, §2 to §7.
   - Commit: "The facts model's ADR is 0066 (0065 is the faces')".
3. `git merge main`. Four conflicts [trial]:
   - **`docs/adr/README.md`**: keep `main`'s rows and insert the facts row, renumbered, between 0065 and 0067. Order: 0064, 0065 (faces), 0066 (facts), 0067, 0068, 0069.
   - **`internal/app/assistantfile.go`**:
     - Imports: the union `api`, `conv`, `facts`, `mcp`, `metadata`, `shape`, plus `c`.
     - In `fill`: `out.Metadata, err = a.metadataOf(f.ID, s.owner)`. `main` added the `owner` argument (photo location, ADR 0067). The branch passes `f.ID`, not `id`.
     - Keep the branch's `factsFor`, `sequenceOf` and `sourcesOf(ctx, f)`, and `main`'s `withoutLocation`.
     - [trial: compiles; the resolved hunk is in `trial-ff-conflicts-resolved.patch` beside this file]
   - **`internal/library/libtest/changes.go`**, the `reads` list: `"WrittenFiles", "WrittenOf", "WrittenSequencesOf", "TagsByFace", "TagFaces", "FileTagFaces", "CountDescribeLeft", "EvidenceFiles",`.
   - **`design/canvas/project/canvas.json`**: see "The design canvas" below (script `canvasmerge.py`). The branch adds two boards on page `library` at (0, 9840) and (3040, 9840), and two `order` entries after `UiMetadataFiles.dc.html`. Nothing overlaps on `main` [trial].
4. `UiStartHere.dc.html` merges by itself [trial]. Check it with `starthere.py`: every page's `note` equals its rows. Library and sources goes from 7 to 9.
5. Semantic checks [trial: `go vet` clean]:
   - No new background job.
   - No new `Core.UseX`.
   - The new store methods are in memlib, sqlitelib, libtest and `changes.go`.
   - `facts.go` reads through `k.Lib`, as a Core helper, not a job: allowed.
   - `style.css`'s new rule uses tokens only.
6. Checks: the full `AGENTS.md` set (fmt, lint, build, test), then run the app on test folders:
   - Write metadata files with XMP.
   - Move or rename a picture with a sidecar beside it.
7. Publish the canvas with boards 132 and 133 and the Start here index. Name the page in the report: "Library and sources, boards 132 and 133".
8. Merge into `main` with a merge commit. Remove the worktree, as `AGENTS.md` says.

---

## 2. `feat/sequences-round2` (worktree `seq-round2`)

### What it does [read]

Commit `4bda7e1c` plus a merge of `main`. 98 files.

**Go:**
- `sequences.Fit`: logistic regression over the labelled pairs (`internal/sequences/fit.go`).
- `sequencetable.go`: the fitted table's record `sequence-rules.json` (`datafiles.SequenceRules`), with `Learning` and `SetLearning`.
- `Sequences.Look` with the looser table, and Maybe:
  - the field `contracts.Sequence.Maybe` and the mark `SequenceMark.Maybe`
  - migration `sequence_maybe`, with the undo triggers and the `maybe` column in `undotables.go`
- `sequenceexplain.go`: Why isn't this a sequence.
- The `picturesPrint` skip of unchanged folders.
- Search: the `sequence:` term (`search/parse.go`, `Query.Sequences`, memlib and sqlitelib).
- `Query.FoldSequences` and the setting `foldSequences`.
- The export: `sequence` lines (`exchange.Sequence`) and `ConfirmedSequences`.
- MCP and `rl`: `FileSequence` in the shape.

**UI:**
- Folder menu: "Look for sequences here", with a toast and Show them.
- Picture menu and selection bar: "Add to a sequence…" and "Why isn't this a sequence?".
- Dialogs `SequenceExplain`, `SequenceAddTo`, `SequenceRename`.
- Rename from the film's and the Sequences tab's heading.
- "Why this?" in the Sequences tab.
- The toolbar switch "Sequences as one tile", with the `GridTile` `stack` prop in the design system and `ui/`.
- The learning line in Settings.

**Design:** boards 126 `UiSequenceLook`, 127 `UiSequenceWhy`, 128 `UiSequenceLearn`, page `dupes`. All say "decided by recommendation".

**The 11 uncommitted files:**
- They move `SequenceSettings` from Settings › Files to Settings › Background work, as one `PropertyList` row in the words of board 134.
- They add `FittedOn` to `api.SequenceLearning`.
- They update the board, the ADR line, en, cs, the fake and the test.

This part looks finished and consistent: no old key is left used, and the test matches [read].

### Loose ends found [read]

- The design-system files were edited by hand: `components/GridTile/README.md`, `preview.html`, `bundle.css`, `index.d.ts`. `design/scripts/gen2.py`, which generates them, was not changed, so the next `gen2.py` run drops `stack`. `main`'s own GridTile change (animation, board 150) did go through `gen2.py`.
- The migration name clashes with `main` (finding 1).
- The `FileDetail.sequence` duplicate with `file-facts` (finding 2).
- The undo tables' comment in `sqlitelib/undotables.go` lists the trigger migrations; add the renamed one.

### Steps

1. Commit the 11 files as above.
2. Merge `main`: `git merge main`. Resolve in this order.
3. **Go** [trial: compiles after these]:
   - **`internal/app/sequences.go`**: `main` changed `newLoop` and `Start`. Result:
     ```go
     s := &Sequences{
         core: core, finders: finders, with: sequences.Refs(finders), stale: true, refit: true,
         dirs: map[c.DirID]bool{}, files: map[c.FileID]bool{}, prints: map[c.DirID]uint64{},
     }
     s.jobLoop = newLoop(api.JobSequences, s.loop)
     return s
     ...
     func (s *Sequences) Start() { s.loadTable(); s.Kick(); s.jobLoop.Start() }
     func (s *Sequences) loop(ctx context.Context) { s.passes(ctx, "sequences", s.Line, s.Held, s.pass, s.Kick) }
     ```
     Keep `main`'s `UseSequences` (`k.Runner.Add`, `k.embedded.Add`). The job is already in `jobplan.go`; no new row is needed. A fully merged copy is `trial-seq-sequences.go.merged` beside this file.
   - **`internal/library/libtest/changes.go`**: the sequences line keeps `"ConfirmedSequences"`, then the line `"WrittenFiles", ...` with `main`'s face reads. Once `file-facts` is in, it also has `"WrittenOf", "WrittenSequencesOf"`. [trial: without `ConfirmedSequences` the libtest table check fails]
   - **Rename the migration**: `git mv` both files `internal/library/sqlitelib/migrations/20261230000010_sequence_maybe.tx.{up,down}.sql` to `20261231000010_sequence_maybe.tx.{up,down}.sql`. The number is after `file-facts`' `20261230000030`. Then update:
     - `docs/adr/0061-sequences-and-metadata-files.md:155`, the migration name
     - `design/canvas/project/UiSequenceLook.dc.html:231`
     - the list in the comment at `internal/library/sqlitelib/undotables.go:15-22`

     [trial: `go test -short ./internal/library/...` passes with the new name]
4. **UI**: port the menus and the toast to `main`'s structure [read]. Each item: where it is on the branch, then the replacement on `main`.
   - **`views/folderCommands.ts`**: take `main`'s file. Then:
     - In `frontend/src/commands/menus.ts`, `folder` table: add `lookSequences: { label: "sequences.look.menu" }`.
     - In `folderCommands.ts`'s `handle("folder", {...})`: `lookSequences: (dir) => void seq.lookHere(dir.id)`, with `import * as seq from "../sequences"`.
     - Add `const lookItems = (dir: DirNode): MenuEntry<FolderCommand>[] => !dir.library || dir.excluded ? [] : [commandItem("folder", "lookSequences", {}, dir)];`.
     - In `folderCommandItems(dir, keyed)`, both returns get `...describeItems(dir), ...lookItems(dir), ...metadataItems(dir)`.
     - The branch's `t("key.importHere")` (folderCommands.ts:43 on the branch) is gone on `main`. Take `main`'s `hintOf("browser", "importHere")`.
   - **`views/ContextMenu.tsx`**: take `main`'s file. The branch's `MenuCommand` members `addToSequence` and `explainSequence` (ContextMenu.tsx:60-61), `sequenceItems()` (:107-117) and the `choose` lines (:249-250) become:
     - In `commands/browser.ts`, `browser` table, among the menu's own: `addToSequence: { label: "sequences.addTo.menu" }` and `explainSequence: { label: "sequences.explain.menu" }`.
     - In `actions.ts`'s `handle("browser", {...})`:
       ```ts
       addToSequence: { run: () => seq.askAdd(selectedFiles()), enabled: () => selectedFiles().length > 0 }
       explainSequence: { run: () => seq.explain(selectedFiles()), enabled: canMakeSequence }
       ```
       `actions.ts` already imports `./sequences`, so no new cycle.
     - In `ContextMenu.tsx`'s `tagItems()`: `...offered("makeSequence", "addToSequence", "explainSequence", "suggest", "describe")`.
   - **`views/Notice.tsx`**: take `main`'s file. The branch's `lookedText` (Notice.tsx:225-236) and its `groupActions` entry (:289-290) move to **`noticetext.ts`**:
     - A `lookedSentence(told)` returning `say("sequences.look.none")`, `say("sequences.look.found", { count })` or `say("sequences.look.foundMaybe", { count, maybe })`, called from `otherSentence`.
     - In `leadOffers`: `if (told.kind === "sequencesLooked") return told.suggested > 0 ? [{ label: say("toast.showThem"), act: { id: "openSequences" } }] : [];`.
     - Add `"openSequences"` to `PlainAct`.
     - In `Notice.tsx`'s `plain` map: `openSequences`, imported from `../tabs`, which exports it.
     - Add a case to `noticetext.test.ts`.
     - `notice.ts`'s `SequencesLooked` type merges by itself.
   - **`views/Toolbar.tsx`**: take `main`'s lines (`filtering.filter`, `run("newFolder")`, `labelOf`) and keep `<FoldSequences />` after `<SuggestedSequences />`. The `FoldSequences` function merges by itself.
   - **`sequences.ts`**:
     - Imports: `main`'s (`problem`, `boot`, `rows`, `live`) plus `import { say } from "./notice"`.
     - Keep the branch's block "the owner's own questions" and `main`'s `live("sequences", …)` at the end.
     - `s.complain` at sequences.ts:243, :268 and :299 becomes `problem.complain`.
     - `foldShown` (:109): `s.info` becomes `boot.info`.
     - `setFoldShown` (:113) calls `s.reloadShown()`. Move `setFoldShown` into `settings.ts` beside `setShowAppFiles`, which already does `updateSettings(..., () => s.reloadShown())`, and have Toolbar call it from there. That avoids a new `sequences → state` import.
   - **`views/SequenceSettings.tsx:12`**: `import { complain } from "../state"` becomes `from "../problem"`.
   - **`ui/GridTile.tsx`**: keep both sides.
     - `TileStack` and `TileAnimation`.
     - `Picture` destructures `stack, animation, onAnimationError, plays` from `PictureProps`, which extends `GridTileProps`, so `stack` is there.
     - The tile's class list gets `stack && "ap-tile--stack"`.
     - `GridTile.test.tsx` merges by itself.
   - **`ui/README.md`**, the GridTile row: `main`'s text and props, plus the branch's sentence about `stack` and `stack` in the props list.
5. **Design system** [read]:
   - Port `stack` into `design/scripts/gen2.py`:
     - GridTile's props, with the `index.d.ts` doc line
     - its README paragraph and props row
     - the CSS rules `.ap-tile--stack…` and `.ap-tile__stack…`, the 7 lines in the branch's `bundle.css`
     - the preview tile "A sequence as one tile"
   - Then run `python design/scripts/gen2.py design/system`. That settles the conflicts in `GridTile/README.md` and `preview.html`.
   - `bundle.js` is hand-written. Take `main`'s line with `Object.assign({...}, anim.own)` and add `p.stack && 'ap-tile--stack'` to its class list. Keep the branch's stack element: look at the branch's `bundle.js` around line 549 for where `p.stack` is drawn.
   - Copy `bundle.js` and `bundle.css` byte for byte to `design/canvas/project/ds/atelier-paper/components/`.
   - Copy the CSS to `frontend/src/ui/components.css`, as the branch did.
   - Publish the design system, then set `designSystems[0].version` and `copiedAt` in `canvas.json` to the new version.
6. **The shape, after `file-facts` is in `main`** (merge `main` again first). [trial: this combination compiles; the shape, exchange and facts tests pass]
   - Drop the branch's `shape.FileSequence`, `Assistant.sequenceOf(ctx, id)`, the `rl` print line, the `shape_test.go` value and the golden lines. Keep `file-facts`' versions of:
     - `internal/shape/shape.go`, `shape_test.go`, `testdata/v1/file.json`
     - `internal/mcp/shapes.go`, including the `jsonschema` text
     - `internal/app/assistantfile.go`
     - `cmd/rl/print.go`
   - In `internal/mcp/session.go`, both added the same line; it merges once.
   - `docs/adr/0062-the-public-json-shape.md:23`: `file-facts`' text.
   - `docs/adr/0061` §"Built, next, later", a conflict [trial]. Join the two tables:
     - Row 1: the branch's built list, with "Next: a layout-likeness clue".
     - Row 2: the branch's row, with "`sequence` in `rl` and MCP's file detail (confirmed only, the facts model, ADR 0066)".
     - Row 3: `file-facts`' row (JSON sidecar, sequence file, XMP with merge, files following their picture), plus "the export's `sequence` line".
     - "Later": IIIF, `picture.xmp` beside raw files, other tools' `.xmp` as evidence, keeping both in step.
     - Drop the branch's paragraph "The XMP sidecar is the more useful file…": it is built.
   - `docs/plan.md`, a conflict: drop the branch's XMP bullet and the "Add to a sequence…" bullet (both built). Keep `file-facts`' bullet "Other tools' `.xmp` read as evidence…" with the link to 0066.
   - **A choice for the owner**, by recommendation: with `file-facts`' shape, `rl info` and MCP name only a picture's confirmed sequence, not a suggested one. `seq-round2` named suggested ones too, with `state`. Recommendation: confirmed only, as the facts model and the sidecars have it. Ask only if the owner wants suggested sequences there.
7. **Canvas**: three boards on page `dupes`, at (3040, 7620), (0, 9740) and (3040, 9740), with `order` entries after `UiSequencesPage.dc.html`. No overlap with `main` [trial]. Start here: Duplicates and look-alikes goes from 6 to 9. Check with `starthere.py`.
8. Checks: the full `AGENTS.md` set. Then run the app on test folders:
   - folder menu › Look for sequences here, and the toast with Show them
   - picture menu › Add to a sequence… and Why isn't this a sequence?
   - rename from the film
   - the toolbar switch with one tile per sequence
   - Settings › Background work › Sequences
   - search `sequence:`
   - an export with a confirmed sequence
9. Publish the canvas (Duplicates and look-alikes, boards 126 to 128) and the design system (GridTile). Merge.

Block 2's UI fixes wait for this merge, as the plan says.

---

## 3. `feat/small-open` (worktree `small-open`)

### What it does [read]

All of it is uncommitted, on `dbda59e7`.

**Pictures from a web browser (board 136):**
- `internal/platform/webdrop_windows.go`: reads `FileGroupDescriptorW`, `FileContents`, `UniformResourceLocatorW` and "HTML Format" from the drag. `filedrop_windows.go` takes a drag without paths. Tests are included.
- `filedrop.go` (shell): `EnterWeb` and `DropWeb`, and `saveWeb` on the drop.
- `internal/app/webdrop.go`, `webpicture.go`, with tests:
  - The bytes come first, then a `data:` address, then a fetch through `Core.WebClient` (`models.ExternalClient`). The fetch happens only while `Settings.FetchDropped` is on (on by default) and is recorded in the sent list.
  - The picture is written to a scratch file (`datafiles.WebPattern`) and copied by a `transfer.KindWeb` transfer, with its clash question and undo step (`file.web`).
- Event `window.webpicture` (`api.WebPictureDrop`).
- Toasts `webSaved` and `webRefused`.
- The Privacy switch, and the fetches listed.

**The Queue's "Only what needs you" (board 137):** `queuenav.ts` (`onlyNeeds`, `needsYou`, `shownGroups`, `partShown`), `QueueSections`, `QueueLines`, `Queue`, and `api.JobAsking` on a transfer waiting at its clash question (`jobhooks.go`).

**Scaling (board 136):**
- `ui/screenRatio.ts`: the device pixel ratio as a signal, re-armed on change, with a test.
- Used by `tilesize.wantsLargeAt` (now by the tile's width), `VirtualGrid` (rows on the device pixel grid), `GridView` and `ListView` icons, and `viewzoom.dpr`.

**Docs:** ADR 0016 and 0026 edited in place, `failure-paths.md`, `phases.md`, `plan.md`. No new ADR.

### Is it finished? [read]

Mostly. Tests exist for every new Go file and for `queuenav`, `screenRatio`, `FileDrag` and `Queue`. Every new en key has a cs key. Loose ends:

- **Start here not counted.** It adds `UiWebDrop` to Browse › File operations and `UiQueueNeeds` to Queue › The Queue, but leaves both pages' `note` unchanged: 22 for 23 rows, and 8 for 9 [trial: `starthere.py`].
- **Boards placed outside their flows** in `canvas.json`:
  - `UiWebDrop` at (0, 23500) sits below the "Keyboard and selecting several" flow. On `main` it also overlaps board 113 `UiSelectingAlike` (1520, 21920, 2960×1900), because `main` moved that flow down 400 [trial].
  - `UiQueueNeeds` at (3040, 8940) sits beside `UiDescribeOnDemand` in the "Asked work" flow, while Start here lists it under "The Queue".
- **Privacy is out of step with `main`.** `main` rebuilt Privacy › Sent as one table of every request (board 131). The branch adds a separate "Pictures fetched…" block with the keys `privacy.sent.update.when`, `.to`, `.got` and `privacy.sent.updates.count`, which `main` removed (Privacy.tsx:175-180 on the branch) [trial: key check]. Board 136's Privacy part shows the old separate block too.
- **Stale references:** board 136's status line names `platform/webdrop_windows.go`, and `failure-paths.md`'s new row names `platform.TakeFileDrops`. On `main` these are `platform/windows/webdrop_windows.go` and `Desktop.TakeFileDrops`.
- **No note of the redirect host.** A fetch records `answered` as empty, so a redirect's host is not noted. `main`'s `SentList.Record(what, asked, answered, got)` shows "via". Return `resp.Request.URL.String()` from `download` and pass it.
- **A duplicate helper:** `dropScratchFile` in `scratch.go` duplicates `dropPasted`; one helper will do. `scratch.go` is in `.golangci.yml`'s `os.Remove` exclusions, so lint passes either way.

Not found: a TODO, a half-written function or a failing-looking test. Whether its agent ran the checks is not known; plan for a full check run.

### Steps

1. Commit the 70 files as above, untracked ones included.
2. `git merge main`. 17 conflicts [trial].
3. **Go: platform** [trial: these give a clean `go vet`]:
   - `internal/platform/platform.go`: take `main`'s.
   - Move the branch's `FileDrag` additions into **`internal/contracts/desktop.go`**:
     - `EnterWeb func(name, address string, at DragPoint)` and `DropWeb func(p WebPicture, at DragPoint)` in `contracts.FileDrag`, with their comments
     - a new `contracts.WebPicture{Name string; Data []byte; URL, HTML string}`
   - Run `git mv internal/platform/webdrop_windows.go internal/platform/windows/webdrop_windows.go`, and the same for `_test.go`. Then:
     - Package `windows`.
     - Import `reflib/internal/contracts`.
     - `WebPicture` becomes `contracts.WebPicture`.
     - In the test, `FileDrag` and `DragPoint` become `contracts.FileDrag` and `contracts.DragPoint`.
     - `gofmt`.
   - The branch's edits to `filedrop_windows.go` follow `main`'s rename to `internal/platform/windows/filedrop_windows.go` by themselves [trial]. `getData` and `onHeap`, which `webdrop_windows.go` uses, are there.
   - `filedrop.go` (shell): `platform.DragPoint`, `platform.FileDrag` and `platform.WebPicture` become their `contracts.` names.
4. **Go: shell and app**:
   - **`shell.go`**: keep the `webDrop atomic.Pointer[app.WebPicture]` field with `main`'s new field comments. `useModels` ends with:
     ```go
     core.WebClient = models.ExternalClient(core.Plat) // a picture a browser drags in as its address (board 136)
     sh.useLines(core, manager)
     ```
   - **`internal/app/privacy.go`** and **`updatesettings.go`**: take `main`'s (`s.core.Sent.Since`, `u.cfg.Sent.Record`). The branch's `noteSent`, `sentSince` and `sentMu` go.
   - **`internal/app/webdrop.go`**:
     - `noteSent(ctx, k.Lib, api.SentRequest{…})` becomes `k.Sent.Record(api.SentWebPicture, address, answered, got)`; see the redirect note above.
     - `ctx = c.Acting(ctx, c.ByDrop, "")` becomes `ctx = k.Run.Acting(ctx, c.ByDrop, "")` (`contracts.Run`).
   - **`internal/app/webdrop_test.go`** (two places): `sentSince(tctx, w.core.Lib, …)` becomes `w.core.Sent.Since(…)`.
   - Optional, for consistency: move `api.SentWebPicture` beside the other `Sent*` codes in `internal/api/updates.go`.
   - Other Go merged by itself and compiles: `core.go` `WebClient`, `jobhooks.go` `JobAsking`, `settings.go` `keyFetchDropped`, `transfers.go` `KindWeb`, `scratch.go`, `undofiles.go`, `datafiles/folders.go`, `transfer.go`, and `main.go`'s `RegisterEvent[api.WebPictureDrop]`.
   - The full Go port as applied in the trial is in `trial-small-open-go-on-main.patch` beside this file (a diff against `main`; non-Go conflicts there took `main`'s side, so use it for Go only).
5. **UI** [read]:
   - **`app.tsx`**: take `main`'s. Add `import { watchScreenRatio } from "./ui/screenRatio";` and call `watchScreenRatio();` in `start()`, for example after `void booted.then(tiles.startSize);`. It does not listen to Go, so it does not go through `live`.
   - **`tilesize.ts`** imports: `import * as problem from "./problem"; import { screenRatio } from "./ui/screenRatio";` (no `state`).
   - **`views/ListView.tsx`** imports: `import { row } from "../rows"; import { GridTile, Icon, screenRatio, type GridSection } from "../ui";`.
   - **`api/jobs.ts`**: keep all three constants (`JOB_ASKING`, `JOB_WAIT_FACE_TAG`, `JOB_WAIT_FACES`).
   - **`settings.ts:147`**: `s.info` becomes `boot.info` (`fetchDropped`).
   - **The Queue**: `s.worker` becomes `boot.worker` (`frontend/src/boot.ts`) in `views/Queue.tsx:80`, `views/QueueLines.tsx:20` and `views/QueueSections.tsx:69`, `:109`, `:165`. Drop the `state` imports that are no longer used.
   - **`views/QueueSections.tsx`**: `main`'s `useQueueKeys` runs `run("queue", command)`. Keep that, and change `main`'s handlers in the same file (around line 150 on `main`) to `"section.next": () => nav.step(1, boot.worker.value?.state)` and `"section.previous": () => nav.step(-1, boot.worker.value?.state)`. Keep the branch's `Checkbox` and filters.
   - **`views/Notice.tsx`**: take `main`'s. Port into **`noticetext.ts`**:
     - `FILE_WORK` gets `"webSaved"`. `fileSentence`: `if (told.kind === "webSaved") return say("toast.webSaved", { dest: told.dest });`.
     - `CLIP` gets `"webRefused"`. Its sentence picks the key by `told.reason` from a `Map<string, MessageKey>` of the five `toast.web.*` keys, with `toast.web.web_not_saved` as the fallback; only `web_fetch_failed` takes `{ host }`. No casts: a typed map, not a template key.
     - `offersOf`: `webSaved` takes the same buttons as `copiedTo` (Undo, then `{ id: "openFolder", dir }`).
     - `webRefused` with `reason === "web_fetch_off"` gets `[{ label: say("toast.privacySettings"), act: { id: "openSettings", section: "privacy" } }]`. Widen `Act`'s `section` union to include `"privacy"`, and check that `Notice.tsx`'s `run` passes `section` to `openSettingsAt`.
     - `failures` gets `"webRefused"`.
     - Add cases to `noticetext.test.ts`.
     - `notice.ts`, `transfers.ts`, `undo.ts` and `filedrag.ts` (whose listener is already under `live("filedrag", …)`) merge by themselves.
   - **`views/Privacy.tsx`**: take `main`'s (board 131: one table). Then:
     - Keep the switch and its hint from the branch's `Fetched`, under the table or as a part of Sent.
     - Show fetches as rows of `main`'s table:
       - `privacy.requests.what.web_picture` (en "A picture dragged in from a browser", and cs)
       - in `gotText`: for `web_picture`, `privacy.requests.got.web_fetch_failed`, `web_no_picture`, `web_too_large` (new keys, so the row tone is warn), else `t("privacy.fetch.picture", { type: r.got.toUpperCase() })`.
     - Drop `Fetched`, `fetchedText` and every `privacy.sent.update.*` use.
     - Design first: change board 136's Privacy part to `main`'s table (board 131) before the code, and say so on the board.
   - **`en.ts`, `cs.ts`, `test/fakeApi.ts`**: union of both sides. Each side added keys or fields next to the other's.
6. **Docs**:
   - `failure-paths.md`: keep `main`'s row (with `Desktop.TakeFileDrops`) and add the branch's new web-picture row.
   - `phases.md`:
     - Row "Lists": the branch's text.
     - Row 8: `main`'s text with ", scaling checked by hand (board 136)" added after "signing, scaling".
7. **Canvas** (see the canvas section):
   - `UiWebDrop` goes into File operations: a new row at (0, 21540), 120 under the row of boards 18 and 129, which ends at 21420. Then move the flow "Keyboard and selecting several" down by 1820: its note `flow-ui-6` from 21620 to 23440, `UiKeys` and `UiSelectingAlike` from 21920 to 23740.
   - `UiQueueNeeds` goes into The Queue: a new row at (0, 4960). Then move everything on page `queue` at y ≥ 5040 down by 2020: notes `flow-queue-2` and `flow-queue-3`, and the boards `UiQueuePalette`, `UiQueueDescriptions`, `UiQueueChecks`, `UiDescribeOnDemand`.
   - These offsets are **[inferred]** from `design/README.md`'s rule (rows 120 apart, flows 200 apart). Look at the canvas after.
   - `UiStartHere`: Browse to 27, Queue and work to 9. Resolve its conflict by keeping `main`'s `UiDeletingOff` row and adding `UiWebDrop` after it. Run `starthere.py`.
   - Board 136's status line: the paths as on `main`.
8. Checks: the full `AGENTS.md` set; this touches `frontend/`, the shell and platform. Then run the app on test folders, with these checked by hand:
   - Drag a picture from Edge or Chrome onto a folder and onto a folder's tab.
   - Drag an address only, with fetching on and off; the toast with "Privacy settings".
   - The fetch row in Privacy › Sent.
   - Queue › Only what needs you, with a copy waiting at its clash question.
   - Move the window between monitors of 100% and 150%; or change the scaling, if one monitor.

   A drag from a browser cannot be scripted through UI Automation; report it as checked by hand, or as not checked.
9. Publish the canvas (Browse, board 136; Queue and work, board 137), then merge.

---

## The design canvas (`canvas.json`)

`canvas.json` is one line of JSON, so git always conflicts on it. Merge it by board, not by text:

- **[trial]** `canvasmerge.py` (beside this file; listed at the end) takes `main`'s file whole, then applies the branch's own changes:
  - boards added, changed field by field, or removed
  - notes added or changed
  - `order` entries inserted after the same predecessor
  - top-level keys the branch changed and `main` did not

  It writes JSON exactly as the file is written (`json.dumps(…, ensure_ascii=True)`, no newline at the end). `main`'s file round-trips byte for byte.
  ```
  python <scratch>/analysis/canvasmerge.py <merge-base> <branch-tip> main > design/canvas/project/canvas.json
  ```
  Merge bases: `file-facts` and `seq-round2`: `5916ff62`; `small-open`: `dbda59e7`. For the second and third branch, `main` already holds the earlier ones. Then fix `small-open`'s positions as in its step 7.
- **Board numbers**: `main`'s app boards go to 150. The only numbers missing are 10 (dropped, ADR 0032), 126 to 128, 132, 133, 136 and 137, which are exactly these branches' boards. Nothing collides. After the three merges, boards 1 to 150 are all present except 10. "Boards 1 to 150" in `AGENTS.md` and `design/README.md` stays true. [trial]
- **Pages**: each branch's boards are on a page `main` already has (`library`, `dupes`, `ui`, `queue`); the `pages` list does not change.
- **`designSystems`**: `main` moved it to `1796486222-3d7b`. Only `seq-round2` changes the design system, so bump it after publishing.
- **Start here**: each page's `"note"` must equal its rows. After all three: Browse 27, Library and sources 9, Duplicates and look-alikes 9, Queue and work 9; the others as on `main`. `starthere.py` checks this and that every board (except Exploration) is listed once. `main`'s Start here grew to `min-height: 2500px`; check the page still fits after four more rows, since the height may need to grow.
- After each merge, publish the canvas with the new boards (`publish_files`, after `list_files`) and name the page and boards in the report.

## Order

1. **`feat/file-facts` first.**
   - Fewest conflicts (4, all trivial).
   - Committed and finished.
   - It brings the facts model that `seq-round2`'s `sequence` in `FileDetail` must give way to.
   - It brings the migration number `20261230000030` that `seq-round2`'s rename must come after.
2. **`feat/sequences-round2` second.**
   - It needs `file-facts` to settle the shape, ADR 0061 and 0062, `plan.md`, `print.go` and `assistantfile.go` once, rather than twice.
   - Block 2's UI fixes wait for it.
3. **`feat/small-open` last.**
   - Independent of the other two. Between them, only `api/settings.go` and `app/settings.go` (`FoldSequences` next to `FetchDropped`: keep both lines and both keys), `en.ts`, `cs.ts`, `phases.md` and the canvas conflict, all unions [trial].
   - It has the most unreviewed code (2,278 lines, never committed), the Privacy redesign, and checks by hand that only the owner's machine can do (a real browser drag, two monitors). Last gives it the most time without holding the others.

The three can be worked on at once in their worktrees: steps up to the first `git merge main`, the ADR renumbering, the design-system port. Merge them one after another, each merging `main` again just before.

Effort, honestly:
- `file-facts`: 1 to 1.5 h. Half of it is the full checks and the app run.
- `seq-round2`: 3 to 4 h. The UI ports to the registry and noticetext, `gen2.py`, the shape reconciliation, the checks, the app run.
- `small-open`: 3 to 4 h. The review of the diff, the platform move, Privacy (board, then code), noticetext, the Queue, canvas re-layout, the checks, the checks by hand.
- About 7 to 9 h in all, done one after another. The plan's 4 to 6 h holds only if two run at once.

## Risks

- **Losing the uncommitted work.** Commit in place first, with `git add -A` (`small-open` has 10 untracked files), and check that `git status` is empty after. No `stash`, `checkout -- .` or `reset` in those worktrees. The structure plan's rule "nothing in these worktrees is thrown away" depends on this.
- **The migration clash.** If merged as is, every library open fails on start; the tests catch it. There is a further risk if anyone ran `seq-round2`'s build on a real data folder: `bun_migrations` would then hold `20261230000010` as `sequence_maybe` while `main`'s `tag_faces` never ran, and the renamed migration would fail on "duplicate column maybe". Per the memory rule, agents ran only on their own folders, so this is unlikely [inferred]. Do not inspect the owner's `library.db`; ask if a start fails.
- **Behaviour dropped by choosing one shape.** `rl info` and MCP would no longer name a suggested sequence, which `seq-round2` built. This needs a line in the report.
- **Generated design files edited by hand** (`seq-round2`). The next `gen2.py` run would erase the GridTile stack from the design system. Fix it in `gen2.py`, not only in its output.
- **Code that merges cleanly but goes around the new structure.** Each of these would compile, or nearly:
  - a menu line kept in `ContextMenu`'s own switch, which `main` no longer has, so the ported pieces must go into the command tables
  - a toast mapped in `Notice.tsx` instead of `noticetext.ts`
  - Privacy's separate fetched block
  - `s.worker` and `s.info` imported from `state`

  Lint (`import-x/no-cycle`, types) and the Vitest suite should catch most of them. Read the four files named above by eye too.
- **`canvas.json` overlap**: `UiWebDrop` covers board 113 on `main`. Re-layout as in step 7, and view the canvas.
- **ADR renumbering**: a bulk replace of `0065` would also rewrite the faces' references, which are many in `internal/` and `docs/`. Replace only the lines listed in the `file-facts` section. Once `feat/faces-view` (ADR 0070) is merged later, its `docs/adr/README.md` will conflict trivially with the new 0066 row.
- **Checks not done here**: the UI was not type-checked or tested in the trial; lint and the full Go tests were not run (only `go vet ./...` and `go test -short` of `internal/library/...`, `shape`, `exchange`, `xmp`, `facts`, `sequences`, `search`, `contracts`). All three merged Go trees vet clean.

## Helper scripts (in this folder)

- `canvasmerge.py BASE BRANCH [THEIRS=main]`: the board-wise merge of `canvas.json`, written to stdout.
- `starthere.py [REV]`: checks Start here against `canvas.json`. Without REV, reads the working tree; run it from the repository root.
- `canvasdiff.py`, `canvas2.py`, `canvas3.py`: the boards, order and overlaps a branch and `main` changed.
- `keys.py BASE TIP`: catalogue keys a branch adds, uses that `main` removed, or lacks in `cs.ts`.
- `stateuse.py BASE TIP`: the branch's new uses of `state.ts` exports that `main` moved.
- `trial-ff-conflicts-resolved.patch`, `trial-seq-sequences.go.merged`, `trial-small-open-go-on-main.patch`, `trial-all-three-go-on-main.patch`: the trial's Go resolutions, for reference. They are not to be applied blindly: the non-Go conflicts in them took `main`'s side.

The scratch folder can be cleared by a reboot. `canvasmerge.py` is short; here it is in full:

```python
"""Three-way merge of design/canvas/project/canvas.json by board.
usage: python canvasmerge.py BASE_REV BRANCH_REV [THEIRS_REV=main] > merged.json"""
import json,subprocess,sys
def load(rev): return json.loads(subprocess.check_output(["git","show",rev+":design/canvas/project/canvas.json"]))
base,br=load(sys.argv[1]),load(sys.argv[2]); th=load(sys.argv[3] if len(sys.argv)>3 else "main")
out=json.loads(json.dumps(th))
def merge_map(key):
    b,o,t=base.get(key,{}),br.get(key,{}),out.setdefault(key,{})
    for k,v in o.items():
        if k not in b:
            if k in t and t[k]!=v: print("CONFLICT add",key,k,file=sys.stderr)
            t[k]=v
        elif v!=b[k]:
            if k not in t: print("CONFLICT changed on branch, removed on main",key,k,file=sys.stderr); continue
            for f in set(v)|set(b[k]):
                if v.get(f)!=b[k].get(f):
                    if t[k].get(f)!=b[k].get(f) and t[k].get(f)!=v.get(f): print("CONFLICT field",key,k,f,file=sys.stderr)
                    if f in v: t[k][f]=v[f]
                    else: t[k].pop(f,None)
    for k in b:
        if k not in o and k in t: del t[k]
merge_map("boards"); merge_map("notes")
for k in br:
    if k not in ("boards","notes","order") and br[k]!=base.get(k):
        if out.get(k)!=base.get(k) and out.get(k)!=br[k]: print("CONFLICT top",k,file=sys.stderr)
        else: out[k]=br[k]
order=list(out["order"]); bo=br["order"]
for i,k in enumerate(bo):
    if k in base["order"] or k in order: continue
    prev=bo[i-1] if i else None
    pos=order.index(prev)+1 if prev in order else len(order)
    order.insert(pos,k)
order=[k for k in order if not (k in base["order"] and k not in bo)]
out["order"]=order
sys.stdout.write(json.dumps(out,ensure_ascii=True))
```
