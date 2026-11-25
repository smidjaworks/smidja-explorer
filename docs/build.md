# Build and dependencies

Date: 2026-11-22, updated 2026-11-25. Status: built for the app, the worker with libvips and the portable folder; ONNX Runtime, the GPU pack, the catalogue and the installer are still design.

Decision record: [ADR 0018](adr/0018-build-and-dependencies.md). Diagram: [dependencies.svg](diagrams/dependencies.svg).

`reflib` and `rlworker` are working names.

Facts about third-party tools were checked against their documentation and release pages on 2026-11-22. Items marked *(verify)* could not be confirmed that way and are tested in phase 0. Version numbers are the latest seen that day, not final pins.

## Summary

- Three toolchains: Go, Node, Zig. No MSVC, MSYS2, Rust, Python or CMake.
- The Go app is built without cgo.
- All native code is in one Zig project, the worker, plus two small C shim files compiled by Zig.
- Native libraries are downloaded as prebuilt binaries, pinned by version and hash. None of them is compiled from source here.
- The portable folder, and later the installer, contains the app, the worker and the image decoders. The GPU runtime, models and gallery-dl are downloaded by the app when first needed.

## Which language for which part

| Language | Part | Why there |
|---|---|---|
| Go | App: UI bridge, HTTP routes, the three databases, scanner and watcher, job queue, worker supervision, sources and capture, evidence and merge, model downloads, caption HTTP client | Owner's main language; none of it needs native libraries |
| TypeScript (Preact) | UI: virtual grid, viewer, sidebar, review screen, settings | Runs in the webview |
| Zig | Worker: protocol loop, thread pool, MD5, model pre- and post-processing, batching. Only what needs the C libraries; the perceptual hash and the tokenizer are Go | Owner is comfortable with it; one toolchain compiles Zig and C and cross-compiles |
| C | Two shim files, an estimated 400 to 500 lines together: one over libvips, one over ONNX Runtime | See below |

### Why the C shims

Zig 0.17 removed `@cImport`, the built-in way to use a C header directly. The choices now are a separate `translate-c` build package, or declaring the C functions by hand in Zig.

- **libvips** has a variadic, macro-heavy API on top of GObject. Translating its headers is the hard case for any tool, and a mistake in a variadic call is a crash, not a compile error.
- **ONNX Runtime** exposes its API as one struct of several hundred function pointers. Declaring that by hand in Zig is error-prone, and it changes with every release.

So each library gets a small C file that includes the real header, calls the dozen functions we need, and exposes plain functions. Zig declares those few functions with `extern` and never sees the library headers. Zig's bundled C compiler builds the shims as part of `zig build`.

The alternative, the `translate-c` package for the ONNX Runtime header, would cut the C by more than half. It is worth trying in phase 0; the shim is the safe default.

## Toolchains

| Tool | Version policy | Used for | Notes |
|---|---|---|---|
| Go | Pinned in `go.mod`; **64-bit** | App | The app holds hundreds of megabytes of vectors in memory and the 32-bit address space is too small. On the dev machine the 32-bit build (`windows/386`) comes first on `PATH` and a 64-bit one is in `C:\Program Files\Go\bin`; the build tasks set `GOARCH=amd64`, so the app is 64-bit either way. |
| Go version | 1.27, as `go.mod` says | Wails v3 needs 1.26 or later | The installed 1.27.3 |
| golangci-lint | v2.15.0, installed with the 64-bit Go | `wails3 task lint` and `wails3 task fmt` | Config in `.golangci.yml` |
| Wails CLI (`wails3`) | v3, pinned exactly (3.1.0 on 2026-11-22) | Generates bindings, runs the build tasks, dev mode, installer | Builds are Taskfiles that the CLI runs |
| Node and npm | 22.12 or later, pinned in `.nvmrc` | UI build (Vite 8) | Build time only |
| Zig | Exactly one release (0.17.1 at the time of writing), recorded as `zig` in `deps.lock.json` | Worker and shims | Pre-1.0; upgrading is a deliberate task. The worker build stops with a message when another release is installed (`go run ./cmd/fetchdeps -check-zig`) |
| NSIS | Any recent | Installer | Not needed until the app is shared; the first builds are a portable folder |

## Dependencies and where they come from

### Built from source by us

