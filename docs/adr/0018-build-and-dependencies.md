# 0018: Three toolchains, prebuilt native libraries

Status: Accepted

## Context

The native libraries (libvips, ONNX Runtime, CUDA, cuDNN) are hard to build on Windows. The build should need few tools, be reproducible, and need no MSVC, MSYS2, Rust, Python or CMake.

## Decision

**Three toolchains, each pinned:** Go 64-bit for the app (`smidja-explorer.exe`, cgo off); Node and npm for the Preact UI, embedded by the Go build; Zig for the worker (`smidja-worker.exe`) and its two C shims. The Wails CLI drives the Go and UI builds; NSIS packages the installer.

**Native libraries are fetched prebuilt.** The only C compiled here is the two shims.

| Library                              | From                                                            | When                 | Use                                                                       |
|--------------------------------------|-----------------------------------------------------------------|----------------------|---------------------------------------------------------------------------|
| libvips and decoders                 | libvips' Windows build on GitHub, `web` variant, static archive | Build                | Linked into the worker; shipped as one replaceable DLL (`libvips-42.dll`) |
| ONNX Runtime headers                 | ONNX Runtime NuGet package                                      | Build                | The shim only                                                             |
| ONNX Runtime DLLs with CUDA provider | Same package                                                    | Run time, by the app | Opened dynamically by the worker                                          |
| CUDA and cuDNN DLLs                  | NVIDIA                                                          | Run time, by the app | Loaded by ONNX Runtime                                                    |
| Models                               | Hugging Face                                                    | Run time, by the app | Loaded by the worker                                                      |

**One lock file, fetched by Go.** `deps.lock.json` pins every fetched binary by system, version, URL, size and SHA-256, and the Zig version (`"zig": "0.17.1"`, checked by `fetchdeps -check-zig`). `cmd/fetchdeps` downloads what is missing, refuses a size or SHA-256 mismatch, and unpacks into `worker/deps/`; `wails3 build` runs it when the folder is missing (`wails3 task worker:deps`). `build.zig` links what is there; there is no `build.zig.zon`, so Zig needs no network. ONNX Runtime's headers come through the lock file; its DLLs and the rest of the GPU pack are downloaded by the app, pinned by the model catalogue ([0014](0014-model-management.md)).

**The worker links only what always ships.** ONNX Runtime is opened at run time through its single entry point, so the worker runs without it; the app refuses a GPU pack whose version differs from the one the worker was built against.

**Build order:** fetch, `zig build` the worker, `wails3 build`, stage the worker and DLL beside the app, package ([build.md](../build.md)).

**No CI for the checks.** `wails3 task test`, `lint` and `build` run on the owner's machine until the app is shared, the Go tests in a Linux container there ([0086](0086-the-go-tests-run-in-linux.md)); CI only builds and publishes the site ([0064](0064-user-guide-and-product-site.md)).

## Consequences

- A clean machine needs Go, Node, Zig and NSIS. The app ships as a folder: three executables (the app, `smidja.exe` and the worker) and the libvips DLL.
- libvips' build uses llvm-mingw, matching Zig's GNU target; ONNX Runtime is MSVC-built behind a plain C API.
- NVIDIA's licences do not speak of an app that downloads the libraries for its user; they were read and the download stays ([0047](0047-phase-4-fast-models.md) §11). The fallback is the user installing the CUDA Toolkit. The exact DLL list is set once per pinned version.
- libvips is LGPL as a replaceable DLL (the `web` variant has no GPL parts); model licences are shown in the catalogue.
- Rejected: cgo in the Go build ([0005](0005-worker-process.md)), libvips from source, vcpkg or Conan, linking ONNX Runtime at build time.
- A Linux build changes where libraries come from, not how the build works.
