# 0011: Windows first, Linux kept possible

Status: Proposed (2026-11-22)

## Context

The owner works on Windows 11 and asked whether the design would also run on Linux. Most of the stack is portable: Go, Wails, pipes, SQLite, libvips, ONNX Runtime with CUDA, and the model servers. A few pieces are tied to Windows.

## Decision

Build and test on Windows. Put the Windows-specific pieces behind small interfaces with one file per operating system (Go build tags), so a Linux build means adding files, not restructuring:

| Piece | Windows | Linux equivalent |
|---|---|---|
| Download origin | `Zone.Identifier` stream | Extended attributes, written inconsistently by browsers |
| File creation time | Always available | Depends on filesystem; may fall back to modified time |
| Killing the worker with the app | Job Object | Parent-death signal |
| Reveal in file manager | Explorer | Desktop-specific |
| Installer (later, when shared) | NSIS | Package or AppImage |
| Native libraries | Prebuilt Windows DLLs | System packages (libvips), release archive (ONNX Runtime) |

CUDA is the only GPU backend on both ([0007](0007-ml-runtime-without-python.md)). The Go app has no cgo and the worker is built by Zig, which cross-compiles, so neither build needs restructuring for Linux ([0018](0018-build-and-dependencies.md)).

## Alternatives considered

- **Windows only, no abstraction**: slightly less code now, a restructure later.
- **Full cross-platform support from the start**: doubles testing for a platform the owner does not use daily.

## Consequences

- Almost no extra cost now.
- No Linux build is promised or tested.
- On Linux, expect less source data from layer 1 of [0009](0009-source-capture.md) and possibly slower grid scrolling in WebKitGTK; neither has been measured.

Note, 2026-11-22: the project moved to Wails v3 ([0002](0002-go-wails-preact.md)). The decision is unchanged.

## Amended 2026-11-23

The app will be shared as a normal app later; for now it has one user. Installer, code signing and updates are not built yet, but nothing may block them: no path is hard-coded, settings and data live outside the program folder, third-party notices are kept from phase 1a, and the database carries a schema version from the first release.

## Amended 2026-11-25 (WebView2 at start)

- Without an installer, nothing brings the WebView2 runtime, and Wails leaves a blank window when it is missing. So before anything else, the app looks for the runtime where Microsoft documents it: the `pv` value of its EdgeUpdate client key, per machine or per user (`Platform.WebViewVersion`). The version it finds is written to the log.
- When there is none, the app shows a message box of the system (`Platform.Tell`) and ends. OK opens the download page of the Evergreen Runtime. There is no page to draw a dialog in yet, so this is the one message written in Go rather than taken from the message catalogue ([0030](0030-interface-languages.md)).


## Amended 2026-11-25 (long paths)

Every `Platform` operation takes a path longer than the old limit of 260 characters (`MAX_PATH`), or says why it cannot:

- **The os package** handles long paths itself (Go marks the process as long-path aware), so listing, reading, `Lstat` and the creation time need nothing more. The worker does the same in its own code.
- **The Win32 calls** of `internal/platform` (rename, copy and move, removing an empty folder, the watch, the hidden mark, free space) get the `\\?\` form, or `\\?\UNC\` for a share, through one helper (`longPath`), as the os package did before Go relied on the process flag.
- **The shell** reads a path as it is and refuses the `\\?\` form. Reveal in Explorer passes a long path as an item list (`SHParseDisplayName`, then `SHOpenFolderAndSelectItems`), since Explorer's command line stops at the limit; a shorter path keeps `explorer.exe /select`.
- **Two operations the shell cannot do**, tried on Windows 11 in every form (as it is, as its 8.3 name, as an item list):
  - The recycle bin does not take a file whose path is 260 characters or more: the shell asks instead whether to delete it for good. That question must never come up ([0033](0033-deleting-is-an-option-with-guards.md)), so `Platform.Trash` checks the length first and moves nothing (`ErrTooLongForBin`, reason `too_long_for_bin`).
  - Opening a file with its default program fails in `ShellExecute` and `ShellExecuteEx`. `Platform.Open` refuses such a path before asking the shell (`ErrTooLong`, reason `open_too_long`); Reveal still works for it.

## Amended 2026-11-25 (the portable folder and the licences)

- **The portable build** is a folder, `bin/portable/reflib/`, and a zip of it, made by `wails3 task portable`: `reflib.exe`, `rlworker.exe`, `libvips-42.dll`, `LICENSE`, `THIRD-PARTY-NOTICES.md`, and `licenses/` with one text file per component. Nothing in it is written at run time: the data folder stays where [0017](0017-storage-layout-and-query-strategy.md) puts it (the bootstrap file in the app data folder, or `REFLIB_DATA`), so the folder can be copied, moved or replaced by an installer later.
- **The list of what others made** is generated, not written by hand: `cmd/notices` collects the Go modules compiled into the app (`go list`), the UI's npm production packages (from the lock file, with each package's licence file), the libraries inside libvips' DLL (their versions from libvips' `versions.json`, their texts kept in `build/licenses/vips/`) and a few fixed parts (the Go and Zig standard libraries, the mingw-w64 runtime, the fonts). Every build writes it to `internal/notices/licences.json`, which the app embeds. A test fails when a Go module or an npm package of the build is missing from it, and the generator fails when libvips brings a library it has no licence for.
- **The licences page** is a section of "About and diagnostics": each component by part, with its version and licence, and the licence's text when its row is opened.
