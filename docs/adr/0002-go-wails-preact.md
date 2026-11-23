# 0002: Go, Wails v3 and Preact 11

Status: Accepted (2026-11-22). First written for Wails v2; changed to v3 the same day at the owner's decision, to start on the current line.

## Context

The app needs a fast-starting desktop shell, a UI that renders a very large thumbnail grid, and access to native libraries for decoding and inference. The owner is fluent in Go, comfortable with Zig, not comfortable with Rust, and does not want Python in a desktop app.

Wails v3 was released as stable on 2026-10-26 (3.0.0), with 3.1.0 on 2026-11-01. Wails v2 is at 2.17.1 and now receives mostly security fixes.

## Decision

| Part | Choice | Version checked on 2026-11-22 |
|---|---|---|
| Application code | Go, 64-bit | Wails v3 needs Go 1.26 or later |
| Shell | Wails v3, using WebView2 on Windows | 3.1.0 |
| UI | Preact, with signals for state | Preact 11.2.0; `@preact/signals` 2.11.4 |
| UI build | Vite | 8.3.8; needs Node 20.19 or 22.12 and later |
| Wails runtime in the UI | `@wailsio/runtime` | 3.1.0, always equal to the Wails release |

All versions are pinned exactly. The Wails project states a policy of frequent minor releases, so upgrades are deliberate.

## What v3 gives this design that v2 did not

Checked against the Wails source at tag v3.1.0. Details and exact names are in [wails.md](../wails.md#what-wails-v3-gives-and-what-it-does-not).

- **Calls can be cancelled.** A Go method may take a context as its first parameter, and the UI's promise has a cancel method that cancels that context. A superseded query can be stopped, not just ignored.
- **Errors are structured.** A hook turns a Go error into JSON that arrives in the UI as the error's cause, so the UI reads an error code directly.
- **A service can serve HTTP on a route.** Thumbnails, originals and previews are plain services mounted on paths. These routes are checked before the Vite dev server, so they work in dev mode; the Vite problem that v2 had does not apply.
- **Calls travel as HTTP requests,** so a large or binary result can be fetched directly from a route when JSON is the wrong shape.
- **Built in:** single instance, reveal in the file manager, open with the default program, native context menus, key bindings, several windows, a system tray, typed events.
- **No cgo on Windows,** as before.

## What v3 still does not give

- No way to drag a file out of the window into another program. It needs custom Windows code if it matters.
- Responses are fully buffered on Windows; nothing streams.
- Window size and position are not remembered; the app does it.
- The clipboard is text only, so copying files to Explorer needs custom Windows code.
- No Preact template. The project starts from the default template with its frontend replaced by a Vite Preact project, which is the documented route.

## Alternatives considered

- **Wails v2**: three years of use behind it, but in maintenance. Starting there would mean porting the shell later. Its asset handler also does not work in dev mode with current Vite.
- **Tauri (Rust)**: smoother C interop and a first-class sidecar concept. Rejected because the owner would be maintaining code in a language they are not fluent in.
- **Electron**: slow cold start and large footprint for a tool that should open instantly.
- **WinUI 3 / WPF (C#)**: best Windows shell integration; rules out Linux and is not the owner's language.
- **Native UI (egui, Slint)**: fastest rendering, but markdown, video and rich layout are much more work than in a webview.

## Consequences

- Go's C interop (cgo) is workable but awkward, so the app uses none: all native work is in a separate worker process ([0005](0005-worker-process.md)).
- The app must be built as 64-bit. It holds the embeddings in memory, and the native libraries are 64-bit only. The Go found on the development machine is a 32-bit build.
- Wails v3 has been stable for one month. Expect rough edges and documentation that lags the code; one inaccurate claim in its documentation was already found during the check. Mitigation: exact pins, the Go core does not import Wails, and the shell is thin ([wails.md](../wails.md)).
- Preact 11 is also recent (2026-09-30). It ships as ES modules only and needs TypeScript 5.1 or later. A third-party component written for Preact 10 or React may need the compatibility layer.
- The build is driven by Taskfiles, not by a single opaque build command ([build.md](../build.md#build-steps)).
- Any embedded frame can call the app's bound methods, by design of the v3 bridge. The UI therefore embeds no remote content.
- Grid performance depends on the webview: good on WebView2, expected to be weaker on WebKitGTK (Linux).
