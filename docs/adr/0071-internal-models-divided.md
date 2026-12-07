# 0071: `internal/models` divided: what runs a model below, the manager as a feature

Status: Accepted (the owner, 2026-12-07: the manager as a feature, `serve` its own package, steps 1 to 3 after the feature moves of 0069 and step 4 on a day with no faces work under way). Follows [0069](0069-internal-app-divided-by-feature.md) and replaces its §5 line that `internal/models`' service stays where it is and its §7 line that `internal/models` is not divided; both point here. Done: all four steps made, step 4 on 2026-12-07. Counted on `main` at `39a118c7`.

## Context

`internal/models` is one package. Counted with `go/types`, each use of a name declared in another file of the package, each file and name once:

- **Size.** 39 files and 7,577 lines without the tests; 22 test files, 4,685 lines. Beside it `modeltest/` (1,449 lines), `catalogue.json`, `licences/` and `testdata/known-answer/`, which `check.go` and `check_faces.go` embed.
- **Four parts by what the files do.** What runs a model: the catalogue, an entry's info, the registry, the worker runners (taggers, embedders, the face detector and recogniser), labels, texts, the state details' codes; 13 files, 2,062 lines. The model servers: `servers.go`, `server_runners.go`, `server_tasks.go`, `openai.go`, `hold.go`; 1,259 lines. The downloader: `download.go`, `fetchfile.go`, `part.go`, `httpclient.go`; 538 lines. The manager: `Manager` and its methods in 17 files (`manager`, `install`, `queue`, `pack`, `updates`, `check`, `check_faces`, `check_served`, `files`, `folder`, `move`, `byhand`, `status`, `screen`, `registry_entry`, `errors`, `service`); 3,718 lines.
- **The ties between them**, names one part uses of another:

| From \ to | runs a model | servers | downloader | manager |
|---|---|---|---|---|
| runs a model | | 6 (`answerError`, `vectorError`, `results`) | 1 (`PartName`) | 8 (`entryDir`, `Place`, `WriteProbe`, `ownFiles`, `producerOf`, `embeddedText`) |
| servers | 28 (the `ServerEntry`, `inputError`, `ownError`, `readyBatch`, `embedResult`, `schemeHTTPS`) | | 6 (`loopbackClient` and its limits) | 0 |
| downloader | 6 (`File` and four of its fields) | 0 | | 2 (`fileExists`, `userAgent`) |
| manager | 234 (129 names) | 7 | 30 (21 names) | |

  Every upward tie is a helper in the wrong file. The manager's downward ties are what it is for.
- **The plan's `fetch`.** The structure plan put `install.go`, `queue.go`, `pack.go` and `updates.go` with the downloader. They are methods of `Manager`: they use 131 names of the rest of the package (its lock, its rows, `begin`, `changed`, `setState`, `check`) and the rest uses 21 of theirs (`pump`, `queue`, `RuntimeParams`, `readyRuntime`, `checkJob`). Apart, they are a cycle.
- **`internal/api`.** 13 files import it, not the five the plan named: `service.go`, `screen.go`, `status.go` and `errors.go` (`details.go` does not), and eight of the manager's own, whose exported methods answer the screen's DTOs (`api.ModelsMove`, `api.ModelRemoval`, `api.ModelsFolder`, `api.CatalogueCheck`, `api.Features`), send `api.ModelsChanged` and fail with `api.APIError`; and `download.go`, for the sent list's three outcomes. Moving the service and its four files would leave nine.
- **Who imports it.** `internal/app`: 27 files and 11 tests, mostly `Role` (68 uses), `Registry` (19) and the servers (`LlamaServer`, `OwnServer`, `HoldServer`, the `NewServer…` runners, in `modelservers.go`, `modelserver_app.go`, `serverapi.go`, `describejob.go`, `describework.go`); the manager only in `modelroles_manager_test.go`, and the codes `DetailWaiting` and `DetailWaitingServer`. `internal/app/base` (`Registry`), `internal/app/job` (`Role`), `internal/app/feature/updates` (`FetchFile`, `WrongHash`, `PartName`, `File`), `internal/meaning` (`EmbedTexts`, `TextFailed`, `ErrNoAnswer`), `internal/uninstall` (`KnownFiles`), `cmd/rlsetup` (`FolderFrom`), `cmd/modeldocs` (the catalogue), `cmd/modelrig` (`NewManager`, `Runtime`, `Registry`, `When`, the catalogue), and the root package: `shell.go` makes the manager and registers `models.NewService`, `gateway.go` holds it, `shell.go` and `updates.go` take `ExternalClient`.
- **The UI.** The service is `Service` (13 methods of `api.ModelAPI`, 3 of `api.ModelScreenAPI`), the one service outside `internal/app`. Two modules import its bindings, `frontend/src/api/models.ts` and `roles.ts`, one line each: `bindings/reflib/internal/models/service`.
- **The tests.** The tests of the runners (`workers_test.go` and the three `real_faces*_test.go` and `real_test.go`, which run the real worker) use the runners alone, except `real_faces_check_test.go`, which runs the manager's face check. `registry_test.go` builds the registry through the manager (`newTestManager`, `Select`, `Reader`). `download_test.go` is mostly the manager's: 21 names of it and 15 of `manager_test.go`'s helpers; the manager's tests use 48 of its helpers back. `servers_test.go` uses two helpers of the manager's tests (`must`, `waitFor`) and one of the runners' (`ctxFor`).
- **The traffic.** 65 commits in the last seven days touched the package, nearly all of them the faces.

