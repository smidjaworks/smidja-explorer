# The structure work: what is left

What the structure review of 2026-12-05 left open, in the order to do it. Done so far, each its own merge and green on `main`: the fakes out of the app, the worker protocol checked on both sides, one `Job` and `JobRunner`, Windows under `internal/platform/windows`, one command registry, smaller UI states, the jobs on the store parts they read, `contracts.Run`, and [ADR 0069](adr/0069-internal-app-divided-by-feature.md) steps 1 to 3 (`apierr`, `event`, `setting`).

The rules for every step below are those of `AGENTS.md` (a worktree and branch each, `main` merged in just before the merge, nothing visible changes), with the checks cut as the next section says. That section holds for this plan only; `AGENTS.md` is unchanged.

## The analyses behind this plan

On the evening of 2026-12-06 six read-only analyses mapped this work on `main` as it then was (`029c41ca`); their full results are in [structure-analysis/](structure-analysis/), and each block below names the one it follows. The analysis programs they wrote (a `go/types` tie counter, a gopls v0.24.0 build, a rename dry-run script) were left in the session's scratch folder and may be gone; the reports say how to remake them.

| Analysis | What it settles |
|---|---|
| [paused-branches.md](structure-analysis/paused-branches.md) | Block 0b: every conflict of the three paused branches with its resolution, tried by trial merge |
| [adr0069-steps-4-9.md](structure-analysis/adr0069-steps-4-9.md) | Blocks 1 and 3: the exact files, renames (dry-run by gopls, no conflict), forwards and cuts of steps 4 to 9; which of the base's helpers belong there |
| [adr0069-features.md](structure-analysis/adr0069-features.md) | Block 4: the ties of each feature step, the dependency table, the corrected rounds |
| [bugs.md](structure-analysis/bugs.md) | Block 7's bugs and block 2's fixes: the cause of each, the test that fails before the fix |
| [ui-gaps.md](structure-analysis/ui-gaps.md) | Block 2's UI items: the views' imports, what the command and live registries lack, the hints that are wrong today |
| [drag.md](structure-analysis/drag.md) | Bug #12: why no drag inside the window works |

The estimates of the blocks are these analyses' sums, higher than this plan first said: about four to five days of work in all, the paused branches and the owner's ideas included.

## The checks in this plan

The owner agreed on 2026-12-06 to fewer test runs for this work: about 40 merges at 25 minutes of checks each was most of its time.