| Component | Language | Output |
|---|---|---|
| App | Go | `reflib.exe` |
| UI | TypeScript | `frontend/dist`, embedded in `reflib.exe` |
| Worker | Zig and two C files | `rlworker.exe` |

### Libraries compiled into our binaries

| Library | Into | Fetched by | From | Licence |
|---|---|---|---|---|
| Wails v3 | App | `go mod` | Go module proxy | MIT |
| `modernc.org/sqlite` (pure-Go SQLite, FTS5 included) | App | `go mod` | Go module proxy | BSD-style |
| Bun and its SQLite dialect (`github.com/uptrace/bun`), the mapper and migration runner ([ADR 0029](adr/0029-bun-and-sql-migrations.md)) | App | `go mod` | Go module proxy | BSD-2-Clause |
| File watcher: the Windows API through `golang.org/x/sys` ([ADR 0037](adr/0037-watching-library-folders.md)); no library of its own | App | `go mod` | Go module proxy | BSD-style |
| Preact 11, `@preact/signals`, `@wailsio/runtime`, Vite 8 and `@preact/preset-vite` | UI | `npm install` (the build task) | npm registry | MIT |
| Vitest 5, `@testing-library/preact`, happy-dom | Nothing: they run the UI's unit tests (`wails3 task test`) | `npm install` (the build task) | npm registry | MIT |
| `github.com/santhosh-tekuri/jsonschema/v6` (JSON Schema, draft 2020-12) and `golang.org/x/text`, which it uses | Nothing: a Go test checks the worker protocol's golden transcripts against `schema.json` (`internal/worker/schema_test.go`, `wails3 task test`) | `go mod` | Go module proxy | Apache-2.0; BSD-3-Clause |
| Zig standard library | Worker | Comes with Zig | ziglang.org | MIT |
| mingw-w64 runtime | Worker | Comes with Zig (`lib/libc/mingw`) | mingw-w64.org | ZPL-2.1 |

### Prebuilt native libraries

| Library | Purpose | From | Form | Fetched when | Reaches the user how |
|---|---|---|---|---|---|
| libvips and its decoders | Decode, resize, encode | libvips' official Windows build: `libvips/build-win64-mxe` releases on GitHub, `vips-dev-x64-web-<version>-static.zip` | Zip with headers, the import library and one DLL | Build, by `cmd/fetchdeps` | `libvips-42.dll` beside the worker, in the portable folder (the installer later) |
| ONNX Runtime C header | Compile the ONNX Runtime shim | The ONNX Runtime package (see note) | Header files | Build | Not shipped |
| ONNX Runtime with CUDA provider | Inference | Same package, GPU build | DLLs | Run | GPU pack download |
| CUDA runtime (cuBLAS, cuFFT, cuRAND, NVRTC, runtime) and cuDNN | GPU maths for ONNX Runtime | NVIDIA (see note) | DLLs | Run | GPU pack download |
| WebView2 runtime | Renders the UI | Microsoft; preinstalled on Windows 11 | System component | Never | Already present; the Wails installer can bootstrap it |

Notes on the three that need care:

- **libvips variant.** The `web` variant has no GPL components and reads JPEG, PNG, WebP, GIF and AVIF *(TIFF to be confirmed in phase 0)*. It does not read PSD or HEIC (HEVC is left out of all prebuilt binaries). The `all` variant adds GPL components. The `-static` flavour of `web` is the one used: every decoder is inside one file, `libvips-42.dll` (19 MB), and the archive ships its headers and the import library `lib/libvips.lib`. It reads JPEG, PNG, WebP, GIF, AVIF, TIFF and SVG (checked with 8.18.7 on 2026-11-24). The builds are made with llvm-mingw, which is the GNU ABI that Zig's `x86_64-windows-gnu` target uses.
- **ONNX Runtime source.** On 2026-11-22 the `microsoft/onnxruntime` GitHub repository and its release downloads returned 404, with no announcement found. The binaries are still published as the NuGet package `Microsoft.ML.OnnxRuntime.Gpu.Windows` (a `.nupkg` is a zip) and in the PyPI wheel. Plan on NuGet as the source and re-check GitHub in phase 0 *(verify the package holds both the DLLs and the C headers)*. The latest version seen was 1.32.0; GPU builds since 1.27 target CUDA 13 with cuDNN 9.
- **CUDA and cuDNN.** NVIDIA publishes per-component archives that download without a login, and separate PyPI wheels that pip uses. Whether an app may fetch them onto a user's machine is a licence question that the documents do not answer directly: the CUDA licence allows shipping a listed set of runtime DLLs with an application, and cuDNN has its own licence. For a personal tool this does not matter. Before sharing the app, read both licences; the fallback is asking the user to install CUDA and cuDNN themselves and pointing the app at them.

