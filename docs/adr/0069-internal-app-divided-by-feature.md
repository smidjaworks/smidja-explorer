# 0069: `internal/app` divided by feature, from the edges in

Status: Accepted; done. Builds on the one `Job` and `JobRunner`, the shell's `assemble` and the narrow stores of the jobs, and adds rules to the linter beside those of [0050](0050-one-gateway-for-file-operations.md).

Diagram: [the packages, and what may import what](../diagrams/packages.svg).

## Context

`internal/app` was one flat package: 230 files and 49,233 lines without the tests, one `Core` struct with 83 fields and 519 methods, and 33 services that reached `.core.` 837 times. Any exported method could reach any field, nothing but reading told what a feature depended on, and the linter, which holds every other border of the module, had none to hold there. Counted with `go/types`, most ties between files went to a few shared helpers (the errors, the jobs, the steps and actors, the settings, the events) or stayed inside one cluster of files; the clusters at the edges (updates, the governor, the window, look-alikes, sources, palettes, sequences) used few names of the others. The centre was one knot: review used 20 names of describe and 14 of tags; roles 29 of describe and 12 of the classifier; tags 9 of the classifier and 6 of review; the classifier and the match by face used each other.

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

A feature's package is named by the owner's word for it, and never by the name of the pure package it uses, since it imports that one: `lookalikes` (over `internal/lookalike`), `duplicates` (over `internal/dupes`), `palettes`, `sequencing`, `origins` (over `internal/sources`), `updates`, `exchanges` (over `internal/exchange`), `thumbwork` (over `internal/thumbs`), `governor`, `window`, `datafolder` (the data folder and the start), `undo` (with the file log), `metafiles`, `folderimport`, `outside`, `browse`, `layouts`, `filegrouping`, `guidetab`, `modelmanager` ([0071](0071-internal-models-divided.md)), `extensions` and `extensionmarket` (over `internal/extensions/market`, apart from `extensions`; [0076](0076-the-marketplaces-sources.md)).

By feature, not by layer. A feature's service and job share state and unexported names (1,136 uses inside the clusters), so a `services` package beside a `jobs` package would cut through the strongest ties and export all of them, and would leave two packages of over 20,000 lines each.

### 2. What becomes of `Core`

`Core` stays in `internal/app` as the assembly: it embeds `*base.Base` and holds each feature. It keeps `NewCore` and the `Use…` setters, which hand the features to one another. No feature sees it. The shell, `cmd/measure` and `cmd/modelrig` go on building through `app.NewCore`.

`base.Base` holds what every feature uses and nothing of one feature:

- the stores and the machine: `Lib`, `Vectors`, `Held`, `Files`, `Plat`, `Scan`, `DataDir`, `Version`, `Run`, `Pick`, `PickFile`, `StepLine`, `Transfers`, `Sent` (the sent list, which the updates, the models and the pictures from a browser record in);
- the events and the jobs: the emitter (`Emit`, read at the time of each call, so a job wired before the emitter was set still sends through it), the gate (`Gate`), the hubs (`TagsChanged`, `SourcesChanged`, `SequencesChanged`), the changes of the undo list, the saved views, the collections and the NSFW marks, the hooks (`Embedded`, `RolesChanged`, `MergeDue`), `Runner`, `Jobs`, `Problems`, the jobs' group (`Life`), `Scans`, `Counts`; `Texts` and `TextHeld` stay on `Core` and are handed to the features that read them;
- the reads and helpers used across features: the undo steps (`InStep`, `FileStep`, `DeleteStep`, `RowsIn`, `DoomedAll`), the actors, `Put`, `ShowsHidden` and the NSFW filter, `File`, `Dir`, `FileRow`, `Rows`, `Vocabulary`, `Embedder`, the reads by likeness (`base/likeness.go`), the places of the batches, a file's parts and travellers, the file dialog (`ChooseFile`), the scratch files, the trip to the recycle bin (`Recycle…`, `DeleteAllowed`).

Not in the base, though one feature or two read them: `tagStep` and `tagArg`, which only tags and review use, stay in the centre; `Work` is the Queue's and the roles'; `Described`, `textsRead` and `facesRead` the centre's; `ThumbsReady` the assembly's; `Clip` browse's; `FilePath`, `Paths` and the other reads of folders browse's; `folder` and `changeFolder` the data folder's; `notUndoable` the origins'. `Keyed`, `Limit` and `Window` are in `internal/conv`, since `job` and `counts`, below the base, need them. What the base needs of a feature is handed to it as a func: the thumbnails' version for `FileRow` (`ThumbVersion`), and `ExportFolder` for the file dialog.

A helper goes into the base only when three or more features use it and it needs only what the base has. `Base` can name no feature's type, since its package imports none (§4): that is what keeps it from growing into the next `Core`.

