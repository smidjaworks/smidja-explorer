# Build and dependencies

Decision record: [ADR 0018](adr/0018-build-and-dependencies.md). Diagram: [dependencies.svg](diagrams/dependencies.svg). `reflib` and `rlworker` are working names. Built: the app, the worker with libvips and the ONNX Runtime shim, the GPU pack and the models' catalogue, the portable folder. The installer comes in phase 8; items marked *(verify)* are still to be tested. The repository's layout is in [AGENTS.md](../AGENTS.md#where-things-are).

## Summary

- Three toolchains: Go, Node, Zig. No MSVC, MSYS2, Rust, Python or CMake.
- The Go app is built without cgo.
- All native code is the Zig worker, plus one small C shim per C library, compiled by Zig.
- Native libraries are prebuilt downloads pinned by version and hash; none is compiled here.
- The portable folder (later the installer) holds the app, the worker and the image decoders. The GPU runtime and models are downloaded by the app when first needed.

## Which language for which part

| Language            | Part                                                                                                                                                                                                                                |
|---------------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Go                  | The app: UI bridge, routes, databases, scanner and watcher, jobs, worker supervision, sources, merge, classifier, model downloads, perceptual hash, tokenizer; the description client in phase 5. None of it needs native libraries |
| TypeScript (Preact) | The UI, in the webview                                                                                                                                                                                                              |
| Zig                 | The worker: protocol loop, thread pool, MD5, model pre- and post-processing, batching. One toolchain compiles Zig and C                                                                                                             |
| C                   | A shim per C library, a few hundred lines                                                                                                                                                                                           |

Zig 0.17 removed `@cImport`. libvips' API is variadic and macro-heavy on GObject (a wrong variadic call crashes rather than failing to compile), and ONNX Runtime's is one struct of several hundred function pointers that changes every release. So each library gets a C file that includes the real header and exposes a few plain functions, which Zig declares with `extern`. The `translate-c` package might replace the ONNX Runtime shim *(verify)*.

## Toolchains

| Tool                 | Version                                        | Used for                                               | Notes                                                                                                                                                                                          |
|----------------------|------------------------------------------------|--------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Go                   | 1.27 (`go.mod`; Wails needs 1.26+), **64-bit** | App                                                    | The vectors need more than a 32-bit address space. On the dev machine the 32-bit Go comes first on `PATH` and a 64-bit one is in `C:\Program Files\Go\bin`; the build, lint and test tasks set `GOARCH=amd64` |
| golangci-lint        | v2.15.0, installed with the 64-bit Go          | `wails3 task lint`, `wails3 task fmt`                  | Config in `.golangci.yml`                                                                                                                                                                      |
| Wails CLI (`wails3`) | 3.1.0, pinned exactly                          | Bindings, build tasks (Taskfiles), dev mode, installer |                                                                                                                                                                                                |
| Node and npm         | 22.12 or later (`.nvmrc`)                      | UI build (Vite 8)                                      | Build time only                                                                                                                                                                                |
| Zig                  | 0.17.1, recorded as `zig` in `deps.lock.json`  | Worker and shims                                       | Pre-1.0; upgrading is a deliberate task. The build stops on another release (`go run ./cmd/fetchdeps -check-zig`)                                                                              |
| NSIS (`makensis`)    | 3.x                                            | Installer                                              | Build time only; zlib/libpng licence, with bzip2 and LZMA parts; its stub runs inside the installer, which the licence allows without a notice. Not on the development machine yet: `winget install NSIS.NSIS` (all users, asks for an administrator) or `scoop install nsis` (extras bucket, the current user); then a new shell|

There is no CI; the checks run on the owner's machine.

## Dependencies

### Built here

| Component    | Language                                                                                                | Output                                    |
|--------------|---------------------------------------------------------------------------------------------------------|-------------------------------------------|
| App          | Go                                                                                                      | `reflib.exe`                              |
| UI           | TypeScript                                                                                              | `frontend/dist`, embedded in `reflib.exe` |
| Command line | Go, a console program, no database code (`cmd/rl`, [ADR 0028](adr/0028-command-line-and-mcp-server.md)) | `rl.exe`                                  |
| Worker       | Zig and C                                                                                               | `rlworker.exe`                            |

### Libraries compiled in or used by the tests

| Library                                                                                                                                                                                                                                                                                                                                                              | Into                                                                                                      | From                                                       | Licence                                                                             |
|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------|------------------------------------------------------------|-------------------------------------------------------------------------------------|
| Wails v3                                                                                                                                                                                                                                                                                                                                                             | App                                                                                                       | Go module proxy                                            | MIT                                                                                 |
| `modernc.org/sqlite` (pure Go, FTS5)                                                                                                                                                                                                                                                                                                                                 | App                                                                                                       | Go module proxy                                            | BSD-style                                                                           |
| Bun and its SQLite dialect ([ADR 0029](adr/0029-bun-and-sql-migrations.md))                                                                                                                                                                                                                                                                                          | App                                                                                                       | Go module proxy                                            | BSD-2-Clause                                                                        |
| `golang.org/x/sys`, also for the file watcher ([ADR 0037](adr/0037-watching-library-folders.md))                                                                                                                                                                                                                                                                     | App                                                                                                       | Go module proxy                                            | BSD-3-Clause                                                                        |
| `github.com/go-ole/go-ole`, the shell's recycle bin for `Files.Restore` ([ADR 0046](adr/0046-phase-3b-views-undo-export-and-update-path.md))                                                                                                                                                                                                                         | App                                                                                                       | Go module proxy                                            | MIT                                                                                 |
| `golang.org/x/text`: the plural form and the digits of the count in the tray's state line ([ADR 0040](adr/0040-the-app-keeps-running-in-the-tray.md)); NFKC, the form searched text, tag names and the names the merge reads are folded to ([ADR 0045](adr/0045-phase-3-merge-review-and-search.md))                                                                 | App                                                                                                       | Go module proxy                                            | BSD-3-Clause                                                                        |
| `golang.org/x/image` v0.45.0: its `webp` decoder reads the stored thumbnails for the colour palettes ([ADR 0057](adr/0057-colour-palette-and-search-by-colour.md))                                                                                                                                                                                                   | App                                                                                                       | Go module proxy                                            | BSD-3-Clause                                                                        |
| `github.com/eliben/go-sentencepiece` v0.7.0, with `google.golang.org/protobuf`: SigLIP 2's tokenizer in `internal/tokenize` ([ADR 0047](adr/0047-phase-4-fast-models.md) §2)                                                                                                                                                                                         | App                                                                                                       | Go module proxy                                            | Apache-2.0; BSD-3-Clause                                                            |
| `github.com/modelcontextprotocol/go-sdk` v1.9.0, the official MCP SDK, tools only over standard input and output (`internal/mcp`, [ADR 0028](adr/0028-command-line-and-mcp-server.md)); with `github.com/google/jsonschema-go`, `github.com/segmentio/encoding` and `segmentio/asm`, `github.com/yosida95/uritemplate/v3`, `golang.org/x/oauth2`, `x/sync`, `x/time` | App                                                                                                       | Go module proxy                                            | Apache-2.0 (older parts MIT); MIT; MIT; BSD-3-Clause; BSD-3-Clause                  |
| `AdobeCompat-v2.icc` of [Compact ICC Profiles](https://github.com/saucecontrol/Compact-ICC-Profiles), a profile compatible with Adobe RGB (1998), 374 bytes, embedded by `internal/standin` for the stand-ins of Adobe RGB raw previews ([ADR 0056](adr/0056-stand-in-images-for-more-formats.md))                                                                   | App                                                                                                       | The file in `internal/standin/profiles/`, with its licence | CC0-1.0                                                                             |
| Preact 11, `@preact/signals`, `@wailsio/runtime`, Vite 8, `@preact/preset-vite`                                                                                                                                                                                                                                                                                      | UI                                                                                                        | npm                                                        | MIT                                                                                 |
| Vitest 5, `@testing-library/preact`, happy-dom                                                                                                                                                                                                                                                                                                                       | UI tests only                                                                                             | npm                                                        | MIT                                                                                 |
| ESLint 10 with `@eslint/js`, typescript-eslint 8 (on TypeScript 6, aliased beside TypeScript 7 as `typescript7` for the type check) and `eslint-plugin-react-hooks`                                                                                                                                                                                                  | UI lint only (`wails3 task lint`), not shipped                                                            | npm                                                        | MIT; dependencies MIT, Apache-2.0, ISC, BSD; `minimatch` BlueOak-1.0.0 (permissive) |
| `github.com/santhosh-tekuri/jsonschema/v6`                                                                                                                                                                                                                                                                                                                           | Go tests only: the protocol's golden transcripts against `schema.json` (`internal/worker/schema_test.go`) | Go module proxy                                            | Apache-2.0                                                                          |
| Zig standard library, mingw-w64 runtime                                                                                                                                                                                                                                                                                                                              | Worker                                                                                                    | Come with Zig                                              | MIT; ZPL-2.1                                                                        |

### Prebuilt native libraries

| Library                             | Purpose                                                      | From                                                                                  | Fetched                                                  | Reaches the user                              |
|-------------------------------------|--------------------------------------------------------------|---------------------------------------------------------------------------------------|----------------------------------------------------------|-----------------------------------------------|
| libvips and its decoders            | Decode, resize, encode                                       | `libvips/build-win64-mxe` releases on GitHub: `vips-dev-x64-web-<version>-static.zip` | Build, by `cmd/fetchdeps`                                | `libvips-42.dll` beside the worker            |
| ONNX Runtime C header and CPU build | Compile the ONNX Runtime shim; the worker's tests on the CPU | NuGet `Microsoft.ML.OnnxRuntime` 1.32.0 (headers, `runtimes/win-x64/native`, licence) | Build, by `cmd/fetchdeps` into `worker/deps/onnxruntime` | Not shipped                                   |
| ONNX Runtime with CUDA provider     | Inference                                                    | Same package, GPU build                                                               | Run                                                      | GPU pack                                      |
| cuBLAS, cuBLASLt and cuDNN 9        | GPU maths                                                    | NVIDIA's redistributable archives                                                     | Run                                                      | GPU pack                                      |
| WebView2 runtime                    | Renders the UI                                               | Preinstalled on Windows 11                                                            | Never                                                    | Present; the installer ships no bootstrapper and, when it is missing, says where to get it from Microsoft|

- **libvips.** The `web` variant has no GPL components; `all` adds them. The `-static` flavour is used: every decoder in one 19 MB `libvips-42.dll`, with headers and the import library `lib/libvips.lib`. It reads JPEG, PNG, WebP, GIF, AVIF, TIFF and SVG, not PSD or HEIC. It is built with llvm-mingw, the GNU ABI of Zig's `x86_64-windows-gnu` target.
- **ONNX Runtime.** The `microsoft/onnxruntime` GitHub repository answers 404 (checked 2026-11-30). The NuGet package `Microsoft.ML.OnnxRuntime.Gpu.Windows` (a zip) holds the DLLs and the C headers and is the source; 1.32.0 is checked ([phase 4 spike](phase4-spike.md#2-the-runtime-pack)). GPU builds since 1.27 target CUDA 13.0 with cuDNN 9.
- **CUDA and cuDNN.** NVIDIA publishes per-component archives that download without a login, listed with size and SHA-256 in its `redistrib_<version>.json` manifests. The app fetches them from NVIDIA onto the owner's machine, showing each archive's licence; we host no mirror ([phase 4 spike](phase4-spike.md#licences)).

### Programs run as subprocesses

| Program                           | Purpose                                                                                                                                                                                                        | From                                                                                                      | Fetched                                                                                    | Licence                                                             |
|-----------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------------------|--------------------------------------------------------------------------------------------|---------------------------------------------------------------------|
| ffmpeg                            | Video frames, later                                                                                                                                                                                            | A prebuilt Windows build                                                                                  | With video support                                                                         | LGPL or GPL by build                                                |
| `llama-server` (llama.cpp) b12774 | The description model and the text model on a loopback address, started and stopped by the app ([ADR 0008](adr/0008-two-tier-image-description.md), [0059](adr/0059-model-contracts-and-search-by-meaning.md)) | llama.cpp's release zip for CUDA 13.5 on Windows; its two licence texts from GitHub at the build's commit | Run, like the GPU pack, after its licence is shown (catalogue entry `llama-server-b12774`) | MIT; nlohmann/json MIT; `libomp.dll` Apache-2.0 WITH LLVM-exception |

### Models

Downloaded at run time from Hugging Face per the catalogue ([ADR 0014](adr/0014-model-management.md)), each with its licence shown. ONNX exports with separate image and text models exist for SigLIP, SigLIP 2 and CLIP; the WD taggers ship as `model.onnx` with `selected_tags.csv`.

### The updates' address and key

The app's own updates (board 120, [ADR 0058](adr/0058-release-installer-updates-and-languages.md)) come from GitHub Releases. Two build values turn them on, **both empty by default, which is off**: `reflib/internal/update.ReleasesURL`, the API address of the newest release, and `reflib/internal/update.PublicKey`, the Ed25519 public key `SHA256SUMS.sig` is checked with (base64 or hex). `wails3 build` passes them from the environment:

```
REFLIB_UPDATES_URL=https://api.github.com/repos/<owner>/<repo>/releases/latest REFLIB_UPDATES_KEY=<base64 key> wails3 build
```

How a release is signed and published is in the ADR (Publishing a release). The key is `crypto/ed25519` from Go's standard library; no new dependency.

### The catalogue's address

The catalogue (`internal/models/catalogue.json`) is built into the app and updates from **this project's repository for now**; a separate repository or service for it is planned later, and only the address will change. The address is `models.CatalogueURL`, **empty by default, which is off**: nothing is contacted. Once the repository is published, a build sets it to the raw address of `catalogue.json` on the branch `catalogue`:

```
go build -ldflags "-X reflib/internal/models.CatalogueURL=https://raw.githubusercontent.com/<owner>/<repo>/catalogue/internal/models/catalogue.json"
```

(in `wails3 build`, add the `-X` to `BUILD_FLAGS`' `-ldflags` in `build/windows/Taskfile.yml`). The owner's advanced setting `models.catalogueUrl` overrides it. Publishing a catalogue means raising its `version` above the app's; what a fetched catalogue may change is in [ADR 0047](adr/0047-phase-4-fast-models.md) §16.

## Pinning: one lock file

`deps.lock.json` is the single source of truth for every fetched binary, each with version, URL, size and SHA-256. It holds the Zig release (checked by the worker build), libvips and the CPU package of ONNX Runtime (its header and the test runtime). What the app downloads at run time, the GPU pack's files and the models, is pinned the same way in the catalogue, `internal/models/catalogue.json`. An entry may name the folders of the archive to `keep`, so only those are unpacked. `cmd/fetchdeps` downloads what is missing, refuses an archive whose size or hash differs, and unpacks into a folder strictly below `worker/deps/` (not in git); a lock file naming any other `dir` is refused, since that folder is emptied first. Zig's package manager is not used, so there is no `build.zig.zon`.

One ONNX Runtime version must agree in three places: the header the worker was compiled against (reported in `hello`), the DLL in the GPU pack (in its catalogue entry), and the lock file. The app refuses a pack that does not match.

## The worker in detail

The worker's parts, threads and memory are in [worker.md](worker.md); the wire format is [protocol.md](design/protocol.md). This section holds the two shim interfaces.

### The libvips shim

The header is `worker/src/vips_shim.h`; `worker/src/shims.zig` declares the same functions for Zig, and the two are kept in step by hand. Every function returns 0 (`RL_OK`) on success, else `RL_UNSUPPORTED`, `RL_DECODE_FAILED` or `RL_INTERNAL`.

| Function                                              | Does                                                                                                                                                                                                                                                                                                    |
|-------------------------------------------------------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `rl_vips_init(threads, log)`                          | Starts libvips with that many threads of its own per image; `log` receives every libvips and GLib log line with its level                                                                                                                                                                               |
| `rl_exif_value_length(s)`                             | How much of an EXIF string as libvips writes it is the value, without libexif's repeated reading                                                                                                                                                                                                        |
| `rl_vips_formats()`                                   | The loadable formats as a JSON array, for `hello`                                                                                                                                                                                                                                                       |
| `rl_thumbnail(file, len, size, quality, format, ...)` | From bytes in memory: the encoded thumbnail (WebP or JPEG), the original's size after its orientation tag, the detected format, and optionally the 32 by 32 grey image and the metadata as zero-ended key and value strings                                                                             |
| `rl_vips_error()`                                     | A copy of libvips' error text, cleared after                                                                                                                                                                                                                                                            |
| `rl_vips_free(p)`                                     | Frees whatever the shim returned                                                                                                                                                                                                                                                                        |
| `rl_prepare(file, len, specs, n, outs)`               | Phase 4: from one decode (orientation applied, sRGB), a square RGB buffer per pre-processing spec: its size, the fit (0 squash, 1 crop to the centre square, 2 pad to a square on the padding colour), the interpolation (bilinear or bicubic) and the padding colour, which also replaces transparency |

File names never reach libvips: Zig opens the file with the wide-character API and passes bytes, read once for both the MD5 and the decode.

### The ONNX Runtime shim

The whole C API is reached through one exported function, `OrtGetApiBase`, so nothing is linked at build time. The shim receives the GPU pack folder from `load_runtime`, opens `onnxruntime.dll` **by full path** with that folder on the DLL search path (Windows ships an old `onnxruntime.dll` of its own): `SetDefaultDllDirectories(LOAD_LIBRARY_SEARCH_DEFAULT_DIRS)`, `AddDllDirectory(folder)`, then `LoadLibraryExW(path, LOAD_LIBRARY_SEARCH_DLL_LOAD_DIR | LOAD_LIBRARY_SEARCH_DEFAULT_DIRS)`, as cuDNN loads its parts by name ([phase 4 spike](phase4-spike.md#3-loading-onnx-runtime-from-zig)), asks for the API version it was compiled against (null means the DLL is older: a version mismatch), and reports the providers. Until it succeeds, model requests fail with `runtime_missing`.

The header is `worker/src/ort_shim.h`, declared again for Zig in `shims.zig`; the Windows loading is in `os.zig`. Every function returns `RL_ORT_OK` (0), else `RL_ORT_FAILED` with the runtime's text in `err`, `RL_ORT_NO_API` (the DLL is another release than the header's, 1.32.0) or `RL_ORT_NO_PROVIDER` (the CUDA provider could not be appended: no fall-back to the CPU).

| Function                                                                                                 | Does                                                                                                                                                                             |
|----------------------------------------------------------------------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `rl_ort_init(get_api_base, log, verbose, version, &has_cuda, err, len)`                                  | Takes the API from `OrtGetApiBase`, makes the environment with a logger that hands every line to the worker's log, reports the DLL's version and whether it offers CUDA          |
| `rl_ort_open(path, opts, &session, err, len)`                                                            | A session on the file (UTF-16 path); with `cuda`, the CUDA provider on `device_id` with `use_tf32` 0, the `kSameAsRequested` arena, cuDNN's heuristic search and `gpu_mem_limit` |
| `rl_ort_inputs`, `rl_ort_outputs`                                                                        | Each input's or output's name, element type and shape, -1 for a dimension that varies                                                                                            |
| `rl_ort_run(session, input, elem, data, bytes, dims, rank, output, &out, out_dims, &out_rank, err, len)` | One input tensor to one output, widened to float32                                                                                                                               |
| `rl_ort_close`, `rl_ort_free`                                                                            | Close a session; free what `rl_ort_run` returned                                                                                                                                 |

## Build steps

```
1. fetch        cmd/fetchdeps: libvips, ONNX Runtime (CPU) -> worker/deps/vips, worker/deps/onnxruntime
2. zig build    worker/src + the libvips shim              -> bin/rlworker.exe, bin/libvips-42.dll
3. wails3 build
     notices              cmd/notices                      -> internal/notices/licences.json
     models:docs          cmd/modeldocs                    -> docs/models.md
     generate bindings    Go services                      -> frontend/bindings
     npm install, vite build                               -> frontend/dist
     go build (cgo off)   embeds frontend/dist             -> bin/reflib.exe
     go build ./cmd/rl    a console program                -> bin/rl.exe
4. stage        no step of its own: step 2 installs into bin/
5. cmd/portable bin/, LICENSE, notices, licence texts      -> bin/portable/reflib/ and its zip, installer-files.nsh
6. installer    go build ./cmd/rlsetup; makensis           -> bin/rlsetup.exe, bin/reflib-<version>-amd64-installer.exe
```

`wails3 build` runs all of it: the task `build` depends on `worker`, which depends on `worker:deps` and first checks the Zig release.

- **Worker.** `worker/build.zig` targets `x86_64-windows-gnu`, `ReleaseSafe` by default (bounds and overflow checks stay on in a process that must survive bad input), compiles `vips_shim.c` against the headers in `deps/vips` and `ort_shim.c` against the ONNX Runtime header in `deps/onnxruntime`, links `lib/libvips.lib`, and installs `libvips-42.dll` beside the worker. The app's build runs `zig build --release=safe --prefix .. --prefix-exe-dir bin`, straight into `bin/`.
- **App.** Wails v3 builds through `Taskfile.yml` and the per-platform Taskfiles under `build/`; the Windows one sets `CGO_ENABLED=0` and `GOARCH=amd64`.
- **Notices.** `cmd/notices` collects the Go modules compiled in, the UI's npm production packages, the libraries inside libvips' DLL and the fixed rows of `build/licenses/components.json`. Texts not found in a package are in `build/licenses/`: libvips' libraries in `vips/` (named in `vips/libraries.json`), `@wailsio/runtime` in `npm/`, the Go and Zig standard libraries and mingw-w64 at the top. A library added to libvips' build needs a row and a text there, or the generator stops.
- **The models page.** `cmd/modeldocs` (`wails3 task models:docs`, also run by the build) writes [models.md](models.md) from `internal/models/catalogue.json`: each model by purpose, with its description, files, addresses, SHA-256, licences and how to get the files by hand; the licences' plain lines come from `frontend/src/i18n/en.ts`. Its test fails when the page differs from what it writes.
- **Package.** `wails3 task portable` builds, writes its own files into `bin/portable/reflib/` over the last ones and writes `bin/portable/reflib-portable.zip` from those files only. It removes nothing, so a `models` folder the app made there stays and is not zipped ([ADR 0047](adr/0047-phase-4-fast-models.md) §4). It also writes `bin/portable/installer-files.nsh`, the same files by name for the installer.
- **Installer.** `wails3 task installer` runs `portable`, builds `bin/rlsetup.exe` (the installer's helper, `cmd/rlsetup`) and runs `makensis` on `build/windows/nsis/project.nsi` ([ADR 0058](adr/0058-release-installer-updates-and-languages.md), board 121): Wails v3's template and `wails_tools.nsh` (made by `wails3 update build-assets`; it changes only with Wails), the texts in English and Czech in `languages.nsh`, the welcome picture `welcome.bmp` (the app's icon on ink, 328 by 628, made from `build/appicon.png`), the version and copyright read from `build/windows/info.json`. The installer holds the portable folder's files and nothing else: no NVIDIA file and no WebView2 bootstrapper. It stops before building when `makensis` is not on `PATH`. A Go test checks the script (`cmd/rlsetup`, `TestInstallerScript*`): every text in both languages, no recursive removal but WebView2's folder, signing off.

### The installer

```
reflib-<version>-amd64-installer.exe   the wizard: Welcome, the folder, the components, installing, finished
  /S                                   silent: no page, no question; a running app is asked to quit
  /UPDATE                              the app's own update: only the progress; the app starts again at the end
  /D=<folder>                          the program folder of a first install
exit codes: 0 done, 1 cancelled, 2 the app did not close, 3 a newer version is installed, 4 the files could not be written
```

What it writes and what uninstall takes away is board 121's table: the program folder (by default `%LOCALAPPDATA%\Programs\Reference library`), the shortcuts, the uninstall entry under `HKCU\...\Uninstall\Reference library`, `rl` on the user's PATH, the `Run` value `reference-library` when ticked. The data folder and the models folder stay unless ticked at uninstall; then only the app's own files there go, by name (`internal/uninstall`). Try it only with `REFLIB_DATA` set to a scratch data folder and `/D=` a scratch program folder: the installer asks the app of that data folder to quit; the uninstall entry, the shortcuts and the PATH are the current user's own, so a trial adds them and its uninstall takes them away.

## Development loop

| Change       | Command                                                                                                           | Turnaround |
|--------------|-------------------------------------------------------------------------------------------------------------------|------------|
| UI           | `wails3 dev` (hot reload)                                                                                         | Instant    |
| Go           | `wails3 dev` rebuilds and restarts                                                                                | Seconds    |
| Zig worker   | `wails3 task worker`, with the app closed (Windows locks a running program's file); `zig build test` in `worker/` | Seconds    |
| Worker alone | Pipe a JSON line into `rlworker.exe` and read the reply                                                           | Instant    |

The app finds the worker through `REFLIB_WORKER`, else beside its own program, else in `bin/` under the current folder, which is where `wails3 dev` finds it (`worker.Locate`). The image routes work in dev mode because Wails checks them before the Vite server ([wails.md](wails.md#constraints-that-shape-the-code)).

### Running the app on test folders only

Two environment variables keep a run away from the owner's own folders and data:

| Variable            | Does                                                                                                                                                                                                                                                                                       | Form                                                                                          |
|---------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|-----------------------------------------------------------------------------------------------|
| `REFLIB_DATA`       | Replaces the default data folder: the databases and the log are kept there                                                                                                                                                                                                                 | A folder path; made on the first start                                                        |
| `REFLIB_PLACES`     | Replaces the standard folders and drives in the tree (`platform.WithPlaces`); the first is the start folder                                                                                                                                                                                | `Name=Path;Name=Path`; an entry without `Name=` is named after its folder; every path is full |
| `REFLIB_BACKGROUND` | Keeps the windows out of the owner's way during a check: off screen, off the taskbar, never taking the focus, and no icon in the tray; the web view keeps its own data in `webview` under the data folder and goes on drawing off screen, so PrintWindow screenshots and UI Automation still work (`background.go`) | `1`                                                                                           |

With both set, a fresh data folder has no library folders and no saved tabs, so the app starts in the first place. The log says `places from REFLIB_PLACES only: ...`. A `REFLIB_PLACES` without a full path stops the app before it opens a window, rather than falling back to the owner's folders. In Git Bash:

```
REFLIB_DATA=/c/tmp/reflib-data REFLIB_PLACES='Test=C:\tmp\reflib-test' bin/reflib.exe
```

A check that drives the app adds `REFLIB_BACKGROUND=1` and works through UI Automation patterns (Invoke, Value, Toggle), not `SetFocus` and typed keys, which would bring the window forward.

### The models on scratch folders

`cmd/modelrig` sets up and checks the real pack and models on generated data, with nothing downloaded and nothing timed ([ADR 0039](adr/0039-measuring-performance-on-request.md)); then `bin/reflib.exe` runs with `REFLIB_DATA` and `REFLIB_PLACES` on the scratch folders.

| Command                                             | Does                                                                                                                                                                                                                                                                                                               |
|-----------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `modelrig images -out <folder>`                     | 24 generated photo-like landscapes (`photo_NN.jpg`), each with a smaller re-encoded copy (`_small`) and a cropped one (`_crop`)                                                                                                                                                                                    |
| `modelrig install -data -lib -models -from [-hold]` | Marks `-lib` as a library folder, sets the models folder, puts `-hold` on the governor's program list, links the pack's archive and the model files in from a folder that holds them already, installs each through `models.Manager` with its licence accepted, so the known-answer checks run, and sets the roles |
| `modelrig teach -data -names [-medium] [-state]`    | Confirms or rejects a medium on files, as review does, while the app runs                                                                                                                                                                                                                                          |
| `modelrig answer -data [-n]`                        | Confirms each file's most confident suggestion and rejects its least confident one, for the comparison of the taggers                                                                                                                                                                                              |
| `modelrig report -data`                             | Reads back what the app wrote and prints a verdict per check (the app stopped)                                                                                                                                                                                                                                     |
| `modelrig badpack -data -out`                       | Copies the data folder and the pack, damages one byte of one DLL in the copy, and asks a real worker for the runtime                                                                                                                                                                                               |

## What is on disk at run time

```
<program folder>/           the portable folder, or the installer's: %LOCALAPPDATA%\Programs\Reference library
  reflib.exe                 app, UI embedded
  rl.exe                     the command line; `rl mcp` connects an assistant (ADR 0028)
  rlworker.exe               worker
  libvips-42.dll             libvips with its decoders
  licenses/                  one text per component, from internal/notices
  LICENSE, THIRD-PARTY-NOTICES.md
  uninstall.exe              the installer's copy only

<data folder>/               %LOCALAPPDATA%\reflib, or REFLIB_DATA; movable from the settings; best on an SSD
  data-folder.json           in the default folder only: names the data folder after a move
  library.db
  library.db.before-migration-<UTC time>.bak   the copies made before a schema change, the last three
  library.db.failed-update-<UTC time>   a file whose update failed, set aside when the copy is put back; never replaced or deleted
  library.db.damaged-<UTC time>   a file that failed its check, set aside with its -wal and -shm; never deleted (ADR 0046)
  session.json               the running marker (the copy that runs) and what the start-up window decided about a damaged library.db
  thumbs.db                  thumbs.db.damaged-<UTC time> when one SQLite called damaged was set aside
  vectors.db                 the images' embeddings and look-alike groups; set aside and made again when damaged
  textvectors.db             phase 5: the descriptions' embeddings by the text model, same schema; made again from
                             the descriptions in library.db; not backed up
  logs/                      reflib.log, reflib.old.log, crash.log; files.jsonl, the file log of every change to the owner's files, and its older files (ADR 0050);
                             mcp.jsonl, every call of an assistant, 10 MB a file, ten kept (ADR 0028)
  window.json                where the window was
  installer-result.json      after an update the app started: the installer's exit code, read at the next start (ADR 0058)

<models folder>/             models beside the app unless changed in Settings; can be large
  runtime/<version>/         the GPU pack: onnxruntime.dll, CUDA provider, CUDA and cuDNN DLLs
  models/<model id>/         ONNX files, tag lists, manifest; GGUF files of a model llama-server runs
  llama-server/<version>/    llama-server.exe (the CUDA 13.5 build), its 22 DLLs (llama, ggml, the CUDA backend,
                             14 CPU backends loaded by name, libomp), licences/ and pack.json; download/ keeps
                             the zip got by hand and the two licence texts
```

`llama-server` comes as a runtime of its own (catalogue entry `llama-server-b12774`, role `runtime:llama-server`), downloaded and checked like the GPU pack: the 24 files of section 11 of the [phase 5 spike](phase5-spike.md#11-the-llama-server-pack-entry) taken out of llama.cpp's zip and each checked by size and SHA-256, llama.cpp's MIT text and nlohmann/json's fetched from GitHub at the build's commit; about 278 MB on disk. It needs the GPU pack: it loads `cublas64_13.dll` and `cublasLt64_13.dll` from the pack's folder, which the app puts first on its `PATH`, so NVIDIA's cudart zip of the release is not needed. Its files are checked by size before each start (and hashed again when one changed); one that is not the catalogue's fails the download ("Download again").

It runs one process per model in use (the description model, the text model), on `127.0.0.1` with a free port, without a console, its output in `reflib.log` with its name and process ID, with `--parallel 1 --cache-ram 0`, `--reasoning off` for a description model, and locked down: `--no-webui`, `--cors-origins localhost --no-cors-credentials`, and a random API key at each start in its environment (`LLAMA_API_KEY`), which the app's requests carry. The app starts it when the description job has work, and stops it a minute after the work is done, when a full-screen program or another hold frees the card, and at the end (ADR 0059 §2).

## The GPU pack

One versioned folder with ONNX Runtime's GPU build and the exact CUDA and cuDNN DLLs it was compiled against (for ONNX Runtime 1.32.0: its three DLLs, cuBLAS and cuBLASLt 13, and the ten cuDNN 9 DLLs; the CUDA runtime is linked into the provider, cuFFT only for FFT operators; the list with sizes and SHA-256 is in the [phase 4 spike](phase4-spike.md#the-dll-list)). The catalogue (`internal/models/catalogue.json`) lists each file with URL, size and SHA-256; the app downloads from the original publishers, verifies and unpacks into one folder. The pack is tied to a worker version (see Pinning) and uses its own copies even when a CUDA Toolkit is installed.

## Licences

The list users see is [THIRD-PARTY-NOTICES.md](../THIRD-PARTY-NOTICES.md), and `internal/notices/licences.json` holds every shipped component with its text; keep them in step with the tables above. What the licences ask of us:

| Component                                                                          | Licence                                                                                                                                                    | Requires                                                                                                                                 |
|------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------------------------------------------------|
| This repository                                                                    | MIT ([LICENSE](../LICENSE))                                                                                                                                | The notice with every copy                                                                                                               |
| libvips and the decoders in `libvips-42.dll`                                       | LGPL-2.1+ (libheif LGPL-3.0+; FriBidi, GLib, libexif, librsvg LGPL-2.1+; Pango, proxy-libintl LGPL-2.0+); cairo MPL-1.1; FreeType FTL; the rest permissive | A separate, replaceable DLL; their licences shipped                                                                                      |
| CUDA, cuDNN                                                                        | NVIDIA licences                                                                                                                                            | Downloaded from NVIDIA onto the user's machine after its licence is shown; not shipped, not mirrored                                     |
| `llama-server` (llama.cpp b12774), nlohmann/json, LLVM OpenMP                      | MIT, MIT, Apache-2.0 WITH LLVM-exception                                                                                                                   | Downloaded onto the user's machine after its licences are shown, their texts kept with it and listed under About › Licences; not shipped |
| Geist and Geist Mono                                                               | SIL OFL 1.1                                                                                                                                                | `frontend/src/ui/fonts/OFL.txt` with the fonts; not sold on their own                                                                    |
| Go modules, npm packages, ONNX Runtime, mingw-w64 (`build/licenses/mingw-w64.txt`) | MIT, BSD, Apache-2.0, ZPL-2.1                                                                                                                              | Notice                                                                                                                                   |
| Build and test tools (Vite, TypeScript, Prettier, Vitest, jsonschema and the like) | MIT, Apache-2.0, BSD                                                                                                                                       | None: not shipped                                                                                                                        |
| Models                                                                             | Per model                                                                                                                                                  | Shown in the catalogue before download                                                                                                   |

Indirect Go modules: go-humanize, inflection, go-isatty, go-strftime (MIT); msgpack, tagparser (BSD-2-Clause); xsync (Apache-2.0); bigfft, go-hex, modernc.org/libc, mathutil, memory (BSD-3-Clause); the MCP SDK's jsonschema-go, segmentio/encoding, segmentio/asm (MIT), uritemplate, x/oauth2, x/sync, x/time (BSD-3-Clause). This is a planning summary, not legal advice.

## Linux, later

| Piece        | Change                                                         |
|--------------|----------------------------------------------------------------|
| Worker       | `zig build -Dtarget=x86_64-linux-gnu`                          |
| libvips      | System package or a prebuilt archive                           |
| ONNX Runtime | The Linux package, opened with `dlopen`                        |
| CUDA, cuDNN  | NVIDIA's Linux libraries                                       |
| App          | `wails3 build` on Linux; WebKitGTK is the one build dependency |

## The race detector

`go test -race` runs in WSL only, decided in phase 4c. The Go first on `PATH` on the dev machine is windows/386, which has no race detector, and the 64-bit Go needs cgo with a C compiler for it; `zig cc` fails with ThreadSanitizer, and no other C compiler is installed. The app's build stays cgo-off. In WSL, from the repository: `go test -race -short ./internal/...`.