### Programs run as subprocesses

| Program | Purpose | From | Fetched when | Licence |
|---|---|---|---|---|
| gallery-dl | Download posts with metadata (`--write-metadata`); metadata only (`-j`) | Its Codeberg releases (`codeberg.org/mikf/gallery-dl`), a standalone `.exe` with checksums | Run, on first use | GPL-2.0 |
| ffmpeg (later) | Video frame extraction | A prebuilt Windows build | Run, when video support exists | LGPL or GPL depending on build |
| Caption server (Qwen VL behind an API) | Caption model | Run by the owner | Never by us | n/a |

### Models

Downloaded at run time from Hugging Face according to the catalogue ([ADR 0014](adr/0014-model-management.md)). Each has its own licence, shown in the catalogue. ONNX exports with separate image and text models exist for SigLIP, SigLIP 2 and CLIP; the WD taggers ship as `model.onnx` with a `selected_tags.csv`.

## Pinning: one lock file

`deps.lock.json` is the single source of truth for every fetched binary: Zig itself, the libvips archive, the ONNX Runtime package, each CUDA and cuDNN file, gallery-dl. Each entry has a version, URL, size and SHA-256.

Today it holds the Zig release, which the worker build checks, and libvips. `cmd/fetchdeps` (Go) reads it, downloads what is missing, refuses an archive whose size or SHA-256 differs, and unpacks into `worker/deps/`, which is not in git. `wails3 task worker:deps` runs it, and the worker's build and tests depend on that task.

Zig's own package manager is not used, so there is no `worker/build.zig.zon` ([ADR 0018](adr/0018-build-and-dependencies.md), amended 2026-11-25). One file is to be generated from the lock file in phase 4 and checked against it, never edited by hand:

- `catalogue/runtime.json`, which the app reads to download the GPU pack and tools.

There is no CI; the checks run on the owner's machine.

`catalogue/models.json` is separate, because models are chosen by the user and updated independently of app releases.

One version must agree in three places: the ONNX Runtime header the worker was compiled against, the DLL in the GPU pack, and the lock file. The worker reports the version it was built against in `hello`, the pack manifest carries its version, and the app refuses a pack that does not match.

## The worker in detail

The full description of the worker's parts is in [worker.md](worker.md); the wire format is in [protocol.md](design/protocol.md). This section keeps what the build needs: the modules and the two shim headers.

### Modules

| File | Language | Responsibility |
|---|---|---|
| `main.zig` | Zig | Start-up, `hello`, reader loop, shutdown on stdin end-of-file |
| `protocol.zig` | Zig | Request and response types, JSON encode and decode, a mutex-guarded stdout writer |
| `pool.zig` | Zig | Thread pool for decode jobs; the queues; the count of requests in flight |
| `handlers.zig` | Zig | One function per method; the model methods answer `runtime_missing` until phase 4 |
| `image.zig` | Zig | Reads the file once, MD5 over the bytes, calls the libvips shim |
| `os.zig` | Zig | Windows specifics: no crash dialogs, binary pipes, wide and long paths |
| `vips_shim.c`, `vips_shim.h` | C | Plain functions over libvips |
| `infer.zig` | Zig | Runtime state, sessions per model, one inference thread per loaded model that gathers requests into batches, error mapping |
| `shims.zig` | Zig | Hand-written declarations of the two shims' C functions |
| `ort_shim.c`, `ort_shim.h` | C | Opens ONNX Runtime at run time; plain functions over its C API |
| `models.zig` | Zig | Per-family logic: pre-processing from the manifest, normalising embeddings, tagger thresholds and names |

`infer.zig`, `ort_shim.c`, `ort_shim.h` and `models.zig` come with phase 4; the others are built ([worker/README.md](../worker/README.md)).

### The libvips shim

