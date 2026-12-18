# The Linux port

Later, outside any phase ([ADR 0011](adr/0011-windows-first-portable.md)): Windows first, Linux after it, CUDA as on Windows, no macOS. Not started; this is the plan for when it is.

## What is ready

- All of `internal/...` and `cmd/...` compiles for Linux: `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go vet -tags purego ./...` (Wails v3.1 needs the `purego` tag or cgo on Linux).
- All OS code is in `internal/platform`, behind `contracts.Platform`, `contracts.Files` and `contracts.Desktop`. `other.go` stubs every method for other systems; a Linux package goes beside `windows/` (the package doc says how).
- Names compare in one place: `contracts.NameKey`, `PathKey`, `Within`, `SameName`, `SamePath`. `NamesFoldCase` says whether they fold case.
- The UI handles paths only in `frontend/src/folderpath.ts`, with the separator and the case rule from Go's `BootInfo`; ESLint forbids hand-written Windows paths elsewhere. Its tests cover a POSIX rule.
- The worker's `os.zig` has a working POSIX side (sleep, timed wait, env, full path, file stamp, dlopen of ONNX Runtime), compiled for Linux but never run. ORT paths are `os.OrtPath`, UTF-16 on Windows and UTF-8 elsewhere.
- Every library and runtime names its `system`: the entries of `deps.lock.json` and the runtimes of `internal/models/catalogue.json`. The app and `cmd/fetchdeps` take only their own system's, so Linux ones are added beside the Windows ones. None is yet, so the app on Linux offers no GPU pack, rather than Windows'.

## Next steps, in order

1. **Try WebKitGTK first (1–2 days).** Start the app on Linux and see whether the frameless window, the tab strip and the big image grid work and are fast enough. If not, the plan changes.
2. **Decide how names compare.** On Linux `a.jpg` and `A.jpg` are two files. Recommended: with case on Linux, the rule from the platform; a library moved between systems then needs its keys rebuilt.
3. **The Linux part of `internal/platform`** (the biggest piece):
   - recycle bin by the freedesktop trash spec, with restore; never a deletion for good ([ADR 0033](adr/0033-deleting-is-an-option-with-guards.md))
   - folder watching with inotify (one watch per folder; `max_user_watches`)
   - open a file and show it in the file manager (`xdg-open`, D-Bus `FileManager1`)
   - data folder (XDG) and places (home folders and mounts instead of drives)
   - GPU use and info (NVML), running programs and games (`/proc`), the download origin (xattr `user.xdg.origin.url`)
   - the worker's group of processes ends with the app (cgroup or `PR_SET_PDEATHSIG`), the single-copy channel (a Unix socket instead of the named pipe), the clipboard, files dragged in
   - it passes `filestest` and `native_test.go`
4. **The worker build for Linux:** `build.zig` for x86_64-linux-gnu (libvips `.so`, no `.rc`, ORT runtime folder), libvips and ONNX Runtime with CUDA for Linux in `cmd/fetchdeps` and `deps.lock.json`. Check that ORT finds the CUDA libraries by its RUNPATH.
   - The runtimes, in the catalogue with `"system": "linux"`, looked up on 2026-12-16: ONNX Runtime 1.32.0 as the NuGet package `Microsoft.ML.OnnxRuntime.Gpu.Linux`, cuBLAS and cuDNN for CUDA 13 as `.tar.xz` from NVIDIA's same addresses, llama-server `b12774` for CUDA 13.5 as a `.tar.gz`.
   - The app and `cmd/fetchdeps` open zip archives only: they need `.tar.gz` (Go's standard library) and `.tar.xz` (a new dependency, or the system's `tar`), with the links a `.so` comes with.
   - Each file taken out is pinned by size and SHA-256, so each archive is downloaded once and hashed.
5. **The shell:** Linux window options, the tray (StatusNotifier; GNOME needs an extension), start with the system.
6. **UI texts:** done in the app. A text that names Windows, Explorer, the recycle bin, `C:\`, an `.exe`, WebView2 or This PC has a Linux version in `frontend/src/i18n/linux/` (English and Czech), chosen by `BootInfo.system` (`platform.System`); `linux.test.ts` holds every such text to one. Left: the user guide (`docs/guide/`, English and Czech), which still names Windows's things, and the site built from it.
7. **Build tasks:** `build/linux/` beside `build/windows/`; the worker's build task moves out of the root `Taskfile.yml` (today it spells `.exe` and calls PowerShell).
8. **Package:** an AppImage or a `.deb`, with its notices.
9. **CI:** a Linux job with the Go suite, the worker's tests and one start under Xvfb.
10. **A real Linux machine with an NVIDIA card:** tagging with CUDA, the tray, the trash and the watch can only be trusted there.

About one phase of work. Most of the risk is in steps 1 and 3.