ADR 0069 §5 kept the service where it is: "Moving it under `internal/app/feature` would put the manager above the runners `cmd/modelrig` and the worker's tests use." The counts say the manager is above them already: it uses 129 of their names and they use none of its once the eight helpers of the table move. What the move must not do is take the runners with it.

## Decision

**`internal/models` keeps what runs a model. The model servers become `internal/models/serve` and the downloader `internal/models/fetch`. The manager, with its service, becomes the feature `internal/app/feature/modelmanager`. After it, nothing under `internal/models` imports `internal/api` or `internal/app`.**

### 1. The packages

```
internal/models/            the catalogue and its licence texts, an entry's info and load params,
                            the models folder's layout and names, the registry and its reader,
                            the worker runners (taggers, embedders, faces), labels, texts,
                            the known answers the checks run on, the state details' codes,
                            CatalogueURL
internal/models/serve/      LlamaServer, OwnServer, the server runners (captioner, embedder,
                            resolver, matcher), the OpenAI-style calls, the governor's hold
internal/models/fetch/      the part file, the fetcher, FetchFile, WrongHash, the client of the
                            internet; its own File, one download
internal/models/modeltest/  as today
internal/app/feature/modelmanager/
                            Manager: its rows and queue, download and install, the pack, the
                            catalogue's updates, the known-answer checks, the folder and its
                            move, removal, files put by hand, the screen's state, its errors;
                            and Service
```

`serve` imports `internal/models`; `fetch` imports nothing of it. A download needs a name, an address, a size and a SHA-256, so `fetch` has its own `File` and owns `PartSuffix`: the manager hands it a catalogue's file (`fetchable`). The app's own update hands it its installer as a `fetch.File`. The manager imports all three. `serve` and `fetch` do not import each other. `internal/models` imports neither; the root's `partSuffix`, which names the write probe and the parts the uninstaller knows, is held equal to `fetch.PartSuffix` by a test of the root. The manager's check of a served model runs through `serve`'s captioner and embedder, which it imports. (Between steps 2 and 4, while the manager was still in the root, the shell handed it those runners as funcs; step 4 dropped them.)

| Part | Files | Lines (tests) |
|---|---|---|
| `internal/models` | `catalogue`, `described`, `details`, `faces`, `info`, `labels`, `registry`, `runner`, `workers`, `texts`, `server_entry`, `ownlist`, `remote`; new: `layout.go` (from `folder.go`, `files.go`, `pack.go`, `byhand.go`, `install.go`, `part.go`), `licences.go` (from `pack.go`), `knownanswer.go` (from `check.go`, `check_faces.go`) with `testdata/known-answer/`, which it embeds, and `ReadInstalled` (from `registry_entry.go`) | about 2,600 (1,200) |
| `serve` | `servers`, `server_runners`, `server_tasks`, `openai`, `hold`, `loopback` (the loopback client, from `httpclient.go`) | 1,300 (650) |
| `fetch` | `download`, `fetchfile` (with `File`), `part` (with `PartSuffix`), `httpclient` (the external client and the user agent) | 520 (160) |
| `modelmanager` | `manager`, `install`, `queue`, `pack`, `updates`, `check`, `check_faces`, `check_served`, `files`, `folder`, `move`, `byhand`, `status`, `screen`, `errors`, `service`, `Manager.Reader` | 3,300 (2,600) |

