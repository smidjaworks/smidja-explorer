# 0071: `internal/models` divided: what runs a model below, the manager as a feature

Status: Accepted (the owner: the manager as a feature, `serve` its own package); done. Follows [0069](0069-internal-app-divided-by-feature.md), whose §5 points here.

## Context

`internal/models` was one package of 39 files and 7,577 lines, with four parts by what the files do: what runs a model (the catalogue, an entry's info, the registry, the worker runners, labels, texts, the state details' codes; about 2,000 lines), the model servers (about 1,300), the downloader (about 540) and the manager (`Manager` and its service, about 3,700). Counted with `go/types`, every upward tie between the parts was a helper in the wrong file; the manager used 129 names of what runs a model, and those used none of the manager's once the helpers moved. 13 of its files imported `internal/api`, so the screens' DTOs sat beside the runners every job uses, and its service was the one Wails service outside `internal/app`. The manager's install, queue, pack and catalogue updates are one state machine with the rest of it: they use 131 names of the rest and the rest 21 of theirs.

## Decision

**`internal/models` keeps what runs a model. The model servers are `internal/models/serve` and the downloader `internal/models/fetch`. The manager, with its service, is the feature `internal/app/feature/modelmanager`. Nothing under `internal/models` imports `internal/api` or `internal/app`.**

### 1. The packages

```
internal/models/            the catalogue and its licence texts, an entry's info and load params,
                            the models folder's layout and names, the registry and its reader,
                            the worker runners (taggers, embedders, faces), labels, texts,
                            the known answers the checks run on, the state details' codes,
                            CatalogueURL
internal/models/serve/      LlamaServer, OwnServer, the server runners (captioner, embedder,
                            resolver, matcher), the OpenAI-style calls, the governor's hold,
                            the loopback client (over internal/loopback)
internal/models/fetch/      the part file, the fetcher, FetchFile, WrongHash, the client of the
                            internet; its own File, one download
internal/models/modeltest/  test support: a fake model server over HTTP
internal/app/feature/modelmanager/
                            Manager: its rows and queue, download and install, the pack, the
                            catalogue's updates, the known-answer checks, the folder and its
                            move, removal, files put by hand, the screen's state, its errors;
                            and Service
```

`serve` imports `internal/models`; `fetch` imports nothing of it. A download needs a name, an address, a size and a SHA-256, so `fetch` has its own `File` and owns `PartSuffix`: the manager hands it a catalogue's file (`fetchable`). The app's own update hands it its installer as a `fetch.File`. The manager imports all three. `serve` and `fetch` do not import each other. `internal/models` imports neither; the root's `partSuffix`, which names the write probe and the parts the uninstaller knows, is held equal to `fetch.PartSuffix` by a test of the root. The manager's check of a served model runs through `serve`'s captioner and embedder, which it imports.

What runs a model holds, beside the catalogue, the registry and the runners, the models folder's layout and names (`layout.go`), the embedded licence texts (`licences.go`), the known answers the checks run on with `testdata/known-answer/`, which it embeds (`knownanswer.go`), and `ReadInstalled`. The downloader tells the sent list an outcome of its own, and the manager names it with `api`'s codes, so `fetch` needs no `api`.

`server_entry.go` is with the catalogue: it is an entry's `server` part (`ServerSpec`, `LlamaArgs`, `ServerRunner`), validated with it. `details.go` is there too: its codes are written by the checks and by `internal/app`'s `ModelServers.ForCheck`. `FolderFrom`, `KnownFiles` and `ProgramThere` are in the root, since `cmd/smidja-setup`, `internal/uninstall` and `internal/app` read them and must not import a feature.

### 3. The manager as a feature

`modelmanager` is a feature as 0069 §1 has them: its service beside the state it serves, never importing the assembly or another feature, held by `app-features`. It is named by the owner's word for it, the model manager, and not `models`, the package it uses.

