<p align="center">
  <img src="build/appicon.png" alt="smidja explorer logo: a pixel loupe over paper tiles" width="96" height="96">
</p>

<h1 align="center">smidja explorer</h1>

<p align="center">
  <b>A file explorer and reference library for Windows.</b><br>
  Built for large picture collections. Tag your pictures, search them by word, colour or meaning,<br>
  and clear out the duplicates. It all runs on your own computer.
</p>

<p align="center">
  <a href="https://smidjaworks.github.io/smidja-explorer/">Website</a> ·
  <a href="https://smidjaworks.github.io/smidja-explorer/guide/">User guide</a> ·
  <a href="docs/features.md">Features</a> ·
  <a href="#get-started">Get started</a> ·
  <a href="docs/adr/README.md">Decisions</a>
</p>

<p align="center">
  <img src="site/img/en/browse.jpg" alt="smidja explorer: a library folder and its subfolders as one grid, with the folder tree, collections and the pictures to sort out in the sidebar" width="900">
</p>

> [!NOTE]
> **Early development.** There is no release yet; you build it from source. Windows 11 only.

## Why it exists

- **Handles large libraries.** Scrolling stays smooth however big the folder gets, and indexing runs in the background while you keep working.
- **Local and private.** No account, nothing uploaded. The models that tag and describe pictures run on your own graphics card.
- **Your folders stay as they are.** It works with the folders you already have. Almost every change can be undone, and deleted files go to the recycle bin.

## What it does

### Browse like in File Explorer

Folders, tabs and the sidebar work the way you'd expect. Thumbnails load quickly, PSD, Clip Studio Paint, Krita, PureRef and camera raw files included.

- Tabs, pinned folders, favourites and collections
- Grid, cards, list or details, sorted by up to three columns
- Copy, move, rename and drag between folders, with undo; files dropped in from Explorer
- A viewer with flip and greyscale that never change the file, and videos with their subtitles

### Suggested tags, your call

Models trained on illustrations and photos (SigLIP 2, PixAI, JoyTag) suggest tags. In Review you go through them a screen at a time and accept or reject each with a key.

- Characters, series, artists, subjects and more, managed in the tag manager
- A tag can go on by itself, from a percentage you set, and a whole run can be taken back
- A model never touches the tags you added yourself
- Faces: a person tag learns its person, and the faces nobody is named for are grouped

![How the app suggests tags: what is beside and inside the file, what the picture shows, a tagged face and your earlier answers are weighed together into suggestions, which you confirm or reject in Review](docs/diagrams/plain-tags.svg)

![How the app recognises a person: it finds the faces in a photo, reads each one, compares it with the faces of a person tag and suggests the tag in Review; faces nobody has tagged are grouped in People](docs/diagrams/plain-faces.svg)

### Search by word, colour, meaning or size

Type a tag, a word or a whole sentence. Pick a colour. Or start from a picture, even one pasted in from outside, and look for ones like it.

- `tag:`, `site:` and plain words; a minus sign leaves things out
- Whole sentences, like "a knight on a horse at dusk", over descriptions a local model wrote
- Colour, palette, size, or pictures like this one

### Duplicates, look-alikes and drawing steps

It finds exact and near copies and suggests which one to keep. It groups pictures that look alike, and puts the sketch, line art and final version of a drawing in order.

- Where each picture came from: site, artist and post, from download records and sidecar files
- Look-alike groups across all your folders
- Sequences from sketch to final, stepped through in the viewer

| Search                                                                      | Colour                                                                     | Sequences                                                             |
| --------------------------------------------------------------------------- | -------------------------------------------------------------------------- | --------------------------------------------------------------------- |
| ![A search for tag:horse and the pictures it finds](site/img/en/search.jpg) | ![Swatches over the pictures that have the colour](site/img/en/colour.jpg) | ![A suggested sequence and its four steps](site/img/en/sequences.jpg) |

### Yours to extend and script

- **Extensions**: your own tools on this computer, called by the app at fixed moments, with panels and dialogs the app draws for them. A marketplace lists the ones others publish.
- **A command line and an MCP server** (`smidja`), so a script or an assistant can search, read and tag the library.
- **Saved views, collections and an export** of everything you added.

Every feature, what is still experimental, what is planned and where the app runs: [docs/features.md](docs/features.md).

## Get started

There is no release to download yet, so the app is built from source. You need:

| Tool         | Version        | Notes                                                       |
| ------------ | -------------- | ----------------------------------------------------------- |
| Windows      | 11, 64-bit     | The only supported system for now                           |
| Go           | 1.27, 64-bit   | The 32-bit build is not enough                              |
| Node and npm | 22.12 or later | Build time only                                             |
| Zig          | 0.17.1         | Builds the worker                                           |
| `wails3`     | 3.1.0          | `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0` |
| WebView2     | Any current    | Comes with Windows 11                                       |

```powershell
git clone https://github.com/smidjaworks/smidja-explorer
cd smidja-explorer
wails3 build                 # worker, bindings, UI and app into bin/
.\bin\smidja-explorer.exe
```

To see first which features your computer can run, use [scripts/check-system.ps1](scripts/check-system.ps1). It prints a table of the features and what each one lacks; it changes and sends nothing:

```powershell
powershell -ExecutionPolicy Bypass -File .\scripts\check-system.ps1
```

On first start, add a library folder and the app indexes it in the background. The features that suggest tags, describe pictures and find faces need an NVIDIA graphics card (CUDA); you choose which models to download, after reading each licence, on the Models page. To learn the app, press **F1** or read the [user guide](https://smidjaworks.github.io/smidja-explorer/guide/).

## For developers

```powershell
wails3 dev                   # the app with hot reload of the UI
wails3 task test             # go vet, the Go tests (in Docker), the worker's tests, the UI's unit tests
wails3 task test:host        # the same without Docker
wails3 task lint             # golangci-lint, the UI type check and ESLint
wails3 task fmt              # gofumpt, goimports, prettier
wails3 task portable         # a portable folder and its zip, with the licences
```

[docs/build.md](docs/build.md) has the toolchains in detail, every task, and how to run the app on test folders only (`REFLIB_DATA`, `REFLIB_PLACES`). How a change gets in: [CONTRIBUTING.md](CONTRIBUTING.md); the rules the code follows: [AGENTS.md](AGENTS.md).

### How it is built

![Architecture: the UI in a webview, the Go app with its services and stores, and the worker process](docs/diagrams/architecture.svg)

| Part    | Made with                                              | Does                                                               |
| ------- | ------------------------------------------------------ | ------------------------------------------------------------------ |
| App     | Go, [Wails v3](https://v3.wails.io)                    | The window, the services the UI calls, the library, the job queue  |
| UI      | [Preact](https://preactjs.com), signals, Vite          | Everything you see; runs in the system webview                     |
| Library | SQLite through [Bun](https://bun.uptrace.dev), pure Go | Files, folders, tags, sources, jobs; schema kept as SQL migrations |
| Worker  | Zig, libvips, ONNX Runtime                             | Image decoding and model inference on CUDA, in its own process     |

- **Go first.** Anything that can be Go is Go; the app builds without a C compiler. Native work lives in the worker, a separate process the app restarts if it crashes, without losing a job.
- **Local only.** The app sends no picture, and nothing about one, to the internet; it connects only for the downloads and checks you start or turn on. An assistant or an extension you add gets what you allow it, and what it does with that is its own.
- **Your files are never changed** without you asking. The library is an index beside them.

Each decision has a record with its reasons in [docs/adr](docs/adr/README.md); what is open is in [docs/plan.md](docs/plan.md) and [docs/phases.md](docs/phases.md).

<details>
<summary><b>Where your data lives</b></summary>

| What                                                                                                                                        | Where                                                                                  |
| ------------------------------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------------------------------- |
| The library (`library.db`), the thumbnails (`thumbs.db`), the image vectors (`vectors.db`) and the descriptions' vectors (`textvectors.db`) | `%LocalAppData%\reflib\`                                                               |
| The copies made before a schema change (the last three), and the scheduled copies                                                           | `library.db.before-migration-<time>.bak`, `library.db.scheduled-<time>.bak`, beside it |
| The log, and the file log of every change to your files                                                                                     | `logs\reflib.log` and `logs\files.jsonl`, beside it                                    |
| The models and the GPU pack                                                                                                                 | `models\` beside the app, unless changed in Settings                                   |
| Your pictures                                                                                                                               | Where they already are                                                                 |

Settings › Storage moves the data folder; `data-folder.json` in the default folder then says where it is. `REFLIB_DATA` replaces the default folder. Deleting the data folder removes everything the app knows; your files are untouched.

</details>

<details>
<summary><b>More documentation</b></summary>

| Document                                                                                             | Holds                                                            |
| ---------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------- |
| [docs/guide](docs/guide)                                                                             | The user guide's sources, English and Czech                      |
| [docs/wails.md](docs/wails.md), [docs/worker.md](docs/worker.md)                                     | The shell and the worker in detail                               |
| [docs/measured-targets.md](docs/measured-targets.md), [docs/failure-paths.md](docs/failure-paths.md) | The targets as measured; what the code does when something fails |
| [docs/faces.md](docs/faces.md)                                                                       | How faces are found and matched, in plain words                  |
| [docs/models.md](docs/models.md)                                                                     | Every model the app can download, its files and licences         |
| [docs/linux-port.md](docs/linux-port.md)                                                             | What is ready for Linux and what is left                         |
| [docs/diagrams](docs/diagrams)                                                                       | Twenty-two diagrams: processes, packages, data, features, build  |
| [design/README.md](design/README.md)                                                                 | The design canvas and the design system "Atelier Paper"          |

</details>

## Security

How to report a vulnerability, and what counts as one: [SECURITY.md](SECURITY.md).

## Licence

[MIT](LICENSE). The components it is built from keep their own licences: see [THIRD-PARTY-NOTICES.md](THIRD-PARTY-NOTICES.md).

The screenshots show a demo library made just for them: public-domain works from [The Cleveland Museum of Art, Open Access](https://www.clevelandart.org/open-access), under [CC0 1.0](https://creativecommons.org/publicdomain/zero/1.0/). Each picture's [credit](https://smidjaworks.github.io/smidja-explorer/credits/).
