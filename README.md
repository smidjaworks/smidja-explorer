# Reference library

A Windows file explorer and reference-image library. Go core, Wails v3 shell, Preact UI, Zig worker.

| Folder | Holds |
|---|---|
| `docs/` | The [plan](docs/plan.md), the [phases](docs/phases.md), the [decision records](docs/adr/README.md), diagrams |
| `internal/contracts/` | Shared Go types and interfaces. Depends only on the standard library |
| `internal/api/` | The call surface between the UI and the app: DTOs, events, service interfaces |
| `internal/library/memlib/` | The library held in memory, for tests and until SQLite is written |
| `internal/thumbs/`, `internal/platform/` | In-memory thumbnail store and a fake platform |
| `main.go`, `internal/app/` | The Wails v3 shell |
| `internal/worker/` | Starts the worker and speaks its protocol |
| `frontend/` | The Preact UI |
| `worker/` | The Zig worker base |
| `design/` | Sources of the design canvas, the design system and the diagram page |

```
wails3 build        builds bin/reflib.exe and bin/rlworker.exe
wails3 dev          runs it with hot reload of the UI
wails3 task test    go vet, go test and the worker's tests
```

Needs Go, Node, Zig and the `wails3` command ([docs/build.md](docs/build.md)). What exists is the base: a window that shows the app version and the worker's state.
