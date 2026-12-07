# The structure work: what is left

What the structure review of 2026-12-05 left open, in the order to do it. Done so far, each its own merge and green on `main`: the fakes out of the app, the worker protocol checked on both sides, one `Job` and `JobRunner`, Windows under `internal/platform/windows`, one command registry, smaller UI states, the jobs on the store parts they read, `contracts.Run`, and [ADR 0069](adr/0069-internal-app-divided-by-feature.md) steps 1 to 3 (`apierr`, `event`, `setting`).

Every block follows `AGENTS.md`: a worktree and branch each, `main` merged in just before the merge, conflicts resolved in the worktree. Only the ADR 0069 steps (blocks 1, 3, 4 and 5) change nothing a user can see and use the cut checks of the next section. Blocks 0b, 2 and 7 are feature and bug work: the checks of `AGENTS.md` in full, the app looked at, and the design first. `AGENTS.md` is unchanged; ADR 0069 §6 is edited in step 3½ to name the cut checks.

Merges land as they are ready, as today (the owner, 2026-12-06).

## The analyses behind this plan

On the evening of 2026-12-06 six read-only analyses mapped this work on `main` as it then was (`029c41ca`); their full results are in [structure-analysis/](structure-analysis/), and each block below names the one it follows. The programs, scripts, inputs and trial resolutions they used are in [structure-analysis/_tools/](structure-analysis/_tools/README.md), with how to build and rerun them; the outputs and binaries were not kept.

| Analysis | What it settles |
|---|---|
| [paused-branches.md](structure-analysis/paused-branches.md) | Block 0b: every conflict of the three paused branches with its resolution, tried by trial merge |
| [adr0069-steps-4-9.md](structure-analysis/adr0069-steps-4-9.md) | Blocks 1 and 3: the exact files, renames (dry-run by gopls, no conflict), forwards, cuts and test reach-ins of steps 4 to 9; which of the base's helpers belong there |
| [adr0069-features.md](structure-analysis/adr0069-features.md) | Block 4: the ties of each feature step, the dependency table, the corrected rounds; what the base and `job` must take for the features |
| [bugs.md](structure-analysis/bugs.md) | Block 7's bugs and block 2's fixes: the cause of each, the test that fails before the fix |
| [ui-gaps.md](structure-analysis/ui-gaps.md) | Block 2's UI items: the views' imports, what the command and live registries lack, the hints that are wrong today, which items wait for `feat/sequences-round2` |
| [drag.md](structure-analysis/drag.md) | Bug #12: why no drag inside the window works |

## How long it takes

The analyses' own hours (block 4 alone "about 50 h of work") are human-scale guesses. The figures here follow the pace measured on 2026-12-05 and 12-06, each agent round from start to report with its four checks included: the fakes out of production 51 min, the protocol contract 54, the job runner 76, the OS layer 77, the command registry 150, the smaller UI states 113, the narrow stores 57, the store parts 41, ADR 0069 steps 1 to 3 together 142 (about 47 a step). So a structure step is about 45 to 75 minutes, and a large UI round 2 to 2.5 hours. Every figure below includes the checks.

| Block | What | Runs | About (wall time) |
|---|---|---|---|
| 0 | Start: `main` green, empty leftover folders gone | first | 15 min |
| 0b | The four branches finished and merged: the first half of `feat/faces-view`, then the three paused on 12-04 | partly in parallel, merged one after another, before step 4 | 3 to 4 h (1 to 1.5 h a branch) |
| 1 | ADR 0069 steps 3½ to 6: `conv` additions, `job`, `WorkLog`, `apptest`, `scans` and `counts` | one after another, after 0b | 3.5 to 4.5 h (five steps; 3½ is a short one) |
| 2 | Small fixes: two Go fixes, the UI's hints and registries | beside blocks 0b and 1 | Go 1 to 1.5 h; UI two large rounds, 4 to 5 h |
| 3 | ADR 0069 steps 7 to 9: `base` | one after another, after 1 | about 2.5 h (three steps) |
| 4 | ADR 0069 steps 10 to 25: the features | six rounds of up to three at once, after 3 | 6 to 9 h (1 to 1.5 h a round) |
| 5 | `internal/models` divided | after 4, after its inventory and ADR | about 1.5 h, plus the inventory |
| 6 | The owner's checks, answers and open decisions | any time; each decision before the block it blocks | the owner's time |
| 7 | The owner's ideas of 2026-12-06: bugs and boards | beside the blocks above, on two UI agents and a design agent | about one long day for each UI agent (agent 1: 5.5 to 8.5 h; agent 2: 8 to 10 h with block 2's UI), not on the critical path |

Blocks 1 and 3 together are the steps 3½, 4, 4b, 5, 6, 7, 8 and 9 one after another, 3½ a short one: about 6 to 7 h. On the critical path, 0 + 0b + steps 3½ to 9 + block 4 + block 5 is about 15 min + 3 to 4 h + 6 to 7 h + 6 to 9 h + 1.5 h, with block 5's inventory: **about 18 to 22 h of wall time, two to three long working days.** Blocks 2 and 7 run beside it.

