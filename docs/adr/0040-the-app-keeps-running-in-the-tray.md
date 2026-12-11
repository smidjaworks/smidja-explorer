# 0040: The app keeps running in the system tray

Status: Accepted. Built in phase 1d as drawn on board 33 of the design canvas ("System tray and closing") and in Settings › Window and tray on board 162. Adds to [0021](0021-activity-aware-background-work.md), [0028](0028-command-line-and-mcp-server.md) and [0030](0030-interface-languages.md).

## Context

Background work (backlog, clean-up, pruning, watches, later the models of phase 4) would otherwise stop when the window closes, and `smidja.exe` ([0028](0028-command-line-and-mcp-server.md)) writes only through the running app.

## Decision

**The app keeps running in the system tray when its window is closed.** It stays the only writer of the databases and the only owner of the worker.

- **Closing the window hides it** (its close button, Alt+F4, the taskbar's Close window); background work goes on under the governor ([0021](0021-activity-aware-background-work.md)). The window's size, place and tabs come back as they were.
- **The tray icon** is the app's mark (`design/icons/07-loupe-pixel.svg`, a 16 px pixel mark) on the 16 px grid and twice as large on the 32 px one, whole pixels only, with a badge in its top right corner for the state of the background work: the badge, a pixel disc, takes the place of the top row's third tile and a pixel of gap around it, so the loupe stays whole:
  - idle: no badge;
  - working: a dot in `ok`, for background work only (not the thumbnails made for the screen), never animated;
  - paused by the owner or held by the governor: a pause sign in `warn`;
  - needs attention (files failed, the worker stopped after repeated crashes, the disk full, a write failed): an exclamation mark in `danger`. Failed files ask for it until the queue is opened (`AppAPI.QueueSeen`), and again when more fail; a stop asks for it while it lasts.
  On a light taskbar the paper tiles carry a stone edge so they do not vanish; on a dark taskbar the mark is drawn as picked (`07-loupe-pixel-on-dark.svg`) and the badge takes the Graphite colours. The sources are `design/icons/tray/` (`tray-<state>-<light|dark>-<16|32>.svg`, made by `design/scripts/tray_icons.py`, with `preview.html`). `design/scripts/tray_ico.py` draws the same rectangles with Pillow into `build/tray/tray-<state>-<light|dark>.ico`, each holding 16, 20, 24 and 32 px (16 and 32 on their grids, 20 and 24 the 16 px drawing centred with a transparent margin, never scaled); the files are checked in and embedded in the app, so a build needs no Python.
- **The tooltip** is the app's name and the status pill in words: "smidja explorer", then "Making thumbnails · 1,204 left", "Paused by you", "3 files failed". The state line follows the same order as the pill (a stop, the owner's pause, a hold while there is work, the backlog, the failed files) and changes at most twice a second.
- **A click** (or a double-click) opens the window, or brings it to the front when it is open. **A right click** opens the menu, drawn by Windows in its own light or dark look:
  1. Open smidja explorer;
  2. the state line, a disabled item, and "Show what failed" under it when files failed or the work stopped, which opens the window on the queue;
  3. Pause background work, or Resume background work when the owner paused it: what the pill's button does;
  4. Quit: the one way to end the app with Ctrl+Q in the window; it runs the shutdown order of [wails.md](../wails.md). While a copy or move is under way it opens the window and asks first ("Quit while 62 of 140 files are being copied?", Keep running or Quit; the copy stops after the file it is on); so it does while an export, an addition from one or a writing of metadata files runs, naming it and how far it is (`Window.Exchanging`, handed by the assembly). The other background work needs no question: it goes on where it stopped next time.
  Wails v3.1.0 has no default (bold) menu item, so Open is first but drawn like the others.
