# Agent guide

A Windows file explorer and reference-image library (about 150,000 images). Go core, Wails v3 shell, Preact UI, Zig worker. `CLAUDE.md` is a link to this file.

## Where things are

| Path | Holds |
|---|---|
| `docs/plan.md`, `docs/phases.md` | What is built in which phase |
| `docs/adr/` | Decision records 0001 to 0040; `README.md` is the index |
| `docs/build.md` | Toolchains, dependencies, repository layout |
| `internal/contracts/` | Shared structs and interfaces; standard library only |
| `internal/api/` | The UI call surface: DTOs, events, service interfaces |
| `internal/library/sqlitelib/` | `library.db`: the `Library` interface over SQLite with Bun; `migrations/` holds the schema |
| `internal/library/memlib/` | The `Library` interface in memory, for tests |
| `internal/library/libtest/` | The tests every `Library` must pass; both stores run them |
| `internal/sqlitedb/` | What the three database files share: how a file is opened and migrated; `dbtest/` holds the tests every schema must pass |
| `internal/phash/` | The perceptual hash, from the worker's 32 by 32 grey image; its definition never changes |
| `internal/thumbs/` | `ThumbStore`: in memory here, `sqlitethumbs/` is `thumbs.db` with its `migrations/`, `thumbtest/` the tests both must pass |
| `internal/vectors/` | `VectorStore`: the half-precision form and the in-memory store here, `sqlitevec/` is `vectors.db` with its `migrations/`, `vectest/` the tests both must pass |
| `cmd/dbtool/` | Migration tool for development: status, migrate, rollback, new; `-store` picks library, thumbs or vectors |
| `cmd/synthlib/`, `cmd/measure/` | The synthetic library (a folder tree of images, the same for the same seed) and the measured targets, run headless through the real worker; [docs/measured-targets.md](docs/measured-targets.md) has the results |
| `cmd/fetchdeps/`, `deps.lock.json` | Fetches the prebuilt libraries the worker links (libvips) into `worker/deps/`, checked by size and SHA-256 |
| `internal/notices/` | The list of the components the app ships with their licences: `licences.json`, embedded in the app and shown under Licences; a test fails when a dependency is missing from it |
| `cmd/notices/` | Writes `internal/notices/licences.json` on every build, from the Go modules, the UI's npm packages, libvips' libraries and `build/licenses` |
| `cmd/portable/` | Makes the portable build (`wails3 task portable`): `bin/portable/reflib` with the app, the worker, libvips, the licence and the notices, and a zip of it |
| `main.go`, `shell.go`, `window.go`, `startup.go`, `databases.go`, `places.go`, `internal/app/` | The Wails v3 shell: window, services, the worker's lifetime, the log, the shutdown; the start-up window for the data folder and the database dialogs; `REFLIB_PLACES` |
| `internal/worker/` | Starts `rlworker.exe` and speaks the protocol to it |
| `internal/platform/` | The OS-specific operations behind `contracts.Platform`: `windows.go` and the other `*_windows.go` files (watch, trash, copy, rename, file icons, long paths, shell, WebView2), `other.go`, `fake.go` |
| `internal/transfer/` | Copy and move (board 23): one transfer at a time, the clash question, progress, what failed; the library side is behind its `Library` interface |
| `internal/index/` | The scanner: it lists a folder into the library, walks a library folder with everything below it, and gathers what a watch reports (`watch.go`) |
| `frontend/` | The Preact UI (Vite). `src/api.ts` is the only module that calls Go |
| `frontend/src/i18n/` | The message catalogue: `en.ts` holds every string the app writes, `t()` reads it, `format.ts` formats dates, numbers and sizes; `README.md` has the rules |
| `frontend/src/ui/` | The design system's tokens, stylesheet and components, ported to Preact; `README.md` lists them |
| `frontend/src/views/` | The screens: they connect `state.ts` to the components and write only layout |
| `frontend/src/*.ts` | The state of the screens, in small tested modules: `state.ts`, `tabs.ts`, `history.ts`, `selection.ts`, `entries.ts`, `filter.ts`, `tree.ts`, `keymap.ts`, `actions.ts`, `viewer.ts`, `settings.ts`, `library.ts`, `jobs.ts`, `deleting.ts`, `notice.ts`, `order.ts`, `tagging.ts`, `renaming.ts`, `transfers.ts`, `clipboard.ts`, `dragging.ts`, `about.ts`, `apiError.ts`, `cleanup.ts`, `datafolder.ts`, `exclusions.ts`, `keyhelp.ts`, `licences.ts`, `missing.ts`, `picture.ts`, `popup.ts`, `queue.ts`, `revs.ts`, `startup.ts`, `theme.ts`, `tilesize.ts`, `treeState.ts`, `treemenu.ts`, `walking.ts` |
| `Taskfile.yml`, `build/` | Build tasks run by `wails3` |
| `worker/` | The Zig worker (JSON lines over stdin and stdout); `src/vips_shim.c` is the only code that sees libvips' headers |
| `design/` | Sources of the design canvas, design system and diagram page |

