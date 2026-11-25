# 0040: The app keeps running in the system tray

Status: Accepted in principle. The details below are drawn on board 33 of the design canvas ("System tray and closing") and in Settings › Background work on board 7; they are a proposal until the owner agrees the board, and no code is written before. Adds to [0021](0021-activity-aware-background-work.md) and [0028](0028-command-line-and-mcp-server.md).

## Context

Background work (backlog, clean-up, pruning, watches, later the models of phase 4) would otherwise stop when the window closes, and `rl.exe` ([0028](0028-command-line-and-mcp-server.md)) writes only through the running app.

## Decision

**The app keeps running in the system tray when its window is closed.** It stays the only writer of the databases and the only owner of the worker.

- **Closing the window hides it** (its close button, Alt+F4, the taskbar's Close window); background work goes on under the governor ([0021](0021-activity-aware-background-work.md)). The window's size, place and tabs come back as they were.
- **The tray icon** is the app icon (`design/icons/02-print-stack.svg`) drawn again on the 16 and 32 px grids, with a badge cut into its corner for the state of the background work:
  - idle: no badge;
  - working: a dot in `ok`, for background work only (not the thumbnails made for the screen), never animated;
  - paused by the owner or held by the governor: a pause sign in `warn`;
  - needs attention (files failed, the worker stopped after repeated crashes, the disk full): an exclamation mark in `danger`, until the queue is opened.
  On a dark taskbar the ink plate is left out and the badge takes the Graphite colours. The sources are `design/icons/tray/` (`tray-<state>-<light|dark>-<16|32>.svg`, made by `design/scripts/tray_icons.py`, with `preview.html`); the build turns each into an `.ico` holding 16, 20, 24 and 32 px, as `app_icon.py` does for the app icon.
- **The tooltip** is the app's name and the status pill in words: "Reference library", then "Making thumbnails · 1,204 left", "Paused by you", "3 files failed".
- **A click** (or a double-click) opens the window, or brings it to the front when it is open. **A right click** opens the menu, drawn by Windows in its own light or dark look:
  1. Open Reference library (the default item);
  2. the state line, not a button ("Making thumbnails · 1,204 left", "Paused by you", "Paused while a full-screen program is in front"), and "Show what failed" under it when something failed, which opens the window on the queue;
  3. Pause background work, or Resume background work: what the pill's button does;
  4. Quit: the one way to end the app; it runs the shutdown order of [wails.md](../wails.md). While a copy or move is under way it asks first ("Quit while 62 of 140 files are being copied?", Keep running or Quit); background work needs no question.
- **The first close asks once**, in the window before it goes: "Reference library keeps running in the tray", with Keep running (the default) and Quit instead, and a box "Don't ask again". Quit instead sets the setting below to Quit and ends the app. A Windows notification was the other way drawn; it needs the app registered for notifications, which the portable build is not, and cannot offer Quit.
- **Two settings** in Settings › Background work: "When the window is closed: Keep running in the tray / Quit" (keep running at first), and "Start with Windows, in the tray", off until the owner turns it on. On, the app starts hidden, as if just closed. It is a value under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` naming the app with `--tray`; a moved portable folder shows the box unticked until it is set again.
- **A second launch opens the window** of the running app, through the single-instance lock.
- **Idle in the tray it stays light**: the webview is closed after 5 minutes hidden and built again from the saved tabs when the window opens; the worker exits after a while with nothing to do and starts again when work comes.
- **`rl.exe` never writes on its own**: when the app is not running, `rl.exe` starts it in the tray and writes through it.
- **No Windows service and no scheduled task.**

### With Wails v3.1.0

Read from `github.com/wailsapp/wails/v3@v3.1.0/pkg/application`:

- The tray: `app.SystemTray.New()` gives a `*SystemTray` with `SetIcon` and `SetDarkModeIcon` (PNG or ICO bytes; on Windows the icon is chosen by `w32.IsSystemCurrentlyDarkMode`, the taskbar's theme, and drawn at the system's small-icon size), `SetTooltip`, `SetMenu(*Menu)`, `OnClick`, `OnDoubleClick`, `OnRightClick`, `Show`, `Hide` and `Destroy` (`systemtray.go`, `system_tray_manager.go`, `systemtray_windows.go`). A change of state calls `SetIcon`, `SetDarkModeIcon` and `SetTooltip` again; the menu's state line is a disabled `MenuItem` whose label is set.
- Closing: a hook on `events.Common.WindowClosing` (`WebviewWindow.RegisterHook`) cancels the close with `WindowEvent.Cancel()` and hides the window (`Hide`, then `Show`, `Restore` and `Focus` to open it). `Options.Windows.DisableQuitOnLastWindowClosed` keeps the app alive with no window.
- Start with Windows: `app.Autostart.EnableWithOptions(AutostartOptions{Arguments: []string{"--tray"}})`, `Disable` and `IsEnabled` (`autostart_manager.go`, `autostart_windows.go`: the `Run` key of the current user).
- A second launch: `Options.SingleInstance.OnSecondInstanceLaunch`, already set in `main.go`.

To agree with the owner on board 33: the first-close question in the window rather than a notification; a click opens rather than toggles; Ctrl+Q quits from the window; the working dot for all background work; the webview closed after 5 minutes hidden.

## Alternatives considered

Rejected: `rl.exe` as a Windows service (another session: it cannot see the desktop, so no game detection, nor mapped drives; two programs doing background work), `rl.exe` from the Task Scheduler (a second writer; work starts and stops instead of hold and resume), nothing while the window is closed. An animated tray icon while working (the tray is in sight all day). A Windows notification for the first close (see above).

## Consequences

- Background work finishes without the window, and library changes are caught as they happen.
- Memory while idle in the tray is a measured target (the webview's processes gone with the window closed).
- The tray can come before phase 7; it is planned in phase 1d of the [plan](../plan.md). `rl.exe` writing through it comes with phase 7.