The worker reads each file into memory once. The same bytes are hashed for the MD5 and handed to libvips, so a file is read from disk a single time.

```c
/* vips_shim.h : every function returns 0 on success */
int   rl_vips_init(int threads);

/* Thumbnail from an in-memory file. Also returns the original size, a small
   grey image for the perceptual hash, the detected format, and the embedded
   metadata as key and value strings, each ending in a zero byte. */
int   rl_thumbnail(const void *file, size_t file_len,
                   int size, int quality, int format,       /* 0 = webp, 1 = jpeg */
                   void **out, size_t *out_len,
                   int *orig_w, int *orig_h,
                   char source_format[16],                   /* "jpeg", "png", ... */
                   unsigned char *grey32,                    /* 32 * 32; NULL to skip */
                   char **meta, size_t *meta_len);           /* NULL to skip */

/* Decode to a square RGB buffer for a model. resize: 0 squash, 1 crop, 2 pad.
   Transparent pixels are composited onto white. */
int   rl_decode_rgb(const void *file, size_t file_len,
                    int size, int resize, unsigned char **rgb);

void  rl_vips_free(void *p);
const char *rl_vips_error(void);   /* per thread; copies and clears libvips' error buffer */
```

The header as built is `worker/src/vips_shim.h`. It has `rl_vips_init`, `rl_thumbnail`, `rl_vips_free`, and `rl_vips_formats` (the formats for `hello`); its `rl_vips_error` returns a copy to free with `rl_vips_free`. `rl_decode_rgb` comes with phase 4.

File names never reach libvips, which removes the question of path encoding on Windows: Zig opens the file with the wide-character API and passes bytes.

### The ONNX Runtime shim

The whole ONNX Runtime C API is reached through one exported function, `OrtGetApiBase`, so nothing needs to be linked at build time. The shim:

1. Receives the GPU pack folder from the `load_runtime` request.
2. Opens `onnxruntime.dll` **by full path**, with that folder added to the DLL search path so the CUDA provider and the CUDA and cuDNN DLLs resolve from it. Windows ships its own old `onnxruntime.dll` in the system folder, and a load by name can pick that one up.
3. Looks up `OrtGetApiBase` and asks for the API version it was compiled against. A null answer means the DLL is older than the header; the shim reports that as a version mismatch.
4. Reports which providers are available.

```c
/* ort_shim.h : every function returns 0 on success */
int   rl_ort_load(const wchar_t *runtime_dir, char *version, int version_cap,
                  int *has_cuda);
int   rl_ort_open(const wchar_t *model_path, int use_cuda, int gpu_mem_limit_mb,
                  void **session);
int   rl_ort_run(void *session,
                 const void *input, const long long *shape, int rank, int elem_type,
                 float **output, long long *out_shape, int *out_rank);
void  rl_ort_close(void *session);
void  rl_ort_free(void *p);
const char *rl_ort_error(void);
```

Until `load_runtime` succeeds, model requests fail with `runtime_missing`, and thumbnail requests work normally.

### Threading

- One reader thread parses requests and hands them out.
- One control thread runs `hello`, `load_runtime`, `load_model` and `unload_model` in order, so a slow model load never blocks the reader.
- Decode jobs run on a pool sized to the CPU. libvips' own internal threading is turned down so the two do not multiply.
- Each loaded model has one inference thread that gathers requests for a few milliseconds and runs them as a batch, which is what makes GPU inference efficient.
- All threads write responses through one locked writer, so lines never interleave.

## Repository layout