- **The menu's text is the UI's** ([0030](0030-interface-languages.md)): the menu is native, so Go draws it, but the words are in the catalogue (`tray.*`). The UI sends them with `AppAPI.SetTray` once Boot has answered and again when the language changes: the menu's labels, the app's name, and each state line by its code (`api.TrayIdle`, `TrayThumbnails`, ...) as its plural forms with `{count}`. Go chooses the plural form and writes the count in the digits of the language with `golang.org/x/text` (the CLDR rules `Intl` uses), since the line changes while no webview is open. The last text is kept in the settings, so a start in the tray has its menu before any window is built. Go sends no sentence of its own.
- **The first close asks once**, in the window before it goes: "smidja explorer keeps running in the tray", with Keep running (the default: Enter and Escape), Quit instead, and a box "Don't ask again". Quit instead ends the app; with the box ticked it also sets the setting below to Quit, so every close quits from then on. Either answer without the box asks again at the next close. Go decides (`Core.WindowClosing`) and asks the UI with the `app.request` event; a window built again to ask gets the question from Boot (`BootInfo.Requests`).
- **Two settings** in Settings › Window and tray (board 162): "When the window is closed: Keep running in the tray / Quit" (`closeAction`, keep running at first), and "Start with Windows, in the tray", off until the owner turns it on. On, the app starts with no window, as if just closed. It is a value under `HKCU\Software\Microsoft\Windows\CurrentVersion\Run` naming the running program (`os.Executable`, so the portable folder where it is now) with `--tray`; it is read from Windows, not stored, and a moved portable folder shows the box unticked until it is set again. It has a call of its own, `SettingsAPI.SetStartWithWindows`.
- **A second launch opens the window** of the running app, through the single-instance lock; one with `--tray` shows nothing.
- **Idle in the tray it stays light**: after 5 minutes hidden the window is closed with its webview, whose processes go with it, and the gate of the events is shut. Opening the window builds a new one at the kept place, whose page boots and restores the saved tabs. Wails v3 closes a window for good and makes another from the same options, so no hide-and-suspend is needed. The worker exits after 5 minutes with no request (`workerIdleAfter` in `internal/shell/shell.go`) and reports the state `resting`; the next request starts it again, which is not counted as a restart or shown as a problem. The first request after a rest waits for the start, about half a second. Background work treats a resting worker as one that takes requests (`WorkerHost.Available`): a job queued while it rests, such as the thumbnail of a file just copied in, is sent and starts it. Work waits only while a worker starts, starts again after a crash, or has failed, and the host tells the thumbnail backlog of each change of the worker's state (`WorkerHost.Changed`), so it goes on when one answers without looking again on a timer. With nothing queued nothing is sent, and the worker stays at rest.
- **`smidja.exe` never writes on its own**: when the app is not running, `smidja.exe` starts it in the tray and writes through it (phase 7).
- **No Windows service and no scheduled task.**

### With Wails v3.1.0

Read from `github.com/wailsapp/wails/v3@v3.1.0/pkg/application` and used in `internal/shell` (`tray.go`, `window.go` and `main.go`):

- The tray: `app.SystemTray.New()` gives a `*SystemTray` with `SetIcon` and `SetDarkModeIcon` (PNG or ICO bytes; on Windows the icon is chosen by `w32.IsSystemCurrentlyDarkMode`, the taskbar's theme, and the size by `SM_CXSMICON` from the ICO), `SetTooltip`, `SetMenu(*Menu)`, `OnClick`, `OnDoubleClick` and `OnRightClick(OpenMenu)`. The tray is made once the UI's text is known. A change of state calls `SetIcon`, `SetDarkModeIcon` and `SetTooltip` again; the menu's items get `SetLabel` and `SetHidden`, then `Menu.Update`, which rebuilds the tray's popup.
- Closing: a hook on `events.Common.WindowClosing` (`WebviewWindow.RegisterHook`) cancels the close with `WindowEvent.Cancel()` and asks the core; hiding is `Hide`, opening `Show`, `Restore` and `Focus`. The hook lets through the close of the webview after 5 minutes and every close once the app ends (Wails closes the windows in its quit). `Options.Windows.DisableQuitOnLastWindowClosed` keeps the app alive with no window.
- Start with Windows: `app.Autostart.EnableWithOptions(AutostartOptions{Arguments: []string{"--tray"}})`, `Disable` and `IsEnabled` (`autostart_manager.go`, `autostart_windows.go`: the `Run` key of the current user, a value naming the program as it resolves now).
- A second launch: `Options.SingleInstance.OnSecondInstanceLaunch`.

## Alternatives considered

Rejected: `smidja.exe` as a Windows service (another session: it cannot see the desktop, so no game detection, nor mapped drives; two programs doing background work), `smidja.exe` from the Task Scheduler (a second writer; work starts and stops instead of hold and resume), nothing while the window is closed. An animated tray icon while working (the tray is in sight all day). A Windows notification for the first close: it needs the app registered for notifications (a Start menu shortcut with the app's ID), which the portable build is not, can be turned off in Windows, and cannot offer Quit. A click that shows and hides the window like a switch. English menu text in Go, and menu text sent ready-made by the UI (it would stop following the count once the webview is closed). Keeping the webview while hidden.

## Consequences

- Background work finishes without the window, and library changes are caught as they happen.
- Memory while idle in the tray is a target to measure (the webview's processes gone with the window closed); it is measured only when the owner asks ([0039](0039-measuring-performance-on-request.md)).
- `golang.org/x/text` is compiled into the app, for the tray's counts.
- `smidja.exe` writing through the tray comes with phase 7.