- **It does not embed `base.Base`.** It takes its narrow `Store`, as a job does (AGENTS.md), and is handed what it needs: `Emit`, `Sent`, `CanLoad`, `Runtime`, `StateChanged`, `ServerFor`, `Imager`, `StopServers`. The base would hand it the whole library for nothing. The governor, the layouts and the Guide tab have no base either (0069 §2).
- **The shell makes it** (`useModelManager` in `internal/shell`), and `Core` does not hold it; the shell and `cmd/modelrig` may import a feature (0069 §4). No feature imports it: the updates take `fetch`, the data folder and the clean-up are handed funcs.
- **The service keeps its name** (`Service`; 0069 §7: no service is renamed). Its bindings file is `bindings/reflib/internal/app/feature/modelmanager/service`, imported by `frontend/src/api/models.ts` and `roles.ts`.
- **The tests go with what they test.** The manager's tests, the real worker's face check among them, are the feature's; the fetcher's and the servers' are `fetch`'s and `serve`'s; the runners' tests, the real worker's ones included, and every test that makes no `Manager` stay in `internal/models`.

### 4. The rules, held by depguard and forbidigo

| Rule | Files | Denied |
|---|---|---|
| `models-below` | `**/internal/models/**` | `reflib/internal/api`, `reflib/internal/app`: what runs a model knows nothing of the screens or the app |
| `models-root` | `**/internal/models/**` but `!**/internal/models/serve/**`, `!**/internal/models/fetch/**`, `!**/internal/models/modeltest/**` (test support with a fake model server over HTTP, held out of the app by `test-support`), `!$test` | `net/http`, `os/exec`: the root starts no program and makes no request |
| `models-parts` | `**/internal/models/serve/**`, `**/internal/models/fetch/**` | each the other |
| `app-features` (0069) | `internal/app/feature/**` | as 0069 §4; it holds `modelmanager` too |
| `assistants` (0028) | as 0028 has it | `reflib/internal/models` is a prefix and takes `serve` and `fetch`; `internal/app` is denied already |

The `forbidigo` path list of `.golangci.yml` that names the files of the models folder allowed to touch the disk names them by where they are: `labels.go` and `layout.go` in the root, `download.go` and `part.go` in `fetch`, the rest under `^internal/app/feature/modelmanager/(…)`: by the full path, not 0069's `(.+/)?` form, since names like `updates.go`, `status.go` and `files.go` would exempt other features' files.

## What is not divided

- **The root is not divided further.** The catalogue, the registry and the worker runners are read together by the app's centre and by `cmd/modelrig`; their ties are each other's.
- **The checks stay the manager's.** `check.go`, `check_faces.go` and `check_served.go` are methods of `Manager` that store their result in its rows; a package of the checks would need the manager handed back.
- **`ModelServers`, `ModelRoles` and describe stay in `internal/app`**, the centre of 0069 §7.
- `CatalogueURL` stays in the root (`remote.go`), so the documented `-X reflib/internal/models.CatalogueURL=…` of [build.md](../build.md) keeps its path.

## Rejected

1. **A `fetch` with install, the queue, the pack and the catalogue's updates.** They are a quarter of one state machine: 131 names in, 21 out. Cut, they would need an interface or two dozen funcs between halves of one struct, against 0069 §2: two parts that need each other in many places are one package.
2. **The manager in `internal/models/manager`, its service beside it.** It drops `api` from the root as well, but keeps one Wails service outside the rule that services live with their feature, with a rule of its own to say so, and keeps `api` under `internal/models`.
3. **Only the service and its four files to the app's side.** Nine files would still import `api`, and the service would be a feature over a manager outside every feature.
4. **Leaving it as it was.** The root would keep HTTP, a process and the screens' DTOs beside the runners every job uses, and the one service outside `internal/app` an exception to explain.

## Consequences

- `internal/models` is what runs a model: it imports no `api`, no `app`, no HTTP and starts no process.
- Every Wails service is under `internal/app`, and every feature's rule holds the model manager too.
- The manager's dependencies are its fields; nothing is added to the base or the assembly.
