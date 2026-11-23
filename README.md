# Reference library

A Windows file explorer and reference-image library. Go core, Wails v3 shell, Preact UI, Zig worker.

| Folder | Holds |
|---|---|
| `docs/` | The [plan](docs/plan.md), the [phases](docs/phases.md), the [decision records](docs/adr/README.md), diagrams |
| `internal/contracts/` | Shared Go types and interfaces. Depends only on the standard library |
| `internal/api/` | The call surface between the UI and the app: DTOs, events, service interfaces |
| `internal/library/memlib/` | The library held in memory, for tests and until SQLite is written |
| `internal/thumbs/`, `internal/platform/` | In-memory thumbnail store and a fake platform |
| `worker/` | The Zig worker base |
| `design/` | Sources of the design canvas, the design system and the diagram page |

```
go build ./...
go vet ./...
go test ./...
```

The app itself needs 64-bit Go ([docs/build.md](docs/build.md)); the packages here also build and test with a 32-bit one.
