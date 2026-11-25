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