`server_entry.go` stays with the catalogue: it is an entry's `server` part (`ServerSpec`, `LlamaArgs`, `ServerRunner`), validated with it. `details.go` stays: its codes are written by the checks and by `internal/app`'s `ModelServers.ForCheck`. `CatalogueURL` stays, so the documented `-X reflib/internal/models.CatalogueURL=…` of [build.md](../build.md) keeps its path; the manager reads it. `FolderFrom`, `KnownFiles` and `ProgramThere` stay, since `cmd/rlsetup`, `internal/uninstall` and `internal/app` read them and must not import a feature.

### 2. The cuts

Made first, in `package models`, where no cycle can be (step 1):

- The runners' shared helpers (`answerError`, `vectorError`, `results`) from `openai.go` to `runner.go`.
- `httpclient.go` in two: the external client stays, the downloader's; the loopback client and its limits go to `loopback.go`, the servers', with its test (`loopback_test.go`, was `httpclient_test.go`).
- The folder's layout to `layout.go`: `entryDir`, `Place`, `packDir`, `archiveDir`, `handDir`, `WriteProbe`, `partSuffix`, `manifestName`, `packRecord`, `fileExists`, `ownFiles`, and `FolderFrom` with `Settings`, `chosenIn`, `decodePath` and `ProgramThere`; the manager's methods of `folder.go` stay in it.
- The embedded licence texts and `embeddedText` from `pack.go` to `licences.go`; `readInstalled`, `withBuiltInFaces` and `producerOf` from `registry_entry.go` to `registry.go`, `Manager.Reader` left over them.
- The known answers to `knownanswer.go`: the embedded files of `testdata/known-answer/`, their types and readers (`readKnown`, `readKnownFaces`) and their sums (`knownImageSums`, `knownFaceSum`), from `check.go` and `check_faces.go`. `ownFiles` lists the check images a model's folder holds, and `KnownFiles` gives them to the uninstaller, so the root needs their names and SHA-256; the checks that run on them stay the manager's and read them from the root.
- `userAgent` to the downloader's `httpclient.go`. The downloader tells the sent list an outcome of its own (`outcomeFile`, `outcomeStopped`, `outcomeBadReply`, `outcomeUnreachable`, from `outcomeOf`; exported in step 3); the manager's `sentGot` names it with `api`'s codes, so `fetch` needs no `api`.

The step is done when the count of the Context shows no upward tie. Then each move is `git mv`, the package clause, the names exported, the qualified names and the callers. A name exported only because a sibling package now reads it is exported by tool in one commit of the move: 8 for `serve`, 17 and 8 fields for `fetch`, 48 of the root for the manager, two of them methods its moved registry tests read (`Detail…`, `ReadLabels`, `ReadInstalled`, `Merged`, `ErrNotNewer`, `CatalogueEntry.Served`, the known answers' types and readers, the layout's names, `FaceSpec.Detects` and `Recognises`). `makesVectors`, a method the manager declared on `CatalogueEntry`, became a func of the manager; `CatalogueURL`, declared in `updates.go`, went back to the root's `remote.go`.

### 3. The manager as a feature

`modelmanager` is a feature as 0069 §1 has them: its service beside the state it serves, never importing the assembly or another feature, held by `app-features`. It is named by the owner's word for it, the model manager, and not `models`, the package it uses.

