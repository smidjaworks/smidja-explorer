# smidja explorer

**A fast Windows file explorer built around a library of reference images.**

Browse any folder like in Explorer, and keep 150,000 images within reach: newest first, shown at once, findable by tag, by source and by what is in the picture. Everything runs on your machine.

> **Early development.** There are no releases; you build it from source.

## What works today

- **Open any folder** from the folder tree, the drives and standard folders, or a typed path. Tabs, back, forward and up.
- **A grid that does not slow down.** Only the rows on screen are drawn, so 150,000 files scroll like 50. List and details views beside it.
- **Sorts and filters**: when added, when changed, name, size, kind and file type, up to three keys; filters by name, kind and tag.
- **Thumbnails** at once for the folder on screen, and for the rest of the library in the background, which pauses for a full-screen game and on battery.
- **A viewer** with flip and greyscale that never change the file, and a note on each file.
- **A full file explorer**: rename, new folder, copy, move, cut and paste, drag between folders, files dropped in from Explorer. Delete goes to the recycle bin, and only once switched on in the settings.
- **Tags by hand** on one file or a selection; the tags in use in the sidebar.
- **Where each image came from**: site, artist, post and batch from the download record, the file name and sidecar files; exact and near duplicates.
- **Suggested tags** from local models (SigLIP 2, PixAI, JoyTag for photos) and from what you confirm, a review screen, search with its own syntax, and a tag manager.
- **Find similar** from any picture, from an image pasted or dropped in from outside, or from a sentence; groups of look-alikes.
- **Saved views, collections, undo** and an export of your work.
- **PSD, Clip Studio Paint, PureRef and camera raw** shown through their embedded previews; **colour palettes** and search by colour.
- **Descriptions** of every image by a local model in `llama-server`, searchable by words and by meaning; sequences of one drawing's steps.
- **A command line and an MCP server** (`smidja`), so a script or an assistant can search, read and tag the library.
- **Faces**: a person tag can recognise its person in photos by face, and a Faces view groups the faces no one is named for.
- **Extensions**: your own tools on this machine, called by the app at fixed moments, their panels and dialogs drawn by the app.
- **A library that remembers.** Library folders are indexed into local SQLite files and watched. Files that disappear are marked missing, not forgotten.
- **A separate worker process** decodes images; a crash loses no job.

## Planned

[docs/phases.md](docs/phases.md) has where each phase stands, [docs/plan.md](docs/plan.md) what is open.

