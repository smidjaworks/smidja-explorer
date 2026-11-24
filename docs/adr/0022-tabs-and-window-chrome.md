# 0022: Tabs, drawn in place of the title bar

Status: Accepted in principle (2026-11-23). The owner approved the Atelier design, whose window is built around a tab strip; that tabs land in phase 1a, and the details below, are a proposal made when the owner asked for the open questions to be settled.

## Context

The chosen design ([plan](../plan.md#ui-design)) has no menu bar and no separate title bar. A strip of tabs sits at the top of the window; under it are the white panels. Folders are tabs, and so are the tool screens: Queue, Settings, and later Review, Tags, Duplicates, Models, Capture and Groups. No earlier document mentioned tabs, so nothing said where their state lives or what a tab is.

## Decision

### A tab is a view, and views are UI state

| Kind of tab | Holds |
|---|---|
| Folder | Its own back and forward history, the current folder, folder or expanded view, sort, filter, scroll position, selection |
| Search (phase 3) | A query and its results; otherwise like a folder tab |
| Tool | One of the tool screens (the Clusters screen is titled "Groups" in the interface). At most one tab per tool: opening Settings again goes to the open Settings tab |

The viewer is not a tab. It opens over the tab it was started from and returns to it.

Tabs live in the UI's stores ([wails.md](../wails.md#state)). The Go app does not know about tabs: every call already names the folder or the query it is about. Two things follow:

- The on-screen set that drives thumbnail priority ([0004](0004-thumbnail-cache-and-asset-handler.md)) comes from the active tab only.
- A hidden folder tab keeps its ID list but drops its rendered rows. When a change event arrives for a hidden tab it is marked stale and refetched when shown.

### Saved between runs

The list of open tabs, each with its current folder and view settings, and which one is active, is stored as one settings value and restored at start. History inside a tab is not saved. If a tab's folder no longer exists, the tab opens its nearest existing parent.

### Limits and keys

No hard limit on tabs; past the width of the strip they shrink, then scroll. `Ctrl+T` new tab in the current folder, `Ctrl+W` close, `Ctrl+Tab` and `Ctrl+Shift+Tab` to move, middle-click a folder to open it in a new tab. `Ctrl+click` is not used for this: it adds to the selection. Closing the last tab opens a new one at the start location; it does not close the window.

### The strip replaces the title bar

The window is created without the system title bar. The strip is the drag region; the minimise, maximise and close buttons are drawn at its right end. Phase 0 checks that dragging, double-click to maximise, the snap layouts on the maximise button and edge resizing all work in Wails v3 this way.

Fallback, if any of that fails: keep the system title bar and put the same strip directly under it. Nothing else in the design changes.

### Phase

Tabs are built in phase 1a. The design depends on them, the tool screens of 1a (Queue, Settings) already need somewhere to open, and adding per-tab state to stores that were written for a single view would mean rewriting them in 1b.

## Consequences

- Stores are written per tab from the first day: one instance of the browser state per folder tab, not a single global one.
- The viewer, the selection and the keyboard map act on the active tab.
- Dragging a file from one tab to another is the same operation as cut and paste, and arrives with it in 1b.
- Dragging a tab out into a second window is not planned. One window.
- If the custom title bar fails in phase 0, the fallback costs 30 pixels of height and nothing else.

## Amended 2026-11-24 (the window without a title bar, checked)

The check of phase 0 passed with Wails v3.1.0, so the fallback is not needed. The window is created with `Frameless` and `Windows.WebView2CompositionHosting`. With composition hosting, Wails reads the CSS property `--wails-non-client-region` from the page and answers Windows' hit test from it:

| Part of the strip | Mark | Windows sees |
|---|---|---|
| The empty part | `caption` | the title bar: drag, double-click to maximise, the system menu |
| Minimise, maximise, close | `minimize`, `maximize`, `close` | its own buttons, so the maximise button shows the snap layouts |
| The tabs, the pill | none | the page |

The edges resize the window, and a maximised window fills the work area with the strip at its top. Checked in the app at 125% scaling by asking Windows' hit test at each part and sending it the messages of a double-click and of clicks on the buttons. The buttons are drawn at the size Windows gives its own, 46 by 36 pixels, flush with the top right corner.

Without composition hosting, Wails answers the hit test with "client" everywhere: the drag area and the edges stop working. The option stays on.