## Commands

```
wails3 build          worker, bindings, UI and app into bin/
wails3 dev            the same, with hot reload of the UI
wails3 task test      go vet, go test, the worker's tests and the UI's unit tests (Vitest)
wails3 task test:full the same with the long scale tests of the thumbnail and vector stores
wails3 task lint      golangci-lint (config in .golangci.yml) and the UI type check
wails3 task fmt       formats Go (gofumpt, goimports) and the UI (prettier)
wails3 task worker:deps          fetch libvips into worker/deps (run by the build when it is missing)
wails3 task synthlib CLI_ARGS="-out <folder> -n 150000"     the synthetic library
wails3 task perf                 the phase 0 targets on the synthetic 150k in $REFLIB_PERF, headless; only when the owner asks (ADR 0039)
wails3 task db:status            migrations of library.db, applied and pending
wails3 task db:new CLI_ARGS=<name>     an empty up and down script
wails3 task db:rollback          undo the last migration group (copies library.db first)
wails3 task db:status CLI_ARGS="-store thumbs"     the same tasks for thumbs.db or vectors.db (wails3 task drops arguments after --)
```

To run the app on test folders only, set `REFLIB_DATA` to a scratch data folder and `REFLIB_PLACES` to the test folders (`Name=Path;Name=Path`; the first is the start folder); see [docs/build.md](docs/build.md#running-the-app-on-test-folders-only).

`go build ./...`, `go vet ./...` and `go test ./...` also work on their own. The worker alone: `zig build` and `zig build test` in `worker/`.

## Rules

### Workflow

- **Each change runs in its own git worktree, on its own branch.** Do not edit in the main checkout. Create one with `git worktree add .claude/worktrees/<name> -b <type>/<name>`, work and commit there, and remove it after the branch is merged.
- **When a change is done and the checks pass, commit it and merge it into `main`** with a merge commit, without asking. Then remove the worktree and run the tests on `main`. Do not merge with a failing check or an unfinished change: report what is wrong instead.
- Push only when the owner asks.
- **The performance measurement runs only when the owner asks for it** ([ADR 0039](docs/adr/0039-measuring-performance-on-request.md)): never `wails3 task perf`, `measure` or `cmd/measure` on your own, never as a check of a change, never on the owner's folders.
- Before reporting a change as done, run `wails3 task fmt`, `wails3 task lint`, `wails3 build` and `wails3 task test`. Lint must report no issues; fix the code, do not silence the linter. For a change to the UI or the shell, also start `bin/reflib.exe` and look at it.

### Code

- **Keep functions short.** A function does one thing. The linter's limits are 60 lines, 40 statements and a complexity of 15; when a function nears them, split it into named steps instead of adding to it. The same goes for UI components and for Zig.
- **Be generic where it makes sense.** When the same code would be written for several types, write it once with type parameters (see `internal/app/convert.go`). Do not add a type parameter, an interface or an option for a case that does not exist yet.
- Go first: anything that can be Go is Go. The worker does only decoding and model inference. No Python or Rust in the product.
- `internal/contracts` imports nothing from this module. Every other package may import it.
- OS-specific code lives only in `internal/platform`, behind `contracts.Platform`, which is the same on every system. No other package checks the operating system or uses a build tag for it.
- Files and folders are plain structs. Interfaces go only where an implementation is swapped or faked: stores, worker, platform.
- A new store method gets its SQLite version, its in-memory version and a test in the shared set in the same change: `memlib` and `libtest` for the library, `thumbs` and `thumbtest`, `vectors` and `vectest`.
- The schema of a database file changes only through a new pair of scripts (up and down) in its store's `migrations` folder: `internal/library/sqlitelib`, `internal/thumbs/sqlitethumbs`, `internal/vectors/sqlitevec`. A migration that has been merged is never edited.
- Every database file is opened and migrated through `internal/sqlitedb`; a store package does not open a file itself.
- Bun models and Bun types stay inside the store packages (`sqlitelib`, `sqlitethumbs`, `sqlitevec`) and `sqlitedb`. SQL is never built by joining strings with input.
- Nothing in `internal/api` exposes a store type; DTOs use plain types and times in Unix milliseconds.
- Every exported method of a type registered as a Wails service is callable from the UI. Keep anything else on a separate type.
- Text files use LF line endings (`.gitattributes`).
- **A file of the owner's leaves only by a trip to the recycle bin** ([ADR 0033](docs/adr/0033-deleting-is-an-option-with-guards.md)): through `Platform.Trash`, after the switch in the settings has been checked in Go. No code deletes a file for good or empties the recycle bin; the linter forbids `os.Remove` and `os.RemoveAll` outside the places named in `.golangci.yml`.
- Windows first, CUDA only.
- The code is MIT (`LICENSE`). A new dependency must have a licence MIT code can ship (no GPL in the app or the worker; LGPL only as a separate library) and gets a row in `THIRD-PARTY-NOTICES.md` and in `docs/build.md` in the same change.

### UI code

- **Preact components are strictly typed.** Every component has a named, exported props type (`ButtonProps`), with each prop typed exactly: unions of literals for variants, typed callbacks (`onSelect: (id: number) => void`), `ComponentChildren` for children. A component over a list is generic over its item type (`VirtualGrid<T>`). Props are destructured in the signature, with their defaults written there (`{ variant = "count", children }: BadgeProps`), not read from a `props` object; a prop whose name is not an identifier is renamed there (`"aria-label": ariaLabel`). A props type is an `interface`, and a list prop is a `readonly` array. Every component has an explicit return type, `JSX.Element` from `preact` (`JSX.Element | null` when it can draw nothing), and a one-line doc comment that says what it is. Only a component that hands all its props on to a part of itself takes `props`, and destructures what it reads in its first statement (`Field`, `GridTile`).
- No `any`, no `as` casts to get past the checker, no `// @ts-ignore` (`// @ts-expect-error` only in a test of the types themselves), no non-null `!` except on a ref read inside an effect. A value of unknown shape is `unknown` and is narrowed before use. Signals, hooks and event handlers carry explicit types where they are not inferred exactly.
- `strict` stays on in `frontend/tsconfig.json`; the type check is part of `wails3 task lint`.
- A component in `ui/` with behaviour (keyboard, selection, windowing) gets a test beside it (`Name.test.tsx`, Vitest) in the same change.
- **No interface text in components or views.** Every string the app writes is in the message catalogue (`frontend/src/i18n`) and read with `t(key, values)`; components in `ui/` take their labels through props. Whole sentences with named values, never joined pieces; counts through plural forms; dates, numbers and sizes through the one formatting module. Go and the worker send codes and data, not sentences ([ADR 0030](docs/adr/0030-interface-languages.md)).

The form of a component (`frontend/src/ui/Badge.tsx`):

```tsx
import type { ComponentChildren, JSX } from "preact";
/** A count, a count needing attention, or a key hint. */
export function Badge({ variant = "count", children }: BadgeProps): JSX.Element {
  return <span class={`ap-badge ap-badge--${variant}`}>{children}</span>;
}
```

### Design

- **Every design is made in Claude Design first.** A new screen, a changed screen or a new component is drawn as a board on the design canvas, with components from the design system, and agreed with the owner before any UI code is written for it. A component the system lacks is added to the design system first.
- UI code follows the design: tokens and components come from the design system, not from values typed into a stylesheet. When the built UI has to differ from the design, the design is changed in the same change.
- After a design changes, its sources in `design/` are brought in step ([design/README.md](design/README.md) lists them).

The designs:

| Design | Artifact | Sources |
|---|---|---|
| Design canvas: every screen, boards 1 to 29 on the "Full UI" page | https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M | `design/canvas/project/` |
| Design system "Atelier Paper": tokens and 25 components | https://claude.ai/artifact/V9ZakVYfjXG8XquyVydfuW | `design/system/project/` |
| Architecture diagrams, nine on one page | https://claude.ai/artifact/A4x5sKeWetLZ5BZqWsYPB7 | `design/diagram-page.html`, `docs/diagrams/` |

### Documents

- A decision that changes or adds to an ADR gets a new ADR or an amendment, and a row in `docs/adr/README.md`.
- Keep `docs/plan.md`, `docs/phases.md` and the diagrams in step with the code in the same change.
- The files in `docs/design/protocol/golden/` are compared byte for byte. Keep their line endings as LF.
- Interface text is sentence case. Names the user owns are shown as they are.

## Known limits of this machine

- The 32-bit Go comes first on `PATH`; a 64-bit one is in `C:\Program Files\Go\bin`. The build tasks set `GOARCH=amd64`, so the app is 64-bit either way.
- Zig is 0.17.1, the release the plan pins. The worker is written for it and does not build with an older one. It takes its locks and file reads from the system in `worker/src/os.zig`, not from Zig's `std.Io`.
- The linter is `golangci-lint` v2.15.0, installed with `go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0` using the 64-bit Go.
- The Wails tools are `wails3` v3.1.0, installed with `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`.
