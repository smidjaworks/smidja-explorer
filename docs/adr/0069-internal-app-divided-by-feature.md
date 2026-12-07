# 0069: `internal/app` divided by feature, from the edges in

Status: Accepted. Steps 1 to 24 of §6 are done (the leaves `apierr`, `event`, `setting`, the page helpers in `internal/conv`, `job` with the work log, `apptest`, `scans`, `counts`, the base: its fields, steps, actors, file dialog, scratch files and shared reads, and the features `updates`, `governor`, `window`, `lookalikes`, `origins`, `sequencing`, `datafolder`, `undo`, `thumbwork`, `palettes`, `duplicates`, `outside`, `folderimport`, `exchanges` and `metafiles`); the order in §6 is the plan for the rest. Builds on the one `Job` and `JobRunner`, the shell's `assemble` and the narrow stores of the jobs, and adds rules to the linter beside those of [0050](0050-one-gateway-for-file-operations.md).

## Context

`internal/app` is one flat package. Counted on `main` with `go/types`, each use of a name declared in another file of the package:

- **Size.** 230 files and 49,233 lines without the tests; 157 test files, 29,523 lines. The next largest package, `internal/library/sqlitelib`, has 10,621.
- **One struct.** `Core` (`core.go`) has 83 fields and 519 methods in 131 files; 28 of them are `Use…` setters. 220 of the methods are called from a file other than their own.
- **The services.** 33 service types are in the package; 31 hold `*Core` (`TagService` through `tagVocab`), `LanguageService` and `StartupService` do not. They have 371 exported methods and reach `.core.` 837 times, `.core.Lib` 197 of them. The shell registers them in `shell.go` and `startup.go`, with `models.NewService` beside them.
- **What everything uses.** `errors.go` is used by 110 files (`storeError` 66, `fail` 51, `errNotBuilt` 47); the job files by 80; `steps.go` and `actors.go` by 54; the settings helpers of `settings.go` by 44 (`readSetting` 29, `writeSetting` 27); the event types (`hub.go`, `hooks.go`, `published.go`, `gate.go`) by 36. Of `Core`'s own methods: `put` and `inStep` 17 files each, `vocabulary` 16, `showsHidden` 13, `tagStep` 9.
- **The ties.** A file uses a name declared in another file 4,278 times, counting each file and name once. 2,047 of them go to or from those shared helpers, 1,464 stay inside one cluster of files (1,136 of them unexported names) and 767 cross from one cluster to another.
- **The tests.** All are `package app`. They share 280 helpers: `tctx` (`actors_test.go`) in 113 files, `must` (`identity_test.go`) in 77, `newCore` (`browse_test.go`) in 49. 57 test files use an unexported name of a cluster other than their own.
- **Who else imports it.** The root package (120 names of `app.`, 18 assignments to a field of `Core`), `cmd/measure` (`NewCore`, `NewNavService`, `NewLibraryService`, `NewSettingsService`, `NewWorkerHost`, `Backlog`) and `cmd/modelrig` (`NewCore`, `NewModelRoles`, `NewLookalikeService`, `WorkerRunners`, `MergeModels`, `RecordVersion`, `DefaultBackgroundRules`).
- **The UI.** `wails3 generate bindings -clean=true` writes `frontend/bindings/` on every build; it is not in git. A service's file is named by its package path and type (`bindings/reflib/internal/app/pinservice`), and each call goes by an ID made from them. 41 modules of `frontend/src/api/` import those files in 55 lines; no other code does, and no test names one. The DTOs come from `bindings/reflib/internal/api/models`.
- **The traffic.** In the last seven days 199 commits and 115 merges touched the package.

The clusters, by file name, with the names each uses of another cluster (out) and the names others use of it (in), once the helpers of §3 are below them:

| Cluster | Lines / files | Out | In |
|---|---|---|---|
| updates (`update*`) | 1,092 / 5 | 0 | 0 |
| governor (`governor*`, `limits`) | 938 / 3 | 0 | 5 |
| window (`tray`, `lifetime`, `autostart`, `windowplace`) | 584 / 4 | 0 | 0 |
| look-alikes (`lookalike*`) | 1,181 / 4 | 1 | 10 |
| sources (`sources`, `sourceapi`, `batchlist`, `missing`) | 945 / 4 | 4 | 13 |
| palettes (`palette*`, `recentcolours`) | 329 / 3 | 4 | 1 |
| sequences (`sequence*`) | 1,062 / 4 | 4 | 2 |
| data folder, start, copies, storage | 3,181 / 18 | 7 | 7 |
| duplicates (`duplicate*`, `delete`) | 958 / 5 | 10 | 20 |
| outside and sentences (`outside*`, `sentence`, `sizesearch`) | 991 / 6 | 10 | 12 |
| thumbnails, backlog, clean-up, stand-ins, repair | 3,418 / 15 | 12 | 30 |
| export and import | 2,408 / 11 | 13 | 12 |
| metadata files | 1,404 / 6 | 19 | 2 |
| import from a folder | 1,588 / 8 | 20 | 4 |
| undo and the file log | 914 / 4 | 24 | 5 |
| browse (library, nav, search, pins, views, collections, transfers, file operations, walks) | 3,347 / 15 | 24 | 37 |
| **the centre**: tags 2,434 / 10; review, suggest and merge 2,087 / 8; classifier, census, comparison 1,792 / 6; match by face 1,248 / 4; roles and worker 1,300 / 6; describe, descriptions, caption match, model servers 6,241 / 26 | 15,102 / 60 | 17 to 54 each | 6 to 72 each |
| the surfaces over many features: `app`, `settings`, the Queue (`jobs`, `pauses`, `ownerpause`, `workagain`, `worklogread`, `jobfailures`), the assistant (`assistant*`, `commandline*`, `shapes`, `privacy`), `about`, `routes` | about 4,200 / 21 | reach 16 clusters | n/a |

