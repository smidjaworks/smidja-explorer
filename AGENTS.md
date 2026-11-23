# Agent guide

A Windows file explorer and reference-image library (about 150,000 images). Go core, Wails v3 shell, Preact UI, Zig worker. `CLAUDE.md` is a link to this file.

## Where things are

| Path | Holds |
|---|---|
| `docs/plan.md`, `docs/phases.md` | What is built in which phase |
| `docs/adr/` | Decision records 0001 to 0028; `README.md` is the index |
| `docs/build.md` | Toolchains, dependencies, repository layout |
| `internal/contracts/` | Shared structs and interfaces; standard library only |
| `internal/api/` | The UI call surface: DTOs, events, service interfaces |
| `internal/library/memlib/` | The `Library` interface in memory, for tests |
| `worker/` | The Zig worker (JSON lines over stdin and stdout) |
| `design/` | Sources of the design canvas, design system and diagram page |

## Commands

```
go build ./...
go vet ./...
go test ./...
gofmt -l .
```

Worker tests: `zig test src/main.zig -lc` in `worker/`.

## Rules

### Workflow

- **Each change runs in its own git worktree, on its own branch.** Do not edit in the main checkout. Create one with `git worktree add ../file-explorer-<name> -b <type>/<name>`, work and commit there, and remove it after the branch is merged.
- Commit, merge and push only when the owner asks.
- Before reporting a change as done, run build, vet, test and `gofmt`.

### Code

- Go first: anything that can be Go is Go. The worker does only decoding and model inference. No Python or Rust in the product.
- `internal/contracts` imports nothing from this module. Every other package may import it.
- Files and folders are plain structs. Interfaces go only where an implementation is swapped or faked: stores, worker, platform.
- A new store method gets its in-memory version in `memlib` in the same change.
- Nothing in `internal/api` exposes a store type; DTOs use plain types and times in Unix milliseconds.
- Windows first, CUDA only.

### Documents

- A decision that changes or adds to an ADR gets a new ADR or an amendment, and a row in `docs/adr/README.md`.
- Keep `docs/plan.md`, `docs/phases.md` and the diagrams in step with the code in the same change.
- The files in `docs/design/protocol/golden/` are compared byte for byte. Keep their line endings as LF.
- Interface text is sentence case. Names the user owns are shown as they are.

## Known limits of this machine

- Go here is 32-bit; the app needs the 64-bit install (`docs/build.md`).
- Zig is pinned to 0.17.1 in the plan; the installed one is older, so `worker/build.zig` is unchecked.
