# 0018: Three toolchains, prebuilt native libraries

Status: Proposed (2026-11-22); phase 0 tests it. Amended 2026-11-25: how the dependencies are fetched, as built (below)

## Context

The app depends on native libraries (libvips, ONNX Runtime, CUDA, cuDNN) that are hard to build from source on Windows. The build should need as few tools as possible, be reproducible, and not require MSVC, MSYS2, Rust, Python or CMake.

## Decision

**Three toolchains, each pinned to one version:**

| Toolchain | Builds |
|---|---|
| Go, 64-bit | The app (`reflib.exe`), with cgo disabled |
| Node and npm | The Preact UI, which the Go build embeds |
| Zig | The worker (`rlworker.exe`) and its two C shim files |

The Wails CLI drives the Go and UI builds; NSIS packages the installer.

**Native libraries are fetched as prebuilt binaries.** The only C compiled here is our own two shim files.

| Library | Fetched from | When | Used how |
|---|---|---|---|
| libvips and its decoders | libvips' official Windows build on GitHub, `web` variant | Build time | Headers and import libraries to link the worker; DLLs shipped beside it |
| ONNX Runtime C headers | The ONNX Runtime NuGet package | Build time | Compile the shim only |
| ONNX Runtime DLLs with CUDA provider | Same package | Run time, by the app | Opened dynamically by the worker |
| CUDA and cuDNN DLLs | NVIDIA | Run time, by the app | Loaded by ONNX Runtime |
| gallery-dl | Its Codeberg releases | Run time, by the app | Run as a subprocess |
| Models | Hugging Face | Run time, by the app | Loaded by the worker |

**One lock file.** `deps.lock.json` pins every fetched binary by version, URL, size and SHA-256. `build.zig.zon` and the app's runtime catalogue are generated from it. The model catalogue is separate.

**The worker links only what always ships.** libvips is linked at build time. ONNX Runtime is opened at run time through its single entry point, so the worker has no link-time dependency on it and runs without it. The worker reports the ONNX Runtime version it was built against, and the app refuses a GPU pack that does not match.

**Build order:** fetch pinned dependencies, `zig build` the worker, then `wails3 build` (which builds the UI and embeds it), then stage the worker and DLLs next to the app and package. The details, including the repository layout and the dev loop, are in [build.md](../build.md).

## Alternatives considered

- **cgo with MinGW or `zig cc`**: puts a C toolchain and pkg-config into the Go build ([0005](0005-worker-process.md)).
- **Building libvips from source**: dozens of dependencies and a build system of its own; the official Windows build exists for this reason.
- **vcpkg or Conan**: adds a package manager and, in practice, MSVC.
- **Linking ONNX Runtime at build time**: simpler code, but the worker would not start without a gigabyte of GPU libraries present.
- **Requiring the user to install the CUDA Toolkit**: no download logic, but a manual multi-gigabyte install with exact version matching. Kept as the fallback if the licence question below goes the wrong way.

## Consequences

- A clean machine needs Go, Node, Zig and NSIS; no compiler suite.
- The app ships as a folder: two executables plus the libvips DLLs.
- The libvips Windows build is made with llvm-mingw, which matches Zig's GNU target. ONNX Runtime is built with MSVC but exposes a plain C API, so the mismatch does not matter. Both are phase 0 tests.
- **ONNX Runtime's source is unsettled.** Its GitHub repository and release downloads returned 404 on 2026-11-22. The NuGet package is the planned source; this has to be re-checked before pinning.
- **Whether an app may download NVIDIA's libraries onto a user's machine is unresolved.** It does not matter for a personal tool. Before sharing the app, read the CUDA and cuDNN licences.
- The exact list of CUDA and cuDNN DLLs has to be established once per pinned version.
- Other licences: libvips is LGPL and stays a replaceable DLL; its `web` variant has no GPL components. gallery-dl is GPL and stays a separate downloaded program. Model licences vary and are shown in the catalogue.
- A Linux build changes where libraries come from, not how the build works.

## Amended 2026-11-25: fetched by a Go command, not by Zig

The owner asked for this record to follow the build as it is.

- **`cmd/fetchdeps` fetches, Zig does not.** It reads `deps.lock.json`, downloads what is missing, refuses an archive whose size or SHA-256 differs, and unpacks it into `worker/deps/`; `wails3 build` runs it when the folder is missing (`wails3 task worker:deps`). The worker's `build.zig` links what is there. There is no `build.zig.zon`: Zig fetches nothing, so the build needs no network once `worker/deps/` is filled.
- **libvips is the static archive** of libvips' Windows build, its `web` variant, still shipped as one replaceable DLL (`libvips-42.dll`) beside the worker.
- **The lock file also pins the Zig version** (`"zig": "0.17.1"`), checked before the worker is built (`fetchdeps -check-zig`).
- **ONNX Runtime and the GPU pack come the same way in phase 4:** their headers into the lock file and `cmd/fetchdeps` for the build; their DLLs downloaded by the app at run time against a catalogue made from the same lock file. Nothing in this changes the decision above that the worker opens ONNX Runtime at run time.
- **No CI yet.** The checks run on the owner's machine (`wails3 task test`, `lint`, `build`); a CI job is not planned until the app is shared.
