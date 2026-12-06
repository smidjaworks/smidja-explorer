# The structure work: what is left

What the structure review of 2026-12-05 left open, in the order to do it. Done so far, each its own merge and green on `main`: the fakes out of the app, the worker protocol checked on both sides, one `Job` and `JobRunner`, Windows under `internal/platform/windows`, one command registry, smaller UI states, the jobs on the store parts they read, `contracts.Run`, and [ADR 0069](adr/0069-internal-app-divided-by-feature.md) steps 1 to 3 (`apierr`, `event`, `setting`).

The rules for every step below are those of `AGENTS.md` (a worktree and branch each, `main` merged in just before the merge, nothing visible changes), with the checks cut as the next section says. That section holds for this plan only; `AGENTS.md` is unchanged.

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
| 0b | The three branches paused on 12-04 finished and merged | in parallel with each other, before step 4 | 4 to 6 h |
| 1 | ADR 0069 steps 4 to 6: `job`, `apptest`, `scans` and `counts` | one after another | 3 to 4 h |
| 2 | Small fixes beside block 1, outside `internal/app` | in parallel with 1 | 2 to 3 h |
| 3 | ADR 0069 steps 7 to 9: `base` | one after another, after 1 | 4 to 6 h |
| 4 | ADR 0069 steps 10 to 25: the features | two or three at a time, after 3 | about 1 day |
| 5 | `internal/models` divided | after 4 | half a day |
| 6 | The owner's checks and answers | any time | 30 min of the owner's |
| 7 | The owner's ideas of 2026-12-06: bugs and boards | beside the blocks above | 3 to 4 h |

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

- Nothing in these worktrees is thrown away: the uncommitted files are committed on their own branch before `main` is merged in.
- The three can be worked on at the same time and are merged one after another; the second and third merge `main` again first.
- Block 2's UI fixes wait until `feat/sequences-round2` is in, since both edit the same views. Its Go fixes (the flaky test, the worker's output) do not wait.

## 1. ADR 0069 steps 4 to 6

**Step 4, `job`** (the 12 files of the ADR's §3; cuts first: `holds` and the backlog's three constants).
- A first commit renames, with a current gopls (v0.24.0; the one on `PATH` is v0.8.0 and cannot read this code), the unexported names a moved type is reached by: `group` (`enter`, `init`), `jobLoop` (`await`, `wait`, `kicked`, `start`, fields `wake`, `life`), `periodic`, `oneRun` (`begin`, `in`, `end`, `running`, `stop`), `runState.start`. `hooks_test.go` reads `h.wake` of jobs.
- `turn` in `background.go` uses `backlogIdle`; `heavyHeld` imports only `api` and `contracts` and goes with `job`.
- `job` gets its own depguard rule (`app-job`) beside `app-leaves`.

**Step 5, `apptest`**: `tctx`, `must`, `eventually`, `events`, `reason` from `actors_test.go`, `identity_test.go`, `watches_test.go`, `browse_test.go`. A test inside a leaf or `job` cannot import it (it imports them): those keep their own small helpers (`event/helpers_test.go`). `idEvents` is in both `internal/app/hub_test.go` and `event/hub_test.go`; keep one.

**Step 6, `scans`, then `counts`** (cuts first: `waitingNames` in `census.go`, `siteCounts` in `sourceapi.go`). Fix the flaky counts test (block 2) before this step, so a failure here means the move.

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
| The flaky counts test `TestTagsInViewAreHeldForTheViewsReadLast` (failed 1 of 8 full runs: `counts_test.go:429`) | `internal/app/counts*_test.go`, the counts' timing | A wide run that fails at random hides a real failure in the move |
| "failed command: … test.exe" in the worker's test output while the task exits 0 | `worker/build.zig`, the test step | A line saying "failed" in a passing run stops being read; find whether it is libvips writing to stderr or a test failing quietly |
| About 25 views still import `../api` as values | `frontend/src/views/` | Sort the pure helpers from the calls to Go; move the calls into their state modules, as round 6 did for four |
| What the command registry does not hold yet | `frontend/src/` | The viewer's button titles with a key in the sentence, the toolbar's Import, pin, view, sort and size, Duplicates' moves, Batches' Ctrl+Enter, the Queue's F6 |
| What the live registry does not hold yet | `frontend/src/app.tsx` | The early starts and the fan-out of tags, counts and sources changing still name their modules |
| The order trap left in the jobs | `internal/app` setters | `x.Emit = k.emit` is copied when a job is wired, so `UseEvents` must come first; read it at call time instead (after step 4, since it touches `job`) |
| The race detector over the job runner | `go test -race ./internal/app/...` | Not run yet; needs a C compiler for cgo on Windows. If there is none, say so and leave it |

## 3. ADR 0069 steps 7 to 9: `base`

The turn of the move: after these a feature is written without `Core`. One after another, each its own merge.
- **7**, the fields: `Core` embeds `*base.Base`; the 10 `&Core{…}` literals of four test files.
- **8**, the steps and the actors: `steps.go`, `actors.go`, `convert.go`, `page.go`, `scratch.go`, `sentlist.go`, `filedialog.go`.
- **9**, the reads: the rest of `core.go`, `rows`, `put`, `embedder`, `delete.go`; `mergeDue` and `vocabularyChanged` become hooks.

The helpers chosen for the base (about 40) were picked by how often they are used, not read one by one: read each before step 8, and leave one that a single feature uses with that feature.

## 4. ADR 0069 steps 10 to 25: the features

Each feature is two merges: loosen (still `package app`), then move (`git mv`, the package clause, its callers, the UI's import lines in `frontend/src/api/`). The small ones (10 `updates`, 11 `governor`, 12 `window`, 13 `lookalikes`, 14 `palettes`) loosen and move in one merge, as two commits on one branch; the `git mv` stays a commit of its own so merges still follow the renames. The app is run with the moved screen opened. Two or three at a time, never two that hand each other something in the same round.

| Round | Steps |
|---|---|
| a | 10 `updates`, 11 `governor`, 12 `window` |
| b | 13 `lookalikes`, 14 `palettes`, 16 `sequencing` |
| c | 15 `origins`, 17 `startup` and `datafolder` |
| d | 18 `undo` with the file log, 19 `duplicates`, 20 `outside` |
| e | 21 `exchanges`, 22 `metafiles` |
| f | 23 `folderimport`, 24 `thumbwork` |
| g | 25 `browse` (two packages if it loosens that way) |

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
| 2 | Escape from a picture opened in Find images for a tag goes to the main page, not back to that tab | UI: tabs and viewer | after `feat/sequences-round2` merges (block 0b), with block 2's UI fixes, one agent |
| 6 | After resolving conflicts the page is empty instead of going back | UI: Review | same agent |
| 11 | Tools and the progress are not centred vertically in the top bar | UI styles, held to the board | same agent |
| 12 | Settings says tags and sections can be dragged into order; they cannot | UI: Settings | same agent |
| 7 | Importing a folder with a chosen tag does not add the tag | Go: `internal/app/folderimport*.go` (moves at step 23) | from the start; find the cause first, with a test that fails before the fix |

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