```
reflib/
  go.mod
  main.go                    wiring: the data folder and its stores
  shell.go, window.go        the running app: services, log, single instance, window, shutdown
  startup.go, databases.go   the start-up window: a data folder out of reach or to move, a database to update or from a newer app
  places.go                  REFLIB_PLACES
  Taskfile.yml              build tasks: the worker, the notices, the portable folder, tests, the dbtool tasks
  deps.lock.json            the single source of truth for fetched binaries
  cmd/
    fetchdeps/              fetches what deps.lock.json pins into worker/deps/
    dbtool/                 the migrations of the three database files, for development
    synthlib/               writes the synthetic library: a folder tree of images from a seed
    measure/                the phase 0 targets measured headless on a library folder (measured-targets.md)
    notices/                writes internal/notices/licences.json on every build
    portable/               makes bin/portable/reflib/ and its zip
  internal/
    contracts/              shared types and interfaces; depends on nothing else
    api/                    the call surface to the UI: DTOs, events, service interfaces
    app/                    Wails services, HTTP routes, the walks and the thumbnail backlog
    library/
      sqlitelib/            library.db: models, queries, migrations/ (SQL, up and down)
      memlib/               the same interface held in memory, for tests
      libtest/              the tests both of them run
    sqlitedb/               how a database file is opened and migrated; shared by the three stores
      dbtest/               the tests every schema must pass
    thumbs/                 ThumbStore in memory
      sqlitethumbs/         thumbs.db: the store and its migrations/
      thumbtest/            the tests both of them run
    vectors/                the half-precision form of a vector; VectorStore in memory
      sqlitevec/            vectors.db: the store and its migrations/
      vectest/              the tests both of them run
    index/                  scanner, the walk of a library folder, what a watch reports
    transfer/               copy and move: one at a time, the clash question, progress
    notices/                licences.json, the components the app ships with their licences
    phash/                  the perceptual hash
    worker/                 worker process supervision and protocol client
    platform/               the OS-specific operations behind contracts.Platform: *_windows.go, other.go, fake.go
    jobs/                   later: the scheduler for every kind of job, once there is more than the thumbnail backlog
    pipeline/               later: extractors, describers, aggregation, classifier, merge
    capture/                later: origin, filename parsers, gallery-dl
    models/                 later: catalogue, downloader, GPU pack, tools
    caption/                later: OpenAI-compatible client
    policy/                 later: local or remote check, sent log
  frontend/                 Preact, Vite
    scripts/                tokens.mjs: writes ui/tokens.css from ui/tokens.json
    src/
      i18n/                 the message catalogue: en.ts, the typed t(), dates, numbers and sizes
      ui/                   the design system ported: tokens, stylesheet, one file per component
      views/                the screens, built from ui/
      test/                 helpers for the unit tests (*.test.ts and *.test.tsx lie beside the code)
  worker/
    build.zig
    deps/                   what cmd/fetchdeps unpacks (libvips); not in git
    src/                    the files listed above
  catalogue/                later
    models.json             model manifests
    runtime.json            generated from deps.lock.json
  build/                    Wails build tasks, Windows resources; licenses/ with the texts the notices need
  docs/
  design/                   sources of the design canvas, design system and diagram page
```

## Build steps

```
1. fetch      cmd/fetchdeps: the libvips archive          -> worker/deps/vips
2. zig build  worker/src/*.zig + the libvips shim         -> bin/rlworker.exe
                                                             + bin/libvips-42.dll beside it
3. wails3 build
     notices              cmd/notices                     -> internal/notices/licences.json
     generate bindings    Go services                     -> frontend/bindings
     npm install, vite build  frontend/                   -> frontend/dist
     go build (cgo off)   embeds frontend/dist            -> bin/reflib.exe
4. stage      no step of its own: step 2 installs into bin/
5. cmd/portable  bin/, LICENSE, notices, licence texts     -> bin/portable/reflib/ and its zip (installer later)
```

**Step 1, fetch.** `cmd/fetchdeps` reads `deps.lock.json`, downloads what is missing, refuses an archive whose size or SHA-256 differs, and unpacks it into `worker/deps/`. `wails3 task worker:deps` runs it, and the build runs that task when it is needed. The ONNX Runtime headers are not fetched yet. The design had Zig's package manager do this from `build.zig.zon` (a `.nupkg` is a zip under another extension *(verify Zig accepts it)*); it is not used today.

**Step 2, worker.** A sketch of `worker/build.zig` as designed, using calls that exist in Zig 0.17.1. The real file differs: no ONNX Runtime yet, libvips read from `worker/deps/vips` and linked by its import library with `addObjectFile(b.path("deps/vips/lib/libvips.lib"))`, and only `libvips-42.dll` installed beside the worker. The app's build runs it as `zig build --release=safe --prefix .. --prefix-exe-dir bin`.