The target, as the owner scoped it: **day one**, block 0 and 0b, with blocks 2 and 7 alongside; **day two**, steps 3½ to 9 (blocks 1 and 3); then the feature rounds and block 5, as background work if they do not fit. Round a's measured time is the check on block 4: if it runs over 2 h, block 4 is estimated again before round b.

Every step leaves `main` working, so the work can stop after any of them.

## The checks in this plan

The owner agreed on 2026-12-06 to fewer test runs for the ADR 0069 steps: about 40 merges at 25 minutes of checks each was most of their time. These cut checks hold for blocks 1, 3, 4 and 5 only.

| When | What runs |
|---|---|
| Once in a new worktree | `wails3 task worker`, since the Go tests drive the real worker (`Taskfile.yml`'s `test` builds it first); copy `frontend/node_modules`, since `npm install` is refused here |
| While a step is worked on | `go build ./...`, then `go vet` and `go test` of `internal/app` and the packages the step makes or changes; not the full suite after every edit |
| At the end of a step, before the merge | `wails3 task fmt`, `wails3 task lint` (always: its depguard rules hold the new borders), `wails3 build`, and the tests the step can affect |
| A step that changes Go only | `go vet ./...`, `go test -short ./...` and `go test -run TestALargeFolder ./internal/library/sqlitelib`, as `wails3 task test` runs them; the worker's tests (Zig) and the UI's (Vitest) are left out: nothing they test changed |
| A step that moves a Wails service, or touches `frontend/` | the whole `wails3 task test`, and the app run on test folders with the moved screen opened (the UI's import paths change) |
| After the merge into `main` | nothing, when the merge commit's files are the step's checked files (`git rev-parse HEAD^{tree}` equals the branch tip's); `go test -short ./...` when `main` had moved and the merge brought other work |
| At the end of each block | the whole `wails3 task test` once on `main` |

The flaky counts test (block 2) is fixed before step 6: with fewer runs, a failure that comes and goes costs more.

At most three code agents run at once: golangci-lint has one lock for every session, and its run takes about 5 minutes, so more agents only queue behind it. The design agent does not count.

## 0. Start

- The plan and the analyses are on `main` (`271baff4`).
- `wails3 task test` on `main`; the last full run before the analyses was on `13bbea92`, ten commits before `029c41ca`.
- Remove only the empty folders under `.claude/worktrees/` that are not in `git worktree list` (about 30: `agent-*`, `count-strings`, `ds-*`, `review-*`, `p5-*`, ...; Windows held them while a shell sat in them). Leave the `*.log` files. Three are not empty and are not worktrees: `faces-design` (a whole source tree, no `.git`), `fix-settings-width` (`frontend/` and `gateway.go`) and `node_modules-partial-multiselect`. Compare the first two with `feat/faces-view` and `main` and ask the owner before removing any of them.

## 0b. The branches finished before step 4

Each paused branch is 163 to 177 commits behind `main` and edits files that steps 4 to 25 move; finished after the moves, each would need its work redone by hand. So they are finished and merged first, and step 4 starts only when all four are in `main`. These are feature work: the checks of `AGENTS.md` in full, and the app looked at, not the cut checks of this plan.

| Branch (worktree) | State | To do | Conflicts with `main` |
|---|---|---|---|
| `feat/faces-view` (`faces-view`), first | The first half of the Faces view: `internal/facegroups`, ADR 0070, board 151, FaceCutout selectable in the design system (through `gen2.py`), the faces' groups in `internal/models`; 6 commits, 23 behind | Merge `main`; checks; merge; publish board 151 and the design system, then set `canvas.json`'s `designSystems` version. The second half resumes only after step 9 is merged (the owner, 2026-12-06): it adds to `core.go` and `shell.go`, which steps 7 to 9 rewrite | None: `git merge-tree` with `main` is clean |
| `feat/file-facts` (`file-facts`) | Done: one model of a file's facts (review C19), the metadata files following their picture (C22), the XMP sidecar merged in; 5 commits | Its ADR is numbered 0065, which the faces now hold: renumber to 0066 (free), only in the lines the analysis lists; merge `main`; checks; merge; publish boards 132 and 133 on the canvas | 4 files: `canvas.json`, `docs/adr/README.md` (also the 0070 row once faces-view is in), `internal/app/assistantfile.go`, `libtest/changes.go` |
| `feat/sequences-round2` (`seq-round2`) | 2 commits and 11 files never committed: the agent stopped in its last checks | Commit the 11 files as they are first; review the diff; merge `main`; the menus and toasts it adds go through the command registry and `noticetext.ts`; port `stack` into `gen2.py` on top of faces-view's change and regenerate; copy `bundle.js` and `bundle.css` to the canvas's copy and `components.css`; publish the design system and bump `canvas.json`'s `designSystems` version; add the renamed migration to the comment of `sqlitelib/undotables.go`; checks; merge; publish boards 126 to 128 | 14 files, most in what rounds 5 and 6 rewrote: `Notice.tsx`, `ContextMenu.tsx`, `Toolbar.tsx`, `folderCommands.ts`, `GridTile` and the design system's bundle, `sequences.ts`, `internal/app/sequences.go` |
| `feat/small-open` (`small-open`) | No commits; 70 files changed and never committed (13 in `internal/app`): pictures dragged in from a browser, the Queue's filter, scaling by the screen's DPI | Commit them as they are first; review; merge `main`; port the Go side; first redraw board 136's Privacy part as board 131's one table, then port Privacy to it; place `UiWebDrop` in File operations and `UiQueueNeeds` in The Queue (`UiWebDrop` overlaps board 113 today) and fix Start here's counts (Browse 27, Queue and work 9); the paths on board 136 and in `failure-paths.md` as on `main`; a fetch's redirect host recorded in the sent list; checks; merge; publish boards 136 and 137 | 17 files by trial merge: `UiStartHere`, `canvas.json`, `failure-paths.md`, `phases.md`, `api/jobs.ts`, `app.tsx`, `en.ts`, `cs.ts`, `fakeApi.ts`, `tilesize.ts`, `ListView.tsx`, `Notice.tsx`, `QueueSections.tsx`, `privacy.go`, `updatesettings.go`, `platform/platform.go`, `shell.go` |

- Nothing in these worktrees is thrown away: the uncommitted files are committed on their own branch before `main` is merged in (`git add -A`: `small-open` has 10 untracked files). No stash, checkout or reset there.
- Order: `feat/faces-view`, `feat/file-facts`, `feat/sequences-round2` (it adapts to file-facts), `feat/small-open`. All can be worked on at the same time up to their first merge of `main`; they are merged one after another, each merging `main` again first.
- `feat/sequences-round2`'s migration `20261230000010_sequence_maybe` has the ID of `main`'s `20261230000010_tag_faces`: Bun refuses the database. It becomes `20261231000010`.
- Both `feat/file-facts` and `feat/sequences-round2` add a file's sequence to `rl info` and MCP `get_file`. The owner chose file-facts' shape on 2026-12-06: confirmed sequences only, from the facts model; sequences-round2's suggested ones are left out there.
- `feat/small-open` does not compile on `main` as it is: its Windows file goes to `internal/platform/windows`, its drag types to `contracts`, and it uses `main`'s sent list and run. `_tools/trial-small-open-go-on-main.patch` has the Go port for reference.
- The UI ports were worked out by reading only; the type check decides. `feat/sequences-round2` edited the design system's files by hand instead of through `gen2.py`; redo them through it, or the next run wipes them.
- The canvas: no board numbers collide (the branches' boards 126 to 128, 132, 133, 136, 137 are the gaps on `main`, and 151 is faces-view's); `canvas.json` is merged board by board with `_tools/canvasmerge.py`, and Start here checked with `_tools/starthere.py`.
- What only the owner's machine can check: a picture dragged in from a real browser, two monitors (`feat/small-open`). The branch merges without them, reported as not checked; they are in block 6.
- Block 2's UI items that touch the same files as `feat/sequences-round2` wait for it (see block 2); the rest do not.

## 1. ADR 0069 steps 3½ to 6

**Step 3½, before step 4** (one short step): `page.go` and `keyed` move into `internal/conv` (`pageOf` is the existing `conv.Window`, `pageLimit` becomes `conv.Limit`), because `job` and `counts`, which sit below `base`, need them; AGENTS.md's `internal/conv` row names them. The same step edits ADR 0069 in place with what the analyses changed of it:
- §2: the Base fields and helpers as in block 3 below; `tagStep` stays in the centre; `vocabularyChanged` is a func handed to undo, `mergeDue` a hook.
- §3: this pre-step; `worklog.go` moved as step 4b; `apptest`'s helpers as step 5 lists them.
- §6: a step of blocks 1, 3, 4 and 5 is done with the checks of this plan, not the full set and the app run for a step that changes Go only.

**Step 4, `job`** (the 12 files of the ADR's §3, without `worklog.go`). Its cuts: `holds` becomes a func of the kind plus the governor (`jobrunner_test`'s five uses of the old signature change with it); `backlogIdle`, `backlogRetry`, `pausableKinds`, and also `retryReason` and `progressEvery`, move into `job`; `JobBoard.Running` moves from `updatesinstall.go` into `jobboard.go`.
- A first commit, merged at once, renames with a current gopls (v0.24.0; the one on `PATH` is v0.8.0 and cannot read this code) only the unexported names the staying side reaches through a moved type, as the analysis' table §4.2 lists them: `jobLoop.wake`, `await`, `wait`, `kicked`, `passes`, `polls`; `woke`, `wokeStop`, `wokeTime`, `wokeKick`; `periodic.first`, `every`; `oneRun.end`, `running`, `stop`; `runState.start`, `run`; `runStart.reset`, `begun`, `work`, `ended`; `JobBoard.ofKind`; `JobLine.snapshot`; `settleTimes`. Not needed: `group.enter`/`init`, `jobLoop.start`/`life`, `oneRun.begin`/`in`.
- `ownerRuns` needs a constructor (its field `kind` clashes with the method `Kind()`); `lineSettle` an exported knob for the app's `TestMain`.
- The tests that reach into job without a rename (§4.2 and §4.5): `group.wg` (read `Wait()`), `JobLine.st` (read `Snapshot()`), `JobBoard.join`, `send` and `linesOf` (a knob or a rewrite), `planOf`/`jobStarts`/`halter` (`jobsuite_test` stays and needs an exported list), `problemsKept` (its test moves to job), `lineIn` (copied for three staying tests), and `TestTheRunnerGivesTheHoldAndTheLine`, which stays in app.
- `turn` in `background.go` uses `backlogIdle`; `heavyHeld` imports only `api` and `contracts` and goes with `job`.
- `job` gets its own depguard rule (`app-job`) beside `app-leaves`, with only the job folder in its files for now.

**Step 4b, `WorkLog`**: `worklog.go` with the seven methods in `worklogread.go` and 11 more exported names; `WorkService` stays, so no binding changes. Only needed before step 24.

**Step 5, `apptest`**: `tctx`, `must`, `eventually`, `events`, `reason`, and also `aRun` (45 files), `code`, `free`, `exists`. Six tests read `events.got`/`events.mu` directly and get a method first. `newCore` cannot go there (it builds a `Core`). A test inside a leaf, `job`, `scans` or `counts` cannot import `apptest` (it imports them) and keeps small local helpers, so `idEvents` stays in both places. `.golangci.yml`'s `test-support` rule takes `apptest` (`!**/internal/app/apptest/**` in its files, a deny line for it), and apptest joins the `funlen`, `goconst` and `forbidigo` exclusions of shared test code if its helpers need them.

**Step 6, `scans`, then `counts`**: `scans` has no production cut, but its tests all build a `Core` and stay in `internal/app`. `counts` has the two cuts (`waitingNames` in `census.go`, `siteCounts` in `sourceapi.go`) and the fields `emit` and `hidden` that `core.go` sets; `counts_test.go` moves, and its helper `reviewNow` needs an exported way in for two tests that stay. `app-job`'s files gain the scans and counts folders. Fix the flaky counts test (block 2) before this step, so a failure here means the move.

What steps 1 to 3 taught:
- Functions forward as `var`, types as aliases (generic aliases work), generic functions only as wrapper functions (`forwards.go`); lint's `unused` names a forward nobody calls any more, which is how they are retired.
- Before moving a type, grep for its composite literals and field reads from outside: they decide what must be exported.
- A test that parses the package reads through `ownSources`; the refusal scan knows `fail`, `err*`, `apierr.*` and a bare `New`. Extending it to an exported `Err` prefix is cheap insurance once the base exports `ErrDeleteOff`.
- New text in `AGENTS.md` goes in new rows: the long `internal/app` row conflicts with every feature branch.
- Each step moves the paths in `docs/` that name its files, as ADR 0069 §6 says: the analysis' §4.7 and the step 8 and 9 notes list them (`docs/wails.md`, `failure-paths.md`, `build.md`, ADR 0033, 0050, 0051, `UiSentRequests.dc.html`, `AGENTS.md`'s rows and its "be generic" rule, which names `convert.go`). A dated review is left as written.
- `errors.go` and `hooks.go` are not followed as renames; a branch that edits them meets a conflict.
- One full pass of the four checks takes 10 to 15 minutes, lint about 5 of it.

## 2. Small fixes

Each its own branch, with the checks of `AGENTS.md` in full.

**Go**, beside blocks 0b and 1:

| Fix | Where | Why |
|---|---|---|
| The flaky counts test `TestTagsInViewAreHeldForTheViewsReadLast` (10 failures in 3,000 runs) | `internal/app/counts_test.go`, which step 6 moves: lands before step 6 | The test's first read starts the real loop, which races the test's own tick. Fix in the test only: stop the loop after the first reads (passed 5,000 of 5,000) |
| "failed command: … test.exe" in the worker's test output while the task exits 0 | the worker's tests' logging (`worker/src/protocol.zig`) | No test fails: Zig 0.17.1 prints a test's stderr even when it passes, about 1,140 libvips warnings from the broken test images. Tests log errors only, so a passing run prints nothing |

The order trap in the jobs (seven setters copy `k.emit` when a job is wired: `UseBacklog`, `UseCleanup`, `UseCopies`, `UseLookalikes`, `wireDescribe`, `UseSearchIndex`, `UseComparison`) is done inside step 7, where `emit` becomes the base's: one method that reads it at call time, with bugs.md §8's test. The race detector over the job runner cannot run here (no gcc or clang; `zig cc` does not link the race runtime) and waits for a C compiler.

**UI**, UI agent 2 (block 7). These can start now: the six views to `import type` and a guard test that keeps views from calling Go; the live registry (`app.tsx`: the early starts and the fan-out of tags, counts and sources changing); the viewer's button titles through the registry; Duplicates' moves; Batches' Ctrl+Enter; the Queue's F6 in the key help; Collections' and saved views' keys and the dead `onRowKey`; TagField's "T"; ListFind's own Ctrl+K; the sequence step menu's hand-written keys; the key help's "?". Done on `refactor/ui-small-fixes`: the views' `import type` with `views/noGoCalls.test.ts`; the viewer's tools, Find similar and Like this palette titled from the registry (`titleOf`, `command.title`; the heart keeps its text, which the tile shares); Duplicates' moves; Batches' Ctrl+Enter; Collections' and saved views' keys; ListFind's Ctrl+K as each tab's `find`; the step menu's table `sequenceStep`; the key help's `keysHelp`. The live registry is `refactor/live-topics`. The Queue's F6 in the key help is a new hint (2.12) and waits for the owner's list with the others. These wait for `feat/sequences-round2`, which edits the same files: the toolbar's pin, Import…, view, size, New folder and Settings; the tile's heart and Find similar (`GridView.tsx`); "(Delete)" in `SequencesChosen.tsx`; anything in Settings.

Key hints that are wrong today keep their binding and fix or drop the hint, as the command registry did: the toolbar's pin (Ctrl+D pins the selection when there is one) and Import… (Ctrl+I imports into the selected library folder); TagField's "T" in 8 of its 9 places, where T does not reach it (check whether the face naming field takes T from the viewer's tag field); the tile's heart "(S)" and Find similar "(Shift S)", which act on the selection; image search's "(Ctrl+V)", which pastes files after a cut or copy. These change what the owner sees (ui-gaps 2.3, 2.4, 2.5, 2.15, 2.20), as do the new hints of 2.6 (view), 2.7 (size), 2.8 and 2.12: the owner sees them as one list first (block 6), and 2.6 and 2.7 are drawn on a board first. Every new or changed key has its Czech (`_tools/keys.py`).

The live registry is done on `refactor/live-topics`: `app.tsx` names no feature module; the early starts, Boot's settings and the fan-out of thumbnails, tags, counts and sources are parts of `live.ts`, the events listened to once in `liveevents.ts`.

The hints that waited are done on `feat/key-hints`, as the owner approved them on boards 157 and 158: the toolbar's pin, Import…, New folder, Settings, View and Size; the tile's heart and Find similar without a key; the image search's Ctrl V only while it would search; TagField's T on the viewer's tag field alone (`takesT`); the Queue's F6 in the key help; the step's cross "(Del)" from the registry.

## 3. ADR 0069 steps 7 to 9: `base`

The turn of the move: after these a feature is written without `Core`. One after another, each its own merge.
- **7**, the fields: `Core` embeds `*base.Base`; the 9 `&Core{…}` literals of four test files (`cleanup_test`, `copies_test`, `stops_test`, `vecsweep_test`) and `NewCore`. The order trap of block 2 is fixed here (`Emit` read at call time).
- **8**, the steps and the actors: `steps.go` without `tagArg`, `tagStep` (the centre's) and `notUndoable` (origins'), `actors.go`, `filedialog.go`, `scratch.go`. Not `convert.go` or `page.go` (conv, step 3½), not `sentlist.go` (updates, step 10). `writeReplace` goes into the base here. `.golangci.yml:299`, the `os.Remove` list, is rewritten once to name the files whatever their folder (`^internal/app/(.+/)?(…)\.go$`), so `scratch.go` in the base and the files of steps 10, 12, 17 and 21 keep it without another edit.
- **9**, the reads: `delete.go` without `LibraryService.Delete` (browse's service), with `deleteAllowed` (`duplicates.go`) and `keyAllowDelete` (`settings.go`); from `core.go` only `ms`, `shownByWebview`, `fileRow`, `animMs`, `dir`, `file`, `showsHidden`; `rows`, `rowsWith`, `rowFiles`, `withFailures`, `withTags`, `withSequences`; `put`, `embedder`, `vocabulary`; the hook `mergeDue`.

The base's list, checked one by one in the analysis: about 24 of the 40 belong there.
- `Base`'s fields also need `Run`, `undo`, `views`, `colls`, `life`, `Vectors`, and `Gate` and `Transfers`, which step 12 (round a) needs. `Held` and `Texts` are decided in step 7: the features analysis puts them in the base, the steps analysis hands `Held` to its two features. `Sent`, `Work`, `Described`, `textsRead`, `facesRead`, `ThumbsReady`, `Clip` do not belong.
- The features analysis also puts in the base `newPlaces`, `pathOf`, `awayIn`, `probedExts` and the reads by likeness, and in `apierr` `errStepUnknown`, `errEmbedderNotInUse`, `errNotEmbedded`, `logError`; step 9 takes those it can, and the feature step that first needs one takes the rest.
- The field `PickFile` and the method `pickFile` clash once promoted: the method becomes `ChooseFile`.
- Of the 9 test literals, 6 set no base field: with a nil `Base` a read of `k.Lib` panics; check each.
- `tagStep`/`tagArg` stay in the centre (tags and review only). `sentlist.go` goes to `updates`; 11 methods of `core.go` to `browse`; `folder`/`changeFolder` to `datafolder`; `notUndoable` to `origins`. `LibraryService.Delete` stays with browse.
- `withFailures`, `withTags`, `withSequences` need only `Lib` and go with `rows`; only `Thumbs.Version` and `exportFolder` are handed over as funcs. `vocabularyChanged` is a func handed to `undo`; `mergeDue` stays a hook.
- `app-base` is added to `.golangci.yml` in step 7.

## 4. ADR 0069 steps 10 to 25: the features

Each feature is two merges: loosen (still `package app`), then move (`git mv`, the package clause, its callers, the UI's import lines in `frontend/src/api/`). The small ones (10 `updates`, 11 `governor`, 12 `window`, 14 `palettes`) loosen and move in one merge, as two commits on one branch; the `git mv` stays a commit of its own so merges still follow the renames. Step 13 is two merges; 24 and 25 two or three. The app is run with the moved screen opened. Up to three at a time, never two that hand each other something in the same round. A feature is loose when `_tools/an` shows its files using only the leaves, the base and their own names.

| Round | Steps |
|---|---|
| a | 10 `updates`, 11 `governor`, 12 `window` |
| b | 13 `lookalikes`, 15 `origins`, 17 `startup` and `datafolder` |
| c | 16 `sequencing`, 18 `undo` with the file log, 24 `thumbwork` |
| d | 14 `palettes`, 19 `duplicates`, 21 `exchanges` |
| e | 20 `outside`, 22 `metafiles`, 23 `folderimport` |
| f | 25 `browse` |

These are the analysis' rounds: the plan's first ones had ties inside four of them (14 uses 13; 18 and 19 use each other; 22 uses 21's run; 23 uses 24's `hashFile`). None of these has a tie or adjacent `shell.go` lines inside it. Step 24 is the largest (about 3,700 lines, 12 test files); if it is too much beside 16 and 18, it runs alone between rounds b and c.

Steps in one round also meet on `forwards.go` (lint's `unused` retires forwards, so two steps delete neighbouring lines), `AGENTS.md`'s rows, ADR 0069's status line and this plan. Each step edits those last on its branch and merges `main` just before its merge; a one-line conflict there is expected.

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

**Done** (2026-12-07): [ADR 0071](adr/0071-internal-models-divided.md)'s four steps, which changed the plan below: install, the queue, the pack and the catalogue's updates stayed the manager's, and the manager with its service became the feature `internal/app/feature/modelmanager`.

After block 4, so the services' new home is settled, and after `feat/faces-view`'s changes to `internal/models` are in (block 0b). No analysis covers it yet: an inventory like the others comes first, then its estimate.
- The Wails service, the screen and the status' DTOs (`service.go`, `screen.go`, `status.go`, `details.go`, `errors.go`) move to the app's side, so `models` no longer imports `internal/api`. The service's bindings path changes, and with it the UI's import lines.
- The server's process and its HTTP calls (`servers.go`, `server_*.go`, `openai.go`, `hold.go`) become `internal/models/serve`; download and install (`download.go`, `install.go`, `queue.go`, `pack.go`, `remote.go`, `updates.go`) `internal/models/fetch`.
- A short ADR first (0071; 0070 is the Faces view's), in the form of 0069, for the owner to agree. It replaces ADR 0069 §5's "`internal/models`' service stays where it is" and its §7 line that `internal/models` is not divided, and answers §5's reason: the manager would sit above the runners that `cmd/modelrig` and the worker's tests use.

## 6. The owner's checks, answers and open decisions

Checks by hand:
- **The drag, 30 seconds, before #12 starts**: in the built app, a tile dragged onto a tree folder shows "no drop" the whole way; Ctrl+Shift+Down on a Settings row still moves it; a file from Explorer still drops (drag.md).
- **Right-click menus and keys**, in the built app: the context menus' key hints and a few shortcuts in the browser and the viewer. The command registry's live check could not right-click or press keys.
- **A file dropped from Explorer, and a system dialog over the window**: not exercised live since the Windows code moved.
- **`feat/small-open`**: a picture dragged in from a real browser; the grid on two monitors of different scaling.
- **The drag's acceptance**, after #12 (block 7).

Answered:
- **Board 90** (Library and sources): the folder menu drawn for "Characters" is a tile's, so it keeps Ctrl I. Nothing to change.
- **Board 107** (Duplicates and look-alikes): drop Ctrl Shift C beside "Copy paths" from the board, as built. The design agent of block 7 does it.
- **#11**: Tools and the pills both on the tabs' middle line.
- **`feat/faces-view`**: its first half merged first in block 0b; its second half after step 9.
- **Merges** land as they are ready.

Open, each before the block it blocks:

| Decision | Blocks |
|---|---|
| The visible hint changes of block 2 (ui-gaps 2.3, 2.4, 2.5, 2.15, 2.20) and the new hints (2.6, 2.7, 2.8, 2.12), as one list | those items of block 2 |
| Board 136's Privacy part redrawn as board 131's one table (recommended) | `feat/small-open`'s Privacy port (0b) |
| `faces-design` and `fix-settings-width`: keep or remove | block 0's clean-up of those two |
| Board for #3, conflicts answered per picture | #3 (block 7) |
| Board for #1: whether Compact also changes the cards and the Duplicates and Sequences grids | #1 (block 7) |
| Board for #8 and #13: whether the Descriptions row shows a count | Answered 2026-12-07: no count, in a section of its own (board 153 C); built on `feat/in-the-pictures` |
| Board for #10 | #10 (block 7) |
| Board for #9 | Agreed 2026-12-07 and built on `feat/faces-decline-draw` |
| The ADR of block 5 | block 5 |
| **`npm install`** refused here (403 on `typescript-7.0.2`) | nothing; already under [Waiting on the owner](plan.md#waiting-on-the-owner) |

## 7. The owner's ideas of 2026-12-06

The owner's list (`ideas.md` in the main checkout, not in git), answered on 2026-12-06. Bugs need no board unless their fix changes what is drawn; the rest is drawn on the canvas first and agreed before any code. Each is its own branch with the checks of `AGENTS.md` in full, and each new or changed key has its Czech.

Two UI agents share the code:
- **UI agent 1**: #12 (the drag) first, then #11; later #8 and #13 once agreed, and #1 after its board, after `feat/sequences-round2` and after step 9.
- **UI agent 2**: #7 from the start; block 2's UI items that can start; after `feat/sequences-round2` merges, #2, #6, then #3 once agreed, and block 2's UI items that waited.

**Bugs**:

| # | Bug | Where | Who and when | About |
|---|---|---|---|---|
| 12 | No drag inside the window works, not only Settings' order: reordering, files onto folders, tabs, pins, collections, tags, media. The web view is hosted by composition (ADR 0022); in that mode Chromium hands a drag to Windows (OLE) and nothing passes it back, so the page sees the start and the end and nothing between ([drag.md](structure-analysis/drag.md)). The owner chose on 2026-12-06 a fix in the UI alone: the page drags with pointer events and never starts a native drag. A new module stops the native drag, starts its own after a few pixels, asks the source what it carries by a synthetic `dragstart`, and fires `dragenter`, `dragover`, `dragleave` and `drop` on the element under the pointer, as `filedrag.ts` does for Explorer's drags. No drop target changes; no Go; no Wails patch. Written by hand: the label by the pointer (the existing drag hint), Escape to cancel, scrolling near a list's edge, the cursor. Files dragged in from Explorer keep their relay through Go; dragging out of the app stays impossible. Not yet seen live: the owner's 30-second check (block 6) confirms the cause before the fix | UI: a new drag module beside `dragging.ts` and `filedrag.ts` | UI agent 1, first | one or two large UI rounds, 2.5 to 5 h |
| 11 | Tools and the progress are not level in the top bar: 8893e856 lifted Tools onto the window buttons' line (middle at 18 px), the pills stay at 25 px. The owner chose the tabs' middle line for both: one shared rule in `style.css`; board 130 and `design/canvas/project/UiToolsMenu.dc.html` updated in the same change; looked at in the app | UI styles, held to the board | UI agent 1 | 30 min |
| 7 | Importing a folder with a chosen tag does not add the tag. Two causes: a tag typed but not confirmed with Enter is dropped (`TagsForAll` keeps it in local state, `look()` sends `tags: []`); and when every file is already in the library folder, `Start` (`folderimportrun.go:57-63`) returns before setting `x.run`, so "Add the tags to these too" fails with "The plan is no longer there" | UI and Go: `folderimport*` | Both causes fixed on `fix/folder-import-tags`. Left: with every file already there, the preview shows "Nothing to import" and never calls `Start`, so the tags cannot reach those files from the UI; offering them there changes board 116, so it waits for a board | |
| 2 | Escape from a picture opened in Find images for a tag goes to the main page, not back to that tab. The owner's path, confirmed: in the viewer, Find images from a tag's menu, then Escape. `tabs.ts` `activate()` closes the viewer before switching and the folder tab keeps nothing of it. Fix: the folder tab remembers the viewer's picture and reopens it | UI: tabs and viewer | Done on `fix/escape-viewer`: the viewer registers with `tabs.over` what a folder tab keeps of it (the file over the folder's own list) and opens again on it when the tab comes back | |
| 6 | After resolving conflicts the page is empty instead of going back. After an answer Review reloads the kind on screen; `kindToOpen()` runs only when the tab opens. Fix: go to the next kind with items, or leave the tab when it was opened on one group | UI: Review | Done on `fix/review-empty`: after an answer leaves the kind shown with nothing (no find or filter on), Review goes back to the screen it was opened from on one group, else on to the first kind with something (`review.afterAnswer`) | |

The drag module's risks, each held by a test or by the owner's check:
- **Modifiers**: `dragging.ts` chooses copy or move from `ctrlKey` and `shiftKey` (lines 135, 144, 197). The synthetic `dragover` and `drop` carry the live modifiers, and pressing or releasing Ctrl or Shift during a drag fires `dragover` again.
- **Keys during a drag**: Escape also closes the viewer and the tabs (#2's path). The drag takes Escape before `keymap.ts` and stops it there; other keys are ignored while a drag runs.
- **The pointer leaving the window**: mouse input reaches the page through Wails' `SendMouseInput`; whether pointer capture holds outside the window is not known. The drag ends on `pointercancel`, `lostpointercapture`, the window's `blur`, or a move with no button held.
- **Stopping the native drag**: Chromium may send `pointercancel` once a native drag begins. Prefer turning `draggable` and `-webkit-user-drag` off on the sources over cancelling `dragstart`; pictures and links drag natively too.
- **Touch and pen**: `touch-action: none` on the sources.
- **Tests**: jsdom's `elementFromPoint` returns null; the tests stub it.
- **Size**: drag.md's own option B was 500 to 800 lines, because it moved every source and target onto a new module. This design dispatches the same events and changes neither, so it is smaller; if the sources must change after all, take drag.md's figure.

The drag's acceptance, by the owner in the built app, since no agent can drag live: a tile dragged onto a tree folder (plain, with Ctrl, with Shift), a Settings row reordered, a tab, a pin, a collection row, a file onto a tag, onto a medium; Escape cancels and leaves the viewer open; a file from Explorer still drops. The rule it sets, that a drag inside the page never uses OLE, is written into ADR 0022 in the same change, with the rejected way (forwarding drags to WebView2 through a patched Wails, drag.md's option A); `AGENTS.md`'s `frontend/src/*.ts` row names the module.

**Boards**, one design agent, from the start. Its boards are numbered from 152 (151 is the Faces view's). It merges `canvas.json` with `_tools/canvasmerge.py` after each merge of block 0b. The canvas is published only from `main`, after a merge, one publish at a time, `list_files` first. The owner's screenshots are untracked in the main checkout and not in any worktree: `J:\programming-projects\file-explorer\Screenshot 2026-12-05 081817.png` and `J:\programming-projects\file-explorer\Screenshot 2026-12-06 081425.png` (#13). The `img.png` that #1 names no longer exists; the owner's answer in chat was the tall gap under the file names.

| # | Board | The owner's answer | Built |
|---|---|---|---|
| 3 | Conflicts answered per picture | With pictures picked, the answer applies to those only and the rest stay open; with none picked, to the whole group, as today | Built on `feat/conflict-ticks` as drawn: ticks on a conflict's files, the answer for the ticked only, keys 1 and 2 |
| 8, 13 | Descriptions | Out of Library folders, into the tools beside Review: the Tools menu, the sidebar's tools, a tab; then (2026-12-07, board 153 C) a section of its own, In the pictures, with People | Built on `feat/in-the-pictures` |
| 1 | The grid's gap | Two spacings, one setting for every grid: Comfortable (today's) and Compact (the rows closer, as on the other screens; today the gap under the names is about as tall as a row's label again) | UI agent 1, once agreed, after `feat/sequences-round2` and after step 9: it adds `internal/app/gridspacing.go` and edits `internal/app/settings.go`, `internal/api/settings.go`, `GridView.tsx` and the GridTile design files; about 1.5 to 2 h |
| 10 | Changes made outside the app | In the file log, as a kind of their own with a filter, not a screen of their own | After step 18 (round c) merges, since the file log moves there; ADR 0050 edited for the new kind |
| 9 | A found face declined as not a face; a missed face drawn | Drawn now | After `feat/faces-view`'s second half, which resumes after step 9 |

**Decided, nothing to build:** the Faces view's cold start keeps the rule. No face is looked for until a person tag has "Recognise by face" on; the empty tab says how to start; then every photo is scanned.

**Built:** #4, a person searched by name finds the pictures where the face was recognised too (board 159, agreed 2026-12-07). **To talk about first, not in this plan:** #5, NSFW pictures found and hidden on request (a new model, its licence, a setting, an ADR).

## Keeping the documents in step

Each merge brings `docs/plan.md`, `docs/phases.md`, this plan and ADR 0069's status line in step with what it did. Block 0b's merges close `docs/plan.md`'s items of the browser drag, the Queue's filter, the sequences' round and the XMP sidecar. Block 7's items have their rows in `docs/plan.md`'s open work, each taken out by the merge that builds it.

## Not in this plan

- The centre's division: decided after step 25: it stays one package (ADR 0069 §7; 170 names between its six parts, 12 of 15 pairs both ways).
- The Linux estimate on `docs/linux-port-plan`, not brought in step with the new platform layout; deferred with the port.
- Tests that spell Windows' program names (`rlworker.exe`); they matter only with a second system.
- Narrower stores for the services: ADR 0069 gives them one `base.Base`; a separate decision.
