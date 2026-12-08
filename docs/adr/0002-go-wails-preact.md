# 0002: Go, Wails v3 and Preact 11

Status: Accepted

## Context

The app needs a fast-starting desktop shell, a UI that renders a very large thumbnail grid, and access to native libraries for decoding and inference. The owner is fluent in Go, comfortable with Zig, not with Rust, and wants no Python in a desktop app.

## Decision

| Part                    | Choice                        | Version                                  |
|-------------------------|-------------------------------|------------------------------------------|
| Application code        | Go, 64-bit                    | Go 1.26 or later (Wails v3 needs it)     |
| Shell                   | Wails v3, WebView2 on Windows | 3.1.0                                    |
| UI                      | Preact, signals for state     | Preact 11.2.0; `@preact/signals` 2.11.4  |
| UI build                | Vite                          | 8.3.8; Node 20.19 or 22.12 and later     |
| Wails runtime in the UI | `@wailsio/runtime`            | 3.1.0, always equal to the Wails release |

All versions are pinned exactly; Wails releases minors often, so upgrades are deliberate.

What v3 gives (details in [wails.md](../wails.md#what-wails-v3-gives-and-what-it-does-not)):

- **Cancellable calls**: a Go method may take a context first; the UI promise's cancel cancels it.
- **Structured errors**: a hook turns a Go error into JSON, so the UI reads an error code.
- **Services on HTTP routes** for thumbnails, originals, previews and other large or binary results, checked before the Vite dev server.
- **Built in**: single instance, reveal in file manager, open with default program, native context menus, key bindings, several windows, tray, typed events. No cgo on Windows.

What v3 does not give:

- No dragging a file out of the window into another program (needs custom Windows code).
- Responses are fully buffered on Windows; nothing streams.
- Window size and position are not remembered; the app does it.
- Wails' clipboard is text only; files are copied to and from Explorer by Windows code of our own in `internal/platform/windows` (CF_HDROP and "Preferred DropEffect", behind `contracts.Platform`).
- No Preact template: the default template with its frontend replaced by a Vite Preact project.

## Alternatives considered

Wails v2 (maintenance only; its asset handler fails in dev mode with current Vite), Tauri (Rust), Electron (slow start), WinUI 3 / WPF (Windows-only, C#), native UI toolkits (rich layout is much more work).

## Consequences

- The app uses no cgo: all native work is in a separate worker process ([0005](0005-worker-process.md)).
- The app is built 64-bit: it holds embeddings in memory and the native libraries are 64-bit only. The development machine's first Go is 32-bit.
- Wails v3 and Preact 11 are young: exact pins, the Go core does not import Wails, the shell is thin ([wails.md](../wails.md)). Preact 11 is ES modules only, needs TypeScript 5.1 or later, and Preact 10 or React components may need the compatibility layer.
- The build is driven by Taskfiles ([build.md](../build.md#build-steps)).
- Any embedded frame can call the app's bound methods, so the UI embeds no remote content.
- Grid performance depends on the webview: good on WebView2, likely weaker on WebKitGTK (Linux).
