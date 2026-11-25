# Reference library

**A fast Windows file explorer built around a library of reference images.**

Browse any folder like in Explorer, and keep 150,000 images within reach: newest first, shown at once, findable by tag, by source and by what is in the picture. Everything runs on your machine.

> **Status: early development.** Phases 1a, 1b and 1c are built: a file explorer with thumbnails, a viewer and tags added by hand. What is described under [Planned](#planned) is not built yet. There are no releases; you build it from source.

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

- **Open any folder**, from the folder tree, the drives and standard folders or by typing a path. Tabs, back, forward and up.
- **A grid that does not slow down.** Only the rows on screen are drawn, so a folder of 150,000 files scrolls like one of 50. List and details views beside it.
- **Sorts and filters**: by when added, when changed, name, size, kind and file type, up to three keys at once; a filter by name, by kind and by tag.
- **Thumbnails** made at once for the folder on screen, and for the rest of the library in the background, which pauses during a full-screen game and on battery.
- **A viewer** with flip and greyscale that never change the file, and a note on each file.
- **A full file explorer**: rename, new folder, copy, move, cut and paste, drag between folders, files dropped in from Explorer. Delete goes to the recycle bin, and only once you switch it on in the settings.
- **Tags by hand**, on one file or a selection, and the tags in use in the sidebar.
- **A library that remembers.** Library folders are indexed into local SQLite files and watched for changes. Files that disappear from disk are marked missing, not forgotten.
- **A separate worker process** for image decoding, started and watched by the app; a crash loses no job.

## Planned

The work is split into phases; [docs/phases.md](docs/phases.md) has the short version and [docs/plan.md](docs/plan.md) the full one.

| Phase | You get |
|---|---|
| 1a, 1b, 1c | Built: see [What works today](#what-works-today) |
| 2 | Where each image came from, duplicates, safe renames |
| 3 | Suggested tags, a review screen, search, the tag manager |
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
| Zig | 0.17.1 | Builds the worker |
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
| `wails3 task test` | `go vet`, `go test`, the worker's tests and the UI's unit tests |
| `wails3 task test:full` | The same with the long scale tests of the thumbnail and vector stores |
| `wails3 task lint` | The Go linters, the UI format check and the type check |
| `wails3 task fmt` | Formats Go and UI code |
| `wails3 task portable` | Builds, then makes the portable folder `bin/portable/reflib/` and its zip, with the licences |
| `wails3 task db:status` | Lists the migrations of the library file, applied and pending; `CLI_ARGS="-store thumbs"` (or `vectors`) for the other two |
| `wails3 task synthlib`, `wails3 task measure` | The synthetic library and the measured targets ([docs/measured-targets.md](docs/measured-targets.md)); run on request only ([ADR 0039](docs/adr/0039-measuring-performance-on-request.md)) |

To run the app on test folders only, set `REFLIB_DATA` and `REFLIB_PLACES`: see [docs/build.md](docs/build.md#running-the-app-on-test-folders-only).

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
| The library (`library.db`) and the thumbnails (`thumbs.db`) | `%LocalAppData%\reflib\` |
| A copy made before a schema change | `library.db.before-migration.bak`, beside it |
| The log | `logs\reflib.log`, beside it |
| Your images | Where they already are |

Settings › Data and thumbnails moves the data folder somewhere else; `data-folder.json` in the default folder then says where it is. The environment variable `REFLIB_DATA` replaces the default folder. Deleting the data folder removes everything the app knows; your files are untouched.

## Documentation

| Document | Holds |
|---|---|
| [docs/plan.md](docs/plan.md) | The full plan: requirements, components, data, screens, phases, risks |
| [docs/phases.md](docs/phases.md) | The phases in brief |
| [docs/adr](docs/adr/README.md) | Decision records |
| [docs/build.md](docs/build.md) | Toolchains, dependencies, repository layout |
| [docs/wails.md](docs/wails.md), [docs/worker.md](docs/worker.md) | The shell and the worker in detail |
| [docs/measured-targets.md](docs/measured-targets.md) | The phase 0 targets as measured on the synthetic library |
| [docs/diagrams](docs/diagrams) | Architecture, pipeline and dependency diagrams |
| [design/README.md](design/README.md) | The design canvas and the design system "Atelier Paper" |

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for how to set up, the rules the code follows and how a change gets in.

## Licence

[MIT](LICENSE). The components it is built from keep their own licences: see [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).
