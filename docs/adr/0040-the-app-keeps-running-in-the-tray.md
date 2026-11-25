# 0040: The app keeps running in the system tray

Status: Accepted in principle (2026-11-25). The owner asked whether `rl.exe` should run all the time and work at intervals, and chose instead that the app itself keeps running in the system tray when its window is closed. The details below are a proposal; the tray and the close behaviour are drawn on the canvas and agreed with the owner before any code. Adds to [0021](0021-activity-aware-background-work.md) and [0028](0028-command-line-and-mcp-server.md).

## Context

The background work (the thumbnail backlog, the clean-up of `thumbs.db`, pruning, the watches on the library folders, and later the models of phase 4) runs only while the window is open. Closing the window ends it, so a library that changes while the app is closed is caught up only at the next start, and long work such as embedding 150,000 images has to be left running in an open window.

Phase 7 adds `rl.exe`, a command line and MCP server ([0028](0028-command-line-and-mcp-server.md)). It reads `library.db` on its own but writes only through the running app, so a script that tags files works only while the window is open.

The options:

| Option | For | Against |
|---|---|---|
| The app keeps running in the tray | One process owns the databases and the worker; the governor keeps seeing the owner's desktop (full-screen games, battery); `rl.exe` always finds a running app to write through | The app stays in memory; it must stay light when idle |
| `rl.exe` runs all the time as a Windows service | Starts with Windows without anyone signed in | A service runs in another session: it cannot see the owner's desktop, so the governor cannot tell a game is in front; mapped drives are not visible to it; two programs would do background work on one database |
| `rl.exe` runs at intervals from the Task Scheduler | No resident process | A second writer, or a second copy of the background work; work starts and stops instead of being held and resumed |
| Nothing runs while the window is closed | Simplest | The problems above stay |

## Decision

**The app keeps running in the system tray when its window is closed.** It stays the only writer of the databases and the only owner of the worker; nothing else does background work.

- **Closing the window hides it.** The app keeps running with a tray icon. The background work goes on under the governor, as it does with the window open ([0021](0021-activity-aware-background-work.md)).
- **The tray icon's menu:** open the window, pause or resume the background work, and quit. Quit is the one way to end the app; it runs the shutdown order of [wails.md](../wails.md) as today.
- **A second launch opens the window** of the running app, as the single-instance lock already does.
- **Idle in the tray it stays light:** the webview is closed or suspended while the window is hidden, and the worker exits when it has had nothing to do for a while and starts again when work comes.
- **`rl.exe` writes through it.** When the app is not running, `rl.exe` starts it in the tray and then sends the write ([0028](0028-command-line-and-mcp-server.md): this answers "may `rl` write when the app is closed": it never writes on its own).
- **No Windows service and no scheduled task.**

Proposals to agree with the owner when it is designed:

- Whether the app starts with Windows (in the tray, window hidden), as a setting, off at first.
- Whether closing the window the first time says that the app goes on in the tray, once.
- What the tray icon shows while work runs, is held or has failed.

## Consequences

- Background work finishes without the window open, and changes to library folders are caught as they happen.
- The shutdown order is the same; it runs on Quit, not on closing the window.
- Memory while idle in the tray becomes a measured target (with the window closed, the webview's processes should be gone).
- The phase is not fixed here: the tray can come before phase 7, since the background work gains from it as soon as it exists; `rl.exe` writing through it comes with phase 7.