```zig
const std = @import("std");

pub fn build(b: *std.Build) void {
    const target = b.standardTargetOptions(.{
        .default_target = .{ .cpu_arch = .x86_64, .os_tag = .windows, .abi = .gnu },
    });
    const optimize = b.standardOptimizeOption(.{ .preferred_optimize_mode = .ReleaseSafe });

    const vips = b.dependency("vips_dev", .{}); // prebuilt archive, hash-checked
    const ort = b.dependency("onnxruntime", .{}); // headers only at build time

    const mod = b.createModule(.{
        .root_source_file = b.path("src/main.zig"),
        .target = target,
        .optimize = optimize,
        .link_libc = true,
    });

    // The shims are the only code that sees the library headers.
    mod.addCSourceFile(.{ .file = b.path("src/vips_shim.c"), .flags = &.{"-std=c11"} });
    mod.addCSourceFile(.{ .file = b.path("src/ort_shim.c"), .flags = &.{"-std=c11"} });
    mod.addIncludePath(b.path("src"));
    mod.addIncludePath(vips.path("include"));
    mod.addIncludePath(vips.path("include/glib-2.0"));
    mod.addIncludePath(vips.path("lib/glib-2.0/include"));
    mod.addIncludePath(ort.path("include"));

    // libvips is linked at build time; ONNX Runtime is opened at run time.
    mod.addLibraryPath(vips.path("lib"));
    mod.linkSystemLibrary("vips", .{ .use_pkg_config = .no });
    mod.linkSystemLibrary("glib-2.0", .{ .use_pkg_config = .no });
    mod.linkSystemLibrary("gobject-2.0", .{ .use_pkg_config = .no });

    const exe = b.addExecutable(.{ .name = "rlworker", .root_module = mod });
    b.installArtifact(exe);

    // Ship the decoders beside the worker.
    b.installDirectory(.{
        .source_dir = vips.path("bin"),
        .install_dir = .bin,
        .install_subdir = "",
        .include_extensions = &.{".dll"},
    });
}
```

`ReleaseSafe` keeps bounds and overflow checks on in the Zig code, which is the right trade for a process whose job is to survive bad input.

**Step 3, app.** Wails v3 builds through Taskfiles: `Taskfile.yml` at the root and one per platform under `build/`. `wails3 build` runs them: generate the TypeScript bindings from the Go services, build the UI, then `go build`. Wails v3 needs no cgo on Windows, and its Windows Taskfile sets `CGO_ENABLED=0` and `GOARCH=amd64`. Before it, the task `notices` writes `internal/notices/licences.json`, which the app embeds.

**Steps 2 and 4 from the Taskfile.** The worker build is the task `worker`, which `build` depends on, so one command still builds everything. It needs `worker:deps`, and first checks that Zig is the release `deps.lock.json` names. There is no staging task: `zig build` installs `rlworker.exe` and `libvips-42.dll` straight into `bin/`, beside `reflib.exe`.

**Step 5, package.** Until the app is shared, this step only copies the app, the worker, the libvips DLL and the licences into one folder: `wails3 task portable` builds, then `cmd/portable` fills `bin/portable/reflib/` and writes `bin/portable/reflib-portable.zip`. The licences come from `internal/notices/licences.json`, which `wails3 task notices` writes on every build (`cmd/notices`): the Go modules compiled in, the UI's npm production packages, the libraries in libvips' DLL, and the fixed parts of `build/licenses/components.json`. The texts it cannot find in a package are kept in `build/licenses/`: libvips' libraries in `vips/` (named in `vips/libraries.json`, fetched once from each project's repository), `@wailsio/runtime` in `npm/`, the Go and Zig standard libraries and the mingw-w64 runtime at the top. A library added to libvips' build needs a row and a text there, or the generator stops. Later: `wails3 package` builds an NSIS installer from a script under `build/windows/nsis`, which in Wails' template includes the WebView2 bootstrapper. That script was trimmed from this repository with the rest of the installer tasks; it comes back with the installer, edited once to add the worker, the libvips DLL and a licences folder.

## Development loop

