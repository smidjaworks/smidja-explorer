# Reference library

**A fast Windows file explorer built around a library of reference images.**

Browse any folder like in Explorer, and keep 150,000 images within reach: newest first, shown at once, findable by tag, by source and by what is in the picture. Everything runs on your machine.

> **Status: early development.** The base works: you can open folders and see their files. Most of what is described under [Planned](#planned) is not built yet. There are no releases; you build it from source.

## Contents

- [What works today](#what-works-today)
- [Planned](#planned)
- [Getting started](#getting-started)
- [How it is built](#how-it-is-built)
- [Where your data lives](#where-your-data-lives)
- [Documentation](#documentation)
- [Contributing](#contributing)
- [Licence](#licence)

## What works today

- **Open any folder**, from the list of drives and standard folders or by typing a path.
- **A grid that does not slow down.** Only the rows on screen are drawn, so a folder of 150,000 files scrolls like one of 50.
- **Four sorts**: when added, when changed, name and size, each in both directions.
- **Breadcrumbs and subfolders** for moving around; double-click a file to show it in Explorer.
- **A library that remembers.** What you open is indexed into a local SQLite file and is there at the next start. Files and folders that disappear from disk are marked missing, not forgotten.
- **A separate worker process** for image decoding, started and watched by the app. It only reports its version so far.

Images are still shown from the original files. Thumbnails are the next step.

## Planned

The work is split into phases; [docs/phases.md](docs/phases.md) has the short version and [docs/plan.md](docs/plan.md) the full one.

| Phase | You get |
|---|---|
| 1a | Daily use on image folders: tabs, folder tree, thumbnails, a viewer with flip and greyscale, delete to the recycle bin, notes, automatic pause while you play or run on battery |
| 1b | A full file explorer: rename, copy, move |
| 2 | Where each image came from, duplicates, safe renames |
| 3 | Tags by hand, a review screen, search |
| 4 | Automatic tags, "find similar", groups |
| 5 | Saving from a web address, captions from a vision model |
| 6 | Video, documents, a browser extension, Linux, other interface languages |
| 7 | A command line and an MCP server |

## Getting started

### Requirements

| Tool | Version | Notes |
|---|---|---|
| Windows | 11 | The only supported system for now |
| Go | 1.27, 64-bit | The 32-bit build is not enough |
| Node and npm | 22.12 or later | Build time only |
| Zig | 0.14-dev or 0.17.1 | Builds the worker |
| `wails3` | 3.1.0 | `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0` |
| WebView2 | Any current | Comes with Windows 11 |

[docs/build.md](docs/build.md) has the details and the reasons.

### Build and run

```powershell
wails3 build
```

```powershell
.\bin\reflib.exe
```

`wails3 build` builds the worker, generates the UI bindings, builds the UI and compiles the app into `bin/`. For development with hot reload of the UI:

```powershell
wails3 dev
```

### Other commands

| Command | Does |
|---|---|
| `wails3 task test` | `go vet`, `go test` and the worker's tests |
| `wails3 task lint` | The Go linters, the UI format check and the type check |
| `wails3 task fmt` | Formats Go and UI code |
| `wails3 task db:status` | Lists the migrations of the library file, applied and pending |

## How it is built

![Architecture: the UI in a webview, the Go app with its services and stores, and the worker process](docs/diagrams/architecture.svg)

| Part | Made with | Does |
|---|---|---|
| App | Go, [Wails v3](https://v3.wails.io) | The window, the services the UI calls, the library, the job queue |
| UI | [Preact](https://preactjs.com), signals, Vite | Everything you see; runs in the system webview |
| Library | SQLite through [Bun](https://bun.uptrace.dev), pure Go | Files, folders, tags, sources, jobs; schema kept as SQL migrations |
| Worker | Zig | Image decoding and, later, model inference with ONNX Runtime on CUDA |

A few choices shape the rest:

- **Go first.** Anything that can be Go is Go; the app builds without a C compiler. Native work lives in the worker, a separate process the app can restart.
- **Local only by default.** Nothing leaves the machine unless a feature you turned on needs it, and what was sent is recorded per file.
- **Your files are never changed** without you asking. The library is an index beside them.
- **NVIDIA GPUs only** for the model features, through CUDA.

Each decision has a record with its reasons and the alternatives: [docs/adr](docs/adr/README.md).

## Where your data lives

| What | Where |
|---|---|
| The library (`library.db`) | `%LocalAppData%\reflib\` |
| A copy made before a schema change | `library.db.before-migration.bak`, beside it |
| Your images | Where they already are |

Set the environment variable `REFLIB_DATA` to keep the library somewhere else. Deleting the data folder removes everything the app knows; your files are untouched.

## Documentation

| Document | Holds |
|---|---|
| [docs/plan.md](docs/plan.md) | The full plan: requirements, components, data, screens, phases, risks |
| [docs/phases.md](docs/phases.md) | The phases in brief |
| [docs/adr](docs/adr/README.md) | Decision records |
| [docs/build.md](docs/build.md) | Toolchains, dependencies, repository layout |
| [docs/wails.md](docs/wails.md), [docs/worker.md](docs/worker.md) | The shell and the worker in detail |
| [docs/diagrams](docs/diagrams) | Architecture, pipeline and dependency diagrams |
| [design/README.md](design/README.md) | The design canvas and the design system "Atelier Paper" |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to set up, the rules the code follows and how a change gets in.

## Licence

No licence has been chosen yet, so all rights are reserved for now. The third-party components and their licences are listed in [docs/build.md](docs/build.md).
