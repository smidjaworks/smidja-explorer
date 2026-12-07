# ADR 0069, steps 10 to 25: the loosen-and-move inventory

Read-only analysis of `main` at `029c41ca` (2026-12-06), in a throwaway detached worktree. Nothing in the main checkout was changed.

**Computed** means read off `go/types` (`golang.org/x/tools/go/packages`, every `types.Info.Uses` of a package-level name, method or struct field of `package app` used in a file other than its declaring file, each (user file, name) pair once; tests loaded separately). **Inferred** means my reading of the code and the ADR on top of that.

Tools (in [`_tools/`](_tools/README.md); outputs not kept, rerun to get them): `edges/` dumps the uses (`edges.tsv`: 7,271 rows for the product code, `edges_tests.tsv`: 14,756 with the tests; column 6 is the enclosing top-level declaration of the use); `an/` groups them by `groups.tsv` (file to step) and `overrides.tsv` (names moved by name: the `Core` fields whose type is a feature's, `jobhooks.go` by receiver, the rule types of `pauses.go`, and what steps 4 to 9 put in the base: `rows`, `rowsWith`, `rowFiles`, `put`, `embedder`, `vocabulary`, `mergeDue`, `vocabularyChanged`). Run `an.exe edges.tsv <group>` for one step, `matrix`, `corefields`, `tests:<group>`, `testfiles:<group>`. Raw per-step output is in `rep/`.

Grouping assumed (computed from the file lists, then by hand): the leaves and `forwards.go`; `job` (the 11 files of ADR §3 plus `jobhooks.go`'s `nextIn`, `checked`, `JobBoard.*`); `scans`; `counts`; `base` (`core.go`, `steps.go`, `actors.go`, `convert.go`, `page.go`, `scratch.go`, `sentlist.go`, `filedialog.go`, `delete.go` and the names above); the features by the ADR's table; the surfaces (`app`, `settings`, `itemorder`, `jobs`, `pauses`, `ownerpause`, `workagain`, `worklogread`, `jobfailures`, `assistant*`, `commandline*`, `shapes`, `privacy`, `about`, `routes`, `trayapi`, `filedrag`); the centre (tags 11 files, review 7, classifier 6, faces 5, roles 5, describe 26). `NewCore`, the `Core` struct and every `Core.Use…` setter count as the assembly, which stays.

## Summary

1. **Three services are spread over several features and cannot move with any one of them** (computed: methods by file). `LibraryService` has methods in `library.go`, `search.go` (browse), `duplicates*.go` (10, duplicates), `identity.go`, `missing.go` (5, origins), `metadata.go` (1), `delete.go` (1, base). `SettingsService` has 18 exported methods in feature files: `limits.go` 3 (governor), `recentcolours.go` 1 (palettes), `copiesapi.go` 6 (datafolder), `cleanupsched.go` 2 and `tilesize.go` 1 (thumbwork), `exclusions.go` 5 (browse). `AppService` has 8 in `datafolder.go`, `integrity.go`, `movedata.go`. Also `LookalikeService.FindSimilarFace` is in `facesapi.go` (centre) and `FileOpsService` has 3 methods in `copyup.go` (filed under folder import). Go methods cannot leave their type's package, and no service may be renamed: so in each of steps 11, 14, 15, 17, 19, 22, 23, 24, 25 the service methods stay in `internal/app` as thin surface methods over the feature's exported methods (the file is split), and `LibraryService` is best kept in `internal/app` for good as a surface (recommendation, inferred). The ADR's §6 does not mention this.
2. **`metadata.go` is not the metadata files' (step 22)**: it is the viewer's metadata panel and the photo's place (ADR 0067), `LibraryService.FileMetadata`, using the roles and describe. It stays with `LibraryService`. Without it step 22 has 13 ties to cut, not 19.
3. **`startup` and `datafolder` need each other in 33 names** (startup uses 19 of datafolder, datafolder 14 of startup's `Session`): by the ADR's own rule they are one package. Proposed: one package, `datafolder` (or `startup`), in one step.
4. **New files on `main`** (inferred from their ties): `animsweep.go` and `ownerpause.go` (Backlog's methods and `OwnerPause`) go with thumbwork, step 24; `identity.go` with origins, step 15 (its `LibraryService` methods stay); `media.go` with browse, step 25 (its `TagService` method stays in the centre); `itemorder.go`, `tagdisplay.go` stay (settings, tags). **The faces files are centre**: `facematch.go`, `faceretire.go`, `facesapi.go`, `facescoring.go`, `facetaken.go` (match by face: 9 names of the classifier, 6 of describe, 4 of tags), `describefaces.go` (describe: 37 uses of `describe.go`), `tagfaces.go` (`TagService`). The photo location is in `metadata.go` (stays) and `assistantfile.go` (surface).
5. **The plan's rounds have four in-round ties** (computed): b (14 uses 13's `scopeQuery`, `scopedLimit`), d (18 and 19 use 4 names of each other), e (22 uses 4 of 21: the exchange's run slot), f (23 uses thumbwork's `hashFile`). Corrected rounds, with no tie and no adjacent assembly line inside a round: **a 10, 11, 12; b 13, 15, 17; c 16, 18, 24; d 14, 19, 21; e 20, 22, 23; f 25** (six rounds instead of seven; providers before users wherever the order allows).
6. **Shared lines every round would hit** (computed by grep): `.golangci.yml` line 299 names files of steps 10, 12, 17, 21 (`updatefile`, `windowplace`, `logfile|datafolder|movedata|session|startcheck|storagefiles`, `lastexport|importrest`); rewrite it once to `^internal/app/(.+/)?(…)\.go$` before round a. `writeReplace` is cut in step 10 but also used by 12, 17, 21 and the classifier: put it in the base in step 8 or 9. `AGENTS.md`'s one `internal/app` row is edited by every step.
7. **Steps 10, 11, 12, 14 are small enough for one merge** (1 to 2 ties each). **Step 13 is not small**: 20 `Core` methods, about 10 names into the base and `apierr`, `FindSimilarFace` brought in from `facesapi.go` with a handed `faceModels`, 2 UI import lines and `cmd/modelrig`; do it as two merges, or land "the reads by likeness to the base" first as its own commit merged before round b.
8. **Tests are the hidden cost** (computed): of the 71 test files of steps 10 to 25, 12 (14 with startup and datafolder as one package) use only their own feature, the leaves, the base and `apptest`; 59 (57) reach across, mostly for `SettingsService` (setup through `AddLibraryDir`), `NewThumbs`/the backlog rig, `UndoService`, `LibraryService`/`NavService` and browse's `transferRig`. `apptest` needs more than the ADR's five: `newCore` and `aRun` (in 17 and 20 groups), `opened`/`openRoot`, `allowDelete`, `free`, `exists`, `code`, `wantReason`, `lineIn`.
9. **Base needs more than §2 lists** (computed: `Core` fields used by 3 or more groups that are no feature's type): `Run`, `Vectors`, `Held`, `Texts`, `Transfers`, `life`, `undo`, `views`, `colls`, `emit`, `Gate` (window and app), and helpers used by 3 or more clusters needing only the base: `writeReplace`, `deleteAllowed` (already needed by `delete.go` in step 9), `newPlaces`, `pathOf`, `awayIn`, `probedExts`, the likeness reads; `errStepUnknown`, `errEmbedderNotInUse`, `errNotEmbedded`, `logError` to `apierr`; `retryReason`, `progressEvery` with the backlog's constants into `job` (step 4).
10. **After step 25** about 21,300 lines in about 92 files stay in `internal/app` (inferred): surfaces about 4,190 lines in 23 files, centre 15,600 in 60, the assembly (about 600), and the service methods split back from the features (about 900). The centre has 153 directed name-ties among its six parts; 12 of its 15 pairs tie both ways (computed). A first read: it stays one package.

## Dependency table between features

Computed: distinct names in the product code that the row's files use of the column's (after steps 4 to 9 as assumed). `17` is `startup` and `datafolder` together. A cell marked `*` disappears if the names go to the base or `apierr` as proposed in that step's section.

| uses ↓ / of → | 13 | 14 | 15 | 16 | 17 | 18 | 19 | 20 | 21 | 22 | 23 | 24 | 25 |
|---|---|---|---|---|---|---|---|---|---|---|---|---|---|
| 10 updates | | | | | 1* | | | | | | | | |
| 11 governor | | | | | | | | | | | | | |
| 12 window | | | | | 1* | | | | | | | | |
| 13 lookalikes | | | | | | 1* | 1 | | | | | | |
| 14 palettes | 2* | | | | | | | | | | | 1* | |
| 15 origins | | | | | | | | | | | | 2 | 2† |
| 16 sequencing | | | 2* | | | | 1* | | | | | | |
| 17 startup+datafolder | | | | | | | 1 | | | | | 8 | |
| 18 undo | 1 | | | | | | 4 | | | 2 | | | 6 |
| 19 duplicates | | | 8 | | | 4 | | | | | | | 2† |
| 20 outside | 4* | | | | | | | | | | | 3 | 4 |
| 21 exchanges | | | | | 9 | | | | | | | 5 | 1 |
| 22 metafiles | | | | 1* | | 3 | 1* | | 4 | | | | 0‡ |
| 23 folderimport | | | 2 | | | 1* | | | 5 | | | 1* | 6 |
| 24 thumbwork | | 2 | | | | | | | | | | | 1* |
| 25 browse | | | | | | | | 6 | 1 | | 5 | 3 | |

† `LibraryService` methods in that feature's files: gone when they stay in `internal/app`. ‡ 3 with `metadata.go`, 0 without.

Pairs that tie both ways: 17 and 21 none (21 uses 17 only); **18 and 19** (4 and 4); **23 and 25** (6 and 5); **20 and 25** (4 and 6); **24 and 25** (1 and 3; 1 after `awayIn` goes to the base); **14 and 24** (1 and 2; one way after `probedExts` goes to the base). No pair is as tight as startup and datafolder; 18 with 19 shrinks to one way if undo's turning helpers go to the base (step 18).

Features and the centre (computed, product code): the features use the centre in 13 (roles 2), 15 (roles 1), 18 (classifier 1, describe 2, faces 2, roles 2, tags 3), 19 (review 1), 20 (classifier 3, roles 2), 21 (review 2), 22 (describe 3), 23 (tags 11), 24 (describe 6, roles 3), 25 (describe 1, tags 4). Each is a func handed at the assembly or a hook.

## The rounds

The plan's rounds, checked (computed ties; shell lines by grep):

| Round | Steps | Ties inside | Same or adjacent assembly lines |
|---|---|---|---|
| a | 10, 11, 12 | none | `writeReplace` cut by 10, used by 12; `.golangci.yml:299` edited by 10 and 12 |
| b | 13, 14, 16 | **14 uses 13** (`scopeQuery`, `scopedLimit`) | `shell.go` 375/376 (13, 16); 519/520 (14, 16) |
| c | 15, 17 | none | none |
| d | 18, 19, 20 | **18 and 19 use 4 names each of the other** | `shell.go` 511 (18) and none for 19; 518 (20) |
| e | 21, 22 | **22 uses 4 of 21** (`exchangeTurn`, `setExchange`, `startExchange`, `sourceLine`) | `.golangci.yml:299` (21) |
| f | 23, 24 | **23 uses 24's `hashFile`** | none |
| g | 25 | n/a | n/a |

`shell.go` lines each step edits (computed by grep): 10: 529; 11: 446, 455 to 457; 12: 433, 434 and `main.go` 137, 162, `tray.go`, `window.go`; 13: 375, 513; 14: 450, 519; 15: 447, 507; 16: 376, 520; 17: 200, 408 to 411, 419, 517, and `databases.go`, `startup.go`, `main.go` 114, 117, `assistants.go`, `gateway.go`; 18: 511, 515, `gateway.go`; 19: none (if `LibraryService` stays); 20: 518 (377 only if `UseOutside` changes); 21: 512, `databases.go`; 22: 521; 23: 516; 24: 195 to 202, 295 to 322, 446 and every `*app.Backlog`/`*app.Cleanup` in `shell.go`, `cmd/measure`; 25: 449, 500, 505, 506, 509, 510, `filedrop.go` (and 501 if `LibraryService` moves). Lines 505 to 521 are one block: two steps on adjacent lines meet a one-word conflict when the second merges `main`.

**Corrected rounds** (no tie and no adjacent line inside a round; a feature is loosened after the ones it takes from wherever possible, and hands from `package app` otherwise, which works because the assembly sets the func either way):

| Round | Steps | Why this way |
|---|---|---|
| (before a) | `.golangci.yml:299` made folder-blind; `writeReplace` into the base (step 8 or 9) | removes the only shared lines of round a |
| a | 10 `updates`, 11 `governor`, 12 `window` | unchanged |
| b | 13 `lookalikes`, 15 `origins`, 17 `startup`+`datafolder` | the three providers of later rounds; no tie among them |
| c | 16 `sequencing`, 18 `undo`, 24 `thumbwork` | 16 after 15, 18 after 13, 24 early since seven features take from it |
| d | 14 `palettes`, 19 `duplicates`, 21 `exchanges` | 14 after 13 and 24, 19 after 15 and 18, 21 after 17 and 24 |
| e | 20 `outside`, 22 `metafiles`, 23 `folderimport` | 22 after 16, 18, 19, 21; 23 after 15, 18, 21, 24; 20 after 13, 24 |
| f | 25 `browse` | last: it takes from 20, 21, 23, 24 |

Round c holds the largest step (24, about 3,700 lines and 12 test files); if that is too much beside 16 and 18, 24 can run alone between b and c without breaking any order above.

## Step 10, `updates`

Files (verified): `updatefile.go`, `updates.go`, `updatesdownload.go`, `updatesettings.go`, `updatesinstall.go`; 1,092 lines, 1 `Core` method. Test: `updates_test.go` (517 lines). Nothing new on `main` belongs here.

Service: `UpdatesService` (13 methods, all in `updatesinstall.go`). Binding `bindings/reflib/internal/app/updatesservice` to `…/app/feature/updates/updatesservice`: **1 import line**, `frontend/src/api/updates.ts`. Root: `shell.go:529` (`NewUpdatesService`), `updates.go` (`UpdatesConfig`, `InstalledCopy`). `.golangci.yml:299` names `updatefile`.

ADR's cuts first: right and complete (`writeReplace`). `keyUpdateSent` is read by `sentlist.go`, which is step 8's.

Ties, computed ("uses of" are cut in the loosen: a func set at the assembly, a hook, or a name moved to the base; "used by feature" are handed to that feature; "export only" become exported names or methods of the feature's struct, which `internal/app` may call):

- uses of feature F17b-datafolder (1): `writeReplace` (updatefile.go)
- used by base (steps 4 to 9 cut it): keyUpdateSent
- used by assembly (12), export only: `Core.Updates`, `NewUpdates`, `Updates`, `Updates.Load`, `UpdatesConfig`, `UpdatesConfig.Board`, `UpdatesConfig.Busy`, `UpdatesConfig.DataDir`, `UpdatesConfig.Plat`, `UpdatesConfig.Sent`, `UpdatesConfig.Store`, `updatesJob`

Tests, computed (per test file: the groups it reaches besides its own, the leaves, the base and `apptest`; `T:` is a test helper of that group):

- updates_test.go: 
- => 1 move cleanly, 0 reach across

Size: one merge. Effort about 1 to 1.5 h. The test needs only `newCore` and `reason` from `apptest`.

## Step 11, `governor`

Files (verified): `governor.go`, `governor_gpu.go`, `limits.go`, and from `pauses.go` the rule types `Pauses`, `DefaultPauses`, `BackgroundRules`, `DefaultBackgroundRules`, `ModeAuto`, `ModeScheduled`, `ModeManual` and `BackgroundRules`' methods (`equal`, `inHours`, `listed`; computed: only `governor.go` uses them besides `pauses.go`; `sound` is used only in `pauses.go` and stays there or is exported). 938 lines plus about 60 of `pauses.go`; 2 `Core` methods.

Service: none moves. But **`limits.go` holds 3 `SettingsService` methods** (`BackgroundLimits`, `SetBackgroundLimits`, `ResetBackgroundLimits`): they stay in `internal/app` (for example `settingslimits.go`) over the feature's exported `LoadLimits`/`PutLimits`. UI: **0 import lines**. Root: `shell.go` 446 (`*app.Governor` in `useBackground`'s signature; step 24 edits the same line), 455, 456; `cmd/modelrig/install.go` (`DefaultBackgroundRules`).

ADR's cuts first ("none"): **incomplete**. The `SettingsService` methods of `limits.go` must stay behind; `Core.loadLimits` and `Core.PutLimits` (used by `pauses.go`) become exported methods of the feature.

Ties, computed ("uses of" are cut in the loosen: a func set at the assembly, a hook, or a name moved to the base; "used by feature" are handed to that feature; "export only" become exported names or methods of the feature's struct, which `internal/app` may call):

- uses of stays surf (2): `SettingsService` (limits.go), `SettingsService.core` (limits.go)
- used by C-describe (4), export only: `Core.Governor`, `Governor.EndRunNow`, `Governor.MemoryOf`, `Governor.RunNowPastHolds`
- used by C-roles (2), export only: `Core.Governor`, `Governor.Allow`
- used by assembly (3), export only: `Core.Governor`, `Governor`, `Governor.CanLoad`
- used by surf (12), export only: `Core.Governor`, `Core.loadLimits`, `Governor.EndPause`, `Governor.EndRunNow`, `Governor.Fill`, `Governor.PauseFor`, `Governor.Reading`, `Governor.ResumeNow`, `Governor.RunNow`, `Governor.RunNowPastHolds`, `Governor.SetPauses`, `Governor.SetRules`

Tests, computed (per test file: the groups it reaches besides its own, the leaves, the base and `apptest`; `T:` is a test helper of that group):

- governor_heavy_test.go: surf
- governor_test.go: F24-thumbwork T:F24-thumbwork surf
- limits_test.go: T:F15-origins T:surf surf
- => 0 move cleanly, 3 reach across

Size: one merge. Effort about 1.5 h. None of its three tests can move as they are: they drive `JobService`, `SettingsService` and the backlog's test rig; they stay in `internal/app` and use exported names, or the governor gets a small test of its own.

## Step 12, `window`

Files (verified): `tray.go`, `lifetime.go`, `autostart.go`, `windowplace.go`; 584 lines, 14 `Core` methods. `trayapi.go` and `filedrag.go` are `AppService`'s and stay (right).

Service: none. UI: **0 import lines**. Root: `shell.go` 433, 434 (`TrayArg`, `Autostart`), `main.go` 137, 162, `tray.go` (`TrayView`), `window.go` (`WindowPlace`, `LoadWindowPlace`, `Area`). `.golangci.yml:299` names `windowplace`.

ADR's cuts first ("none"): **incomplete**. `writeReplace` (the same cut as step 10's), and `Core.Gate` and `Core.Transfers` must be in the base (they are not in §2's list). The 10 `Core` methods the surfaces call (`RequestQuit`, `answerClose`, `closingOut`, `putCloseAction`, `request`, `setStartWithSystem`, `setTray`, `takeRequests`, and `Lifetime.end`, `Lifetime.show`) become exported methods of the feature.

Ties, computed ("uses of" are cut in the loosen: a func set at the assembly, a hook, or a name moved to the base; "used by feature" are handed to that feature; "export only" become exported names or methods of the feature's struct, which `internal/app` may call):

- uses of feature F17b-datafolder (1): `writeReplace` (windowplace.go)
- used by assembly (3), export only: `Autostart`, `Lifetime`, `Tray`
- used by surf (14), export only: `Core.Lifetime`, `Core.RequestQuit`, `Core.Tray`, `Core.answerClose`, `Core.closingOut`, `Core.putCloseAction`, `Core.request`, `Core.setStartWithSystem`, `Core.setTray`, `Core.takeRequests`, `Lifetime.end`, `Lifetime.show`, `Tray.Assistants`, `Tray.Seen`

Tests, computed (per test file: the groups it reaches besides its own, the leaves, the base and `apptest`; `T:` is a test helper of that group):

- closing_test.go: C-roles F25-browse T:F25-browse T:surf surf
- lifetime_test.go: F24-thumbwork T:F24-thumbwork
- tray_test.go: surf
- => 0 move cleanly, 3 reach across

Size: one merge. Effort about 1.5 to 2 h. No test moves cleanly (`AppService`, `SettingsService`, the thumbnails and the transfer rig).

## Step 13, `lookalikes`

Files (verified): `lookalike.go`, `lookalikeapi.go`, `lookalikecopies.go`, `lookalikewhy.go`; 1,181 lines, 20 `Core` methods. **Also `facesapi.go`'s `LookalikeService.FindSimilarFace`** (the service's method lives in a centre file): it must come into the feature, with the face models handed (`FaceModels func() (recogniser string, ok bool)` set from the centre's `faceModels`) and its two errors (`errNoFaceModels`, `errFaceNotRead`) beside it or in `apierr`.

Service: `LookalikeService` (10 methods). **2 import lines**: `frontend/src/api/similar.ts`, `frontend/src/api/faces.ts`. Root: `shell.go` 375 (`NewLookalikes`), 513; `cmd/modelrig/report.go` (`NewLookalikeService`, `LookalikeService`).

ADR's cuts first: right in kind, **incomplete in names**. To the base (computed: each needs only the base, used by 3 or more clusters): `similarRows`, `similarIn`, `scopeQuery`, `readIn`, `scopedLimit` (the ADR's five) and also `similarScope` (faces), and, if the surfaces are not to call the feature, `keepIn`, `similarQuery`, `embedderOrFail`. To `apierr`: `errEmbedderNotInUse` (outside, review, tags) and `errNotEmbedded`. Handed: `duplicateGroups` (duplicates; ADR names it), `ModelRoles.Registry` (roles, missing in the ADR; the `rolesChanged` hook already exists), `logError` (undo's; also used by roles: to `apierr` or the base). `lookalikeAnswersTurned` goes into undo's table (step 18).

Ties, computed ("uses of" are cut in the loosen: a func set at the assembly, a hook, or a name moved to the base; "used by feature" are handed to that feature; "export only" become exported names or methods of the feature's struct, which `internal/app` may call):

- uses of feature F18-undo (1): `logError` (lookalike.go)
- uses of feature F19-duplicates (1): `Core.duplicateGroups` (lookalike.go,lookalikecopies.go)
- uses of stays C-roles (2): `Core.Models` (lookalikewhy.go), `ModelRoles.Registry` (lookalikewhy.go)
- used by feature F14-palettes (2): `Core.scopeQuery` (paletteapi.go), `scopedLimit` (paletteapi.go)
- used by feature F18-undo (1): `Core.lookalikeAnswersTurned` (undo.go)
- used by feature F20-outside (4): `Core.similarIn` (outsideread.go), `errEmbedderNotInUse` (outside.go,outsideapi.go,outsideread.go), `errNotEmbedded` (outsideread.go), `readIn` (sentence.go)
- used by C-faces (6), export only: `Core.similarRows`, `Core.similarScope`, `LookalikeService`, `LookalikeService.core`, `readIn`, `scopedLimit`
- used by C-review (1), export only: `errEmbedderNotInUse`
- used by C-tags (1), export only: `errEmbedderNotInUse`
- used by assembly (2), export only: `Core.Lookalikes`, `Lookalikes`
- used by surf (3), export only: `Core.embedderOrFail`, `Core.keepIn`, `Core.similarQuery`

Tests, computed (per test file: the groups it reaches besides its own, the leaves, the base and `apptest`; `T:` is a test helper of that group):

- lookalike_copies_test.go: F25-browse T:F19-duplicates
- lookalike_regroup_test.go: F18-undo
- lookalike_test.go: C-classifier C-roles F18-undo T:C-describe
- lookalikewhy_test.go: C-roles
- => 0 move cleanly, 4 reach across

Size: **not small** for one merge: about 10 names into the base and `apierr`, a method brought in from the centre, 20 methods converted. Effort about 3 h. Do the likeness reads into the base as a commit merged before round b (14, 20 and the centre need them), then loosen and move. None of the 4 tests moves cleanly (`UndoService`, `LibraryService`, the classifier, the roles, `modelRig`, `dupLib`).

## Step 14, `palettes`

Files (verified): `palettes.go`, `paletteapi.go`, `recentcolours.go`; 329 lines, 3 `Core` methods. **`recentcolours.go` holds `SettingsService.SaveRecentColour`**: it stays in `internal/app`; `storedRecentColours` becomes the feature's exported read.

Service: `PaletteService` (4 methods). **1 import line**: `frontend/src/api/palette.ts`. Root: `shell.go` 450, 519. `assistantfile.go` calls `PaletteService.Palette` (fine from `internal/app`).

ADR's cuts first (`Thumbs.Coloured`, `SettingsService.lists`): **partly wrong**. `Thumbs.Coloured` is read in `UsePalettes`, an assembly line that stays: no cut. `SettingsService.lists` is read by the `SettingsService` method that stays: no cut. The real cuts: `scopeQuery`, `scopedLimit` (step 13, to the base), `probedExts` (thumbwork's `hasher.go`; used by palettes, describe and thumbwork: to the base with `thumbFormats`). `Palettes.Made` is handed to thumbwork in step 24.

Ties, computed ("uses of" are cut in the loosen: a func set at the assembly, a hook, or a name moved to the base; "used by feature" are handed to that feature; "export only" become exported names or methods of the feature's struct, which `internal/app` may call):

- uses of feature F13-lookalikes (2): `Core.scopeQuery` (paletteapi.go), `scopedLimit` (paletteapi.go)
- uses of feature F24-thumbwork (1): `probedExts` (paletteapi.go,palettes.go)
- uses of stays surf (3): `SettingsService` (recentcolours.go), `SettingsService.core` (recentcolours.go), `SettingsService.lists` (recentcolours.go)
- used by feature F24-thumbwork (2): `Core.Palettes` (thumbwork.go), `Palettes.Made` (thumbwork.go)
- used by assembly (2), export only: `Core.Palettes`, `Palettes`
- used by surf (5), export only: `Core.paletteOf`, `Core.storedRecentColours`, `PaletteService`, `PaletteService.Palette`, `PaletteService.core`

Tests, computed (per test file: the groups it reaches besides its own, the leaves, the base and `apptest`; `T:` is a test helper of that group):

- palettes_test.go: F24-thumbwork
- recentcolours_test.go: T:surf surf
- => 0 move cleanly, 2 reach across

Size: one merge, after step 13's base names are in. Effort about 1 h. `palettes_test.go` builds `NewThumbs` (thumbwork): it stays in `internal/app` or takes a fake `ThumbStore`; `recentcolours_test.go` drives `SettingsService` and stays.

## Step 15, `origins`

Files: `sources.go`, `sourceapi.go`, `batchlist.go`, `missing.go` (ADR) and **`identity.go`** (new to the list: `matchNew`, which `sources.go` calls); 1,039 lines, 16 `Core` methods. **`identity.go` (2) and `missing.go` (3) hold `LibraryService` methods**: they stay in `internal/app` over the feature's exported reads.

Service: `SourceService` (8 methods, `sourceapi.go`, `batchlist.go`). **1 import line**: `frontend/src/api/sources.ts`. Root: `shell.go` 447 (`NewSources`), 507.

ADR's cuts first: **partly**. `Counts.Sites` (counts) and `Scans.changed` (scans) are below: right. `dropStored` is thumbwork's (`cleanup.go`), used here and by browse: handed (or to the base with `dropVectors`). `newPlaces` and `pathOf` need only `Lib` and have three users (origins, sequencing, duplicates): **to the base rather than handed**. Missing in the ADR: `WriteFault` (thumbwork's `backlog.go` type; to the base or `contracts`), `claimSettled` (roles; handed), the `LibraryService` methods, and what duplicates takes besides places (`places`, `placeOf`, `siteName`, `Sources.Reread`) and folder import takes (`Sources.LabelLater`).

Ties, computed ("uses of" are cut in the loosen: a func set at the assembly, a hook, or a name moved to the base; "used by feature" are handed to that feature; "export only" become exported names or methods of the feature's struct, which `internal/app` may call):

- uses of feature F24-thumbwork (2): `Core.dropStored` (missing.go), `WriteFault` (sources.go)
- uses of feature F25-browse (2): `LibraryService` (identity.go,missing.go), `LibraryService.core` (identity.go,missing.go)
- uses of stays C-roles (1): `Core.claimSettled` (identity.go)
- used by counts (steps 4 to 9 cut it): siteCounts
- used by feature F16-sequencing (2): `Core.newPlaces` (sequencelist.go), `Core.pathOf` (sequencelist.go)
- used by feature F19-duplicates (8): `Core.Sources` (duplicates.go), `Core.newPlaces` (duplicatelist.go,duplicates.go), `Core.pathOf` (duplicatelist.go,duplicates.go), `Sources.Reread` (duplicates.go), `placeOf` (duplicates.go), `places` (duplicates.go), `places.roots` (duplicates.go), `siteName` (duplicates.go)
- used by feature F23-folderimport (2): `Core.Sources` (folderimportrun.go), `Sources.LabelLater` (folderimportrun.go)
- used by C-review (1), export only: `siteName`
- used by assembly (3), export only: `Core.Sources`, `Core.probed`, `Sources`
- used by surf (1), export only: `Core.missingCount`

Tests, computed (per test file: the groups it reaches besides its own, the leaves, the base and `apptest`; `T:` is a test helper of that group):

- batchlist_test.go: 
- identity_test.go: F24-thumbwork
- identitychoice_test.go: F25-browse
- missing_test.go: F25-browse surf
- sourceapi_test.go: 
- sources_test.go: 
- => 3 move cleanly, 3 reach across

Size: medium, two merges. Effort about 2.5 to 3 h. 3 of its 6 tests move cleanly (`batchlist`, `sourceapi`, `sources`).

## Step 16, `sequencing`

Files (verified): `sequences.go`, `sequenceapi.go`, `sequencelabels.go`, `sequencelist.go`; 1,062 lines, 11 `Core` methods.

Service: `SequenceService` (13 methods). **1 import line**: `frontend/src/api/sequences.ts`. Root: `shell.go` 376, 520.

ADR's cuts first (`compareNames`, `withSequences`): right, **incomplete**: also `newPlaces`, `pathOf` (to the base in step 15) and `errSequenceUnknown`, which metafiles uses (to `apierr` or a copy). `compareNames` is a pure function used by duplicates and sequencing: base, or a copy.

Ties, computed ("uses of" are cut in the loosen: a func set at the assembly, a hook, or a name moved to the base; "used by feature" are handed to that feature; "export only" become exported names or methods of the feature's struct, which `internal/app` may call):

- uses of feature F15-origins (2): `Core.newPlaces` (sequencelist.go), `Core.pathOf` (sequencelist.go)
- uses of feature F19-duplicates (1): `compareNames` (sequencelist.go)
- used by base (steps 4 to 9 cut it): Core.withSequences
- used by feature F22-metafiles (1): `errSequenceUnknown` (metafiles.go)
- used by assembly (2), export only: `Core.Sequences`, `Sequences`

Tests, computed (per test file: the groups it reaches besides its own, the leaves, the base and `apptest`; `T:` is a test helper of that group):

- sequence_test.go: F24-thumbwork T:F24-thumbwork
- sequencelabels_test.go: F18-undo
- sequences_test.go: F18-undo
- => 0 move cleanly, 3 reach across

Size: medium, two merges. Effort about 2 h. None of the 3 tests moves cleanly: `sequence_test.go` builds the backlog and thumbnails, the other two undo through `UndoService`.

## Step 17, `startup` and `datafolder`: one package

Files (verified): `startup.go`, `startcheck.go`, `startrestore.go`, `session.go`, `lastversion.go`, `dbupdate.go`, `webview.go` (983 lines, no `Core` method) and `datafolder.go`, `movedata.go`, `logfile.go`, `language.go`, `copies.go`, `copiesapi.go`, `integrity.go`, `storage.go`, `storagefiles.go`, `storageslow.go`, `storagesums.go` (2,210 lines, 11 `Core` methods). Computed: startup uses 19 names of datafolder, datafolder 14 of startup (`Session`, `Sessions`, `fileBytes`). **One package**, by the ADR's own rule ("two features that need each other in many places are one feature"). `copyKind` (`about.go`, pure) moves into it; `about.go` reads it from there.

Services: `StartupService` (with `NewNewerService`, `NewUpdatingService`, `NewCheckingService`, `NewMovingService`), `LanguageService`, `StorageService`. **5 import lines**: `startupservice` in `api/copies.ts`, `api/startup.ts`; `languageservice` in `api/language.ts`; `storageservice` in `api/copies.ts`, `api/storage.ts`. **Stay behind**: `AppService`'s 8 methods in `datafolder.go`, `integrity.go`, `movedata.go`, and `SettingsService`'s 6 in `copiesapi.go`. Root (the widest of any step): `databases.go`, `startup.go`, `main.go` 114, 117, `shell.go` 200, 408 to 411, 419, 517, `assistants.go` (`CallFile`, `OpenCalls`, `LogDir`), `gateway.go` (`LogDir`), `databases_test.go`, `shell_test.go`; `cmd/modelrig/install.go` (`RecordVersion`). `.golangci.yml:299` names six of its files.

ADR's cuts first (the clean-up's six names, `duplicateGroups`): right, now **eight** of thumbwork (`Cleanup.vectors`, `Core.Cleanup`, `Core.Thumbs`, `Thumbs.Store`, `cleanupDue`, `cleanupEvery`, `vectorSweep.keep`, `waitWhile`; all in `storageslow.go` and `copies.go`), plus `duplicateGroups`. Missing: the split services, `copyKind`, and that `Core.folder`, `Core.changeFolder`, `Core.owner` (in `core.go`) read `DataFolder` and so cannot be base as they are (steps 4 to 9 should leave `folder`/`changeFolder` with the data folder).

Ties of the two together, computed:

- uses of feature F19-duplicates (1): `Core.duplicateGroups` (storageslow.go)
- uses of feature F24-thumbwork (8): `Cleanup.vectors` (storageslow.go), `Core.Cleanup` (storageslow.go), `Core.Thumbs` (storageslow.go), `Thumbs.Store` (storageslow.go), `cleanupDue` (copies.go), `cleanupEvery` (copies.go), `vectorSweep.keep` (storageslow.go), `waitWhile` (copies.go)
- uses of stays surf (5): `AppService` (datafolder.go,integrity.go,movedata.go), `AppService.core` (datafolder.go,integrity.go,movedata.go), `SettingsService` (copiesapi.go), `SettingsService.core` (copiesapi.go), `copyKind` (startcheck.go)
- used by base (steps 4 to 9 cut it): DataFolder
- used by feature F10-updates (1): `writeReplace` (updatefile.go)
- used by feature F12-window (1): `writeReplace` (windowplace.go)
- used by feature F21-exchanges (9): `Core.Integrity` (exchange.go,exportapi.go), `Integrity` (lastexport.go), `Integrity.Health` (exchange.go), `Integrity.record` (lastexport.go), `Integrity.sessions` (lastexport.go), `Session` (lastexport.go), `Session.ImportPath` (lastexport.go), `Sessions.Now` (lastexport.go), `writeReplace` (lastexport.go)
- used by C-classifier (1): export only: `writeReplace`
- used by assembly (10): export only: `Copies`, `Core.Copies`, `Core.Integrity`, `DataFolder`, `Integrity`, `Integrity.Health`, `Integrity.Line`, `Integrity.Problems`, `storageMeter`, `storageMeter.done`
- used by surf (12): export only: `CallFile`, `CallFile.Latest`, `CallFile.Path`, `Copies.CancelRestore`, `Copies.RestoreAtNextStart`, `Copies.path`, `Core.Copies`, `LogDir`, `LogName`, `databaseFiles`, `dbFile.name`, `dbFile.size`

Tests, computed (startup's, then the data folder's):

- dbupdate_test.go: F17b-datafolder T:F17b-datafolder T:F25-browse
- session_test.go: F17b-datafolder F24-thumbwork T:F24-thumbwork
- startcheck_test.go: 
- startrestore_test.go: F17b-datafolder
- webview_test.go: 
- callfile_test.go: 
- copies_test.go: surf
- datafolder_test.go: F17a-startup
- language_test.go: 
- movedata_test.go: F17a-startup T:F25-browse surf
- storage_test.go: F24-thumbwork surf

(With the two in one package the tests' reaches into each other vanish: 6 of 11 move cleanly then; the rest reach thumbwork, `AppService` or `SettingsService`.)

Size: large. Effort about 4 to 5 h, two merges.

## Step 18, `undo` with the file log

Files (verified): `undo.go`, `undofiles.go`, `filelog.go`, `filelogread.go`; 923 lines, 19 `Core` methods.

Services: `UndoService`, `FileLogService`. **3 import lines**: `undoservice` in `api/exchange.ts`, `api/undo.ts`; `filelogservice` in `api/filelog.ts`. Root: `shell.go` 511, 515, `gateway.go` (`FileLogReads`, `FileLogRoots`). `settings.go` uses `putFileLog`, `FileLogReads` (export).

ADR's cuts first (one table of how each feature's steps are turned; the renames of `fileops.go` handed): right, and the table's entries are exactly (computed): `turnRemoval`, `stepDupesKeepOnly`, `stepDupesRemove`, `deleteAllowed` (duplicates), `turnMetadata`, `stepMetadata` (metafiles), `lookalikeAnswersTurned` (lookalikes), `roleRuleTurned`, `stepRoleRule` (roles), `splitRedone`, `stepSplit`, `dropStaleRechecks` (tags), plus the kicks and caches it touches: `Describe.Kick`, `Core.Classifier`, `faceLeft.forget`. Handed from browse: `fileAndPath`, `indexChanged`, `renameDir`, `renameFile`, `rowsIn`, `listOut`. **Missing in the ADR: the other direction.** Duplicates uses `turnRows`, `stepOut`, `turnDeletes`, `errStepUnknown`; metafiles `doomedAt`, `leave`, `errStepUnknown`; folder import `errStepUnknown`; lookalikes and roles `logError`. Proposed: `errStepUnknown` and `logError` to `apierr`; `turnRows`, `turnDeletes`, `stepOut`, `doomedAt`, `leave` (the turning of a step's file rows, needing only the base) to the base beside `steps.go`. Then duplicates and metafiles depend on undo only through the table, and 18 before 19 and 22 is the natural order.

Ties, computed:

- uses of feature F13-lookalikes (1): `Core.lookalikeAnswersTurned` (undo.go)
- uses of feature F19-duplicates (4): `Core.deleteAllowed` (undofiles.go), `Core.turnRemoval` (undo.go), `stepDupesKeepOnly` (undo.go), `stepDupesRemove` (undo.go)
- uses of feature F22-metafiles (2): `Core.turnMetadata` (undofiles.go), `stepMetadata` (undofiles.go)
- uses of feature F25-browse (6): `Core.fileAndPath` (undofiles.go), `Core.indexChanged` (undo.go), `Core.renameDir` (undofiles.go), `Core.renameFile` (undofiles.go), `Core.rowsIn` (undofiles.go), `listOut` (undo.go)
- uses of stays C-classifier (1): `Core.Classifier` (undo.go)
- uses of stays C-describe (2): `Core.Describe` (undo.go), `Describe.Kick` (undo.go)
- uses of stays C-faces (2): `Core.faceLeft` (undo.go), `faceLeftCache.forget` (undo.go)
- uses of stays C-roles (2): `Core.roleRuleTurned` (undo.go), `stepRoleRule` (undo.go)
- uses of stays C-tags (3): `Core.dropStaleRechecks` (undo.go), `Core.splitRedone` (undo.go), `stepSplit` (undo.go)
- used by feature F13-lookalikes (1): `logError` (lookalike.go)
- used by feature F19-duplicates (4): `Core.turnRows` (duplicatecopy.go), `errStepUnknown` (duplicatecopy.go), `stepOut` (duplicatecopy.go), `turnDeletes` (duplicatecopy.go)
- used by feature F22-metafiles (3): `Core.doomedAt` (metafilesundo.go), `errStepUnknown` (metafilesundo.go), `leave` (metafilesundo.go)
- used by feature F23-folderimport (1): `errStepUnknown` (folderimportresult.go)
- used by C-roles (1), export only: `logError`
- used by assembly (2), export only: `Core.fileLog`, `fileLog`
- used by surf (2), export only: `Core.putFileLog`, `FileLogReads`

Tests, computed:

- filelog_test.go: F17b-datafolder F25-browse T:F25-browse T:surf surf
- undo_test.go: C-review C-tags F25-browse T:C-review T:F25-browse
- => 0 move cleanly, 2 reach across

Size: medium-large (13 names out to features and 10 to the centre; 9 taken by features). Effort about 3 to 4 h, two merges. Neither test moves: `undo_test.go` undoes through tags, review, collections, views and file operations; it is the cross-feature test and stays in `internal/app`.

## Step 19, `duplicates`

Files (verified): `duplicates.go`, `duplicatelist.go`, `duplicatecopy.go`, `duplicatekeeponly.go`; 807 lines, 18 `Core` methods. **All 10 exported methods are `LibraryService`'s** (`duplicates.go` 4, `duplicatecopy.go` 5, `duplicatekeeponly.go` 1): no service moves; the methods stay in `internal/app` over the feature's exported methods. UI: **0 import lines** (`api/duplicates.ts` keeps `libraryservice`). Root: none.

ADR's cuts first (the places of step 15): right, **incomplete**: also undo's turning helpers (step 18), `cmpBool` (review's, a pure comparison: copy or base), `keyAllowDelete` (a settings key; goes with `deleteAllowed` to the base), and what others take: `duplicateGroups` (lookalikes, data folder's storage: handed), `compareNames` (sequencing), `deleteAllowed` (base, undo, metafiles: to the base; `delete.go` in step 9 already needs it).

Ties, computed:

- uses of feature F15-origins (8): `Core.Sources` (duplicates.go), `Core.newPlaces` (duplicatelist.go,duplicates.go), `Core.pathOf` (duplicatelist.go,duplicates.go), `Sources.Reread` (duplicates.go), `placeOf` (duplicates.go), `places` (duplicates.go), `places.roots` (duplicates.go), `siteName` (duplicates.go)
- uses of feature F18-undo (4): `Core.turnRows` (duplicatecopy.go), `errStepUnknown` (duplicatecopy.go), `stepOut` (duplicatecopy.go), `turnDeletes` (duplicatecopy.go)
- uses of feature F25-browse (2): `LibraryService` (duplicatecopy.go,duplicatekeeponly.go,duplicates.go), `LibraryService.core` (duplicatecopy.go,duplicatekeeponly.go,duplicates.go)
- uses of stays C-review (1): `cmpBool` (duplicatelist.go)
- uses of stays surf (1): `keyAllowDelete` (duplicates.go)
- used by base (steps 4 to 9 cut it): Core.deleteAllowed
- used by feature F13-lookalikes (1): `Core.duplicateGroups` (lookalike.go,lookalikecopies.go)
- used by feature F16-sequencing (1): `compareNames` (sequencelist.go)
- used by feature F17b-datafolder (1): `Core.duplicateGroups` (storageslow.go)
- used by feature F18-undo (4): `Core.deleteAllowed` (undofiles.go), `Core.turnRemoval` (undo.go), `stepDupesKeepOnly` (undo.go), `stepDupesRemove` (undo.go)
- used by feature F22-metafiles (1): `Core.deleteAllowed` (metafilesundo.go)
- used by assembly (1), export only: `dupeFinder`

Tests, computed:

- duplicatecopy_test.go: F18-undo F25-browse T:F18-undo
- duplicates_pairs_test.go: F15-origins F25-browse
- duplicates_test.go: F25-browse surf
- => 0 move cleanly, 3 reach across

Size: medium. Effort about 2 to 3 h. No test moves cleanly: all three go through `LibraryService` and `NavService`.

## Step 20, `outside`

Files (verified): `outside.go`, `outsideapi.go`, `outsideread.go`, `outsidesave.go`, `sentence.go`, `sizesearch.go`; 991 lines, 11 `Core` methods (`outsidescratch.go` from the ADR's time no longer exists).

Service: `OutsideService` (7 methods). **1 import line**: `api/outside.ts`. Root: `shell.go` 518.

ADR's cuts first (`Classifier.Model`, `Thumbs.Maker`, the names `search.go` uses): right, **incomplete**: also the roles' `Registry` (via `Core.Models`, `sentence.go`), lookalikes' reads (base and `apierr` after step 13), and four of browse that outside uses (`listed`, `nameError`, `kindsWithin`, `maxFreeName`). The names browse uses of outside (`applySentence`, `listedLike`, `meaningSources`, `shownOnly`, `sizeCounts`, `sentenceOf`) are handed to browse in step 25; the centre's (`descriptionsSource`, `meaningSources`, `sentenceSource`, `scaleOf`) are exported.

Ties, computed:

- uses of feature F13-lookalikes (4): `Core.similarIn` (outsideread.go), `errEmbedderNotInUse` (outside.go,outsideapi.go,outsideread.go), `errNotEmbedded` (outsideread.go), `readIn` (sentence.go)
- uses of feature F24-thumbwork (3): `Core.Thumbs` (outsideread.go), `ThumbMaker.Thumbnail` (outsideread.go), `Thumbs.Maker` (outsideread.go)
- uses of feature F25-browse (4): `Core.listed` (sentence.go), `Core.nameError` (outsidesave.go), `kindsWithin` (sentence.go), `maxFreeName` (outsidesave.go)
- uses of stays C-classifier (3): `Classifier.Model` (outside.go), `ClassifierModel.Embedder` (outside.go), `Core.Classifier` (outside.go)
- uses of stays C-roles (2): `Core.Models` (sentence.go), `ModelRoles.Registry` (sentence.go)
- used by feature F25-browse (6): `Core.applySentence` (search.go), `Core.listedLike` (library.go), `Core.meaningSources` (search.go), `Core.shownOnly` (media.go), `Core.sizeCounts` (library.go), `sentenceOf` (library.go)
- used by C-describe (4), export only: `Core.descriptionsSource`, `Core.meaningSources`, `sentenceSource`, `sentenceSource.Source`
- used by C-faces (1), export only: `scaleOf`
- used by C-tags (1), export only: `Core.shownOnly`
- used by assembly (3), export only: `Core.Outside`, `Outside`, `scaleOf`
- used by surf (3), export only: `Core.listedLike`, `Core.serveOutside`, `sentenceOf`

Tests, computed:

- outside_test.go: C-classifier F24-thumbwork T:F24-thumbwork surf
- sentence_test.go: C-describe C-roles C-tags F25-browse T:C-describe
- sizesearch_test.go: T:F25-browse
- => 0 move cleanly, 3 reach across

Size: medium. Effort about 2 to 3 h. No test moves cleanly (classifier, thumbnails, tags, descriptions, browse's search rig).

## Step 21, `exchanges`

Files (verified): `export.go`, `exportapi.go`, `exportvocab.go`, `import.go`, `importmatch.go`, `importrest.go`, `importvocab.go`, `importwrite.go`, `exchange.go`, `lastexport.go`, `unmatchedlist.go`; 2,408 lines, **66 `Core` methods** (with browse, the most). Plus `jobhooks.go`'s `exchangeLine`, `exchangeEnded`.

Service: `ExportService` (13 methods). **1 import line**: `api/exchange.ts`. Root: `shell.go` 512, `databases.go` (`ReadLastExport`). `.golangci.yml:299` names `lastexport`, `importrest`.

ADR's cuts first (`Integrity`, `Session`, the backlog's hold): right, **incomplete**: also `addLibrary` (browse), `Merge.VocabularyChanged` (review; the `vocabularyChanged` hook of step 9 covers it), `preHashLimit` and `backlogIdle` (thumbwork's; `backlogIdle` goes to `job` in step 4). And what others take: metafiles uses the exchange's run slot (`exchangeTurn`, `setExchange`, `startExchange`, `sourceLine`), folder import `heldReason`, `waitHashed`, `importChunk`, `listUnwritten`, `scanEnded`, browse `heldReason`: all handed. `exportFolder` (step 8) and `timeOfMs`, `vocabKey` (centre) are exported.

Ties, computed:

- uses of feature F17a-startup (3): `Session` (lastexport.go), `Session.ImportPath` (lastexport.go), `Sessions.Now` (lastexport.go)
- uses of feature F17b-datafolder (6): `Core.Integrity` (exchange.go,exportapi.go), `Integrity` (lastexport.go), `Integrity.Health` (exchange.go), `Integrity.record` (lastexport.go), `Integrity.sessions` (lastexport.go), `writeReplace` (lastexport.go)
- uses of feature F24-thumbwork (5): `Backlog.Background` (exchange.go), `Backlog.Held` (exchange.go), `Core.Backlog` (exchange.go), `backlogIdle` (exchange.go,import.go), `preHashLimit` (import.go)
- uses of feature F25-browse (1): `Core.addLibrary` (import.go)
- uses of stays C-review (2): `Core.Merge` (importwrite.go), `Merge.VocabularyChanged` (importwrite.go)
- used by base (steps 4 to 9 cut it): Core.exportFolder
- used by feature F22-metafiles (4): `Core.exchangeTurn` (metafilesrun.go), `Core.setExchange` (metafilesrun.go), `Core.startExchange` (metafilesrun.go), `sourceLine` (metafilescontent.go)
- used by feature F23-folderimport (5): `Core.heldReason` (folderimportplan.go), `Core.waitHashed` (folderimportplan.go), `importChunk` (folderimportplan.go), `listUnwritten` (folderimportmore.go), `scanEnded` (folderimportplan.go)
- used by feature F25-browse (1): `Core.heldReason` (transfers.go)
- used by C-describe (1), export only: `timeOfMs`
- used by C-review (1), export only: `vocabKey`
- used by assembly (3), export only: `exchangeEvery`, `exchanges`, `exchanges.state`

Tests, computed:

- export_test.go: F18-undo F24-thumbwork
- importrest_test.go: 
- => 1 move cleanly, 1 reach across

Size: large in methods (66 to convert), moderate in ties. Effort about 4 to 5 h, two merges. `importrest_test.go` moves; `export_test.go` undoes and hashes (undo, thumbwork).

## Step 22, `metafiles`

Files: `metafiles.go`, `metafilescontent.go`, `metafilesplace.go`, `metafilesrun.go`, `metafilesundo.go`; 1,291 lines. **Not `metadata.go`** (see the summary): it stays with `LibraryService` in `internal/app`.

Service: `MetadataService` (2 methods). **1 import line**: `api/metadatafiles.ts`. Root: `shell.go` 521.

ADR's cuts first ("19 names of six clusters"): with `metadata.go` 19 names of eight groups (the ADR's count), **without it 13 of six** (computed below), all handed or base: the exchange's run slot (4), undo's helpers (3, base after step 18), `deleteAllowed` (base), `errSequenceUnknown` (`apierr`), describe's captions (`captionerID`, `currentCaption`, `ownCaptionOf`) and `fileTags` (surface `assistant*`; handed).

Ties, computed:

- uses of feature F16-sequencing (1): `errSequenceUnknown` (metafiles.go)
- uses of feature F18-undo (3): `Core.doomedAt` (metafilesundo.go), `errStepUnknown` (metafilesundo.go), `leave` (metafilesundo.go)
- uses of feature F19-duplicates (1): `Core.deleteAllowed` (metafilesundo.go)
- uses of feature F21-exchanges (4): `Core.exchangeTurn` (metafilesrun.go), `Core.setExchange` (metafilesrun.go), `Core.startExchange` (metafilesrun.go), `sourceLine` (metafilescontent.go)
- uses of stays C-describe (3): `Core.captionerID` (metafilescontent.go), `currentCaption` (metafilescontent.go), `ownCaptionOf` (metafilescontent.go)
- uses of stays surf (1): `fileTags` (metafilescontent.go)
- used by feature F18-undo (2): `Core.turnMetadata` (undofiles.go), `stepMetadata` (undofiles.go)

Tests, computed:

- metadata_test.go: F25-browse T:C-describe T:F25-browse T:surf surf
- metafiles_test.go: F18-undo F21-exchanges T:F15-origins T:F21-exchanges surf
- => 0 move cleanly, 2 reach across

Size: medium. Effort about 2.5 to 3 h. Neither test moves as it is (`metadata_test.go` stays with `metadata.go`; `metafiles_test.go` uses the export rig and undo).

## Step 23, `folderimport`

Files: `folderimport.go`, `folderimportdrop.go`, `folderimportmore.go`, `folderimportplan.go`, `folderimportresult.go`, `folderimportrun.go`, `lookfiles.go` (ADR, verified) and `copyup.go` (ADR), 1,588 lines, 32 `Core` methods. **`copyup.go` holds 3 `FileOpsService` methods** (`CopyUpPlan`, `StopCopyUpPlan`, `CopyUp`): the service is browse's. Either the three methods stay on `FileOpsService` (thin, over the feature's exported plan, handed to browse in step 25), or `copyup.go` and `lookfiles.go` go with browse and folder import is handed the walk (`walkBelow`, `readMD5s`, `found`, `walked`). Recommended: the first; the plan's logic (`looks`, `planCopyUp`, `copyUpPlan`) stays with `lookfiles.go` in folder import.

Service: `FolderImportService` (8 methods). **1 import line**: `api/folderimport.ts`. Root: `shell.go` 516.

ADR's cuts first (`tagVocab`, 8 names; the transfer's errors): right, now **11** of tags (`tagVocab`, `tagVocab.lookup`, `.newTag`, `.vocabularyChanged`, `tagLookup` and its `match`, `tags`, `tagName`, `knownKind`, `tagError`, `cmpErr`); the transfer's (`transferError`, `errBadChoice`). **Missing**: the exchange's (`heldReason`, `waitHashed`, `importChunk`, `listUnwritten`, `scanEnded`), browse's `exists`, `rowsIn`, origins' `Sources.LabelLater`, thumbwork's `hashFile` (pure: base), `errStepUnknown` (`apierr`). Browse takes `folderImport`, `importsDrop`, `folderImports.arrived/finished/keep`: handed in step 25.

Ties, computed:

- uses of feature F15-origins (2): `Core.Sources` (folderimportrun.go), `Sources.LabelLater` (folderimportrun.go)
- uses of feature F18-undo (1): `errStepUnknown` (folderimportresult.go)
- uses of feature F21-exchanges (5): `Core.heldReason` (folderimportplan.go), `Core.waitHashed` (folderimportplan.go), `importChunk` (folderimportplan.go), `listUnwritten` (folderimportmore.go), `scanEnded` (folderimportplan.go)
- uses of feature F24-thumbwork (1): `hashFile` (lookfiles.go)
- uses of feature F25-browse (6): `Core.exists` (folderimportplan.go), `Core.rowsIn` (folderimportrun.go), `FileOpsService` (copyup.go), `FileOpsService.core` (copyup.go), `errBadChoice` (copyup.go), `transferError` (folderimport.go)
- uses of stays C-tags (11): `Core.tagVocab` (folderimportplan.go,folderimportrun.go), `cmpErr` (folderimportrun.go), `knownKind` (folderimportplan.go), `tagError` (folderimportmore.go,folderimportrun.go), `tagLookup` (folderimportplan.go), `tagLookup.match` (folderimportplan.go,folderimportrun.go), `tagLookup.tags` (folderimportplan.go), `tagName` (folderimportplan.go), `tagVocab.lookup` (folderimportplan.go,folderimportrun.go), `tagVocab.newTag` (folderimportrun.go), `tagVocab.vocabularyChanged` (folderimportrun.go)
- used by feature F25-browse (5): `Core.folderImport` (transfers.go), `Core.importsDrop` (transfers.go), `folderImports.arrived` (transfers.go), `folderImports.finished` (transfers.go), `folderImports.keep` (transfers.go)
- used by assembly (4), export only: `folderImports`, `folderImports.state`, `looks`, `looks.emit`
- used by surf (1), export only: `Core.libraryRootOf`

Tests, computed:

- copyup_test.go: T:F25-browse
- folderimport_test.go: C-tags F18-undo F25-browse T:F18-undo T:F25-browse surf
- folderimportdrop_test.go: F25-browse T:F25-browse
- => 0 move cleanly, 3 reach across

Size: medium-large (many ties out). Effort about 3 to 4 h. No test moves cleanly (browse's transfer rig, undo, tags).

## Step 24, `thumbwork`

Files: `thumbs.go`, `thumbsettings.go`, `thumbwork.go`, `backlog.go`, `backlogjob.go`, `backlogkinds.go`, `cleanup.go`, `cleanupsched.go`, `standins.go`, `standinsweep.go`, `hasher.go`, `vecrepair.go`, `vecsweep.go`, `icons.go`, `tilesize.go` (ADR, verified), **and `animsweep.go`** (new: the sweep of the animations, ADR 0068; ties only to `thumbs.go` and the job) **and `ownerpause.go`** (listed by the ADR as a surface, but it is `Backlog`'s methods and `OwnerPause`, which `backlog.go` names). With `jobhooks.go`'s `Cleanup.cleanupNext`. 3,692 + 82 lines, 20 `Core` methods. **`cleanupsched.go` (2) and `tilesize.go` (1) hold `SettingsService` methods**: they stay.

Service: none. UI: **0 import lines**. Root: the most `shell.go` lines of any step (195 to 202, 295 to 322, 446, every `*app.Backlog` and `*app.Cleanup`), `cmd/measure/harness.go` (`Backlog`).

ADR's cuts first (`Describe.extract`, `imageExtractor`, `WorkerHost`): right, **incomplete**: also `facesMark`, `mustJSON` (describe, in `vecrepair.go`), `Palettes.Made` (handed from palettes), `awayIn` (browse; pure: base), the surfaces' `OwnerPause`/`Backlog.kept` (solved by taking `ownerpause.go`), and step 4's `holds`, `backlogIdle`, `backlogRetry`, `pausableKinds`, which `job` must not name. Others take a lot of it: `retryReason`, `progressEvery` (describe, classifier: to `job` with the backlog's constants), `probedExts` (base), `StandIns`, `Thumbs.Maker`, the backlog's hold and `Background` (handed to describe, outside, exchanges), `dropStored` (origins, browse), `hashFile` (folder import).

Ties, computed:

- uses of feature F14-palettes (2): `Core.Palettes` (thumbwork.go), `Palettes.Made` (thumbwork.go)
- uses of feature F25-browse (1): `awayIn` (backlogjob.go,hasher.go)
- uses of stays C-describe (6): `Describe` (standins.go), `Describe.extract` (standins.go), `facesMark` (vecrepair.go), `facesMark.Faces` (vecrepair.go), `imageExtractor` (standins.go), `mustJSON` (vecrepair.go)
- uses of stays C-roles (3): `WorkerHost` (thumbwork.go), `WorkerHost.Available` (thumbwork.go), `WorkerHost.Changed` (thumbwork.go)
- uses of stays surf (4): `Backlog.kept` (backlog.go,backlogkinds.go), `OwnerPause` (backlog.go), `SettingsService` (cleanupsched.go,tilesize.go), `SettingsService.core` (cleanupsched.go,tilesize.go)
- used by base (steps 4 to 9 cut it): Backlog, Thumbs.Version
- used by job (steps 4 to 9 cut it): Backlog, Backlog.HeldFor, backlogIdle, backlogRetry, pausableKinds
- used by feature F14-palettes (1): `probedExts` (paletteapi.go,palettes.go)
- used by feature F15-origins (2): `Core.dropStored` (missing.go), `WriteFault` (sources.go)
- used by feature F17b-datafolder (8): `Cleanup.vectors` (storageslow.go), `Core.Cleanup` (storageslow.go), `Core.Thumbs` (storageslow.go), `Thumbs.Store` (storageslow.go), `cleanupDue` (copies.go), `cleanupEvery` (copies.go), `vectorSweep.keep` (storageslow.go), `waitWhile` (copies.go)
- used by feature F20-outside (3): `Core.Thumbs` (outsideread.go), `ThumbMaker.Thumbnail` (outsideread.go), `Thumbs.Maker` (outsideread.go)
- used by feature F21-exchanges (5): `Backlog.Background` (exchange.go), `Backlog.Held` (exchange.go), `Core.Backlog` (exchange.go), `backlogIdle` (exchange.go,import.go), `preHashLimit` (import.go)
- used by feature F23-folderimport (1): `hashFile` (lookfiles.go)
- used by feature F25-browse (3): `Core.dropStored` (prune.go,purge.go,transfers.go), `adapterName` (library.go), `backlogRetry` (searchindex.go)
- used by C-classifier (2), export only: `progressEvery`, `retryReason`
- used by C-describe (12), export only: `StandIn.Path`, `StandIns`, `StandIns.Reads`, `StandIns.Take`, `backlogIdle`, `backlogRetry`, `embeddingMarker`, `lookMarker`, `probedExts`, `progressEvery`, `retryReason`, `vectorMarker`
- used by C-roles (2), export only: `Core.standIns`, `Describe.extractor`
- used by assembly (25), export only: `Backlog`, `Backlog.Background`, `Backlog.Emit`, `Backlog.Keep`, `Backlog.Line`, `Backlog.Problems`, `Backlog.Queue`, `Backlog.RefillDone`, `Backlog.ShowHidden`, `Backlog.Skip`, `Backlog.Work`, `Backlog.fillLine`, `Cleanup`, `Cleanup.RunNow`, `Core.Cleanup`, `Core.Thumbs`, `Core.refillDone`, `Core.standIns`, `Thumbs`, `Thumbs.Coloured`, `Thumbs.Probed`, `Thumbs.Stored`, `VectorRepair`, `VectorRepair.ForTexts`, `iconCache`
- used by surf (31), export only: `Backlog`, `Backlog.Announce`, `Backlog.Background`, `Backlog.Keep`, `Backlog.Pause`, `Backlog.PauseKind`, `Backlog.ResumeAll`, `Backlog.ResumeKind`, `Backlog.TryAgain`, `Backlog.changed`, `Backlog.kinds`, `Backlog.mu`, `Backlog.paused`, `Backlog.pausedKindsLocked`, `Backlog.setKindLocked`, `Core.Backlog`, `Core.Thumbs`, `Core.putCleanupEvery`, `Core.putThumbSettings`, `Core.serveIcon`, `Core.thumbSettingsOut`, `Thumbs.Animation`, `Thumbs.Get`, `Thumbs.Preview`, `Thumbs.Version`, `checkKind`, `cleanupEveryIn`, `errNoThumb`, `pausableKinds`, `storedCleanupEvery`, `storedTileSize`

Tests, computed:

- animations_test.go: F25-browse surf
- backlog_test.go: F25-browse surf
- backlogkinds_test.go: F11-governor T:F11-governor T:F15-origins T:surf surf
- cleanup_test.go: F15-origins F25-browse T:surf surf
- hasher_test.go: F15-origins T:F15-origins
- icons_test.go: F25-browse surf
- standins_test.go: C-describe F22-metafiles F25-browse surf
- thumbs_test.go: F25-browse surf
- thumbsettings_test.go: T:surf surf
- tilesize_test.go: T:surf surf
- vecrepair_test.go: 
- vecsweep_test.go: F15-origins F25-browse
- => 1 move cleanly, 11 reach across

Size: the largest move (16 files, 12 test files of 2,950 lines; 31 names the surfaces use). Effort about 6 to 8 h, two merges. 1 of 12 tests moves cleanly (`vecrepair_test.go`); most go through browse's `NavService` or `SettingsService` for setup.

## Step 25, `browse`

Files: `library.go`, `nav.go`, `search.go`, `searchindex.go`, `pins.go`, `views.go`, `collections.go`, `transfers.go`, `fileops.go`, `walks.go`, `libdirs.go`, `exclusions.go`, `away.go`, `prune.go`, `purge.go` (ADR, verified) **and `media.go`** (the medium filter; its one `TagService` method stays in the centre). With `jobhooks.go`'s `transferLine`. 3,487 lines, **66 `Core` methods**. `exclusions.go` holds 5 `SettingsService` methods: they stay.

Services: `NavService`, `PinService`, `ViewService`, `CollectionService`, `FileOpsService` move: **7 import lines** (`navservice` in `api/files.ts`, `api/nav.ts`; `pinservice` in `api/pins.ts`; `viewservice` and `collectionservice` in `api/collections.ts`; `fileopsservice` in `api/copyup.ts`, `api/fileops.ts`). **`LibraryService`**: recommended to stay in `internal/app` (methods in six groups' files; `cmd/measure` and `assistantfile.go` use it); if it moved, 4 more lines (`api/duplicates.ts`, `files.ts`, `metadata.ts`, `search.ts`) and every method of duplicates, origins and the base's `Delete` would need handing to browse. Root: `shell.go` 449, 500, 505, 506, 509, 510, `filedrop.go` (`DropTarget`); `cmd/measure/harness.go` (`NavService`, `NewNavService`).

ADR's cuts first ("24 names of 12 clusters"; maybe two packages): computed **27 names to cut in 7 groups** (outside 6, folder import 5, thumbwork 3, exchanges 1, describe 1, tags 4, surfaces 7) and 8 features that take from it (3 of them only through `LibraryService`). Two packages would split along: navigation and the listing (`nav`, `library`, `search`, `searchindex`, `media`, `walks`, `libdirs`, `exclusions`, `away`) and the file operations (`transfers`, `fileops`, `pins`, `views`, `collections`, `prune`, `purge`); inferred, not counted per half.

Ties, computed:

- uses of feature F20-outside (6): `Core.applySentence` (search.go), `Core.listedLike` (library.go), `Core.meaningSources` (search.go), `Core.shownOnly` (media.go), `Core.sizeCounts` (library.go), `sentenceOf` (library.go)
- uses of feature F21-exchanges (1): `Core.heldReason` (transfers.go)
- uses of feature F23-folderimport (5): `Core.folderImport` (transfers.go), `Core.importsDrop` (transfers.go), `folderImports.arrived` (transfers.go), `folderImports.finished` (transfers.go), `folderImports.keep` (transfers.go)
- uses of feature F24-thumbwork (3): `Core.dropStored` (prune.go,purge.go,transfers.go), `adapterName` (library.go), `backlogRetry` (searchindex.go)
- uses of stays C-describe (1): `Core.description` (library.go)
- uses of stays C-tags (4): `TagService` (media.go), `tagError` (media.go), `tagName` (collections.go,views.go), `tagVocab.core` (media.go)
- uses of stays surf (7): `Core.loadShowAppFiles` (libdirs.go), `Core.loadShowHidden` (libdirs.go), `Core.sentLines` (library.go), `SettingsService` (exclusions.go), `SettingsService.core` (exclusions.go), `keyAllowDelete` (transfers.go), `keyTabs` (prune.go)
- used by base (steps 4 to 9 cut it): LibraryService, LibraryService.core
- used by feature F15-origins (2): `LibraryService` (identity.go,missing.go), `LibraryService.core` (identity.go,missing.go)
- used by feature F18-undo (6): `Core.fileAndPath` (undofiles.go), `Core.indexChanged` (undo.go), `Core.renameDir` (undofiles.go), `Core.renameFile` (undofiles.go), `Core.rowsIn` (undofiles.go), `listOut` (undo.go)
- used by feature F19-duplicates (2): `LibraryService` (duplicatecopy.go,duplicatekeeponly.go,duplicates.go), `LibraryService.core` (duplicatecopy.go,duplicatekeeponly.go,duplicates.go)
- used by feature F20-outside (4): `Core.listed` (sentence.go), `Core.nameError` (outsidesave.go), `kindsWithin` (sentence.go), `maxFreeName` (outsidesave.go)
- used by feature F21-exchanges (1): `Core.addLibrary` (import.go)
- used by feature F22-metafiles (3): `LibraryService` (metadata.go), `LibraryService.core` (metadata.go), `orEmpty` (metadata.go)
- used by feature F23-folderimport (6): `Core.exists` (folderimportplan.go), `Core.rowsIn` (folderimportrun.go), `FileOpsService` (copyup.go), `FileOpsService.core` (copyup.go), `errBadChoice` (copyup.go), `transferError` (folderimport.go)
- used by feature F24-thumbwork (1): `awayIn` (backlogjob.go,hasher.go)
- used by C-describe (2), export only: `awayIn`, `rowMatch`
- used by C-review (1), export only: `orEmpty`
- used by C-tags (2), export only: `Core.filterQuery`, `withoutTagFilters`
- used by assembly (11), export only: `Core.Index`, `Core.Walks`, `Core.transferLine`, `Core.walkSkips`, `NewPruner`, `NewPurger`, `SearchIndexer`, `Walks`, `newWalks`, `pinEvents`, `pinEvents.emit`
- used by surf (13), export only: `Core.ScanLibrary`, `Core.addLibrary`, `Core.filterQuery`, `Core.libraryDirs`, `Core.listed`, `Core.removeLibrary`, `Core.rules`, `LibraryService`, `LibraryService.Detail`, `LibraryService.core`, `errNotInLibrary`, `orderIn`, `orderOut`

Tests, computed:

- aimedium_test.go: C-tags F18-undo T:C-describe T:C-tags
- away_jobs_test.go: F24-thumbwork T:F24-thumbwork T:surf
- away_test.go: surf
- browse_test.go: surf
- exclusions_test.go: T:surf surf
- fileops_test.go: 
- libdirs_test.go: C-roles surf
- media_test.go: T:C-describe T:C-tags
- navopen_test.go: surf
- newfile_test.go: F18-undo F21-exchanges T:F21-exchanges
- pins_test.go: T:surf surf
- prune_test.go: F24-thumbwork T:F24-thumbwork surf
- search_test.go: 
- transfers_test.go: F24-thumbwork T:F24-thumbwork surf
- walks_test.go: surf
- => 2 move cleanly, 13 reach across

Size: the largest loosen (66 methods, 27 names out). Effort about 8 h, two merges, maybe three. 2 of 15 tests move cleanly (`fileops_test.go`, `search_test.go`).

## After step 25: what stays in `internal/app`

Inferred from the groups (lines computed per file, without tests):

| Part | Files | Lines |
|---|---|---|
| Surfaces: `app`, `settings`, `itemorder`, `jobs`, `pauses` (without the rule types), `workagain`, `worklogread`, `jobfailures`, `assistant*` (7), `commandline`, `commandrestore`, `shapes`, `privacy`, `about`, `routes`, `trayapi`, `filedrag` (`ownerpause.go` leaves with step 24) | 23 | about 4,190 |
| The service methods split back from features: `SettingsService` (18 methods from 6 files), `AppService` (8 from 3), `LibraryService` (library, search, duplicates, origins, delete: about 29), `metadata.go` | about 6 new or kept files | about 900 |
| Centre: tags 11 files (2,651), review and merge 7 (2,026), classifier, census, comparison 6 (1,814), match by face 5 (1,603), roles and worker 5 (1,197), describe, descriptions, caption match, model servers 26 (6,309) | 60 | 15,600 |
| Assembly: `core.go` (the `Core` struct, `NewCore`), the `Use…` setters, `jobhooks.go`'s centre part (`Merge`, `Census`, `Classifier`, `Comparison` lines), `forwards.go` until its last user leaves | 3 | about 600 |
| Total | about 92 | **about 21,300** (ADR: about 20,000) |

The centre's ties, computed (distinct names the row's files use of the column's, product code):

| uses ↓ / of → | tags | review | classifier | faces | roles | describe | out total |
|---|---|---|---|---|---|---|---|
| tags | | 7 | 11 | 2 | 0 | 3 | 23 |
| review | 16 | | 10 | 0 | 2 | 17 | 45 |
| classifier | 3 | 2 | | 5 | 4 | 6 | 20 |
| faces | 4 | 1 | 9 | | 2 | 6 | 22 |
| roles | 0 | 4 | 4 | 0 | | 20 | 28 |
| describe | 4 | 2 | 3 | 3 | 3 | | 15 |
| in total | 27 | 16 | 37 | 10 | 11 | 52 | **153** |

- 12 of the 15 pairs tie both ways; faces and review, faces and roles one way; tags and roles not at all.
- The centre uses the features (handed if it were divided; free while it is `internal/app`): describe uses thumbwork 12, governor 4, outside 4, browse 2, exchanges 1; faces lookalikes 6, outside 1; roles governor 2, thumbwork 2, undo 1; tags browse 2, lookalikes 1, outside 1; review lookalikes, origins, exchanges, browse 1 each; classifier thumbwork 2, data folder 1.
- The features use the centre (each a func handed in its loosen): 41 names in all (13: 2, 15: 1, 18: 10, 19: 1, 20: 5, 21: 2, 22: 4, 23: 11, 24: 9, 25: 5; computed above per step).
- The surfaces use the centre: describe 11, tags 9, roles 5, review 2.
- The assembly reaches the centre hardest: describe 26 names, classifier 19.

First read, inferred: divided into its six parts the centre would need about 150 handed funcs, describe alone taking 52 and roles and review leaning on it with 20 and 17. That is the "four packages joined by fifty funcs" the ADR calls worse, three times over. The plain statement that it stays one package is what the numbers support; the only part with a single strong partner is roles (28 of its 28 names out go to describe, review and the classifier, 20 to describe), so roles plus describe is the one merge worth counting again if a division is ever wanted.

## What steps 4 to 9 must leave for the features

Computed from the `Core` fields and helpers the features use; assumptions of this inventory, worth checking against the steps 4 to 9 agent's result:

- **Base fields beyond §2's list**, used by three or more groups and of no feature's type: `Run` (8 groups), `Vectors` (7), `life` (6), `undo` (6), `emit` (9), `Transfers` (4), `Held` (3), `views` (3), `colls` (3), `Texts` (2, data folder and tags), `Gate` (window and the app). `Open` is a `scans` type used only by browse. Fields whose type is a feature's (`Thumbs`, `Backlog`, `Cleanup`, `Copies`, `Governor`, `Sources`, `Palettes`, `Sequences`, `Lookalikes`, `Outside`, `Integrity`, `Folder`, `Tray`, `Lifetime`, `Autostart`, `Updates`, `Walks`, `Index`, and the unexported `exch`, `look`, `folderImport`, `icons`, `dupes`, `storage`, `pins`, `fileLog`) go to their feature's struct, and `Core` holds the feature.
- **Helpers in `core.go` that are a feature's**: `folder`, `changeFolder`, `owner` read `DataFolder` (step 17's).
- **`delete.go` in the base** (step 9) holds `LibraryService.Delete`, which cannot be in `base`; and it needs `deleteAllowed` (duplicates) and `keyAllowDelete` (settings).
- **`job` (step 4)** should take `retryReason`, `progressEvery` beside `backlogIdle`, `backlogRetry`, `pausableKinds`: describe and the classifier use them.
- **`apptest` (step 5)**, computed from the helpers tests use across groups: the ADR's five (`tctx` 27 groups, `must` 22, `eventually` 12, `events` 12, `reason` 13) and `aRun` (20), `newCore` (17), `opened`/`openRoot` (9), `code` (5), `write` (4), `allowDelete` (4), `free`, `exists`, `wantReason`, `lineIn` (3 each). The feature rigs (`modelRig` 10 groups, `backlogTest` 8, `fakeMaker` 7, `transferRig` 3, `exportRig` 3, `mergeRig`, `dupLib`, `searchRig`) belong to features; tests using them stay in `internal/app`.

## Effort and tests, all steps

| Step | Lines / files | `Core` methods | Ties to cut (out, computed) | UI import lines | Tests: clean / reach across (computed) | Effort (inferred) |
|---|---|---|---|---|---|---|
| 10 updates | 1,092 / 5 | 1 | 1 (to base) | 1 | 1 / 0 | 1 to 1.5 h, one merge |
| 11 governor | 938 / 3 + `pauses.go` types | 2 | 2 (`SettingsService` split) | 0 | 0 / 3 | 1.5 h, one merge |
| 12 window | 584 / 4 | 14 | 1 (to base) + `Gate`, `Transfers` in base | 0 | 0 / 3 | 1.5 to 2 h, one merge |
| 13 lookalikes | 1,181 / 4 (+ `FindSimilarFace`) | 20 | 4 + about 10 to base or `apierr` | 2 | 0 / 4 | 3 h, **two merges** |
| 14 palettes | 329 / 3 | 3 | 3 (2 to base after 13) + `SettingsService` split | 1 | 0 / 2 | 1 h, one merge |
| 15 origins | 1,039 / 5 | 16 | 5 + `LibraryService` split | 1 | 3 / 3 | 2.5 to 3 h |
| 16 sequencing | 1,062 / 4 | 11 | 3 (all to base) | 1 | 0 / 3 | 2 h |
| 17 startup + datafolder | 3,193 / 18 | 11 | 9 + `AppService`, `SettingsService` split, `copyKind` | 5 | 6 / 5 | 4 to 5 h |
| 18 undo | 923 / 4 | 19 | 23 (13 features, 10 centre) | 3 | 0 / 2 | 3 to 4 h |
| 19 duplicates | 807 / 4 | 18 | 16 + `LibraryService` split | 0 | 0 / 3 | 2 to 3 h |
| 20 outside | 991 / 6 | 11 | 16 (4 to base after 13) | 1 | 0 / 3 | 2 to 3 h |
| 21 exchanges | 2,408 / 11 | 66 | 17 | 1 | 1 / 1 | 4 to 5 h |
| 22 metafiles | 1,291 / 5 | about 22 | 13 | 1 | 0 / 2 | 2.5 to 3 h |
| 23 folderimport | 1,588 / 8 | 32 | 26 (11 of tags) + `FileOpsService` split | 1 | 0 / 3 | 3 to 4 h |
| 24 thumbwork | 3,774 / 17 | 20 | 16 (2 gone with `ownerpause.go`) + `SettingsService` split | 0 | 1 / 11 | 6 to 8 h |
| 25 browse | 3,487 / 16 | 66 | 27 + `SettingsService` split; `LibraryService` stays | 7 | 2 / 13 | about 8 h |
| **Total** | | | | **25 of 55** | **14 / 57** | **about 50 h** |

The plan's "about 1 day" for block 4 assumes three steps at a time; at about 50 hours of work, three in parallel is still two to three days, and that is before the tests that reach across (57 files) are moved, rewritten or left in `internal/app` on purpose.