- **It does not embed `base.Base`.** It takes its narrow `Store`, as a job does (AGENTS.md), and is handed what it needs as today: `Emit`, `Sent`, `CanLoad`, `Runtime`, `StateChanged`, `ServerFor`, `Imager`, `StopServers`. The base would hand it the whole library for nothing. It is the one feature without the base; the line of 0069 §2 that a feature embeds it gains "unless it uses nothing of it".
- **The shell still makes it** (`useModelManager`), and `Core` does not hold it; the root package and `cmd/modelrig` may import a feature (0069 §4). No feature imports it: the updates take `fetch`, the data folder and the clean-up are handed funcs as today.
- **The service keeps its name** (`Service`; 0069 §7: no service is renamed). Its bindings file moves to `bindings/reflib/internal/app/feature/modelmanager/service`: one import line in `frontend/src/api/models.ts` and one in `roles.ts`, in the same change. A stale path fails the type check of `wails3 task lint`. DTOs, events, setting keys (`models.folder`, the delete switch, the catalogue's address) and codes do not change.
- **The tests go with what they test.** The manager takes `manager_test`, `queue_test`, `updates_test`, `check_test`, `check_faces_test`, `check_served_test`, `byhand_test`, `move_test`, `pack_test`, `screen_test`, `download_test` without the fetcher's own cases, `registry_test`'s cases that build through the manager, and `real_faces_check_test.go`, which runs its face check on the real worker. `fetch` takes `part_test` and the fetcher's cases of `download_test` (the long reply, the part from elsewhere, `outcomeOf`'s), with copies of the three helpers they use (`sha`, `writeFile`, `partSize`); the stalled download's test runs the manager (`Download`, `Resume`) and stays with it and its `heldTimer`, which hands the fetcher an `AfterFunc`. `serve` takes `servers_test` and `loopback_test`, with the three helpers `servers_test` uses copied beside it. `described_test.go` stays in the root and uses three helpers of `updates_test.go` (`fetchedJSON`, `copyOf`, `mustBuiltIn`): they are copied beside it; the manager's `fetchedJSON` reads the root's `catalogue.json` from disk, the bytes the root embeds. The runners' tests, the real worker's ones included, stay in `internal/models`, and so does a test in the manager's files that makes no `Manager`: the built-in catalogue's (`catalogue_test.go`), the labels' (`labels_test.go`), the fetched rules on the built-in entries (`remote_test.go`), the face picture as a model's own file (`layout_test.go`), the conformance of the real face runners (`real_faces_test.go`) and the embedded images' sums (`knownanswer_test.go`, split from the test of the licences written, which stays with the manager). The registry's three cases that read through the manager move with copies of `fakeRunners` and `faceRunners`; the copied real-worker helpers (`modelsFolder`, `realSupervisor`, `gate…`, `facesFolder`) are beside the manager's real tests. The manager's test helper `serve` is `serveFile`, as `serve` is now an import of the package. 106 test functions before, 107 after (the one split), none lost.

### 4. The rules, held by depguard and forbidigo

| Rule | Files | Denied |
|---|---|---|
| `models-below` | `**/internal/models/**` | `reflib/internal/api`, `reflib/internal/app`: what runs a model knows nothing of the screens or the app |
| `models-root` | `**/internal/models/**` but `!**/internal/models/serve/**`, `!**/internal/models/fetch/**`, `!**/internal/models/modeltest/**` (test support with a fake model server over HTTP, held out of the app by `test-support`), `!$test` | `net/http`, `os/exec`: the root starts no program and makes no request |
| `models-parts` | `**/internal/models/serve/**`, `**/internal/models/fetch/**` | each the other |
| `app-features` (0069) | `internal/app/feature/**` | as it is; it now holds `modelmanager` too |
| `assistants` (0028) | as it is | `reflib/internal/models` is a prefix and takes `serve` and `fetch`; `internal/app` is denied already |

Step 2 added `models-root` with `os/exec` alone, and `models-parts`; step 4, once the manager's `manager.go` and `updates.go`, which take the external client, had left the root, added `net/http` to it and made `models-below` the whole. Each was proved to fire with a bad import added and taken out.

A rule is added in the step that makes its first package. The `forbidigo` path list of `.golangci.yml` that names the files of the models folder allowed to touch the disk is split by where they go: `labels.go` and `layout.go` in the root, `download.go` and `part.go` in `fetch`, the rest under `^internal/app/feature/modelmanager/(…)`: by the full path, not 0069's `(.+/)?` form, since names like `updates.go`, `status.go` and `files.go` would exempt other features' files.

### 5. The order