| When | What runs |
|---|---|
| While a step is worked on | `go build ./...`, then `go vet` and `go test` of `internal/app` and the packages the step makes or changes; not the full suite after every edit |
| At the end of a step, before the merge | `wails3 task fmt`, `wails3 task lint` (always: its depguard rules hold the new borders), `wails3 build`, and the tests the step can affect |
| A step that changes Go only | `go vet ./...` and `go test -short ./...`; the worker's tests (Zig) and the UI's (Vitest) are left out: nothing they test changed |
| A step that moves a Wails service, or touches `frontend/` | the whole `wails3 task test`, and the app run on test folders with the moved screen opened (the UI's import paths change) |
| After the merge into `main` | nothing, when the merge commit's files are the step's checked files (`git rev-parse HEAD^{tree}` equals the branch tip's); `go test -short ./...` when `main` had moved and the merge brought other work |
| At the end of each block | the whole `wails3 task test` once on `main` |

The flaky counts test (block 2) is fixed before step 6: with fewer runs, a failure that comes and goes costs more.

## The day's order

| Block | What | Runs | About |
|---|---|---|---|
| 0 | Start: `main` green, leftover worktree folders gone | first | 15 min |
| 0b | The three branches paused on 12-04 finished and merged | in order, two at a time where they allow, before step 4 | 7 to 9 h |
| 1 | ADR 0069 steps 3½ to 6: `conv` additions, `job`, `apptest`, `scans` and `counts` | one after another | 6 to 8 h |
| 2 | Small fixes beside block 1, outside `internal/app` | in parallel with 1 | 2 to 3 h |
| 3 | ADR 0069 steps 7 to 9: `base` | one after another, after 1 | 8 to 10 h |
| 4 | ADR 0069 steps 10 to 25: the features | three at a time, after 3 | 2 to 3 days (about 50 h of work) |
| 5 | `internal/models` divided | after 4 | half a day |
| 6 | The owner's checks and answers | any time | 30 min of the owner's |
| 7 | The owner's ideas of 2026-12-06: bugs and boards | beside the blocks above | 1 to 1.5 days of work, in parallel |

Blocks 0, 0b and 1 fit one day; block 2 runs beside them where it touches nothing they do. Blocks 3 to 5 take about one more, with the checks cut as above; every step leaves `main` working, so the work can stop after any of them.

## 0. Start

- `wails3 task test` on `main`; the last run (`13bbea92`) passed, 2,536 UI tests.
- Remove the empty folders left by finished worktrees (`.claude/worktrees/store-parts` and any other not in `git worktree list`); Windows held them while a shell sat in them.

## 0b. The paused branches, before step 4

The owner paused three branches on 2026-12-04 ("we will finish later"). Each is about 157 commits behind `main` and edits files that steps 4 to 25 move; finished after the moves, each would need its work redone by hand. So they are finished and merged first, and step 4 starts only when all three are in `main`. These are feature work: the checks of `AGENTS.md` in full, and the app looked at, not the cut checks of this plan.

| Branch (worktree) | State | To do | Conflicts with `main` |
|---|---|---|---|
| `feat/file-facts` (`file-facts`) | Done: one model of a file's facts (review C19), the metadata files following their picture (C22), the XMP sidecar merged in; 5 commits | Its ADR is numbered 0065, which the faces now hold: renumber to 0066 (free) and fix its links; merge `main`; checks; merge; publish boards 132 and 133 on the canvas | 4 files: `canvas.json`, `docs/adr/README.md`, `internal/app/assistantfile.go`, `libtest/changes.go` |
| `feat/sequences-round2` (`seq-round2`) | 2 commits and 11 files never committed: the agent stopped in its last checks | Commit the 11 files as they are first; review the diff; merge `main`; the menus and toasts it adds go through the command registry and `noticetext.ts`; checks; merge; boards 126 to 128 | 14 files, most in what rounds 5 and 6 rewrote: `Notice.tsx`, `ContextMenu.tsx`, `Toolbar.tsx`, `folderCommands.ts`, `GridTile` and the design system's bundle, `sequences.ts`, `internal/app/sequences.go` |
| `feat/small-open` (`small-open`) | No commits; 70 files changed and never committed (13 in `internal/app`): pictures dragged in from a browser, the Queue's filter, scaling by the screen's DPI | Commit them as they are first; review; merge `main`; checks; merge; boards 136 and 137 | Not known until committed |

- Nothing in these worktrees is thrown away: the uncommitted files are committed on their own branch before `main` is merged in (`git add -A`: `small-open` has 10 untracked files).
- Order: `feat/file-facts` (1 to 1.5 h), then `feat/sequences-round2` (3 to 4 h, it adapts to file-facts), then `feat/small-open` (3 to 4 h).
- `feat/sequences-round2`'s migration `20261230000010_sequence_maybe` has the ID of `main`'s `20261230000010_tag_faces`: Bun refuses the database. It becomes `20261231000010`.
- Both `feat/file-facts` and `feat/sequences-round2` add a file's sequence to `rl info` and MCP `get_file`. The owner chose file-facts' shape on 2026-12-06: confirmed sequences only, from the facts model; sequences-round2's suggested ones are left out there.
- `feat/small-open` does not compile on `main` as it is: its Windows file goes to `internal/platform/windows`, its drag types to `contracts`, and it uses `main`'s sent list and run.
- The UI ports were worked out by reading only; the type check decides. `feat/sequences-round2` edited the design system's files by hand instead of through `gen2.py`; redo them through it, or the next run wipes them.
- The canvas: no board numbers collide (the branches' boards 126 to 128, 132, 133, 136, 137 are the gaps on `main`); `canvas.json` is merged board by board with the script in the analysis.
- What only the owner's machine can check: a picture dragged in from a real browser, two monitors (`feat/small-open`).
- The three can be worked on at the same time and are merged one after another; the second and third merge `main` again first.
- Block 2's UI fixes wait until `feat/sequences-round2` is in, since both edit the same views. Its Go fixes (the flaky test, the worker's output) do not wait.

## 1. ADR 0069 steps 4 to 6

**Step 3½, before step 4** (about 30 min): `page.go` and `keyed` move into `internal/conv` (`pageOf` is the existing `conv.Window`), because `job` and `counts`, which sit below `base`, need them.

**Step 4, `job`** (the 12 files of the ADR's §3, without `worklog.go`). Its cuts: `holds` becomes a func of the kind plus the governor; `backlogIdle`, `backlogRetry` and `pausableKinds` move into `job`; `JobBoard.Running` moves from `updatesinstall.go` into `jobboard.go`. About 23 member renames, listed and dry-run in the analysis (several this plan named are not needed: `group.enter`/`init`, `jobLoop.start`/`life`, `oneRun.begin`/`in`). `ownerRuns` needs a constructor; `lineSettle` an exported knob for the app's `TestMain`.

**Step 4b, `WorkLog`** (about 1.5 h): `worklog.go` with the seven methods in `worklogread.go` and 11 more exported names; `WorkService` stays, so no binding changes. Only needed before step 24.
- A first commit renames, with a current gopls (v0.24.0; the one on `PATH` is v0.8.0 and cannot read this code), the unexported names a moved type is reached by: `group` (`enter`, `init`), `jobLoop` (`await`, `wait`, `kicked`, `start`, fields `wake`, `life`), `periodic`, `oneRun` (`begin`, `in`, `end`, `running`, `stop`), `runState.start`. `hooks_test.go` reads `h.wake` of jobs.
- `turn` in `background.go` uses `backlogIdle`; `heavyHeld` imports only `api` and `contracts` and goes with `job`.
- `job` gets its own depguard rule (`app-job`) beside `app-leaves`.

**Step 5, `apptest`**: `tctx`, `must`, `eventually`, `events`, `reason`, and also `aRun` (45 files), `code`, `free`, `exists`. Six tests read `events.got`/`events.mu` directly and get a method first. `newCore` cannot go there (it builds a `Core`). A test inside a leaf, `job`, `scans` or `counts` cannot import `apptest` (it imports them) and keeps small local helpers, so `idEvents` stays in both places.

**Step 6, `scans`, then `counts`**: `scans` has no production cut, but its tests all build a `Core` and stay in `internal/app`. `counts` has the two cuts (`waitingNames` in `census.go`, `siteCounts` in `sourceapi.go`) and the fields `emit` and `hidden` that `core.go` sets; `counts_test.go` moves, and its helper `reviewNow` needs an exported way in for two tests that stay. Fix the flaky counts test (block 2) before this step, so a failure here means the move.

What steps 1 to 3 taught:
- Functions forward as `var`, types as aliases (generic aliases work), generic functions only as wrapper functions (`forwards.go`); lint's `unused` names a forward nobody calls any more, which is how they are retired.
- Before moving a type, grep for its composite literals and field reads from outside: they decide what must be exported.
- A test that parses the package reads through `ownSources`; the refusal scan knows `fail`, `err*`, `apierr.*` and a bare `New`.
- New text in `AGENTS.md` goes in new rows: the long `internal/app` row conflicts with every feature branch.
- `errors.go` and `hooks.go` are not followed as renames; a branch that edits them meets a conflict.
- One full pass of the four checks takes 10 to 15 minutes, lint about 5 of it; golangci-lint has one lock for every session.

## 2. Small fixes, beside block 1

Each its own branch; none touches the files steps 4 to 6 move.

| Fix | Where | Why |
|---|---|---|
| The flaky counts test `TestTagsInViewAreHeldForTheViewsReadLast` (10 failures in 3,000 runs) | `internal/app/counts_test.go` | The test's first read starts the real loop, which races the test's own tick. Fix in the test only: stop the loop after the first reads (passed 5,000 of 5,000) |
| "failed command: … test.exe" in the worker's test output while the task exits 0 | the worker's tests' logging (`worker/src/protocol.zig`) | No test fails: Zig 0.17.1 prints a test's stderr even when it passes, about 1,140 libvips warnings from the broken test images. Tests log errors only, so a passing run prints nothing |
| About 25 views import `../api` as values | `frontend/src/views/` | None calls Go: 20 take constants, 2 pure helpers, 6 only types. The 6 become `import type`; a guard test keeps views from calling Go |
| What the command registry does not hold yet | `frontend/src/` | The viewer's button titles with a key in the sentence, the toolbar's Import, pin, view, sort and size, Duplicates' moves, Batches' Ctrl+Enter, the Queue's F6 |
| What the live registry does not hold yet | `frontend/src/app.tsx` | The early starts and the fan-out of tags, counts and sources changing still name their modules |
| The order trap left in the jobs | `internal/app` setters | Seven setters copy `k.emit` when a job is wired (`UseBacklog`, `UseCleanup`, `UseCopies`, `UseLookalikes`, `wireDescribe`, `UseSearchIndex`, `UseComparison`); one method that reads it at call time (after step 4) |
| The race detector over the job runner | `go test -race ./internal/app/...` | Cannot run here: no gcc or clang, and `zig cc` does not link the race runtime. Left until a C compiler is installed |
| Key hints that are wrong today | `frontend/src/views/` | The toolbar's pin (Ctrl+D pins the selection when there is one) and Import… (Ctrl+I imports into the selected library folder); TagField's "T" in 9 places where T does not reach it; the tile's heart "(S)" and Find similar "(Shift S)", which act on the selection; image search's "(Ctrl+V)", which pastes files after a cut or copy. Keep the binding, fix or drop the hint, as the command registry did. Check whether the face naming field takes T from the viewer's tag field |

## 3. ADR 0069 steps 7 to 9: `base`

The turn of the move: after these a feature is written without `Core`. One after another, each its own merge.
- **7**, the fields: `Core` embeds `*base.Base`; the 10 `&Core{…}` literals of four test files.
- **8**, the steps and the actors: `steps.go`, `actors.go`, `convert.go`, `page.go`, `scratch.go`, `sentlist.go`, `filedialog.go`.
- **9**, the reads: the rest of `core.go`, `rows`, `put`, `embedder`, `delete.go`; `mergeDue` and `vocabularyChanged` become hooks.

The base's list, checked one by one in the analysis: about 24 of the 40 belong there.
- `Base`'s fields also need `Run`, `undo`, `views`, `colls`, `life`, `Vectors` (and perhaps `Transfers`); `Sent`, `Work`, `Described`, `textsRead`, `facesRead`, `ThumbsReady`, `Clip` do not belong.
- The field `PickFile` and the method `pickFile` clash once promoted: the method becomes `ChooseFile`.
- Of the `&Core{…}` literals, 9 are in tests, and 6 set no base field: with a nil `Base` a read of `k.Lib` panics; check each.
- `tagStep`/`tagArg` stay in the centre (tags and review only). `sentlist.go` goes to `updates`; 11 methods of `core.go` to `browse`; `folder`/`changeFolder` to `datafolder`; `notUndoable` to `origins`. `deleteAllowed` and `keyAllowDelete` join `delete.go`; `LibraryService.Delete` stays with browse.
- `withFailures`, `withTags`, `withSequences` need only `Lib` and go with `rows`; only `Thumbs.Version` and `exportFolder` are handed over as funcs. `vocabularyChanged` is a func handed to `undo`; `mergeDue` stays a hook.

## 4. ADR 0069 steps 10 to 25: the features

Each feature is two merges: loosen (still `package app`), then move (`git mv`, the package clause, its callers, the UI's import lines in `frontend/src/api/`). The small ones (10 `updates`, 11 `governor`, 12 `window`, 13 `lookalikes`, 14 `palettes`) loosen and move in one merge, as two commits on one branch; the `git mv` stays a commit of its own so merges still follow the renames. The app is run with the moved screen opened. Two or three at a time, never two that hand each other something in the same round.

| Round | Steps |
|---|---|
| a | 10 `updates`, 11 `governor`, 12 `window` |
| b | 13 `lookalikes`, 15 `origins`, 17 `startup` and `datafolder` |
| c | 16 `sequencing`, 18 `undo` with the file log, 24 `thumbwork` |
| d | 14 `palettes`, 19 `duplicates`, 21 `exchanges` |
| e | 20 `outside`, 22 `metafiles`, 23 `folderimport` |
| f | 25 `browse` |

These are the analysis' rounds: the plan's first ones had ties inside four of them (14 uses 13; 18 and 19 use each other; 22 uses 21's run; 23 uses 24's `hashFile`). None of these has a tie or adjacent `shell.go` lines inside it. Before round a: line 299 of `.golangci.yml` ignores the folder, and `writeReplace` goes into the base in step 8 or 9.

What the analysis changes in ADR 0069 (edited in the first step it touches):
- Some services span features, and Go methods cannot leave their type's package: `SettingsService` (18 methods in 6 feature files), `AppService` and `LibraryService` keep those methods in `internal/app` as thin wrappers. `LibraryService` stays a surface for good. `LookalikeService.FindSimilarFace` (in `facesapi.go`) comes into step 13; `copyup.go` holds 3 `FileOpsService` methods.
- `metadata.go` is the viewer's panel and the photo's location (ADR 0067), not step 22's: it stays with `LibraryService`.
- `startup` and `datafolder` use 33 of each other's names: one package at step 17.
- The new files: `animsweep.go` and `ownerpause.go` go to step 24, `identity.go` to 15, `media.go` to 25; the faces files (`facematch`, `faceretire`, `facesapi`, `facescoring`, `facetaken`, `describefaces.go`, `tagfaces.go`) are the centre's.
- Step 13 is too big for one merge (about 10 names go to the base or `apierr` first); 10, 11, 12 and 14 are one merge each.
- Tests are the hidden cost: 14 of 71 feature test files move cleanly, 57 reach across; `apptest` needs about 10 helpers beyond the ADR's five.
- After step 25, about 21,300 lines in about 92 files stay; the centre's six parts use 153 of each other's names, 12 of their 15 pairs both ways. The first read is that the centre stays one package.

After step 25: count the centre's ties again (tags, review and merge, the classifier, the match by face, the roles, describe) and edit ADR 0069 §7 with its packages, or with the plain statement that it stays one.

## 5. `internal/models` divided

After block 4, so the services' new home is settled.
- The Wails service, the screen and the status' DTOs (`service.go`, `screen.go`, `status.go`, `details.go`, `errors.go`) move to the app's side, so `models` no longer imports `internal/api`.
- The server's process and its HTTP calls (`servers.go`, `server_*.go`, `openai.go`, `hold.go`) become `internal/models/serve`; download and install (`download.go`, `install.go`, `queue.go`, `pack.go`, `remote.go`, `updates.go`) `internal/models/fetch`.
- A short ADR first, in the form of 0069, for the owner to agree.

## 6. The owner's checks and answers

- **Right-click menus and keys by hand**, in the built app: the context menus' key hints and a few shortcuts in the browser and the viewer. The command registry's live check could not right-click or press keys.
- **A file dropped from Explorer, and a system dialog over the window**: not exercised live since the Windows code moved.
- **Board 90** (Library and sources): answered: the folder menu drawn for "Characters" is a tile's, so it keeps Ctrl I. Nothing to change.
- **Board 107** (Duplicates and look-alikes): answered: drop Ctrl Shift C beside "Copy paths" from the board, as built. The design agent of block 7 does it.
- **`npm install`** refused here (403 on `typescript-7.0.2`): already under [Waiting on the owner](plan.md#waiting-on-the-owner).

## 7. The owner's ideas of 2026-12-06

The owner's list (`ideas.md`, not in git), answered on 2026-12-06. Bugs need no board; the rest is drawn on the canvas first and agreed before any code.

**Bugs**, each its own branch:

| # | Bug | Where | When |
|---|---|---|---|
| 2 | Escape from a picture opened in Find images for a tag goes to the main page, not back to that tab. The owner's path, confirmed: in the viewer, Find images from a tag's menu, then Escape. `tabs.ts` `activate()` closes the viewer before switching and the folder tab keeps nothing of it. Fix: the folder tab remembers the viewer's picture and reopens it (2 to 3 h) | UI: tabs and viewer | after `feat/sequences-round2` merges (block 0b), with block 2's UI fixes, one agent |
| 6 | After resolving conflicts the page is empty instead of going back. After an answer Review reloads the kind on screen; `kindToOpen()` runs only when the tab opens. Fix: go to the next kind with items, or leave the tab when it was opened on one group (1 to 2 h) | UI: Review | same agent |
| 11 | Tools and the progress are not level in the top bar: 8893e856 lifted Tools onto the window buttons' line (middle at 18 px), the pills stay at 25 px; board 130 draws them level. One shared rule in `style.css` (30 min) | UI styles, held to the board | same agent |
| 12 | No drag inside the window works, not only Settings' order: reordering, files onto folders, tabs, pins, collections, tags, media. The web view is hosted by composition (ADR 0022); in that mode Chromium hands a drag to Windows (OLE) and nothing passes it back, so the page sees the start and the end and nothing between ([drag.md](structure-analysis/drag.md)). The owner chose on 2026-12-06 a fix in the UI alone: the page drags with pointer events and never starts a native drag. A new module stops the native drag, starts its own after a few pixels, asks the source what it carries by a synthetic `dragstart`, and fires `dragenter`, `dragover`, `dragleave` and `drop` on the element under the pointer, as `filedrag.ts` does for Explorer's drags. No drop target changes; no Go; no Wails patch. Written by hand: the label by the pointer (the existing drag hint), Escape to cancel, scrolling near a list's edge, the cursor. Files dragged in from Explorer keep their relay through Go; dragging out of the app stays impossible. About 200 to 300 lines and 150 of tests; half a day to a day. Not yet seen live: the owner's 30-second check confirms the cause before the fix (a tile dragged onto a tree folder shows "no drop" the whole way; Ctrl+Shift+Down on a Settings row still moves it) | UI: a new drag module beside `dragging.ts` and `filedrag.ts` | same agent, first of its list |
| 7 | Importing a folder with a chosen tag does not add the tag. Two causes: a tag typed but not confirmed with Enter is dropped (`TagsForAll` keeps it in local state, `look()` sends `tags: []`); and when every file is already in the library folder, `Start` (`folderimportrun.go:57-63`) returns before setting `x.run`, so "Add the tags to these too" fails with "The plan is no longer there" (1 to 2 h) | UI and Go: `folderimport*` | from the start |

**Boards**, one design agent, from the start (no code, nothing it touches moves):

| # | Board | The owner's answer |
|---|---|---|
| 3 | Conflicts answered per picture | With pictures picked, the answer applies to those only and the rest stay open; with none picked, to the whole group, as today. Built with #6's fix once agreed |
| 8, 13 | Descriptions | Out of Library folders, into the tools beside Review: the Tools menu, the sidebar's tools, a tab |
| 1 | The grid's gap | Two spacings, one setting for every grid: Comfortable (today's) and Compact (the rows closer, as on the other screens; today the gap under the names is about as tall as a row's label again) |
| 10 | Changes made outside the app | In the file log, as a kind of their own with a filter, not a screen of their own; built after step 6 (the scans move) |
| 9 | A found face declined as not a face; a missed face drawn | Drawn now; built after the faces view's branch (`feat/faces-view`) is merged |

**Decided, nothing to build:** the Faces view's cold start keeps the rule. No face is looked for until a person tag has "Recognise by face" on; the empty tab says how to start; then every photo is scanned.

**To talk about first, not in this plan:** #4, a search that matches faces only (finding pictures by a face exists; a search mode for it does not), and #5, NSFW pictures found and hidden on request (a new model, its licence, a setting, an ADR).

## Not in this plan

- The centre's division: decided after step 25 (block 4).
- The Linux estimate on `docs/linux-port-plan`, not brought in step with the new platform layout; deferred with the port.
- Tests that spell Windows' program names (`rlworker.exe`); they matter only with a second system.
- Narrower stores for the services: ADR 0069 gives them one `base.Base`; a separate decision.