The centre is one knot: review uses 20 names of describe and 14 of tags; roles 29 of describe and 12 of the classifier; tags 9 of the classifier and 6 of review; the classifier and the match by face use each other.

## Decision

**`internal/app` is divided by feature: one package holds a feature's job, its service and its helpers. Below the features are four small packages every feature uses and a base that replaces `Core` as what a service is given. `internal/app` itself stays as the place where the features are put together, with the few services that span them. The move goes from the edges in, one feature per change; the centre is not divided by this record.**

### 1. The packages

```
internal/app/            Core as the assembly, the Use… wiring, and the surfaces over many features
internal/app/apierr/     the errors the UI gets
internal/app/event/      Emit and the ways an event is sent
internal/app/setting/    the typed read and write of a setting
internal/app/job/        Job, the runner, its plan, the Queue's board and lines, the loops
internal/app/scans/      the walks and the watches of the library folders
internal/app/counts/     the held counts (ADR 0051)
internal/app/base/       Base: what every feature is given
internal/app/apptest/    what the tests of all of them share
internal/app/feature/<name>/   one feature
```

A feature's package is named by the owner's word for it, and never by the name of the pure package it uses, since it imports that one: `lookalikes` (over `internal/lookalike`), `duplicates` (over `internal/dupes`), `palettes`, `sequencing`, `origins` (over `internal/sources`), `updates`, `exchanges` (over `internal/exchange`), `thumbwork` (over `internal/thumbs`), `governor`, `window`, `datafolder`, `startup`, `undo`, `metafiles`, `folderimport`, `outside`, `browse`.

By feature, not by layer. A feature's service and job share state and unexported names (1,136 uses inside the clusters), so a `services` package beside a `jobs` package would cut through the strongest ties and export all of them, and would leave two packages of over 20,000 lines each.

### 2. What becomes of `Core`

`Core` stays in `internal/app` and becomes the assembly: it embeds `*base.Base` and holds each feature. It keeps `NewCore` and the `Use…` setters, which hand the features to one another. No feature sees it. The shell, `cmd/measure` and `cmd/modelrig` go on building through `app.NewCore`.

`base.Base` holds what today's `Core` holds for everyone and nothing of one feature:

- the stores and the machine: `Lib`, `Vectors`, `Files`, `Plat`, `Scan`, `DataDir`, `Version`, `Run`, `Pick`, `PickFile`, `StepLine`, `Transfers`, `Sent` (the sent list, which the updates, the models and the pictures from a browser record in);
- the events and the jobs: the emitter, read at the time of each call (`Send`: a job wired before the emitter was set still sends through it), the gate (`Gate`), the hubs (`TagsChanged`, `SourcesChanged`, `SequencesChanged`), the changes of the undo list, the saved views and the collections (`undo`, `views`, `colls`), the hooks (`embedded`, `rolesChanged`, `mergeDue`), `Runner`, `Jobs`, `Problems`, the jobs' group (`life`), `Scans`, `Counts`. `Held` (the look-alikes, outside and the faces read it, through the reads by likeness of `base/likeness.go`); `Texts` and `TextHeld` stay on `Core` and are handed to the features that read them;
- the reads and helpers used across clusters: the undo steps (`steps.go`: `inStep`, `asStep`, `fileStep`, `stepOf`), the actors (`actors.go`), `put`, `showsHidden`, `file`, `dir`, `fileRow` with `animMs` and `shownByWebview`, `rows` with `rowsWith`, `rowFiles`, `withFailures`, `withTags` and `withSequences`, `vocabulary`, `embedder`, the file dialog (`filedialog.go`; its `pickFile` is `ChooseFile`, since the field `PickFile` is promoted too), the scratch files (`scratch.go`), the trip to the recycle bin (`delete.go` with `deleteAllowed` and `keyAllowDelete`, without `LibraryService.Delete`, which is browse's), `writeReplace`, `ms`.

Not in the base, though one feature or two read them through it today: `tagStep` and `tagArg`, which only tags and review use, stay in the centre; `Work` is the Queue's and the roles'; `Described`, `textsRead` and `facesRead` the centre's; `ThumbsReady` the assembly's; `Clip` browse's; `filePath`, `paths`, `dirNodes` and the other reads of folders in `core.go` browse's; `folder` and `changeFolder` the data folder's; `notUndoable` the origins'. `keyed`, `pageLimit` (`conv.Limit`) and `pageOf` (`conv.Window`) are in `internal/conv`, since `job` and `counts`, below the base, need them. What the base needs of a feature is handed to it as a func: the thumbnails' version for `fileRow`, and `exportFolder` for the file dialog.

A helper goes into the base when three or more features use it and it needs only what the base has. `Base` can name no feature's type, since its package imports none (§4): that is what keeps it from growing into the next `Core`.

A feature's package has one struct of its own. It embeds `*base.Base`, so `k.Lib` and `k.Files` read as before, and it holds the feature's state that `Core` holds today (`exch`, `look`, `folderImport`, `dupes`, `storage`, `Lookalikes`, `Updates`, ...) and the funcs of other features it is handed. The feature's helpers, `Core` methods today, become its methods. Its service is a struct over it and keeps its type name (`PinService`); its job takes the narrow stores it takes today. The struct is not registered with Wails, so its exported methods, which `internal/app` and the shell call, are not callable from the UI.

```go
package sequencing

// Feature is the sequences of the library: the job, the answers, the list.
type Feature struct {
	*base.Base
	Job *Sequences
	// Places are the sites and posts of files; the assembly sets it.
	Places func(ctx context.Context, files []c.FileID) (map[c.FileID]api.Place, error)
}

// SequenceService is api.SequenceAPI.
type SequenceService struct{ f *Feature }
```

**What a feature needs of another feature, it is handed.** The assembly sets a func on it, as `Backlog.Skip`, `Counts.hidden` and `Describe.UseGovernor` are set today, or adds a hook on the base for a thing many are told of (`mergeDue` becomes one; `vocabularyChanged`, which only undo is told of outside the centre, is a func handed to undo). The types in such a func are `contracts`, `api` or the base's. No interface is declared for it: an interface is for an implementation that is swapped or faked, and these are not. Two features that need each other in many places are one feature and one package.

### 3. The shared leaves

| Package | Takes | May import (of `internal/app`) |
|---|---|---|
| `apierr` | from `errors.go`: `New` (`fail`), `WithDetail`, `Store` (`storeError`), `Disk` (`diskError`), `FileFault` and the 14 constructors more than one cluster uses, named without `err` (`FileUnknown`, `FolderUnknown`, `TagUnknown`, `TagNameEmpty`, `TagNameTaken`, `TagNameAmbiguous`, `TagKindUnknown`, `TagNotCharacter`, `AliasEmpty`, `NameTaken`, `PathNotFull`, `NotBuilt`, `CopyFailed`, `ModelNotReady`); `AuditRefused` and `AuditUnwritten` from `filelog.go`, which `WithDetail` and `Disk` read. The 31 constructors one cluster uses are in the file of that cluster that uses them | nothing |
| `event` | `Emit` (`app.go`), `IDHub` with `HubEvery` (`hub.go`), `Hooks` (`hooks.go`), `Guarded` and `Published` (`published.go`), `Sequence` and `Throttle` (`background.go`), `Change` (`changeEvent` of `steps.go`), `Gate` (`gate.go`); their methods, and the fields set from outside (`Throttle.Every`, `Throttle.Last`, `Change.Name`, `Change.Emit`), are exported. `listed`, what a walk listed, was in `hooks.go` and is the scans' (`scans.go`) | nothing |
| `setting` | from `settings.go`: `Read` (`readSetting`), `ReadOr`, `ReadOffered`, `Write`, `VersionIs` (`storedVersionIs`), `Names` (`storedNames`); `parsedOr`, which only `ReadOr` uses, stays unexported in it | nothing |
| `job` | `job.go`, `jobrunner.go`, `jobplan.go`, `jobparts.go`, `jobboard.go` (with `JobBoard.Running` of `updatesinstall.go`), `jobline.go`, `jobsettle.go`, the rest of `background.go` (`group`, `periodic`, `jobLoop`, `turn`, `sleep`, `heavyHeld`), `runState` and `oneRun` (`published.go`), `problems.go`, `JobBoard`'s and `JobLine`'s part of `jobhooks.go`: about 1,770 lines; then, as step 4b, `worklog.go` with `WorkLog`'s methods of `worklogread.go` (`WorkService` stays) | `apierr`, `event`, `setting` |
| `scans` | `scans.go`, `watches.go`, `openwatch.go`, and `Scans`' methods in `jobhooks.go` | the four above |
| `counts` | `counts.go`, `countheld.go`, `countsview.go`, `countsreview.go` | the four above |
| `base` | §2 | all of the above |
| `apptest` | `tctx`, `must`, `eventually`, `events`, `reason`, `aRun`, `code`, `free`, `exists`, and, once the base is there, a base on the in-memory library and the fakes; `newCore` stays in `internal/app`, since it builds a `Core` | all of the above; imported only by tests |

All of them import `contracts`, `api`, `conv` and the pure packages freely. `keyed`, `pageLimit` and `pageOf` moved into `internal/conv` first (step 3½, `Keyed`, `Limit`, `Window`), since `job` and `counts` use them and sit below the base. A test inside `apierr`, `event`, `setting` or `job` cannot use `apptest`, which imports them: it has the few helpers it needs beside it (`event/helpers_test.go`), or is a test of the package from outside (`package event_test`). `job` loses its ties upward first: the runner's `holds` names `*Backlog` and becomes a func of the kind with the governor; `backlogIdle`, `backlogRetry` and `pausableKinds`, the backlog's constants, and `retryReason` and `progressEvery` move into `job`; `JobBoard.Running` moves from `updatesinstall.go` to `jobboard.go`. `WorkLog` moves later (step 4b): it needs eleven more exported names and `queueRoles` of describe. The rest of `jobhooks.go` is methods of `Merge`, `Census`, `Classifier`, `Cleanup` and `Comparison`; each goes where its type goes.

### 4. The rules, held by depguard

Five rules in `.golangci.yml`, each a prefix to deny over a set of folders, as the present ones are. A rule is added when its first package is; `app-leaves` is there, over the three leaves, which also keeps them from importing one another, `app-job`, over `job`, `scans` and `counts`, `app-base`, over the base, and `app-features`, over the features. How depguard matches was tried with lint on packages made for it: a denied `pkg` is a prefix, so `reflib/internal/app` is the package and all below it; a trailing `$` makes it that package alone (`reflib/internal/app$` reports an import of the assembly and passes one of `reflib/internal/app/apierr`); a glob in `files` that begins with `!` takes its files out of the rule. A rule's `files` name the folder with `**/internal/app/<name>/**`, tests included.

| Rule | Files | Denied |
|---|---|---|
| `app-leaves` | `internal/app/apierr`, `event`, `setting` | `reflib/internal/app` and all below it |
| `app-job` | `internal/app/job`, `scans`, `counts` | `reflib/internal/app$`, `reflib/internal/app/base`, `reflib/internal/app/feature`, and `scans` and `counts` each other |
| `app-base` | `internal/app/base` | `reflib/internal/app$`, `reflib/internal/app/feature` |
| `app-features` | `internal/app/feature/**` | `reflib/internal/app$`, `reflib/internal/app/feature`: a feature imports the leaves and the base, never the assembly and never another feature |
| `test-support` (the present rule) | everything but tests | `reflib/internal/app/apptest` joins its list |

Only `internal/app`, the root package, `cmd/measure` and `cmd/modelrig` import a feature. The features sit in one folder so that one line holds the rule and a new feature needs no line. An exception is a feature left out of `app-features` by name, with its reason in the file and a line here; there is none.

### 5. The bindings, the tools and `internal/models`

- **The UI.** Moving a service moves its bindings file to `bindings/reflib/internal/app/feature/<name>/<type>service`. The type keeps its name, so the file keeps its name and only the folder changes: one to five import lines in that service's module of `frontend/src/api/`, in the same change. A path left stale fails the type check of `wails3 task lint`, since the old file is gone after `-clean=true`. The call IDs change with the path and are written by the same build. The DTOs do not move: `internal/api` is untouched, and so are the events and their names.
- **`cmd/measure` and `cmd/modelrig`** keep `app.NewCore` and change the import of each constructor in the change that moves it; `go build ./...` fails until they do. `cmd/measure` is built, never run, as a check ([0039](0039-measuring-performance-on-request.md)).
- **`internal/models`' service stays where it is.** It is already the shape decided here: the service beside the manager it serves, in a package that does not import `internal/app`. Moving it under `internal/app/feature` would put the manager above the runners `cmd/modelrig` and the worker's tests use.

### 6. The order

Each step is its own worktree, branch and merge. A step is done when the checks of [the structure plan](../structure-plan.md#the-checks-in-this-plan) pass and nothing a user can see has changed: no DTO, event, setting key, text or timing. They are cut to what a step can affect: always `wails3 task fmt`, `lint` and `build`; for a step that changes Go only, `go vet ./...`, `go test -short ./...` and the large-folder test of `sqlitelib`, without the worker's and the UI's tests and without running the app; for a step that moves a Wails service or touches `frontend/`, the whole `wails3 task test` and the app run on test folders (`REFLIB_DATA`, `REFLIB_PLACES`, `REFLIB_BACKGROUND=1`) with the moved service's screen opened; the whole `wails3 task test` once on `main` at the end of each block of the plan. The same change moves the tests, `AGENTS.md`'s table, the paths in `docs/` (96 mentions of `internal/app/` in 22 files) and the path list of `.golangci.yml` that allows `os.Remove` in named files of the package.

The leaves come first because every cluster uses them, and a feature that moves before them would have to import `internal/app`, which the rules forbid. Then the features with the fewest ties, so each step cuts few and the method is proved on small ones.

A feature moves in two merges. **Loosen**, still in `package app`: the feature gets its struct, its `Core` methods become that struct's, its ties to other clusters become funcs the assembly sets or names of the base. **Move**: `git mv` of its files and tests, the package clause, the qualified names, the constructors' callers, the UI's import lines; nothing else.

| # | Step | Files | Cuts first |
|---|---|---|---|
| 1 (done) | `apierr`; `reasons_test.go` and `uninstall_test.go`, which parse the package's own files, read the folders below too (`ownSources`) | `errors.go` (298 lines) to `apierr/errors.go`; the forwards in `forwards.go` | `errThumbSetting` to `thumbsettings.go`, and the 30 others of one cluster to theirs |
| 2 (done) | `event` | `hub.go`, `hooks.go`, `gate.go`, part of `published.go`, `app.go`, `background.go`, `steps.go` (about 500 lines); the tests of these alone go with them, with a recorder of their own (`helpers_test.go`) | the methods' and fields' exported names, by tool in one commit |
| 3 (done) | `setting` | part of `settings.go` (about 70 lines) | none |
| 3½ (done) | `internal/conv` takes `keyed` (`Keyed`) and `page.go` (`pageLimit` as `Limit`; `pageOf` is `Window`) | `page.go`, part of `convert.go`; forwards for `keyed` and `pageLimit` | none |
| 4 (done) | `job` | the files of §3 without `worklog.go`; first one commit of renames by tool of the unexported names the staying side reaches through a moved type | `holds`, the backlog's three constants, `retryReason`, `progressEvery`, `JobBoard.Running`; `ownerRuns` gets a constructor |
| 4b (done) | `job`, the work log | `worklog.go`, `WorkLog`'s methods of `worklogread.go` | `queueRoles` (`describeline.go`); before step 24 |
| 5 (done) | `apptest` | the helpers of §3, from `actors_test.go`, `identity_test.go`, `watches_test.go`, `browse_test.go` and the others that declare them | the six tests that read `events.got` or `events.mu` get a method first |
| 6 (done) | `scans`, then `counts` | 3 files, 555 lines; 4 files, 701 lines | `waitingNames` (`census.go`), `siteCounts` (`sourceapi.go`) |
| 7 (done) | `base`, the fields: `Core` embeds `*base.Base` | `core.go`; the 10 `&Core{…}` literals of four test files | none: the fields read as before through the embedding |
| 8 (done) | `base`, the steps and the actors | `steps.go` without `tagStep`, `tagArg` and `notUndoable`, `actors.go`, `scratch.go`, `filedialog.go`; `writeReplace` | `exportFolder` (`exportapi.go`) handed as a func; `pickFile` becomes `ChooseFile` |
| 9 (done) | `base`, the reads | of `core.go` `ms`, `shownByWebview`, `fileRow`, `animMs`, `dir`, `file`, `showsHidden`; `rows`, `rowsWith`, `rowFiles`, `withFailures`, `withTags` of `library.go`, `withSequences`; `put`; `embedder`; `vocabulary`; `delete.go` with `deleteAllowed` and `keyAllowDelete` | the thumbnails' version handed as a func; `mergeDue` becomes a hook |
| 10 (done) | `updates` | `updatefile.go`, `updates.go`, `updatesdownload.go`, `updatesettings.go`, `updatesinstall.go` | `sentlist.go` to the base (the updates, the models and the pictures from a browser all record in it); `UpdatesService` over the updates, not the core |
| 11 (done) | `governor` | `governor.go`, `governor_gpu.go`, `limits.go`, the rules' types of `pauses.go` (`BackgroundRules`, `Pauses`) | the three `SettingsService` methods of `limits.go` and the core's `loadLimits` and `PutLimits` stay in `internal/app` (`settingslimits.go`) |
| 12 (done) | `window` | `tray.go`, `lifetime.go`, `autostart.go`, `windowplace.go`; `trayapi.go` and `filedrag.go` are `AppService`'s and stay | `Window`, which `Core` embeds, holds the tray, the lifetime and the start with the system; the methods the surfaces call are exported |
| 13 (done) | `lookalikes` | `lookalike.go`, `lookalikeapi.go`, `lookalikecopies.go`, `lookalikewhy.go`; `LookalikeService.FindSimilarFace` of `facesapi.go` | the reads by likeness others use (`SimilarRows`, `SimilarIn`, `ScopeQuery`, `ReadIn`, `ScopedLimit`, `SimilarScope`, `KeepIn`, `SimilarQuery`, `EmbedderOrFail`) and `Held` to the base, `EmbedderNotInUse`, `NotEmbedded` and `NoFaceModels` to `apierr` (a first merge); handed by `UseLookalikes`: the duplicates groups and the copies that count as another (`duplicateCopies` goes to `duplicates.go`), the models' names, the search by face (`findSimilarFace` stays in `facesapi.go`); the tests that need the undo, the roles, the classifier or the duplicates stay in `internal/app` (`lookalikesuse_test.go`), on `apptest.LikeLib` as the feature's are |
| 14 (done) | `palettes` | `palettes.go`, `paletteapi.go`, `recentcolours.go` | none of the cuts first named: `Thumbs.Coloured` is set in `UsePalettes` and `SettingsService.lists` read by `SaveRecentColour`, both of which stay in `internal/app` (`palettesuse.go`); `PaletteService` over the base and the extensions the worker draws (`thumbwork.ProbedExts`), handed by the shell as the job's are; `PaletteOf` a function over the base for the assistants; the recent colours' read and next list exported (`StoredRecentColours`, `NextRecentColours`, `KeyRecentColours`); the test of a thumbnail coloured through the thumbnails' hook stays in `internal/app` |
| 15 (done) | `origins` | `sources.go`, `sourceapi.go`, `batchlist.go`, `missing.go`, `identity.go`, and `Origins` (`origins.go`) | `Scans.OnFound` and `Counts.Sites` are the base's; the places of the batches (`NewPlaces`, `PathOf`, `PlaceOf`, `SiteName`; the duplicates, the sequences and review read them too) to the base; handed: the clean-up's `dropStored` and the roles' `claimSettled` (by `NewCore`), `WriteFault` and the merge's kick (by `UseSources`); `LibraryService`'s five methods of the missing files and the choices stay in `internal/app` (`originsuse.go`) over the feature's |
| 16 (done) | `sequencing` | `sequences.go`, `sequenceapi.go`, `sequencelabels.go`, `sequencelist.go`, `sequencetable.go`, `sequenceexplain.go`, and `Sequencing` (`sequencing.go`), which the core embeds, with `Sequences` | `compareNames` to the base (`CompareNames`, the duplicates' list reads it too); `withSequences` is the base's (step 9); `errSequenceUnknown` to `apierr` (metafiles refuses with it); `StepFiles` exported for the export and the import; the tests' undo turns the step in the library, `UndoService` is the assembly's |
| 17 (done) | `datafolder`, one package for both (they use 33 of each other's names) | `startup.go`, `startcheck.go`, `startrestore.go`, `session.go`, `lastversion.go`, `dbupdate.go`, `webview.go`; `datafolder.go`, `movedata.go`, `logfile.go`, `language.go`, `copies.go`, `copiesapi.go`, `integrity.go`, `storage*.go`, and `Data` (`data.go`), which the core embeds, with `Folder` and its lock (`folder`, `changeFolder` move: only the data folder reads them), `Restart`, `ModelsDir`, `Integrity`, `Copies`; `copyKind` from `about.go`, `TakeImport` from `lastexport.go` | the clean-up's schedule (`Intervals`, `Due`, `WaitWhile`) to `job`; handed by `NewCore` for Settings › Storage: thumbs.db's bytes, the models a role keeps, textvectors.db's bytes and `duplicateGroups`; `AppService`'s eight and `SettingsService`'s six methods stay in `internal/app` as thin wrappers (`datafolderuse.go`); `DatabaseFiles`, `LogDir`, `LogName`, `CallFile`, `Session`, `Integrity`, `RecordVersion` exported for the shell, `about.go` and `cmd/modelrig` |
| 18 (done) | `undo`, with the file log | `undo.go`, `undofiles.go`, `filelog.go`, `filelogread.go`, and `Undoing` (`undoing.go`), which the core embeds, with the file log | how the other features' steps are turned is one table the assembly fills (`Turns`, `undouse.go`): whole steps by action (the duplicates' removal of copies), steps of files by action (the metadata files'), what is told after the rows of an action (the roles' rules, the split of a tag) and after an undo wrote some tables (the tags and the merge, the faces' groups, the look-alikes' answers, the examples, the search index); the renames of `fileops.go` are handed (`RenameAt`); `rowsIn`, `doomedAt` and `logError` to the base (`RowsIn`, `DoomedAt`, `LogError`), `errStepUnknown` to `apierr`; `StepOut`, `Leave`, `TurnRows` and `TurnDeletes` exported for the duplicates and the metadata files; the tests that need other features stay in `internal/app` (`undo_test.go`, `undouse_test.go`) |
| 19 (done) | `duplicates` | `duplicates.go`, `duplicatelist.go`, `duplicatecopy.go`, `duplicatekeeponly.go` (`delete.go` went to the base), with `filesOfGroups` and `duplicateCopies` (`Copies`) | the places of step 15 are the base's; handed: the origins' reading again of a kept file's sources (`Reread`); the undo of a removal (`turnRemoval`) stays in `internal/app` over the step actions the feature exports (`StepRemove`, `StepKeepOnly`); the look-alikes and Settings › Storage are handed `Groups` and `Copies`; `LibraryService`'s ten methods stay in `internal/app` (`duplicatesuse.go`) over the feature's; the list orders the exact groups first itself, without review's `cmpBool`; its three test files stay in `internal/app`, since they build the library through `NavService` |
| 20 (done) | `outside` | `outside.go`, `outsideapi.go`, `outsideread.go`, `outsidesave.go`, `sentence.go`, `sizesearch.go` (`outside_seen_test.go` is the file log's and stays) | handed by `UseOutside` (`outsideuse.go`), each read at the time of the call: the embedder in the classifier's role (`Classifier.Model`), the thumbnails' maker (`Thumbs.Maker`) and the browse's `nameError`; `Sentences`, the search by a sentence and by a size, made by `NewCore` with the core's `sentences` and handed the roles' registry, `TextHeld` and the browse's `listed`; `kindsWithin` not taken (the sentence's counts keep to the images themselves, `imagesWithin`); the route of the pictures stays the core's, over the exported `ServePicture`; exported for the browse, the centre and the assistants: `SentenceOf`, `ScaleOf`, `SentenceSource`, `MeaningSources`, `DescriptionsSource`, `ApplySentence`, `ListedLike`, `ShownOnly`, `SizeCounts`; the outside images' tests moved on a base-built rig, the assembly's wiring tested in `internal/app` (`outsideuse_test.go`), the sentence's and the size's tests, which go through the library's and the tags' services, stay there |
| 21 (done) | `exchanges` | `export*.go`, `import*.go`, `exchange.go`, `lastexport.go`, `unmatchedlist.go`, with the Queue's line of a run (`exchangeLine`, `exchangeEnded` of `jobhooks.go`) | handed by the assembly (`exchangesuse.go`), each read at its call: the backlog's hold (`Hold`), the health check's damage (`Damaged`, where `Integrity` was read), the start-up window's chosen export (`TakeImport`; `Session` was cut at step 17), browse's `addLibrary`, the merge's `VocabularyChanged` and kick, the hasher's `PreHashLimit` (`HashLimit`); exported for the metadata files, the folder import and the transfers: `Start`, `Set`, `Turn`, `Now`, `HeldReason`, `WaitHashed`, `ScanEnded`, `ListUnwritten`; `DefaultFolder` is the base's `ExportFolder`; `baseFacts` to the base (`FileFacts`: the export, the facts, the metadata files), `timeOfMs` to the base beside `Ms` (`TimeOfMs`); review keys its new tags by a `newTagKey` of its own, and the steps' files of a sequence are read here, not through sequencing's `StepFiles`. The export's tests moved on a rig built on the base, the MD5s stored at once from the disk and an undo turned in the library; the metadata files' tests keep the old rig in `internal/app` (`exportrig_test.go`) until step 22, and the generated files and the owner's work are `apptest`'s (`WriteFiles`, `PutWork`) |
| 22 (done) | `metafiles` | `metafiles.go`, `metafilescontent.go`, `metafilesplace.go`, `metafilesrun.go`, `metafilesundo.go`, `metafilesxmp.go`; `Metafiles`, a field of the core, over the base; not `metadata.go`, the viewer's panel and the photo's place (ADR 0067), which stays with `LibraryService` | handed by `useMetafiles` (`metafilesuse.go`), each read at the time of the call: the exchanges' run slot (`Exchanges.Start`, `Set`, `Turn`); the facts' `addFacts` (as `AddFacts`, the choices read as the parts wanted) and `placesOf`; undo's `leave` to the base (`base.Leave`), `doomedAt`, `deleteAllowed`, the step's and the store's errors were the base's and `apierr`'s already; the facts read the confirmed sequences through the exported `ConfirmedSequences`, and `captionText`, theirs alone, went to `facts.go`; the undo's table takes `StepMetadata` and `TurnMetadata`; the pure tests and the sequences' file names moved on a base-built rig, the writing's tests stay in `internal/app` (they read the facts and undo through the services) over the exported `TargetsOf` and `RunWriting` |
| 23 (done) | `folderimport` | `folderimport.go`, `folderimportdrop.go`, `folderimportmore.go`, `folderimportplan.go`, `folderimportresult.go`, `folderimportrun.go`, `lookfiles.go`, `copyup.go`; `Importing`, a field of the core, over the base with the import's state and the look's | handed by `useImporting` (`folderimportuse.go`), each read at the time of the call: the tags' `tagVocab` as `Vocab` (the tags, `match`, `tagName`), `newTag` and `vocabularyChanged`; the exchanges' hold (`heldReason`), their wait for the MD5s with the scans' end (`waitHashed`, `scanEnded`) and `listUnwritten`; the thumbnails' `HashFile`; the transfers' cancel with its error (`transferError`); the origins' `LabelLater`; `errBadChoice` to `apierr` (`BadChoice`), `importChunk` and `exchangeEvery` not taken (the feature's own `contentChunk` and `importEvery`, the same values), `knownKind` and `cmpErr` written out, `exists` its own; `FileOpsService`'s three calls of the copy from subfolders stay in `internal/app` (`folderimportuse.go`) over the exported `CopyUpPlan`, `StopLook`, `CopyUp`; the browse's transfers call `Arrived`, `Finished`, `Keep`, `ImportsDrop`, the assistants' privacy `LibraryRootOf`, the shell `TagLeftCopies`; the test of a late look moved with it, the others stay in `internal/app` (they run the transfer engine, the tags and the undo) |
| 24 (done) | `thumbwork` | `thumbs.go`, `thumbsettings.go`, `thumbwork.go` (now `Thumbwork`, which the core embeds, with `Thumbs`, `Backlog`, `Cleanup` and the icons' cache), `backlog*.go`, `cleanup*.go`, `standins*.go`, `hasher.go`, `vecrepair.go`, `vecsweep.go`, `icons.go`, `tilesize.go`, `animsweep.go`, `ownerpause.go` | `Describe.extractor` to `describejob.go`, beside `imageExtractor`, over the exported `StandIns`; the wiring with the `WorkerHost` (`StartThumbWork`) and `UseCleanup`, `UseHasher`, `UseAnimationSweep` and the Settings service's three calls stay with the core (`thumbworkuse.go`); the models' pause handed (`ModelsPause`); `reach` and `awayIn` to the base; `cleanupNext` to `cleanupsched.go`; the held models of the vectors' sweep a method (`HeldModels`); `lookMarker` builds its own payload. The tests that use the feature's own names (the turns, the sweeper, the hasher's pass, the stand-ins' sweep, the settings' keys, the backlog's one job) went with it on rigs built on the base; those that open folders, routes or services stay in `internal/app`, the stored keys there spelled out and the refill started through the settings; the moved files hashed by the origins is `hasheruse_test.go`, with the hasher running; the helpers both share are `apptest`'s (`FakeMaker`, `RawFile`, `SweepLib`, `PutThumbs`, `StoredIDs`, `PutVectors`) |
| 25 | `browse` | `library.go`, `nav.go`, `search.go`, `searchindex.go`, `pins.go`, `views.go`, `collections.go`, `transfers.go`, `fileops.go`, `walks.go`, `libdirs.go`, `exclusions.go`, `away.go`, `prune.go`, `purge.go` | 24 names of 12 clusters; divided into two packages if it loosens that way |

Steps 7 to 9 are the turn, done: a feature can now be written without `Core`. After step 25 `internal/app` holds the assembly, the surfaces and the centre: about 20,000 lines.

### 7. What is not done

- **The centre is not divided here.** Tags, review and merge, the classifier, the match by face, the roles and describe stay in `internal/app` until the steps above are merged. Then the ties are counted again and this record is edited with its packages, or with the plain statement that it stays one. A package of 15,000 lines whose parts call each other in both directions is one thing; four packages joined by fifty funcs would be worse than it.
- **The surfaces stay in `internal/app`.** `AppService`, `SettingsService` (one DTO over every feature's settings), the Queue's `JobService` (pauses and retries over every job) and the assistant with the command line (19 `Core` methods of 12 clusters, the widest reach) call many features by design, as the window does. In the assembly they may; as features they would each need an exception to the one rule.
- No DTO, event, contract, store or schema changes. No service is renamed. `internal/api`, `internal/models` and the root package are not divided.
- No test is rewritten to pass a border except as §8 says.

## Rejected

1. **Leaving it as it is.** Any of 371 exported methods can reach any of 83 fields, and nothing but reading tells what a feature depends on; the linter, which holds every other border of the module, has none to hold here. The package grows by a feature a day.
2. **One change that divides everything.** It would touch all 387 files while 199 commits a week land in them, could not be reviewed, and would have to cut the centre's knot before anything is known about cutting.
3. **By layer**, services apart from jobs: §1.
4. **An interface for every tie between features.** A hundred interfaces with one implementation each, against the rule that an interface is for what is swapped or faked. A func set at the assembly says the same with nothing to keep in step.
5. **Letting features import features in a set order.** It needs a list of allowed pairs in the linter that grows with every feature, and it lets the knot at the centre be moved as it is rather than cut. Handing over is one rule with no list. If handing over proves clumsy for a real pair, the exception of §4 is the way, one at a time.
6. **A package for each feature directly under `internal/app/`.** The rule "never another feature" would need every feature named in the linter, and a new one forgotten there would be unguarded.

## Risks

| Risk | Held by |
|---|---|
| An import cycle found in the middle of a move | The loosening is merged first, in `package app`, where no cycle can be. A feature is loose when the count this record was made with shows its files using only the leaves, the base and their own names. The move is then mechanical; the compiler refuses a cycle, so none can be merged |
| Tests that use unexported names across the new borders (57 files) | A test moves with the feature it tests and builds it on `apptest`'s base. A test that needs several features stays in `internal/app` and uses exported names. A name exported only for a test is not: the test is moved or asks through the service |
| Tests that read the package's own files (`reasons_test.go`, `uninstall_test.go`) silently reading less | They read every folder below `internal/app` through `ownSources` (`reasons_test.go`), which fails under 200 files or with none from a folder below; the scan of the refusals also counts a call of `apierr` |
| The bindings' paths | §5: the type check fails on a stale path; the app is started and the screen opened in every move |
| Feature work merged into `internal/app` every day | Whole files move with `git mv` and change little else in the same merge, so a merge of another branch follows the rename. A file added meanwhile lands in `internal/app`, still compiles there, and is taken by the next step. A leaf's move keeps the old names in `package app` as one-line forwards (`var storeError = apierr.Store`, `type guarded[T any] = event.Guarded[T]`, and the exported `Emit`, `Gate`, `NewGate`, `IDHub`, `NewIDHub` the shell and the tools use; a generic function has no value to assign, so `readSetting` and the like are one-line functions; all in `forwards.go`), so no other file changes that day; a file drops them when it moves, and the forwards go when the last does. Renames of methods (`send`, `wait`, `inStep`) are done by tool in one commit and merged at once. Conflicts are resolved in the worktree, never in the main checkout |
| `Base` growing into `Core` | It cannot name a feature (`app-base`); the three-users test of §2 for every addition |
| The move stopping half-way | Every step leaves a working tree with fewer ties than before; the state after any step is better than the start, and steps 1 to 9 pay for themselves in what the linter then holds |

## Consequences

- A feature's dependencies are its struct's fields: readable in one place, set in one place.
- The assembly grows: what was a call through `Core` is a line in a `Use…` setter. `shell_test.go`'s test of the graph gains the features' wiring.
- `internal/app` shrinks from 49,233 lines to about 20,000 by step 25, and its largest feature package is the thumbnails' at about 3,400.
- 25 steps, most of them two merges. The steps are independent of the feature work beside them and can stop after any one.
