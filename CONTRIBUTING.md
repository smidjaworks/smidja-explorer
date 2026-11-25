# Contributing

How to set up, how a change is made, and the rules it has to follow. The short form of the rules, written for coding agents, is [AGENTS.md](AGENTS.md); where the two differ, AGENTS.md is right and this file needs fixing.

## Set up

You need Windows 11, 64-bit Go 1.27, Node 22.12 or later, Zig 0.17.1 exactly (the worker's build checks it against `deps.lock.json`), and two Go tools, installed with the 64-bit Go:

```powershell
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

```powershell
go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.15.0
```

Then check that everything builds and passes:

```powershell
wails3 build
```

```powershell
wails3 task test
```

The first build fetches libvips into `worker/deps/` (`wails3 task worker:deps`). [docs/build.md](docs/build.md) explains each tool and where the dependencies come from. To run the app on test folders only, set `REFLIB_DATA` and `REFLIB_PLACES` ([docs/build.md](docs/build.md#running-the-app-on-test-folders-only)).

## Find your way

| Path | Holds |
|---|---|
| `main.go`, `shell.go`, `window.go`, `internal/app/` | The Wails shell: window, services, routes, the worker's lifetime, the log, the shutdown |
| `internal/contracts/` | Shared structs and interfaces; standard library only |
| `internal/api/` | What the UI may call: DTOs, events, service interfaces |
| `internal/library/sqlitelib/` | The library over SQLite; `migrations/` holds the schema |
| `internal/library/memlib/`, `libtest/` | The in-memory library and the tests both stores run |
| `internal/sqlitedb/` | How every database file is opened and migrated |
| `internal/thumbs/`, `internal/vectors/` | The thumbnail and vector stores: in memory, over SQLite (`sqlitethumbs/`, `sqlitevec/`), and the tests both forms run |
| `internal/platform/` | Everything specific to an operating system |
| `internal/index/`, `internal/worker/` | The folder scanner; the worker's client |
| `internal/transfer/` | Copy and move |
| `internal/phash/` | The perceptual hash |
| `internal/notices/` | `licences.json`, the components the app ships with their licences; written by `cmd/notices` |
| `cmd/` | Tools for development and the build: `dbtool`, `fetchdeps`, `notices`, `portable`, `synthlib`, `measure` |
| `frontend/` | The Preact UI; `src/i18n/` is the message catalogue |
| `worker/` | The Zig worker |
| `docs/`, `design/` | Plan, decision records, diagrams; design sources |

Before a larger change, read the part of [docs/plan.md](docs/plan.md) it belongs to and the decision records it touches ([docs/adr](docs/adr/README.md)).

## Making a change

1. **Work in a worktree on its own branch.** Nothing is edited in the main checkout.

   ```powershell
   git worktree add .claude/worktrees/<name> -b <type>/<name>
   ```

   Branch types in use: `feat`, `fix`, `chore`, `docs`, `design`, `refactor`, `test`, `perf`, `scaffold`.

2. **Design first, for anything you can see.** A new or changed screen or component is drawn on the design canvas with the design system and agreed before UI code is written. See [Design](#design).

3. **Write the change with its tests.**

4. **Run the checks.** All four must pass, and lint must report no issues:

   ```powershell
   wails3 task fmt
   ```

   ```powershell
   wails3 task lint
   ```

   ```powershell
   wails3 build
   ```

   ```powershell
   wails3 task test
   ```

   For a change to the UI or the shell, also start `bin\reflib.exe` and look at it, on test folders only. The performance measurement (`wails3 task measure`, `wails3 task perf`) is not one of the checks: it runs only when the owner asks ([ADR 0039](docs/adr/0039-measuring-performance-on-request.md)).

5. **Update the documents** in the same change: see [Documents](#documents).

6. **Commit, then merge into `main`** with a merge commit as soon as the checks pass, remove the worktree, and run the tests on `main`. A change with a failing check is not merged. Pushing is the owner's call.

### Commit messages

A short summary line in the imperative ("Add the SQLite library"), a blank line, then what changed and why as a short list. No ticket numbers are needed.

## Code rules

### All code

- **Keep functions short.** A function does one thing. The linter stops at 60 lines, 40 statements or a complexity of 15; split into named steps before you get there. The same goes for UI components and Zig.
- **Be generic where it makes sense.** Code that would be written again for another type is written once with type parameters. Do not add a type parameter, an interface or an option for a case that does not exist yet.
- **Fix the code, not the linter.** A `nolint` needs a reason beside it.
- Text files use LF line endings.

### Go

- **Go first.** Anything that can be Go is Go. No Python or Rust in the product, and no cgo in the app.
- `internal/contracts` imports nothing from this module. Every other package may import it.
- **OS-specific code lives only in `internal/platform`**, behind `contracts.Platform`. No other package checks the operating system or uses a build tag for it.
- Files and folders are plain structs. Interfaces go only where an implementation is swapped or faked: stores, worker, platform.
- Every exported method of a type registered as a Wails service can be called from the UI. Keep anything else on a separate type.
- Nothing in `internal/api` exposes a store type. DTOs use plain types, and times in Unix milliseconds.
- **A file of the owner's leaves only by a trip to the recycle bin** ([ADR 0033](docs/adr/0033-deleting-is-an-option-with-guards.md)): through `Platform.Trash`, after the switch in the settings has been checked in Go. No code deletes a file for good; the linter forbids `os.Remove` and `os.RemoveAll` outside the places named in `.golangci.yml`.

### The library and its schema

- A new store method needs three things in one change: the SQLite version, the in-memory version, and a test in the set both run (`memlib` and `libtest` for the library; `thumbtest` and `vectest` for the other two stores).
- **The schema changes only through migrations.** Create a pair of scripts, write both, and never edit one that has been merged:

  ```powershell
  wails3 task db:new CLI_ARGS=add_something
  ```

  The down script is run in the tests, so it has to work. For `thumbs.db` or `vectors.db`: `wails3 task db:new CLI_ARGS="-store thumbs add_something"`. `wails3 task` drops arguments written after `--`.
- Bun models and Bun types stay inside the store packages. SQL is never built by joining strings with input.

### UI

- `frontend/src/api.ts` is the only module that calls Go.
- Components are generic and reusable: a component takes what it shows as properties and knows nothing about the screen it is on.
- **Preact components are strictly typed.** Every component has a named, exported props type (`ButtonProps`), with each prop typed exactly: unions of literals for variants, typed callbacks (`onSelect: (id: number) => void`), `ComponentChildren` for children. A component over a list is generic over its item type (`VirtualGrid<T>`). Props are destructured in the signature, with their defaults written there (`{ variant = "count", children }: BadgeProps`), not read from a `props` object; a prop whose name is not an identifier is renamed there (`"aria-label": ariaLabel`). A props type is an `interface`, and a list prop is a `readonly` array. Every component has an explicit return type, `JSX.Element` from `preact` (`JSX.Element | null` when it can draw nothing), and a one-line doc comment that says what it is. Only a component that hands all its props on to a part of itself takes `props`, and destructures what it reads in its first statement (`Field`, `GridTile`).
- No `any`, no `as` casts to get past the checker, no `// @ts-ignore` (`// @ts-expect-error` only in a test of the types themselves), no non-null `!` except on a ref read inside an effect. A value of unknown shape is `unknown` and is narrowed before use. Signals, hooks and event handlers carry explicit types where they are not inferred exactly.
- `strict` stays on in `frontend/tsconfig.json`; the type check is part of `wails3 task lint`.
- A component in `ui/` with behaviour (keyboard, selection, windowing) gets a test beside it (`Name.test.tsx`, Vitest) in the same change.
- **No interface text in components or views.** Every string the app writes is in the message catalogue (`frontend/src/i18n`) and read with `t(key, values)`; components in `ui/` take their labels through props. Whole sentences with named values, never joined pieces; counts through plural forms; dates, numbers and sizes through the one formatting module. Go and the worker send codes and data, not sentences ([ADR 0030](docs/adr/0030-interface-languages.md)).
- Colours, sizes and type come from the design system's tokens, not from values typed into a stylesheet.
- Interface text is sentence case. Names the user owns are shown as they are.

The form of a component (`frontend/src/ui/Badge.tsx`):

```tsx
import type { ComponentChildren, JSX } from "preact";
/** A count, a count needing attention, or a key hint. */
export function Badge({ variant = "count", children }: BadgeProps): JSX.Element {
  return <span class={`ap-badge ap-badge--${variant}`}>{children}</span>;
}
```

### Worker

- The worker does only decoding and model inference. It speaks JSON lines over stdin and stdout; the protocol is in [docs/design/protocol.md](docs/design/protocol.md).
- The files in `docs/design/protocol/golden/` are compared byte for byte. Keep their line endings as LF.

## Design

Every design is made in Claude Design before it is built.

| Design | Artifact | Sources |
|---|---|---|
| Design canvas: every screen | https://claude.ai/artifact/NCQHtPkhwzjngZHxAsLd8M | `design/canvas/project/` |
| Design system "Atelier Paper": tokens and 25 components | https://claude.ai/artifact/V9ZakVYfjXG8XquyVydfuW | `design/system/project/` |
| Architecture diagrams | https://claude.ai/artifact/A4x5sKeWetLZ5BZqWsYPB7 | `design/diagram-page.html`, `docs/diagrams/` |

- A component the design system lacks is added to the design system first.
- When the built UI has to differ from the design, the design is changed in the same change.
- After a design changes, its sources in `design/` are brought in step.

## Documents

- A decision that changes or adds to a decision record gets a new record or a dated amendment, and a row in [docs/adr/README.md](docs/adr/README.md).
- [docs/plan.md](docs/plan.md), [docs/phases.md](docs/phases.md) and the diagrams are kept in step with the code in the same change. Tick the plan's boxes as work lands.
- Write plainly: short sentences, no filler, tables for anything with columns.

## Licence

The project is under the [MIT licence](LICENSE). By contributing you agree that your change is released under it, and that you have the right to contribute it.

A new dependency needs a licence that MIT code can use and ship (MIT, BSD, Apache-2.0, MPL; LGPL only as a separate library; no GPL in the app or the worker). Add it to [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md) and to the tables in [docs/build.md](docs/build.md) in the same change.

## Reporting a problem

Say what you did, what you expected and what happened, with the commit you built from and, for a crash, the log output. A folder or file that reproduces it helps most. Do not attach images you would not want others to see.
