# ADR 0069 steps 4 to 9: verified inventory

Analysed on `main` at `029c41ca` in a detached worktree. Markers: **[C]** = computed by the analysis program (`xref`, go/types) or by a gopls v0.24.0 dry-run rename (`gopls rename -d`, nothing written); **[R]** = read in the code or inferred.

Tools (sources and inputs in [`_tools/`](_tools/README.md); the binaries are built from them):
- `xref` (source `_tools/xref/main.go`, `helpers.go`, `fields.go`): loads `internal/app` with its tests through `go/packages` and reports, for a spec of moved declarations, (1) moved names used from the staying side, (2) staying names the moved side uses, (3) names of an already-moved lower package used by the moved side, (4) methods split from their receiver type, (5) composite literals across the border. `-helpers` reports a helper's users by cluster and its dependencies. `-fields Core` reports every field of `Core` with its users by cluster. Run: `xref.exe -dir <internal/app> -spec step4d.spec [-lower lower4.spec]`; `-helpers base.helpers -clusters clusters.txt`; `-fields Core -clusters clusters.txt`. Use the 64-bit Go with `GOARCH=amd64`.
- Specs used: `step4d.spec` (step 4 as recommended), `step4b.spec` (with WorkLog), `step6s.spec`, `step6c2.spec`, `step89.spec`, `base.helpers`, `clusters.txt` (file name to cluster, from the ADR's tables). Raw outputs: `*.out`.
- gopls: built from the module cache's `gopls@v0.24.0` source (reports "(devel)"; it reads this code, the v0.8.0 on PATH does not). `_tools/rename.sh <list>` dry-runs a list of renames (`file|regex of decl line|identifier|NewName`) with `gopls rename -d` and prints the lines and files changed. Lists: `step4.renames`, `step4b.renames`, `step6.renames`, `s6b.renames`, `step7.renames`, `step89.renames`. **Every rename listed below dry-ran OK, with no conflict [C].**

## Summary

1. **Do a pre-step before step 4 [C+R]:** `pageLimit` is used by `jobboard.go` (job), and `keyed` by `worklog.go` (job) and by `siteCounts` (which counts needs). Neither can be in `base` (job, scans and counts sit below it). Move `page.go` (`pageLimit`, `pageOf`) and `keyed` (with `names`) into `internal/conv`. This is about 30 minutes of work. `pageOf(all, off, pageLimit(..))` is the same as the existing `conv.Window`, because `pageLimit` never returns a value ≤ 0. All three then leave the base list.
2. **Step 4 is clean once 4 cuts are made [C]:** `holds` (`*Backlog` → `func(kind) func() bool`), `backlogIdle`/`backlogRetry`/`pausableKinds` (move into `job`), `pageLimit` (to conv), and `JobBoard.Running` (in `updatesinstall.go`, has to move into `jobboard.go`). `nextIn`/`checked` (jobhooks.go) and `JobBoard.Note`/`download` + `errDownloadFailed` move along. With those cuts, no production name of the staying side is used by the job files.
3. **Split step 4: leave `worklog.go` out and move it as 4b [C].** `WorkLog` has 7 methods in `worklogread.go` (the file of the Wails service `WorkService`, which stays). It uses `queueRoles` (describeline.go). Moving it needs 11 more exported names (`workTask` fields, `workOut`, `done`, `failedFor`, `laneFile`) and splits `worklog_test.go`, because one of its tests uses the describe rig. `Base` does not need `Work` (only core.go, the roles and the service use it). The only feature that needs WorkLog below it is thumbwork's `Backlog` (step 24), so 4b can run any time before step 24.
4. **Step 5 [C]:** the helpers are shared more widely than the ADR says. Move `tctx` (116 files), `must` (92), `aRun` (45), `reason` (42), `events` (29), `eventually` (23), `code` (21), `free` (14) and `exists` (7) as well. Six tests read `events.got`/`events.mu` directly and need a method first. `apptest` cannot hold a `Core`, so `newCore` stays in `internal/app` until the base exists. The plan says to keep one `idEvents`, but it cannot be one: `event` cannot import apptest.
5. **Step 6 [C]:** `scans` has **no** production cut: its files use nothing of the staying side. But all of its tests go through `Core`, so they stay in `internal/app`. `counts` has exactly the two cuts the ADR names (`waitingNames`, `siteCounts`) plus the fields `emit` and `hidden` that core.go sets. `counts_test.go` moves, but `reviewNow` (used by `merge_done_test`, `tagidentity_test`) reads counts' internals and needs an exported way in.
6. **Step 7: the ADR's Base field list is wrong in both directions [C].** Add `Run`, `undo`/`views`/`colls` (`event.Change`), `life` (`job.Group`) and `Vectors` (7 clusters), and consider `Transfers`. Drop or hand over `Sent` (updates only), `Work` (not needed), `Described`/`textsRead`/`facesRead` (centre only), `ThumbsReady` (only core.go) and `Clip` (browse only). There is a name clash: **the field `PickFile` and the method `pickFile` cannot both be promoted from Base under that name**, so rename the method `ChooseFile`. The ADR counts 10 literals: 9 are in test files and the tenth is `NewCore` itself. Those with only non-base fields compile but get a nil `*Base`, so any read of a base field panics.
7. **Of the ~40 base helpers, only ~24 belong [C+R]** (table at the end):
   - `tagStep`/`tagArg` are used only by tags and review, so they stay in the centre, and "vocabulary comes along" no longer applies.
   - `sentlist.go` is updates' (its key `keyUpdateSent` too).
   - `notUndoable` goes to origins, `names` to browse.
   - 11 methods of "the rest of core.go" are browse's alone (`filePath`, `dirNode(s)`, `listedIDs`, `onFixedDrive`, `shown`, `childDirs`, `shownChildren`, `folderTiles`, `paths`, `ancestors`). `folder`/`changeFolder` are datafolder's, and `holds` stays in the assembly.
   - `LibraryService.Delete` is browse's service method and stays. `deleteAllowed` (duplicates.go) and `keyAllowDelete` (settings.go) must join `delete.go` in base.
   - `withFailures`/`withTags`/`withSequences` need only `Lib`, so they go into base with `rows`. Only `Thumbs.Version` (for `fileRow`) and `exportFolder` (for `dialogFolder`) need to be handed over as funcs.
   - `vocabularyChanged` has one user outside the centre (`undo.go`), so it is a func handed to undo, not a base hook. `mergeDue` (origins, undo) is a hook or func on base, as the ADR says.
8. **Steps 8+9 as recommended [C]:** only `keyed` (→ conv), 9 Core fields (→ Base) and the two handed funcs cross the border. The exported names need about 45 renames, all of which dry-ran clean.

---

## Step 4: `internal/app/job`

### 4.1 Files [C]

| File | Lines | Moves | Note |
|---|---|---|---|
| `job.go` | 63 | whole | |
| `jobrunner.go` | 172 | whole | after the `holds` cut |
| `jobplan.go` | 142 | whole | |
| `jobparts.go` | 58 | whole | |
| `jobboard.go` | 527 | whole | |
| `jobline.go` | 230 | whole | |
| `jobsettle.go` | 118 | whole | |
| `background.go` | 287 | whole | the event part already left in step 2; `heavyHeld`, `turn`, `sleep`, `endsWith`, `repeat`, `kick` go too |
| `published.go` | 113 | whole | only `runState`, `runStart`, `errAppStopping`, `oneRun` are left in it |
| `problems.go` | 51 | whole | |
| `jobhooks.go` | 246 | part: `JobBoard.Note`, `JobBoard.download`, `errDownloadFailed`, `nextIn`, `checked` | `nextIn`/`checked` take only `*JobLine` (used by integrity.go, prune.go, updates.go and `jobboard_test`). The rest stays |
| `updatesinstall.go` | | part: `JobBoard.Running` | **not in the ADR**: a method of `JobBoard` in the updates' file. Go needs it in the type's package |
| `worklog.go` | 279 | **4b** (recommended) | needs `worklogread.go`'s WorkLog methods; see 4b |

About 1,770 lines without WorkLog [C]. Nothing new on `main` belongs to job [R].

### 4.2 Renames first (one gopls commit in `package app`) [C]

Only names that the staying side reaches through a moved type need a rename. Top-level names keep their old spelling through forwards (4.3). Uses are prod + test outside the declaring file; "dry-run" is the number of changed lines in gopls's dry-run.

| Type.old -> New | Uses outside (prod/test) | Dry-run |
|---|---|---|
| `jobLoop.wake -> Wake` (field) | 1 (counts.go) / 12 (hooks_test 7, describecond_test 2, hasher_test, palettes_test, tagfaces_test) | 15 lines OK |
| `jobLoop.await -> Await` | 2 / 0 (+ jobloop_test, moves) | 7 OK |
| `jobLoop.wait -> Wait` | 7 / 0 | 14 OK |
| `jobLoop.kicked -> Kicked` | 1 / 2 | 6 OK |
| `jobLoop.passes -> Passes` (jobparts.go) | 4 | 6 OK |
| `jobLoop.polls -> Polls` (jobparts.go) | 4 | 6 OK |
| `woke -> Woke`, `wokeStop -> WokeStop`, `wokeTime -> WokeTime`, `wokeKick -> WokeKick` | 1, 2, 0 (test) | 4/4/5/3 OK |
| `periodic.first -> First`, `periodic.every -> Every` (fields) | 1 / 1 each (prune.go, prune_test.go) | 5 + 5 OK |
| `oneRun.end -> End`, `running -> Running`, `stop -> Stop` | 3, 2(+1 test), 3 | 7/8/5 OK |
| `runState.start -> Start` | 3 | 5 OK |
| `runState.run -> Run` (field) | 8 / 1 | 12 OK |
| `runStart.reset/begun/work/ended -> Reset/Begun/Work/Ended` | 3 each (keyed literals in comparison.go, exchange.go, folderimport.go) | 5/6/5/7 OK |
| `JobBoard.ofKind -> OfKind` | 1 (describetasks) + Running | 5 OK |
| `JobLine.snapshot -> Snapshot` | 2 / 5 | 9 OK |
| `settleTimes -> SettleTimes` (type) | test only (workerwake_test) | 6 OK |

Not needed, although `structure-plan.md` names them [C]: `group.enter`/`init`, `jobLoop.start`, `jobLoop.life`, `oneRun.begin`/`in`. Nothing outside reaches them, or only tests that move with job do.

Optional type and function renames, if the agent prefers renaming to forwarding (all dry-ran OK) [C]: `group->Group` (24 lines), `periodic->Periodic` (25), `jobLoop->Loop` (56: the embedded field name changes everywhere, so a forward alias `type jobLoop = job.Loop` is the smaller change because an alias keeps the embedded field name `jobLoop`), `jobParts->Parts` (21), `ownerRuns->OwnerRuns` (10), `newLoop->NewLoop` (20), `newPeriodic->NewPeriodic` (6), `newJobRunner->NewJobRunner` (9), `heavyHeld->HeavyHeld` (6), `turn->Turn` (21), `sleep->Sleep` (8), `endsWith->EndsWith` (3), `embedderBusy->EmbedderBusy` (4), `runState->RunState` (6), `runStart->RunStart` (6), `oneRun->OneRun` (12), and the job kinds `jobCounts->KindCounts` (and so on for the 8 kinds; 4–6 lines each).

Test-only reach-ins into unexported job names [C]. Following the ADR, don't export these just for a test; rewrite the test or move it:

| Name | Used by | Suggested |
|---|---|---|
| `group.wg` | storage_test.go:175 `core.life.wg.Wait()` | `core.life.Wait()` (same thing) |
| `JobLine.st` | hasher_test.go:324,326 | `Snapshot().Total` / `.Done` |
| `JobBoard.join` | mergeline_test.go:35 (`= 0`) | needs a knob; e.g. exported field `Join` (like `Every`) |
| `JobBoard.linesOf` | updates_test.go:357 | read through `Status`/`Activity`, or keep the test in job |
| `JobBoard.send` | sequence_test.go (2) | needs a knob or a rewrite |
| `lineSettle`, `settleTimes{}` | workerwake_test.go `TestMain` sets `lineSettle = settleTimes{}` for **all** app tests | export the knob (`job.LineSettle`, `SettleTimes`) and keep the TestMain line, or every app test board starts settling |
| `problemsKept` | about_test.go `TestProblemsKeepTheLatestFew` | move that test to `job/problems_test.go` |
| `planOf`, `jobStarts`, `jobStart.kind`, `halter` | jobsuite_test.go (stays: it builds jobs through `Core`) | an exported `job.Planned() []string` (or similar); `halter` → local `interface{ Halt() }` |
| `JobBoard.Every`, `Models` | backlog_test, modelroles.go | already exported |

### 4.3 Forwards to add to `forwards.go` [C]

Staying production users (counts in brackets):
- types (alias): `group` (8 files), `jobLoop` (13, embedded), `periodic` (5, embedded), `jobParts` (11, embedded), `runState[T,P]` (generic alias), `runStart[T]`, `woke`, `JobBoard`, `JobLine`, `JobRunner`, `Problems`, `Job` (root `shell_test.go` uses `app.Job`), `StopStage`
- consts: `StopFirst, StopGovernor, StopReaders, StopSweeps, StopCore, StopModelWork, StopLast` (quit.go), `wokeStop`, `wokeTime`, the 8 kinds (`jobAnimSweep`, `jobCounts`, `jobGovernor`, `jobOwnerRuns`, `jobPurge`, `jobTextFix`, `jobUpdateLook`, `jobVectorFix`), `backlogIdle`, `backlogRetry`
- vars (funcs): `newLoop`, `newPeriodic`, `newJobRunner`, `NewJobBoard`, `NewProblems`, `heavyHeld`, `turn` (17 files), `sleep`, `endsWith`, `embedderBusy`, `nextIn`, `checked`, `pausableKinds` (backlogkinds.go, ownerpause.go)
- none generic among the functions, so no wrapper functions are needed.

`ownerRuns{kind,life,parts}` literals (comparisonapi.go:22, core.go:340) [C]: the field `kind` cannot be exported as `Kind`, because it clashes with the method `Kind()`. Add a constructor in job.go before the move (`newOwnerRuns(kind, life, parts)`).

Forwards that become unused after step 4 [C]: `published` (only published.go used it).

### 4.4 Cuts [C]

| Name | Where | Used by job | Cut |
|---|---|---|---|
| `holds func() (*Backlog, c.Governor)` | jobrunner.go:21,29; core.go:274 | `JobRunner.Hold` calls `backlog.HeldFor(kind)` | change to `holds func() (heldFor func(kind string) func() bool, g c.Governor)`; `Core.holds` returns `nil` when `k.Backlog == nil` (not a method value on a nil pointer). `jobrunner_test` uses `func() (*Backlog, c.Governor)` 5×: change it to the new signature |
| `backlogIdle` (`time.Second`) | backlog.go:40 | `turn` (background.go) | move to job as exported (e.g. `job.Idle`); `const backlogIdle = job.Idle` keeps backlog.go, cleanup.go, describe.go, exchange.go, import.go |
| `backlogRetry` (`time.Minute`) | backlog.go:36 | `polls`/`passes` (jobparts.go) | `job.Retry`, forward const (backlogjob.go, describejob.go, searchindex.go, describefaces_test) |
| `pausableKinds` | backlogkinds.go:18 | `JobBoard.overlay` (jobboard.go:310) | move to job (`job.PausableKinds`, a list of `api` constants), forward var |
| `pageLimit` | page.go | `JobBoard.Activity` (jobboard.go:426) | **pre-step: to `internal/conv`** |
| `JobBoard.Running` | updatesinstall.go:168 | method of a moved type | move into jobboard.go |
| `Emit`, `sequence`, `published`, `readSettingOr`, `writeSetting` | forwards.go | jobboard, published | job imports `event`, `setting` directly |

`turn`/`backlogIdle`: `turn` moves; it needs only the constant. `heavyHeld` imports only `api` and `contracts` and goes with job. `runState`/`runStart`/`oneRun`/`errAppStopping` move whole, since they only use `event.Published` and `group`. `jobboard.go` depends on `api`, `contracts`, `event` (`Emit`, `Sequence`), `setting` (`ReadOr`, `Write`), `pageLimit` and `pausableKinds`, and **nothing of `Core`** [C].

Job imports after the move [R]: `api`, `contracts`, `event`, `setting`, `conv`. WorkLog (4b) adds `internal/models`. That is allowed: models does not import app.

### 4.5 Tests [C]

| Test file | Goes | Needs |
|---|---|---|
| `jobloop_test.go`, `jobsince_test.go`, `published_test.go` | job | nothing from the staying side |
| `jobboard_test.go` | job | `tctx`, `events{add,count,last}`, `eventually` as local helpers (job cannot import apptest); `checked` moves with it. **`lineIn`**, declared here, is used by backlog_test, queue_test and sequence_test (staying): copy it to an app test file (later apptest) |
| `jobsettle_test.go` | job | `events` (local) |
| `jobrunner_test.go` | job, except `TestTheRunnerGivesTheHoldAndTheLine` (line 186 on) | that test uses `Backlog`, `NewBacklog`, `PauseKind`, `fakeGovernor` (describe_test.go) and `aRun`: it stays in app (e.g. `holds_test.go`). The rest needs `memlib` only |
| `about_test.go` | stays; `TestProblemsKeepTheLatestFew` → `job/problems_test.go` | |
| `jobsuite_test.go` | **stays** | it builds every job through `Core`; needs `planOf`/`jobStarts` exported in some form (4.2) |
| `worklog_test.go` (4b) | job, except `TestADescriptionBatchTellsTheWorkLog` (line 125 on, uses `newModelRig`, `Describe.running/fill/turn`) | |

Staying tests that reach into job: see the test-only table in 4.2, plus `hooks_test.go` (`wake` ×7, fixed by the `Wake` rename).

Source-scanning tests [R]: `reasons_test.go` `refuses` counts `fail`, `New`, idents starting `err` and `apierr.*` selectors. Job has no refusal constructor of its own, so nothing is lost. `uninstall_test.go` reads const file names through `ownSources`; job declares none. `shell_test.go:40`, `shell.go:539` and `quit.go:177` name `internal/app/jobplan.go` in comments.

### 4.6 depguard (paste into `.golangci.yml` after `app-leaves`) [R]

```yaml
        # The jobs, the scans and the counts of internal/app (ADR 0069 §3,
        # §4): above the leaves, below the base and every feature. A trailing
        # $ is the assembly alone, not the packages below it; scans and counts
        # do not import each other, and job imports neither.
        app-job:
          files:
            - "**/internal/app/job/**"
            - "**/internal/app/scans/**"
            - "**/internal/app/counts/**"
          deny:
            - pkg: reflib/internal/app$
              desc: "job, scans and counts do not import the assembly (ADR 0069)."
            - pkg: reflib/internal/app/base
              desc: "job, scans and counts are below the base (ADR 0069)."
            - pkg: reflib/internal/app/feature
              desc: "job, scans and counts import no feature (ADR 0069)."
            - pkg: reflib/internal/app/scans
              desc: "job and counts do not import the scans (ADR 0069)."
            - pkg: reflib/internal/app/counts
              desc: "job and scans do not import the counts (ADR 0069)."
            - pkg: reflib/internal/app/apptest
              desc: "apptest imports these packages; their tests keep small helpers of their own (ADR 0069 §3)."
```

Add it in step 4 with only the job line in `files`, and add the scans and counts lines in step 6 (the ADR's "a rule is added when its first package is"). Denying `.../scans` in a rule that also covers the scans folder is harmless, because a package never imports itself.

### 4.7 Docs and lint paths [C/R]

- `AGENTS.md:59` (the long `internal/app` row) names `job.go`, `jobrunner.go`, `jobplan.go`, `jobparts.go`, `background.go` (×2), `published.go`, `jobsuite_test.go`, `forwards.go`. Following the plan's lesson, put the new text in a **new row** for `internal/app/job/` and trim the old row in the same change.
- `docs/wails.md:60` (`jobrunner.go`, `jobplan.go`), `docs/failure-paths.md:34` (`jobplan.go`), `docs/build.md:213` (`background.go`), `docs/review-2026-12-04.md:233,649` (`jobparts.go`, `jobsettle.go`; a dated review, probably left as written), ADR 0069 §3/§6 (the step's status), `docs/structure-plan.md`.
- Code comments: `shell.go:539`, `quit.go:177`, `shell_test.go:40` (`internal/app/jobplan.go`).
- `.golangci.yml` forbidigo list: no job file is in it.

### 4.8 Effort [R]

4 (without WorkLog): rename commit about 45 min; cuts about 1 h; move, forwards and test split about 1.5 h; **about 3–3.5 h**. 4b (WorkLog): **about 1.5 h**.

#### 4b: WorkLog [C]

Move `worklog.go` and WorkLog's methods of `worklogread.go` (`Now`, `laneOf`, `Done`, `rowsOf`, `Watch`, `changed`, `fire`, and the funcs `whereOf`, `workOrder`). `WorkService`, `NewWorkService` and its methods stay in app (e.g. a new `workservice.go`), so **no binding changes**. Cuts: `queueRoles` (describeline.go, used by `WorkLog.Now` and describe) → move to job as an exported var. `keyed` → conv (pre-step). Exports needed (staying prod users): `workTask` fields `lane` (8 uses), `kind` (3), `role`, `model`, `asked` (3); `workTask` keyed literals at backlogjob.go:72 and describework.go:23; `workOut` (6); `done` (4); `failedFor` (5); `laneFile` (1). `WorkLog.changed` is called from worklog.go (moves with it).

---

## Step 5: `internal/app/apptest`

### Helpers [C] (files = test files using it; uses = sites)

| Helper | Declared in | Files | Uses | Note |
|---|---|---|---|---|
| `tctx` | actors_test.go | 116 | 949 | `var` |
| `must` | identity_test.go | 92 | 1,365 | |
| `aRun` | identity_test.go | 45 | 83 | **not in the ADR's list**; add it |
| `reason` | browse_test.go | 42 | 84 | |
| `events` (+`add`, `count`, `last`) | watches_test.go | 29 | 35 / 30 / 41 / 23 | methods must be exported (`Add`, `Count`, `Last`); `events{}` keyed zero literals in 27 places work through an alias |
| `eventually` | watches_test.go | 23 | 56 | |
| `code` | browse_test.go | 21 | 17 | **not in the ADR's list**; add it |
| `free` | actors_test.go | 14 | 16 | optional |
| `exists` | actors_test.go | 7 | 12 | optional |

Direct reads of `events.got`/`events.mu` [C]: hub_test.go:16–19 (`idEvents`), revs_test.go:17–20, walks_test.go:32, sequence_test.go:58, undo_test.go:279. Add a method first (e.g. `Of(name) []any` under the lock) and switch these users to it.

Forwards (in an app test file, e.g. `forwards_test.go`): `var tctx = apptest.Ctx`, `var must = apptest.Must`, `type events = apptest.Events`, and so on. Then no test file changes that day.

Limits [C/R]:
- `apptest` imports job, scans, counts and base (ADR). A test **inside** those packages (`package job`, ...) that imports apptest is an import cycle, so their internal tests keep local helpers (`event/helpers_test.go` style). Only an external `package base_test` may use apptest.
- `idEvents` cannot be kept once. `event/hub_test.go` has its own on `recorder`, and event cannot import apptest. The app's copy becomes an `apptest.Events` method or stays in hub_test.go.
- `newCore` (browse_test.go, 49 files) builds a `*Core` and cannot go to apptest. "A base on the in-memory library" can only come after step 7.

depguard [R]: in `test-support`, add `- "!**/internal/app/apptest/**"` to `files`, and to `deny`:

```yaml
            - pkg: reflib/internal/app/apptest
              desc: "Test support, the helpers the tests of internal/app share: only a _test file imports it."
```

Optional rule that keeps apptest from importing the assembly or features:

```yaml
        app-test:
          files:
            - "**/internal/app/apptest/**"
          deny:
            - pkg: reflib/internal/app$
              desc: "apptest builds on the leaves, the jobs and the base, never the assembly (ADR 0069)."
            - pkg: reflib/internal/app/feature
              desc: "apptest names no feature (ADR 0069)."
```

The lint exclusions for shared test code (`funlen`, `goconst`, `forbidigo` on `libtest|thumbtest|...`) do not cover apptest. Add `app/apptest` to those path regexes if its helpers need them [R].

Effort: **about 1 h**.

---

## Step 6a: `internal/app/scans`

### Files [C]

`scans.go` (256), `watches.go` (157), `openwatch.go` (152), and `Scans`' methods in `jobhooks.go` (`lineStarts`, `lineFound`, `watchAdded`, `watchingLocked`; only scans calls them). That is 565 lines plus about 40. `listed` is already in scans.go.

### Cuts [C]

**None in production.** The scans files use nothing of the staying side except job (`JobLine`, `Problems`) and event (`Emit`, `hooks`, `sequence`, `throttle`).

### Renames [C]

| old -> New | Uses outside | Dry-run |
|---|---|---|
| `newOpenWatch -> NewOpenWatch` | 1 (core.go) | 2 OK |
| `scanEvery -> ScanEvery` (const) | 1 (walks.go) + walks_test | 5 OK |
| `Scans.changed -> Changed` | 3 (identity.go 2, nav.go 1) | 10 OK |

Test-only reach-ins: `Scans.found` (hooks_test.go:54), `Scans.progress` and the field `stopped` (revs_test.go:72,74). Forwards: `type Scans`, `OpenWatch` aliases; `NewScans` (used by core.go and revs_test); `newOpenWatch`.

### Tests [C]

`watches_test.go`, `openwatch_test.go`, `watch_scale_test.go` (and `walks_test.go`, `rescan_test.go`, which are browse's) all build a `Core` (`newCore`, `NewNavService`, `NewSettingsService`, `Core.Scans`, ...), so **they stay in `internal/app`**. watches_test.go also hosts `events`/`eventually` until step 5 moves them. Scans gets no test files unless new unit tests are written.

Effort: **about 1 h**.

## Step 6b: `internal/app/counts`

### Files [C]

`counts.go` (320), `countheld.go` (223), `countsview.go` (79), `countsreview.go` (79): 701 lines, plus `counts_test.go` (472).

### Cuts [C] (exactly these; nothing else)

| Name | Where | Cut |
|---|---|---|
| `waitingNames(ctx, lib)` | census.go:329 (reads `settingWaiting`, census's key) | hand it over: `Counts.Waiting func(ctx) (int, error)` set by Core, or move `settingWaiting` + the func into counts and let census write the key through it |
| `siteCounts([]c.SiteCount)` | sourceapi.go:44 | move into counts (exported `SiteCounts`; it uses `sites.All()` and `keyed`). sourceapi.go calls it through a forward. Needs `keyed` in conv (pre-step) |
| `Counts.emit`, `Counts.hidden` | set in core.go:337,359 | rename `emit -> Emit` (4 lines OK), `hidden -> Hidden` (6 lines OK) |

Exports from the staying side [C]: `Counts`, `NewCounts`, `Counts.Answered`, `Sites`, `TagUses`, `Review`, `SendReview`, `InView`, `Suggested` are already exported. `jobCounts` → job kind (step 4 forward).

### Tests [C]

`counts_test.go` moves (heavy on internals: `tick` ×19, `countsSettle` ×10, `mu`, `clock`, `seq`, `review.want`, `one{}`, `wallClock{}`). It needs local `tctx`, `must`, `events`, `eventually` and `returnsWithin` (lifetime_test.go). It cannot import apptest (cycle). Two parts stay in app:
- **`reviewNow`** (declared in counts_test.go:26, used by merge_done_test.go and tagidentity_test.go) reads `Counts.mu`, `review.want(one{})`, `seq` and `run()`. It needs an exported way in (e.g. a `Counts.Settled()`/recount-now method), or those two tests ask through `ReviewService.Counts`.
- Any test using `Core.Counts` and `NewReviewService` (5 uses).

Fix the flaky `TestTagsInViewAreHeldForTheViewsReadLast` first (plan, block 2).

Effort: **about 1.5–2 h**.

---

## Step 7: `base`, the fields

### Core's fields by user cluster [C] (`fields.go`; prod uses / clusters)

| Field | Uses | Clusters outside base | Verdict |
|---|---|---|---|
| `Lib` | 586 | 23 | Base |
| `Files` | 79 | 11 | Base |
| `Plat` | 17 | 7 | Base |
| `Run` | 16 | 7 (and `actors.go`) | **Base, missing from the ADR** (`owner`, `browsing` need it) |
| `Scan` | 19 | 5 | Base |
| `DataDir` | 44 | 7 | Base |
| `StepLine` | 2 | base only (markStep) | Base |
| `PickFile` | 2 | base (filedialog) | Base, **rename the method `pickFile` → `ChooseFile`** (clash when promoted) |
| `Pick` | 6 | surfaces, datafolder, outside | Base (2 features) |
| `Version` | 3 | surfaces, exchanges, metafiles | Base (2 features) |
| `Clip` | 4 | surfaces, browse | stays on Core / handed to browse (1 feature) |
| `emit` | 12 | 10 | Base (`Emit`, rename 14 lines OK) |
| `undo`, `views`, `colls` (`changeEvent`) | 10, 5, 5 | browse, duplicates, exchanges, folderimport, undo | **Base, missing from the ADR** (`asStep`/`fileStep`/`notUndoable` use `undo`). Renames to `Undo`/`Views`/`Colls`: 11/6/6 lines OK |
| `life` (`group`) | 8 | browse, datafolder, exchanges, folderimport, lookalikes, thumbwork | **Base, missing from the ADR** (`Life`, 18 lines OK) |
| `Vectors` | 38 | faces, datafolder, lookalikes, outside, sequencing, thumbwork | **Base, missing from the ADR** |
| `Transfers` | 14 | browse, folderimport, undo, window | Base candidate (4 features, `*transfer.Engine`) |
| `Held` | 11 | lookalikes, outside | handed (2) |
| `Runner`, `Jobs` | 30, 24 | many | Base |
| `Scans` | 22 | browse, exchanges, folderimport, origins, sequencing, thumbwork | Base |
| `Counts` | 13 | origins (+ centre) | Base (ADR step 15 needs `Counts.Sites`) |
| `Problems` | 4 | surfaces only (via core.go wiring) | harmless in Base; not needed |
| `Work` | 8 | roles, the WorkService, core.go | **not Base**: stays on Core (see 4b) |
| `Sent` | 3 | updates, privacy (surface) | **not Base**: goes with updates (step 10) |
| `TagsChanged` | 18 | review, tags, duplicates, exchanges, folderimport, undo | Base |
| `SourcesChanged` | 5 | duplicates, origins, undo | Base |
| `SequencesChanged` | 5 | sequencing, undo | Base |
| `ThumbsReady` | 3 | core.go only | stays on Core (hands it to Thumbs) |
| `Described` | 3 | describe, roles (centre) | stays on Core |
| `embedded` | 4 | roles, lookalikes, sequencing | Base (`Embedded`, 6 lines OK) |
| `rolesChanged` | 4 | roles, lookalikes | Base or handed (`RolesChanged`, 5 lines OK) |
| `textsRead`, `facesRead` | 2, 2 | centre only | stay on Core |
| `Folder`, `folderMu` | 3, 4 | datafolder | datafolder feature |
| `Thumbs`, `Backlog`, `Governor`, `Models`, `Merge`, `Integrity`, ... | | feature types | **cannot be Base fields** (Base names no feature's type); hand funcs |

### Literals [C]

Nine `&Core{...}` in tests, plus `NewCore` (core.go:332).
- These set base fields and must become `&Core{Base: &base.Base{...}}`: cleanup_test.go:271 (`Lib`), copies_test.go:81 (`Lib`), vecsweep_test.go:101 (`Lib`, `Files`, `Run`, `Vectors`).
- These set no base field: copies_test.go:126, 141, 159, 176 (`Copies`), stops_test.go:113 (`RestartWorker`), stops_test.go:120 (`&Core{}`). They compile, but **`Base` is a nil pointer, so any read of `k.Lib` (and the like) now panics** where before it read a nil interface. Run those tests or give them `&base.Base{}`.

Root package: 18 assignments to Core fields (`shell.go`: `Clip`, `Pick`, `PickFile`, `Version`, `DataDir`, `StepLine`; `cmd/measure/harness.go`: `DataDir`) keep working through promotion once `NewCore` makes the Base [R].

depguard (step 7) [R]:

```yaml
        # The base of internal/app (ADR 0069 §2, §4): what every feature is
        # given. It names no feature's type and never imports the assembly.
        app-base:
          files:
            - "**/internal/app/base/**"
          deny:
            - pkg: reflib/internal/app$
              desc: "The base does not import the assembly (ADR 0069)."
            - pkg: reflib/internal/app/feature
              desc: "The base names no feature (ADR 0069): what it needs of one is handed to it as a func."
```

Effort: **about 1.5–2 h**.

---

## Steps 8 and 9: `base`, the helpers

### Recommended file lists [C]

- **Step 8:** `steps.go` **minus** `tagArg`, `tagStep` (centre) and `notUndoable` (→ missing.go, origins); `actors.go`; `filedialog.go`; `scratch.go` (whole, see the verdicts). **Not** `convert.go` or `page.go` (→ conv in the pre-step; `names` → library.go) and **not** `sentlist.go` (→ updates, step 10).
- **Step 9:**
  - `delete.go` **minus** `LibraryService.Delete` (browse's service), **plus** `Core.deleteAllowed` (duplicates.go) and `keyAllowDelete` (settings.go);
  - from core.go: `ms`, `shownByWebview`, `fileRow`, `animMs`, `dir`, `file`, `showsHidden`;
  - from library.go: `rows`, `rowsWith`, `rowFiles`, `withFailures`, `withTags`;
  - `withSequences` (sequenceapi.go); `put` (settings.go); `embedder` (lookalike.go); `vocabulary` (tagman.go);
  - the hook `mergeDue`.
- **Stay in `internal/app` (browse until step 25):** core.go's `filePath`, `dirNode`, `dirNodes`, `listedIDs`, `onFixedDrive`, `shown`, `childDirs`, `shownChildren`, `folderTiles`, `paths`, `ancestors`. **datafolder:** `folder`, `changeFolder`. **assembly:** `holds`, `NewCore`, `Use…`.

### What crosses with this list [C] (`step89.out`)

- Staying names used: `keyed` (→ conv), the Core fields `DataDir`, `Files`, `Lib`, `PickFile`, `Plat`, `Run`, `Scan`, `StepLine`, `undo` (→ Base, step 7), `Core.exportFolder` (exportapi.go; hand it over as `Base.ExportFolder func(ctx) string`), `Thumbs.Version` (hand it over as `Base.ThumbVersion func() ...`). That is everything.
- Leaf forwards used (`errFileUnknown`, `errFolderUnknown`, `errNotBuilt`, `errAuditUnwritten`, `fail`, `storeError`, `withDetail`, `readSetting`, `writeSetting`) become `apierr.*`/`setting.*` in base.

### Renames (exports; all dry-ran OK) [C]

| old -> New | Lines | | old -> New | Lines |
|---|---|---|---|---|
| `Core.owner -> Owner` | 27 | | `Core.put -> Put` | 40 |
| `Core.browse -> Browse` | 20 | | `Core.vocabulary -> Vocabulary` | 26 |
| `Core.browsing -> Browsing` | 11 | | `Core.embedder -> Embedder` | 12 |
| `Core.markStep -> MarkStep` | 5 | | `Core.rows -> Rows` | 11 |
| `sameActor -> SameActor` | 5 | | `rowsWith -> RowsWith` | 5 |
| `stepOf -> StepOf` | 37 | | `rowFiles -> RowFiles` | 6 |
| `asStep -> AsStep` | 13 | | `Core.fileRow -> FileRow` | 5 |
| `Core.inStep -> InStep` | 37 | | `Core.dir -> Dir` | 18 |
| `Core.fileStep -> FileStep` | 8 | | `Core.file -> File` | 11 |
| `ms -> Ms` | 38 | | `Core.showsHidden -> ShowsHidden` | 25 |
| `doomed -> Doomed` (+ fields `id`, `path` → `ID`, `Path`: 1 + 5 uses) | 12 | | `Core.pickFile -> ChooseFile` | 7 |
| `Core.unchanged -> Unchanged` | 5 | | `Core.documentsFolder -> DocumentsFolder` | 4 |
| `Core.recycle -> Recycle` | 7 | | `dialogList/Export/Image`, `imagePattern` | 8/5/2/3 |
| `Core.gone -> Gone` | 3 | | `Core.scratchDir/newScratch/newPasted` | 5/3/3 |
| `trashError -> TrashError` | 8 | | `dropScratch/copyScratch/dropPasted` | 3/3/4 |
| `errDeleteOff -> ErrDeleteOff` | 6 | | `writeStandIn/dropStandIn/dropStandIns` | 3/5/4 |
| `Core.deleteAllowed -> DeleteAllowed` | 9 | | `keyAllowDelete -> KeyAllowDelete` | 11 |

None of the new names collides with any of Core's 529 methods [C]. `asStep` and `rowsWith` are generic functions taking `*Core`. In base they take `*base.Base`, and app keeps one-line wrapper functions (`func asStep[T any](ctx, k *Core, ...) { return base.AsStep(ctx, k.Base, ...) }`) so the 13 and 5 call sites do not change.

Tests [C]: `filedialog_test.go` and `delete_test.go` use `newCore` and the services, so they **stay** in app. `page_test.go` → conv (it also uses `reviewPage`/`reviewPageMax`; split those out). `sentlist_test.go` goes with SentList. `uninstall_test.go:54,57`, `outside_test.go:135`, `ownfolders_test.go`, `standins_test.go` use `scratchPattern`, `pastedPattern`, `standInsFolder`: keep forward consts in app (`standInsFolder` is `datafiles.StandInsFolder` already). `standins_test.go` uses `Core.file` (→ `File`). `filelog_test.go` uses `trashError`.

Source scans [R]: `reasons_test.go` `refuses` matches lowercase `err*` idents and `apierr.` selectors. An exported base constructor named `Err…` that **takes a reason argument** would be missed. `ErrDeleteOff` takes none (its reason is inside an `apierr.New`, which is counted), so nothing is lost today. Extending `refuses` to the `Err` prefix is cheap insurance. `ownSourcesAtLeast` (200) still holds.

Lint [C]: in the `forbidigo` exclusion, `^internal/app/(...|scratch|...)\.go$` must drop `scratch` and gain `^internal/app/base/scratch\.go$`. No other step 4–9 file is in that list. Docs: `docs/adr/0033` (4× `internal/app/delete.go`), `docs/adr/0050:178` and `docs/phase4e-spike.md:151` (`scratch.go`), `docs/adr/0051:94,144` (`counts.go`, `countsview.go`, for step 6), `design/canvas/project/UiSentRequests.dc.html:105` (`internal/app/sentlist.go`, step 10), `AGENTS.md:118` (`internal/app/convert.go`, in the "be generic" rule; it becomes conv) and `AGENTS.md:59` (`scratch.go`).

Effort [R]: step 8 **about 2 h**, step 9 **about 2.5 h** (the handed funcs, the `mergeDue` hook, splitting delete.go).

---

## Base helper verdicts

Users are production uses by cluster: features are the packages to come, C: = centre (stays in `internal/app`), S: = surfaces (stay), base = the files moving to base. Deps are what the helper reads besides itself [C]. "Verdict" is [R], applying the ADR's rule (3+ features, depends only on base things).

| Helper | Defined in | Used by (prod) | Deps | Verdict | Reason |
|---|---|---|---|---|---|
| `owner` | actors.go | 7 features (browse, datafolder, duplicates, exchanges, folderimport, outside, undo) + S | `Run` | **base** | 25 uses |
| `browse` (method) | actors.go | 5 features (browse, exchanges, metafiles, origins, outside) + S | `owner` | **base** | |
| `browsing` | actors.go | browse, thumbwork + S + filedialog | `Run` | **base** | filedialog's `isFolder` (base) needs it |
| `sameActor` | actors.go | browse, thumbwork | none | base (keep actors.go whole) | 2 features; 6 lines, no deps |
| `markStep` | actors.go | duplicates, undo + fileStep | `StepLine` | **base** | fileStep (base) needs it |
| `stepOf` | steps.go | 8 features + C | none | **base** | |
| `byWhom`, `StepBy*` | steps.go | asStep; tests of surfaces | none | **base** | |
| `asStep` | steps.go | browse, sequencing + C:review, C:tags + inStep | `Lib`, `undo`, `byWhom` | **base** (with wrapper) | inStep needs it |
| `inStep` | steps.go | 5 features + C | `asStep` | **base** | 35 uses |
| `fileStep` | steps.go | browse, metafiles + delete.go | `Lib`, `undo`, `markStep` | **base** | delete.go (base) needs it |
| `tagArg`, `tagStep` | steps.go | **C:tags, C:review only** | `vocabulary`, `stepOf` | **stay in app (centre)** | no feature uses them; the ADR's "tagStep pulls vocabulary" is moot |
| `notUndoable` | steps.go | **origins only** (missing.go) | `Lib`, `undo` | **origins** | 1 user |
| `names` | convert.go | **browse only** (library.go) | none | **browse** (or conv) | 1 user |
| `keyed` | convert.go | 6 features incl. **job** + C + S | none | **internal/conv** | job and counts (below base) need it |
| `pageLimit` | page.go | 5 features incl. **job** + C | none | **internal/conv** | jobboard.go needs it |
| `pageOf` | page.go | duplicates, lookalikes, sequencing + C | none | **internal/conv** (= `conv.Window`) | identical for limit ≥ 0, which `pageLimit` guarantees |
| `ms` | core.go | 9 features + C + S | none | base (or conv) | 40 uses; pure |
| `fileRow` (+`animMs`, `shownByWebview`) | core.go | browse + rows | **`Thumbs.Version` (thumbwork)** | **base, split** | goes with `rows`; thumbnail version handed as a func |
| `dir` | core.go | browse, folderimport, undo | `Lib` | **base** | 16 uses |
| `file` | core.go | browse, metafiles, origins | `Lib` | **base** | |
| `filePath` | core.go | **browse only** | `Lib` | **browse** | ADR put it in base |
| `dirNode`, `dirNodes`, `listedIDs`, `onFixedDrive`, `shown` | core.go | **browse only** | `Lib`, `Plat`, `showsHidden` | **browse** | ADR put `dirNodes` in base |
| `childDirs`, `shownChildren`, `folderTiles`, `ancestors` | core.go | browse (+ S:commandline for shownChildren) | `Lib` | **browse** | surfaces reach browse from the assembly |
| `paths` | core.go | **browse only** (library.go) | `Lib` | **browse** | ADR put it in base |
| `showsHidden` | core.go | 5 features + C + S | `Scan` | **base** | 23 uses |
| `folder`, `changeFolder` | core.go | **datafolder only** | `Folder`, `folderMu`, `DataFolder` | **datafolder** | |
| `holds` | core.go | core.go only | `Backlog`, `Governor` | **assembly (Core)** | |
| `rows` | library.go | browse, duplicates, lookalikes, sequencing + C:faces | `fileRow`, `withFailures`, `withTags`, `withSequences` | **base** | the three `with*` need only `Lib`: move them along rather than handing them over |
| `withFailures`, `withTags` | library.go | rows only | `Lib`, `rowFiles` | **base** (with rows) | ADR said "funcs"; not needed |
| `withSequences` | sequenceapi.go | rows only | `Lib`, `rowFiles` | **base** (with rows) or handed | needs only `Lib`; handing is optional |
| `rowsWith` | library.go | lookalikes, palettes + C:tags | `rows` | **base** (with wrapper) | |
| `rowFiles` | library.go | browse, sequencing + C:faces | none | **base** | rows needs it |
| `put` | settings.go | 7 features + C + S | `Lib` | **base** | 38 uses |
| `embedder` | lookalike.go | lookalikes, metafiles, sequencing + C + S | `Lib` | **base** | |
| `vocabulary` | tagman.go | browse, metafiles + C (6) + S | `Lib`, `keyed` | base | 2 features only, but needs only `Lib`; cheaper than handing it to two |
| `vocabularyChanged` | review.go | **undo only** outside the centre | `Merge`, `tagError` (centre) | **stay in centre; hand a func to undo (step 18)** | not a base hook |
| `mergeDue` | merge.go | origins, undo + C | `Merge.Kick` | **base hook/func** | as the ADR says |
| `FileDialog`, `pickFile`, `dialogList`, `dialogExport`, `keyDialogFolders`, `dialogFolder`, `isFolder`, `rememberDialogFolder` | filedialog.go | exchanges, folderimport, outside | `PickFile`, `Lib`, `Files`, `browsing`, **`exportFolder` (exchanges)** | **base, split** | hand over `exportFolder`; rename `pickFile` → `ChooseFile` (clash with the field) |
| `documentsFolder` | filedialog.go | exchanges + dialogFolder | `Plat` | **base** | |
| `dialogImage`, `imagePattern` | filedialog.go | outside only | none | base (with the file) | constants; moving them to outside is optional |
| `doomed`, `unchanged`, `recycle`, `trashError` | delete.go | duplicates, metafiles, undo | `Lib`, `Files`, `differs`, `gone` | **base** | |
| `gone` | delete.go | metafiles + recycle | `Files` | **base** | |
| `differs`, `deleteStep` | delete.go | delete.go only | `Files`; `fileStep`, `keyed` | **base** | |
| `errDeleteOff` | delete.go | browse, duplicates | apierr | **base** | |
| `LibraryService.Delete` | delete.go | (service) | `deleteAllowed`, ... | **browse (stays with LibraryService)** | a method of browse's service |
| `deleteAllowed` (+ `keyAllowDelete`) | duplicates.go (+ settings.go) | duplicates, metafiles, undo + delete.go | `Lib`, `readSetting` | **base, not listed by the ADR** | delete.go needs it |
| `SentList`, `NewSentList`, `Record`, `Since`, `keptSent`, `requestHost` | sentlist.go | **updates only** + S:privacy | **`keyUpdateSent` (updates.go)** | **updates (step 10)**, not base | 1 feature; its setting key is updates' |
| `scratchDir`, `scratchPattern`, `pastedPattern`, `DropStaleScratch`, `dropStale` | scratch.go | thumbwork, shell, tests | `DataDir` | **base** | |
| `newScratch`, `dropScratch`, `copyScratch` | scratch.go | exchanges only | `scratchDir` | base (keep scratch.go whole) | each has 1 feature, but scratch.go is the one file allowed `os.Remove` for scratch files (forbidigo list); splitting spreads that allowance |
| `newPasted`, `dropPasted` | scratch.go | outside only | `scratchDir` | base (same reason) | |
| `standInsFolder`, `writeStandIn`, `dropStandIn(s)` | scratch.go | thumbwork only | none | base (same reason) | |

Count [C]: 40 groups checked. **About 24 belong in base**, 3 go to conv, 11 core.go methods to browse, 2 to datafolder, 1 to origins, 1 to browse (`names`), `tagStep`/`tagArg` stay in the centre, SentList to updates, `holds` to the assembly. Two helpers need a func handed (`Thumbs.Version`, `exportFolder`), one becomes a hook (`mergeDue`), and one is handed only to undo (`vocabularyChanged`).

---

## Order and blockers [R, from the above]

| # | Step | Depends on | Effort | Note |
|---|---|---|---|---|
| 3½ | **conv:** `keyed`, `names`?, `pageLimit` → `conv.Limit`, `pageOf` → `conv.Window` | none | 0.5 h | unblocks 4, 4b and 6b; removes 3 names from base |
| 4 | job without WorkLog | 3½ | 3–3.5 h | renames commit first, merged at once |
| 4b | WorkLog → job | 4 | 1.5 h | before step 24; no bindings change (WorkService stays) |
| 5 | apptest | none (can run beside 4) | 1 h | first switch the `events.got`/`mu` readers to a method |
| 6a | scans | 4 | 1 h | tests stay in app |
| 6b | counts | 4, 3½ | 1.5–2 h | `reviewNow` needs an exported way in; flaky test fixed first |
| 7 | Base fields | 4, 6 | 1.5–2 h | add `Run`, `Undo`/`Views`/`Colls`, `Life`, `Vectors`; `PickFile` clash; nil-Base literals |
| 8 | steps, actors, filedialog, scratch | 7 | 2 h | not convert/page (conv), not sentlist (updates) |
| 9 | delete, rows, put, embedder, vocabulary, the few core.go reads | 8 | 2.5 h | most of core.go is browse's, not base |

The ADR's order holds, with the conv pre-step added and step 4 split. Nothing found forces steps 4–9 into a different order.