| Change | Command | Turnaround |
|---|---|---|
| UI | `wails3 dev` (hot reload) | Instant |
| Go | `wails3 dev` rebuilds and restarts | Seconds |
| Zig worker | `wails3 task worker` writes `bin/rlworker.exe`, with the app closed (Windows keeps a running program's file locked); `zig build test` in `worker/` for its tests | Seconds |
| Worker alone | Pipe a JSON line into `rlworker.exe` in a terminal and read the reply | Instant; no app needed |

The app finds the worker through the variable `REFLIB_WORKER` when it is set, else beside its own program, else in `bin/` under the current folder, which is where `wails3 dev` finds it (`worker.Locate`).

### Running the app on test folders only

Two environment variables keep a run for development or a test away from the owner's own folders and data:

| Variable | Does | Form |
|---|---|---|
| `REFLIB_DATA` | Takes the place of the default data folder: `library.db`, `thumbs.db`, `vectors.db` and the log are kept there | A folder path; made on the first start |
| `REFLIB_PLACES` | Replaces the standard folders and the drives in the tree (`platform.WithPlaces`); the first is the folder the app starts in | `Name=Path;Name=Path`; an entry without `Name=` is named after its folder; every path is full |

With both set, a fresh data folder has no library folders and no saved tabs, so the first folder the app lists is the first place. The log says `places from REFLIB_PLACES only: ...` at the start. A `REFLIB_PLACES` that names no full path stops the app before it opens a window, instead of falling back to the owner's folders. In Git Bash:

```
REFLIB_DATA=/c/tmp/reflib-data REFLIB_PLACES='Test=C:\tmp\reflib-test' bin/reflib.exe
```

Because the protocol is text on stdin and stdout, the worker can be tested end to end with a file of requests and a file of expected replies.

The image routes are services mounted on paths, which Wails v3 checks before the Vite dev server, so they work in dev mode ([wails.md](wails.md#constraints-that-shape-the-code)).

## What is on disk at run time

```
<program folder>/           the portable folder; the installer's folder later
  reflib.exe                 app, UI embedded
  rlworker.exe               worker
  libvips-42.dll             libvips with its decoders, one DLL
  licenses/                  one text per component, from internal/notices
  LICENSE, THIRD-PARTY-NOTICES.md

<data folder>/               %LOCALAPPDATA%\reflib, or REFLIB_DATA; can be moved from the settings; best on an SSD
  data-folder.json           in the default folder only: names the data folder when the owner moved it
  library.db
  library.db.before-migration.bak   the copy made before a schema change
  thumbs.db
  vectors.db                 phase 4
  logs/                      reflib.log, reflib.old.log, crash.log
  window.json                where the window was

<models folder>/             setting; can be large
  runtime/
    gpu-pack-<version>/      onnxruntime.dll, CUDA provider, CUDA and cuDNN DLLs
    tools/gallery-dl.exe
  models/
    <model id>/              ONNX files, tag lists, manifest
```

## The GPU pack

One versioned folder containing ONNX Runtime's GPU build together with the exact CUDA and cuDNN DLLs that build was compiled against. `catalogue/runtime.json` lists each file with its URL, size and SHA-256. The app downloads them from the original publishers, verifies them, and unpacks them into one folder so that everything resolves from one place.

The expected DLL set for a CUDA 13 build, inferred from the package metadata and still to be confirmed against the binaries: the CUDA runtime, cuBLAS and cuBLASLt, cuFFT, cuRAND, NVRTC, and cuDNN with its companion DLLs.

The pack is tied to a worker version, as described under Pinning.

If the user already has a matching CUDA Toolkit installed, the pack still uses its own copies. That costs disk space and avoids version mismatches.

## Licences

| Component | Licence | What it requires of us |
|---|---|---|
| This repository's own code | MIT ([LICENSE](../LICENSE)) | The notice goes with every copy |
| libvips | LGPL-2.1 or later | Keep it a separate, replaceable DLL; ship its licence |
| libvips' decoders, `web` variant, inside `libvips-42.dll` | libheif LGPL-3.0 or later; FriBidi, GLib, libexif, librsvg LGPL-2.1 or later; Pango, proxy-libintl LGPL-2.0 or later; cairo MPL-1.1; FreeType FTL; the rest MIT, BSD, Apache-2.0, Zlib, libpng, libtiff, IJG | Ship their licences; the DLL stays replaceable, which LGPL-3.0 asks too |
| ONNX Runtime | MIT | Notice |
| CUDA, cuDNN | NVIDIA licences | Downloaded onto the user's machine, not shipped by us; unresolved for distribution, see above |
| gallery-dl | GPL-2.0 | Separate program, downloaded from its own releases |
| Wails, `@wailsio/runtime`, Preact, `@preact/signals` and `@preact/signals-core` | MIT | Notice |
| Vite, `@preact/preset-vite`, TypeScript, Prettier | MIT, Apache-2.0 | None: used to build, not shipped |
| Vitest, `@testing-library/preact`, happy-dom | MIT | None: used for the tests, not shipped |
| `github.com/santhosh-tekuri/jsonschema/v6`, `golang.org/x/text` | Apache-2.0, BSD-3-Clause | None: used for the Go tests, not shipped |
| modernc SQLite | BSD-style | Notice |
| mingw-w64 runtime (in the worker) | ZPL-2.1 | Notice; its text is in `build/licenses/mingw-w64.txt` |
| Bun and its SQLite dialect | BSD-2-Clause | Notice |
| `golang.org/x/sys` | BSD-3-Clause | Notice |
| Indirect Go modules: go-humanize, go-ole, inflection, go-isatty, go-strftime (MIT); msgpack, tagparser (BSD-2-Clause); xsync (Apache-2.0); bigfft, go-hex, modernc.org/libc, mathutil, memory (BSD-3-Clause) | As listed | Notice; each is in `internal/notices/licences.json` with its text |
| Geist and Geist Mono fonts | SIL OFL 1.1 | Ship the licence with the font files (`frontend/src/ui/fonts/OFL.txt`); do not sell the fonts on their own |
| Models | Per model | Shown in the catalogue before download |

The list a user sees is [THIRD-PARTY-NOTICES.md](../THIRD-PARTY-NOTICES.md); keep the two in step. This is a summary for planning, not legal advice. It only becomes important if the app is distributed to others.

## Linux, later

| Piece | Change |
|---|---|
| Worker target | `zig build -Dtarget=x86_64-linux-gnu` |
| libvips | System package, or a prebuilt archive |
| ONNX Runtime | The Linux package; opened with the same dynamic-load code (`dlopen`) |
| CUDA, cuDNN | NVIDIA's Linux libraries |
| App | `wails3 build` on Linux; WebKitGTK is the one build dependency there |

## Checks for phase 0

Toolchain and native libraries:

- [x] Install 64-bit Go: in `C:\Program Files\Go\bin`, beside the 32-bit one that comes first on `PATH`.
- [x] `zig build` links the worker against the prebuilt libvips archive: `addObjectFile` on `lib/libvips.lib`, and the DLL is installed beside the worker.
- [x] Which libvips flavour to ship: `web-static`, one DLL, import library included.
- [ ] The libvips shim thumbnails JPEG, PNG, WebP, AVIF and GIF from memory, including a file with a Japanese name and a path with spaces. Done for PNG, GIF and SVG, with a Japanese name and a space in it; JPEG, WebP and AVIF wait for the test corpus.
- [x] A truncated file returns `decode_failed` and does not crash the worker (a test in `image.zig`).
- [ ] Where to get ONNX Runtime: is the GitHub repository back, and does the NuGet package contain DLLs and headers?
- [ ] The ONNX Runtime shim opens the DLL by full path, creates a CUDA session, runs one model, and matches a reference vector.
- [ ] The exact CUDA and cuDNN DLL list for the pinned ONNX Runtime version, and where each is fetched from.
- [ ] Whether the `translate-c` package handles the ONNX Runtime header well enough to drop that shim.
- [x] Zig's package manager unpacks each archive, or the fetch script is needed: the fetch script, `cmd/fetchdeps`, for libvips.

App:

- [x] A Wails v3 project with a Preact 11 frontend builds with `CGO_ENABLED=0`, and the two extra tasks (worker build, staging) run from the Taskfile. Built: the worker is the task `worker`; staging needed no task of its own.
- [ ] A service route serves a 10 KB blob into an `<img>` fast enough for a grid, in production and in dev mode.
- [ ] The same route serves a 30 MB original into the viewer without a visible stall. Responses are fully buffered on Windows, so this is the case that could fail.
- [ ] Files dropped from Explorer onto the window arrive with their paths. (Dragging out is not supported.)
- [ ] Pipe throughput: a thousand thumbnails as base64 JSON lines.

Data:

- [ ] Read `Zone.Identifier` on a sample of real files, to see how much source data exists.