Each step its own worktree, branch and merge, with the checks of [the structure plan](../structure-plan.md#the-checks-in-this-plan): Go-only steps `fmt`, `lint`, `build`, `go vet`, `go test -short`; the step that moves the service the whole `wails3 task test` and the app run on test folders with Settings › Models and a role's switch opened.

| # | Step | Moves | Touches outside | About |
|---|---|---|---|---|
| 1 (done) | Loosen, in `package models`; 0069 §5 and §7 edited to point here | nothing between packages; about 12 files edited | none | 45 min |
| 2 (done) | `serve` | 5 files and the loopback half of `httpclient.go`, 1,300 lines; `servers_test.go`, 617 | 7 files of `internal/app`, the manager's `check_served.go` and `manager.go` | 45 to 60 min |
| 3 (done) | `fetch` | 3 files and the external half, 520 lines; the fetcher's three cases of `download_test.go` and `part_test`, 160 lines of tests | `feature/updates` (3 files), `shell.go`, `updates.go`, the manager | 45 to 60 min |
| 4 (done) | `modelmanager` | 17 files, 3,300 lines; 11 test files, about 2,600 | `shell.go`, `gateway.go`, `cmd/modelrig` (3 files), `modelroles_manager_test.go`, the two UI modules, `.golangci.yml`, AGENTS.md's table, the paths in `docs/` (52 mentions in 17 files) | 75 to 90 min |

About 3.5 to 4.5 hours. Steps 2 and 3 are independent of each other; step 4 needs both. Each step is worth having alone: after step 3 the downloader imports nothing of the root, and if step 4 is never made, `models` still imports `api` but nothing else changes.

## What is not done

- **The root is not divided further.** The catalogue, the registry and the worker runners (about 2,600 lines) are read together by the app's centre and by `cmd/modelrig`; their ties are each other's.
- **The checks stay the manager's.** `check.go`, `check_faces.go` and `check_served.go` (743 lines) are methods of `Manager` that store their result in its rows; a package of the checks would need the manager handed back.
- **`ModelServers`, `ModelRoles` and describe stay in `internal/app`**, the centre of 0069 §7.
- No DTO, event, setting key, contract, schema or code changes. `modeltest` stays where it is.

## Rejected

1. **The plan's `fetch`, with install, the queue, the pack and the catalogue's updates.** They are a quarter of one state machine: 131 names in, 21 out. Cut, they would need an interface or two dozen funcs between halves of one struct, against 0069 §2: two parts that need each other in many places are one package.
2. **The manager in `internal/models/manager`, its service beside it.** It drops `api` from the root as well, but keeps one Wails service outside the rule that services live with their feature, with a rule of its own to say so, and keeps `api` under `internal/models`.
3. **Only the service and its four files to the app's side.** Nine files would still import `api`, and the service would be a feature over a manager outside every feature.
4. **Leaving it as it is.** The root keeps HTTP, a process and the screens' DTOs beside the runners every job uses, and the one service outside `internal/app` stays an exception to explain.

## Risks

| Risk | Held by |
|---|---|
| The faces work, landing in `internal/models` every day | Whole files move with `git mv`, so a merge of another branch follows the rename. The open branch `feat/faces-decline-draw` changes `modeltest/` and one file and is merged first. Step 4 waits for a quiet day of the faces |
| An import cycle found in a move | Step 1 is merged first, in one package; a move starts only when the count shows no upward tie. The compiler refuses a cycle |
| The bindings' path and the call IDs | One service, two lines; the type check fails on a stale path; the app is run with the model screens opened |
| The embedded known-answer files | They stay in the root with `knownanswer.go`, which embeds them; a test of each check loads them, so a missing file fails |
| The build value `CatalogueURL` | It stays in the root, so the `-X` path does not change |
| The manager's tests losing a case in the split of `download_test.go` | The cases are moved, not rewritten; the count of test functions before and after is compared in the step |

## Consequences

- `internal/models` is what runs a model: about 2,600 lines that import no `api`, no `app`, no HTTP and no process.
- Every Wails service is under `internal/app`, and every feature's rule holds the model manager too.
- The manager's dependencies are its fields, as today; nothing is added to the base or the assembly.
- Four steps, about four hours, after block 4 of the structure plan.