A feature's package has one struct of its own. It embeds `*base.Base`, unless it uses nothing of it (the model manager, [0071](0071-internal-models-divided.md) §3, takes its narrow store), so `k.Lib` and `k.Files` read as before, and it holds the feature's state and the funcs of other features it is handed. The feature's helpers are its methods. Its service is a struct over it and keeps its type name (`PinService`); its job takes the narrow stores ([internal/app/AGENTS.md](../../internal/app/AGENTS.md)). The struct is not registered with Wails, so its exported methods, which `internal/app` and the shell call, are not callable from the UI.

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

**What a feature needs of another feature, it is handed.** The assembly sets a func on it (the `…use.go` files of `internal/app`), or adds a hook on the base for a thing many are told of (`MergeDue`). The types in such a func are `contracts`, `api` or the base's. No interface is declared for it: an interface is for an implementation that is swapped or faked, and these are not. Two features that need each other in many places are one feature and one package.

### 3. The shared leaves

| Package | Holds | May import (of `internal/app`) |
|---|---|---|
| `apierr` | the errors the UI gets: `New`, `WithDetail`, `Store`, `Disk`, `FileFault`, the constructors more than one feature uses (`FileUnknown`, `TagUnknown`, `NotBuilt`, …) and the file log's refusals; a constructor one feature uses lives in that feature | nothing |
| `event` | `Emit`, `IDHub`, `Hooks`, `Guarded` and `Published`, `Sequence` and `Throttle`, `Change`, `Gate` | nothing |
| `setting` | the typed read and write of a setting: `Read`, `ReadOr`, `ReadOffered`, `Write`, `VersionIs`, `Names` | nothing |
| `job` | `Job`, the runner, its plan and parts, the Queue's board and lines, the loops, the problems, the clean-up's schedule, the work log | `apierr`, `event`, `setting` |
| `scans` | the walks and the watches of the library folders | the four above |
| `counts` | the held counts ([0051](0051-keep-the-last-count-recount-in-the-background.md)) | the four above |
| `base` | §2 | all of the above |
| `apptest` | what the tests share: `tctx`, `must`, `eventually`, `events` (`internal/testkit`'s, named here), a base on the in-memory library and the fakes, the rigs' helpers; `newCore` stays in `internal/app`, since it builds a `Core` | all of the above; imported only by tests |

All of them import `contracts`, `api`, `conv` and the pure packages freely. A test inside `apierr`, `event`, `setting`, `job`, `scans`, `counts` or the base cannot use `apptest`, which imports them: depguard keeps it out. It takes the helpers the tests of every package share from `internal/testkit` (the actor's context, `Must`, the waits with their bound, the events a test is sent), which `apptest` names for the tests of `internal/app` too, or is a test of the package from outside (`package event_test`).

### 4. The rules, held by depguard

Four rules in `.golangci.yml`, and the test-support rule, each a prefix to deny over a set of folders. `app-leaves` also keeps the three leaves from importing one another. How depguard matches: a denied `pkg` is a prefix, so `reflib/internal/app` is the package and all below it; a trailing `$` makes it that package alone (`reflib/internal/app$` reports an import of the assembly and passes one of `reflib/internal/app/apierr`); a glob in `files` that begins with `!` takes its files out of the rule. A rule's `files` name the folder with `**/internal/app/<name>/**`, tests included.

| Rule | Files | Denied |
|---|---|---|
| `app-leaves` | `internal/app/apierr`, `event`, `setting` | `reflib/internal/app` and all below it |
| `app-job` | `internal/app/job`, `scans`, `counts` | `reflib/internal/app$`, `reflib/internal/app/base`, `reflib/internal/app/feature`, and `scans` and `counts` each other |
| `app-base` | `internal/app/base` | `reflib/internal/app$`, `reflib/internal/app/feature` |
| `app-features` | `internal/app/feature/**` | `reflib/internal/app$`, `reflib/internal/app/feature`: a feature imports the leaves and the base, never the assembly and never another feature |
| `test-support` | everything but tests | `reflib/internal/app/apptest` and `reflib/internal/testkit`, among the other test support |

Only `internal/app`, the shell (`internal/shell`), `cmd/measure` and `cmd/modelrig` import a feature. The features sit in one folder so that one line holds the rule and a new feature needs no line. An exception would be a feature left out of `app-features` by name, with its reason in the file and a line here; there is none.

### 5. The bindings, the tools and `internal/models`

- **The UI.** `wails3 generate bindings -clean=true` writes `frontend/bindings/` on every build; it is not in git. A feature's service's bindings file is `bindings/reflib/internal/app/feature/<name>/<type>service`, imported only by its module of `frontend/src/api/`. A service moved between packages keeps its type name, so only the folder in those import lines changes, in the same change; a path left stale fails the type check of `wails3 task lint`, since the old file is gone after `-clean=true`. The DTOs stay in `internal/api`, and the events keep their names.
- **`cmd/measure` and `cmd/modelrig`** build through `app.NewCore` and import the features' constructors they need. `cmd/measure` is built, never run, as a check ([0039](0039-measuring-performance-on-request.md)).
- **`internal/models` is divided by [0071](0071-internal-models-divided.md).** The model manager and its service are the feature `internal/app/feature/modelmanager`; the runners `cmd/modelrig` and the worker's tests use are below it in `internal/models`, with the model servers (`serve`) and the downloader (`fetch`) beside them.

### 6. How code moves into a feature

Each move is its own worktree, branch and merge, and changes nothing a user can see: no DTO, event, setting key, text or timing. A feature moves in two merges. **Loosen**, still in `package app`: the feature gets its struct, its `Core` methods become that struct's, its ties to other features become funcs the assembly sets or names of the base; a feature is loose when its files use only the leaves, the base and their own names. **Move**: `git mv` of its files and tests, the package clause, the qualified names, the constructors' callers, the UI's import lines; nothing else. The same change moves the tests, the package docs, `internal/app/AGENTS.md`, the paths in `docs/` and the path list of `.golangci.yml` that allows `os.Remove` in named files.

A test moves with the feature it tests and builds it on `apptest`'s base. A test that needs several features stays in `internal/app` and uses exported names; a name is never exported only for a test. A name a moved leaf took keeps a one-line forward in `package app` (`forwards.go`), so no other file changes that day; a file drops the forwards when it moves, and a forward goes when its last user has. `reasons_test.go` and `uninstall_test.go` read every folder below `internal/app` through `ownSources`, which fails under 200 files or with none from a folder below, so they never silently read less.

The leaves, `apptest`, the base and the features from `updates` to `browse` moved in 25 steps in this order, the fewest ties first. After them `internal/app` holds the assembly with its `…use.go` files and `forwards.go`, the surfaces and the centre.

### 7. What is not divided

- **The centre stays one package.** Tags, review and merge, the classifier, the match by face, the roles and describe stay in `internal/app`. Counted after the features moved (distinct names one part's files use of another's, product code), tags use 24 names of the other five, review 47, the classifier 20, the faces 33, the roles 29, describe 17: 170 in all; 12 of the 15 pairs tie both ways, review and the faces and the faces and the roles one way, the tags and the roles not at all. Divided, it would be six packages joined by about 170 handed funcs, describe alone taking 55 of them: worse than one package. The one pair worth counting again if a division is ever wanted is the roles with describe (21 of the roles' 29 names out go to describe).
- **The surfaces stay in `internal/app`.** `AppService`, `SettingsService` (one DTO over every feature's settings), the Queue's `JobService` (pauses and retries over every job) and the assistant with the command line (19 `Core` methods of 12 clusters, the widest reach) call many features by design, as the window does. In the assembly they may; as features they would each need an exception to the one rule.
- No DTO, event, contract, store or schema changes. No service is renamed. `internal/api` and the shell are not divided; `internal/models` is, by [0071](0071-internal-models-divided.md).
- No test is rewritten to pass a border except as §6 says.

## Rejected

1. **Leaving it as it was.** Any of 371 exported methods could reach any of 83 fields, and nothing but reading told what a feature depended on; the package grew by a feature a day.
2. **One change that divides everything.** It would have touched all 387 files while 199 commits a week landed in them, could not have been reviewed, and would have had to cut the centre's knot first.
3. **By layer**, services apart from jobs: §1.
4. **An interface for every tie between features.** A hundred interfaces with one implementation each, against the rule that an interface is for what is swapped or faked. A func set at the assembly says the same with nothing to keep in step.
5. **Letting features import features in a set order.** It needs a list of allowed pairs in the linter that grows with every feature, and it lets the knot at the centre be moved as it is rather than cut. Handing over is one rule with no list. If handing over proves clumsy for a real pair, the exception of §4 is the way, one at a time.
6. **A package for each feature directly under `internal/app/`.** The rule "never another feature" would need every feature named in the linter, and a new one forgotten there would be unguarded.

## Consequences

- A feature's dependencies are its struct's fields: readable in one place, set in one place.
- The assembly grows: what was a call through `Core` is a line in a `Use…` setter or a `…use.go` file. `shell_test.go`'s test of the graph covers the features' wiring.
- `Base` cannot grow into the next `Core`: it cannot name a feature (`app-base`), and an addition must pass the three-users test of §2.
- A new feature is a new folder under `internal/app/feature/`, held by the rules with no new line in the linter.
