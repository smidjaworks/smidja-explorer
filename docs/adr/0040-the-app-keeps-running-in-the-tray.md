# 0040: The app keeps running in the system tray

Status: Accepted in principle. The details are a proposal; the tray and the close behaviour are drawn on the canvas and agreed with the owner before any code. Adds to [0021](0021-activity-aware-background-work.md) and [0028](0028-command-line-and-mcp-server.md).

## Context

Background work (backlog, clean-up, pruning, watches, later the models of phase 4) would otherwise stop when the window closes, and `rl.exe` ([0028](0028-command-line-and-mcp-server.md)) writes only through the running app.

## Decision

**The app keeps running in the system tray when its window is closed.** It stays the only writer of the databases and the only owner of the worker.

- **Closing the window hides it**; background work goes on under the governor ([0021](0021-activity-aware-background-work.md)).
- **The tray menu**: open the window, pause or resume background work, quit. Quit is the one way to end the app and runs the shutdown order of [wails.md](../wails.md).
- **A second launch opens the window** of the running app, through the single-instance lock.
- **Idle in the tray it stays light**: the webview is closed or suspended while hidden, and the worker exits after a while with nothing to do and starts again when work comes.
- **`rl.exe` never writes on its own**: when the app is not running, `rl.exe` starts it in the tray and writes through it.
- **No Windows service and no scheduled task.**

To agree with the owner when designed: whether the app starts with Windows (a setting, off at first); whether the first close says once that the app goes on in the tray; what the tray icon shows while work runs, is held or has failed.

## Alternatives considered

Rejected: `rl.exe` as a Windows service (another session: it cannot see the desktop, so no game detection, nor mapped drives; two programs doing background work), `rl.exe` from the Task Scheduler (a second writer; work starts and stops instead of hold and resume), nothing while the window is closed.

## Consequences

- Background work finishes without the window, and library changes are caught as they happen.
- Memory while idle in the tray is a measured target (the webview's processes gone with the window closed).
- The tray can come before phase 7; `rl.exe` writing through it comes with phase 7.