| Phase   | You get                                                                                        |
|---------|------------------------------------------------------------------------------------------------|
| 1a to 5 | Built: see [What works today](#what-works-today)                                               |
| 7       | Built: a command line (`smidja`), an MCP server, the app's name and icon                           |
| 8       | The release: updates, copies of the library and Czech built; the installer written, not built; the user guide and the site |
| Ext     | Extensions: built through panels and dialogs; pictures, charts and a canvas next                |

## Getting started

| Tool         | Version        | Notes                                                       |
|--------------|----------------|-------------------------------------------------------------|
| Windows      | 11             | The only supported system for now                           |
| Go           | 1.27, 64-bit   | The 32-bit build is not enough                              |
| Node and npm | 22.12 or later | Build time only                                             |
| Zig          | 0.17.1         | Builds the worker                                           |
| `wails3`     | 3.1.0          | `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0` |
| WebView2     | Any current    | Comes with Windows 11                                       |

```powershell
wails3 build        # worker, bindings, UI and app into bin/
.\bin\smidja-explorer.exe
wails3 dev          # development, with hot reload of the UI
```

| Command                                       | Does                                                                                                                                                                                   |
|-----------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `wails3 task test`                            | `go vet`, `go test`, the worker's tests and the UI's unit tests                                                                                                                        |
| `wails3 task test:full`                       | The same with the long scale tests of the thumbnail and vector stores                                                                                                                  |
| `wails3 task lint`                            | The Go linters, the UI format check and the type check                                                                                                                                 |
| `wails3 task fmt`                             | Formats Go and UI code                                                                                                                                                                 |
| `wails3 task portable`                        | Builds, then makes `bin/portable/smidja-explorer/` and its zip, with the licences                                                                                                               |
| `wails3 task db:status`                       | The library file's migrations, applied and pending; `CLI_ARGS="-store thumbs"` (or `vectors`) for the others                                                                           |
| `wails3 task synthlib`, `wails3 task measure` | The synthetic library and the measured targets ([docs/measured-targets.md](docs/measured-targets.md)); on request only ([ADR 0039](docs/adr/0039-measuring-performance-on-request.md)) |

[docs/build.md](docs/build.md) has the toolchains in detail. To run the app on test folders only, set `REFLIB_DATA` and `REFLIB_PLACES`: see [docs/build.md](docs/build.md#running-the-app-on-test-folders-only).

## How it is built

![Architecture: the UI in a webview, the Go app with its services and stores, and the worker process](docs/diagrams/architecture.svg)

| Part    | Made with                                              | Does                                                               |
|---------|--------------------------------------------------------|--------------------------------------------------------------------|
| App     | Go, [Wails v3](https://v3.wails.io)                    | The window, the services the UI calls, the library, the job queue  |
| UI      | [Preact](https://preactjs.com), signals, Vite          | Everything you see; runs in the system webview                     |
| Library | SQLite through [Bun](https://bun.uptrace.dev), pure Go | Files, folders, tags, sources, jobs; schema kept as SQL migrations |
| Worker  | Zig                                                    | Image decoding and model inference with ONNX Runtime on CUDA       |

- **Go first.** Anything that can be Go is Go; the app builds without a C compiler. Native work lives in the worker, a separate process the app can restart.
- **Local only.** No image, and nothing about one, leaves the machine; the only connections are the downloads you start.
- **Your files are never changed** without you asking. The library is an index beside them.
- **NVIDIA GPUs only** for the model features, through CUDA.

Each decision has a record with its reasons: [docs/adr](docs/adr/README.md).

## Where your data lives

| What                                                                                          | Where                                                |
|-----------------------------------------------------------------------------------------------|------------------------------------------------------|
| The library (`library.db`), the thumbnails (`thumbs.db`), the image vectors (`vectors.db`) and the descriptions' vectors (`textvectors.db`) | `%LocalAppData%\reflib\`                             |
| The copies made before a schema change (the last three), and the scheduled copies               | `library.db.before-migration-<time>.bak`, `library.db.scheduled-<time>.bak`, beside it |
| The log, and the file log of every change to your files                                       | `logs\reflib.log` and `logs\files.jsonl`, beside it  |
| The models and the GPU pack                                                                   | `models\` beside the app, unless changed in Settings |
| Your images                                                                                   | Where they already are                               |

Settings › Data and thumbnails moves the data folder; `data-folder.json` in the default folder then says where it is. `REFLIB_DATA` replaces the default folder. Deleting the data folder removes everything the app knows; your files are untouched.

## Documentation

| Document                                                                                             | Holds                                                            |
|------------------------------------------------------------------------------------------------------|------------------------------------------------------------------|
| [docs/plan.md](docs/plan.md), [docs/phases.md](docs/phases.md)                                       | What is open; the phases in brief                                |
| [docs/adr](docs/adr/README.md)                                                                       | Decision records                                                 |
| [docs/build.md](docs/build.md)                                                                       | Toolchains, dependencies, the build, what is on disk, the tables |
| [docs/wails.md](docs/wails.md), [docs/worker.md](docs/worker.md)                                     | The shell and the worker in detail                               |
| [docs/measured-targets.md](docs/measured-targets.md), [docs/failure-paths.md](docs/failure-paths.md) | The targets as measured; what the code does when something fails |
| [docs/faces.md](docs/faces.md)                                                                       | How faces are found and matched, in plain words                  |
| [docs/diagrams](docs/diagrams)                                                                       | Architecture, pipeline and dependency diagrams                   |
| [design/README.md](design/README.md)                                                                 | The design canvas and the design system "Atelier Paper"          |
| [CONTRIBUTING.md](CONTRIBUTING.md), [AGENTS.md](AGENTS.md)                                           | How a change gets in; the rules the code follows                 |

## Licence

[MIT](LICENSE). The components it is built from keep their own licences: see [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).
